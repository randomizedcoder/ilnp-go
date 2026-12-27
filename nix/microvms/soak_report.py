"""Offline reconciliation of T11 captures, guest transcripts and schedules."""
import argparse
import hashlib
import json
import subprocess
from pathlib import Path

import cycles
import soak
from contract import records
from runner import SERVER, check_schedule, go_cookies, resolve_scenario
from sessions import read, result
from soak_run import BUDGET, MODES, run
from wire import Json, plan_rows


def check_times(times: list[float], intervals: list[tuple[float, float]]) -> None:
    if (len(times) != len(MODES) + 1 or not 0 < times[-1] - times[0] <= BUDGET
            or len(intervals) != 34):
        raise ValueError("incomplete campaign or four-hour limit exceeded")
    groups = ([intervals[0]], intervals[1:-1], [intervals[-1]])
    for mode, group, lower, upper in zip(MODES, groups, times[:-1], times[1:], strict=True):
        for start, end in group:
            if not lower <= start < end <= upper:
                raise ValueError(f"overlapping or misplaced transcript in {mode}")
            lower = end


def manifest(out: Path) -> str:
    files = [out / name for name in ("plan.md", "enabled.config", "kernel.sha256", "timing.json",
                                      "variants.json", "ilnp-trace")]
    files.extend(sorted((out / "series").iterdir()))
    files.extend(sorted(out.rglob("result.json")))
    lines = []
    for path in files:
        with path.open("rb") as stream:
            digest = hashlib.file_digest(stream, "sha256").hexdigest()
        lines.append(f"{digest}  {path.relative_to(out)}\n")
    return "".join(lines)


def check_campaign(out: Path) -> None:
    paths = [out / "endurance", *(out / "seeded" / f"seed-{i:02}" for i in range(32)), out / "cycles"]
    if set((out / "seeded").iterdir()) != set(paths[1:-1]):
        raise ValueError("expected exactly 32 seed directories")
    intervals = []
    for path in paths:
        entries = records(path / "client.jsonl")
        intervals.append((entries[0][0], entries[-1][0]))
    check_times(read(out / "timing.json"), intervals)
    if read(paths[0] / "result.json")["kernel"] != (out / "kernel.sha256").read_text().split()[1]:
        raise ValueError("unexpected endurance kernel")


def sockets(path: Path, plan: Json, positions: list[tuple[int, int]]) -> dict[str, dict[str, str]]:
    queries = records(path / "queries.jsonl")
    if len(queries) != len(positions) * 2:
        raise ValueError("wrong query count")
    identities: dict[str, set[str]] = {}
    for i, (barrier, link) in enumerate(positions):
        mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
        for j, (role, src, dst) in enumerate((("client", mobile, SERVER), ("server", SERVER, mobile))):
            row = queries[2*i+j]
            cookies = identities.setdefault(role, set(row["sockets"]))
            expected = {cookie: [str(plan["nonce_bytes"]), src, dst] for cookie in cookies}
            if (len(cookies) != len(plan["ports"]) or any(int(c) <= 0 for c in cookies)
                    or row != dict(role=role, link=link, barrier=barrier, sockets=expected)):
                raise ValueError(f"socket changed at {role} barrier {barrier}")
    return {role: {str(port): cookie for port, cookie in go_cookies(path, role, plan["ports"], identities).items()}
            for role in identities}


