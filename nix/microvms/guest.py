"""Guest PID 1. Separate console, command and probe channels."""
import errno
import json
import os
import signal
import socket
import subprocess
import sys
import threading
import time
import traceback
import tty
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path
from typing import IO, Any


def open_port(path: str, flags: int) -> int:
    # devtmpfs may still be registering the virtio ports when PID 1 starts.
    deadline = time.monotonic() + 2
    while True:
        try:
            return os.open(path, flags)
        except FileNotFoundError as error:
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise TimeoutError(f"waiting for {path}") from error
            time.sleep(min(0.01, remaining))


role = sys.argv[1]
if Path("/reference").exists():
    control = os.open("/dev/ttyS1", os.O_RDWR | os.O_NOCTTY)
    tty.setraw(control)
else:
    control = open_port("/dev/vport0p2", os.O_RDWR)
# Probes, sockets, radvd and the open topology, keyed by port, device or name.
streams: dict[Any, Any] = {}
console_lock = threading.Lock()


def diagnostic(line: str) -> None:
    with console_lock:
        sys.stdout.write(line)


def forward_records(pipe: IO[str], output: IO[str]) -> None:
    # libc may split a query across writes. Reassemble it on the probe's
    # private pipe before sharing the virtio port with other probes.
    with pipe:
        for line in pipe:
            with console_lock:
                output.write(line)


def run(*args: str) -> str:
    # PID 1 runs unbuffered. A multi-argument print would let a probe
    # write a complete record between the "+" and the final newline.
    diagnostic("+ " + " ".join(map(str, args)) + "\n")
    return subprocess.check_output(args, text=True)


def ip(*args: str) -> str:
    return run("ip", *args)


@contextmanager
def smoke(links: int) -> Iterator[str]:
    before = ip("netns", "list")
    owned = []
    try:
        for ns in ("client", "router", "server"):
            ip("netns", "add", ns)
            owned.append(ns)
        for i in range(links):
            left = "client" if i < 4 else "server"
            ip("link", "add", f"v{i}", "netns", left, "type", "veth",
               "peer", "name", f"r{i}", "netns", "router")
            for ns, dev, host in [(left, f"v{i}", 2), ("router", f"r{i}", 1)]:
                ip("-n", ns, "link", "set", dev, "up")
                ip("-n", ns, "-6", "addr", "add", f"2001:db8:{i}::{host}/64",
                   "dev", dev, "nodad")
            ip("netns", "exec", left, "ping", "-6", "-c1", "-W2", f"2001:db8:{i}::1")
        yield ip("netns", "list")
    finally:
        for ns in reversed(owned):
            ip("netns", "del", ns)
        if ip("netns", "list") != before:
            raise RuntimeError("namespace leak")


def receive(conn: socket.socket, size: int) -> bytearray:
    buf = bytearray()
    while len(buf) < size:
        data = conn.recv(size - len(buf))
        if not data:
            raise EOFError()
        buf.extend(data)
    return buf


def listen(addr: str, port: int) -> None:
    server = socket.socket(socket.AF_INET6)
    server.bind((addr, port))
    server.listen()

    def serve() -> None:
        while True:
            conn, peer = server.accept()
            diagnostic(f"accepted {peer} {port}\n")
            if port == 9000:
                server.close()
            with conn:
                while data := conn.recv(4096):
                    conn.sendall(data)
            if port == 9000:
                return

    threading.Thread(target=serve, daemon=True).start()


def children() -> set[int]:
    # PID 1 also adopts any children left behind by the cycle worker.
    pids: set[int] = set()
    for status in Path("/proc").glob("[0-9]*/status"):
        try:
            if "PPid:\t1" in status.read_text().splitlines():
                pids.add(int(status.parent.name))
        except FileNotFoundError:
            continue
    return pids


