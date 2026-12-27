"""Reconcile the T05 plan with kernel, namespace and routed guest evidence."""
import hashlib
import json
import sys
from pathlib import Path
from typing import Any

from contract import migration, records
from runner import KUNIT_VERSION, SERVER, check_kunit
from wire import Json, plan_rows


def read(path: Path) -> Any:
    return json.loads(path.read_text())


def result(path: Path, mode: str, nonce: str | None = None) -> Json:
    data = read(path / "result.json")
    if (data["mode"], data["nonce_size"]) != (mode, nonce):
        raise ValueError(f"unexpected mode or nonce in {path}")
    if mode != "cancel" and (data["pass"] is not True or data["verdict"] != "pass"):
        raise ValueError(f"failed run in {path}")
    artifacts = {}
    for item in path.iterdir():
        if item.name != "result.json" and item.is_file():
            with item.open("rb") as stream:
                artifacts[item.name] = hashlib.file_digest(stream, "sha256").hexdigest()
    if data["artifacts"] != artifacts:
        raise ValueError(f"artifact mismatch in {path}")
    return data


def boot(path: Path, run: Json, kernel: str, role: str, required: set[str]) -> None:
    suite = run["kunit"]
    passed = check_kunit((path / f"{role}.log").read_text(errors="replace"))
    if (run["kernel"] != kernel or suite["version"] != KUNIT_VERSION
            or suite["passed"][role] != passed or suite["required"] != passed):
        raise ValueError(f"inconsistent KUnit evidence in {path}/{role}")
    ids = {case for case in passed if case.startswith(("SESSION-", "ROUTE-"))}
    if ids != required or "ilnp_test_isolation" not in passed:
        raise ValueError(f"unexpected session cases in {path}/{role}")


def stress(output: str) -> dict[str, list[str]]:
    lines = output.splitlines()
    expected: dict[str, list[str]] = {"NETNS-001": [], "NETNS-002": [], "ROUTE-003": []}
    for size in (4, 12):
        expected["NETNS-001"].append(f"NETNS-001 nonce={size} isolated=2 residual=0")
        expected["NETNS-002"].append(
            f"NETNS-002 nonce={size} namespaces=6 survivor=10 replacement=10 residual=0")
        for cycle in (1, 2):
            expected["ROUTE-003"].append(f"ROUTE-003 nonce={size} cycle={cycle} index=42 path=A")
        expected["ROUTE-003"].append(f"ROUTE-003 nonce={size} reset=received residual=0")
    for case, events in expected.items():
        if [line for line in lines if line.startswith(case)] != events:
            raise ValueError(f"incomplete stress evidence for {case}")
    if lines.count("observed two-locator offer and retry") != 4:
        raise ValueError("missing retry observations")
    return expected


def cancellation(data: Json, stage: str) -> Json:
    if (data["pass"] is not False or data["verdict"] != "inconclusive"
            or data["error"] != "KeyboardInterrupt()" or data["id"] != "NETNS-003"
            or data["variant"] != stage or data["first_failed_barrier"] != "cancel during " + stage):
        raise ValueError(f"wrong interruption during {stage}")
    cleanup = data["cleanup"]
    before, active = cleanup["before"], cleanup["active"]
    names = {line.split()[0] for line in active["namespaces"].splitlines()}
    if (before != cleanup["after"] or before["namespaces"] or before["sockets"]
            or active["links"] != {"setup": 2, "operation": 5}[stage]
            or names != {"router", "client", "server"}
            or len(set(active["children"]) - set(before["children"])) != 1
            or len(set(active["pipes"]) - set(before["pipes"])) != 2
            or active["sockets"] != ["r0", "r1", "r2", "r3", "rs"]):
        raise ValueError(f"unexpected resource inventory during {stage}")
    return cleanup


