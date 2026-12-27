"""Host-only tests for the handover runner. No guest or network required."""
import argparse
import hashlib
import json
import os
import tempfile
import unittest
from pathlib import Path
from typing import Any
from unittest.mock import patch

import runner

DATA = Path(__file__).parent / "testdata"
BASELINE = (DATA / "ilnp-cache.ktap").read_text()
WIRE = (DATA / "ilnp-cache-v2.ktap").read_text()
LOCATORS = (DATA / "ilnp-cache-v3.ktap").read_text()
GOOD = (DATA / "ilnp-cache-v4.ktap").read_text()


class KUnitTest(unittest.TestCase):
    def test_baseline_requires_explicit_version(self) -> None:
        self.assertEqual(runner.check_kunit(BASELINE, version=1), list(runner.KUNIT_BASE))
        with self.assertRaises(ValueError):
            runner.check_kunit(BASELINE)
        self.assertEqual(len(runner.check_kunit(WIRE, version=2)), 39)
        with self.assertRaises(ValueError):
            runner.check_kunit(WIRE)
        with self.assertRaises(ValueError):
            runner.check_kunit(LOCATORS)
        self.assertEqual(len(runner.check_kunit(LOCATORS, version=3)), 110)
        with self.assertRaises(ValueError):
            runner.check_kunit(GOOD, version=5)

    def test_saved_log(self) -> None:
        self.assertEqual(runner.check_kunit(GOOD), list(runner.KUNIT_CASES))

    def test_unrelated_printk_between_headers(self) -> None:
        log = GOOD.replace("1..1\n", "1..1\n[    5.655559] cfg80211: failed to load regulatory.db\n")
        self.assertEqual(runner.check_kunit(log), list(runner.KUNIT_CASES))

    def test_reject_incomplete_or_inconsistent_results(self) -> None:
        cases = [
            ("missing suite", GOOD, "unrelated boot messages"),
            ("wrong plan", "1..16", "1..15"),
            ("missing parameter", "ok 1 WIRE-001/4", ""),
            ("failed parameter", "ok 2 WIRE-001/12", "not ok 2 WIRE-001/12"),
            ("skipped parameter", "ok 3 NID-003", "ok 3 NID-003 # SKIP"),
            ("duplicate parameter", "ok 2 NID-002/peer", "ok 2 NID-002/local"),
            ("wrong subtotal", "ilnp_test_update: pass:27", "ilnp_test_update: pass:26"),
            ("wrong group", "Subtest: ilnp_test_nonce", "Subtest: ilnp_test_update"),
            ("missing address case", "ok 15 LOC-004", ""),
            ("wrong ACK attempt", "ok 13 LU-006/6", "ok 13 LU-006/5"),
            ("missing wrap test", "ok 30 TIME-004/retry-after", ""),
            ("missing capacity check", "ok 11 SESSION-004/257", ""),
            ("missing reader", "ok 1 SESSION-006", ""),
            ("stale writer", "ok 2 ROUTE-001", "not ok 2 ROUTE-001"),
            ("missing result", "ok 2 ilnp_test_ack", ""),
            ("wrong number", "ok 2", "ok 1"),
            ("duplicate name", "ilnp_test_limit", "ilnp_test_wire"),
            ("failure", "ok 3", "not ok 3"),
            ("skipped", "ilnp_test_wire", "ilnp_test_wire # SKIP"),
            ("bad suite totals", "ilnp-cache: pass:16", "ilnp-cache: pass:4"),
            ("bad overall totals", "Totals: pass:125", "Totals: pass:4"),
            ("failed suite", "ok 1 ilnp-cache", "not ok 1 ilnp-cache"),
            ("truncated", "ok 1 ilnp-cache", ""),
            ("two boots", GOOD, GOOD + GOOD),
        ]
        for description, old, new in cases:
            with self.subTest(description):
                self.assertIn(old, GOOD)
                with self.assertRaises(ValueError):
                    runner.check_kunit(GOOD.replace(old, new))


