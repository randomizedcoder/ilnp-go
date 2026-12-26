"""Run one T06 stream or MTU case in a fresh pair of guest namespaces."""
import hashlib
import json
import select
import socket
import struct
import subprocess
import sys
import time
from contextlib import ExitStack

import stress


def identity(conn):
    # SO_COOKIE is a native u64 on the x86_64 guest.
    cookie, = struct.unpack("=Q", conn.getsockopt(socket.SOL_SOCKET, 57, 8))
    return [cookie, conn.getsockname(), conn.getpeername()]


def echo(client, server, data):
    client.sendall(data)
    server.sendall(stress.receive(server, data))
    return stress.receive(client, data)


def record(client, server, length):
    data = bytes(range(length))
    delimiter = b"\xffend"
    # Exercise send(0) even on Python implementations where sendall(b"") is a no-op.
    if client.send(data) != length:
        raise RuntimeError("short record write")
    client.sendall(delimiter)
    actual = stress.receive(server, data + delimiter)
    server.sendall(actual)
    stress.receive(client, actual)
    return dict(length=len(actual) - len(delimiter), delimiter=actual[-len(delimiter):].hex())


def window(sender):
    # Linux tcp_info.tcpi_snd_wnd, scaled peer receive window in bytes.
    return struct.unpack_from("=I", sender.getsockopt(socket.IPPROTO_TCP, socket.TCP_INFO, 232), 228)[0]


def pressure(sender, receiver):
    data = hashlib.shake_256(b"TCP-006").digest(256 * 1024)
    sender.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 8192)
    sender.setblocking(False)
    sent = blocked = 0
    windows = [window(sender)]

    def fill():
        nonlocal sent, blocked
        while sent < len(data):
            try:
                n = sender.send(memoryview(data)[sent:])
            except BlockingIOError:
                blocked += 1
                return
            if not n:
                raise EOFError("sender stalled")
            sent += n

    try:
        fill()
        start = time.monotonic_ns()
        time.sleep(.5)
        fill()
        elapsed = time.monotonic_ns() - start
        windows.append(window(sender))
        paused = sent
        received = bytearray()
        drain = time.monotonic_ns()
        deadline = drain / 1e9 + 8
        while len(received) < len(data):
            readers, writers, _ = select.select([receiver], [sender] if sent < len(data) else [], [],
                                                 max(0, deadline - time.monotonic()))
            if not readers and not writers:
                raise TimeoutError(f"drain exceeded 8 s, sent={sent} received={len(received)} "
                                   f"paused={paused} windows={windows + [window(sender)]} blocked={blocked}")
            if readers:
                part = receiver.recv(65536)
                if not part:
                    raise EOFError("short pressure record")
                received.extend(part)
            if writers:
                fill()
        drain_ns = time.monotonic_ns() - drain
        if received != data:
            raise RuntimeError("backpressure stream changed")
    finally:
        sender.settimeout(4)
    followup = echo(sender, receiver, b"next")
    windows.append(window(sender))
    return dict(rcvbuf=receiver.getsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF),
                windows=windows, blocked=blocked, pause_ns=elapsed, paused=paused,
                drain_ns=drain_ns, received=len(received), digest=hashlib.sha256(received).hexdigest(),
                next=followup.decode())


def path_state(connection):
    left, right, client, server = connection
    states = []
    for ns, dev, conn in ((left, "vleft", client), (right, "vright", server)):
        info = conn.getsockopt(socket.IPPROTO_TCP, socket.TCP_INFO, 8)
        if not info[5] & 1:  # TCPI_OPT_TIMESTAMPS
            raise RuntimeError("TCP timestamps missing")
        lines = subprocess.check_output(["ip", "netns", "exec", ns, "ethtool", "-k", dev], text=True)
        flags = dict(line.strip().split(": ", 1) for line in lines.splitlines() if ": " in line)
        features = ("generic-receive-offload", "generic-segmentation-offload",
                    "tcp-segmentation-offload", "tx-checksumming")
        if any(flags[name].split()[0] != "off" for name in features):
            raise RuntimeError(f"unexpected offloads on {dev}: {flags}")
        link, = json.loads(subprocess.check_output(["ip", "-n", ns, "-j", "link", "show", dev]))
        states.append(dict(mtu=link["mtu"], timestamps=True, offloads=False,
                           mss=conn.getsockopt(socket.IPPROTO_TCP, socket.TCP_MAXSEG)))
    return states


def capture(stack, ns, dev):
    with stress.namespace(ns):
        observer = stack.enter_context(socket.socket(socket.AF_PACKET, socket.SOCK_DGRAM, socket.htons(0x86DD)))
        observer.bind((dev, 0x86DD))
        observer.setblocking(False)
        return observer


def lengths(observer, size, ports):
    result = []
    while True:
        try:
            packet = observer.recv(65535)
        except BlockingIOError:
            return result
        if packet[6] != 60 or packet[40] != 6:
            continue
        offset = 40 + (packet[41] + 1) * 8
        if (offset != 44 + size or packet[42:44] != bytes((0x8b, size))
                or len(packet) != 40 + int.from_bytes(packet[4:6], "big")
                or struct.unpack_from("!HH", packet, offset) != ports):
            raise RuntimeError("unexpected IPv6 or TCP header")
        header = (packet[offset + 12] >> 4) * 4
        if header != 32 or len(packet) < offset + header:
            raise RuntimeError("unexpected TCP header length")
        if len(packet) > offset + header:
            result.append(len(packet))


def mtu_case(connection, size, length):
    left, right, client, server = connection
    paths = [path_state(connection)]
    if length is None:
        stress.set_mtu(left, right, 1280)
        length = 3
    data = hashlib.shake_256(b"MTU-002").digest(length)
    with ExitStack() as stack:
        forward = capture(stack, right, "vright")
        reverse = capture(stack, left, "vleft")
        actual = echo(client, server, data)
        packets = [lengths(forward, size, (40000, 9002)), lengths(reverse, size, (9002, 40000))]
    paths.append(path_state(connection))
    return dict(paths=paths, packets=packets, echoed=len(actual))


def run(case, size, mtu=1500, length=None, receiver=None):
    with ExitStack() as stack:
        connection = stress.pair(stack, 0, size, mtu=mtu, receiver=receiver)
        left, _, client, server = connection
        result = dict(case=case, size=size, before=[identity(client), identity(server)])
        if case.startswith("TCP-002/"):
            result.update(record(client, server, length))
        elif case == "TCP-003":
            result["retransmits"] = stress.retransmit(client, server)
            result["next"] = echo(client, server, b"next").decode()
        elif case == "TCP-004":
            echo(client, server, b"last")
        elif case == "TCP-006":
            sender, reader = {"client": (server, client), "server": (client, server)}[receiver]
            result.update(pressure(sender, reader), receiver=receiver)
        elif case.startswith("MTU-"):
            result.update(mtu_case(connection, size, length))
        elif case != "TCP-007":
            raise ValueError(case)
        stress.check_original_path(client, server, size)
        result["after"] = [identity(client), identity(server)]
        if case == "TCP-007":
            result["offers"] = stress.pending_reset(stack, connection, size)
            result["close"] = "ECONNRESET"
        else:
            stress.orderly_close(client, server)
            result["close"] = "ordered EOFs"
            if case == "TCP-004":
                result["bind_errno"] = stress.retained_tuple(left)
                result["state"] = "TIME_WAIT"
    result["residual"] = subprocess.check_output(["ip", "netns", "list"], text=True).splitlines()
    return result


if __name__ == "__main__":
    print(json.dumps(run(**json.loads(sys.argv[1]))))
