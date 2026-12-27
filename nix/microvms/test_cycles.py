"""SOAK-003 schedule and evidence tests."""
import unittest
from pathlib import Path
from typing import Any
from unittest.mock import Mock, patch

import cycles
from wire import Json, plan_rows


def response(index: int, size: int, marker: str) -> Json:
    return dict(boot="single-boot", size=size, echo=marker, namespaces=[2*index-1, 2*index],
                residual=[], children=[], close="ordered EOFs")


def transcript() -> list[Any]:
    entries: list[Any] = [[0, [], {"ok": "client"}]]
    for index in range(1, 101):
        args: list[Any] = ["cycle", index, 4 if index % 2 else 12, f"{index:032x}"]
        entries.append([18*index, args, {"ok": response(*args[1:])}])
    return entries


class CyclesTest(unittest.TestCase):
    def test_plan(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        row = plan_rows(plan.read_text(), ("| SOAK-003 |",), 1)["SOAK-003"]
        with self.subTest(description=row["description"], expected=row["expected"]):
            self.assertEqual(row["layers"], ["Namespace"])
            guest = Mock()
            guest.call.side_effect = lambda op, *args: response(*args)
            with patch("builtins.print") as output:
                cycles.run(guest, Mock())
            calls = [call.args for call in guest.call.call_args_list]
            self.assertEqual([args[:3] for args in calls], [("cycle", i+1, size)
                             for i, size in enumerate([4, 12]*50)])
            self.assertEqual(len({args[3] for args in calls}), 100)
            self.assertEqual(output.call_count, 100)

    def test_replay(self) -> None:
        for description, index, edit, expected in [
            ("exact campaign deadline", 100, {}, None),
            ("first cycle wrong nonce", 1, dict(size=12), "nonce"),
            ("last cycle no echo", 100, dict(echo=""), "echo"),
            ("guest restarted halfway", 51, dict(boot="other"), "guest changed"),
            ("namespace from first cycle reused", 100, dict(namespaces=[1, 200]), "fresh namespaces"),
            ("same namespace both ends", 99, dict(namespaces=[197, 197]), "fresh namespaces"),
            ("remaining worker", 1, dict(children=[100]), "teardown"),
            ("remaining namespace", 100, dict(residual=["right0"]), "teardown"),
            ("missing second EOF", 2, dict(close="reset"), "teardown"),
        ]:
            with self.subTest(description=description, expected=expected):
                entries = transcript()
                entries[index][2]["ok"].update(edit)
                if expected:
                    with self.assertRaisesRegex(ValueError, expected):
                        cycles.replay(entries)
                else:
                    self.assertEqual(cycles.replay(entries), dict(boot="single-boot", cycles=100,
                                                                 namespaces=200, echoes=100, seconds=1800))

    def test_boundaries(self) -> None:
        for description, count, request, total, expected in [
            ("one short", 99, 18, 1800, "100 cycles"),
            ("one extra", 101, 18, 1800, "100 cycles"),
            ("exact request deadline", 100, 90, 1800, None),
            ("late request", 100, 90.001, 1800, "time budget"),
            ("late campaign", 100, 18, 1800.001, "time budget"),
        ]:
            with self.subTest(description=description, expected=expected):
                entries = transcript()
                entries[-1][0] = total
                entries[1][0] = request
                for i in range(2, 10):
                    entries[i][0] = request + 10*(i-1)
                entries = (entries + entries[-1:])[:count+1]
                if expected:
                    with self.assertRaisesRegex(ValueError, expected):
                        cycles.replay(entries)
                else:
                    self.assertEqual(cycles.replay(entries)["cycles"], 100)

    def test_stop(self) -> None:
        guest = Mock()
        guest.call.side_effect = [response(1, 4, "f"*32), TimeoutError("worker")]
        progress = Mock()
        with patch("cycles.secrets.token_hex", return_value="f"*32), patch("builtins.print"):
            with self.assertRaisesRegex(TimeoutError, "worker"):
                cycles.run(guest, progress)
        progress.assert_called_with("SOAK-003 cycle 2")
        self.assertEqual(guest.call.call_count, 2)
