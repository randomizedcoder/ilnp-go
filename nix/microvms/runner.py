"""Drive isolated QEMU guests via serial JSON. All network links are private."""
import argparse
import hashlib
import json
import os
import re
import secrets
import selectors
import signal
import subprocess
import tempfile
import time
from collections import Counter
from collections.abc import Callable, Iterable, Iterator, Sequence
from contextlib import ExitStack
from pathlib import Path
from typing import Any, cast

import conditions
import cycles
import delivery
import late_echo
import path_matrix
import recovery
from probe_log import probe_log
import routed_mtu
import soak
import tcp_matrix

type Json = dict[str, Any]
type Progress = Callable[[str], None]
type Identities = dict[str, set[str]]  # socket cookies by endpoint role
type IdleState = tuple[Json, int, float]  # journal entry, sequence, start time
type Control = tuple[int, tuple[int, ...], str, int, int]

STRICT = ("c-timeout", "c-route", "strict-errors", "c", "c-handover", "c-two", "go", "go-handover",
          "go-two", "go-reuse", "go-ilnpnet", "go-ordinary", "go-controls")
NAMESPACE_MODES = ("stress", "abi", "tcp", "cycles")
ROLES = ("router", "client", "server")
LINKS = [(f"r{i}", f"c{i}", f"2001:db8:10:{i:x}::") for i in range(4)]
LINKS.append(("rs", "s0", "2001:db8:1140:1000::"))
TOKEN = "::14:4fff:ff20:ee65"
SERVER = LINKS[-1][2][:-2] + ":14:4fff:ff20:ee64"

# Bump the version when net/ipv6/ilnp_test.c changes its registered cases.
KUNIT_VERSION = 4
KUNIT_BASE = ("ilnp_test_reordering", "ilnp_test_ack", "ilnp_test_wire",
              "ilnp_test_isolation", "ilnp_test_limit")
KUNIT_WIRE = {
    "ilnp_test_nonce": ("WIRE-001/4", "WIRE-001/12"),
    "ilnp_test_update": (
        *(f"WIRE-003/{n}" for n in range(3)),
        *(f"WIRE-004/{n}" for n in range(3, 6)),
        *(f"WIRE-006/{n}" for n in (55, 56, 57)),
        *(f"WIRE-007/{field}-{n}" for field in ("preference", "lifetime") for n in (0, 1, 65534, 65535)),
        *(f"WIRE-008/{n}" for n in (0, 1, 2, 3, 255)),
        "WIRE-009/valid", "WIRE-009/short", "WIRE-009/sum", "WIRE-010/write", "WIRE-010/read",
    ),
    "ilnp_test_locator_sum": ("NID-001/local", "NID-001/peer"),
    "ilnp_test_path_change": ("NID-002/local", "NID-002/peer", "NID-003"),
}
KUNIT_LOCATORS = {
    "ilnp_test_collect": (
        "LOC-001/0", "LOC-001/1", "LOC-002/3", "LOC-002/4", "LOC-002/5", "LOC-002/recover",
        *(f"LOC-003/{name}" for name in ("tentative", "DAD-failed", "deprecated", "temporary",
                                         "link-local", "prefix-63", "prefix-65", "different-NID")),
        "LOC-004",
    ),
    "ilnp_test_offer": (
        *(f"LOC-005/{name}" for name in ("zero-lifetime", "duplicate-prefix", "link-local", "multicast")),
        "LOC-006/0-65535", "LOC-006/65535-0", "LOC-006/10-10",
    ),
    "ilnp_test_reply": (
        *(f"LU-002/{field}" for field in ("order", "count", "prefix", "preference", "lifetime")),
        "LU-003", "LU-004", *(f"LU-006/{n}" for n in range(1, 7)),
    ),
    "ilnp_test_delivery": (
        "LU-007/before", "LU-007/live", "LU-007/expired",
        "LU-008/exact", "LU-008/other-interface", "LU-008/changed-prefix",
    ),
    "ilnp_test_deadline": tuple(
        f"TIME-{kind}{offset}"
        for kind in ("001/", "002/1s-", "002/60s-", "002/65535s-", "003/", "004/confirm-",
                     "004/candidate-1s-", "004/candidate-60s-", "004/candidate-65535s-", "004/retry-")
        for offset in ("before", "exact", "after")
    ),
}
KUNIT_SESSIONS = {
    "ilnp_test_session": (
        "SESSION-001/empty", "SESSION-001/first", "SESSION-002/begin", "SESSION-002/confirm",
        *(f"SESSION-003/{n}" for n in (31, 32, 33, "recovery")),
        *(f"SESSION-004/{n}" for n in (255, 256, 257, "recovery")), "SESSION-005",
    ),
    "ilnp_test_snapshot": ("SESSION-006", "ROUTE-001"),
}
KUNIT_PARAMS = {**KUNIT_WIRE, **KUNIT_LOCATORS, **KUNIT_SESSIONS}
KUNIT_SUITES = {1: {}, 2: KUNIT_WIRE, 3: {**KUNIT_WIRE, **KUNIT_LOCATORS}, 4: KUNIT_PARAMS}
KUNIT_CASES = (*KUNIT_BASE, *(row for rows in KUNIT_PARAMS.values() for row in rows))

SANITIZERS = {"kasan": "KernelAddressSanitizer initialized (generic)", "kcsan": "kcsan: enabled early"}


def check_kernel_log(log: str, role: str) -> None:
    for word in ("Kernel panic", "BUG:", "WARNING:", "possible circular locking", "inconsistent lock state",
                 "suspicious RCU usage", "Oops:", "possible recursive locking", "turning off the locking",
                 "debugging disabled", "KCSAN: data-race", "KASAN: "):
        if word in log:
            raise RuntimeError(f"kernel fault on {role}: {word}")


def debug_log(messages: Iterable[str], role: str, kind: str) -> str:
    """Require uninterrupted /dev/kmsg sequence numbers through the final command."""
    lines = []
    for seq, message in enumerate(messages):
        header, sep, body = message.partition(";")
        if not sep or header.split(",")[1:2] != [str(seq)] or not body.endswith("\n"):
            raise ValueError(f"{role} missing kernel log record {seq}")
        lines.append(body)
    if not lines or lines[-1] != f"ILNP end of test {role}\n":
        raise ValueError(f"{role} incomplete kernel log")
    log = "".join(lines)
    check_kernel_log(log, role)
    if role != "router":
        active = [name for name, banner in SANITIZERS.items() if banner in log]
        if active != [kind] or "Lock dependency validator:" not in log:
            raise ValueError(f"{role} missing {kind} or lockdep initialization")
    return log


def check_kunit(log: str, version: int = KUNIT_VERSION) -> list[str]:
    """Check the complete KTAP suite, allowing unrelated printk lines."""
    if version not in KUNIT_SUITES:
        raise ValueError(f"unknown KUnit suite version {version}")
    records = []
    for line in log.splitlines():
        line = re.sub(r"^\[\s*\d+\.\d+\] ", "", line).strip()
        if re.match(r"(?:\d+\.\.|(?:not )?ok\b|# (?:Subtest|ilnp-cache|Totals):|KTAP |Bail out!"
                    r"|# ilnp_test_\w+: pass:)", line):
            records.append(line)

    def totals(name: str, n: int) -> str:
        return f"# {name}: pass:{n} fail:0 skip:0 total:{n}"

    # Linux 7.4 emits a plan for the suite. KUNIT_ARRAY_PARAM_DESC
    # emits numbered rows and a subtotal instead of a nested plan.
    groups = KUNIT_SUITES[version]
    tests = (*KUNIT_BASE, *groups)
    expected = ["KTAP version 1", "1..1", "KTAP version 1", "# Subtest: ilnp-cache", f"1..{len(tests)}"]
    passed: list[str] = []
    for i, name in enumerate(tests, 1):
        if name in groups:
            rows = groups[name]
            expected.extend(["KTAP version 1", f"# Subtest: {name}"])
            expected.extend(f"ok {j} {row}" for j, row in enumerate(rows, 1))
            expected.append(totals(name, len(rows)))
            passed.extend(rows)
        else:
            passed.append(name)
        expected.append(f"ok {i} {name}")
    expected.extend([totals("ilnp-cache", len(tests)), totals("Totals", len(passed)), "ok 1 ilnp-cache"])
    for want, got in zip(expected, records):
        if want != got:
            raise ValueError(f"expected {want!r}, got {got!r}")
    if len(records) != len(expected):
        raise ValueError(f"expected {len(expected)} KTAP records, got {len(records)}")
    return passed


