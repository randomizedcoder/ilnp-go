"""Exercise overlapping namespace tuples, MTU boundaries and pending close in a guest."""
import ctypes
import errno
import json
import os
import socket
import struct
import subprocess
import sys
import time
from collections.abc import Iterator, Sequence
from contextlib import ExitStack, contextmanager
from pathlib import Path
from typing import Any

type Pair = tuple[str, str, socket.socket, socket.socket]  # left and right namespace, client, server

IPV6_ILNP_STRICT = 79
IPV6_ILNP_INFO = 81
SO_NETNS_COOKIE = 71


def ip(*args: str) -> None:
    # Keep ethtool diagnostics out of the C probe's result stream.
    subprocess.run(["ip", *args], check=True, stdout=sys.stderr)


@contextmanager
def namespace(name: str) -> Iterator[None]:
    with open("/proc/self/ns/net", "rb") as original, open("/run/netns/" + name, "rb") as target:
        os.setns(target.fileno(), os.CLONE_NEWNET)
        try:
            yield
        finally:
            os.setns(original.fileno(), os.CLONE_NEWNET)


def endpoint(stack: ExitStack, name: str, size: int | None, addr: str, port: int) -> socket.socket:
    with namespace(name):
        conn = stack.enter_context(socket.socket(socket.AF_INET6))
        conn.settimeout(4)
        conn.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_V6ONLY, 1)
        if size is not None:
            conn.setsockopt(socket.IPPROTO_IPV6, IPV6_ILNP_STRICT, size)
        conn.bind((addr, port))
        return conn


def topology(stack: ExitStack, index: int) -> tuple[str, str]:
    left, right = f"left{index}", f"right{index}"
    for ns in left, right:
        ip("netns", "add", ns)
        stack.callback(ip, "netns", "del", ns)
        with namespace(ns):
            for knob in ("tcp_syncookies", "tcp_fastopen"):
                Path("/proc/sys/net/ipv4", knob).write_text("0")
    ip("link", "add", "name", "vleft", "netns", left, "type", "veth", "peer", "name", "vright", "netns", right)
    for ns, dev, suffix in ((left, "vleft", "1"), (right, "vright", "2")):
        ip("-n", ns, "link", "set", dev, "up")
        ip("-n", ns, "-6", "addr", "add", f"2001:db8:1::{suffix}/64", "dev", dev, "nodad")
        ip("netns", "exec", ns, "ethtool", "-K", dev, "gro", "off", "gso", "off", "tso", "off", "tx", "off")
    return left, right


def abi(case: str) -> None:
    with ExitStack() as stack:
        left, right = topology(stack, 0)
        subprocess.run(["/ilnp_tcp", "abi", case, "/run/netns/" + left, "/run/netns/" + right],
                       check=True, timeout=8)
    if subprocess.check_output(["ip", "netns", "list"]).strip():
        raise RuntimeError("namespace leak after " + case)


def check_bound_device(left: str, size: int) -> None:
    with namespace(left), socket.socket(socket.AF_INET6) as bound:
        bound.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_V6ONLY, 1)
        bound.setsockopt(socket.SOL_SOCKET, socket.SO_BINDTODEVICE, b"vleft\0")
        try:
            bound.setsockopt(socket.IPPROTO_IPV6, IPV6_ILNP_STRICT, size)
        except OSError as err:
            if err.errno != errno.EOPNOTSUPP:
                raise
        else:
            raise RuntimeError("device-bound strict socket accepted")


def pair(stack: ExitStack, index: int, size: int | None, *, mtu: int = 1500, receiver: str | None = None) -> Pair:
    left, right = topology(stack, index)
    if size is not None:
        check_bound_device(left, size)
    if mtu != 1500:
        set_mtu(left, right, mtu)
    listener = endpoint(stack, right, size, "2001:db8:1::2", 9002)
    if receiver == "server":
        listener.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 8192)
    listener.listen(1)
    client = endpoint(stack, left, size, "2001:db8:1::1", 40000)
    if receiver == "client":
        client.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 8192)
    client.connect(("2001:db8:1::2", 9002))
    server = stack.enter_context(listener.accept()[0])
    server.settimeout(4)
    listener.close()
    check_original_path(client, server, size)
    return left, right, client, server


