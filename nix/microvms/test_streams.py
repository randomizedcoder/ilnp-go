"""Check guest diagnostics, C records and shared TCP flow controls."""

import argparse
import io
import json
import os
import runpy
import subprocess
import tempfile
import unittest
from pathlib import Path
from typing import Any, cast
from unittest.mock import Mock, call, patch

import runner
import tcp_report
from wire import Json


class GuestLogTest(unittest.TestCase):
    def setUp(self) -> None:
        self.guest = self.boot("client", False)

    def boot(self, role: str, legacy: bool) -> dict[str, Any]:
        # Emulate the guest's serial control channel with no requests.
        with (patch("sys.argv", ["guest.py", role]), patch.object(Path, "exists", return_value=legacy),
              patch("os.open", return_value=7) as opened, patch("tty.setraw") as raw,
              patch("os.write", side_effect=lambda fd, data: len(data)),
              patch("os.fdopen", return_value=[])):
            guest = runpy.run_path(str(Path(__file__).with_name("guest.py")))
            self.assertEqual(opened.call_args.args[0], "/dev/ttyS1" if legacy else "/dev/vport0p2")
            self.assertEqual(raw.called, legacy)
            return guest

    def test_channels(self) -> None:
        for role, legacy, expected in [
            ("client", False, ["control", "probe"]),
            ("server", False, ["control", "probe"]),
            ("router", False, ["control"]),
            ("client", True, []),
            ("server", True, []),
        ]:
            with self.subTest(description=f"{role} reference={legacy}", expected=expected):
                self.boot(role, legacy)
                args = runner.console_devices(role, "/out", legacy)
                self.assertEqual(args[:2], ["-serial", f"file:/out/{role}.log"])
                self.assertEqual("stdio" in args, legacy)
                self.assertEqual([arg.split("name=ilnp-")[1] for arg in args if arg.startswith("virtserialport,")],
                                 expected)
                if not legacy:
                    self.assertIn("virtserialport,chardev=control,nr=2,name=ilnp-control", args)
                if "probe" in expected:
                    self.assertIn("virtserialport,chardev=probe,nr=1,name=ilnp-probe", args)

    def test_virtio_port_registration(self) -> None:
        table: list[tuple[str, int, list[Any], list[float], int | type[Exception], list[float]]] = [
            ("control ready at boot", 2, [7], [0], 7, []),
            ("control registered late", 2, [FileNotFoundError(), 7], [0, 0], 7, [0.01]),
            ("probe registered late", 1, [FileNotFoundError(), 8], [0, 0], 8, [0.01]),
            ("absent at deadline", 2, [FileNotFoundError()], [0, 2], TimeoutError, []),
            ("permanent failure", 1, [PermissionError()], [0], PermissionError, []),
        ]
        for description, number, replies, times, expected, delays in table:
            with (self.subTest(description=description, expected=expected),
                  patch("time.monotonic", side_effect=times), patch("time.sleep") as sleep,
                  patch("os.open", side_effect=replies) as opened):
                port = f"/dev/vport0p{number}"
                flags = os.O_WRONLY if number == 1 else os.O_RDWR
                if isinstance(expected, int):
                    self.assertEqual(self.guest["open_port"](port, flags), expected)
                else:
                    with self.assertRaises(expected):
                        self.guest["open_port"](port, flags)
                self.assertEqual(opened.call_args_list, [call(port, flags)] * len(replies))
                self.assertEqual(sleep.call_args_list, [call(delay) for delay in delays])

    def test_debug_console(self) -> None:
        for role, legacy, kind, headless in [
            ("client", False, "kcsan", True),
            ("server", False, "kasan", True),
            ("router", False, "kcsan", False),
            ("client", True, "kasan", False),
            ("client", False, "", False),
        ]:
            with (self.subTest(description=f"{role} {kind} reference={legacy}", expected=headless),
                  patch.dict(os.environ, ILNP_DEBUG_KERNEL=kind)):
                args = runner.console_devices(role, "/out", legacy)
                self.assertEqual("pc,i8042=off" in args, headless)
                self.assertEqual("-machine" in args, headless)

    def test_one_write_per_command(self) -> None:
        with patch("subprocess.check_output"), patch("sys.stdout") as console:
            self.guest["run"]("ip", "-6", "-o", "addr", "show", "dev", "c1", "scope", "global")
            console.write.assert_called_once_with("+ ip -6 -o addr show dev c1 scope global\n")

    def test_private_router_addresses(self) -> None:
        command = self.guest["command"]
        for role, name, skip in [
            ("router", "r0", True), ("router", "r3", True), ("router", "rs", False),
            ("client", "c0", False), ("client", "c1", False), ("server", "s0", False),
        ]:
            with (self.subTest(description=f"configure {role}/{name}", expected="router shortcut" if skip else "normal DAD"),
                  patch.dict(command.__globals__, role=role, ip=Mock(), run=Mock()),
                  patch.object(Path, "glob", return_value=[Path("/sys/class/net/eth0/address")]),
                  patch.object(Path, "read_text", return_value="mac"),
                  patch.object(Path, "exists", return_value=False),
                  patch.object(Path, "write_text", autospec=True) as writes):
                command("setup", [name, "mac"])
                expected = [call(Path("/proc/sys/net/ipv6/conf/all/forwarding"), str(int(role == "router")))]
                if skip:
                    expected.append(call(Path("/proc/sys/net/ipv6/conf", name, "dad_transmits"), "0"))
                self.assertEqual(writes.call_args_list, expected)

    def test_probe_destination(self) -> None:
        command = self.guest["command"]
        for op, probe, description, pipe in [
            ("strict", "/ilnp-probe", "synchronous Go queries under load", False),
            ("ilnpnet", "/ilnp-probe", "public API uses same serial channel", False),
            ("strict", "/ilnp_tcp", "reassemble split libc writes", True),
        ]:
            output = Mock()
            with (self.subTest(description=description, expected="pipe" if pipe else "direct"),
                  patch.dict(command.__globals__, streams={}),
                  patch.object(Path, "write_text"), patch("os.open", return_value=8) as opened,
                  patch("tty.setraw"), patch("os.fdopen", return_value=output),
                  patch("subprocess.Popen") as start, patch("threading.Thread") as thread):
                start.return_value.stderr = Mock() if pipe else None
                for port in (9002, 9003):
                    command(op, "server", "4", probe, port)
                    self.assertEqual(start.call_args.kwargs["stderr"], subprocess.PIPE if pipe else output)
                opened.assert_called_once()
                self.assertEqual(opened.call_args.args[0], "/dev/vport0p1")
                self.assertEqual(thread.call_count, 2 if pipe else 0)

    def test_private_probe_output(self) -> None:
        # Reproduce a second probe reporting its digest after the first
        # 128 bytes of the first probe's query have arrived.
        query = "cookie=2 " + "x" * 119 + " ports=56496,9003\n"
        digest = "stream cookie=1 records=28 fnv64=4e36e99df3349a56\n"
        forward = self.guest["forward_records"]

        class SplitQuery(io.BytesIO):
            def read1(self, size: int | None = -1, /) -> bytes:
                if self.tell() == 128:
                    forward(io.StringIO(digest), output)
                return super().read1(128)

        output = Mock()
        with patch("sys.stdout") as console:
            forward(io.TextIOWrapper(SplitQuery(query.encode())), output)
            self.assertEqual(output.write.call_args_list, [call(digest), call(query)])
            console.write.assert_not_called()


