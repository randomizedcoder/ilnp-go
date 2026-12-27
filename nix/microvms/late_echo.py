"""Hold an old-locator TCP echo until after the Locator Update ACK."""
import hashlib
import json
import threading
import time
from collections.abc import Callable
from pathlib import Path
from typing import Any

type Json = dict[str, Any]
type Send = Callable[[bytes], None]

CASE = "REG-001"
SERVER_PORT = 9002
RELEASE_DELAY_S = 0.05


class Echoes:
    source = "s0"
    target = "rs"

    def __init__(self, case: str) -> None:
        if case != CASE:
            raise ValueError(case)
        self.stopped = threading.Event()
        self.armed = threading.Event()
        self.error: Exception | None = None
        self.events: list[Json] = []
        self.frames: list[bytes] = []

    def forward(self, frame: bytes, send: Send) -> None:
        if not self.armed.is_set() or len(frame) < 62 or frame[12:14] != b"\x86\xdd":
            send(frame)
            return
        ip = frame[14:]
        if ip[6] != 60:
            send(frame)
            return
        header_len = 40 + 8 * (ip[41] + 1)
        if len(ip) < header_len + 8:
            send(frame)
            return
        body = ip[header_len:]
        if ip[40] == 6 and len(body) >= 20 and int.from_bytes(body[:2], "big") == SERVER_PORT:
            tcp_len = 4 * (body[12] >> 4)
            if tcp_len >= 20 and len(body[tcp_len:]) == 64:
                self.frames.append(frame)
                self.events.append(dict(action="held", time_ns=time.monotonic_ns(),
                                        sequence=int.from_bytes(body[4:8], "big"),
                                        sha256=hashlib.sha256(frame).hexdigest()))
                return
        send(frame)
        if ip[40] == 58 and len(body) >= 6 and body[0] == 156 and body[4] == 2:
            self.events.append(dict(action="ack", time_ns=time.monotonic_ns()))
            self.armed.clear()
            time.sleep(RELEASE_DELAY_S)
            for held in self.frames:
                send(held)
            self.events.append(dict(action="released", time_ns=time.monotonic_ns(),
                                    count=len(self.frames)))
            self.frames.clear()


def check_run(out: Path) -> Json:
    events: list[Json] = json.loads((out / "queue.json").read_text())
    held = [event for event in events if event.get("action") == "held"]
    if not held or [event.get("action") for event in events] != (
            ["held"] * len(held) + ["ack", "released"]):
        raise ValueError("late echo was not held until the LU ACK")
    ack, released = events[-2:]
    if (len({event["sequence"] for event in held}) != 1 or
            released["count"] != len(held) or
            released["time_ns"] - ack["time_ns"] < 40_000_000 or
            ack["time_ns"] <= held[-1]["time_ns"]):
        raise ValueError("late echo release count, sequence or time mismatch")
    return dict(held=len(held), sequence=held[0]["sequence"],
                ack_to_release_ms=(released["time_ns"] - ack["time_ns"]) / 1_000_000)
