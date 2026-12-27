"""Replay the five T10 network controls, including the two stock and disabled boots."""
import json
import subprocess
from pathlib import Path
from typing import Any

import runner
import soak
from contract import records
from path_report import check_timing
from sessions import read, result
from soak_report import sockets
from wire import Json, plan_rows

ACCESS = [f"2001:db8:10:{i}:14:4fff:ff20:ee65" for i in range(4)]
FIXED = "2001:db8:1140:1000::1"


def dial(args: list[Any], reply: list[Any], source: str, port: int) -> int:
    if (args != ["dial", source, runner.SERVER, port] or reply[0] != source
            or not 0 < reply[1] <= 65535):
        raise ValueError(f"wrong ordinary connection from {source} to port {port}")
    return reply[1]


def stock(entries: list[Any]) -> Json:
    # A probe on 9001 must succeed on each path. The original flow on
    # 9000 must still echo during overlap, then stop after the first cut.
    expected: list[tuple[Any, ...]] = [("dial", 0, 9000)] + [("echo", 9000)] * 10
    for link in range(4):
        if link == 1:
            expected.append(("echo", 9000))
        if link:
            expected.append(("down", link - 1))
        expected.append(("dial", link, 9001))
        if link == 1:
            expected.append(("lost", 9000))
        expected.append(("echo", 9001))
    actual: list[tuple[Any, ...]] = []
    markers: set[str] = set()
    lost = None
    for _, args, reply in entries:
        if args[:1] == ["dial"]:
            dial(args, reply["ok"], args[1], args[3])
            actual.append(("dial", ACCESS.index(args[1]), args[3]))
        elif args[:1] == ["echo"]:
            if args[2] in markers:
                raise ValueError("repeated stock marker")
            markers.add(args[2])
            if reply["ok"] == args[2]:
                actual.append(("echo", args[1]))
            elif reply["ok"] in ("TimeoutError", "ConnectionResetError", "BrokenPipeError", "EOFError"):
                lost = reply["ok"]
                actual.append(("lost", args[1]))
            else:
                raise ValueError("unexpected stock echo")
        elif args[:3] == ["ip", "link", "set"] and args[-1] == "down" and reply == {"ok": ""}:
            actual.append(("down", ["c0", "c1", "c2"].index(args[3])))
    if actual != expected:
        raise ValueError("wrong stock probe or cut order")
    return dict(original_echoes=11, after_cut=lost, probes=ACCESS)


def probes(entries: list[Any], sources: list[str]) -> list[str]:
    events = [(args, reply["ok"]) for _, args, reply in entries
              if args[:1] == ["udp"] or args[:2] == ["echo", 9001]
              or (args[:1] == ["dial"] and args[-1] == 9001)]
    if len(events) != len(sources)*3:
        raise ValueError("incomplete TCP and UDP probes")
    markers = []
    for i, src in enumerate(sources):
        connection, tcp, udp = events[3*i:3*i+3]
        dial(*connection, src, 9001)
        marker = tcp[1]
        if (not marker or marker in markers or tcp[0] != ["echo", 9001, marker]
                or udp != (["udp", src, runner.SERVER, marker], marker)):
            raise ValueError("ordinary TCP or UDP echo mismatch")
        markers.append(marker)
    return markers


def check_windows(client: list[Any], router: list[Any]) -> None:
    # Each link change starts a new interval. Probe both fixed sockets
    # in every interval and the access segment after each link comes up.
    changes = [(t, args[-1]) for t, args, _ in client if args[:3] == ["ip", "link", "set"]]
    if [state for _, state in changes] != ["up"] + ["up", "down"]*3:
        raise ValueError("wrong access link changes")
    for i, (start, state) in enumerate(changes):
        stop = changes[i+1][0] if i+1 < len(changes) else float("inf")
        fixed = [args[:2] for t, args, _ in router if start < t < stop and args[:1] == ["echo"]]
        access = [args[1] for t, args, _ in client if start < t < stop and args[:1] == ["udp"]]
        if fixed != [["echo", 9000], ["echo", 9001]] or len(access) != int(state == "up"):
            raise ValueError(f"ordinary probes outside link interval {i}")


