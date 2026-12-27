"""T09 locator reply schedules on the private s0 → rs connection."""
import base64
import json
import re
import threading
import time
from collections.abc import Callable
from itertools import groupby
from pathlib import Path
from typing import TYPE_CHECKING, Any

from probe_log import probe_log

if TYPE_CHECKING:
    from runner import Guest

type Json = dict[str, Any]
type Send = Callable[[bytes], None]

CANCEL = "MOVE-007"
RETRY = "MOVE-008"
TIMEOUT = "MOVE-013"
CASES = {CANCEL: [0, 1, 2], RETRY: [0, 1], TIMEOUT: [0, 1, 2]}
DIAGNOSTIC = "ILNP locator update timed out"


def actions(case: str) -> list[Json]:
    if case == RETRY:
        return [dict(action="retry", to=1, drop_replies=1)]
    first = dict(action="cancel", link=1, hold_replies=True) if case == CANCEL else dict(
        action="timeout", link=1, drop_replies=5)
    return [first, dict(action="move", to=2)]


def barriers(case: str, entries: list[Json]) -> list[tuple[int, int]]:
    new = CASES[case][-1]
    expected: list[Any] = [0] * 10
    if case == CANCEL:
        expected.append((0, [1, 0]))
    expected.extend([0] * (1 if case == RETRY else 10))
    stay = len(expected)
    expected.extend([(0, [new, 0]), new, (new, [new])] + [new] * 10)
    if [(e["Link"], e["Set"]) if "Set" in e else e["Link"] for e in entries] != expected:
        raise ValueError("wrong recovery order or marker link")
    return [(10, 0), (stay, 0), (stay+2, new), (stay+13, new)]


class Replies:
    """One queue worker owns the packet counters and delayed reply list."""

    source = "s0"
    target = "rs"

    def __init__(self, case: str) -> None:
        self.case = case
        self.events: list[Json] = []
        self.entered = self.sent = 0
        self.held: list[tuple[bytes, Json]] = []
        self.observed = threading.Event()
        self.release = threading.Event()
        self.released = threading.Event()
        self.stopped = threading.Event()
        self.error: Exception | None = None

    def forward(self, frame: bytes, send: Send) -> None:
        if frame[12:14] != b"\x86\xdd" or frame[20] != 60:
            send(frame)
            return
        self.entered += 1
        ip = frame[14:54 + int.from_bytes(frame[18:20])]
        payload = ip[40 + 8 * (ip[41] + 1):]
        # Only replies for [B,A] from this lab's single server qualify.
        # The Go replay independently decodes both offers and replies.
        if (ip[40] == 58 and payload[:2] == b"\x9c\x00" and payload[4:6] == b"\x02\x02"
                and payload[8:16].hex() == "20010db800100001" and payload[20:28].hex() == "20010db800100000"
                and (self.case != RETRY or not self.events)
                and not self.release.is_set()):
            action = "hold" if self.case == CANCEL else "drop"
            event = dict(Action=action, Ingress="s0", Ordinal=self.entered, Packet=base64.b64encode(ip).decode(),
                         InputNS=time.monotonic_ns(), OutputNS=0, Delivered=0)
            self.events.append(event)
            if action == "hold":
                self.held.append((frame, event))
            self.observed.set()
            return
        send(frame)
        self.sent += 1

    def flush(self, send: Send) -> None:
        if self.release.is_set() and self.held:
            for frame, event in self.held:
                send(frame)
                self.sent += 1
                event.update(OutputNS=time.monotonic_ns(), Delivered=self.sent)
            self.held.clear()
            self.released.set()

    def exercise(self, client: Guest, out: Path, cut: Callable[[int], None], markers: Callable[[int, int], None],
                 expected: list[Json], check: Callable[[], None], progress: Callable[[str], None]) -> None:
        progress("first [1,0] reply at s0")
        if not self.observed.wait(8):
            raise TimeoutError("missing candidate reply")
        if self.case == RETRY:
            progress("A echo before retry")
            markers(0, 1)
            return
        if self.case == TIMEOUT:
            progress("five attempts and retry timeout")
            until = time.monotonic() + 12
            while DIAGNOSTIC not in (out / "client.log").read_text(errors="replace"):
                if time.monotonic() >= until:
                    raise TimeoutError("missing bounded retry timeout")
                time.sleep(.05)
            (out / "timeout.json").write_text(json.dumps(dict(observed_ns=time.monotonic_ns())))
            markers(0, 10)
        cut(1)
        if client.ip("-6", "addr", "show", "dev", "c1", "scope", "global").strip():
            raise RuntimeError("candidate address survived removal")
        self.release.set()
        if self.case == CANCEL:
            progress("release after B removal and check arrival on r0")
            if not self.released.wait(2):
                raise TimeoutError("missing held reply")
            expected.append(dict(Link=0, Set=[1, 0]))
            check()
            markers(0, 10)