class StreamTest(unittest.TestCase):
    def setUp(self) -> None:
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

    def test_interleaved_streams(self) -> None:
        summaries = runner.check_c_streams(self.out, self.ports)
        entries = json.loads(self.journal.read_text())
        self.assertEqual(entries[:2], self.entries[:2])
        for i, port in enumerate(self.ports):
            expected = dict(ClientPort=45001 + i, Records=2, FNV64=f"{port + 2:016x}")
            self.assertEqual(entries[i + 2]["Stream"], expected)
            self.assertEqual(summaries[str(port)], expected)

    def test_read_only_replay(self) -> None:
        summaries = runner.check_c_streams(self.out, self.ports)
        self.assertEqual(runner.check_c_streams(self.out, self.ports, replay=True), summaries)
        entries = json.loads(self.journal.read_text())
        entries[-1]["Stream"]["Records"] += 1
        self.journal.write_text(json.dumps(entries))
        with self.assertRaisesRegex(ValueError, "stream evidence differs"):
            runner.check_c_streams(self.out, self.ports, replay=True)
        self.assertEqual(json.loads(self.journal.read_text()), entries)

    def test_reject(self) -> None:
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
    def test_scenarios(self) -> None:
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

    def test_barriers(self) -> None:
        a, b = (dict(Port=p, Marker="frame") for p in (9002, 9003))
        overlap, cut = dict(Set=[1, 0]), dict(Set=[1])
        close = dict(a, Control="close", Link=1)
        idle = dict(b, Control="idle", Link=0)
        resume = dict(b, Control="resume", Link=1)
        start: list[Json] = [a, b] * 10
        first = start + [overlap, a, b, cut] + start
        second: list[Json] = [dict(Set=[2, 1]), b, dict(Set=[2]), *[b] * 10]
        table: list[tuple[str, str, list[Json], str]] = [
            ("close after cut", "MULTI-002", first + [close] + second, "pass"),
            ("close too early", "MULTI-002", first[:-1] + [close, b] + second, "flow controls"),
            ("missing close", "MULTI-002", first + [a] + second, "flow controls"),
            ("wrong survivor", "MULTI-002", first + [close] + second[:-1] + [a], "marker count"),
            ("resume before cut", "MULTI-003", start + [idle, overlap, a, resume, cut] + start, "pass"),
            ("resume after cut", "MULTI-003", start + [idle, overlap, a, cut, resume] + start, "flow controls"),
            ("active flow late", "MULTI-003", start + [idle, overlap, resume, a, cut] + start, "flow controls"),
            ("wrong path", "MULTI-003", start + [idle, overlap, a, dict(resume, Link=0), cut] + start, "flow controls"),
        ]
        for description, case, journal, expected in table:
            with self.subTest(description=description, expected=expected):
                schedule = runner.path_schedule(case, "go", 12, 17)
                wire = dict(Flows=2, Markers=54, Exchanges=4) if case == "MULTI-002" else dict(
                    Flows=2, Markers=43, Exchanges=2)
                if expected == "pass":
                    runner.check_schedule(schedule, wire, journal)
                else:
                    with self.assertRaisesRegex(RuntimeError, expected):
                        runner.check_schedule(schedule, wire, journal)

    def test_idle_query(self) -> None:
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

                    def call(self, *args: Any) -> str:
                        with log.open("a") as f:
                            f.write(fresh)
                        return reply

                args = (cast(runner.Guest, Guest()), out, 9003, 8, {"2"}, ("4", "::1", "::2"))
                if expected == "pass":
                    self.assertEqual(runner.idle_query(*args)["cookie"], "2")
                else:
                    with self.assertRaisesRegex(ValueError, expected):
                        runner.idle_query(*args)