def ordinary(path: Path, disabled: bool = False) -> Json:
    client = records(path / "client.jsonl")
    router = records(path / "router.jsonl")
    access = probes(client, [ACCESS[0]]*2 if disabled else ACCESS)
    fixed = probes(router, [FIXED]*(1 if disabled else 7))
    if set(access).intersection(fixed):
        raise ValueError("reused access marker on fixed segment")
    if not disabled:
        check_windows(client, router)
    return dict(access=access, fixed=fixed)


def fixed_flow(path: Path) -> Json:
    data = read(path / "plain.json")
    events = [(args, reply["ok"]) for _, args, reply in records(path / "router.jsonl")
              if args[:2] == ["echo", 9000] or (args[:1] == ["dial"] and args[-1] == 9000)]
    if (not events or dial(*events[0], FIXED, 9000) != data["port"]
            or events[1:] != [(["echo", 9000, marker], marker) for marker in data["markers"]]):
        raise ValueError("fixed stream changed")
    runner.check_plain(path)
    return data


def go_run(path: Path, kernel: str, trace: str | Path) -> Json:
    api = path.name == "go-ilnpnet"
    moves = 1 if api else 3
    run = result(path, path.name, "4")
    wire = json.loads(subprocess.check_output([trace, "-dir", path, "-nonce", "4"], timeout=10))
    if (run["kernel"] != kernel or wire != run["wire"] or wire != run["observed"]
            or wire != read(path / "verification.json")
            or (wire["Flows"], wire["Markers"], wire["Exchanges"]) != (1, 10+11*moves, 2*moves)):
        raise ValueError(f"wrong trace or kernel for {path.name}")
    for role, response in (("client", "connected"), ("server", "listening")):
        starts = [(args, reply["ok"]) for _, args, reply in records(path / f"{role}.jsonl")
                  if args[:1] in (["strict"], ["ilnpnet"])]
        if starts != [(["ilnpnet" if api else "strict", runner.SERVER, "4", "/ilnp-probe", 9002], response)]:
            raise ValueError(f"wrong {role} probe")
        if api:
            runner.check_ilnpnet(runner.probe_log(path, role).read_text(), role)
    plan: Json = dict(initial_link=0, nonce_bytes=4, ports=[9002], budgets_s=dict(run=180, move=30),
                      events=[dict(to=i+1) for i in range(moves)])
    journal = read(path / "expectations.json")
    cookies = sockets(path, plan, soak.barriers(plan, journal))
    soak.check_transcript(plan, journal, records(path / "client.jsonl"), [])
    return dict(wire=wire, cookies=cookies, timing=check_timing(path, moves))


def report(out: Path, trace: str | Path = "ilnp-trace") -> list[Json]:
    contract = out / "contract"
    rows = plan_rows((out / "plan.md").read_text(), ("| REG-", "| GO-006 "), 5)
    kernels = read(contract / "build.json")["kernels"]
    for name, build in (("ipv6", "stock"), ("disabled", "disabled")):
        if result(contract / name, name)["kernel"] != kernels[build] + "/bzImage":
            raise ValueError(f"wrong kernel for {name}")
    enabled = kernels["enabled"] + "/bzImage"
    path = out / "go-ordinary"
    observed = {
        "REG-001": stock(records(contract / "ipv6/client.jsonl")),
        "REG-002/disabled": ordinary(contract / "disabled", True),
        "REG-002/enabled": ordinary(path),
        "REG-003": dict(strict=go_run(path, enabled, trace), plain=fixed_flow(path)),
        "GO-006": go_run(out / "go-ilnpnet", enabled, trace),
    }
    if rows.keys() != observed.keys() or any(r["layers"] != ["KVM"] for r in rows.values()):
        raise ValueError("T10 live rows differ from plan")
    return [dict(row, observed={"KVM": observed[key]}, verdict="pass") for key, row in rows.items()]
