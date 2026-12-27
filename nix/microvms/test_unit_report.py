"""Table-driven coverage checks for the T12 unit target."""
import unittest
from pathlib import Path

import runner
import unit_report
from wire import Json

PLAN = (Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md").read_text()


class UnitReportTest(unittest.TestCase):
    def setUp(self) -> None:
        self.passed = {role: list(runner.KUNIT_CASES) for role in ("client", "server")}
        self.events: list[Json] = []
        for case, row in unit_report.rows(PLAN).items():
            if "Go" in row["layers"]:
                package = ("" if case.startswith("NID-004") else "/internal/ilnpwire" if case.startswith("TRACE-")
                           else "/ilnpnet" if case.startswith("GO-") else "/ilnpv6")
                self.events.append(dict(Action="pass", Package=unit_report.MODULE + package,
                                        Test="TestExample/" + case, Elapsed=0))

    def test_layers(self) -> None:
        data = unit_report.reconcile(PLAN, self.events, self.passed)
        rows = {r["id"]: r for r in data["variants"]}
        self.assertEqual(len(rows), 170)
        self.assertEqual({k: r["pending"] for k, r in rows.items() if r["pending"]},
                         {"NID-003": ["KVM"], "NETNS-001": ["Namespace"]})
        self.assertEqual(rows["NETNS-001"]["observed"]["KUnit"]["server"], "ilnp_test_isolation")
        for layer, expected in [("Go", 77), ("KUnit", 121)]:
            with self.subTest(description=layer, expected=expected):
                self.assertEqual(sum(layer in r["observed"] for r in rows.values()), expected)

    def test_missing_and_duplicate(self) -> None:
        first, *rest = self.events
        for description, events, expected in [
            ("missing first", rest, "missing Go results"),
            ("missing last", self.events[:-1], "missing Go results"),
            ("duplicate", self.events + [first], "unexpected Go result"),
            ("repeated Go name", self.events + [dict(first, Test=first["Test"] + "#01")], "unexpected Go result"),
            ("skip", [dict(first, Action="skip"), *rest], "unexpected Go result"),
            ("failure", [dict(first, Action="fail"), *rest], "unexpected Go result"),
            ("wrong package", [dict(first, Package="elsewhere"), *rest], "unexpected Go result"),
        ]:
            with self.subTest(description=description, expected=expected):
                with self.assertRaisesRegex(ValueError, expected):
                    unit_report.reconcile(PLAN, events, self.passed)

    def test_boot_coverage(self) -> None:
        for role in self.passed:
            for index in (0, -1):
                with self.subTest(description=f"{role} missing {index}", expected="reject incomplete suite"):
                    passed = self.passed[role].copy()
                    passed.pop(index)
                    with self.assertRaisesRegex(ValueError, "KUnit"):
                        unit_report.reconcile(PLAN, self.events, {**self.passed, role: passed})