def check_original_path(client: socket.socket, server: socket.socket, size: int | None) -> None:
    a, b = (socket.inet_pton(socket.AF_INET6, f"2001:db8:1::{suffix}") for suffix in (1, 2))
    for conn, local, peer in ((client, a, b), (server, b, a)):
        info = conn.getsockopt(socket.IPPROTO_IPV6, IPV6_ILNP_INFO, 44)
        expected = bytes(44) if size is None else struct.pack("=II16s16sI", 1, size, local, peer, size)
        if info != expected:
            raise RuntimeError("unexpected negotiation or original path changed")


def namespace_ids(pair: Pair) -> tuple[bytes, ...]:
    return tuple(conn.getsockopt(socket.SOL_SOCKET, SO_NETNS_COOKIE, 8) for conn in pair[2:])


def recreate(size: int) -> None:
    """NETNS-002. Leave a transfer outstanding while replacing the other pair."""
    with ExitStack() as stack:
        survivor = pair(stack, 0, size)
        client, server = survivor[2:]
        stable = namespace_ids(survivor)
        with ExitStack() as first:
            original = pair(first, 1, size)
            retired = namespace_ids(original)
            exchange([survivor, original], 0)
            client.sendall(b"in flight")
        if any(Path("/run/netns", name).exists() for name in original[:2]):
            raise RuntimeError("old namespaces still named")
        replacement = pair(stack, 1, size)
        if len(set(stable + retired + namespace_ids(replacement))) != 6:
            raise RuntimeError("expected six distinct network namespaces")
        receive(server, b"in flight")
        server.sendall(b"in flight")
        receive(client, b"in flight")
        for i in range(10):
            payloads = [(c, s, f"{name}-{size}-{i}".encode())
                        for name, (_, _, c, s) in (("survivor", survivor), ("new", replacement))]
            for c, _, data in payloads:
                c.sendall(data)
            for c, s, data in payloads:
                receive(s, data)
                s.sendall(data)
                receive(c, data)
        if namespace_ids(survivor) != stable:
            raise RuntimeError("surviving namespace changed")
        check_original_path(client, server, size)
        check_original_path(*replacement[2:], size)
    if subprocess.check_output(["ip", "netns", "list"]).strip():
        raise RuntimeError("namespace leak after recreation")
    print(f"NETNS-002 nonce={size} namespaces=6 survivor=10 replacement=10 residual=0", flush=True)


def receive(conn: socket.socket, expected: bytes | bytearray) -> bytearray:
    data = bytearray()
    while len(data) < len(expected):
        part = conn.recv(len(expected) - len(data))
        if not part:
            raise EOFError()
        data.extend(part)
    if data != expected:
        raise RuntimeError("payload crossed namespaces or changed")
    return data


def exchange(pairs: Sequence[Pair], delta: int) -> None:
    sent = []
    for i, (_, _, client, _) in enumerate(pairs):
        mss = client.getsockopt(socket.IPPROTO_TCP, socket.TCP_MAXSEG)
        if not 1000 <= mss <= 1440:
            raise RuntimeError(f"unexpected MSS {mss}")
        data = bytes([i + 1]) * (mss + delta)
        client.sendall(data)
        sent.append(data)
    for (_, _, client, server), data in zip(pairs, sent):
        receive(server, data)
        server.sendall(data)
        receive(client, data)


