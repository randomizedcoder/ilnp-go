"""Host fixtures for the upper and lower T08 path boundaries."""
import unittest
from collections.abc import Iterable
from pathlib import Path
from typing import Any

import path_matrix
import runner
from wire import Json, plan_rows


def evidence(case: str) -> list[Json]:
    journal: list[Json] = []

    def echoes(link: int) -> None:
        for _ in range(10):
            journal.append(dict(Port=9002, Marker=str(len(journal)), Link=link))

    echoes(0)
    if case == "MOVE-006":
        for via, locators in [(0, [1, 0]), (1, [2, 0, 1]), (2, [3, 0, 1, 2]),
                              (3, [3, 1, 2]), (3, [3, 2]), (3, [3])]:
            journal.append(dict(Link=via, Set=locators))
            echoes(locators[0])
    else:
        echoes(0)
    return journal


def link_changes(changes: Iterable[tuple[int, str]]) -> list[Any]:
    return [(t, ["ip", "link", "set", f"c{i}", state], {"ok": ""})
            for t, (i, state) in enumerate(changes)]


class OverlapTest(unittest.TestCase):
    def test_plan(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = plan_rows(plan.read_text(), ("| MOVE-006/", "| MOVE-009/"), 4)
        for case, moves, markers in [("MOVE-006", 3, 70), ("MOVE-009", 0, 20)]:
            for nonce in (4, 12):
                row = rows[f"{case}/go-{nonce}"]
                with self.subTest(nonce=nonce, description=row["description"], expected=row["expected"]):
                    schedule = runner.path_schedule(case, "go", nonce, 17)
                    self.assertEqual(runner.resolve_scenario(schedule), schedule)
                    self.assertEqual(schedule["expect"]["moves"], moves)
                    wire = dict(Flows=1, Markers=markers, Exchanges=2*moves)
                    runner.check_schedule(schedule, wire, evidence(case))

    def test_schedule_before_boot(self) -> None:
        for description, case, event, edit in [
            ("premature cut", "MOVE-006", 1, dict(action="withdraw")),
            ("incomplete full set", "MOVE-006", 2, dict(locators=[3, 2])),
            ("remove newest link", "MOVE-006", 3, dict(link=3)),
            ("short stationary period", "MOVE-009", 0, dict(seconds=19)),
        ]:
            with self.subTest(description=description, expected="reject before boot"):
                schedule = runner.path_schedule(case, "go", 4, 17)
                schedule["events"][event].update(edit)
                with self.assertRaisesRegex(ValueError, "events"):
                    runner.resolve_scenario(schedule)

    def test_order_despite_correct_totals(self) -> None:
        schedule = runner.path_schedule("MOVE-006", "go", 12, 17)
        table: list[tuple[str, int, Json]] = [
            ("update on new path", 10, dict(Link=1)),
            ("old path data after ACK", 11, dict(Link=0)),
            ("wrong leading locator", 21, dict(Set=[0, 2, 1])),
            ("omitted middle locator", 32, dict(Set=[3, 0, 2])),
            ("withdrawn locator returns", 43, dict(Set=[3, 0, 2])),
            ("extra locator at finish", 65, dict(Set=[3, 2])),
        ]
        for description, index, change in table:
            with self.subTest(description=description, expected="reject journal"):
                journal = evidence("MOVE-006")
                journal[index].update(change)
                with self.assertRaisesRegex(ValueError, "order"):
                    runner.check_schedule(schedule, dict(Flows=1, Markers=70, Exchanges=6), journal)

    def test_overlap_capture(self) -> None:
        ups = [(i, "up") for i in range(4)]
        downs = [(i, "down") for i in range(3)]
        for description, changes, updates, expected in [
            ("all links retained", ups + downs, 6, None),
            ("premature cut", ups[:2] + downs[:1] + ups[2:] + downs[1:], 6, "link changes"),
            ("last withdrawal missing", ups + downs[:2], 6, "link changes"),
            ("unanswered update", ups + downs, 7, "locator traffic"),
        ]:
            with self.subTest(description=description, expected=expected):
                args = ("MOVE-006", dict(Updates=updates, Acks=6), link_changes(changes))
                if expected is None:
                    path_matrix.check_capture(*args)
                else:
                    with self.assertRaisesRegex(ValueError, expected):
                        path_matrix.check_capture(*args)

    def test_stationary_capture(self) -> None:
        for description, duration, updates, acks, expected in [
            ("exact lower limit", 20, 0, 0, None),
            ("one millisecond short", 19.999, 0, 0, "interval"),
            ("unanswered offer", 20, 1, 0, "locator traffic"),
            ("unexpected ACK", 20, 0, 1, "locator traffic"),
        ]:
            with self.subTest(description=description, expected=expected):
                transcript = link_changes([(0, "up")])
                transcript.extend((1 if i < 10 else 1 + duration, ["marker", str(i), 9002], {"ok": str(i)})
                                  for i in range(20))
                args = ("MOVE-009", dict(Updates=updates, Acks=acks), transcript)
                if expected is None:
                    path_matrix.check_capture(*args)
                else:
                    with self.assertRaisesRegex(ValueError, expected):
                        path_matrix.check_capture(*args)


class PathReportTest(unittest.TestCase):
    def test_matrix(self) -> None:
        import path_report
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows, schedules = path_report.variants(plan.read_text())
        self.assertEqual(len(rows), 16)
        self.assertEqual(sum(mode == "overlap" for mode, _ in schedules.values()), 4)
        for key, (_, schedule) in schedules.items():
            with self.subTest(description=rows[key]["description"], expected=rows[key]["expected"]):
                self.assertEqual(runner.resolve_scenario(schedule), schedule)

    def test_query_positions(self) -> None:
        for case, expected in [
            ("MOVE-006", [(10, 0), (21, 1), (32, 2), (43, 3), (54, 3), (65, 3), (76, 3)]),
            ("MOVE-009", [(10, 0), (20, 0)]),
        ]:
            with self.subTest(description=case, expected=expected):
                schedule = runner.path_schedule(case, "go", 4, 17)
                self.assertEqual(path_matrix.barriers(schedule, evidence(case)), expected)
