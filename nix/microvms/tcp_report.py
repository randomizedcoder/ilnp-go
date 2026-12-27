"""Reconcile T06 plan rows with namespace and routed guest evidence."""
import json
import sys
from collections.abc import Iterable, Sequence
from pathlib import Path
from typing import Any

import routed_mtu
import tcp_matrix
from probe_log import probe_log
from contract import records
from runner import (KUNIT_VERSION, MATRICES, SERVER, SHARED, c_records, check_kunit, check_schedule,
                    go_cookies, membership, path_schedule)
from sessions import read, result
from wire import Json, plan_rows


def namespace_rows(plan: str) -> dict[str, Json]:
    rows = plan_rows(plan, ("| TCP-", "| MTU-"), 30)
    rows = {case: row for case, row in rows.items() if row["layers"] == ["Namespace"]}
    if rows.keys() != {args["case"] for args in tcp_matrix.cases()}:
        raise ValueError("T06 plan and namespace inputs differ")
    return rows


def reconcile(run: Json, transcript: list[Any]) -> dict[str, list[Json]]:
    events = [(args, reply) for _, args, reply in transcript if args]
    inputs = list(tcp_matrix.cases())
    if [args for args, _ in events] != [["tcp", args] for args in inputs]:
        raise ValueError("missing or unexpected TCP case")
    if [reply["ok"] for _, reply in events] != run["cases"]:
        raise ValueError("TCP case mismatch between result and guest")
    observed: dict[str, list[Json]] = {}
    cookies: set[int] = set()
    for args, row in zip(inputs, run["cases"], strict=True):
        tcp_matrix.check(args, row)
        for cookie, *_ in row["before"]:
            if cookie in cookies:
                raise ValueError("reused socket between cases")
            cookies.add(cookie)
        observed.setdefault(row["case"], []).append(row)
    return observed


def routed_rows(plan: str) -> dict[str, Json]:
    rows = plan_rows(plan, ("| MTU-003", "| MTU-004"), 4)
    if rows.keys() != routed_mtu.CASES.keys() or any(row["layers"] != ["KVM"] for row in rows.values()):
        raise ValueError("T06 plan and routed inputs differ")
    return rows


def routed_queries(schedule: Json, queries: list[Json]) -> dict[str, str]:
    # Query after the first ten markers, then at overlap and withdrawal
    # on every new link. An excluded candidate has no overlap.
    barriers = [(10, 0)]
    for step, event in enumerate(schedule["events"]):
        if event["action"] == "exclude":
            barriers.append((21, 0))
        else:
            barriers.extend([(13 + 14 * step, event["to"]), (24 + 14 * step, event["to"])])
    return single_flow_queries(schedule, queries, barriers)


def single_flow_queries(schedule: Json, queries: list[Json], barriers: Iterable[tuple[int, int]]) -> dict[str, str]:
    cookies: dict[str, str] = {}
    expected: list[Json] = []
    for barrier, link in barriers:
        mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
        for role, src, dst in (("client", mobile, SERVER), ("server", SERVER, mobile)):
            if len(expected) >= len(queries):
                raise ValueError("missing routed socket query")
            sockets = queries[len(expected)]["sockets"]
            if len(sockets) != 1 or int(next(iter(sockets))) <= 0:
                raise ValueError("expected one socket per endpoint")
            cookie = cookies.setdefault(role, next(iter(sockets)))
            expected.append(dict(link=link, role=role, barrier=barrier,
                                 sockets={cookie: [str(schedule["nonce_bytes"]), src, dst]}))
    if queries != expected:
        raise ValueError("routed endpoint or cookie changed")
    return cookies