def save_result(out: Path, result: Json) -> None:
    """Publish a complete snapshot, including hashes of closed artifacts."""
    if run_id := os.getenv("ILNP_RUN_ID"):
        result["run_id"] = run_id
    path = out / "result.json"
    tmp = out / "result.tmp"
    result["artifacts"] = {}
    for artifact in sorted(out.iterdir()):
        if artifact not in (path, tmp) and artifact.is_file():
            with artifact.open("rb") as f:
                result["artifacts"][artifact.name] = hashlib.file_digest(f, "sha256").hexdigest()
    tmp.write_text(json.dumps(result, sort_keys=True) + "\n")
    tmp.replace(path)


# Keep --mode paths limited to the twelve original single-flow runs.
PATHS = {"MOVE-001": [0, 1, 2, 3], "MOVE-002": [3, 2, 1, 0],
         "MOVE-003": [0, 1, 0, 1], "MOVE-004": [0, 1, 2, 3, 0],
         "MOVE-005": [0, 3, 1, 2]}
SHARED = {"MULTI-001": PATHS["MOVE-001"], "MULTI-002": [0, 1, 2], "MULTI-003": [0, 1]}
GROUPS = {f"MULTI-004/{n}": n for n in (4, 8, 16)}
STREAMS = {"TCP-001": [0], "TCP-005": [0, 1]}
MATRICES = {"conditions": conditions.CASES, "recovery": recovery.CASES,
            "calibrate": {delivery.CALIBRATE: delivery.CASES[delivery.CALIBRATE]},
            "reorder": {delivery.REORDER: delivery.CASES[delivery.REORDER]},
            "paths": PATHS, "overlap": path_matrix.OVERLAP, "mtu": routed_mtu.CASES, "streams": STREAMS,
            "shared": {**SHARED, **{case: [0, 1] for case in GROUPS}}}
RECIPES = {**conditions.CASES, **recovery.CASES, **delivery.CASES, **PATHS, **path_matrix.OVERLAP, **STREAMS, **MATRICES["shared"],
           **{case: list(range(len(mtus))) for case, mtus in routed_mtu.CASES.items()}}


def probes(case: str) -> tuple[str, ...]:
    if case == "TCP-001":
        return ("c",)
    return ("go", "c") if case in ("MOVE-001", recovery.CANCEL, recovery.RETRY) else ("go",)


def resolve_scenario(data: Any) -> Json:
    if isinstance(data, dict) and data.get("case") in soak.CASES:
        return soak.resolve(data)
    if not isinstance(data, dict) or not isinstance(data.get("case"), str) or data["case"] not in RECIPES:
        raise ValueError("unknown scenario case")
    case = data["case"]
    probe = data.get("probe")
    if probe not in probes(case):
        raise ValueError("unsupported probe for " + case)
    if data.get("nonce_bytes") not in (4, 12) or type(data["nonce_bytes"]) is not int:
        raise ValueError("nonce_bytes must be 4 or 12")
    seed = data.get("seed")
    if type(seed) is not int or seed < 0:
        raise ValueError("expected a nonnegative integer seed")
    ports = data.get("ports")
    flows = GROUPS.get(case, 2 if case in SHARED else 1)
    if (not isinstance(ports, list) or len(ports) != flows
            or any(type(p) is not int or not 1 <= p <= 65535 or p in (9000, 9001) for p in ports)
            or len(set(ports)) != flows):
        raise ValueError(f"{case}: expected {flows} distinct listener ports excluding controls 9000 and 9001")
    if probe == "c" and ports[0] not in (9002, 9003):
        raise ValueError("C probe requires port 9002 or 9003")
    if case in GROUPS and ports != list(range(9002, 9002 + flows)):
        raise ValueError("scaled groups require consecutive ports from 9002")
    expected = path_schedule(case, probe, data["nonce_bytes"], seed, ports)
    # JSON distinguishes true from 1, unlike Python's dictionary equality.
    for field in sorted(expected.keys() | data.keys()):
        if field not in expected or json.dumps(data.get(field), sort_keys=True) != json.dumps(
                expected[field], sort_keys=True):
            raise ValueError(f"{case}: invalid {field}, expected {expected.get(field)!r}")
    return expected


def path_schedule(case: str, probe: str, nonce: int, seed: int, ports: list[int] | None = None) -> Json:
    links = RECIPES[case]
    if ports is None:
        ports = list(range(9002, 9002 + GROUPS.get(case, 2 if case in SHARED else 1)))
    moves = len(links) - 1
    markers = 10 + 11 * moves + int(case == "MOVE-004")
    expected: Json = dict(version=1, case=case, seed=seed, probe=probe, nonce_bytes=nonce,
                          ports=ports, initial_link=links[0],
                          events=[dict(action="move", to=i) for i in links[1:]],
                          expect=dict(moves=moves, markers_per_flow=markers, handshakes_per_flow=1),
                          budgets_s=dict(move=30, echo_gap=5, run=180))
    if case in conditions.CASES:
        expected["events"] = [conditions.action(case)]
        if case == conditions.READY:
            expected["expect"]["markers_per_flow"] = 31
    if case in recovery.CASES:
        expected["events"] = recovery.actions(case)
        expected["expect"].update(moves=1, markers_per_flow=22 if case == recovery.RETRY else 31,
                                  exchanges=3 if case == recovery.CANCEL else 2)
    if case in delivery.CASES:
        expected["events"] = delivery.actions(case)
        expected["expect"]["markers_per_flow"] = 24 if case == delivery.CALIBRATE else 23
    if case in path_matrix.OVERLAP:
        expected["events"] = path_matrix.events(case)
        expected["expect"]["markers_per_flow"] = 10 * (1 + len(expected["events"]))
    if case in routed_mtu.CASES:
        mtus = routed_mtu.CASES[case]
        expected["access_mtu"] = mtus.copy()
        expected["expect"]["markers_per_flow"] += len(mtus)
        if mtus[1] < 1280:
            expected["events"][0]["action"] = "exclude"
            expected["expect"].update(moves=0, markers_per_flow=22)
    if case == "MOVE-004":
        expected["events"][-1].update(wait_after_withdrawal_s=61, extra_markers=1)
    if case == "MULTI-002":
        expected["events"][0]["close_after_cut"] = ports[0]
        expected["expect"]["markers_per_flow"] = [22, 32]
    if case == "MULTI-003":
        expected["events"][0]["idle_until_overlap"] = ports[1]
        expected["expect"]["markers_per_flow"] = [21, 22]
    if case in STREAMS:
        expected["finish"] = "close" if case == "TCP-001" else "half-close"
        if case == "TCP-005":
            expected["expect"]["markers_per_flow"] += 1
    return expected


def scheduled_args(args: argparse.Namespace, schedule: Json) -> argparse.Namespace:
    mode = "go-reuse" if schedule["case"] == "MOVE-004" else schedule["probe"] + "-handover"
    if schedule["case"] in SHARED or (schedule["case"] in soak.CASES and len(schedule["ports"]) == 2):
        mode = "go-two"
    if schedule["case"] == "TCP-001":
        mode = "c"
    return argparse.Namespace(**{**vars(args), "mode": mode, "nonce": str(schedule["nonce_bytes"]),
                                 "schedule": schedule})