class ResultTest(unittest.TestCase):
    def setUp(self) -> None:
        self.out = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.args = argparse.Namespace(mode="stress", kernel="stock", images=["r", "c", "s"], nonce="4")
        self.enterContext(patch.dict(os.environ, ILNP_DEV_KERNEL="enabled", ILNP_EXPECT_KUNIT="1"))
        guest = self.enterContext(patch.object(runner, "Guest")).return_value
        guest.role = "client"
        self.call = guest.call
        self.call.side_effect = ["client", True]
        self.log = self.out / "client.log"
        self.log.write_text(GOOD)

    def read(self) -> runner.Json:
        result = json.loads((self.out / "result.json").read_text())
        self.assertEqual(result["artifacts"], {"client.log": hashlib.sha256(self.log.read_bytes()).hexdigest()})
        self.assertEqual(result["pass"], result["verdict"] == "pass")
        return result

    def test_pass(self) -> None:
        runner.scenario(self.args, self.out, None)
        result = self.read()
        self.assertTrue(result["pass"])
        self.assertIsNone(result["first_failed_barrier"])
        self.assertEqual(result["kunit"]["passed"]["client"], result["kunit"]["required"])
        self.assertEqual(result["observed"]["completed"], "stress")

    def test_run_id(self) -> None:
        for label, tag, verdict in [
            ("default cache", "", "pass"),
            ("new campaign", "attempt-1", "pass"),
            ("failed startup", "attempt-2", "inconclusive"),
        ]:
            with self.subTest(description=label, expected=verdict), patch.dict(os.environ, ILNP_RUN_ID=tag):
                if verdict == "pass":
                    self.call.side_effect = ["client", True]
                    runner.scenario(self.args, self.out, None)
                else:
                    self.call.side_effect = EOFError()
                    with self.assertRaises(EOFError):
                        runner.scenario(self.args, self.out, None)
                saved = self.read()
                self.assertEqual(saved["verdict"], verdict)
                self.assertEqual(saved.get("run_id"), tag or None)

    def test_mismatch_retains_log(self) -> None:
        self.log.write_text(GOOD.replace("ilnp_test_wire", "unexpected_case"))
        with self.assertRaisesRegex(ValueError, "ilnp_test_wire"):
            runner.scenario(self.args, self.out, None)
        result = self.read()
        self.assertEqual(result["verdict"], "fail")
        self.assertEqual(result["first_failed_barrier"], "client ilnp-cache")
        self.assertIn("unexpected_case", result["observed"]["error"])

    def test_interrupted(self) -> None:
        self.call.side_effect = ["client", KeyboardInterrupt()]
        with self.assertRaises(KeyboardInterrupt):
            runner.scenario(self.args, self.out, None)
        result = self.read()
        self.assertEqual(result["verdict"], "inconclusive")
        self.assertEqual(result["first_failed_barrier"], "stress setup")

    def test_boot_failure(self) -> None:
        self.call.side_effect = EOFError()
        with self.assertRaises(EOFError):
            runner.scenario(self.args, self.out, None)
        self.assertEqual(self.read()["verdict"], "inconclusive")


