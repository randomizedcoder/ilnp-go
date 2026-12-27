"""T09 address readiness, candidate delay and post-cut interruption."""
import base64
import json
import subprocess
import threading
import time
from collections.abc import Callable
from pathlib import Path
from typing import TYPE_CHECKING, Any

import recovery

if TYPE_CHECKING:
    from runner import Guest

type Json = dict[str, Any]
type Record = list[Any]  # [seconds, arguments, reply]
type Send = Callable[[bytes], None]

READY = "MOVE-010"
DELAYS = {"MOVE-011/25ms": 25, "MOVE-011/100ms": 100}
INTERRUPT = "MOVE-014"
QUEUED = {*DELAYS, INTERRUPT}
CASES = {case: [0, 1] for case in (READY, *DELAYS, INTERRUPT)}
ADDRESS = "2001:db8:10:1:14:4fff:ff20:ee65"


def key(case: str, size: int) -> str:
    name, _, suffix = case.partition("/")
    return f"{name}/go-{size}" + (f"-{suffix}" if suffix else "")


def action(case: str) -> Json:
    if case == READY:
        return dict(action="move", to=1, tentative_ms=2000)
    if case == INTERRUPT:
        return dict(action="move", to=1, interrupt_ms=250)
    return dict(action="move", to=1, delay_ms=DELAYS[case])


def barriers(case: str, entries: list[Json]) -> list[tuple[int, int]]:
    count = 20 if case == READY else 10
    expected = [0] * count + [(0, [1, 0]), 1, (1, [1])] + [1] * 10
    if [(e["Link"], e["Set"]) if "Set" in e else e["Link"] for e in entries] != expected:
        raise ValueError("wrong order of condition markers or locator updates")
    positions = [(10, 0)]
    if case == READY:
        positions.append((20, 0))
    return positions + [(count + 2, 1), (count + 13, 1)]


def tentative(client: Guest, markers: Callable[[int, int], None], snapshot: Callable[[], None]) -> None:
    # Both observations refer to the same global address. Periodic probe
    # ticks continue throughout the interval between the two samples.
    client.call("tentative", ADDRESS)
    markers(0, 10)
    time.sleep(2)
    snapshot()
    client.call("tentative", ADDRESS)


def check_run(path: Path, case: str, trace: str | Path) -> Json:
    recovery.check_queries(path)
    if case == READY:
        return check_ready(path, trace)
    return check_queue(path, case)


def transcript(path: Path) -> tuple[list[Record], list[float]]:
    entries = [json.loads(line) for line in (path / "client.jsonl").read_text().splitlines()]
    if any(a[0] >= b[0] for a, b in zip(entries, entries[1:])):
        raise ValueError("out-of-order client transcript")
    journal = json.loads((path / "expectations.json").read_text())
    marked = [(t, args[1]) for t, args, reply in entries
              if args[:1] == ["marker"] and args[1] == reply["ok"]]
    if [m for _, m in marked] != [e["Marker"] for e in journal if "Marker" in e]:
        raise ValueError("wrong marker transcript")
    return entries, [t for t, _ in marked]


def check_ready(path: Path, trace: str | Path) -> Json:
    for link in ("r0", "rs"):
        prefix = (path / f"blocked-{link}.pcap").read_bytes()
        counts = json.loads(subprocess.check_output([trace], input=prefix, timeout=5))
        if (not (path / f"{link}.pcap").read_bytes().startswith(prefix)
                or counts != json.loads((path / "blocked.json").read_text())[link]
                or counts["Updates"] or counts["Acks"]):
            raise ValueError(f"unexpected pre-readiness traffic on {link}")
    entries, echoes = transcript(path)
    stamps: list[tuple[str, float]] = []
    for t, args, reply in entries:
        if args == ["extend-dad"] and reply["ok"] == 4:
            stamps.append(("extend", t))
        elif args == ["tentative", ADDRESS] or args == ["ready", "c1", ADDRESS]:
            flags = reply["ok"].split()
            if (ADDRESS + "/64" not in flags or "dadfailed" in flags or "deprecated" in flags
                    or ("tentative" in flags) != (args[0] == "tentative")):
                raise ValueError("wrong address state on B")
            stamps.append((args[0], t))
    if [op for op, _ in stamps] != ["extend", "tentative", "tentative", "ready"]:
        raise ValueError("missing address observations")
    extended, start, end, ready = (t for _, t in stamps)
    if not echoes[9] < extended < start < echoes[10] < echoes[19] < end < ready < echoes[20] or end - start < 2:
        raise ValueError("missing tentative interval around A echoes")
    return dict(tentative_seconds=end - start)


