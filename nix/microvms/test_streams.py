"""Check guest diagnostics, C records and shared TCP flow controls."""

import io
import json
import runpy
import tempfile
import unittest
from pathlib import Path
from unittest.mock import call, patch

import runner


class GuestLogTest(unittest.TestCase):
    def setUp(self):
        # Emulate the guest's serial control channel with no requests.
        with (patch("sys.argv", ["guest.py", "client"]), patch("os.open", return_value=7),
              patch("tty.setraw"), patch("os.write", side_effect=lambda fd, data: len(data)),
              patch("os.fdopen", return_value=[])):
            self.guest = runpy.run_path(str(Path(__file__).with_name("guest.py")))

    def test_one_write_per_command(self):
        with patch("subprocess.check_output"), patch("sys.stdout") as console:
            self.guest["run"]("ip", "-6", "-o", "addr", "show", "dev", "c1", "scope", "global")
            console.write.assert_called_once_with("+ ip -6 -o addr show dev c1 scope global\n")

    def test_private_probe_output(self):
        # Reproduce a second probe reporting its digest after the first
        # 128 bytes of the first probe's query have arrived.
        query = "cookie=2 " + "x" * 119 + " ports=56496,9003\n"
        digest = "stream cookie=1 records=28 fnv64=4e36e99df3349a56\n"
        forward = self.guest["forward_records"]

        class SplitQuery(io.BytesIO):
            def read1(self, size):
                if self.tell() == 128:
                    forward(io.StringIO(digest))
                return super().read1(128)

        with patch("sys.stdout") as console:
            forward(io.TextIOWrapper(SplitQuery(query.encode())))
            self.assertEqual(console.write.call_args_list, [call(digest), call(query)])


class StreamTest(unittest.TestCase):
    def setUp(self):
        self.out = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.ports = [9002, 9003]
        self.journal = self.out / "expectations.json"
        self.entries = [dict(Port=p, Marker=str(i)) for i, p in enumerate(self.ports * 2)]
        self.journal.write_text(json.dumps(self.entries))
        for role in ("client", "server"):
            lines = []
            for seq in (1, 2):
                for port, source in zip(self.ports, (45001, 45002)):
                    cookie = port + int(role == "server")
                    src, dst = (source, port) if role == "client" else (port, source)
                    lines.append(f"cookie={cookie} nonce_size=4 gap_us=100 ports={src},{dst}")
                    lines.append(f"stream cookie={cookie} records={seq} fnv64={seq + port:016x}")
            (self.out / f"{role}.log").write_text("\r\n".join(lines) + "\r\n")

    def test_interleaved_streams(self):
        summaries = runner.check_c_streams(self.out, self.ports)
        entries = json.loads(self.journal.read_text())
        self.assertEqual(entries[:2], self.entries[:2])
        for i, port in enumerate(self.ports):
            expected = dict(ClientPort=45001 + i, Records=2, FNV64=f"{port + 2:016x}")
            self.assertEqual(entries[i + 2]["Stream"], expected)
            self.assertEqual(summaries[str(port)], expected)

    def test_reject(self):
        path = self.out / "server.log"
        original = path.read_text()
        for description, old, new, expected in [
            ("initial zero", "records=1", "records=0", "noncontiguous"),
            ("repeated", "records=2", "records=1", "noncontiguous"),
            ("gap", "records=2", "records=3", "noncontiguous"),
            ("diagnostic interrupted by first record", "stream cookie=9003 records=1",
             "+stream cookie=9003 records=1", "noncontiguous"),
            ("wrong first digest", "fnv64=000000000000232b", "fnv64=000000000000232f", "mismatch"),
            ("truncated digest", "fnv64=0", "fnv64=", "invalid C record"),
            ("wrong tuple", "45002", "45003", "mismatch"),
            ("unknown cookie", "stream cookie=9003", "stream cookie=0", "invalid C record"),
            ("missing listener", "stream cookie=9004", "absent", "missing C records"),
            ("undeclared listener", "ports=9002", "ports=9010", "unexpected C socket"),
        ]:
            with self.subTest(description, expected=expected):
                self.assertIn(old, original)
                path.write_text(original.replace(old, new))
                with self.assertRaisesRegex(ValueError, expected):
                    runner.check_c_streams(self.out, self.ports)
                self.assertEqual(json.loads(self.journal.read_text()), self.entries)


