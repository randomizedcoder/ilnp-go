"""Table-driven checks for the post-ACK old-locator echo queue."""
import json
import tempfile
import unittest
from pathlib import Path
from typing import Any

import late_echo

type Json = dict[str, Any]


def packet(protocol: int, payload: bytes = b"") -> bytes:
    body = bytearray(20 + len(payload) if protocol == 6 else 8)
    if protocol == 6:
        body[:2] = (9002).to_bytes(2, "big")
        body[4:8] = (101).to_bytes(4, "big")
        body[12] = 0x50
        body[20:] = payload
    else:
        body[0] = 156
        body[4:6] = b"\x02\x02"
    ip = bytearray(40 + 16 + len(body))
    ip[0] = 0x60
    ip[6] = 60
    ip[40] = protocol
    ip[41] = 1
    ip[56:] = body
    ethernet = bytearray(14)
    ethernet[12:14] = b"\x86\xdd"
    return bytes(ethernet + ip)


class LateEchoTest(unittest.TestCase):
    def test_forward(self) -> None:
        queue = late_echo.Echoes(late_echo.CASE)
        sent: list[bytes] = []
        echo = packet(6, b"a" * 64)
        ack = packet(58)
        queue.armed.set()
        queue.forward(echo, sent.append)
        self.assertEqual(sent, [], "old-locator echo must stay queued")
        queue.forward(ack, sent.append)
        self.assertEqual(sent, [ack, echo], "ACK must pass before queued echo")
        self.assertEqual([event["action"] for event in queue.events], ["held", "ack", "released"])

    def test_report_cases(self) -> None:
        held: Json = dict(action="held", time_ns=1, sequence=101, sha256="0" * 64)
        ack: Json = dict(action="ack", time_ns=2)
        released: Json = dict(action="released", time_ns=50_000_002, count=1)
        cases: list[dict[str, Any]] = [
            dict(description="positive one delayed echo", events=[held, ack, released], expected="pass"),
            dict(description="negative ACK before echo", events=[ack, held, released], expected="ValueError"),
            dict(description="lower boundary no held echo", events=[ack, released], expected="ValueError"),
            dict(description="corner retransmission of one sequence", events=[held, held, ack,
                 dict(released, count=2)], expected="pass"),
            dict(description="corner another TCP sequence", events=[held, dict(held, sequence=102), ack,
                 dict(released, count=2)], expected="ValueError"),
            dict(description="negative early release", events=[held, ack,
                 dict(released, time_ns=2)], expected="ValueError"),
            dict(description="upper boundary missing release", events=[held, ack], expected="ValueError"),
        ]
        for case in cases:
            with self.subTest(description=case["description"], expected=case["expected"]):
                with tempfile.TemporaryDirectory() as directory:
                    out = Path(directory)
                    (out / "queue.json").write_text(json.dumps(case["events"]))
                    if case["expected"] == "pass":
                        self.assertEqual(late_echo.check_run(out)["held"],
                                         sum(event["action"] == "held" for event in case["events"]))
                    else:
                        with self.assertRaises(ValueError):
                            late_echo.check_run(out)