def check_schedule(schedule: Json, wire: Json, journal: list[Json]) -> None:
    expect = schedule["expect"]
    ports = schedule["ports"]
    counts = expect["markers_per_flow"]
    totals = dict(zip(ports, counts if isinstance(counts, list) else [counts] * len(ports), strict=True))
    if (wire["Flows"], wire["Markers"], wire["Exchanges"]) != (
            len(totals), sum(totals.values()), expect.get("exchanges", 2 * expect["moves"])):
        raise RuntimeError(f"unexpected final counts: {wire}, expected {expect}")
    markers = Counter(e["Port"] for e in journal if "Marker" in e)
    if schedule["case"] in delivery.CASES:
        delivery.barriers(schedule["case"], journal)
        markers.update(e["Port"] for e in journal if e.get("Pair"))
    if schedule["case"] in recovery.CASES:
        recovery.barriers(schedule["case"], journal)
    if schedule["case"] in conditions.CASES:
        conditions.barriers(schedule["case"], journal)
    if schedule["case"] in soak.CASES:
        soak.barriers(schedule, journal)
    if markers != totals:
        raise RuntimeError(f"unexpected marker count per port: {markers}, expected {totals}")
    # Check the planned barriers independently of packet replay.
    planned: list[Control] = []
    if schedule["case"] == "TCP-001":
        planned = [(0, (9,), "close", ports[0], 0)]
    elif schedule["case"] == "TCP-005":
        planned = [(2, (21,), "half-close", ports[0], 1)]
    elif schedule["case"] == "MULTI-002":
        planned = [(2, (21, 21), "close", ports[0], 1)]
    elif schedule["case"] == "MULTI-003":
        planned = [(0, (10, 10), "idle", ports[1], 0), (1, (11, 11), "resume", ports[1], 1)]
    elif schedule["case"] in routed_mtu.CASES:
        planned = [(0, (10,), "bulk", ports[0], 0)]
        for step, event in enumerate(schedule["events"], 1):
            if event["action"] == "exclude":
                planned.append((0, (21,), "bulk", ports[0], 0))
            else:
                planned.append((2 * step, (10 + 12 * step,), "bulk", ports[0], event["to"]))
    controls: list[Control] = []
    seen: Counter[int] = Counter()
    updates = 0
    for entry in journal:
        if "Control" in entry:
            controls.append((updates, tuple(seen[p] for p in ports),
                             entry["Control"], entry["Port"], entry["Link"]))
        if "Marker" in entry:
            seen[entry["Port"]] += 1
        if "Set" in entry:
            updates += 1
    if controls != planned:
        raise RuntimeError(f"unexpected flow controls: {controls}, expected {planned}")
    if schedule["case"] in path_matrix.OVERLAP:
        path_matrix.barriers(schedule, journal)
    if schedule["case"] in GROUPS:
        initial = [(p, 0) for p in ports] * 10
        moved = [(p, 1) for p in ports]
        order = [(e["Port"], e["Link"]) if "Marker" in e else e["Set"] for e in journal]
        if order != initial + [[1, 0]] + moved + [[1]] + moved * 10:
            raise RuntimeError("unexpected shared flow order")


def membership(log: str, role: str, schedule: Json) -> list[str]:
    """Read both observations for each move while the flow set is stable."""
    operation = 2 if role == "client" else 1
    count = len(schedule["ports"])
    expected: list[str] = []
    for event in schedule["events"]:
        expected.extend([f"op={operation} sessions=1 pending=0 flows={count}"] * 2)
        if "close_after_cut" in event:
            count -= 1
    observed = [line.partition("ILNP membership ")[2] for line in log.splitlines() if "ILNP membership " in line]
    if observed != expected:
        raise ValueError(f"unexpected {role} session membership: {observed}, expected {expected}")
    return observed


def schedules(cases: Iterable[str], size: str | None = None) -> Iterator[tuple[str, Json]]:
    for case in cases:
        for probe in probes(case):
            for nonce in ([int(size)] if size else [4, 12]):
                key = conditions.key(case, nonce) if case in conditions.CASES else f"{case}/{probe}-{nonce}"
                yield key.replace("/", "-"), path_schedule(case, probe, nonce, 17)


def variant(name: str) -> Json:
    """Select one matrix entry using its existing output directory name."""
    for key, schedule in schedules(RECIPES):
        if name == key:
            return schedule
    raise ValueError(f"unknown variant {name}")


def run_paths(args: argparse.Namespace, out: Path, cases: Iterable[str] = PATHS) -> None:
    failures = []
    for name, schedule in schedules(cases, args.nonce):
        target = out / name
        target.mkdir()
        try:
            scenario(scheduled_args(args, schedule), target, None)
        except Exception as error:
            failures.append((name, str(error)))
    if failures:
        raise RuntimeError(failures)


def interfaces(role: str) -> Iterator[tuple[str, str, str]]:
    for i, (router, endpoint, _) in enumerate(LINKS):
        if role == "router" or role == ("server" if endpoint == "s0" else "client"):
            local, remote = (router, endpoint) if role == "router" else (endpoint, router)
            yield local, remote, f"52:54:00:12:0{ROLES.index(role)}:0{i}"


def stop(proc: subprocess.Popen[bytes]) -> None:
    if proc.poll() is None:
        proc.terminate()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()


def console_devices(role: str, out: str | Path, legacy: bool) -> list[str]:
    args = ["-serial", f"file:{out}/{role}.log"]
    if legacy:
        return args + ["-serial", "stdio"]
    # Debug endpoints need no keyboard or mouse. Avoid booting the PS/2
    # driver that raced in KCSAN before the network tests started.
    if role != "router" and os.environ.get("ILNP_DEBUG_KERNEL"):
        args += ["-machine", "pc,i8042=off"]
    # Collecting three complete kernel logs over UART can exhaust the
    # server's five-second read deadline after the client pauses.
    args += ["-device", "virtio-serial-pci", "-chardev", "stdio,id=control,signal=off",
             "-device", "virtserialport,chardev=control,nr=2,name=ilnp-control"]
    if role != "router":
        # Keep concurrent socket queries separate from printk and RPCs.
        args += ["-chardev", f"file,id=probe,path={out}/{role}.probe",
                 "-device", "virtserialport,chardev=probe,nr=1,name=ilnp-probe"]
    return args


class Guest:
    def __init__(self, stack: ExitStack, role: str, kernel: str, image: str, tmp: str, out: Path,
                 queue: delivery.LinkQueue | None = None, legacy: bool = False) -> None:
        self.role = role
        args = ["qemu-system-x86_64", "-enable-kvm", "-cpu", "host", "-m", "2048",
                "-nodefaults", "-no-reboot", "-display", "none", "-kernel", kernel,
                "-initrd", image, "-append", "console=ttyS0 panic=1", *console_devices(role, out, legacy)]
        if role != "router" and os.environ.get("ILNP_EXPECT_KUNIT") == "1":
            args += ["-smp", "3"]  # Allow both path readers to run alongside the writer.
        for local, remote, mac in interfaces(role):
            if queue and local == queue.source:
                remote = "queued-" + local
            args += ["-netdev", f"dgram,id={local},local.type=unix,local.path={local},"
                     f"remote.type=unix,remote.path={remote}",
                     "-device", f"virtio-net-pci,netdev={local},mac={mac}"]
            if role == "router" or (queue and local == "s0") or (
                    isinstance(queue, late_echo.Echoes) and role == "client" and local == "c0"):
                args += ["-object", f"filter-dump,id=cap{local},netdev={local},"
                         f"file={out}/{local}.pcap,maxlen=65535"]
        (out / f"{role}.json").write_text(json.dumps(args))
        self.proc = subprocess.Popen(args, cwd=tmp, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                     stderr=stack.enter_context((out / f"{role}.err").open("w")))
        assert self.proc.stdin is not None and self.proc.stdout is not None
        self.stdin, self.stdout = self.proc.stdin, self.proc.stdout
        stack.callback(self.stdout.close)
        stack.callback(self.stdin.close)
        stack.callback(stop, self.proc)
        self.log = stack.enter_context((out / f"{role}.jsonl").open("w"))
        self.deadline = time.monotonic() + 90

    def call(self, *args: Any) -> Any:
        if args:
            self.stdin.write((json.dumps(args) + "\n").encode())
            self.stdin.flush()
        budget = 16 if args and args[0] not in ("stress", "cycle") else 90
        limit = min(self.deadline, time.monotonic() + budget)
        buf = bytearray()
        with selectors.DefaultSelector() as poll:
            poll.register(self.stdout, selectors.EVENT_READ)
            while not buf.endswith(b"\n"):
                if not poll.select(max(0, limit - time.monotonic())):
                    raise TimeoutError((self.role, args))
                part = os.read(self.stdout.fileno(), 4096)
                if not part:
                    raise EOFError((self.role, args))
                buf.extend(part)
        response = json.loads(buf)
        print(json.dumps([time.monotonic(), args, response]), file=self.log, flush=True)
        if "error" in response:
            raise RuntimeError((self.role, args, response["error"]))
        return response["ok"]

    def ip(self, *args: str) -> str:
        return self.call("ip", *args)

    def up(self, dev: str) -> None:
        self.ip("link", "set", dev, "up")


def verify(out: Path, nonce: str, timeout: float = 3, initial_link: int = 0) -> Json:
    deadline = time.monotonic() + timeout
    while True:
        completed = subprocess.run([os.getenv("ILNP_TRACE", "ilnp-trace"), "-dir", out,
                                    "-nonce", nonce, "-initial-link", str(initial_link)], capture_output=True, text=True, timeout=3)
        if completed.returncode == 0:
            (out / "verification.json").write_text(completed.stdout)
            return json.loads(completed.stdout)
        if time.monotonic() >= deadline:
            raise RuntimeError(completed.stderr.strip())
        time.sleep(.05)