class TCPMatrixTest(unittest.TestCase):
    def test_plan_and_schedules(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = tcp_report.stream_rows(plan.read_text())
        for matrix, count in [("streams", 4), ("shared", 12)]:
            out = Path(self.enterContext(tempfile.TemporaryDirectory()))
            with patch.object(runner, "scenario") as run:
                runner.run_paths(argparse.Namespace(nonce=None), out, runner.MATRICES[matrix])
            self.assertEqual(len(run.call_args_list), count)
            for invocation in run.call_args_list:
                args, target, _ = invocation.args
                schedule = runner.resolve_scenario(args.schedule)
                case = schedule["case"]
                row = rows[f"TCP-001/{args.nonce}" if case == "TCP-001" else case]
                with self.subTest(case=case, description=row["description"], expected=row["expected"]):
                    self.assertEqual(target.name, f"{case.replace('/', '-')}-{schedule['probe']}-{args.nonce}")
                    self.assertEqual(args.mode == "c", case == "TCP-001")
                    self.assertEqual(len(schedule["ports"]), int(case.split("/")[1]) if "/" in case else
                                     2 if matrix == "shared" else 1)

    def test_final_barriers(self) -> None:
        a = dict(Port=9002, Link=0, Marker="frame")
        b = dict(a, Link=1)
        first = [a] * 9
        moved = first + [a, dict(Set=[1, 0]), b, dict(Set=[1])] + [b] * 10
        for description, case, prefix, last, expected in [
            ("tenth echo closes", "TCP-001", first, dict(a, Control="close"), "pass"),
            ("missing FIN plan", "TCP-001", first, a, "flow controls"),
            ("post-withdrawal", "TCP-005", moved, dict(b, Control="half-close"), "pass"),
            ("ordinary close", "TCP-005", moved, dict(b, Control="close"), "flow controls"),
            ("wrong link", "TCP-005", moved, dict(a, Control="half-close"), "flow controls"),
            ("one short", "TCP-005", moved[:-1], dict(b, Control="half-close"), "marker count"),
        ]:
            with self.subTest(description=description, expected=expected):
                c = case == "TCP-001"
                schedule = runner.path_schedule(case, "c" if c else "go", 4, 17)
                wire = dict(Flows=1, Markers=10 if c else 22, Exchanges=0 if c else 2)
                if expected == "pass":
                    runner.check_schedule(schedule, wire, prefix + [last])
                else:
                    with self.assertRaisesRegex(RuntimeError, expected):
                        runner.check_schedule(schedule, wire, prefix + [last])

    def test_membership(self) -> None:
        schedule = runner.path_schedule("MULTI-004/16", "go", 12, 17)
        good = "[ 3.4000] ILNP membership op=2 sessions=1 pending=0 flows=16\n"
        for description, log, expected in [
            ("at limit", good * 2, "pass"),
            ("missing withdrawal", good, "reject"),
            ("duplicate observation", good * 3, "reject"),
            ("wrong direction", good.replace("op=2", "op=1") * 2, "reject"),
            ("two sessions", good + good.replace("sessions=1", "sessions=2"), "reject"),
            ("pending negotiation", good.replace("pending=0", "pending=1") + good, "reject"),
            ("one stream short", good + good.replace("flows=16", "flows=15"), "reject"),
            ("one stream extra", good + good.replace("flows=16", "flows=17"), "reject"),
        ]:
            with self.subTest(description=description, expected=expected):
                if expected == "pass":
                    self.assertEqual(len(runner.membership(log, "client", schedule)), 2)
                else:
                    with self.assertRaisesRegex(ValueError, "session membership"):
                        runner.membership(log, "client", schedule)
        close = runner.path_schedule("MULTI-002", "go", 4, 17)
        server = good.replace("op=2", "op=1")
        first, second = (server.replace("flows=16", f"flows={n}") * 2 for n in (2, 1))
        self.assertEqual(len(runner.membership(first + second, "server", close)), 4)
        with self.assertRaisesRegex(ValueError, "session membership"):
            runner.membership(first * 2, "server", close)

    def test_scaled_order(self) -> None:
        for count in (4, 8, 16):
            schedule = runner.path_schedule(f"MULTI-004/{count}", "go", 4, 17)
            ports = list(range(9002, 9002 + count))
            self.assertEqual(schedule["ports"], ports)
            a = [dict(Port=port, Marker="a", Link=0) for port in ports]
            b = [dict(Port=port, Marker="b", Link=1) for port in ports]
            journal = a * 10 + [dict(Set=[1, 0])] + b + [dict(Set=[1])] + b * 10
            wire = dict(Flows=count, Markers=count * 21, Exchanges=2)
            with self.subTest(count=count, description="one overlap echo per port", expected="pass"):
                runner.check_schedule(schedule, wire, journal)
            for description, changed, expected in [
                ("missing port", ports[:-1], "distinct"),
                ("gap in port range", ports[:-1] + [9019], "consecutive"),
                ("duplicate", ports[:-1] + [9002], "distinct"),
            ]:
                with self.subTest(description=description, expected=expected), self.assertRaisesRegex(ValueError, expected):
                    runner.resolve_scenario(dict(schedule, ports=changed))
            journal[-1], journal[-2] = journal[-2], journal[-1]
            with self.assertRaisesRegex(RuntimeError, "flow order"):
                runner.check_schedule(schedule, wire, journal)

    def test_surviving_queries(self) -> None:
        path = Path(self.enterContext(tempfile.TemporaryDirectory()))
        schedule = runner.path_schedule("MULTI-002", "go", 12, 17)
        queries: list[Json] = []
        for barrier, link in ((20, 0), (23, 1), (44, 1), (47, 2), (58, 2)):
            mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
            for role, src, dst in [("client", mobile, runner.SERVER), ("server", runner.SERVER, mobile)]:
                sockets = {cookie: ["12", src, dst] for cookie in (["2"] if link == 2 else ["1", "2"])}
                queries.append(dict(role=role, sockets=sockets, link=link, barrier=barrier))
                if not link:
                    log = ""
                    for i in (1, 2):
                        ports = (40000+i, 9001+i) if role == "client" else (9001+i, 40000+i)
                        log += f"frame=0 cookie={i} socket=[{src}]:{ports[0]} remote=[{dst}]:{ports[1]} nonce_size=12\n"
                    (path / f"{role}.log").write_text(log)
        for description, cookie, expected in [
            ("original survivor", "2", "pass"),
            ("closed flow survives", "1", "reject"),
            ("replacement socket", "3", "reject"),
        ]:
            with self.subTest(description=description, expected=expected):
                last = dict(queries[-1], sockets={cookie: queries[-1]["sockets"]["2"]})
                if expected == "pass":
                    result = tcp_report.stream_queries(path, schedule, queries)
                    self.assertEqual(result["server"][9003], cookie)
                else:
                    with self.assertRaisesRegex(ValueError, "cookie"):
                        tcp_report.stream_queries(path, schedule, queries[:-1] + [last])

    def test_close_sequence(self) -> None:
        for description, command, reply, first in [
            ("single frame", "close", "closed 9", 9),
            ("first full block", "half-close", "closed 64", 1),
            ("after numbered ticks", "half-close", "closed 103", 40),
            ("one short", "half-close", "closed 63", None),
            ("zero", "close", "closed 0", None),
        ]:
            with self.subTest(description=description, expected=first):
                client, server = Mock(), Mock()
                client.call.side_effect = [reply, True]
                journal: list[Json] = []
                args = client, server, journal, 9002, 1, command
                if first is None:
                    with self.assertRaises(ValueError):
                        runner.close_stream(*args)
                    self.assertFalse(journal)
                else:
                    result = runner.close_stream(*args)
                    self.assertEqual(result["final_sequence"], int(reply.split()[1]))
                    self.assertEqual(journal[0]["Sequence"], first)
                    server.call.assert_called_once_with("wait-close", 9002)
                    self.assertEqual(client.call.call_args, call("wait-close", 9002))

    def test_sample_group(self) -> None:
        for description, replies, failure, expected in [
            ("all echoes drained", ["held", "held", "released", "released"], None, None),
            ("second probe failed", ["held", "", "released"], None, "drain"),
            ("verifier failed", ["held", "held", "released", "released"], RuntimeError("trace"), "trace"),
            ("release failed", ["held", "held", "released", ""], None, "release"),
        ]:
            with self.subTest(description=description, expected=expected):
                guest = Mock()
                guest.call.side_effect = replies

                def sample() -> None:
                    self.assertEqual(guest.call.call_args_list,
                                     [call("marker", "hold", p) for p in (9002, 9003)])
                    if failure:
                        raise failure

                if expected:
                    with self.assertRaisesRegex(RuntimeError, expected):
                        runner.sample_group(guest, [9002, 9003], sample)
                else:
                    runner.sample_group(guest, [9002, 9003], sample)
                ports = [9002] if expected == "drain" else [9002, 9003]
                self.assertEqual(guest.call.call_args_list[2:], [call("marker", "release", p) for p in ports])