def retransmit(client: socket.socket, server: socket.socket) -> list[int]:
    def count() -> int:
        # Linux struct tcp_info.tcpi_total_retrans.
        return struct.unpack_from("=I", client.getsockopt(socket.IPPROTO_TCP, socket.TCP_INFO, 104), 100)[0]

    # Drop input on this accepted socket until the first TCP retransmission.
    # Linux sock_fprog points to a single classic BPF instruction, RET 0.
    reject = ctypes.create_string_buffer(struct.pack("=HBBI", 6, 0, 0, 0))
    program = struct.pack("@HP", 1, ctypes.addressof(reject))
    before = count()
    server.setsockopt(socket.SOL_SOCKET, 26, program)  # SO_ATTACH_FILTER
    try:
        client.sendall(b"retry")
        until = time.monotonic() + 3
        while count() == before:
            if time.monotonic() > until:
                raise TimeoutError("TCP did not retransmit")
            time.sleep(.02)
    finally:
        server.setsockopt(socket.SOL_SOCKET, 27, 0)  # SO_DETACH_FILTER
    after = count()
    receive(server, b"retry")
    server.sendall(b"echo")
    receive(client, b"echo")
    return [before, after]


def set_mtu(left: str, right: str, mtu: int) -> None:
    for ns, dev in ((left, "vleft"), (right, "vright")):
        ip("-n", ns, "link", "set", dev, "mtu", str(mtu))


def lower_mtu(pair: Pair, size: int) -> None:
    left, right, client, server = pair
    before = client.getsockopt(socket.IPPROTO_TCP, socket.TCP_MAXSEG)
    set_mtu(left, right, 1280)
    # Invalidate both cached routes and allow TCP to resynchronise its MSS.
    client.sendall(b"mtu")
    receive(server, b"mtu")
    server.sendall(b"mtu")
    receive(client, b"mtu")
    after = client.getsockopt(socket.IPPROTO_TCP, socket.TCP_MAXSEG)
    # IPv6, TCP, timestamps and one Destination Options header.
    overhead = 40 + 20 + 12 + 4 + size
    if (before, after) != (1500 - overhead, 1280 - overhead):
        raise RuntimeError(f"unexpected MSS change: {before} -> {after}")
    print(f"MSS {before} -> {after}", flush=True)
    for delta in (-1, 0, 1):
        exchange([pair], delta)


def wait_for_retry(observer: socket.socket, size: int) -> int:
    # Only count the two-locator offer on the original veth. Seeing it
    # twice proves that retry is active before we recycle the interface.
    deadline = time.monotonic() + 5
    expected = socket.inet_pton(socket.AF_INET6, "2001:db8:2::1")[:8]
    first: bytes | None = None
    seen = 0
    while seen < 2:
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            raise TimeoutError(f"only {seen} locator updates before interface reuse")
        observer.settimeout(remaining)
        packet = observer.recv(1500)
        if len(packet) != 40 + 4 + size + 32 or packet[6] != 60 or packet[40] != 58:
            continue
        body = packet[40 + 4 + size:]
        if body[0] == 156 and body[4:6] == bytes([2, 1]) and body[8:16] == expected:
            if first is not None and packet[40:] != first:
                raise RuntimeError("locator offer changed before retry")
            first = packet[40:]
            seen += 1
    return seen


def orderly_close(client: socket.socket, server: socket.socket) -> None:
    client.shutdown(socket.SHUT_WR)
    if server.recv(1):
        raise RuntimeError("missing FIN")
    server.close()
    if client.recv(1):
        raise RuntimeError("missing return FIN")
    client.close()


def retained_tuple(left: str) -> int:
    with namespace(left):
        states = [row.split()[3] for row in Path("/proc/net/tcp6").read_text().splitlines()[1:]
                  if row.split()[1].endswith(":9C40") and row.split()[2].endswith(":232A")]
        if states != ["06"]:
            raise RuntimeError(f"TIME_WAIT absent: {states}")
        with socket.socket(socket.AF_INET6) as retry:
            try:
                retry.bind(("2001:db8:1::1", 40000))
            except OSError as err:
                if err.errno != errno.EADDRINUSE:
                    raise
                return err.errno
            else:
                raise RuntimeError("early port reuse")