def endpoint_queries(path: Path, offset: int, count: int, cookies: set[str] | None,
                     expected: tuple[str | None, str, str], timeout: float = 1) -> dict[str, tuple[str, str, str]]:
    """Require fresh, newline-terminated records from every active socket.

    The guest replies over the control port while QEMU may still be writing the probe log.
    Exclude the line straddling the marker barrier and any unfinished tail.
    """
    deadline = time.monotonic() + timeout
    while True:
        with path.open("rb") as log:
            # Include one byte before the barrier to detect a split line.
            if offset:
                log.seek(offset - 1)
                log.readline()
            data = log.read().rpartition(b"\n")[0].decode(errors="replace")
        rows = re.findall(r"cookie=(\d+)[^\n]*?nonce_size=(\d+) local=([0-9:a-f]+) peer=([0-9:a-f]+)(?= |\r?$)",
                          data, re.MULTILINE)
        current = {cookie: (size, src, dst) for cookie, size, src, dst in rows}
        if len(current) > count or (cookies is not None and not current.keys() <= cookies):
            raise RuntimeError(f"{path.name} socket identities changed: {current}")
        if len(current) == count:
            if any(state != expected for state in current.values()):
                raise RuntimeError(f"{path.name} expected {expected}, got {current}")
            return current
        if time.monotonic() >= deadline:
            raise TimeoutError(f"{path.name} expected {count} complete queries, got {current}")
        time.sleep(.01)


def check_ilnpnet(log: str, role: str) -> None:
    operation = "dial" if role == "client" else "accepted"
    if len(re.findall(rf"^\d\d:\d\d:\d\d\.\d+ {operation}\r?$", log, re.MULTILINE)) != 1:
        raise ValueError(f"expected one {role} {operation}")
    frames = [line for line in log.splitlines() if "frame=" in line and "cookie=" in line]
    # Frame 0 records the initial tuple. At least 21 marked echoes follow.
    if len(frames) < 22 or any(not line.endswith(" api=ilnpnet") for line in frames):
        raise ValueError(f"missing {role} ConnInfo evidence")


def probe_ports(mode: str | None, schedule: Json | None) -> Sequence[int]:
    if schedule:
        return schedule["ports"]
    return (9002, 9003) if mode in ("c-two", "go-two", "go-controls") else (9002,)


def c_records(log: str, role: str, ports: Iterable[int]) -> dict[int, tuple[int, list[str]]]:
    """Join per-record checksums to the socket's stable application ports."""
    sockets: dict[int, tuple[int, int]] = {}
    listeners: dict[int, int] = {}
    history: dict[int, list[str]] = {port: [] for port in ports}
    for line in log.splitlines():
        query = re.fullmatch(r"cookie=(\d+) nonce_size=\d+ .* ports=(\d+),(\d+)", line)
        if query:
            cookie, src, dst = map(int, query.groups())
            client, port = (src, dst) if role == "client" else (dst, src)
            if (not cookie or not 1 <= client <= 65535 or port not in history
                    or sockets.setdefault(cookie, (client, port)) != (client, port)
                    or listeners.setdefault(port, cookie) != cookie):
                raise ValueError(f"{role} unexpected C socket: {line}")
        elif line.startswith("stream "):
            record = re.fullmatch(r"stream cookie=(\d+) records=(\d+) fnv64=([0-9a-f]{16})", line)
            if not record or int(record[1]) not in sockets:
                raise ValueError(f"{role} invalid C record: {line}")
            _, port = sockets[int(record[1])]
            if int(record[2]) != len(history[port]) + 1:
                raise ValueError(f"{role} noncontiguous C records on port {port}")
            history[port].append(record[3])
    if any(not values for values in history.values()):
        raise ValueError(f"{role} missing C records")
    return {port: (sockets[listeners[port]][0], values) for port, values in history.items()}


def check_c_streams(out: Path, ports: Iterable[int], *, replay: bool = False) -> dict[str, Json]:
    """Bind the final replay to both endpoints after the serial logs close."""
    client, server = (c_records(probe_log(out, role).read_text(errors="replace"), role, ports)
                      for role in ("client", "server"))
    path = out / "expectations.json"
    journal = json.loads(path.read_text())
    last = {entry["Port"]: entry for entry in journal if "Marker" in entry}
    if last.keys() != client.keys():
        raise ValueError("C markers do not cover the declared listeners")
    for port, (source, hashes) in client.items():
        if server[port] != (source, hashes):
            raise ValueError(f"C endpoint stream mismatch on port {port}")
        summary = dict(ClientPort=source, Records=len(hashes), FNV64=hashes[-1])
        if replay and last[port].get("Stream") != summary:
            raise ValueError(f"C stream evidence differs on port {port}")
        last[port]["Stream"] = summary
    if not replay:
        path.write_text(json.dumps(journal, indent=2))
    return {str(port): entry["Stream"] for port, entry in last.items()}


def check_plain(out: Path) -> None:
    """Require each direction on the original fixed tuple, directly over IPv6."""
    plain = json.loads((out / "plain.json").read_text())
    markers = plain["markers"]
    if len(markers) != 7 or len(set(markers)) != 7:
        raise ValueError("expected seven fixed-segment echoes")
    for src, dst in ((plain["port"], 9000), (9000, plain["port"])):
        packets = subprocess.check_output([
            "tcpdump", "-nn", "-A", "-r", out / "rs.pcap",
            f"ip6[6] = 6 and tcp src port {src} and tcp dst port {dst}"])
        for marker in markers:
            _, found, packets = packets.partition(marker.encode())
            if not found:
                raise ValueError(f"missing plain IPv6 marker {marker} on {src} -> {dst}")


def check_blocked(out: Path) -> None:
    """Freeze the pre-restoration traffic for independent replay."""
    evidence = {}
    for link in ("r0", "rs"):
        data = (out / f"{link}.pcap").read_bytes()
        (out / f"blocked-{link}.pcap").write_bytes(data)
        counts = json.loads(subprocess.check_output([os.environ["ILNP_TRACE"]], input=data))
        if counts["Updates"] or counts["Acks"]:
            raise RuntimeError(f"locator exchange on {link} while B unreachable: {counts}")
        evidence[link] = counts
    (out / "blocked.json").write_text(json.dumps(evidence))


def control_sequence(reply: str, action: str) -> int:
    match = re.fullmatch(action + r" ([1-9]\d*)", reply)
    if not match:
        raise ValueError(f"expected {action} sequence, got {reply!r}")
    return int(match[1])


def idle_query(guest: Guest, out: Path, port: int, seq: int, cookies: set[str], expected: tuple[str, str, str]) -> Json:
    """Require a fresh serial query on the idle port, even if other flows log ticks."""
    path = probe_log(out, guest.role)
    offset = path.stat().st_size
    if control_sequence(guest.call("marker", "query", port), "idle") != seq:
        raise ValueError("idle sequence changed")
    until = time.monotonic() + 1
    while True:
        with path.open("rb") as log:
            log.seek(offset)
            data = log.read().rpartition(b"\n")[0].decode(errors="replace")
        for row in re.finditer(r"frame=(\d+) cookie=(\d+) socket=\[.+?\]:(\d+) remote=\[.+?\]:(\d+) "
                               r"nonce_size=(\d+) local=([0-9a-f:]+) peer=([0-9a-f:]+)\r?$", data, re.M):
            if int(row[4 if guest.role == "client" else 3]) != port:
                continue
            if int(row[1]) != seq or row[2] not in cookies or row.groups()[4:] != expected:
                raise ValueError(f"unexpected idle socket: {row.group()}")
            return dict(cookie=row[2], sequence=seq, local=row[6], peer=row[7], nonce=row[5])
        if time.monotonic() >= until:
            raise TimeoutError(f"missing idle query on port {port}")
        time.sleep(.01)


def go_cookies(out: Path, role: str, ports: Sequence[int], identities: Identities) -> dict[int, str]:
    """Bind each listener to its original cookie before changing the live set."""
    log = probe_log(out, role).read_text(errors="replace")
    rows = re.findall(r"frame=0 cookie=(\d+) socket=\[.+?\]:(\d+) remote=\[.+?\]:(\d+) ", log)
    cookies = {int(dst if role == "client" else src): cookie for cookie, src, dst in rows}
    if (len(rows) != len(ports) or set(cookies) != set(ports)
            or len(set(cookies.values())) != len(ports) or set(cookies.values()) != identities[role]):
        raise ValueError(f"{role} unexpected initial sockets: {rows}")
    return cookies


def start_idle(client: Guest, expected: list[Json], idle: int, link: int) -> IdleState:
    marker = secrets.token_hex(16)
    seq = control_sequence(client.call("marker", "idle " + marker, idle), "idle")
    # Interim verification covers this echo and the overlap update. Add
    # the paired control assertions together once the resume echo arrives.
    entry: Json = dict(Link=link, Port=idle, Marker=marker)
    expected.append(entry)
    return entry, seq, time.monotonic()


