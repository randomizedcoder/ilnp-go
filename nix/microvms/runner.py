"""Drive isolated QEMU guests via serial JSON. All network links are private."""
import argparse
import json
import os
import secrets
import selectors
import signal
import subprocess
import tempfile
import time
from contextlib import ExitStack
from pathlib import Path

ROLES = ("router", "client", "server")
LINKS = [(f"r{i}", f"c{i}", f"2001:db8:10:{i:x}::") for i in range(4)]
LINKS.append(("rs", "s0", "2001:db8:1140:1000::"))
TOKEN = "::14:4fff:ff20:ee65"
SERVER = LINKS[-1][2][:-2] + ":14:4fff:ff20:ee64"


def interfaces(role):
    for i, (router, endpoint, _) in enumerate(LINKS):
        if role == "router" or role == ("server" if endpoint == "s0" else "client"):
            local, remote = (router, endpoint) if role == "router" else (endpoint, router)
            yield local, remote, f"52:54:00:12:0{ROLES.index(role)}:0{i}"


def stop(proc):
    if proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()


class Guest:
    def __init__(self, stack, role, kernel, image, tmp, out):
        self.role = role
        args = ["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-m", "1024",
                "-nodefaults", "-no-reboot", "-display", "none", "-kernel", kernel,
                "-initrd", image, "-append", "console=ttyS0 panic=1",
                "-serial", f"file:{out}/{role}.log", "-serial", "stdio"]
        for local, remote, mac in interfaces(role):
            args += ["-netdev", f"dgram,id={local},local.type=unix,local.path={local},"
                     f"remote.type=unix,remote.path={remote}",
                     "-device", f"virtio-net-pci,netdev={local},mac={mac}"]
            if role == "router":
                args += ["-object", f"filter-dump,id=cap{local},netdev={local},"
                         f"file={out}/{local}.pcap,maxlen=65535"]
        (out / f"{role}.json").write_text(json.dumps(args))
        self.proc = subprocess.Popen(args, cwd=tmp, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                     stderr=stack.enter_context((out / f"{role}.err").open("w")))
        stack.callback(stop, self.proc)
        self.log = stack.enter_context((out / f"{role}.jsonl").open("w"))
        self.deadline = time.monotonic() + 90

    def call(self, *args):
        if args:
            self.proc.stdin.write((json.dumps(args) + "\n").encode())
            self.proc.stdin.flush()
        limit = min(self.deadline, time.monotonic() + (16 if args else 90))
        buf = bytearray()
        with selectors.DefaultSelector() as poll:
            poll.register(self.proc.stdout, selectors.EVENT_READ)
            while not buf.endswith(b"\n"):
                if not poll.select(max(0, limit - time.monotonic())):
                    raise TimeoutError((self.role, args))
                part = os.read(self.proc.stdout.fileno(), 4096)
                if not part:
                    raise EOFError((self.role, args))
                buf.extend(part)
        response = json.loads(buf)
        print(json.dumps([time.monotonic(), args, response]), file=self.log, flush=True)
        if "error" in response:
            raise RuntimeError((self.role, args, response["error"]))
        return response["ok"]

    def ip(self, *args):
        return self.call("ip", *args)

    def up(self, dev):
        self.ip("link", "set", dev, "up")


