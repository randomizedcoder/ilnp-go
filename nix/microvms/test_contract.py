"""Host checks for C socket transcripts and the T03 control evidence."""
import json
import tempfile
import unittest
from pathlib import Path
from typing import Any

import contract
from wire import Json


class ContractTest(unittest.TestCase):
    def setUp(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        self.rows = contract.plan_rows(plan.read_text(), "| ABI-", 31)
        self.native = {case: contract.native_calls(case) for case, row in self.rows.items()
                       if row["layers"] == ["C"]}
        self.live: dict[str, Json] = {"ABI-006": {"KVM": {}}, "ABI-007": {"C": [], "KVM": {}}, "ABI-010": {"KVM": {}}}

    def report(self) -> list[Json]:
        return list(contract.reconcile(self.rows, self.native, self.live))

    def test_full_plan(self) -> None:
        self.assertEqual(len(self.native), 28)
        self.assertEqual(len(self.report()), 31)
        self.assertEqual(self.native["ABI-008/45"][2],
                         "info 45 0 44 1 4 12 2001:db8:1::1 2001:db8:1::2 165")
        self.assertEqual(self.native["ABI-008/45"][4],
                         "info 45 0 44 1 12 4 2001:db8:1::2 2001:db8:1::1 165")

    def test_missing_cases(self) -> None:
        del self.live["ABI-007"]["C"]
        with self.assertRaisesRegex(ValueError, "missing layer"):
            self.report()
        del self.native["ABI-011/3"]
        with self.assertRaisesRegex(ValueError, "native missing"):
            self.report()

    def test_incorrect_transcript(self) -> None:
        for description, case, index, old, new in [
            ("wrong errno", "ABI-003/3", 0, "22", "0"),
            ("failed retry", "ABI-003/5", 2, "4 4 0", "4 4 22"),
            ("wrong nonce direction", "ABI-008/44", 4, "12 4", "4 12"),
            ("wrong spare", "ABI-008/45", 2, "165", "0"),
            ("short length accepted", "ABI-008/43", 2, "22", "0"),
            ("unexpected negotiation", "ABI-009/listening", 1, "44 0 4", "44 1 4"),
            ("changed client address", "ABI-008/39", 3, "::1", "::3"),
        ]:
            with self.subTest(description):
                calls = self.native[case]
                original = calls[index]
                self.assertIn(old, original)
                calls[index] = original.replace(old, new)
                with self.assertRaisesRegex(ValueError, case):
                    self.report()
                calls[index] = original

    def test_control_needs_both_echoes_and_endpoints(self) -> None:
        path = Path(self.enterContext(tempfile.TemporaryDirectory()))
        client = path / "client.jsonl"
        server = path / "server.jsonl"

        def line(args: list[Any], result: Any) -> str:
            return json.dumps([0, args, {"ok": result}]) + "\n"

        for disabled, port in ((True, 9001), (False, 9002)):
            with self.subTest(disabled=disabled):
                reply = line(["disabled"], "ENOPROTOOPT") if disabled else line(["reject-plain"], "rejected")
                before = line(["echo", port, "a"], "a")
                after = line(["echo", port, "b"], "b")
                server.write_text(reply)
                for invalid in (before + reply, reply + before + after, before + reply + before):
                    client.write_text(invalid)
                    with self.assertRaises(ValueError):
                        contract.refusal(path, disabled)
                client.write_text(before + reply + after)
                self.assertEqual(contract.refusal(path, disabled)["echoes"], ["a", "b"])
                if disabled:
                    server.write_text("")
                    with self.assertRaisesRegex(ValueError, "server"):
                        contract.refusal(path, True)

    def test_migration_requires_original_cookies(self) -> None:
        wire = dict(Flows=1, Exchanges=2, Markers=21)
        queries: list[Json] = []
        fixed = "2001:db8:1140:1000:14:4fff:ff20:ee64"
        for barrier, link in ((10, 0), (12, 1), (23, 1)):
            mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
            queries.extend([
                dict(role="client", sockets={"1": ["12", mobile, fixed]}, barrier=barrier, link=link),
                dict(role="server", sockets={"2": ["12", fixed, mobile]}, barrier=barrier, link=link),
            ])
        self.assertEqual(contract.migration(wire, queries)["C"], queries)
        with self.assertRaises(ValueError):
            contract.migration(wire, queries[:-1])
        queries[-1]["sockets"]["3"] = queries[-1]["sockets"].pop("2")
        with self.assertRaises(ValueError):
            contract.migration(wire, queries)
