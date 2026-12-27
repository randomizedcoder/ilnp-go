"""T11 long-lived Go flows and saved, fully expanded move schedules."""
import json
import os
import random
import selectors
import subprocess
import time
from collections.abc import Callable, Iterator
from contextlib import contextmanager
from pathlib import Path
from typing import Any

type Json = dict[str, Any]
type Record = list[Any]  # [seconds, arguments, reply]
type Checkpoint = Callable[[list[int], list[Json]], Json]

LONG = "SOAK-001"
SEEDED = "SOAK-002"
CASES = (LONG, SEEDED)


def schedule(seed: Any = None, events: Any = None) -> Json:
    long = seed is None
    if not long and (type(seed) is not int or not 0 <= seed < 32):
        raise ValueError("expected seed 0..31")
    n = 0 if long else seed
    link = (n >> 2) & 3
    moves = 100 if long else 4
    rng = random.Random(n) if events is None and not long else None
    if events is not None and (not isinstance(events, list) or len(events) != moves):
        raise ValueError("wrong move count")
    steps = []
    for i in range(moves):
        if long:
            target = (i + 1) % 4
        elif rng:
            target = rng.sample([v for v in range(4) if v != link], 3)[0]
        else:
            assert events is not None
            if not isinstance(events[i], dict):
                raise ValueError("invalid saved move")
            target = events[i].get("to")
            if type(target) is not int or target not in range(4) or target == link:
                raise ValueError("invalid next link")
        step = dict(action="move", to=target)
        if not long and i % 2 == 0:
            step.update(delay_ms=100 if n & 16 else 25)
        steps.append(step)
        link = target
    return dict(version=1, case=LONG if long else SEEDED, seed=n, probe="go",
                nonce_bytes=12 if n & 2 else 4, ports=[9002, 9003] if n & 1 else [9002],
                initial_link=(n >> 2) & 3, events=steps,
                expect=dict(moves=moves, markers_per_flow=10 + 11 * moves, handshakes_per_flow=1),
                budgets_s=dict(move=30, echo_gap=5, run=3600 if long else 180))


def resolve(data: Json) -> Json:
    expected = schedule(None if data["case"] == LONG else data.get("seed"), data.get("events"))
    if json.dumps(data, sort_keys=True) != json.dumps(expected, sort_keys=True):
        raise ValueError("inconsistent endurance schedule")
    return expected


def barriers(plan: Json, journal: list[Json]) -> list[tuple[int, int]]:
    order: list[tuple[int, Any]] = []
    positions: list[tuple[int, int]] = []

    def markers(link: int, count: int) -> None:
        order.extend([(link, p) for p in plan["ports"]] * count)
        positions.append((len(order), link))

    old = plan["initial_link"]
    markers(old, 10)
    for step in plan["events"]:
        target = step["to"]
        order.append((old, [target, old]))
        markers(target, 1)
        order.append((target, [target]))
        markers(target, 10)
        old = target
    if [(e["Link"], e["Set"] if "Set" in e else e["Port"]) for e in journal] != order:
        raise ValueError("wrong endurance marker or exchange order")
    return positions


@contextmanager
def follow(out: Path, plan: Json, trace: str | Path | None = None) -> Iterator[Checkpoint]:
    command = [trace or os.environ["ILNP_TRACE"], "-follow", "-dir", out,
               "-nonce", str(plan["nonce_bytes"]), "-initial-link", str(plan["initial_link"])]
    with subprocess.Popen(command, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                          text=True) as proc, selectors.DefaultSelector() as poll:
        stdin, stdout = proc.stdin, proc.stdout
        assert stdin is not None and stdout is not None
        poll.register(stdout, selectors.EVENT_READ)

        def send(ends: list[int], want: list[Json]) -> Json:
            stdin.write(json.dumps(dict(Ends=ends, Want=want)) + "\n")
            stdin.flush()
            if not poll.select(3):
                raise TimeoutError("trace checkpoint stalled")
            line = stdout.readline()
            if not line:
                raise RuntimeError("trace verifier stopped")
            return json.loads(line)

        try:
            yield send
        finally:
            stdin.close()
            if proc.poll() is None:
                try:
                    proc.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    raise
        if proc.returncode:
            raise RuntimeError("trace verifier failed")


def ends(out: Path) -> list[int]:
    return [(out / f"{name}.pcap").stat().st_size for name in ("r0", "r1", "r2", "r3", "rs")]