def routed_run(path: Path, kernel: str, case: str, size: int) -> Json:
    run = result(path, "go-handover", str(size))
    schedule = path_schedule(case, "go", size, 17)
    if (run["kernel"] != kernel or run["id"] != case or run["expected"] != schedule["expect"]
            or read(path / "scenario.json") != schedule or run["wire"] != read(path / "verification.json")):
        raise ValueError(f"unexpected routed run in {path}")
    journal = read(path / "expectations.json")
    samples = read(path / "mtu.json")
    check_schedule(schedule, run["wire"], journal)
    routed_mtu.check(schedule, run["wire"], journal, samples)
    cookies = routed_queries(schedule, records(path / "queries.jsonl"))
    for role in ("client", "router"):
        transcript = records(path / f"{role}.jsonl")
        states = [(args[1], reply["ok"]) for _, args, reply in transcript
                  if args[:1] == ["mtu"] and args[1] != "rs"]
        expected = [(f"{role[0]}{i}", dict(mtu=mtu, up=True, offloads=False))
                    for i, mtu in enumerate(schedule["access_mtu"])]
        rejected = [args[1] for _, args, _ in transcript if args[:1] == ["reject-address"]]
        if states != expected or rejected != ([role[0] + "1"] if case == "MTU-004/1279" else []):
            raise ValueError(f"inconsistent {role} access links in {path}")
    for side, role in enumerate(("client", "server")):
        replies = [r["ok"] for _, args, r in records(path / f"{role}.jsonl")
                   if args[:1] == ["bulk-result"] or (args[:1] == ["marker"] and args[1].startswith("bulk "))]
        if replies != [f"bulk {s['sequence']} {s['mss'][side]}" for s in samples]:
            raise ValueError(f"inconsistent {role} MSS evidence in {path}")
    if case == "MTU-004/1279":
        blocked = read(path / "blocked.json")
        for link in ("r0", "rs"):
            if (blocked[link]["Updates"] or blocked[link]["Acks"]
                    or (path / f"blocked-{link}.pcap").read_bytes() != (path / f"{link}.pcap").read_bytes()):
                raise ValueError("unexpected locator exchange below IPv6 minimum")
    return dict(samples=samples, cookies=cookies, wire=run["wire"])


def stream_rows(plan: str) -> dict[str, Json]:
    rows = plan_rows(plan, ("| TCP-001/", "| TCP-005 ", "| MULTI-"), 9)
    expected = {"TCP-001/4", "TCP-001/12", "TCP-005", *MATRICES["shared"]}
    if rows.keys() != expected or any(row["layers"] != (["C", "KVM"] if case.startswith("TCP-001/")
                                                           else ["KVM"]) for case, row in rows.items()):
        raise ValueError("T06 plan and stream inputs differ")
    return rows


def stream_queries(path: Path, schedule: Json, queries: list[Json]) -> dict[str, dict[int, str]]:
    """Bind each marker barrier to the cookies of the surviving listeners."""
    ports = schedule["ports"]
    size = str(schedule["nonce_bytes"])
    case = schedule["case"]
    cookies: dict[str, dict[int, str]] = {}
    for role in ("client", "server"):
        first = next(q["sockets"] for q in queries if q["role"] == role)
        if len(first) != len(ports) or any(int(cookie) <= 0 for cookie in first):
            raise ValueError(f"bad {role} cookies")
        if case == "TCP-001":
            cookies[role] = {ports[0]: next(iter(first))}
        else:
            cookies[role] = go_cookies(path, role, ports, {role: set(first)})

    expected: list[Json] = []

    def barrier(position: int, link: int, active: Sequence[int]) -> None:
        mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
        for role, src, dst in (("client", mobile, SERVER), ("server", SERVER, mobile)):
            sockets = {cookies[role][port]: [size, src, dst] for port in active}
            expected.append(dict(role=role, link=link, barrier=position, sockets=sockets))

    position = 9 if case == "TCP-001" else len(ports) * 10
    barrier(position, 0, ports)
    for event in schedule["events"]:
        position += int("idle_until_overlap" in event) + 1 + len(ports)
        barrier(position, event["to"], ports)
        position += 1 + 10 * len(ports)
        barrier(position, event["to"], ports)
        if "close_after_cut" in event:
            position += 1
            ports = ports[1:]
    if queries != expected:
        raise ValueError("wrong listener, cookie or path at stream barrier")
    return cookies