def resume_idle(client: Guest, server: Guest, out: Path, progress: Progress, expected: list[Json], ports: Sequence[int],
                identities: Identities, nonce: str, link: int, state: IdleState) -> Json:
    entry, seq, started = state
    idle = entry["Port"]
    mobile = LINKS[link][2][:-2] + ":" + TOKEN[2:]
    snapshots = {}
    for guest, local, peer in ((client, mobile, SERVER), (server, SERVER, mobile)):
        cookie = go_cookies(out, guest.role, ports, identities)[idle]
        snapshots[guest.role] = idle_query(guest, out, idle, seq, {cookie}, (nonce, local, peer))
    progress("resume idle stream")
    resumed = time.monotonic()
    if control_sequence(server.call("marker", "resume", idle), "resumed") != seq:
        raise RuntimeError("wrong server resume sequence")
    marker = secrets.token_hex(16)
    if client.call("marker", "resume " + marker, idle) != marker:
        raise RuntimeError("resume echo mismatch")
    delay = time.monotonic() - resumed
    if delay > 5:
        raise TimeoutError("first echo after resume")
    entry.update(Control="idle", Sequence=seq)
    expected.append(dict(Link=link, Port=idle, Marker=marker, Control="resume", Sequence=seq + 1))

    return dict(idle_port=idle, idle_seconds=resumed-started, snapshots=snapshots, first_echo_seconds=delay)


def close_stream(client: Guest, server: Guest, expected: list[Json], active: int, link: int, command: str) -> Json:
    marker = secrets.token_hex(16)
    final = control_sequence(client.call("marker", command + " " + marker, active), "closed")
    first = final - 63 if command == "half-close" else final
    if first <= 0:
        raise ValueError("short final block")
    expected.append(dict(Link=link, Port=active, Marker=marker, Control=command, Sequence=first))
    for guest in (client, server):
        guest.call("wait-close", active)
    return dict(closed_port=active, final_sequence=final)


def sample_group(client: Guest, ports: Iterable[int], sample: Callable[[], object]) -> None:
    """Drain every in-flight echo before comparing five live captures."""
    held = []
    try:
        for port in ports:
            if client.call("marker", "hold", port) != "held":
                raise RuntimeError(f"failed to drain port {port}")
            held.append(port)
        sample()
    finally:
        for port in held:
            if client.call("marker", "release", port) != "released":
                raise RuntimeError(f"failed to release port {port}")


def close_first(client: Guest, server: Guest, out: Path, expected: list[Json], ports: Sequence[int],
                identities: Identities, link: int) -> Json:
    active, survivor = ports
    evidence = close_stream(client, server, expected, active, link, "close")
    for guest in (client, server):
        cookie = go_cookies(out, guest.role, ports, identities)[survivor]
        identities[guest.role] = {cookie}
    return evidence


def exercise_controls(client: Guest, server: Guest, out: Path, progress: Progress, expected: list[Json],
                      ports: Sequence[int], identities: Identities, nonce: str) -> tuple[int]:
    """Calibrate each operation on link 0 before combining it with a move."""
    active, idle = ports
    progress("two-frame pipeline")
    first, second = secrets.token_hex(16), secrets.token_hex(16)
    command = f"pair {first} {second}"
    if client.call("marker", command, active) != command:
        raise RuntimeError("pipeline echo mismatch")
    expected.append(dict(Link=0, Port=active, Marker=first, Pair=second))

    progress("idle with active peer")
    state = start_idle(client, expected, idle, 0)
    for _ in range(10):
        marker = secrets.token_hex(16)
        if client.call("marker", marker, active) != marker:
            raise RuntimeError("active stream stalled")
        expected.append(dict(Link=0, Port=active, Marker=marker))
    # Cross the normal deadline to prove that neither endpoint times out.
    time.sleep(max(0, state[2] + 5.25 - time.monotonic()))
    evidence = resume_idle(client, server, out, progress, expected, ports, identities, nonce, 0, state)
    progress("close one stream")
    evidence.update(close_first(client, server, out, expected, ports, identities, 0))
    (out / "controls.json").write_text(json.dumps(evidence, indent=2))
    return (idle,)


