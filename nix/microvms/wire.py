"""Reconcile T02 plan rows against Go, both KUnit logs and the live C run."""
import json
import sys
from collections.abc import Iterable, Iterator
from pathlib import Path
from typing import Any

type Json = dict[str, Any]


def plan_rows(plan: str, prefixes: str | tuple[str, ...] = ("| WIRE-", "| NID-"), count: int = 51) -> dict[str, Json]:
    rows: dict[str, Json] = {}
    for line in plan.splitlines():
        if not line.startswith(prefixes):
            continue
        case, category, description, initial, inputs, expected, final, _, layers = (
            cell.strip() for cell in line.strip("|").split("|"))
        if case in rows:
            raise ValueError(f"duplicate plan row {case}")
        rows[case] = dict(id=case, category=category, description=description, initial=initial,
                          inputs=inputs, expected=expected, final=final, layers=layers.split(", "))
    if len(rows) != count:
        raise ValueError(f"expected {count} variants, got {len(rows)}")
    return rows


def reconcile(rows: dict[str, Json], events: Iterable[Json], result: Json) -> Iterator[Json]:
    go: dict[str, str] = {}
    for event in events:
        name = event.get("Test", "")
        case = name.partition("/")[2]
        if not case.startswith(("WIRE-", "NID-")) or event["Action"] not in ("skip", "fail", "pass"):
            continue
        if event["Action"] != "pass" or case in go:
            raise ValueError(f"unexpected or duplicate Go result: {event}")
        go[case] = event["Package"] + "/" + name

    if not result["pass"] or result["mode"] != "c-handover" or result["nonce_size"] != "12":
        raise ValueError("missing successful C handover with 12-byte nonces")
    wire = result["wire"]
    if (wire["Flows"], wire["Markers"], wire["Exchanges"]) != (1, 21, 2):
        raise ValueError(f"unexpected C handover result: {wire}")

    observed: dict[str, Json] = {"Go": go, "KVM": {"NID-003": wire}}
    for role in ("client", "server"):
        passed = result["kunit"]["passed"][role]
        observed["KUnit/" + role] = {case: "ok" for case in passed if case.startswith(("WIRE-", "NID-"))}
    for name, evidence in observed.items():
        layer = name.partition("/")[0]
        required = {case for case, row in rows.items() if layer in row["layers"]}
        if required != evidence.keys():
            raise ValueError(f"{name} missing {required - evidence.keys()}, extra {evidence.keys() - required}")

    for case, row in rows.items():
        actual = {name: evidence[case] for name, evidence in observed.items() if case in evidence}
        if set(row["layers"]) != {name.partition("/")[0] for name in actual}:
            raise ValueError(f"{case} has unverified layers")
        yield dict(row, observed=actual, verdict="pass")


if __name__ == "__main__":
    out = Path(sys.argv[1])
    rows = plan_rows((out / "plan.md").read_text())
    result = json.loads((out / "handover/result.json").read_text())
    with (out / "go.jsonl").open() as log:
        report = list(reconcile(rows, map(json.loads, log), result))
    (out / "variants.json").write_text(json.dumps(report, indent=2) + "\n")
