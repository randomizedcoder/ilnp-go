"""Guest PID 1. Commands arrive over ttyS1, diagnostics go to ttyS0."""
import json
import os
import socket
import subprocess
import sys
import threading
import time
import traceback
import tty
from pathlib import Path

role = sys.argv[1]
control = os.open("/dev/ttyS1", os.O_RDWR | os.O_NOCTTY)
tty.setraw(control)
streams = {}


def run(*args):
    print("+", *args)
    return subprocess.check_output(args, text=True)


def ip(*args):
    return run("ip", *args)


def smoke(fail_after=None):
    owned = []
    try:
        for ns in ("client", "router", "server"):
            ip("netns", "add", ns)
            owned.append(ns)
        for i in range(5):
            if i == fail_after:
                return
            left = "client" if i < 4 else "server"
            ip("link", "add", f"v{i}", "netns", left, "type", "veth",
               "peer", "name", f"r{i}", "netns", "router")
            for ns, dev, host in [(left, f"v{i}", 2), ("router", f"r{i}", 1)]:
                ip("-n", ns, "link", "set", dev, "up")
                ip("-n", ns, "-6", "addr", "add", f"2001:db8:{i}::{host}/64",
                   "dev", dev, "nodad")
            ip("netns", "exec", left, "ping", "-6", "-c1", "-W2", f"2001:db8:{i}::1")
    finally:
        for ns in reversed(owned):
            ip("netns", "del", ns)
        if ip("netns", "list").strip():
            raise RuntimeError("namespace leak")


def receive(conn, size):
    buf = bytearray()
    while len(buf) < size:
        data = conn.recv(size - len(buf))
        if not data:
            raise EOFError()
        buf.extend(data)
    return buf


def listen(addr, port):
    server = socket.socket(socket.AF_INET6)
    server.bind((addr, port))
    server.listen()

    def serve():
        while True:
            conn, peer = server.accept()
            print("accepted", peer, port)
            if port == 9000:
                server.close()
            with conn:
                while data := conn.recv(4096):
                    conn.sendall(data)
            if port == 9000:
                return

    threading.Thread(target=serve, daemon=True).start()


def command(op, *args):
    if op == "smoke":
        smoke(2)
        smoke()
    elif op == "strict":
        dest, size = args
        for knob in ("tcp_syncookies", "tcp_fastopen"):
            Path("/proc/sys/net/ipv4", knob).write_text("0")
        streams["strict"] = subprocess.Popen(
            ["/ilnp_tcp", role, dest, size], stdin=subprocess.PIPE,
            stdout=subprocess.PIPE, text=True)
        return streams["strict"].stdout.readline().strip()
    elif op == "marker":
        probe = streams["strict"]
        probe.stdin.write(args[0] + "\n")
        probe.stdin.flush()
        return probe.stdout.readline().strip()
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
            if Path("/reference").exists():
                Path(f"/proc/sys/net/ipv6/conf/{name}/use_tempaddr").write_text("0")
                run("ethtool", "-K", name, "rx", "off", "sg", "off")
                print(run("ethtool", "-k", name))
        if Path("/reference").exists():
            for knob in Path("/proc/sys/net/ilnp6").iterdir():
                print(knob, knob.read_text())
    elif op == "ip":
        return ip(*args)
    elif op == "advertise":
        dev, prefix = args
        conf = Path(f"/run/{dev}.conf")
        conf.write_text(f"""interface {dev} {{
            AdvSendAdvert on;
            MinRtrAdvInterval 3;
            MaxRtrAdvInterval 4;
            prefix {prefix}/64 {{ AdvOnLink on; AdvAutonomous on; }};
        }};""")
        run("radvd", "-C", str(conf), "-p", f"/run/{dev}.pid", "-m", "stderr")
    elif op == "ready":
        dev, address = args
        for _ in range(100):
            result = ip("-6", "-o", "addr", "show", "dev", dev, "scope", "global")
            if address + "/64" in result and not any(x in result for x in ("tentative", "dadfailed", "deprecated")):
                return result
            time.sleep(.1)
        raise RuntimeError(result)
    elif op == "listen":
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
            if port == 9001:
                streams.pop(port).close()
        if echoed != marker.encode():
            raise ValueError("corrupt echo")
        return marker
    else:
        raise ValueError(op)
    return True


def reply(result):
    data = memoryview((json.dumps(result) + "\n").encode())
    while data:
        data = data[os.write(control, data):]


reply({"ok": role})
for line in os.fdopen(control, "rb", closefd=False):
    try:
        reply({"ok": command(*json.loads(line))})
    except Exception:
        reply({"error": traceback.format_exc()})
