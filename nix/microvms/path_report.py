"""Reconcile path schedules, socket queries and independent packet replay."""
import json
import subprocess
import sys
from pathlib import Path

import conditions
import delivery
import path_matrix
import recovery
from contract import records
from runner import MATRICES, check_schedule, path_schedule, probes
from sessions import read, result
from tcp_report import single_flow_queries
from wire import Json, plan_rows


def variants(plan: str) -> tuple[dict[str, Json], dict[str, tuple[str, Json]]]:
    schedules: dict[str, tuple[str, Json]] = {}
    for mode in ("paths", "overlap"):
        for case in MATRICES[mode]:
            for probe in probes(case):
                for nonce in (4, 12):
                    schedules[f"{case}/{probe}-{nonce}"] = (mode, path_schedule(case, probe, nonce, 17))
    section = plan.partition("\n## T08 ")[2].partition("\n## T09 ")[0]
    rows = plan_rows(section, ("| MOVE-",), 16)
    if rows.keys() != schedules.keys() or any(r["layers"] != ["KVM"] for r in rows.values()):
        raise ValueError("T08 plan and path schedules differ")
    return rows, schedules


def check_timing(path: Path, moves: int) -> Json:
    timing = read(path / "timing.json")
    switches = timing["switch_seconds"]
    if (len(switches) != moves or any(not 0 < t <= 30 for t in switches)
            or not 0 < timing["max_echo_gap_seconds"] <= 5):
        raise ValueError(f"unexpected path timing in {path}")
    return timing


def replay(path: Path, kernel: str, schedule: Json, trace: str | Path) -> Json:
    case = schedule["case"]
    nonce = str(schedule["nonce_bytes"])
    mode = "go-reuse" if case == "MOVE-004" else schedule["probe"] + "-handover"
    run = result(path, mode, nonce)
    if (run["kernel"] != kernel or run["id"] != case or run["expected"] != schedule["expect"]
            or run["initial_link"] != schedule["initial_link"] or read(path / "scenario.json") != schedule):
        raise ValueError(f"unexpected schedule or kernel in {path}")
    wire = json.loads(subprocess.check_output([trace, "-dir", path, "-nonce", nonce,
                                               "-initial-link", str(schedule["initial_link"])]))
    if wire != run["wire"] or wire != read(path / "verification.json"):
        raise ValueError(f"packet replay differs in {path}")
    journal = read(path / "expectations.json")
    check_schedule(schedule, wire, journal)
    if case in recovery.CASES:
        recovery.check_run(path, case)
        barriers = recovery.barriers(case, journal)
    elif case in conditions.CASES:
        barriers = conditions.barriers(case, journal)
    elif case in delivery.CASES:
        barriers = delivery.barriers(case, journal)
    else:
        barriers = path_matrix.barriers(schedule, journal)
    cookies = single_flow_queries(schedule, records(path / "queries.jsonl"), barriers)
    timing = check_timing(path, schedule["expect"]["moves"])
    observed: Json = dict(wire=wire, cookies=cookies, timing=timing)
    if case in conditions.CASES:
        observed["condition"] = conditions.check_run(path, case, trace)
        if observed["condition"] != run["condition"]:
            raise ValueError(f"link condition differs in {path}")
    if case in path_matrix.OVERLAP:
        with (path / "rs.pcap").open("rb") as capture:
            counts = json.loads(subprocess.check_output([trace], stdin=capture))
        if counts != run["locator_traffic"]:
            raise ValueError(f"locator traffic differs in {path}")
        path_matrix.check_capture(case, counts, records(path / "client.jsonl"))
        observed["locator_traffic"] = counts
    return observed


def report(out: Path, trace: str | Path = "ilnp-trace") -> list[Json]:
    rows, schedules = variants((out / "plan.md").read_text())
    kernel = (out / "kernels.sha256").read_text().split()[1]
    for key, (mode, schedule) in schedules.items():
        observed = replay(out / mode / key.replace("/", "-"), kernel, schedule, trace)
        rows[key].update(observed=observed, verdict="pass")
    return list(rows.values())


if __name__ == "__main__":
    root = Path(sys.argv[1])
    (root / "variants.json").write_text(json.dumps(report(root), indent=2) + "\n")