class ScenarioTest(unittest.TestCase):
    def test_plain_capture(self) -> None:
        out = Path(self.enterContext(tempfile.TemporaryDirectory()))
        markers = [f"fixed-{i}-marker" for i in range(7)]
        (out / "plain.json").write_text(json.dumps({"port": 45678, "markers": markers}))
        packets = "\n".join(markers).encode()
        with patch.object(runner.subprocess, "check_output", return_value=packets) as capture:
            runner.check_plain(out)
            self.assertEqual([call.args[0][-1] for call in capture.call_args_list], [
                "ip6[6] = 6 and tcp src port 45678 and tcp dst port 9000",
                "ip6[6] = 6 and tcp src port 9000 and tcp dst port 45678",
            ])
            capture.side_effect = [packets, packets.replace(b"fixed-2-marker", b"")]
            with self.assertRaisesRegex(ValueError, "fixed-2-marker"):
                runner.check_plain(out)

    def test_go_api_evidence(self) -> None:
        for role, operation in (("client", "dial"), ("server", "accepted")):
            start = f"15:15:52.601377 {operation}\r\n"
            frames = "".join(f"frame={i} cookie=1 api=ilnpnet\r\n" for i in range(22))
            runner.check_ilnpnet(start + frames, role)
            for bad in (frames, start + start + frames, start + frames.replace(" api=ilnpnet", "", 1)):
                with self.subTest(role=role, operation=operation), self.assertRaises(ValueError):
                    runner.check_ilnpnet(bad, role)

    def setUp(self) -> None:
        self.reverse = json.loads((Path(__file__).parent / "scenarios/reverse.json").read_text())

    def test_reverse(self) -> None:
        self.assertEqual(runner.resolve_scenario(self.reverse), self.reverse)

    def test_reject_before_boot(self) -> None:
        cases: list[tuple[str, runner.Json]] = [
            ("unknown version", dict(version=2)),
            ("boolean version", dict(version=True)),
            ("negative seed", dict(seed=-1)),
            ("unknown case", dict(case="MOVE-999")),
            ("unsupported probe", dict(probe="c")),
            ("invalid nonce size", dict(nonce_bytes=8)),
            ("too many ports", dict(ports=[9002, 9003])),
            ("no ports", dict(ports=[])),
            ("boolean port", dict(ports=[True])),
            ("string port", dict(ports=["9002"])),
            ("zero port", dict(ports=[0])),
            ("above maximum port", dict(ports=[65536])),
            ("ordinary stream port", dict(ports=[9000])),
            ("ordinary control port", dict(ports=[9001])),
            ("out of range", dict(initial_link=4)),
            ("wrong starting path", dict(initial_link=0)),
            ("unknown action", dict(events=[dict(action="skip", to=2)])),
            ("incorrect totals", dict(expect={**self.reverse["expect"], "markers_per_flow": 42})),
            ("unsupported override", dict(timeout=0)),
        ]
        for description, changes in cases:
            with self.subTest(description), self.assertRaises(ValueError):
                runner.resolve_scenario({**self.reverse, **changes})

    def test_scheduled_listeners(self) -> None:
        for description, case, probe, ports, expected in [
            ("minimum port", "MOVE-002", "go", [1], "go-handover"),
            ("maximum port", "MOVE-002", "go", [65535], "go-handover"),
            ("second C port", "MOVE-001", "c", [9003], "c-handover"),
            ("unsupported C port", "MOVE-001", "c", [9004], None),
            ("two listeners", "MULTI-001", "go", [9016, 9017], "go-two"),
            ("duplicate listener", "MULTI-001", "go", [9002, 9002], None),
            ("one listener missing", "MULTI-001", "go", [9002], None),
            ("wrong probe", "MULTI-001", "c", [9002, 9003], None),
        ]:
            with self.subTest(description, expected=expected):
                data = runner.path_schedule(case, probe, 4, 17, ports)
                if expected is None:
                    with self.assertRaises(ValueError):
                        runner.resolve_scenario(data)
                else:
                    args = runner.scheduled_args(argparse.Namespace(), runner.resolve_scenario(data))
                    self.assertEqual((args.mode, args.schedule["ports"]), (expected, ports))

    def test_each_scheduled_listener_needs_its_own_markers(self) -> None:
        data = json.loads((Path(__file__).parent / "scenarios/two.json").read_text())
        schedule = runner.resolve_scenario(data)
        self.assertEqual(schedule, runner.path_schedule("MULTI-001", "go", 12, 17))
        wire = dict(Flows=2, Markers=86, Exchanges=6)
        for first, second, expected in [(43, 43, "pass"), (44, 42, "fail"), (86, 0, "fail")]:
            with self.subTest(first=first, second=second, expected=expected):
                ports = [9002] * first + [9003] * second
                journal = [dict(Port=p, Marker=str(i)) for i, p in enumerate(ports)]
                if expected == "pass":
                    runner.check_schedule(schedule, wire, journal)
                else:
                    with self.assertRaisesRegex(RuntimeError, "marker count per port"):
                        runner.check_schedule(schedule, wire, journal)

    def test_schedule_and_counts(self) -> None:
        args = argparse.Namespace(mode="go-handover", kernel="stock", images=["r", "c", "s"],
                                  nonce="12", schedule=runner.resolve_scenario(self.reverse))
        self.enterContext(patch.dict(os.environ, ILNP_DEV_KERNEL="enabled", ILNP_EXPECT_KUNIT="0"))
        self.enterContext(patch.object(runner, "control"))
        verify = self.enterContext(patch.object(runner, "verify"))
        for markers, verdict in [(43, "pass"), (42, "fail")]:
            with self.subTest(markers=markers), tempfile.TemporaryDirectory() as directory:
                out = Path(directory)
                entries = [dict(Port=9002, Marker=str(i)) for i in range(markers)]
                (out / "expectations.json").write_text(json.dumps(entries))

                def boot(stack: Any, role: str, kernel: str, image: str, tmp: str, artifacts: Path,
                         queue: Any, legacy: bool) -> argparse.Namespace:
                    self.assertFalse(legacy)
                    self.assertFalse(queue)
                    self.assertEqual(json.loads((artifacts / "scenario.json").read_text()), self.reverse)
                    (artifacts / f"{role}.log").touch()
                    return argparse.Namespace(role=role, call=lambda: role)

                verify.return_value = dict(Flows=1, Markers=markers, Exchanges=6)
                with patch.object(runner, "Guest", boot):
                    if verdict == "pass":
                        runner.scenario(args, out, None)
                    else:
                        with self.assertRaisesRegex(RuntimeError, "unexpected final counts"):
                            runner.scenario(args, out, None)
                verify.assert_called_with(out, "12", 0, 3)
                result = json.loads((out / "result.json").read_text())
                self.assertEqual(result["verdict"], verdict)
                self.assertEqual((result["id"], result["variant"], result["seed"]), ("MOVE-002", "go-12", 17))

    def test_path_matrix(self) -> None:
        out = Path(self.enterContext(tempfile.TemporaryDirectory()))
        run = self.enterContext(patch.object(runner, "scenario"))
        runner.run_paths(argparse.Namespace(nonce=None), out)
        self.assertEqual(len(run.call_args_list), 12)
        for call in run.call_args_list:
            args, target, reference = call.args
            self.assertIsNone(reference)
            data = runner.resolve_scenario(args.schedule)
            self.assertEqual(target.name, f"{data['case']}-{data['probe']}-{args.nonce}")
            self.assertEqual(args.nonce, str(data["nonce_bytes"]))
            self.assertEqual(args.mode == "go-reuse", data["case"] == "MOVE-004")

    def test_path_failure_does_not_hide_later_results(self) -> None:
        out = Path(self.enterContext(tempfile.TemporaryDirectory()))
        run = self.enterContext(patch.object(runner, "scenario"))
        run.side_effect = [RuntimeError("bad count")] + [None] * 5
        with self.assertRaisesRegex(RuntimeError, "MOVE-001-go-4"):
            runner.run_paths(argparse.Namespace(nonce="4"), out)
        self.assertEqual(run.call_count, 6)