def replay(path: Path, trace: str | Path = "ilnp-trace", kernel: str | None = None) -> Json:
    plan = resolve_scenario(read(path / "scenario.json"))
    if plan["case"] not in soak.CASES:
        raise ValueError("expected endurance case")
    mode = "go-two" if len(plan["ports"]) == 2 else "go-handover"
    nonce = str(plan["nonce_bytes"])
    run = result(path, mode, nonce)
    if ((kernel and run["kernel"] != kernel) or run["id"] != plan["case"] or run["seed"] != plan["seed"]
            or run["initial_link"] != plan["initial_link"] or run["expected"] != plan["expect"]):
        raise ValueError("endurance result and schedule differ")
    command = [trace, "-dir", path, "-nonce", nonce, "-initial-link", str(plan["initial_link"])]
    wire = json.loads(subprocess.check_output(command, timeout=15))
    if wire != run["wire"] or wire != run["observed"] or wire != read(path / "verification.json"):
        raise ValueError("wire replay differs")
    journal = read(path / "expectations.json")
    check_schedule(plan, wire, journal)
    chunks = soak.replay_chunks(path, plan, journal, wire, trace)
    cookies = sockets(path, plan, soak.barriers(plan, journal))
    queue: list[Json] = []
    if plan["case"] == soak.SEEDED:
        delivery = json.loads(subprocess.check_output(command + ["-delivery"], timeout=15))
        if delivery != wire or delivery != run["delivery"]:
            raise ValueError("server evidence differs")
        queue = read(path / "queue.json")
    progress = soak.check_transcript(plan, journal, records(path / "client.jsonl"), queue)
    timing = read(path / "timing.json")
    if (len(timing["switch_seconds"]) != len(plan["events"])
            or any(not 0 < t <= 30 for t in timing["switch_seconds"])
            or not 0 < timing["max_echo_gap_seconds"] <= 5):
        raise ValueError("endurance timing failure")
    return dict(wire=wire, cookies=cookies, timing=timing, **chunks, **progress)


def report(out: Path, trace: str | Path = "ilnp-trace") -> list[Json]:
    document = out / "plan.md"
    if not document.exists():
        document = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
    rows = plan_rows(document.read_text(), ("| SOAK-001 ", "| SOAK-002/", "| SOAK-003 "), 34)
    kernel = read(out / "endurance/result.json")["kernel"]
    seen: set[str] = set()
    for seed in [None, *range(32)]:
        path = out / "endurance" if seed is None else out / "seeded" / f"seed-{seed:02}"
        key = soak.LONG if seed is None else f"{soak.SEEDED}/seed-{seed:02}"
        plan = read(path / "scenario.json")
        if plan["case"] != key.split("/")[0] or plan["seed"] != (seed or 0) or rows[key]["layers"] != ["KVM"]:
            raise ValueError(f"wrong schedule for {key}")
        observed = replay(path, trace, kernel)
        markers = {e["Marker"] for e in read(path / "expectations.json") if "Marker" in e}
        if seen.intersection(markers):
            raise ValueError(f"reused marker in {key}")
        seen.update(markers)
        rows[key].update(observed=observed, verdict="pass")
    run = result(out / "cycles", "cycles")
    observed = cycles.report(out / "cycles")
    if (rows["SOAK-003"]["layers"] != ["Namespace"] or run["kernel"] != kernel
            or run["id"] != "SOAK-003" or observed != run["observed"]):
        raise ValueError("cycle replay differs")
    rows["SOAK-003"].update(observed=observed, verdict="pass")
    return list(rows.values())


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("out", type=Path)
    action = parser.add_mutually_exclusive_group()
    action.add_argument("--run", action="store_true")
    action.add_argument("--package", action="store_true")
    action.add_argument("--verify", action="store_true")
    args = parser.parse_args()
    root = args.out.resolve()
    trace = root / "ilnp-trace" if args.run or args.package or args.verify else "ilnp-trace"
    if args.run:
        run(root)
    if args.run or args.package or args.verify:
        check_campaign(root)
    if args.verify:
        if manifest(root) != (root / "SHA256SUMS").read_text():
            raise ValueError("incomplete or changed soak manifest")
        subprocess.run(["sha256sum", "--check", "--quiet", "kernel.sha256"], cwd=root, check=True)
        if report(root, trace) != read(root / "variants.json"):
            raise ValueError("saved soak report differs from replay")
        print("Verified all 34 soak variants")
    elif (root / "scenario.json").exists():
        print(json.dumps(replay(root, trace)))
    else:
        (root / "variants.json").write_text(json.dumps(report(root, trace), indent=2) + "\n")
        if args.run or args.package:
            (root / "SHA256SUMS").write_text(manifest(root))
