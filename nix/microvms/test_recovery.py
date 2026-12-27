"""Host fixtures for T09 locator reply recovery."""
import json
import tempfile
import unittest
from pathlib import Path

import delivery
import recovery
import runner
from wire import Json, plan_rows


def journal(case: str) -> list[Json]:
    target = 1 if case == recovery.RETRY else 2
    rows: list[Json] = []

    def echo(link: int, count: int) -> None:
        for _ in range(count):
            rows.append(dict(Link=link, Marker=str(len(rows)), Port=9002))

    echo(0, 10)
    if case == recovery.CANCEL:
        rows.append(dict(Link=0, Set=[1, 0]))
    echo(0, 1 if target == 1 else 10)
    rows.append(dict(Link=0, Set=[target, 0]))
    echo(target, 1)
    rows.append(dict(Link=target, Set=[target]))
    echo(target, 10)
    return rows


class RecoveryTest(unittest.TestCase):
    def test_plan(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = plan_rows(plan.read_text(), ("| MOVE-007/", "| MOVE-008/", "| MOVE-013/"), 10)
        for case, exchanges, markers, stay in [
            ("MOVE-007", 3, 31, 21), ("MOVE-008", 2, 22, 11), ("MOVE-013", 2, 31, 20)
        ]:
            for probe in runner.probes(case):
                for size in (4, 12):
                    row = rows.pop(f"{case}/{probe}-{size}")
                    with self.subTest(description=row["description"], expected=row["expected"], probe=probe, size=size):
                        schedule = runner.path_schedule(case, probe, size, 17)
                        self.assertEqual(runner.resolve_scenario(schedule), schedule)
                        self.assertEqual(schedule["expect"]["moves"], 1)
                        wire = dict(Flows=1, Markers=markers, Exchanges=exchanges)
                        entries = journal(case)
                        runner.check_schedule(schedule, wire, entries)
                        self.assertEqual(recovery.barriers(case, entries)[1], (stay, 0))
                        entries[stay-1]["Link"] = 1
                        with self.assertRaisesRegex(ValueError, "recovery order"):
                            runner.check_schedule(schedule, wire, entries)
        self.assertFalse(rows)

    def test_schedule(self) -> None:
        for case, description, field, value in [
            ("MOVE-007", "pass reply immediately", "hold_replies", False),
            ("MOVE-008", "drop the retry too", "drop_replies", 2),
            ("MOVE-013", "end one short of timeout", "drop_replies", 4),
            ("MOVE-013", "exceed retry limit", "drop_replies", 6),
        ]:
            with self.subTest(description=description, expected="reject before boot"):
                schedule = runner.path_schedule(case, "go", 4, 17)
                schedule["events"][0][field] = value
                with self.assertRaisesRegex(ValueError, "events"):
                    runner.resolve_scenario(schedule)

    def test_transitions(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp)
            states = [dict(role=role, sockets={"1": ["4", link, "d"]})
                      for role in ("client", "server") for link in ("a", "c")]
            (path / "queries.jsonl").write_text("".join(json.dumps(q) + "\n" for q in states))
            for description, links, expected in [
                ("single move including periodic samples", "aaccc", None),
                ("brief cancelled path", "abac", "transitions"),
                ("revert after switch", "aca", "transitions"),
                ("no move", "aa", "transitions"),
            ]:
                with self.subTest(description=description, expected=expected):
                    for role in ("client", "server"):
                        (path / f"{role}.log").write_text("".join(
                            f"cookie=1 nonce_size=4 local={link} peer=d\n" for link in links))
                    if expected:
                        with self.assertRaisesRegex(ValueError, expected):
                            recovery.check_queries(path)
                    else:
                        recovery.check_queries(path)

    def test_cleanup(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            with self.assertRaises(KeyboardInterrupt):
                with delivery.link(tmp, out, recovery.CANCEL) as queue:
                    self.assertTrue((out / "queued-s0").is_socket())
                    self.assertEqual(queue.target, "rs")
                    raise KeyboardInterrupt
            self.assertFalse((out / "queued-s0").exists())
            self.assertTrue(queue.stopped.is_set())
            self.assertEqual(json.loads((out / "queue.json").read_text()), [])
