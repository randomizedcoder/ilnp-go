"""Table-driven checks of T06 inputs, observations and transcript completeness."""
import errno
import hashlib
import socket
import struct
import unittest
from copy import deepcopy
from pathlib import Path
from unittest.mock import Mock

import stress
import tcp_guest
import tcp_matrix
import tcp_report
from wire import Json


def observed(inputs: Json, index: int = 0) -> Json:
    case, size = inputs["case"], inputs["size"]
    mtu, length = inputs.get("mtu", 1500), inputs.get("length")
    a, b = ["2001:db8:1::1", 40000, 0, 0], ["2001:db8:1::2", 9002, 0, 0]
    peers = [[2 * index + 1, a, b], [2 * index + 2, b, a]]
    row: Json = dict(case=case, size=size, before=peers, after=deepcopy(peers), residual=[], close="ordered EOFs")
    if case.startswith("TCP-002/"):
        row.update(length=length, delimiter="ff656e64")
    elif case == "TCP-003":
        row.update(retransmits=[0, 1], next="next")
    elif case == "TCP-004":
        row.update(state="TIME_WAIT", bind_errno=errno.EADDRINUSE)
    elif case == "TCP-006":
        data = hashlib.shake_256(b"TCP-006").digest(262144)
        row.update(receiver=inputs["receiver"], windows=[8192, 0, 8192], pause_ns=500_000_000, drain_ns=8_000_000_000, blocked=2, paused=12000, received=262144,
                   rcvbuf=16384, digest=hashlib.sha256(data).hexdigest(), next="next")
    elif case == "TCP-007":
        row.update(offers=2, close="ECONNRESET")
    else:
        overhead = 76 + size
        target = 1280 if length is None else mtu
        length = length or 3
        packets = [min(target, length + overhead)]
        if length + overhead > target:
            packets.append(overhead + 1)
        row.update(paths=[[dict(mtu=m, timestamps=True, offloads=False, mss=m-overhead) for _ in range(2)]
                          for m in (mtu, target)], echoed=length, packets=[packets, packets])
    return row


