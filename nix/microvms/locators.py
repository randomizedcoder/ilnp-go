"""Reconcile T04 with the successful move and the independent timeout run."""
import json
import sys
from collections.abc import Iterator
from pathlib import Path
from typing import Any

from wire import Json, plan_rows


def read(path: Path) -> Any:
    return json.loads(path.read_text())


def check_run(path: Path, mode: str, nonce: str, required: set[str]) -> tuple[str, Json]:
    result = read(path / "result.json")
    if not result["pass"] or (result["mode"], result["nonce_size"]) != (mode, nonce):
        raise ValueError(f"missing successful {mode} with {nonce}-byte nonces")
    for role in ("client", "server"):
        ids = [case for case in result["kunit"]["passed"][role]
               if case.startswith(("LOC-", "LU-", "TIME-"))]
        if set(ids) != required or len(ids) != len(required):
            raise ValueError(f"{mode}/{role} missing {required - set(ids)}, "
                             f"extra {set(ids) - required} or duplicate KUnit results")

    wire = result["wire"]
    move = mode == "c-handover"
    expected = (1, 21, 2) if move else (1, 20, 0)
    if (wire["Flows"], wire["Markers"], wire["Exchanges"]) != expected:
        raise ValueError(f"unexpected {mode} trace {wire}")
    steps = [(0, 10), (1, 12), (1, 23)] if move else [(0, 10), (0, 20)]
    queries = [json.loads(line) for line in (path / "queries.jsonl").read_text().splitlines()]
    if [(q["role"], q["link"], q["barrier"]) for q in queries] != [
            (role, link, barrier) for link, barrier in steps for role in ("client", "server")]:
        raise ValueError(f"unexpected {mode} query sequence")
    log = (path / "client.log").read_text(errors="replace")
    commits = [line.split("ILNP committed ", 1)[1] for line in log.splitlines() if "ILNP committed " in line]
    expected_commits = [f"local=2001:db8:10:1:14:4fff:ff20:ee65 advertised={n} pending=0"
                        for n in (2, 1)] if move else []
    if commits != expected_commits:
        raise ValueError(f"unexpected {mode} publications {commits}")
    if log.count("ILNP locator update timed out") != int(not move):
        raise ValueError(f"unexpected {mode} timeout count")
    evidence: Json = dict(wire=wire, publications=commits, queries=steps)
    if not move:
        counts = read(path / "timeout.json")
        if (counts["Updates"], counts["Acks"], counts["Packets"]) != (5, 0, wire["Packets"]):
            raise ValueError(f"unexpected retry counts {counts}")
        evidence.update(updates=counts["Updates"], acks=counts["Acks"])
    return result["kernel"], evidence


def reconcile(rows: dict[str, Json], handover: Path, timeout: Path) -> Iterator[Json]:
    required = {case for case, row in rows.items() if row["layers"] == ["KUnit"]}
    if len(required) != 71 or rows.keys() - required != {"LU-001", "LU-005"}:
        raise ValueError("expected 71 KUnit cases and two live scenarios")
    kernel, moved = check_run(handover, "c-handover", "12", required)
    other, expired = check_run(timeout, "c-timeout", "4", required)
    if kernel != other:
        raise ValueError("different endpoint kernels")
    observations = {"LU-001": moved, "LU-005": expired}
    for case, row in rows.items():
        observed: Json
        if case in observations:
            if row["layers"] != ["KVM"]:
                raise ValueError(f"unexpected layers for {case}")
            observed = {"KVM": observations[case]}
        else:
            observed = {f"{mode}/{role}": "ok" for mode in ("handover", "timeout")
                        for role in ("client", "server")}
        yield dict(row, observed=observed, verdict="pass")


if __name__ == "__main__":
    out = Path(sys.argv[1])
    rows = plan_rows((out / "plan.md").read_text(), ("| LOC-", "| LU-", "| TIME-"), 73)
    report = list(reconcile(rows, out / "handover", out / "timeout"))
    (out / "variants.json").write_text(json.dumps(report, indent=2) + "\n")
