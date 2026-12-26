"""Offline reconciliation of T11 captures, guest transcripts and schedules."""
import json
import subprocess
import sys
from pathlib import Path

import cycles
import soak
from contract import records
from runner import SERVER, check_schedule, go_cookies, resolve_scenario
from sessions import read, result
from wire import plan_rows


def sockets(path, plan, positions):
    queries = records(path / "queries.jsonl")
    if len(queries) != len(positions) * 2:
        raise ValueError("wrong query count")
    identities = {}
    for i, (barrier, link) in enumerate(positions):
        mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
        for j, (role, src, dst) in enumerate((("client", mobile, SERVER), ("server", SERVER, mobile))):
            row = queries[2*i+j]
            cookies = identities.setdefault(role, set(row["sockets"]))
            expected = {cookie: [str(plan["nonce_bytes"]), src, dst] for cookie in cookies}
            if (len(cookies) != len(plan["ports"]) or any(int(c) <= 0 for c in cookies)
                    or row != dict(role=role, link=link, barrier=barrier, sockets=expected)):
                raise ValueError(f"socket changed at {role} barrier {barrier}")
    return {role: go_cookies(path, role, plan["ports"], identities) for role in identities}


def replay(path, trace="ilnp-trace", kernel=None):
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
    queue = []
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


def report(out, trace="ilnp-trace"):
    document = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
    rows = plan_rows(document.read_text(), ("| SOAK-001 ", "| SOAK-002/", "| SOAK-003 "), 34)
    kernel = read(out / "endurance/result.json")["kernel"]
    seen = set()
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
    root = Path(sys.argv[1])
    if (root / "scenario.json").exists():
        print(json.dumps(replay(root)))
    else:
        (root / "variants.json").write_text(json.dumps(report(root), indent=2) + "\n")
