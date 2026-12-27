"""Host-only tests for the session, restoration and cancellation evidence."""
import unittest
from pathlib import Path

import runner
import sessions
import wire


class SessionTest(unittest.TestCase):
    def test_manifest(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = wire.plan_rows(plan.read_text(), ("| SESSION-", "| ROUTE-", "| NETNS-"), 22)
        ids = [case for case, row in rows.items() if row["layers"] == ["KUnit"]]
        self.assertEqual(ids, [case for group in runner.KUNIT_SESSIONS.values() for case in group])
        self.assertEqual(len(ids), 15)

    def test_stress_needs_both_sizes_and_retries(self) -> None:
        lines = []
        for size in (4, 12):
            for cycle in (1, 2):
                lines += ["observed two-locator offer and retry",
                          f"ROUTE-003 nonce={size} cycle={cycle} index=42 path=A"]
            lines += [f"NETNS-001 nonce={size} isolated=2 residual=0",
                      f"ROUTE-003 nonce={size} reset=received residual=0",
                      f"NETNS-002 nonce={size} namespaces=6 survivor=10 replacement=10 residual=0"]
        self.assertEqual(len(sessions.stress("\n".join(lines))), 3)
        for i, line in enumerate(lines):
            with self.subTest(line=line):
                with self.assertRaises(ValueError):
                    sessions.stress("\n".join(lines[:i] + lines[i+1:]))
                with self.assertRaises(ValueError):
                    sessions.stress("\n".join(lines + [line]))

    def test_route_recovery(self) -> None:
        source = "2001:db8:10:1:14:4fff:ff20:ee65"
        failure = (["unreachable", runner.SERVER, source, "c1"], {"ok": "Network is unreachable"})
        client = [(0, *failure)] + [
            (1, ["marker", str(i), 9002], {"ok": str(i)}) for i in range(10)] + [
            (2, *failure), (3, ["ip", "-6", "route", "get", runner.SERVER, "from", source],
                            {"ok": "via router dev c1 table 101"})]
        traces = {name: dict(Updates=0, Acks=0, Payload=[20, 20]) for name in ("r0", "rs")}
        self.assertEqual(len(sessions.recovery(client, traces)["echoes"]), 10)
        for bad in (client[1:], client[:-1], client[:1] + client[2:], [*client[:-2], (1, *failure), client[-1]]):
            with self.assertRaises(ValueError):
                sessions.recovery(bad, traces)
        for name, change in (("r0", dict(Updates=1)), ("rs", dict(Acks=1)), ("rs", dict(Payload=[20, 0]))):
            with self.subTest(name=name, change=change), self.assertRaisesRegex(ValueError, "traffic"):
                sessions.recovery(client, {**traces, name: {**traces[name], **change}})

    def test_cancellation(self) -> None:
        before = dict(namespaces="", children=[], sockets=[], pipes=["inherited"])
        active = dict(namespaces="client (id: 1)\nrouter\nserver\n", children=["4"], links=2,
                      pipes=["inherited", "to", "from"], sockets=["r0", "r1", "r2", "r3", "rs"])
        data: wire.Json = {"pass": False, "error": "KeyboardInterrupt()", "verdict": "inconclusive",
                "variant": "setup", "id": "NETNS-003", "first_failed_barrier": "cancel during setup",
                "cleanup": dict(before=before, active=active, after=before)}
        self.assertEqual(sessions.cancellation(data, "setup"), data["cleanup"])
        with self.assertRaisesRegex(ValueError, "interruption"):
            sessions.cancellation(data, "operation")
        for field in before:
            with self.subTest(field=field), self.assertRaisesRegex(ValueError, "inventory"):
                data["cleanup"]["after"] = {**before, field: active[field]}
                sessions.cancellation(data, "setup")
        data["cleanup"]["after"] = before
        active["sockets"] = []
        with self.assertRaisesRegex(ValueError, "inventory"):
            sessions.cancellation(data, "setup")