def control(router, client, server, out, reference=None, strict=None):
    for guest in (router, client, server):
        guest.call("setup", *[(dev, mac) for dev, _, mac in interfaces(guest.role)])
    for dev, _, _ in LINKS:
        if (out / f"{dev}.pcap").stat().st_size < 24:
            raise RuntimeError(f"capture missing on {dev}")
    rs, s, fixed = LINKS[-1]
    router.up(rs)
    router.ip("-6", "addr", "add", fixed + "1/64", "dev", rs, "nodad")
    server.up(s)
    server.ip("-6", "addr", "add", SERVER + "/64", "dev", s)
    server.call("ready", s, SERVER)
    server.ip("-6", "route", "add", "default", "via", fixed + "1", "dev", s)
    server.call("listen", SERVER)

    def echo(port):
        marker = secrets.token_hex(16)
        result = client.call("echo", port, marker)
        if result != marker:
            raise RuntimeError(result)

    def reference_echo():
        marker = secrets.token_hex(16)
        if client.call("reference", marker) != marker:
            raise RuntimeError("historical marker mismatch")

    for i, (r, c, prefix) in enumerate(LINKS[:-1]):
        address = prefix[:-2] + ":" + TOKEN[2:]
        client.ip("token", "set", TOKEN, "dev", c)
        client.up(c)
        router.up(r)
        router.ip("-6", "addr", "add", prefix + "1/64", "dev", r, "nodad")
        router.call("advertise", r, prefix)
        client.call("ready", c, address)
        client.ip("-6", "route", "add", "table", str(100 + i), prefix + "/64", "dev", c)
        client.ip("-6", "rule", "add", "from", prefix + "/64", "table", str(100 + i))
        client.ip("-6", "route", "add", "table", str(100 + i), "default",
                  "via", prefix + "1", "dev", c)
        if f"dev {c} " not in client.ip("-6", "route", "get", SERVER, "from", address):
            raise RuntimeError("wrong client path")
        if f"dev {r} " not in router.ip("-6", "route", "get", address):
            raise RuntimeError("wrong return path")
        if strict:
            if server.call("strict", SERVER, strict) != "listening":
                raise RuntimeError("strict listener failed")
            if client.call("strict", SERVER, strict) != "connected":
                raise RuntimeError("strict handshake failed")
            for _ in range(10):
                marker = secrets.token_hex(16)
                if client.call("marker", marker) != marker:
                    raise RuntimeError("strict echo mismatch")
            client.call("dial", address, SERVER, 9001)
            echo(9001)
            return
        if reference:
            if i == 0:
                if client.call("reference", reference) != "ready":
                    raise RuntimeError("probe startup")
                reference_echo()
                continue
            reference_echo()
        if i == 0:
            client.call("dial", address, SERVER, 9000)
            for _ in range(10):
                echo(9000)
        else:
            old_r, old_c, old_prefix = LINKS[i-1]
            if not reference and i == 1:
                echo(9000)
            client.ip("link", "set", old_c, "down")
            router.ip("-6", "addr", "del", old_prefix + "1/64", "dev", old_r)
            router.ip("link", "set", old_r, "down")
            if router.ip("-6", "route", "show", "exact", old_prefix + "/64").strip():
                raise RuntimeError("old route survived")
        if reference:
            reference_echo()
            return
        client.call("dial", address, SERVER, 9001)
        if i == 1:
            result = client.call("echo", 9000, secrets.token_hex(16))
            if result not in ("TimeoutError", "ConnectionResetError", "BrokenPipeError", "EOFError"):
                raise RuntimeError(f"unexpected post-cut result {result}")
        echo(9001)
        print(f"link {i} verified", flush=True)


def scenario(args, out, reference):
    print(f"Artifacts in {out}", flush=True)
    endpoint = args.old_kernel if reference else args.kernel
    strict = args.nonce if args.mode == "c" else None
    if strict:
        endpoint = os.environ["ILNP_DEV_KERNEL"]
    result = {"mode": args.mode, "kernel": endpoint, "nonce_size": strict,
              "experiment": reference, "pass": False}
    try:
        with ExitStack() as stack:
            tmp = stack.enter_context(tempfile.TemporaryDirectory(dir="/tmp"))
            guests = [Guest(stack, role, args.kernel if role == "router" else endpoint, image, tmp, out)
                      for role, image in zip(ROLES, [args.images[0], *args.old_images] if reference else args.images)
                      if args.mode != "smoke" or role == "router"]
            for guest in guests:
                if guest.call() != guest.role:
                    raise RuntimeError("guest role mismatch")
            deadline = time.monotonic() + 180
            for guest in guests:
                guest.deadline = deadline
            if args.mode == "smoke":
                guests[0].call("smoke")
            else:
                control(*guests, out, reference, strict)
        for guest in guests:
            log = (out / f"{guest.role}.log").read_text(errors="replace")
            if any(word in log for word in ("Kernel panic", "BUG:", "WARNING:")):
                raise RuntimeError(f"kernel fault on {guest.role}")
        if args.mode == "ipv6":
            for dev, _, _ in LINKS:
                path = out / f"{dev}.pcap"
                packets = subprocess.check_output(["tcpdump", "-n", "-r", path, "ip6 and tcp port 9001"])
                if not packets:
                    raise RuntimeError(f"missing control capture on {dev}")
        result["pass"] = True
    except BaseException as error:
        result["error"] = repr(error)
        raise
    finally:
        (out / "result.json").write_text(json.dumps(result) + "\n")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("kernel")
    parser.add_argument("images", nargs=3)
    parser.add_argument("old_kernel")
    parser.add_argument("old_images", nargs=2)
    modes = ["ipv6", "smoke", "reference"]
    if "ILNP_DEV_KERNEL" in os.environ:
        modes.append("c")
    parser.add_argument("--mode", choices=modes, required=True)
    parser.add_argument("--nonce", choices=["4", "12"], default="4")
    parser.add_argument("--artifacts", type=Path)
    args = parser.parse_args()
    out = (args.artifacts or Path(tempfile.mkdtemp(prefix="handover-"))).resolve()
    if args.artifacts:
        out.mkdir(parents=True)
    if args.mode != "reference":
        scenario(args, out, None)
        return
    failures = []
    for kind in ("ping", "tcp"):
        (out / kind).mkdir()
        try:
            scenario(args, out / kind, kind)
        except Exception as error:
            failures.append((kind, str(error)))
    if failures:
        raise RuntimeError(failures)


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, signal.default_int_handler)
    main()
