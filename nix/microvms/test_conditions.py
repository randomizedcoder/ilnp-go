"""Table-driven schedules and replay checks for T09 link conditions."""
import json
import tempfile
import unittest
from pathlib import Path
from typing import Any
from unittest.mock import patch

import conditions
import runner
from wire import Json, plan_rows


def journal(count: int) -> list[Json]:
    def marker(link: int, i: int) -> Json:
        return dict(Link=link, Port=9002, Marker=f"{i:032x}")

    return ([marker(0, i) for i in range(count)]
            + [dict(Link=0, Set=[1, 0]), marker(1, count), dict(Link=1, Set=[1])]
            + [marker(1, i) for i in range(count+1, count+11)])


def write_transcript(path: Path, count: int, times: list[float], controls: list[Any]) -> None:
    rows = journal(count)
    (path / "expectations.json").write_text(json.dumps(rows))
    echoes = [(t, ["marker", m, 9002], dict(ok=m))
              for t, m in zip(times, (e["Marker"] for e in rows if "Marker" in e), strict=True)]
    (path / "client.jsonl").write_text("".join(json.dumps(e) + "\n" for e in sorted(echoes + controls)))


class ConditionsTest(unittest.TestCase):
    def test_plan(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = plan_rows(plan.read_text(), ("| MOVE-010/", "| MOVE-011/", "| MOVE-014/"), 8)
        for case, count, field, ms in [
            ("MOVE-010", 20, "tentative_ms", 2000),
            ("MOVE-011/25ms", 10, "delay_ms", 25),
            ("MOVE-011/100ms", 10, "delay_ms", 100),
            ("MOVE-014", 10, "interrupt_ms", 250),
        ]:
            for size in (4, 12):
                row = rows.pop(conditions.key(case, size))
                with self.subTest(description=row["description"], expected=row["expected"], case=case, size=size):
                    schedule = runner.path_schedule(case, "go", size, 17)
                    self.assertEqual(runner.resolve_scenario(schedule), schedule)
                    self.assertEqual(schedule["events"], [{"action": "move", "to": 1, field: ms}])
                    wire = dict(Flows=1, Markers=count+11, Exchanges=2)
                    entries = journal(count)
                    runner.check_schedule(schedule, wire, entries)
                    self.assertEqual(conditions.barriers(case, entries)[-2:], [(count+2, 1), (count+13, 1)])
                    entries[count-1]["Link"] = 1
                    with self.assertRaisesRegex(ValueError, "order"):
                        runner.check_schedule(schedule, wire, entries)
                    schedule["events"][0][field] -= 1
                    with self.assertRaisesRegex(ValueError, "events"):
                        runner.resolve_scenario(schedule)
        self.assertFalse(rows)

    def test_ready(self) -> None:
        address = conditions.ADDRESS
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)
            for link in ("r0", "rs"):
                (path / f"blocked-{link}.pcap").write_bytes(b"prefix")
                (path / f"{link}.pcap").write_bytes(b"prefix-rest")
            for description, interval, flags, updates, expected in [
                ("exact lower boundary", 2, "tentative", 0, None),
                ("short observation", 1.999, "tentative", 0, "tentative interval"),
                ("already ready", 2, "", 0, "address state"),
                ("duplicate address", 2, "tentative dadfailed", 0, "address state"),
                ("early offer", 2, "tentative", 1, "pre-readiness"),
            ]:
                with self.subTest(description=description, expected=expected):
                    counts = dict(Updates=updates, Acks=0)
                    (path / "blocked.json").write_text(json.dumps(dict(r0=counts, rs=counts)))
                    write_transcript(path, 20, [*range(10), *(12+i/10 for i in range(10)), *range(15, 26)], [
                        (10, ["extend-dad"], dict(ok=4)),
                        (11, ["tentative", address], dict(ok=address+"/64 tentative")),
                        (11+interval, ["tentative", address], dict(ok=address+"/64 "+flags)),
                        (14, ["ready", "c1", address], dict(ok=address+"/64")),
                    ])
                    with patch("conditions.subprocess.check_output", return_value=json.dumps(counts)):
                        if expected:
                            with self.assertRaisesRegex(ValueError, expected):
                                conditions.check_ready(path, "trace")
                        else:
                            self.assertEqual(conditions.check_ready(path, "trace"), dict(tentative_seconds=interval))

    def test_queue_window(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)
            for description, case, starts, duration, first, expected in [
                ("exact delay", "MOVE-011/25ms", [10, 12], 25_000_000, 14, None),
                ("removed before cut", "MOVE-011/100ms", [10, 11], 100_000_000, 14, "overlap window"),
                ("exact echo deadline", "MOVE-014", [13], 250_000_000, 18, None),
                ("missed echo deadline", "MOVE-014", [13], 250_000_000, 18.001, "post-cut"),
                ("before cut", "MOVE-014", [11], 250_000_000, 14, "post-cut"),
                ("short interruption", "MOVE-014", [13], 249_999_999, 14, "short interval"),
                ("absent queue", "MOVE-014", [], 0, 14, "missing"),
            ]:
                with self.subTest(description=description, expected=expected):
                    write_transcript(path, 10, [*range(10), 10.5, first, *range(19, 28)],
                                     [(12, ["ip", "link", "set", "c0", "down"], dict(ok=""))])
                    events = [dict(InputNS=t*10**9, OutputNS=t*10**9+duration) for t in starts]
                    (path / "queue.json").write_text(json.dumps(events))
                    if expected:
                        with self.assertRaisesRegex(ValueError, expected):
                            conditions.check_queue(path, case)
                    else:
                        self.assertEqual(conditions.check_queue(path, case)["minimum_ns"], duration)

    def test_forward(self) -> None:
        marker = b"x"*32

        def frame(link: int, protocol: int, data: bytes = marker) -> bytes:
            ip = bytearray(132)
            ip[4:7] = bytes([0, 92, 60])
            ip[8:16] = bytes.fromhex("20010db8001000") + bytes([link])
            ip[40], ip[60] = protocol, 0x50
            ip[76:108] = data
            return bytes(12) + b"\x86\xdd" + bytes(ip)

        frames = [frame(0, 6), frame(1, 6, b"y"*32), frame(1, 58), frame(1, 6), frame(1, 6)]
        for case, ordinals, seconds in [("MOVE-011/25ms", [2, 3], .025), ("MOVE-014", [4], .25)]:
            with self.subTest(description=case, expected=ordinals), patch("conditions.time.sleep") as sleep:
                queue = conditions.Forward(case)
                queue.marker = marker
                sent: list[bytes] = []
                for packet in frames:
                    queue.forward(packet, sent.append)
                self.assertEqual(sent, frames)
                self.assertEqual([e["Ordinal"] for e in queue.events], ordinals)
                self.assertEqual([call.args[0] for call in sleep.call_args_list], [seconds]*len(ordinals))
