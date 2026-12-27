"""Host-only checks of the T04 cross-run evidence."""
import json
import tempfile
import unittest
from pathlib import Path

import locators
import runner
import wire


class LocatorTest(unittest.TestCase):
    def setUp(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        self.rows = wire.plan_rows(plan.read_text(), ("| LOC-", "| LU-", "| TIME-"), 73)
        root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.move, self.timeout = root / "handover", root / "timeout"
        for path, mode, nonce, markers, exchanges, steps in (
                (self.move, "c-handover", "12", 21, 2, [(0, 10), (1, 12), (1, 23)]),
                (self.timeout, "c-timeout", "4", 20, 0, [(0, 10), (0, 20)])):
            path.mkdir()
            result = {
                "pass": True, "mode": mode, "nonce_size": nonce, "kernel": "kernel",
                "wire": {"Flows": 1, "Markers": markers, "Exchanges": exchanges, "Packets": 308},
                "kunit": {"passed": {role: runner.KUNIT_CASES for role in ("client", "server")}},
            }
            (path / "result.json").write_text(json.dumps(result))
            (path / "queries.jsonl").write_text("".join(
                json.dumps(dict(role=role, link=link, barrier=barrier)) + "\n"
                for link, barrier in steps for role in ("client", "server")))
        (self.move / "client.log").write_text(
            "[ 4.1] ILNP committed local=2001:db8:10:1:14:4fff:ff20:ee65 advertised=2 pending=0\n"
            "[ 5.2] ILNP committed local=2001:db8:10:1:14:4fff:ff20:ee65 advertised=1 pending=0\n")
        (self.timeout / "client.log").write_text("[ 9.1] ILNP locator update timed out\n")
        (self.timeout / "timeout.json").write_text(json.dumps({"Updates": 5, "Acks": 0, "Packets": 308}))

    def report(self) -> list[wire.Json]:
        return list(locators.reconcile(self.rows, self.move, self.timeout))

    def test_all_layers(self) -> None:
        report = self.report()
        self.assertEqual(len(report), 73)
        self.assertEqual(sum(len(row["observed"]) == 4 for row in report), 71)

    def test_missing_or_duplicate_tick(self) -> None:
        path = self.timeout / "result.json"
        original = path.read_text()
        for duplicate in (False, True):
            with self.subTest(duplicate=duplicate):
                result = json.loads(original)
                cases = result["kunit"]["passed"]["server"]
                if duplicate:
                    cases.append("TIME-004/retry-after")
                else:
                    cases.remove("TIME-004/retry-after")
                path.write_text(json.dumps(result))
                with self.assertRaisesRegex(ValueError, "c-timeout/server"):
                    self.report()

    def test_reject_inconsistent_live_evidence(self) -> None:
        cases = [
            ("pending retained", self.move, "client.log", "pending=0", "pending=1", "publications"),
            ("no withdrawal", self.move, "client.log", "advertised=1", "advertised=2", "publications"),
            ("wrong link", self.move, "queries.jsonl", '"link": 1', '"link": 0', "query sequence"),
            ("extra offer", self.timeout, "timeout.json", '"Updates": 5', '"Updates": 6', "retry counts"),
            ("reply", self.timeout, "timeout.json", '"Acks": 0', '"Acks": 1', "retry counts"),
            ("delayed TCP ACK", self.timeout, "timeout.json", '"Packets": 308', '"Packets": 307', "retry counts"),
            ("missing timeout", self.timeout, "client.log", "timed out", "waiting", "timeout count"),
            ("lost echo", self.timeout, "result.json", '"Markers": 20', '"Markers": 19', "trace"),
            ("wrong build", self.timeout, "result.json", '"kernel": "kernel"', '"kernel": "old"', "kernels"),
        ]
        for description, folder, name, old, new, error in cases:
            with self.subTest(description):
                path = folder / name
                text = path.read_text()
                self.assertIn(old, text)
                path.write_text(text.replace(old, new))
                try:
                    with self.assertRaisesRegex(ValueError, error):
                        self.report()
                finally:
                    path.write_text(text)