class EndpointTest(unittest.TestCase):
    def test_partial_serial_line(self) -> None:
        path = Path(self.enterContext(tempfile.TemporaryDirectory())) / "client.log"
        record = b"frame=142 cookie=1 nonce_size=4 local=2001:db8:10:2::1 peer=2001:db8:1140:1000::2\r\n"
        expected = ("4", "2001:db8:10:2::1", "2001:db8:1140:1000::2")
        prefix, suffix = record.split(b":1000:")
        partial = prefix + b":1000:"
        # The last complete line was already visible before the marker.
        path.write_bytes(record + partial)
        with patch.object(runner.time, "sleep", side_effect=lambda _: path.write_bytes(record + record)) as wait:
            got = runner.endpoint_queries(path, len(record), 1, {"1"}, expected)
        wait.assert_called_once()
        self.assertEqual(got, {"1": expected})
        # A partially written record from before the barrier cannot count.
        with self.assertRaises(TimeoutError):
            runner.endpoint_queries(path, len(record + partial), 1, {"1"}, expected, timeout=0)
        for description, data, error in [
            ("truncated", partial, TimeoutError),
            ("wrong peer", record.replace(suffix, b":3\n"), RuntimeError),
            ("new cookie", record.replace(b"cookie=1", b"cookie=2"), RuntimeError),
        ]:
            with self.subTest(description), self.assertRaises(error):
                path.write_bytes(data)
                runner.endpoint_queries(path, 0, 1, {"1"}, expected, timeout=0)