class Forward:
    """FIFO on the sole forward connection from rs to s0."""

    source = "rs"
    target = "s0"

    def __init__(self, case: str) -> None:
        self.case = case
        self.events: list[Json] = []
        self.entered = 0
        self.candidate = 1
        self.delay: int | None = DELAYS.get(case)
        self.marker: bytes | None = None
        self.stopped = threading.Event()
        self.error: Exception | None = None

    def arm(self, event: Json) -> None:
        # Arm before the candidate is brought up. The preceding move's
        # withdrawal has already been acknowledged on the same FIFO.
        self.candidate = event["to"]
        self.delay = event.get("delay_ms")

    def forward(self, frame: bytes, send: Send) -> None:
        if frame[12:14] != b"\x86\xdd" or frame[20] != 60:
            send(frame)
            return
        ip = frame[14:54 + int.from_bytes(frame[18:20])]
        self.entered += 1
        if int.from_bytes(ip[8:16]) != 0x20010DB800100000 + self.candidate:
            send(frame)
            return
        # B sends its single-locator withdrawal after the cut. Delay
        # through that packet, then let all post-withdrawal data pass.
        if self.delay:
            ms = self.delay
            if ip[40] == 58:
                self.delay = None
        elif self.case == INTERRUPT and self.marker and not self.events and ip[40] == 6:
            tcp = ip[40 + 8 * (ip[41] + 1):]
            data = tcp[4 * (tcp[12] >> 4):]
            if len(data) != 64 or data[8:40] != self.marker:
                send(frame)
                return
            # Hold the first post-cut marker and everything behind it,
            # including any retransmission, for one bounded interval.
            ms = 250
        else:
            send(frame)
            return
        event = dict(Action="interrupt" if self.case == INTERRUPT else "delay", Ingress="rs",
                     Ordinal=self.entered, Packet=base64.b64encode(ip).decode(), InputNS=time.monotonic_ns(),
                     OutputNS=0, Delivered=0)
        self.events.append(event)
        time.sleep(ms / 1000)
        send(frame)
        event.update(OutputNS=time.monotonic_ns(), Delivered=self.entered)


def check_queue(path: Path, case: str) -> Json:
    events = json.loads((path / "queue.json").read_text())
    ms = DELAYS.get(case, 250)
    durations = [e["OutputNS"] - e["InputNS"] for e in events]
    if not durations or min(durations) < ms * 1_000_000:
        raise ValueError("missing or short interval on B")
    entries, echoes = transcript(path)
    cut, = [t for t, args, _ in entries if args == ["ip", "link", "set", "c0", "down"]]
    overlap, first = echoes[10:12]
    if not overlap < cut < first:
        raise ValueError("wrong cut order")
    start, end = events[0]["InputNS"] / 1e9, events[-1]["OutputNS"] / 1e9
    if case == INTERRUPT:
        if not cut < start < end < first or first - start > 5:
            raise ValueError("interruption outside post-cut echo window")
    elif not start < events[0]["OutputNS"] / 1e9 < overlap < cut < end < first:
        raise ValueError("delay outside overlap window")
    return dict(packets=len(events), minimum_ns=min(durations), maximum_ns=max(durations))
