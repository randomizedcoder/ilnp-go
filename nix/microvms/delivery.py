"""One-way queues on the private QEMU fixed segment for T09."""
import base64
import json
import secrets
import socket
import threading
import time
from collections.abc import Callable, Iterator
from contextlib import contextmanager
from pathlib import Path
from typing import TYPE_CHECKING, Any, cast

import conditions
import late_echo
import recovery
import soak

if TYPE_CHECKING:
    from runner import Guest

type Json = dict[str, Any]
type Send = Callable[[bytes], None]
type LinkQueue = conditions.Forward | recovery.Replies | Queue | late_echo.Echoes

CALIBRATE = "T09-T01"
REORDER = "MOVE-012"
CASES = {CALIBRATE: [0], REORDER: [0, 1]}


def actions(case: str) -> list[Json]:
    pair = [dict(action="reorder", link=0)]
    if case == CALIBRATE:
        return pair + [dict(action="delay", link=0, milliseconds=25), dict(action="drop", link=0)]
    return pair + [dict(action="move", to=1)]


def barriers(case: str, entries: list[Json]) -> list[tuple[int, int]]:
    positions = [(10, 0)]
    expected: list[Any] = [0] * 10 + ["pair"]
    if case == CALIBRATE:
        expected.extend([0] * 12)
        positions.append((23, 0))
    else:
        expected.extend([(0, [1, 0]), 1, (1, [1])] + [1] * 10)
        positions.extend([(13, 1), (24, 1)])
    observed = [(e["Link"], e["Set"]) if "Set" in e else
                "pair" if e.get("Pair") and e["Link"] == 0 else e["Link"] for e in entries]
    if observed != expected:
        raise ValueError("wrong delivery schedule or marker order")
    return positions


class Queue:
    """Only the named probe records in this run can trigger an action.

    The reverse path stays directly connected. The four access interfaces
    and rs are captured before this queue, s0 after it.
    """

    source = "rs"
    target = "s0"

    def __init__(self, case: str) -> None:
        self.case = case
        self.first, self.second, self.delay, self.drop = [secrets.token_hex(16) for _ in range(4)]
        self.events: list[Json] = []
        self.held: bytes | None = None
        self.entered = self.sent = 0
        self.stopped = threading.Event()
        self.error: Exception | None = None

    def exercise(self, client: Guest, port: int, entries: list[Json]) -> None:
        commands = [(f"pair {self.first} {self.second}", dict(Marker=self.first, Pair=self.second))]
        if self.case == CALIBRATE:
            commands.extend((m, dict(Marker=m)) for m in (self.delay, self.drop))
        for command, fields in commands:
            if client.call("marker", command, port) != command:
                raise RuntimeError("queue exercise echo mismatch")
            entries.append(dict(Link=0, Port=port, **fields))
        if self.held or len(self.events) != (4 if self.case == CALIBRATE else 2):
            raise RuntimeError("incomplete queue exercise")

    def forward(self, frame: bytes, send: Send) -> None:
        # QEMU Ethernet without VLANs. The independent Go decoder checks
        # packet lengths, TCP checksums, nonce, direction and marker offsets.
        if frame[12:14] != b"\x86\xdd" or frame[20] != 60:
            send(frame)
            return
        ip = frame[14:54 + int.from_bytes(frame[18:20])]
        self.entered += 1
        action: str | None = None
        if ip[40] == 6:
            tcp = ip[40 + 8 * (ip[41] + 1):]
            data = tcp[4 * (tcp[12] >> 4):]
            if len(data) == 64:
                marker = data[8:40]
                index = len(self.events)
                if index == 0 and marker == self.first.encode():
                    action = "hold"
                elif index == 1 and marker == self.second.encode():
                    action = "pass"
                elif self.case == CALIBRATE:
                    if index == 2 and marker == self.delay.encode():
                        action = "delay"
                    elif index == 3 and marker == self.drop.encode():
                        action = "drop"
        if not action:
            send(frame)
            self.sent += 1
            return
        event = dict(Action=action, Ingress="r0", Ordinal=self.entered, Packet=base64.b64encode(ip).decode(),
                     InputNS=time.monotonic_ns(), OutputNS=0, Delivered=0)
        self.events.append(event)
        if action == "hold":
            self.held = frame
            return
        if action == "drop":
            return
        if action == "delay":
            time.sleep(.025)
        self.deliver(frame, event, send)
        if action == "pass":
            self.deliver(cast(bytes, self.held), self.events[0], send)
            self.held = None

    def deliver(self, frame: bytes, event: Json, send: Send) -> None:
        send(frame)
        self.sent += 1
        event.update(OutputNS=time.monotonic_ns(), Delivered=self.sent)


def serve(queue: LinkQueue, sock: socket.socket, target: str) -> None:
    def send(data: bytes) -> None:
        sock.sendto(data, target)

    try:
        while not queue.stopped.is_set():
            if isinstance(queue, recovery.Replies):
                queue.flush(send)
            try:
                frame = sock.recv(65536)
            except TimeoutError:
                continue
            queue.forward(frame, send)
    except Exception as exc:
        queue.error = exc


@contextmanager
def link(tmp: str | Path, out: Path, case: str) -> Iterator[LinkQueue]:
    queue: LinkQueue
    if case == late_echo.CASE:
        queue = late_echo.Echoes(case)
    elif case in conditions.QUEUED or case == soak.SEEDED:
        queue = conditions.Forward(case)
    elif case in recovery.CASES:
        queue = recovery.Replies(case)
    else:
        queue = Queue(case)
    path = Path(tmp) / ("queued-" + queue.source)
    with socket.socket(socket.AF_UNIX, socket.SOCK_DGRAM) as sock:
        sock.bind(str(path))
        sock.settimeout(.05)
        worker = threading.Thread(target=serve, args=(queue, sock, str(Path(tmp) / queue.target)))
        worker.start()
        try:
            yield queue
        finally:
            queue.stopped.set()
            worker.join()
            path.unlink()
            (out / "queue.json").write_text(json.dumps(queue.events, indent=2) + "\n")
            if queue.error:
                raise queue.error
