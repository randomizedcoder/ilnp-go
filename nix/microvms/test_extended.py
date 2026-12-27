"""Table-driven release coverage and live control transcript checks."""
import copy
import json
import unittest
from collections import Counter
from collections.abc import Callable
from pathlib import Path
from typing import Any
from unittest.mock import patch

import controls_report as controls
import extended_report as extended
import path_report
import runner
import soak_report
import unit_report
from wire import Json

type Entry = tuple[int, list[Any], Json]  # seconds, arguments, reply

PLAN = (Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md").read_text()


def fixtures() -> dict[str, list[Json]]:
    rows, _ = extended.required(PLAN)
    paths, _ = path_report.variants(PLAN)
    suites: dict[str, list[Json]] = {name: [] for name in extended.SUITES}
    for case, row in unit_report.rows(PLAN).items():
        observed = {k: "passed" for k in row["layers"] if k in ("Go", "KUnit")}
        suites["unit"].append(dict(row, observed=observed, pending=[k for k in row["layers"] if k not in observed]))
    for case, row in rows.items():
        family = case.split("-")[0]
        if family in ("WIRE", "NID"):
            name = "wire"
        elif family in ("LOC", "LU", "TIME"):
            name = "locators"
        elif family in ("SESSION", "NETNS", "ROUTE"):
            name = "sessions"
        elif family in ("MTU", "TCP", "MULTI"):
            name = "tcp"
        elif family == "MOVE":
            name = "paths" if case in paths else "delivery"
        elif family == "ABI":
            name = "contract"
        elif family == "REG" or case == "GO-006":
            name = "controls"
        else:
            continue
        suites[name].append(dict(row, observed={"passed": True}, verdict="pass"))
    return suites


def connection(source: str, port: int) -> Entry:
    return (0, ["dial", source, runner.SERVER, port], {"ok": [source, 30000, 0, 0]})


def echo(n: int, port: int = 9000, error: str | None = None) -> Entry:
    marker = f"{n:032x}"
    return (0, ["echo", port, marker], {"ok": error or marker})


def stock() -> list[Entry]:
    rows = [connection(controls.ACCESS[0], 9000)] + [echo(i) for i in range(10)]
    for i, source in enumerate(controls.ACCESS):
        if i == 1:
            rows.append(echo(10))
        if i:
            rows.append((0, ["ip", "link", "set", f"c{i-1}", "down"], {"ok": ""}))
        rows.append(connection(source, 9001))
        if i == 1:
            rows.append(echo(11, error="TimeoutError"))
        rows.append(echo(12+i, 9001))
    return rows


class ExtendedTest(unittest.TestCase):
    def test_coverage(self) -> None:
        rows = extended.reconcile(PLAN, fixtures())
        self.assertEqual(Counter(r["priority"] for r in rows), {"P0": 185, "P1": 101})
        self.assertEqual(Counter(k for r in rows for k in r["sources"]),
                         {"KUnit": 121, "Go": 77, "C": 31, "KVM": 64, "Namespace": 26})
        for case, mapping in [
            ("NETNS-001", {"Namespace": "sessions", "KUnit": "unit"}),
            ("NID-003", {"KUnit": "unit", "KVM": "wire"}),
            ("TCP-001/4", {"C": "tcp", "KVM": "tcp"}),
            ("ABI-007", {"C": "contract", "KVM": "contract"}),
            ("GO-006", {"KVM": "controls"}),
        ]:
            row, = [r for r in rows if r["id"] == case]
            with self.subTest(case=case, description=row["description"], expected=mapping):
                self.assertEqual(row["sources"], mapping)

    def test_missing_evidence(self) -> None:
        valid = fixtures()
        for suite in valid:
            for index in (0, -1):
                data = copy.deepcopy(valid)
                removed = data[suite].pop(index)
                with self.subTest(description=f"missing {removed['id']} in {suite}", expected="reject"):
                    with self.assertRaisesRegex(ValueError, "rows"):
                        extended.reconcile(PLAN, data)
        table: list[tuple[str, Callable[[dict[str, list[Json]]], object], str]] = [
            ("duplicate result", lambda d: d["wire"].__setitem__(0, d["wire"][1]), "duplicate"),
            ("unexpected skip", lambda d: d["controls"][0].update(verdict="skip"), "failed"),
            ("expected outcome changed", lambda d: d["tcp"][0].update(expected="other"), "wrong plan"),
            ("no kernel layer", lambda d: d["unit"][0].update(observed={"other": True}), "unit layers"),
            ("missing observation", lambda d: d["delivery"][0].update(observed={}), "empty evidence"),
            ("no locator suite", lambda d: d.pop("locators"), "missing or extra"),
        ]
        for description, edit, expected in table:
            data = copy.deepcopy(valid)
            edit(data)
            with self.subTest(description=description, expected=expected):
                with self.assertRaisesRegex(ValueError, expected):
                    extended.reconcile(PLAN, data)

    def test_stock(self) -> None:
        table: list[tuple[str, Callable[[list[Entry]], object], str | None]] = [
            ("timeout after first cut", lambda rows: None, None),
            ("loss before cut", lambda rows: rows.__setitem__(13, echo(10, error="EOFError")), "cut order"),
            ("stream survives cut", lambda rows: rows.__setitem__(16, echo(11)), "cut order"),
            ("missing last probe", lambda rows: rows.pop(), "cut order"),
            ("repeated marker", lambda rows: rows.__setitem__(1, echo(1)), "repeated"),
            ("unexpected error", lambda rows: rows.__setitem__(16, echo(11, error="other")), "stock echo"),
        ]
        for description, edit, expected in table:
            rows = stock()
            edit(rows)
            with self.subTest(description=description, expected=expected or "pass"):
                if expected:
                    with self.assertRaisesRegex(ValueError, expected):
                        controls.stock(rows)
                else:
                    self.assertEqual(controls.stock(rows)["after_cut"], "TimeoutError")

    def test_probes(self) -> None:
        table: list[tuple[str, Callable[[list[Entry]], object], str | None]] = [
            ("four links", lambda rows: None, None),
            ("last UDP missing", lambda rows: rows.pop(), "incomplete"),
            ("wrong UDP reply", lambda rows: rows[-1][2].update(ok="wrong"), "mismatch"),
            ("wrong first source", lambda rows: rows[0][1].__setitem__(1, controls.FIXED), "connection"),
            ("wrong TCP reply", lambda rows: rows[1][2].update(ok="wrong"), "mismatch"),
        ]
        for description, edit, expected in table:
            rows = []
            for i, address in enumerate(controls.ACCESS):
                marker = f"{i:032x}"
                rows.extend([connection(address, 9001), echo(i, 9001),
                             (0, ["udp", address, runner.SERVER, marker], {"ok": marker})])
            edit(rows)
            with self.subTest(description=description, expected=expected or "pass"):
                if expected:
                    with self.assertRaisesRegex(ValueError, expected):
                        controls.probes(rows, controls.ACCESS)
                else:
                    self.assertEqual(len(controls.probes(rows, controls.ACCESS)), 4)

    def test_socket_json_roundtrip(self) -> None:
        client = controls.ACCESS[0]
        server = runner.SERVER
        queries = [dict(role=role, link=0, barrier=10, sockets={"1": ["4", src, dst]})
                   for role, src, dst in (("client", client, server), ("server", server, client))]
        with patch("soak_report.records", return_value=queries), patch("soak_report.go_cookies",
                                                                      return_value={9002: "1"}):
            data = soak_report.sockets(Path("."), dict(nonce_bytes=4, ports=[9002]), [(10, 0)])
        self.assertEqual(data, json.loads(json.dumps(data)))

    def test_probe_windows(self) -> None:
        client: list[Entry] = []
        router: list[Entry] = []
        for i, state in enumerate(["up"] + ["up", "down"]*3):
            client.append((10*i, ["ip", "link", "set", "c0", state], {}))
            if state == "up":
                client.append((10*i+3, ["udp", "address"], {}))
            router.append((10*i+1, ["echo", 9000], {}))
            router.append((10*i+2, ["echo", 9001], {}))
        controls.check_windows(client, router)
        for index, timestamp, description in [
            (0, 0, "first fixed echo coincides with link up"),
            (4, 19, "post-cut echo observed during overlap"),
            (-1, 59, "last probe before final cut"),
        ]:
            with self.subTest(description=description, expected="reject"):
                changed = router.copy()
                changed[index] = (timestamp, *router[index][1:])
                with self.assertRaisesRegex(ValueError, "interval"):
                    controls.check_windows(client, changed)