def stream_run(path: Path, kernel: str, case: str, size: int) -> Json:
    c = case == "TCP-001"
    shared = case in MATRICES["shared"]
    schedule = path_schedule(case, "c" if c else "go", size, 17)
    mode = "c" if c else "go-two" if case in SHARED else "go-handover"
    run = result(path, mode, str(size))
    if (run["kernel"] != kernel or run["id"] != case or run["expected"] != schedule["expect"]
            or read(path / "scenario.json") != schedule or run["wire"] != read(path / "verification.json")
            or ("kunit" in run) != shared):
        raise ValueError(f"unexpected stream run in {path}")
    journal = read(path / "expectations.json")
    check_schedule(schedule, run["wire"], journal)
    cookies = stream_queries(path, schedule, records(path / "queries.jsonl"))
    observed: Json = dict(wire=run["wire"], cookies={role: {str(p): v for p, v in sockets.items()}
                                                     for role, sockets in cookies.items()})
    ports = schedule["ports"]
    closing = next((e for e in journal if e.get("Control") in ("close", "half-close")), None)
    for role in ("client", "server"):
        log = (path / f"{role}.log").read_text(errors="replace")
        transcript = records(path / f"{role}.jsonl")
        start = [(args[4], reply["ok"]) for _, args, reply in transcript if args[:1] == ["strict"]]
        if start != [(p, "connected" if role == "client" else "listening") for p in ports]:
            raise ValueError(f"unexpected {role} connections")
        if shared:
            passed = check_kunit(log)
            if (run["kunit"]["version"] != KUNIT_VERSION or run["kunit"]["required"] != passed
                    or run["kunit"]["passed"][role] != passed
                    or run["membership"][role] != membership(log, role, schedule)):
                raise ValueError(f"inconsistent {role} shared session evidence")
            observed["membership"] = run["membership"]
        if closing:
            final = closing["Sequence"] + (63 if case == "TCP-005" else 0)
            expected = dict(closed_port=closing["Port"], final_sequence=final)
            if role == "client":
                request = ["marker", closing["Control"] + " " + closing["Marker"], closing["Port"]]
                if [reply["ok"] for _, args, reply in transcript if args == request] != [f"closed {final}"]:
                    raise ValueError("wrong final record")
            exits = [(args, reply["ok"]) for _, args, reply in transcript if args[:1] == ["wait-close"]]
            if read(path / "controls.json") != expected or exits != [(["wait-close", closing["Port"]], True)]:
                raise ValueError(f"missing {role} clean close")
            observed["close"] = expected
        if c:
            source, hashes = c_records(probe_log(path, role).read_text(), role, ports)[ports[0]]
            summary = dict(ClientPort=source, Records=len(hashes), FNV64=hashes[-1])
            if (summary != journal[-1]["Stream"] or summary != run["c_streams"][str(ports[0])]
                    or summary["Records"] != journal[-1]["Sequence"]):
                raise ValueError(f"inconsistent {role} C summary")
            observed["stream"] = summary
    if case == "MULTI-003":
        idle = read(path / "controls.json")
        entry = next(e for e in journal if e.get("Control") == "idle")
        if idle["idle_port"] != ports[1] or not 0 < idle["first_echo_seconds"] <= 5:
            raise ValueError("invalid idle or resume evidence")
        for role in ("client", "server"):
            snap = idle["snapshots"][role]
            if snap["cookie"] != cookies[role][ports[1]] or snap["sequence"] != entry["Sequence"]:
                raise ValueError(f"inconsistent {role} idle socket")
        observed["idle"] = idle
    return observed


def report(out: Path) -> list[Json]:
    plan = (out / "plan.md").read_text()
    rows = namespace_rows(plan)
    kernels = [line.split()[1] for line in (out / "kernels.sha256").read_text().splitlines()]
    if len(set(kernels)) != 2:
        raise ValueError("expected distinct endpoint builds")
    for build, kernel in zip(("enabled", "kunit"), kernels, strict=True):
        path = out / build
        run = result(path, "tcp")
        if run["kernel"] != kernel or ("kunit" in run) != (build == "kunit"):
            raise ValueError("unexpected kernel for " + build)
        if build == "kunit":
            passed = check_kunit((path / "client.log").read_text(errors="replace"))
            if run["kunit"] != dict(version=KUNIT_VERSION, required=passed, passed=dict(client=passed)):
                raise ValueError("inconsistent KUnit evidence")
        for case, evidence in reconcile(run, records(path / "client.jsonl")).items():
            rows[case].setdefault("observed", {})[build] = evidence
    for case, row in routed_rows(plan).items():
        observed: dict[str, Json] = {}
        for size in (4, 12):
            path = out / "mtu" / f"{case.replace('/', '-')}-go-{size}"
            observed[str(size)] = routed_run(path, kernels[0], case, size)
        rows[case] = dict(row, observed=dict(enabled=observed))
    for case, row in stream_rows(plan).items():
        shared = case in MATRICES["shared"]
        build, directory, kernel = ("kunit", "shared", kernels[1]) if shared else ("enabled", "streams", kernels[0])
        c = case.startswith("TCP-001/")
        recipe, probe = ("TCP-001", "c") if c else (case, "go")
        observed = {}
        for size in ([int(case.split("/")[1])] if c else [4, 12]):
            path = out / directory / f"{recipe.replace('/', '-')}-{probe}-{size}"
            observed[str(size)] = stream_run(path, kernel, recipe, size)
        rows[case] = dict(row, observed={build: observed})
    return [dict(row, verdict="pass") for row in rows.values()]


if __name__ == "__main__":
    root = Path(sys.argv[1])
    (root / "variants.json").write_text(json.dumps(report(root), indent=2) + "\n")
