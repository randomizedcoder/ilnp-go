"""Table-driven checks of MTU schedules, barriers and segmented data."""
import unittest
from pathlib import Path
from typing import Any
from unittest.mock import Mock

import routed_mtu
import runner
import tcp_report
from wire import Json


def evidence(case: str, nonce: int) -> tuple[Json, Json, list[Json], list[Json]]:
    schedule = runner.path_schedule(case, "go", nonce, 17)
    journal: list[Json] = []
    samples: list[Json] = []
    lengths: list[Any] = [[None, None] for _ in range(4)]
    overhead = 76 + nonce
    for i, mtu in enumerate(schedule["access_mtu"]):
        link = 0 if mtu < 1280 else i
        if link:
            journal.extend([dict(Set=[link, link-1]), dict(Port=9002, Marker="overlap"), dict(Set=[link])])
        journal.extend([dict(Port=9002, Marker="plain")] * 10)
        seq = 11 + i * 80
        journal.append(dict(Port=9002, Marker="block", Link=link, Control="bulk", Sequence=seq))
        mss = schedule["access_mtu"][link] - overhead
        samples.append(dict(link=link, sequence=seq, mss=[mss, mss]))
        count, tail = divmod(4096, mss)
        lengths[link] = [[mss + overhead] * count + [tail + overhead] for _ in range(2)]
    wire: Json = dict(Flows=1, Markers=sum("Marker" in e for e in journal),
                      Exchanges=sum("Set" in e for e in journal), DataLengths=lengths)
    return schedule, wire, journal, samples


class RoutedTest(unittest.TestCase):
    def test_plan(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = tcp_report.routed_rows(plan.read_text())
        for case, expected in [("MTU-003", (35, 4)), ("MTU-004/1279", (22, 0)),
                               ("MTU-004/1280", (23, 2)), ("MTU-004/1281", (23, 2))]:
            for size in (4, 12):
                with self.subTest(case=case, size=size, description=rows[case]["description"],
                                  expected=rows[case]["expected"]):
                    schedule, wire, journal, samples = evidence(case, size)
                    self.assertEqual(runner.resolve_scenario(schedule), schedule)
                    self.assertEqual((wire["Markers"], wire["Exchanges"]), expected)
                    runner.check_schedule(schedule, wire, journal)
                    routed_mtu.check(schedule, wire, journal, samples)
                    schedule["access_mtu"][1] += 1
                    with self.assertRaisesRegex(ValueError, "access_mtu"):
                        runner.resolve_scenario(schedule)

    def test_lengths(self) -> None:
        for description, index, mss, lengths, expected in [
            ("restored path", 2, 1420, [1500, 1500, 1336], None),
            ("conservative reverse MSS", 2, 1200, [1280, 1280, 1280, 576], None),
            ("stale MSS on B", 1, 1420, [1280]*4, "wrong MSS"),
            ("one byte above B", 1, 1200, [1281, 1280, 1280, 575], "data sizes"),
            ("only small echoes", 1, 1200, [144]*100, "data sizes"),
            ("no reverse data", 1, 1200, None, "data sizes"),
            ("short block", 1, 1200, [1280, 1280, 1280, 575], "data sizes"),
            ("missing timestamp overhead", 0, 1432, [1500]*3, "wrong MSS"),
            ("data on inactive link", 3, None, [144], "unused"),
        ]:
            with self.subTest(description=description, expected=expected):
                schedule, wire, journal, samples = evidence("MTU-003", 4)
                if mss is not None:
                    samples[index]["mss"][1] = mss
                wire["DataLengths"][index][1] = lengths
                if expected is None:
                    routed_mtu.check(schedule, wire, journal, samples)
                else:
                    with self.assertRaisesRegex(ValueError, expected):
                        routed_mtu.check(schedule, wire, journal, samples)

    def test_exclusion(self) -> None:
        schedule, wire, journal, samples = evidence("MTU-004/1279", 12)
        for description, edited, expected in [
            ("LU acknowledged", dict(Exchanges=1), "unexpected final counts"),
            ("lost second block", dict(Markers=21), "unexpected final counts"),
        ]:
            with self.subTest(description=description, expected=expected), self.assertRaisesRegex(RuntimeError, expected):
                runner.check_schedule(schedule, {**wire, **edited}, journal)
        journal[-1]["Link"] = 1
        with self.assertRaisesRegex(RuntimeError, "flow controls"):
            runner.check_schedule(schedule, wire, journal)
        with self.assertRaisesRegex(ValueError, "bulk sample"):
            routed_mtu.check(schedule, wire, journal, samples)

    def test_queries(self) -> None:
        schedule = runner.path_schedule("MTU-004/1280", "go", 4, 17)
        queries: list[Json] = []
        for barrier, link in ((10, 0), (13, 1), (24, 1)):
            mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
            for role, cookie, src, dst in [("client", "1", mobile, runner.SERVER),
                                            ("server", "2", runner.SERVER, mobile)]:
                queries.append(dict(role=role, link=link, barrier=barrier, sockets={cookie: ["4", src, dst]}))
        last = queries[-1]
        for description, edited, expected in [
            ("original pair", queries, None),
            ("missing last query", queries[:-1], "missing routed"),
            ("new socket", queries[:-1] + [dict(last, sockets={"3": last["sockets"]["2"]})], "cookie changed"),
            ("still on A", queries[:-1] + [dict(last, sockets=queries[1]["sockets"])], "endpoint"),
            ("extra stream", queries[:-1] + [dict(last, sockets={**last["sockets"], "3": []})], "one socket"),
        ]:
            with self.subTest(description=description, expected=expected):
                if expected:
                    with self.assertRaisesRegex(ValueError, expected):
                        tcp_report.routed_queries(schedule, edited)
                else:
                    self.assertEqual(tcp_report.routed_queries(schedule, edited), dict(client="1", server="2"))

    def test_bulk_replies(self) -> None:
        for description, reply, expected in [
            ("distinct local MSS", "bulk 44 1200", [1420, 1200]),
            ("wrong block", "bulk 43 1420", None),
            ("missing MSS", "bulk 44", None),
            ("zero MSS", "bulk 44 0", None),
        ]:
            client, server = Mock(), Mock()
            client.call.return_value = "bulk 44 1420"
            server.call.return_value = reply
            journal: list[Json] = []
            with self.subTest(description=description, expected=expected):
                if expected:
                    row = routed_mtu.bulk(client, server, 9002, 2, journal)
                    self.assertEqual(row, dict(link=2, sequence=44, mss=expected))
                    self.assertEqual(journal[0]["Sequence"], 44)
                else:
                    with self.assertRaisesRegex(ValueError, "bulk replies"):
                        routed_mtu.bulk(client, server, 9002, 2, journal)
                    self.assertFalse(journal)