def recovery(client: list[Any], captures: dict[str, Json]) -> Json:
    address = "2001:db8:10:1:14:4fff:ff20:ee65"
    failed = [(t, reply["ok"]) for t, args, reply in client
              if args == ["unreachable", SERVER, address, "c1"]]
    restored = [t for t, args, reply in client
                if args == ["ip", "-6", "route", "get", SERVER, "from", address]
                and "dev c1 " in reply["ok"]]
    if (len(failed) != 2 or any("Network is unreachable" not in msg for _, msg in failed)
            or failed[1][0] - failed[0][0] < 2 or len(restored) != 1 or restored[0] <= failed[1][0]):
        raise ValueError("missing unreachable interval or route restoration")
    echoes = [args[1] for t, args, reply in client if failed[0][0] < t < failed[1][0]
              and args[:1] == ["marker"] and reply["ok"] == args[1]]
    if len(echoes) != 10 or len(set(echoes)) != 10:
        raise ValueError("missing A echoes while B unreachable")
    if set(captures) != {"r0", "rs"} or any(
            trace["Updates"] or trace["Acks"] or min(trace["Payload"]) <= 0
            for trace in captures.values()):
        raise ValueError("unexpected traffic while B unreachable")
    return dict(blocked_seconds=failed[1][0] - failed[0][0], echoes=echoes, captures=captures)


def report(out: Path) -> list[Json]:
    rows = plan_rows((out / "plan.md").read_text(), ("| SESSION-", "| ROUTE-", "| NETNS-"), 22)
    required = {case for case, row in rows.items() if row["layers"] == ["KUnit"]}
    kernel = (out / "kernel.sha256").read_text().split()[1]
    boots: list[str] = []
    observed: dict[str, Json] = {}
    for name, mode, nonce in (("handover", "c-handover", "12"), ("route", "c-route", "4")):
        path = out / name
        run = result(path, mode, nonce)
        for role in ("client", "server"):
            boot(path, run, kernel, role, required)
            boots.append(f"{name}/{role}")
        evidence = migration(run["wire"], records(path / "queries.jsonl"), nonce, name == "route")
        routes = [reply for _, args, reply in records(path / "router.jsonl")
                  if args == ["ip", "-6", "route", "show", "exact", "2001:db8:10:0::/64"]]
        if routes != [{"ok": ""}]:
            raise ValueError("old return route still present")
        if name == "route":
            evidence.update(recovery(records(path / "client.jsonl"), read(path / "blocked.json")))
            observed["ROUTE-002"] = {"KVM": evidence}
        else:
            observed["ROUTE-004"] = {"KVM": dict(evidence, old_route=routes)}

    for build in ("kunit", "enabled"):
        path = out / ("stress-" + build)
        run = result(path, "stress")
        if build == "kunit":
            boot(path, run, kernel, "client", required)
            boots.append("stress-kunit/client")
        elif run["kernel"] == kernel or "kunit" in run:
            raise ValueError("expected regular enabled kernel")
        output, = [reply["ok"] for _, args, reply in records(path / "client.jsonl") if args == ["stress"]]
        for case, events in stress(output).items():
            observed.setdefault(case, {"Namespace": {}})["Namespace"][build] = events
    observed["NETNS-001"]["KUnit"] = "stress-kunit/client ilnp_test_isolation"
    for case in required:
        observed[case] = {"KUnit": boots}
    for stage in ("setup", "operation"):
        data = result(out / "cancel" / stage, "cancel")
        observed["NETNS-003/" + stage] = {"KVM": cancellation(data, stage)}
    if observed.keys() != rows.keys() or any(set(row["layers"]) != observed[case].keys()
                                              for case, row in rows.items()):
        raise ValueError("T05 plan and observed layers differ")
    return [dict(row, observed=observed[case], verdict="pass") for case, row in rows.items()]


if __name__ == "__main__":
    root = Path(sys.argv[1])
    (root / "variants.json").write_text(json.dumps(report(root), indent=2) + "\n")