def check_queries(path: Path) -> None:
    # The barrier journal samples only the end of each marker group.
    # Include every periodic query so a transient extra switch also fails.
    queries = [json.loads(line) for line in (path / "queries.jsonl").read_text().splitlines()]
    for role in ("client", "server"):
        expected: list[tuple[str, ...]] = []
        for query in queries:
            if query["role"] == role:
                for cookie, state in query["sockets"].items():
                    expected.append((cookie, *state))
        log = probe_log(path, role).read_text(errors="replace")
        samples = re.findall(r"cookie=(\d+)[^\n]*?nonce_size=(\d+) local=([0-9:a-f]+) peer=([0-9:a-f]+)", log)
        transitions = [state for state, _ in groupby(samples)]
        if len(transitions) != 2 or transitions != [state for state, _ in groupby(expected)]:
            raise ValueError(f"unexpected {role} socket transitions: {transitions}")


def check_run(path: Path, case: str) -> None:
    check_queries(path)
    events = json.loads((path / "queue.json").read_text())
    log = (path / "client.log").read_text(errors="replace")
    if log.count(DIAGNOSTIC) != int(case == TIMEOUT):
        raise ValueError("unexpected retry timeout count")
    ops: list[tuple[Any, float]] = []
    markers: list[str] = []
    for stamp, args, reply in map(json.loads, (path / "client.jsonl").read_text().splitlines()):
        if args[:3] == ["ip", "link", "set"]:
            ops.append((args[3:], stamp))
        elif args == ["ip", "-6", "addr", "show", "dev", "c1", "scope", "global"]:
            if reply["ok"].strip():
                raise ValueError("candidate address survived")
            ops.append(("absent", stamp))
        elif args[:1] == ["marker"] and args[1] != "pause":
            if reply["ok"] != args[1]:
                raise ValueError("echo mismatch")
            ops.append(("echo", stamp))
            markers.append(args[1])
    journal = json.loads((path / "expectations.json").read_text())
    if markers != [e["Marker"] for e in journal if "Marker" in e]:
        raise ValueError("recovery marker transcript differs")
    before: list[Any] = [["c0", "up"]] + ["echo"] * 10 + [["c1", "up"]]
    removed: list[Any] = [["c1", "down"], "absent"]
    stay: list[Any] = ["echo"] * (1 if case == RETRY else 10)
    middle = {RETRY: stay, CANCEL: removed + stay + [["c2", "up"]],
              TIMEOUT: stay + removed + [["c2", "up"]]}[case]
    if [op for op, _ in ops] != before + middle + ["echo", ["c0", "down"]] + ["echo"] * 10:
        raise ValueError("unexpected recovery link or echo order")
    stamps = [round(t * 1e9) for _, t in ops]
    if not events or not stamps[11] < events[0]["InputNS"] < stamps[12]:
        raise ValueError("reply outside candidate window")
    if case == CANCEL and not all(stamps[13] < e["OutputNS"] < stamps[14] for e in events):
        raise ValueError("late reply outside release window")
    if case == TIMEOUT:
        observed = json.loads((path / "timeout.json").read_text())["observed_ns"]
        if not events[-1]["InputNS"] < observed < stamps[12]:
            raise ValueError("timeout outside suppression window")