class TCPTest(unittest.TestCase):
    def test_plan(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = tcp_report.namespace_rows(plan.read_text())
        self.assertEqual(len(rows), 23)
        cases = list(tcp_matrix.cases())
        self.assertEqual(len(cases), 36)
        for case, row in rows.items():
            sizes = [args["size"] for args in cases if args["case"] == case]
            expected: list[int | None] = [4, 12] if case.startswith("TCP") else [int(case.split("/")[1].split("-")[0])]
            if case == "TCP-006":
                expected = [None, None, 4, 4, 12, 12]
            with self.subTest(case=case, description=row["description"], expected=row["expected"]):
                self.assertEqual(sizes, expected)

    def test_transcript(self) -> None:
        rows = [observed(args, i) for i, args in enumerate(tcp_matrix.cases())]
        events = [(i, ["tcp", args], {"ok": rows[i]}) for i, args in enumerate(tcp_matrix.cases())]
        result = dict(cases=rows)
        self.assertEqual(len(tcp_report.reconcile(result, events)), 23)
        for description, edited, expected in (
            ("missing last", events[:-1], "unexpected TCP case"),
            ("duplicate", events + events[:1], "unexpected TCP case"),
            ("unexpected order", events[::-1], "unexpected TCP case"),
            ("different result", events[:-1] + [(33, events[-1][1], events[0][2])], "mismatch"),
        ):
            with self.subTest(description, expected=expected), self.assertRaisesRegex(ValueError, expected):
                tcp_report.reconcile(result, edited)
        rows[1].update(before=rows[0]["before"], after=rows[0]["after"])
        with self.assertRaisesRegex(ValueError, "reused socket"):
            tcp_report.reconcile(result, events)

    def test_assertions(self) -> None:
        cases = {args["case"]: args for args in tcp_matrix.cases()}
        for description, case, changed, expected in (
            ("empty record", "TCP-002/0", {}, None),
            ("one extra byte", "TCP-002/0", dict(length=1), "record"),
            ("wrong delimiter", "TCP-002/65", dict(delimiter="00"), "delimiter"),
            ("missing retransmission", "TCP-003", dict(retransmits=[4, 4]), "retransmission"),
            ("lost follow-up", "TCP-003", dict(next="retry"), "recovery"),
            ("unexpected reset", "TCP-004", dict(close="ECONNRESET"), "EOF"),
            ("wrong bind error", "TCP-004", dict(bind_errno=errno.EINVAL), "retained"),
            ("short pause", "TCP-006", dict(pause_ns=499_999_999), "backpressure"),
            ("wrong direction", "TCP-006", dict(receiver="server"), "backpressure"),
            ("late drain", "TCP-006", dict(drain_ns=8_000_000_001), "backpressure"),
            ("no blocked send", "TCP-006", dict(blocked=0), "backpressure"),
            ("fully buffered", "TCP-006", dict(paused=262144), "backpressure"),
            ("no window pressure", "TCP-006", dict(windows=[10, 10, 10]), "backpressure"),
            ("corrupt transfer", "TCP-006", dict(digest="00"), "recovery"),
            ("retry absent", "TCP-007", dict(offers=1), "retry"),
            ("unexpected FIN", "TCP-007", dict(close="ordered EOFs"), "ECONNRESET"),
            ("leaked namespace", "TCP-007", dict(residual=["left0"]), "cleanup"),
            ("one byte over MTU", "MTU-002/4-1500-1421", dict(packets=[[1501], [1500, 81]]), "sizes"),
            ("missing reverse packet", "MTU-002/12-1280-1193", dict(packets=[[1280, 89], [1280]]), "sizes"),
            ("wrong echo", "MTU-001/12", dict(echoed=4), "sizes"),
        ):
            with self.subTest(description, expected=expected or "pass"):
                args = cases[case]
                row = {**observed(args), **changed}
                if expected is None:
                    tcp_matrix.check(args, row)
                else:
                    with self.assertRaisesRegex(ValueError, expected):
                        tcp_matrix.check(args, row)

    def test_both_endpoints(self) -> None:
        args = dict(case="MTU-001/4", size=4)
        for index in (0, 1):
            for field, value in (("mss", 1420), ("offloads", True), ("timestamps", False), ("mtu", 1500)):
                row = observed(args)
                row["paths"][1][index][field] = value
                with self.subTest(index=index, field=field), self.assertRaisesRegex(ValueError, "MSS"):
                    tcp_matrix.check(args, row)
            row = observed(args)
            row["after"][index][0] += 10
            with self.assertRaisesRegex(ValueError, "identity"):
                tcp_matrix.check(args, row)

    def test_empty_send_and_fragmented_delimiter(self) -> None:
        client, server = Mock(), Mock()
        client.send.return_value = 0
        client.recv.return_value = b"\xffend"
        server.recv.side_effect = [b"\xff", b"en", b"d"]
        self.assertEqual(tcp_guest.record(client, server, 0), dict(length=0, delimiter="ff656e64"))
        client.send.assert_called_once_with(b"")
        for description, data, expected in (("early EOF", b"", EOFError), ("extra byte", b"x\xffen", RuntimeError)):
            with self.subTest(description), self.assertRaises(expected):
                server.recv.side_effect = [data]
                tcp_guest.record(client, server, 0)

    def test_half_close(self) -> None:
        for description, reads, expected in (
            ("both drained", (b"", b""), None),
            ("extra forward byte", (b"x", b""), "missing FIN"),
            ("duplicate echo", (b"", b"x"), "return FIN"),
        ):
            with self.subTest(description, expected=expected or "pass"):
                client, server = Mock(), Mock()
                server.recv.return_value, client.recv.return_value = reads
                if expected is None:
                    stress.orderly_close(client, server)
                    client.shutdown.assert_called_once_with(socket.SHUT_WR)
                else:
                    with self.assertRaisesRegex(RuntimeError, expected):
                        stress.orderly_close(client, server)

    def test_retry(self) -> None:
        packet = bytearray(80)
        packet[6] = 60
        packet[40:44] = bytes((58, 0, 0x8b, 4))
        packet[48] = 156
        packet[52:54] = bytes((2, 1))
        packet[56:64] = socket.inet_pton(socket.AF_INET6, "2001:db8:2::1")[:8]
        for description, offset, expected in (
            ("same offer", None, 2),
            ("nonce changed", 44, "offer changed"),
            ("second prefix changed", 68, "offer changed"),
        ):
            retry = packet.copy()
            if offset is not None:
                retry[offset] ^= 1
            observer = Mock()
            observer.recv.side_effect = [packet, retry]
            with self.subTest(description, expected=expected):
                if expected == 2:
                    self.assertEqual(stress.wait_for_retry(observer, 4), expected)
                else:
                    with self.assertRaisesRegex(RuntimeError, str(expected)):
                        stress.wait_for_retry(observer, 4)

    def test_plain_control(self) -> None:
        client, server = Mock(), Mock()
        client.getsockopt.return_value = bytes(44)
        for description, flag, expected in (
            ("ordinary control", 0, "pass"),
            ("negotiated strict socket", 1, "negotiation"),
        ):
            server.getsockopt.return_value = bytes([flag]) + bytes(43)
            with self.subTest(description, expected=expected):
                if expected == "pass":
                    stress.check_original_path(client, server, None)
                else:
                    with self.assertRaisesRegex(RuntimeError, expected):
                        stress.check_original_path(client, server, None)

    def test_capture(self) -> None:
        packet = bytearray(81)
        struct.pack_into("!HB", packet, 4, 41, 60)
        packet[40:44] = bytes((6, 0, 0x8b, 4))
        struct.pack_into("!HH", packet, 48, 40000, 9002)
        packet[60] = 8 << 4
        observer = Mock()
        observer.recv.side_effect = [packet, BlockingIOError()]
        self.assertEqual(tcp_guest.lengths(observer, 4, (40000, 9002)), [81])
        for description, offset, byte in (("wrong length", 5, 42), ("wrong port", 48, 0),
                                           ("wrong nonce size", 43, 12),
                                           ("unexpected option size", 41, 1), ("short TCP header", 60, 0)):
            changed = packet.copy()
            changed[offset] = byte
            observer.recv.side_effect = [changed]
            with self.subTest(description), self.assertRaises(RuntimeError):
                tcp_guest.lengths(observer, 4, (40000, 9002))