def control(router: Guest, client: Guest, server: Guest, out: Path, progress: Progress, reference: str | None = None,
            strict: str | None = None, mode: str | None = None, schedule: Json | None = None,
            queue: delivery.LinkQueue | None = None, live: soak.Live | None = None) -> None:
    expected: list[Json] = []
    ports = probe_ports(mode, schedule)
    probe = "/ilnp-probe" if cast(str, mode).startswith("go") else "/ilnp_tcp"
    switches: list[float] = []
    identities: Identities = {}
    plain: Json = {"markers": []}
    case = schedule["case"] if schedule else None

    def check(timeout: float = 3, paused: bool = False) -> None:
        (out / "expectations.json").write_text(json.dumps(expected, indent=2))
        if live:
            if paused:
                live.check(expected, timeout)
            else:
                sample_group(client, ports, lambda: live.check(expected, timeout))
        elif (case in GROUPS or case in conditions.DELAYS) and not paused:
            sample_group(client, ports, lambda: verify(out, cast(str, strict), timeout, steps[0]))
        else:
            verify(out, cast(str, strict), timeout, steps[0])

    def markers(link: int, count: int, idle: IdleState | None = None) -> None:
        progress(f"r{link} markers and endpoint queries")
        offsets = {role: probe_log(out, role).stat().st_size for role in ("client", "server")}
        for _ in range(count):
            for port in ports:
                if idle and port == idle[0]["Port"]:
                    evidence = resume_idle(client, server, out, progress, expected, ports,
                                           identities, cast(str, strict), link, idle)
                    (out / "controls.json").write_text(json.dumps(evidence, indent=2))
                    idle = None
                    continue
                marker = secrets.token_hex(16)
                if case == conditions.INTERRUPT and expected and expected[-1].get("Set") == [1]:
                    cast(conditions.Forward, queue).marker = marker.encode()
                if client.call("marker", marker, port) != marker:
                    if isinstance(queue, late_echo.Echoes):
                        (out / "client.kmsg").write_text("".join(client.call("kernel-log")))
                    raise RuntimeError("strict echo mismatch")
                expected.append(dict(Link=link, Port=port, Marker=marker))
        check()
        mobile = LINKS[link][2][:-2] + ":" + TOKEN[2:]
        for role, local, peer in (("client", mobile, SERVER), ("server", SERVER, mobile)):
            current = endpoint_queries(probe_log(out, role), offsets[role], len(ports),
                                       identities.get(role), (strict, local, peer))
            identities.setdefault(role, set(current))
            with (out / "queries.jsonl").open("a") as journal:
                print(json.dumps(dict(link=link, role=role, sockets=current, barrier=len(expected))), file=journal)
        if mode == "go-ordinary":
            progress(f"r{link} fixed-segment echo")
            marker = f"fixed-{len(plain['markers'])}-" + secrets.token_hex(12)
            if router.call("echo", 9000, marker) != marker:
                raise RuntimeError("fixed plain stream lost")
            plain["markers"].append(marker)
            (out / "plain.json").write_text(json.dumps(plain))

    mtus = schedule.get("access_mtu") if schedule else None
    samples: list[Json] = []

    def measure(link: int) -> None:
        progress(f"r{link} segmented echo")
        samples.append(routed_mtu.bulk(client, server, ports[0], link, expected))
        (out / "mtu.json").write_text(json.dumps(samples, indent=2))
        check()

    def finish() -> None:
        if schedule and "finish" in schedule:
            progress("orderly shutdown on final path")
            evidence = close_stream(client, server, expected, ports[0], steps[-1], schedule["finish"])
            (out / "controls.json").write_text(json.dumps(evidence, indent=2))
        else:
            progress("pause and timing checks")
            for port in ports:
                if client.call("marker", "pause", port) != "paused":
                    raise RuntimeError("probe failed before final verification")
        if queue:
            # The client has stopped writing, but its delayed TCP ACK
            # still needs the live server-side capture before teardown.
            time.sleep(.25)
        check(paused=True)
        log = probe_log(out, "client").read_text(errors="replace")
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
    if mtus:
        routed_mtu.check_device(server, s, 1500)
        routed_mtu.check_device(router, rs, 1500)
    server.call("listen", SERVER)
    if mode == "go-ordinary":
        plain["port"] = router.call("dial", fixed + "1", SERVER, 9000)[1]

    def ordinary(guest: Guest, source: str) -> None:
        marker = secrets.token_hex(16)
        guest.call("dial", source, SERVER, 9001)
        for op, args in (("echo", (9001, marker)), ("udp", (source, SERVER, marker))):
            if guest.call(op, *args) != marker:
                raise RuntimeError(f"ordinary IPv6 {op} failed")

    def echo(port: int) -> None:
        marker = secrets.token_hex(16)
        result = client.call("echo", port, marker)
        if result != marker:
            raise RuntimeError(result)

    def reference_echo() -> None:
        marker = secrets.token_hex(16)
        if client.call("reference", marker) != marker:
            raise RuntimeError("historical marker mismatch")

    def cut(link: int) -> None:
        r, c, prefix = LINKS[link]
        progress(f"cut {r}")
        router.call("stop-ra", r)
        client.ip("link", "set", c, "down")
        router.ip("-6", "addr", "del", prefix + "1/64", "dev", r)
        router.ip("link", "set", r, "down")
        if router.ip("-6", "route", "show", "exact", prefix + "/64").strip():
            raise RuntimeError("old route survived")
        if retain:
            table = str(100 + link)
            client.ip("-6", "rule", "del", "priority", table, "from", prefix + "/64", "table", table)
            if (client.ip("-6", "addr", "show", "dev", c, "scope", "global").strip()
                    or client.ip("-6", "route", "show", "table", "all", "dev", c).strip()):
                raise RuntimeError(f"old address or route survived on {c}")

    retain = schedule and schedule["case"] == "MOVE-006"
    reuse_after: float | None = None
    steps = [0, 1, 2, 3]
    if mode == "go-reuse":
        steps.append(0)
    if schedule and case in soak.CASES:
        steps = [schedule["initial_link"]] + [e["to"] for e in schedule["events"]]
    elif schedule:
        steps = RECIPES[schedule["case"]]
    events: list[Json] = schedule["events"] if schedule else []
    recovering = isinstance(queue, recovery.Replies)
    if case in delivery.CASES:
        events = [event for event in events if event["action"] == "move"]
    configured: set[int] = set()
    for step, i in enumerate(steps):
        progress(f"step {step} bring up r{i}")
        if step == 1 and isinstance(queue, late_echo.Echoes):
            queue.armed.set()
        previous = 0 if recovering else steps[step-1]
        event: Json = events[step-1] if step and events else {}
        idle: IdleState | None = None
        if step and case == soak.SEEDED:
            cast(conditions.Forward, queue).arm(event)
        if retain and step:
            # The previous address is already usable. Leave another
            # full poll interval before starting the next RA and DAD.
            time.sleep(1)
        if "idle_until_overlap" in event:
            progress("idle before overlap")
            idle = start_idle(client, expected, event["idle_until_overlap"], previous)
        r, c, prefix = LINKS[i]
        if mode == "go-reuse" and step == 4:
            # The verifier checks the 60 second lifetime in the overlap LU.
            # Withdrawal was acknowledged. Also wait out the old grant.
            if reuse_after is None:
                raise RuntimeError("missing withdrawal")
            while time.monotonic() < reuse_after:
                time.sleep(min(1, max(0, reuse_after - time.monotonic())))
        if i in configured and client.ip("-6", "addr", "show", "dev", c, "scope", "global").strip():
            raise RuntimeError("old address survived the cut")
        if mode == "go-reuse" and step == 4:
            markers(previous, 1)
        started = time.monotonic()
        address = prefix[:-2] + ":" + TOKEN[2:]
        blocked = mode == "c-route" and i == 1
        if blocked:
            rule = ("priority", "10", "from", prefix + "/64", "unreachable")
            client.ip("-6", "rule", "add", *rule)
        if mtus:
            routed_mtu.configure(router, client, server, i, prefix, fixed + "1", mtus[i])
        if i not in configured and event.get("action") != "exclude":
            client.ip("token", "set", TOKEN, "dev", c)
        client.up(c)
        router.up(r)
        if mtus:
            routed_mtu.check_device(client, c, mtus[i])
            routed_mtu.check_device(router, r, mtus[i])
            if event.get("action") == "exclude":
                progress("IPv6 disabled below minimum MTU")
                client.call("reject-address", c, address)
                router.call("reject-address", r, prefix + "1")
                time.sleep(2.2)
                markers(previous, 10)
                measure(previous)
                finish()
                return
        router.ip("-6", "addr", "add", prefix + "1/64", "dev", r, "nodad")
        if case == conditions.READY and i == 1 and client.call("extend-dad") != 4:
            raise RuntimeError("failed to extend DAD on c1")
        router.call("advertise", r, prefix)
        if case == conditions.READY and i == 1:
            progress("tentative B while A continues to echo")
            conditions.tentative(client, markers, lambda: check_blocked(out))
        client.call("ready", c, address)
        client.ip("-6", "route", "replace", "table", str(100 + i), prefix + "/64", "dev", c)
        if i not in configured:
            # An automatic priority would put this lookup ahead of the
            # temporary unreachable rule (10) when adding the second link.
            client.ip("-6", "rule", "add", "priority", str(100 + i),
                      "from", prefix + "/64", "table", str(100 + i))
            configured.add(i)
        client.ip("-6", "route", "replace", "table", str(100 + i), "default",
                  "via", prefix + "1", "dev", c)
        if blocked:
            progress("source-specific route unreachable")
            client.ip("-6", "rule", "show")
            client.call("unreachable", SERVER, address, c)
            # Cover two one-second poll intervals with B ready and A carrying data.
            time.sleep(2.2)
            markers(previous, 10)
            client.call("unreachable", SERVER, address, c)
            check_blocked(out)
            progress("restore source-specific route")
            client.ip("-6", "rule", "del", *rule)
        if f"dev {c} " not in client.ip("-6", "route", "get", SERVER, "from", address):
            raise RuntimeError("wrong client path")
        if f"dev {r} " not in router.ip("-6", "route", "get", address):
            raise RuntimeError("wrong return path")
        if mode == "strict-errors":
            progress("strict refusal and ordinary connectivity")
            server.call("ordinary-listener", SERVER)
            ordinary(client, address)
            client.call("dial", address, SERVER, 9002)
            echo(9002)
            if client.call("reject-plain", SERVER, strict) != "rejected":
                raise RuntimeError("ordinary listener accepted strict session")
            client.call("dial", address, SERVER, 9002)
            echo(9002)
            ordinary(client, address)
            return
        if mode == "disabled":
            progress("disabled strict option between ordinary echoes")
            ordinary(client, address)
            for endpoint in (client, server):
                if endpoint.call("disabled") != "ENOPROTOOPT":
                    raise RuntimeError("strict option unexpectedly supported")
            ordinary(client, address)
            ordinary(router, fixed + "1")
            return
        if strict:
            if step == 0:
                progress("strict handshake")
                operation = "ilnpnet" if mode == "go-ilnpnet" else "strict"
                for port in ports:
                    if server.call(operation, SERVER, strict, probe, port) != "listening":
                        raise RuntimeError("strict listener failed")
                    if client.call(operation, SERVER, strict, probe, port) != "connected":
                        raise RuntimeError("strict handshake failed")
                markers(i, 9 if schedule and schedule["case"] == "TCP-001" else 10)
                if mtus:
                    measure(i)
                if mode == "go-controls":
                    ports = exercise_controls(client, server, out, progress, expected, ports, identities, strict)
                    markers(i, 10)
                    finish()
                    return
                if mode == "c-timeout":
                    server.ip("-6", "rule", "add", "priority", "10", "to", prefix + "/64",
                              "ipproto", "58", "blackhole")
            elif mode == "c-timeout":
                progress("retry timeout")
                until = time.monotonic() + 12
                while "ILNP locator update timed out" not in (out / "client.log").read_text(errors="replace"):
                    if time.monotonic() >= until:
                        raise TimeoutError("missing bounded retry timeout")
                    time.sleep(.1)
                markers(0, 10)
                finish()
                return
            else:
                if isinstance(queue, recovery.Replies) and step == 1:
                    queue.exercise(client, out, cut, markers, expected, check, progress)
                    if queue.case != recovery.RETRY:
                        continue
                progress(f"r{previous} overlap update for r{i}")
                expected.append(dict(Link=previous, Set=event["locators"] if retain else [i, previous]))
                check(8)
                markers(i, 10 if retain else 1, idle)
                switches.append(time.monotonic() - started)
            progress(f"r{i} ordinary connectivity")
            ordinary(router, fixed + "1")
            ordinary(client, address)
            if case in delivery.CASES and step == 0:
                progress("private router queue exercise")
                cast(delivery.Queue, queue).exercise(client, ports[0], expected)
                check()
                if case == delivery.CALIBRATE:
                    progress("clean path after queue exercise")
                    markers(i, 10)
                    finish()
                    return
            if schedule and schedule["case"] == "MOVE-009":
                progress("stationary traffic on r0")
                time.sleep(schedule["events"][0]["seconds"])
                markers(i, 10)
                finish()
                return
            if retain and schedule:
                if step < len(steps) - 1:
                    continue
                for withdrawal in schedule["events"][step:]:
                    cut(withdrawal["link"])
                    progress(f"r{i} withdrawal of r{withdrawal['link']}")
                    expected.append(dict(Link=i, Set=withdrawal["locators"]))
                    check(8)
                    markers(i, 10)
                finish()
                return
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
            if not reference and not strict and i == 1:
                echo(9000)
            cut(previous)
        if strict:
            progress(f"r{i} withdrawal")
            expected.append(dict(Link=i, Set=[i]))
            check(8)
            if step == 1:
                reuse_after = time.monotonic() + 61
            markers(i, 10)
            if mtus:
                measure(i)
            if "close_after_cut" in event:
                progress("close first stream after withdrawal")
                evidence = close_first(client, server, out, expected, ports, identities, i)
                (out / "controls.json").write_text(json.dumps(evidence, indent=2))
                ports = ports[1:]
                check()
            progress(f"r{i} post-cut connectivity")
            ordinary(router, fixed + "1")
            if live:
                print(f"{case} {step}/{len(steps)-1} r{previous} -> r{i} verified", flush=True)
            if (not schedule and mode in ("c-handover", "c-route", "c-two", "go-ilnpnet")) or step == len(steps)-1:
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


