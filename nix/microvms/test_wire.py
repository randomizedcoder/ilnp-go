"""Host checks for the T02 cross-layer report."""
import unittest
from pathlib import Path

import runner
import wire


class WireTest(unittest.TestCase):
    def setUp(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        self.rows = wire.plan_rows(plan.read_text())
        self.events = [{"Test": "TestExample/" + case, "Action": "pass", "Package": "example"}
                       for case, row in self.rows.items() if "Go" in row["layers"]]
        self.result: wire.Json = {
            "pass": True, "mode": "c-handover", "nonce_size": "12",
            "wire": {"Flows": 1, "Markers": 21, "Exchanges": 2},
            "kunit": {"passed": {role: list(runner.KUNIT_CASES) for role in ("client", "server")}},
        }

    def report(self) -> list[wire.Json]:
        return list(wire.reconcile(self.rows, self.events, self.result))

    def test_plan_agrees_with_kernel_manifest(self) -> None:
        report = self.report()
        self.assertEqual(len(report), 51)
        self.assertEqual(len(self.events), 45)
        self.assertEqual(sum("KUnit" in row["layers"] for row in report), 34)

    def test_go_skip(self) -> None:
        self.events[0]["Action"] = "skip"
        with self.assertRaisesRegex(ValueError, "WIRE-001/4"):
            self.report()

    def test_missing_layer(self) -> None:
        self.result["kunit"]["passed"]["server"].remove("NID-003")
        with self.assertRaisesRegex(ValueError, "KUnit/server.*NID-003"):
            self.report()

    def test_wrong_marker_count(self) -> None:
        self.result["wire"]["Markers"] = 20
        with self.assertRaisesRegex(ValueError, "unexpected C handover"):
            self.report()
