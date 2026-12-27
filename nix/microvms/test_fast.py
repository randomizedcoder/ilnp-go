"""Development suite coverage, offline evidence and variant selection."""
import hashlib
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import fast_report
import runner
import recovery
from probe_log import probe_log


class VariantTest(unittest.TestCase):
    def test_matrix(self) -> None:
        names: set[str] = set()
        for mode, cases in runner.MATRICES.items():
            for case in cases:
                for probe in runner.probes(case):
                    for size in (4, 12):
                        suffix = case.split("/")[1] if case.startswith("MOVE-011/") else ""
                        name = f"{case.split('/')[0]}-{probe}-{size}-{suffix}" if suffix else (
                            f"{case.replace('/', '-')}-{probe}-{size}")
                        with self.subTest(description=f"select {mode} entry", expected=name):
                            self.assertNotIn(name, names)
                            names.add(name)
                            schedule = runner.resolve_scenario(runner.variant(name))
                            self.assertEqual(schedule, runner.path_schedule(case, probe, size, 17))
        self.assertEqual(len(names), 62)
        self.assertEqual(len(fast_report.CASES), 5)
        self.assertTrue({key for _, key in fast_report.CASES} <= names)

    def test_invalid(self) -> None:
        for description, name in [
            ("zero nonce", "MOVE-001-go-0"), ("wrong case", "MOVE-000-go-4"),
            ("unsupported probe", "MOVE-010-c-4"), ("unknown delay", "MOVE-011-go-4-26ms"),
            ("extra suffix", "MOVE-001-c-12-extra"), ("missing name", ""),
        ]:
            with self.subTest(description=description, expected="reject before boot"):
                with self.assertRaisesRegex(ValueError, "unknown variant"):
                    runner.variant(name)

    def test_replay(self) -> None:
        root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        lines = []
        for name in ("enabled", "kunit"):
            image = root / name
            image.write_text(name)
            lines.append(f"{hashlib.sha256(image.read_bytes()).hexdigest()}  {image}\n")
        kernels = root / "kernels.sha256"
        kernels.write_text("".join(lines))
        for group, name in fast_report.CASES:
            path = root / group / name
            path.mkdir(parents=True)
            (path / "client.jsonl").write_text("[1, [], {}]\n[3, [], {}]\n")
        wire = dict(Flows=2)
        with (patch("path_report.replay", return_value={}) as paths,
              patch("delivery_report.check_delivery", return_value={}) as delivery,
              patch("tcp_report.stream_run", return_value=dict(wire=wire)) as shared,
              patch("path_report.check_timing", return_value={}),
              patch("subprocess.check_output", return_value=json.dumps(wire)) as trace):
            data = fast_report.report(root)
            self.assertEqual((len(data), paths.call_count, delivery.call_count, shared.call_count), (5, 2, 2, 1))
            self.assertEqual(data["MULTI-001-go-12"]["client_seconds"], 2)
            trace.return_value = "{}"
            with self.assertRaisesRegex(ValueError, "shared trace"):
                fast_report.report(root)
            for description, content, expected in [
                ("same kernel twice", lines[0]*2, "distinct"),
                ("wrong digest", "0" + lines[0] + lines[1], "image mismatch"),
            ]:
                with self.subTest(description=description, expected=expected):
                    kernels.write_text(content)
                    with self.assertRaisesRegex(ValueError, expected):
                        fast_report.report(root)


class ProbeLogTest(unittest.TestCase):
    def test_kernel_interruption(self) -> None:
        root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        queries: list[dict[str, object]] = []
        for role in ("client", "server"):
            console = root / f"{role}.log"
            console.write_text("cookie=1 nonce_size=4 local=a peer=2001:[ 2.0] ILNP committed\ndb8::1\n")
            self.assertEqual(probe_log(root, role), console)
            probe = root / f"{role}.probe"
            probe.write_text("".join(f"cookie=1 nonce_size=4 local={a} peer=2001:db8::1\n" for a in "ab"))
            queries.extend(dict(role=role, sockets={"1": ["4", a, "2001:db8::1"]}) for a in "ab")
        (root / "queries.jsonl").write_text("".join(json.dumps(q) + "\n" for q in queries))
        recovery.check_queries(root)
        for description, bad in [("missing samples", ""), ("extra switch", probe.read_text()*2)]:
            with self.subTest(description=description, expected="reject despite console"):
                probe.write_text(bad)
                with self.assertRaisesRegex(ValueError, "transitions"):
                    recovery.check_queries(root)