def inventory(tmp: Path) -> Json:
    children = Path(f"/proc/self/task/{os.getpid()}/children").read_text().split()
    pipes = []
    for fd in Path("/proc/self/fd").iterdir():
        try:
            name = os.readlink(fd)
        except FileNotFoundError:  # scandir's own descriptor
            continue
        if name.startswith("pipe:"):
            pipes.append(name)
    return dict(children=sorted(children), pipes=sorted(pipes),
                sockets=sorted(p.name for p in tmp.glob("*") if p.is_socket()))


def interrupt_lab(router: Guest, tmp: Path, stage: str, progress: Progress, evidence: Json) -> None:
    evidence["before"]["namespaces"] = router.ip("netns", "list")
    links = {"setup": 2, "operation": 5}[stage]
    names = router.call("smoke-open", links)
    try:
        evidence["active"] = dict(inventory(tmp), namespaces=names, links=links)
        progress("cancel during " + stage)
        signal.raise_signal(signal.SIGTERM)
        raise RuntimeError("controller ignored SIGTERM")
    finally:
        evidence["after"] = dict(namespaces=router.call("smoke-close"))


def run_cancellation(args: argparse.Namespace, out: Path) -> None:
    for stage in ("setup", "operation"):
        target = out / stage
        target.mkdir()
        try:
            scenario(args, target, None, stage)
        except KeyboardInterrupt:
            result = json.loads((target / "result.json").read_text())
            if result["first_failed_barrier"] != "cancel during " + stage:
                raise
            if result["cleanup"]["before"] != result["cleanup"]["after"]:
                raise RuntimeError(f"resource leak during {stage}: {result['cleanup']}")
        else:
            raise RuntimeError(f"expected interruption during {stage}")


