"""Drive isolated QEMU guests via serial JSON. All network links are private."""
import argparse
import json
import os
import re
import secrets
import selectors
import signal
import subprocess
import tempfile
import time
from contextlib import ExitStack
from pathlib import Path

STRICT = ("c-timeout", "strict-errors", "c", "c-handover", "c-two", "go", "go-handover", "go-two", "go-reuse")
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
        args = ["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-m", "2048",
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
        budget = 16 if args and args[0] != "stress" else 90
        limit = min(self.deadline, time.monotonic() + budget)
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


def verify(out, nonce, timeout=3):
    deadline = time.monotonic() + timeout
    while True:
        completed = subprocess.run([os.getenv("ILNP_TRACE", "ilnp-trace"), "-dir", out,
                                    "-nonce", nonce], capture_output=True, text=True, timeout=3)
        if completed.returncode == 0:
            (out / "verification.json").write_text(completed.stdout)
            return json.loads(completed.stdout)
        if time.monotonic() >= deadline:
            raise RuntimeError(completed.stderr.strip())
        time.sleep(.05)


def control(router, client, server, out, reference=None, strict=None, mode=None):
    expected = []
    ports = (9002, 9003) if mode in ("c-two", "go-two") else (9002,)
    probe = "/ilnp-probe" if mode.startswith("go") else "/ilnp_tcp"
    switches = []
    identities = {}

    def check_queries(link):
        mobile = LINKS[link][2][:-2] + ":" + TOKEN[2:]
        for role, local, peer in (("client", mobile, SERVER), ("server", SERVER, mobile)):
            log = (out / f"{role}.log").read_text(errors="replace")
            rows = re.findall(r"cookie=(\d+)[^\n]*?nonce_size=(\d+) local=([0-9:a-f]+) peer=([0-9:a-f]+)", log)
            current = {cookie: (size, src, dst) for cookie, size, src, dst in rows}
            if len(current) != len(ports) or set(current) != identities.setdefault(role, set(current)):
                raise RuntimeError(f"{role} socket identities changed: {current}")
            if any(state != (strict, local, peer) for state in current.values()):
                raise RuntimeError(f"{role} query does not match r{link}: {current}")

    def check(timeout=3):
        (out / "expectations.json").write_text(json.dumps(expected, indent=2))
        verify(out, strict, timeout)

    def markers(link, count):
        for _ in range(count):
            for port in ports:
                marker = secrets.token_hex(16)
                if client.call("marker", marker, port) != marker:
                    raise RuntimeError("strict echo mismatch")
                expected.append(dict(Link=link, Port=port, Marker=marker))
        check()
        check_queries(link)

    def finish():
        for port in ports:
            if client.call("marker", "pause", port) != "paused":
                raise RuntimeError("probe failed before final verification")
        check()
        log = (out / "client.log").read_text(errors="replace")
        gap = max(map(int, re.findall(r"gap_us=(\d+)", log))) / 1e6
        timing = dict(switch_seconds=switches, max_echo_gap_seconds=gap)
        (out / "timing.json").write_text(json.dumps(timing))
        if gap > 5 or any(duration > 30 for duration in switches):
            raise TimeoutError(timing)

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
    if mode == "disabled":
        for endpoint in (client, server):
            if endpoint.call("disabled") != "ENOPROTOOPT":
                raise RuntimeError("strict option unexpectedly supported")

    def ordinary(guest, source):
        marker = secrets.token_hex(16)
        guest.call("dial", source, SERVER, 9001)
        for op, args in (("echo", (9001, marker)), ("udp", (source, SERVER, marker))):
            if guest.call(op, *args) != marker:
                raise RuntimeError(f"ordinary IPv6 {op} failed")

    def echo(port):
        marker = secrets.token_hex(16)
        result = client.call("echo", port, marker)
        if result != marker:
            raise RuntimeError(result)

    def reference_echo():
        marker = secrets.token_hex(16)
        if client.call("reference", marker) != marker:
            raise RuntimeError("historical marker mismatch")

    reuse_after = None
    steps = [0, 1, 2, 3]
    if mode == "go-reuse":
        steps.append(0)
    for step, i in enumerate(steps):
        previous = steps[step-1]
        r, c, prefix = LINKS[i]
        if step == 4:
            # The verifier checks the 60 second lifetime in the overlap LU.
            # Withdrawal was acknowledged. Also wait out the old grant.
            if reuse_after is None:
                raise RuntimeError("missing withdrawal")
            while time.monotonic() < reuse_after:
                time.sleep(min(1, max(0, reuse_after - time.monotonic())))
            if client.ip("-6", "addr", "show", "dev", c, "scope", "global").strip():
                raise RuntimeError("old address survived the cut")
            markers(previous, 1)
        started = time.monotonic()
        address = prefix[:-2] + ":" + TOKEN[2:]
        if step < 4:
            client.ip("token", "set", TOKEN, "dev", c)
        client.up(c)
        router.up(r)
        router.ip("-6", "addr", "add", prefix + "1/64", "dev", r, "nodad")
        router.call("advertise", r, prefix)
        client.call("ready", c, address)
        client.ip("-6", "route", "replace", "table", str(100 + i), prefix + "/64", "dev", c)
        if step < 4:
            client.ip("-6", "rule", "add", "from", prefix + "/64", "table", str(100 + i))
        client.ip("-6", "route", "replace", "table", str(100 + i), "default",
                  "via", prefix + "1", "dev", c)
        if f"dev {c} " not in client.ip("-6", "route", "get", SERVER, "from", address):
            raise RuntimeError("wrong client path")
        if f"dev {r} " not in router.ip("-6", "route", "get", address):
            raise RuntimeError("wrong return path")
        if mode == "strict-errors":
            # Strict C connects to an ordinary listener. The client must
            # never report successful negotiation. Check reachability too.
            ordinary(client, address)
            server.call("ordinary-listener", SERVER)
            if client.call("reject-plain", SERVER, strict) != "rejected":
                raise RuntimeError("ordinary listener accepted strict session")
            ordinary(client, address)
            return
        if mode == "disabled":
            ordinary(client, address)
            ordinary(router, fixed + "1")
            return
        if strict:
            if step == 0:
                for port in ports:
                    if server.call("strict", SERVER, strict, probe, port) != "listening":
                        raise RuntimeError("strict listener failed")
                    if client.call("strict", SERVER, strict, probe, port) != "connected":
                        raise RuntimeError("strict handshake failed")
                markers(i, 10)
                if mode == "c-timeout":
                    server.ip("-6", "rule", "add", "priority", "10", "to", prefix + "/64",
                              "ipproto", "58", "blackhole")
            elif mode == "c-timeout":
                until = time.monotonic() + 12
                while "ILNP locator update timed out" not in (out / "client.log").read_text(errors="replace"):
                    if time.monotonic() >= until:
                        raise TimeoutError("missing bounded retry timeout")
                    time.sleep(.1)
                markers(0, 10)
                finish()
                with (out / "rs.pcap").open("rb") as capture:
                    counts = json.loads(subprocess.check_output([os.environ["ILNP_TRACE"]], stdin=capture))
                if counts["Updates"] != 5 or counts["Acks"] != 0:
                    raise RuntimeError(counts)
                return
            else:
                expected.append(dict(Link=previous, Set=[i, previous]))
                check(8)
                markers(i, 1)
                switches.append(time.monotonic() - started)
            ordinary(router, fixed + "1")
            ordinary(client, address)
            if step == 0:
                if mode in ("c", "go"):
                    finish()
                    return
                continue
        if reference:
            if i == 0:
                if client.call("reference", reference) != "ready":
                    raise RuntimeError("probe startup")
                reference_echo()
                continue
            reference_echo()
        if step == 0:
            client.call("dial", address, SERVER, 9000)
            for _ in range(10):
                echo(9000)
        else:
            old_r, old_c, old_prefix = LINKS[previous]
            if not reference and not strict and i == 1:
                echo(9000)
            router.call("stop-ra", old_r)
            client.ip("link", "set", old_c, "down")
            router.ip("-6", "addr", "del", old_prefix + "1/64", "dev", old_r)
            router.ip("link", "set", old_r, "down")
            if router.ip("-6", "route", "show", "exact", old_prefix + "/64").strip():
                raise RuntimeError("old route survived")
        if strict:
            expected.append(dict(Link=i, Set=[i]))
            check(8)
            if step == 1:
                reuse_after = time.monotonic() + 61
            markers(i, 10)
            ordinary(router, fixed + "1")
            if mode in ("c-handover", "c-two") or step == len(steps)-1:
                finish()
                return
            continue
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
    strict = args.nonce if args.mode in STRICT else None
    if args.mode == "disabled":
        endpoint = os.environ["ILNP_DISABLED_KERNEL"]
    if strict or args.mode == "stress":
        endpoint = os.environ["ILNP_DEV_KERNEL"]
    result = {"mode": args.mode, "kernel": endpoint, "nonce_size": strict,
              "experiment": reference, "pass": False}
    try:
        with ExitStack() as stack:
            tmp = stack.enter_context(tempfile.TemporaryDirectory(dir="/tmp"))
            guests = [Guest(stack, role, args.kernel if role == "router" else endpoint, image, tmp, out)
                      for role, image in zip(ROLES, [args.images[0], *args.old_images] if reference else args.images)
                      if (args.mode != "smoke" or role == "router")
                      and (args.mode != "stress" or role == "client")]
            for guest in guests:
                if guest.call() != guest.role:
                    raise RuntimeError("guest role mismatch")
            deadline = time.monotonic() + 180
            for guest in guests:
                guest.deadline = deadline
            if args.mode == "stress":
                guests[0].call("stress")
            elif args.mode == "smoke":
                guests[0].call("smoke")
            else:
                control(*guests, out, reference, strict, args.mode)
        for guest in guests:
            log = (out / f"{guest.role}.log").read_text(errors="replace")
            if any(word in log for word in ("Kernel panic", "BUG:", "WARNING:", "possible circular locking",
                                           "inconsistent lock state", "suspicious RCU usage")):
                raise RuntimeError(f"kernel fault on {guest.role}")
            if (guest.role != "router" and endpoint == os.environ.get("ILNP_DEV_KERNEL")
                    and os.environ.get("ILNP_EXPECT_KUNIT") == "1"
                    and "# ilnp-cache: pass:5 fail:0 skip:0 total:5" not in log):
                raise RuntimeError(f"missing successful ILNP KUnit results on {guest.role}")
        if args.mode == "ipv6":
            for dev, _, _ in LINKS:
                path = out / f"{dev}.pcap"
                packets = subprocess.check_output(["tcpdump", "-n", "-r", path, "ip6 and tcp port 9001"])
                if not packets:
                    raise RuntimeError(f"missing control capture on {dev}")
        if strict and args.mode != "strict-errors":
            result["wire"] = verify(out, strict, 0)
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
        modes.extend(STRICT)
        modes.append("stress")
    if "ILNP_DISABLED_KERNEL" in os.environ:
        modes.extend(["disabled", "ilnp"])
    parser.add_argument("--mode", choices=modes, required=True)
    parser.add_argument("--nonce", choices=["4", "12"], default="4")
    parser.add_argument("--artifacts", type=Path)
    args = parser.parse_args()
    out = (args.artifacts or Path(tempfile.mkdtemp(prefix="handover-"))).resolve()
    if args.artifacts:
        out.mkdir(parents=True)
    if args.mode == "ilnp":
        for case, nonce in (("disabled", "4"), ("go", "4"), ("c-handover", "12"),
                            ("go-handover", "4"), ("go-reuse", "4"), ("go-two", "12")):
            (out / case).mkdir()
            scenario(argparse.Namespace(**{**vars(args), "mode": case, "nonce": nonce}),
                     out / case, None)
        return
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