class Live:
    def __init__(self, out: Path, send: Checkpoint) -> None:
        self.out = out
        self.send = send
        self.offset = 0

    def check(self, expected: list[Json], timeout: float) -> None:
        deadline = time.monotonic() + timeout
        while True:
            sizes = ends(self.out)
            result = self.send(sizes, expected[self.offset:])
            if "pending" not in result:
                self.offset = len(expected)
                with (self.out / "chunks.jsonl").open("a") as f:
                    print(json.dumps(dict(ends=sizes, barrier=self.offset, result=result)), file=f)
                return
            if time.monotonic() >= deadline:
                raise TimeoutError(result["pending"])
            time.sleep(.05)


def replay_chunks(out: Path, plan: Json, journal: list[Json], wire: Json, trace: str | Path | None = None) -> Json:
    # Capture once after each LU/ACK pair and marker group, then once
    # paused. Include any trailing ACKs written while stopping the guests.
    positions = [n for n, _ in barriers(plan, journal)]
    checkpoints = [positions[0]]
    for n in positions[1:]:
        checkpoints.extend([checkpoints[-1] + 1, n])
    checkpoints.append(len(journal))
    slices = [json.loads(line) for line in (out / "chunks.jsonl").read_text().splitlines()]
    if [c["barrier"] for c in slices] != checkpoints:
        raise ValueError("wrong checkpoint order")
    final = ends(out)
    with follow(out, plan, trace) as send:
        start = 0
        for chunk in slices:
            stop = chunk["barrier"]
            if any(not 24 <= size <= maximum for size, maximum in zip(chunk["ends"], final, strict=True)):
                raise ValueError("invalid capture boundary")
            actual = send(chunk["ends"], journal[start:stop])
            if "pending" in actual or actual != chunk["result"]:
                raise ValueError(f"checkpoint mismatch at {stop}")
            start = stop
        result = send(final, [])
    if result != dict(wire, SHA256=slices[-1]["result"]["SHA256"]):
        raise ValueError("chunked and full verification differ")
    return dict(chunks=len(slices), sha256=result["SHA256"])


def check_transcript(plan: Json, journal: list[Json], entries: list[Record], queue: list[Json]) -> Json:
    echoes = [(t, args[1], args[2]) for t, args, reply in entries
              if args[:1] == ["marker"] and args[1] == reply["ok"]]
    if [(m, p) for _, m, p in echoes] != [(e["Marker"], e["Port"]) for e in journal if "Marker" in e]:
        raise ValueError("wrong marker transcript")
    if any(a[0] >= b[0] for a, b in zip(entries, entries[1:])):
        raise ValueError("non-increasing client time")
    elapsed = entries[-1][0] - entries[0][0]
    if elapsed > plan["budgets_s"]["run"]:
        raise ValueError("run deadline exceeded")
    links = [(t, args[3:]) for t, args, reply in entries if args[:3] == ["ip", "link", "set"] and reply == {"ok": ""}]
    old = plan["initial_link"]
    if len(links) != 1 + 2 * len(plan["events"]) or links[0][1] != [f"c{old}", "up"]:
        raise ValueError("missing initial or transition link operations")
    count = len(plan["ports"])
    offset = 10 * count
    delays = []
    for i, step in enumerate(plan["events"]):
        (up, candidate), (cut, retired) = links[1 + i * 2:3 + i * 2]
        new = step["to"]
        first = echoes[offset][0]
        last = echoes[offset + count - 1][0]
        after = echoes[offset + count][0]
        if (candidate != [f"c{new}", "up"] or retired != [f"c{old}", "down"]
                or not echoes[offset-1][0] < up < first <= last < cut < after
                or last - up > plan["budgets_s"]["move"]):
            raise ValueError(f"wrong link or cut order on move {i+1}")
        if "delay_ms" in step:
            delayed = [e for e in queue if up < e["InputNS"] / 1e9 < after]
            if (not delayed or delayed[0]["OutputNS"] / 1e9 >= first
                    or not cut < delayed[-1]["OutputNS"] / 1e9 < after
                    or min(e["OutputNS"]-e["InputNS"] for e in delayed) < step["delay_ms"] * 1_000_000):
                raise ValueError(f"missing candidate delay on move {i+1}")
            delays.append(len(delayed))
        offset += 11 * count
        old = new
    if sum(delays) != len(queue):
        raise ValueError("delay outside scheduled overlap")
    return dict(seconds=elapsed, delayed_packets=delays)