def pending_reset(stack: ExitStack, connection: Pair, size: int, *, reuse: bool = False) -> int:
    # Suppress LU acknowledgements while retaining the original TCP path.
    left, right, client, server = connection
    ip("-n", right, "-6", "rule", "add", "priority", "10", "ipproto", "58", "blackhole")
    ip("-n", left, "-6", "rule", "add", "from", "2001:db8:2::/64", "table", "102")
    for attempt in range(2 if reuse else 1):
        with namespace(right):
            observer = stack.enter_context(socket.socket(socket.AF_PACKET, socket.SOCK_DGRAM,
                                                         socket.htons(0x86DD)))
            observer.bind(("vright", 0x86DD))
        ip("-n", left, "link", "add", "name", "moving", "index", "42", "type", "veth",
           "peer", "name", "peer", "netns", right)
        ip("-n", left, "link", "set", "moving", "up")
        ip("-n", right, "link", "set", "peer", "up")
        ip("-n", left, "-6", "addr", "add", "2001:db8:2::1/64", "dev", "moving", "nodad")
        ip("-n", left, "-6", "route", "add", "2001:db8:1::2/128", "dev", "moving", "metric", "2048", "table", "102")
        offers = wait_for_retry(observer, size)
        observer.close()
        exchange([connection], 0)
        check_original_path(client, server, size)
        if reuse:
            print("observed two-locator offer and retry", flush=True)
            print(f"ROUTE-003 nonce={size} cycle={attempt + 1} index=42 path=A", flush=True)
            if attempt == 0:
                ip("-n", left, "link", "del", "moving")
    # Abort the socket while the offer is still pending.
    server.setsockopt(socket.SOL_SOCKET, socket.SO_LINGER, struct.pack("ii", 1, 0))
    server.close()
    try:
        client.recv(1)
    except ConnectionResetError:
        return offers
    else:
        raise RuntimeError("reset did not reach client")


def cycle(size: int, marker: str) -> dict[str, Any]:
    with ExitStack() as stack:
        connection = pair(stack, 0, size)
        client, server = connection[2:]
        ids = [int.from_bytes(cookie, sys.byteorder) for cookie in namespace_ids(connection)]
        data = marker.encode()
        client.sendall(data)
        server.sendall(receive(server, data))
        echo = receive(client, data).decode()
        check_original_path(client, server, size)
        orderly_close(client, server)
    return dict(size=size, namespaces=ids, echo=echo, close="ordered EOFs")


def exercise(size: int) -> None:
    with ExitStack() as stack:
        pairs = [pair(stack, i, size) for i in range(2)]
        for delta in (-1, 0, 1):
            exchange(pairs, delta)
        retransmit(*pairs[0][2:])
        lower_mtu(pairs[0], size)
        # The first pair closes normally. Check that TCP retains its tuple.
        left, _, client, server = pairs[0]
        orderly_close(client, server)
        retained_tuple(left)
        pending_reset(stack, pairs[1], size, reuse=True)
    if subprocess.check_output(["ip", "netns", "list"]).strip():
        raise RuntimeError("namespace leak")


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "abi":
        abi(sys.argv[2])
    elif len(sys.argv) == 4 and sys.argv[1] == "cycle":
        print(json.dumps(cycle(int(sys.argv[2]), sys.argv[3])))
    elif len(sys.argv) == 1:
        for nonce in (4, 12):
            exercise(nonce)
            print(f"NETNS-001 nonce={nonce} isolated=2 residual=0", flush=True)
            print(f"ROUTE-003 nonce={nonce} reset=received residual=0", flush=True)
            recreate(nonce)
            print(f"namespace stress passed for nonce length {nonce}", flush=True)
    else:
        raise SystemExit("usage: stress.py [abi ID | cycle SIZE MARKER]")