def scenario(args: argparse.Namespace, out: Path, reference: str | None, cancel: str | None = None) -> None:
    print(f"Artifacts in {out}", flush=True)
    endpoint = args.old_kernel if reference else args.kernel
    strict = args.nonce if args.mode in STRICT else None
    if args.mode == "disabled":
        endpoint = os.environ["ILNP_DISABLED_KERNEL"]
    if strict or args.mode in NAMESPACE_MODES:
        endpoint = os.environ["ILNP_DEV_KERNEL"]
    kunit = (endpoint == os.environ.get("ILNP_DEV_KERNEL")
             and os.environ.get("ILNP_EXPECT_KUNIT") == "1")
    debug = os.environ.get("ILNP_DEBUG_KERNEL") if kunit else None
    expected = {"smoke": "router ready", "stress": "namespace stress completes",
                "abi": "28 isolated C socket cases",
                "tcp": "23 TCP and MTU namespace variants",
                "reference": "historical echo after cut", "ipv6": "stock stream stops, fresh probes succeed",
                "disabled": "ENOPROTOOPT and ordinary echoes",
                "strict-errors": "strict refusal between ordinary echoes",
                "c-route": "no B offer while unreachable, then the same TCP flow moves to B",
                "c-timeout": "five updates without ACK, original path still usable"}
    result: Json = {"mode": args.mode, "kernel": endpoint, "nonce_size": strict,
              "experiment": reference, "pass": False, "verdict": "inconclusive",
              "id": args.mode, "variant": reference or strict, "layer": "KVM", "seed": None,
              "expected": expected.get(args.mode, "strict echoes and path changes match expectations.json"),
              "observed": {}, "first_failed_barrier": "startup"}
    if kunit:
        result["kunit"] = {"version": KUNIT_VERSION, "required": KUNIT_CASES, "passed": {}}
    if args.mode == "cycles":
        result.update(id="SOAK-003", layer="Namespace", expected="100 fresh pairs, verified echoes and clean teardown")
    if cancel:
        result.update(id="NETNS-003", variant=cancel, expected="SIGTERM and complete cleanup", cleanup={})
    schedule = getattr(args, "schedule", None)
    if schedule:
        (out / "scenario.json").write_text(json.dumps(schedule, indent=2) + "\n")
        result.update(id=schedule["case"], variant=f"{schedule['probe']}-{strict}", seed=schedule["seed"],
                      expected=schedule["expect"], initial_link=schedule["initial_link"])
    save_result(out, result)

    def progress(barrier: str) -> None:
        result["first_failed_barrier"] = barrier

    ready = False
    try:
        with ExitStack() as stack:
            progress("guest boot")
            tmp = stack.enter_context(tempfile.TemporaryDirectory(dir="/tmp"))
            if cancel:
                result["cleanup"]["before"] = inventory(Path(tmp))
            queue: delivery.LinkQueue | None = None
            if schedule and (getattr(args, "late_echo", False) or schedule["case"] in delivery.CASES
                             or schedule["case"] in recovery.CASES or schedule["case"] in conditions.QUEUED
                             or schedule["case"] == soak.SEEDED):
                queue_case = late_echo.CASE if getattr(args, "late_echo", False) else schedule["case"]
                queue = stack.enter_context(delivery.link(tmp, out, queue_case))
            guests = [Guest(stack, role, args.kernel if role == "router" else endpoint, image, tmp, out,
                            queue=queue, legacy=bool(reference and role != "router"))
                      for role, image in zip(ROLES, [args.images[0], *args.old_images] if reference else args.images)
                      if (args.mode not in ("smoke", "cancel") or role == "router")
                      and (args.mode not in NAMESPACE_MODES or role == "client")]
            for guest in guests:
                if guest.call() != guest.role:
                    raise RuntimeError("guest role mismatch")
            budget = schedule["budgets_s"]["run"] if schedule else (cycles.BUDGET if args.mode == "cycles" else 180)
            deadline = time.monotonic() + budget
            for guest in guests:
                guest.deadline = deadline
            ready = True
            progress(args.mode + " setup")
            if cancel:
                interrupt_lab(guests[0], Path(tmp), cancel, progress, result["cleanup"])
            elif args.mode == "stress":
                guests[0].call("stress")
            elif args.mode == "cycles":
                cycles.run(guests[0], progress)
            elif args.mode == "tcp":
                result["cases"] = []
                for inputs in tcp_matrix.cases():
                    progress(json.dumps(inputs, sort_keys=True))
                    row = guests[0].call("tcp", inputs)
                    result["cases"].append(row)
                    tcp_matrix.check(inputs, row)
            elif args.mode == "abi":
                cases = guests[0].call("abi-list")
                if len(cases) != 28 or len(set(cases)) != len(cases):
                    raise ValueError(f"unexpected C socket case list: {cases}")
                result["cases"] = {}
                for case in cases:
                    progress(case)
                    rows = guests[0].call("abi", case)
                    if not rows or rows[-1] != "pass " + case:
                        raise ValueError(f"incomplete C result for {case}: {rows}")
                    result["cases"][case] = rows[:-1]
            elif args.mode == "smoke":
                guests[0].call("smoke")
            else:
                live = None
                if schedule and schedule["case"] in soak.CASES:
                    live = soak.Live(out, stack.enter_context(soak.follow(out, schedule)))
                router, client, server = guests
                control(router, client, server, out, progress, reference, strict, args.mode, schedule, queue, live)
            messages: dict[str, list[str]] = {}
            if debug:
                result["debug"] = debug
                for guest in guests:
                    progress(f"{guest.role} collect kernel log")
                    messages[guest.role] = guest.call("kernel-log")
                    (out / f"{guest.role}.kmsg").write_text("".join(messages[guest.role]))
            progress("guest shutdown")
        for guest in guests:
            progress(f"{guest.role} kernel log")
            log = (out / f"{guest.role}.log").read_text(errors="replace")
            check_kernel_log(log, guest.role)
            kernel_log = debug_log(messages[guest.role], guest.role, debug) if debug else log
            if guest.role != "router" and kunit:
                progress(f"{guest.role} ilnp-cache")
                result["kunit"]["passed"][guest.role] = check_kunit(kernel_log)
                if schedule and schedule["case"] in MATRICES["shared"]:
                    progress(f"{guest.role} session membership")
                    result.setdefault("membership", {})[guest.role] = membership(log, guest.role, schedule)
            if guest.role != "router" and args.mode == "go-ilnpnet":
                progress(f"{guest.role} public Go API")
                check_ilnpnet(probe_log(out, guest.role).read_text(), guest.role)
        if args.mode == "ipv6":
            progress("ordinary control captures")
            for dev, _, _ in LINKS:
                path = out / f"{dev}.pcap"
                packets = subprocess.check_output(["tcpdump", "-n", "-r", path, "ip6 and tcp port 9001"])
                if not packets:
                    raise RuntimeError(f"missing control capture on {dev}")
        if strict and args.mode != "strict-errors":
            if args.mode == "c" or args.mode.startswith("c-"):
                progress("C stream counts and digests")
                result["c_streams"] = check_c_streams(out, probe_ports(args.mode, schedule))
            progress("final trace verification")
            result["wire"] = verify(out, strict, 0, result.get("initial_link", 0))
            if args.mode == "c-timeout":
                # A delayed TCP ACK can still arrive after the probe pauses.
                # Count the same closed capture used by final verification.
                progress("timeout packet counts")
                with (out / "rs.pcap").open("rb") as capture:
                    counts = json.loads(subprocess.check_output([os.environ["ILNP_TRACE"]], stdin=capture))
                (out / "timeout.json").write_text(json.dumps(counts))
                if counts["Updates"] != 5 or counts["Acks"] != 0:
                    raise RuntimeError(counts)
            if args.mode in ("go-ilnpnet", "go-ordinary", "go-controls"):
                wire = result["wire"]
                counts = {"go-ilnpnet": (1, 21, 2), "go-ordinary": (1, 43, 6),
                          "go-controls": (2, 45, 0)}[args.mode]
                if (wire["Flows"], wire["Markers"], wire["Exchanges"]) != counts:
                    raise RuntimeError(f"unexpected Go handover: {wire}")
                if args.mode == "go-ordinary":
                    progress("fixed-segment TCP capture")
                    check_plain(out)
            if schedule:
                journal = json.loads((out / "expectations.json").read_text())
                check_schedule(schedule, result["wire"], journal)
                if schedule["case"] in soak.CASES:
                    progress("endurance checkpoint and transition replay")
                    soak.replay_chunks(out, schedule, journal, result["wire"])
                    transcript = [json.loads(line) for line in (out / "client.jsonl").read_text().splitlines()]
                    delays = json.loads((out / "queue.json").read_text()) if queue else []
                    soak.check_transcript(schedule, journal, transcript, delays)
                if schedule["case"] in conditions.CASES:
                    progress("link condition observations")
                    result["condition"] = conditions.check_run(out, schedule["case"], os.environ["ILNP_TRACE"])
                if isinstance(queue, late_echo.Echoes):
                    progress("late echo release after Locator Update ACK")
                    result["late_echo"] = late_echo.check_run(out)
                elif queue:
                    progress("independent fixed segment delivery replay")
                    if schedule["case"] in recovery.CASES:
                        recovery.check_run(out, schedule["case"])
                    result["delivery"] = json.loads(subprocess.check_output(
                        [os.environ["ILNP_TRACE"], "-dir", out, "-nonce", strict,
                         "-initial-link", str(schedule["initial_link"]), "-delivery"], timeout=5))
                    if schedule["case"] == soak.SEEDED and result["wire"] != result["delivery"]:
                        raise RuntimeError("endurance queue and router evidence differ")
                if schedule["case"] in path_matrix.OVERLAP:
                    progress("locator traffic and client link order")
                    with (out / "rs.pcap").open("rb") as capture:
                        counts = json.loads(subprocess.check_output([os.environ["ILNP_TRACE"]], stdin=capture))
                    transcript = [json.loads(line) for line in (out / "client.jsonl").read_text().splitlines()]
                    path_matrix.check_capture(schedule["case"], counts, transcript)
                    result["locator_traffic"] = counts
                if "access_mtu" in schedule:
                    progress("routed path MSS and packet lengths")
                    routed_mtu.check(schedule, result["wire"], journal, json.loads((out / "mtu.json").read_text()))
                    if schedule["expect"]["moves"] == 0:
                        check_blocked(out)
        observed = result.get("wire", {"completed": args.mode, "guests": [g.role for g in guests]})
        if args.mode == "cycles":
            progress("SOAK-003 transcript")
            observed = cycles.report(out)
        result.update({"pass": True, "verdict": "pass", "first_failed_barrier": None, "observed": observed})
    except BaseException as error:
        if cancel and "after" in result["cleanup"]:
            result["cleanup"]["after"].update(inventory(Path(tmp)))
        result["error"] = repr(error)
        result["observed"] = {"error": repr(error)}
        if ready and isinstance(error, Exception) and not isinstance(error, FileNotFoundError):
            result["verdict"] = "fail"
        raise
    finally:
        save_result(out, result)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("kernel")
    parser.add_argument("images", nargs=3)
    parser.add_argument("old_kernel")
    parser.add_argument("old_images", nargs=2)
    modes = ["ipv6", "smoke", "cancel", "reference"]
    if "ILNP_DEV_KERNEL" in os.environ:
        modes.extend(STRICT)
        modes.extend([*NAMESPACE_MODES, *MATRICES, "endurance", "seeded"])
    if "ILNP_DISABLED_KERNEL" in os.environ:
        modes.extend(["disabled", "ilnp"])
    selection = parser.add_mutually_exclusive_group(required=True)
    selection.add_argument("--mode", choices=modes)
    selection.add_argument("--scenario", type=Path)
    selection.add_argument("--variant", help="one matrix entry, e.g. MOVE-001-go-4")
    parser.add_argument("--late-echo", action="store_true", help="hold the first old-locator echo until after the ACK")
    parser.add_argument("--nonce", choices=["4", "12"])
    parser.add_argument("--artifacts", type=Path)
    args = parser.parse_args()
    if args.late_echo and args.variant not in ("MOVE-001-go-4", "MOVE-001-go-12"):
        parser.error("--late-echo requires MOVE-001-go-4 or MOVE-001-go-12")
    if args.scenario or args.variant is not None:
        if args.nonce or "ILNP_DEV_KERNEL" not in os.environ:
            parser.error("--scenario or --variant requires a development kernel and supplies its own nonce size")
        try:
            plan = variant(args.variant) if args.variant is not None else json.loads(args.scenario.read_text())
            args = scheduled_args(args, resolve_scenario(plan))
        except (ValueError, OSError) as error:
            parser.error(str(error))
    out = (args.artifacts or Path(tempfile.mkdtemp(prefix="handover-"))).resolve()
    if args.artifacts:
        out.mkdir(parents=True)
    if (args.mode == "shared" or (hasattr(args, "schedule") and args.schedule["case"] in GROUPS)) and os.getenv("ILNP_EXPECT_KUNIT") != "1":
        parser.error("session counts require test-handover-kunit")
    if args.mode in ("endurance", "seeded") and args.nonce:
        parser.error("endurance scenarios supply their own nonce size")
    if args.mode == "seeded":
        failures = []
        for seed in range(32):
            target = out / f"seed-{seed:02}"
            target.mkdir()
            try:
                scenario(scheduled_args(args, soak.schedule(seed)), target, None)
            except Exception as error:
                failures.append((target.name, str(error)))
        if failures:
            raise RuntimeError(failures)
        return
    if args.mode == "endurance":
        scenario(scheduled_args(args, soak.schedule()), out, None)
        return
    if args.mode in MATRICES:
        run_paths(args, out, MATRICES[args.mode])
        return
    args.nonce = args.nonce or "4"
    if args.mode == "cancel":
        run_cancellation(args, out)
        return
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
