"""T11 debug matrix, boot identification and complete kernel log checks."""
import json
import tempfile
import unittest
from pathlib import Path

import debug_report
import runner

PLAN = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
KTAP = (Path(__file__).parent / "testdata/ilnp-cache-v4.ktap").read_text()


def messages(kind: str, role: str) -> list[str]:
    lines = ["Linux version 7.4.0"]
    if role != "router":
        lines.extend([runner.SANITIZERS[kind], "Lock dependency validator: test", *KTAP.splitlines()])
    lines.append(f"ILNP end of test {role}")
    return [f"6,{seq},1234,-;{line}\n" for seq, line in enumerate(lines)]


class DebugTest(unittest.TestCase):
    def test_matrix(self) -> None:
        plan = PLAN.read_text()
        rows = debug_report.variants(plan)
        for name, row in rows.items():
            with self.subTest(case=name, description=row["description"], expected=row["expected"]):
                for altered in (plan.replace("| " + name + " |", "| missing |"),
                                plan.replace(row["initial"], "other build")):
                    with self.assertRaises(ValueError):
                        debug_report.variants(altered)

    def test_config(self) -> None:
        for kind, active in (("kasan", "KASAN_GENERIC"), ("kcsan", "KCSAN_EARLY_ENABLE")):
            flags = ["IPV6_ILNP", "IPV6_ILNP_KUNIT_TEST", "KUNIT", "PROVE_LOCKING", "LOCKDEP", kind.upper(), active]
            config = "".join(f"CONFIG_{flag}=y\n" for flag in flags)
            debug_report.check_config(kind, config)
            for flag in flags:
                with self.subTest(description=f"missing {flag}", expected="reject build"):
                    with self.assertRaises(ValueError):
                        debug_report.check_config(kind, config.replace(f"CONFIG_{flag}=y", ""))
            with self.assertRaises(ValueError):
                debug_report.check_config(kind, config + "CONFIG_KASAN=y\nCONFIG_KCSAN=y\n")

    def test_kernel_log(self) -> None:
        for role in runner.ROLES:
            for kind in runner.SANITIZERS:
                with self.subTest(role=role, description=f"complete {kind} boot", expected="pass"):
                    log = runner.debug_log(messages(kind, role), role, kind)
                    if role != "router":
                        self.assertEqual(runner.check_kunit(log), list(runner.KUNIT_CASES))
        good = messages("kasan", "client")
        for description, altered, expected in [
            ("lost boot", good[1:], "record 0"),
            ("missing record", good[:5] + good[6:], "record 5"),
            ("duplicated record", good[:5] + good[4:], "record 5"),
            ("missing last byte", good[:-1] + [good[-1][:-1]], "record"),
            ("truncated after KTAP", good[:-1], "incomplete"),
            ("wrong role", messages("kasan", "server"), "incomplete"),
            ("wrong sanitizer", messages("kcsan", "client"), "initialization"),
            ("no lockdep", good[:2] + ["6,2,0,-;other\n"] + good[3:], "initialization"),
        ]:
            with self.subTest(description=description, expected=expected):
                with self.assertRaisesRegex(ValueError, expected):
                    runner.debug_log(altered, "client", "kasan")

    def test_diagnostics_after_passing_ktap(self) -> None:
        good = messages("kcsan", "server")
        for diagnostic in ("WARNING:", "BUG: KASAN:", "BUG: KCSAN: data-race", "possible circular locking",
                           "inconsistent lock state", "suspicious RCU usage", "Kernel panic", "Oops:"):
            late = good[:-1] + [f"3,{len(good)-1},1234,-;{diagnostic}\n",
                                f"6,{len(good)},1234,-;ILNP end of test server\n"]
            with self.subTest(description=diagnostic, expected="reject despite passing KTAP"):
                with self.assertRaisesRegex(RuntimeError, "kernel fault"):
                    runner.debug_log(late, "server", "kcsan")

    def test_replay(self) -> None:
        out = Path(self.enterContext(tempfile.TemporaryDirectory()))
        raw = messages("kasan", "client")
        (out / "client.json").write_text(json.dumps(["-kernel", "image"]))
        (out / "client.log").write_text("console")
        (out / "client.kmsg").write_text("".join(raw))
        (out / "client.jsonl").write_text(json.dumps([1, ["kernel-log"], {"ok": raw}]))
        required = list(runner.KUNIT_CASES)
        suite = dict(version=runner.KUNIT_VERSION, required=required, passed={"client": required})
        data = dict(mode="stress", kernel="image", debug="kasan", first_failed_barrier=None, kunit=suite)
        self.assertEqual(debug_report.logs(out, "kasan", "image", data), ["client"])
        for field, change, expected in [
            ("debug", "kcsan", "wrong debug build"),
            ("kernel", "different", "wrong debug build"),
            ("first_failed_barrier", "guest shutdown", "failed barrier"),
            ("kunit", dict(suite, passed={}), "KUnit result differs"),
        ]:
            with self.subTest(description=field, expected=expected):
                with self.assertRaisesRegex(ValueError, expected):
                    debug_report.logs(out, "kasan", "image", {**data, field: change})
        (out / "client.kmsg").write_text("".join(raw[:-1]))
        with self.assertRaisesRegex(ValueError, "missing final kernel log"):
            debug_report.logs(out, "kasan", "image", data)
