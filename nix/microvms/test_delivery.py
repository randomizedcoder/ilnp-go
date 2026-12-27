"""Table-driven tests for the private router's scheduled queue."""
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock

import delivery
import runner


class DeliveryTest(unittest.TestCase):
    def test_schedule(self) -> None:
        for case, moves, markers, barriers in [
            ("T09-T01", 0, 24, [(10, 0), (23, 0)]),
            ("MOVE-012", 1, 23, [(10, 0), (13, 1), (24, 1)]),
        ]:
            for nonce in (4, 12):
                with self.subTest(description=case, nonce=nonce, expected=barriers):
                    schedule = runner.path_schedule(case, "go", nonce, 17)
                    self.assertEqual(runner.resolve_scenario(schedule), schedule)
                    journal = [dict(Port=9002, Link=0, Marker=str(i)) for i in range(10)]
                    journal.append(dict(Port=9002, Link=0, Marker="first", Pair="second"))
                    if moves:
                        journal.extend([dict(Link=0, Set=[1, 0]), dict(Link=1, Port=9002, Marker="new"),
                                        dict(Link=1, Set=[1])])
                    else:
                        journal.extend([dict(Link=0, Port=9002, Marker=m) for m in ("delay", "drop")])
                    journal.extend(dict(Port=9002, Link=moves, Marker=str(i+20)) for i in range(10))
                    wire = dict(Flows=1, Exchanges=2*moves, Markers=markers)
                    runner.check_schedule(schedule, wire, journal)
                    self.assertEqual(delivery.barriers(case, journal), barriers)
                    journal[9], journal[10] = journal[10], journal[9]
                    with self.assertRaisesRegex(ValueError, "order"):
                        runner.check_schedule(schedule, wire, journal)

    def test_unsupported_actions(self) -> None:
        for case, index, change in [
            ("T09-T01", 1, dict(milliseconds=24)),
            ("T09-T01", 2, dict(link=1)),
            ("MOVE-012", 0, dict(action="drop")),
        ]:
            with self.subTest(description=change, expected="reject before boot"):
                schedule = runner.path_schedule(case, "go", 4, 17)
                schedule["events"][index].update(change)
                with self.assertRaisesRegex(ValueError, "events"):
                    runner.resolve_scenario(schedule)

    def test_cleanup(self) -> None:
        for error in (None, KeyboardInterrupt, RuntimeError):
            with self.subTest(description=error, expected="queue socket removed and journal closed"):
                with tempfile.TemporaryDirectory() as tmp:
                    out = Path(tmp)
                    path = out / "queued-rs"
                    try:
                        with delivery.link(tmp, out, delivery.REORDER) as queue:
                            self.assertTrue(path.is_socket())
                            if error:
                                raise error("stop")
                    except (RuntimeError, KeyboardInterrupt) as exc:
                        self.assertIs(type(exc), error)
                    self.assertTrue(queue.stopped.is_set())
                    self.assertFalse(path.exists())
                    self.assertEqual(json.loads((out / "queue.json").read_text()), [])

    def test_exercise(self) -> None:
        for reply, expected in [("corrupt", "echo mismatch"), (None, "incomplete queue exercise")]:
            with self.subTest(description=reply, expected=expected):
                client = Mock()
                client.call.side_effect = lambda op, marker, port: reply or marker
                with self.assertRaisesRegex(RuntimeError, expected):
                    delivery.Queue(delivery.REORDER).exercise(client, 9002, [])

    def test_passthrough(self) -> None:
        queue = delivery.Queue(delivery.CALIBRATE)
        seen: list[bytes] = []
        frame = bytes(14) + queue.first.encode()
        queue.forward(frame, seen.append)
        self.assertEqual(seen, [frame])
        self.assertEqual(queue.events, [])