def command(op: str, *args: Any) -> Any:
    if op == "kernel-log":
        # Include whole ring buffer records below the console log level.
        marker = f"ILNP end of test {role}"
        Path("/dev/kmsg").write_text(marker + "\n")
        messages = []
        with open("/dev/kmsg", "rb", buffering=0, opener=lambda p, f: os.open(p, f | os.O_NONBLOCK)) as log:
            while True:
                record = os.read(log.fileno(), 65536).decode()
                messages.append(record)
                if record.partition(";")[2] == marker + "\n":
                    return messages
    elif op == "smoke":
        for links in (2, 5):
            with smoke(links):
                pass
    elif op == "smoke-open":
        streams["topology"] = smoke(*args)
        return streams["topology"].__enter__()
    elif op == "smoke-close":
        streams.pop("topology").__exit__(None, None, None)
        return ip("netns", "list")
    elif op == "stress":
        return run(sys.executable, "-u", "/stress.py")
    elif op == "cycle":
        _, size, marker = args
        if ip("netns", "list").strip():
            raise RuntimeError("namespace present before cycle")
        before = children()
        data = subprocess.check_output([sys.executable, "-B", "/stress.py", "cycle", str(size), marker],
                                       timeout=90)
        return dict(json.loads(data), boot=Path("/proc/sys/kernel/random/boot_id").read_text().strip(),
                    residual=ip("netns", "list").splitlines(), children=sorted(children() - before))
    elif op == "tcp":
        inputs, = args
        return json.loads(run(sys.executable, "-B", "/tcp_guest.py", json.dumps(inputs)))
    elif op == "abi-list":
        return run("/ilnp_tcp", "abi").splitlines()
    elif op == "abi":
        case, = args
        return run(sys.executable, "-u", "/stress.py", "abi", case).splitlines()
    elif op in ("strict", "ilnpnet"):
        dest, size, probe, port = args
        for knob in ("tcp_syncookies", "tcp_fastopen"):
            Path("/proc/sys/net/ipv4", knob).write_text("0")
        flags = ["-ilnpnet"] if op == "ilnpnet" else []
        if "probe_log" not in streams:
            fd = open_port("/dev/vport0p1", os.O_WRONLY)
            streams["probe_log"] = os.fdopen(fd, "w", buffering=1)
        # Go emits one write per record. Use the port directly so a probe
        # cannot acknowledge markers while its queries queue behind other
        # streams. Only libc needs a pipe to reassemble split records.
        output = subprocess.PIPE if probe == "/ilnp_tcp" else streams["probe_log"]
        streams[port] = subprocess.Popen(
            [probe, *flags, role, dest, size, str(port)], stdin=subprocess.PIPE,
            stdout=subprocess.PIPE, stderr=output, text=True)
        if streams[port].stderr is not None:
            threading.Thread(target=forward_records, args=(streams[port].stderr, streams["probe_log"]),
                             daemon=True).start()
        return streams[port].stdout.readline().strip()
    elif op == "marker":
        probe = streams[args[1]]
        probe.stdin.write(args[0] + "\n")
        probe.stdin.flush()
        return probe.stdout.readline().strip()
    elif op == "bulk-result":
        return streams[args[0]].stdout.readline().strip()
    elif op == "wait-close":
        probe = streams.pop(args[0])
        if probe.wait(timeout=5) != 0 or probe.stdout.read():
            raise RuntimeError("probe did not close cleanly")
        probe.stdin.close()
        probe.stdout.close()
    elif op == "reference":
        action, = args
        if action in ("ping", "tcp"):
            streams["ref"] = subprocess.Popen(
                ["/reference/ld-2.24-ilnp-1.3.so", "--library-path", "/reference",
                 "/reference/probe", action],
                stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
        else:
            streams["ref"].stdin.write(action + "\n")
            streams["ref"].stdin.flush()
        reply_line = streams["ref"].stdout.readline()
        if not reply_line:
            raise RuntimeError("reference probe exited")
        return reply_line.strip()
    elif op == "setup":
        Path("/proc/sys/net/ipv6/conf/all/forwarding").write_text(str(int(role == "router")))
        for name, mac in args:
            dev, = [p.parent.name for p in Path("/sys/class/net").glob("*/address")
                    if p.read_text().strip() == mac]
            ip("link", "set", dev, "name", name)
            run("ethtool", "-K", name, "gro", "off", "gso", "off", "tso", "off", "tx", "off")
            # Like the router's static global addresses, its fixed MAC-derived
            # link-local addresses are unique on these private links. Make them
            # usable immediately so radvd can answer the first solicitation.
            if role == "router" and name in ("r0", "r1", "r2", "r3"):
                Path("/proc/sys/net/ipv6/conf", name, "dad_transmits").write_text("0")
            if Path("/reference").exists():
                Path(f"/proc/sys/net/ipv6/conf/{name}/use_tempaddr").write_text("0")
                run("ethtool", "-K", name, "rx", "off", "sg", "off")
                print(run("ethtool", "-k", name))
        if Path("/reference").exists():
            for setting in Path("/proc/sys/net/ilnp6").iterdir():
                print(setting, setting.read_text())
    elif op == "ip":
        return ip(*args)
    elif op == "mtu":
        dev, = args
        link, = json.loads(ip("-j", "link", "show", dev))
        settings = dict(line.strip().split(": ", 1) for line in run("ethtool", "-k", dev).splitlines()
                        if ": " in line)
        features = ("generic-receive-offload", "generic-segmentation-offload",
                    "tcp-segmentation-offload", "tx-checksumming")
        return dict(mtu=link["mtu"], up="UP" in link["flags"],
                    offloads=any(settings[name].split()[0] != "off" for name in features))
    elif op == "reject-address":
        dev, address = args
        result = subprocess.run(["ip", "-6", "addr", "add", address + "/64", "dev", dev, "nodad"],
                                capture_output=True, text=True)
        # iproute2 may print EINVAL alone or the extended netlink message.
        if (result.returncode != 2 or not any(message in result.stderr for message in
                                             ("Invalid argument", "IPv6 is disabled on this device"))
                or Path("/proc/sys/net/ipv6/conf", dev).exists()
                or ip("-6", "addr", "show", "dev", dev).strip()
                or ip("-6", "route", "show", "dev", dev).strip()):
            raise RuntimeError((dev, result.returncode, result.stderr))
        return result.stderr.strip()
    elif op == "unreachable":
        dest, source, dev = args
        # The minimal initrd has no /etc/protocols.
        lookup = subprocess.run(["ip", "-6", "route", "get", dest, "from", source, "oif", dev,
                                 "ipproto", str(socket.IPPROTO_TCP)], capture_output=True, text=True)
        if lookup.returncode != 2 or "Network is unreachable" not in lookup.stderr:
            raise RuntimeError((lookup.returncode, lookup.stdout, lookup.stderr))
        return lookup.stderr.strip()
    elif op == "stop-ra":
        proc = streams.pop(args[0])
        proc.send_signal(signal.SIGTERM)
        proc.wait(timeout=3)
    elif op == "advertise":
        dev, prefix = args
        conf = Path(f"/run/{dev}.conf")
        conf.write_text(f"""interface {dev} {{
            AdvSendAdvert on;
            MinRtrAdvInterval 3;
            MaxRtrAdvInterval 4;
            prefix {prefix}/64 {{ AdvOnLink on; AdvAutonomous on; }};
        }};""")
        streams[dev] = subprocess.Popen(["radvd", "-n", "-C", str(conf),
                                         "-p", f"/run/{dev}.pid", "-m", "stderr"])
    elif op == "extend-dad":
        # Only the disposable client's candidate interface is affected.
        transmits = Path("/proc/sys/net/ipv6/conf/c1/dad_transmits")
        transmits.write_text("4")
        return int(transmits.read_text())
    elif op == "tentative":
        address, = args
        for _ in range(100):
            addresses = ip("-6", "-o", "addr", "show", "dev", "c1", "scope", "global")
            if address + "/64" in addresses:
                if "tentative" not in addresses or "dadfailed" in addresses:
                    raise RuntimeError(addresses)
                return addresses
            time.sleep(.1)
        raise RuntimeError("missing tentative address on c1")
    elif op == "ready":
        dev, address = args
        for _ in range(100):
            addresses = ip("-6", "-o", "addr", "show", "dev", dev, "scope", "global")
            if address + "/64" in addresses and not any(x in addresses for x in ("tentative", "dadfailed", "deprecated")):
                return addresses
            time.sleep(.1)
        raise RuntimeError(addresses)
    elif op == "ordinary-listener":
        listen(args[0], 9002)
    elif op == "reject-plain":
        proc = subprocess.Popen(["/ilnp_tcp", "client", *args], stdin=subprocess.PIPE,
                                stdout=subprocess.PIPE)
        assert proc.stdout is not None
        try:
            proc.wait(timeout=2)
        except subprocess.TimeoutExpired:
            proc.terminate()
            proc.wait(timeout=2)
        if proc.stdout.read() or proc.returncode != -signal.SIGTERM:
            raise RuntimeError("strict negotiation did not stay pending against plain peer")
        return "rejected"
    elif op == "disabled":
        with socket.socket(socket.AF_INET6) as conn:
            conn.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_V6ONLY, 1)
            try:
                conn.setsockopt(socket.IPPROTO_IPV6, 79, 4)
            except OSError as error:
                if error.errno == errno.ENOPROTOOPT:
                    return "ENOPROTOOPT"
                raise
            raise RuntimeError("strict mode available on disabled kernel")
    elif op == "udp":
        with socket.socket(socket.AF_INET6, socket.SOCK_DGRAM) as conn:
            conn.settimeout(3)
            conn.bind((args[0], 0))
            conn.connect((args[1], 9001))
            conn.send(args[2].encode())
            return conn.recv(1024).decode()
    elif op == "listen":
        udp = socket.socket(socket.AF_INET6, socket.SOCK_DGRAM)
        udp.bind((args[0], 9001))

        def serve_udp() -> None:
            while True:
                data, peer = udp.recvfrom(1024)
                udp.sendto(data, peer)

        threading.Thread(target=serve_udp, daemon=True).start()
        for port in (9000, 9001):
            listen(args[0], port)
    elif op == "dial":
        source, dest, port = args
        conn = socket.socket(socket.AF_INET6)
        conn.settimeout(4)
        conn.bind((source, 0))
        conn.connect((dest, port))
        streams[port] = conn
        return conn.getsockname()
    elif op == "echo":
        port, marker = args
        conn = streams[port]
        try:
            conn.sendall(marker.encode())
            echoed = receive(conn, len(marker))
        except (TimeoutError, ConnectionError, EOFError) as error:
            return type(error).__name__
        finally:
            if port in (9001, 9002):
                streams.pop(port).close()
        if echoed != marker.encode():
            raise ValueError("corrupt echo")
        return marker
    else:
        raise ValueError(op)
    return True


def reply(result: Any) -> None:
    data = memoryview((json.dumps(result) + "\n").encode())
    while data:
        data = data[os.write(control, data):]


reply({"ok": role})
for line in os.fdopen(control, "rb", closefd=False):
    try:
        reply({"ok": command(*json.loads(line))})
    except Exception:
        reply({"error": traceback.format_exc()})