class SharedTest(unittest.TestCase):
    def test_scenarios(self):
        for name, case, port, action in [
            ("close", "MULTI-002", 9002, "close_after_cut"),
            ("idle", "MULTI-003", 9003, "idle_until_overlap"),
        ]:
            schedule = json.loads((Path(__file__).parent / "scenarios" / f"{name}.json").read_text())
            self.assertEqual(runner.resolve_scenario(schedule), runner.path_schedule(case, "go", 12, 17))
            for description, changes in [
                ("wrong listener", dict(ports=[9003, 9002])),
                ("missing control", dict(events=[dict(action="move", to=1)] + schedule["events"][1:])),
                ("inconsistent total", dict(expect={**schedule["expect"], "markers_per_flow": 21})),
                ("unsupported probe", dict(probe="c")),
            ]:
                with self.subTest(case=case, description=description, expected="reject before boot"):
                    with self.assertRaises(ValueError):
                        runner.resolve_scenario({**schedule, **changes})
            custom = runner.path_schedule(case, "go", 4, 0, [1, 65535])
            self.assertEqual(runner.resolve_scenario(custom)["events"][0][action], 1 if port == 9002 else 65535)

    def test_barriers(self):
        a, b = (dict(Port=p, Marker="frame") for p in (9002, 9003))
        overlap, cut = dict(Set=[1, 0]), dict(Set=[1])
        close = dict(a, Control="close", Link=1)
        idle = dict(b, Control="idle", Link=0)
        resume = dict(b, Control="resume", Link=1)
        start = [a, b] * 10
        first = start + [overlap, a, b, cut] + start
        second = [dict(Set=[2, 1]), b, dict(Set=[2])] + [b] * 10
        for description, case, journal, expected in [
            ("close after cut", "MULTI-002", first + [close] + second, "pass"),
            ("close too early", "MULTI-002", first[:-1] + [close, b] + second, "flow controls"),
            ("missing close", "MULTI-002", first + [a] + second, "flow controls"),
            ("wrong survivor", "MULTI-002", first + [close] + second[:-1] + [a], "marker count"),
            ("resume before cut", "MULTI-003", start + [idle, overlap, a, resume, cut] + start, "pass"),
            ("resume after cut", "MULTI-003", start + [idle, overlap, a, cut, resume] + start, "flow controls"),
            ("active flow late", "MULTI-003", start + [idle, overlap, resume, a, cut] + start, "flow controls"),
            ("wrong path", "MULTI-003", start + [idle, overlap, a, dict(resume, Link=0), cut] + start, "flow controls"),
        ]:
            with self.subTest(description=description, expected=expected):
                schedule = runner.path_schedule(case, "go", 12, 17)
                wire = dict(Flows=2, Markers=54, Exchanges=4) if case == "MULTI-002" else dict(
                    Flows=2, Markers=43, Exchanges=2)
                if expected == "pass":
                    runner.check_schedule(schedule, wire, journal)
                else:
                    with self.assertRaisesRegex(RuntimeError, expected):
                        runner.check_schedule(schedule, wire, journal)

    def test_idle_query(self):
        out = Path(self.enterContext(tempfile.TemporaryDirectory()))
        log = out / "client.log"
        row = "frame=8 cookie=2 socket=[::1]:4444 remote=[::2]:9003 nonce_size=4 local=::1 peer=::2\r\n"
        for description, reply, fresh, expected in [
            ("fresh idle report", "idle 8", row, "pass"),
            ("peer tick first", "idle 8", row.replace("9003", "9002") + row, "pass"),
            ("wrong cookie", "idle 8", row.replace("cookie=2", "cookie=1"), "unexpected idle"),
            ("wrong path", "idle 8", row.replace("local=::1", "local=::3"), "unexpected idle"),
            ("changed counter", "idle 9", row, "sequence changed"),
            ("zero counter", "idle 0", row, "expected idle sequence"),
        ]:
            with self.subTest(description=description, expected=expected):
                log.write_text(row)

                class Guest:
                    role = "client"

                    def call(self, *args):
                        with log.open("a") as f:
                            f.write(fresh)
                        return reply

                args = (Guest(), out, 9003, 8, {"2"}, ("4", "::1", "::2"))
                if expected == "pass":
                    self.assertEqual(runner.idle_query(*args)["cookie"], "2")
                else:
                    with self.assertRaisesRegex(ValueError, expected):
                        runner.idle_query(*args)
