"""Reconcile only the Go and KUnit layers of the testing plan."""
import json
import sys
from collections.abc import Iterable
from pathlib import Path

import runner
from sessions import result
from wire import Json, plan_rows

MODULE = "github.com/randomizedcoder/ilnp-go"
PACKAGES = {"NID-004": MODULE, "NID-001": MODULE + "/ilnpv6", "WIRE": MODULE + "/ilnpv6",
            "GO": MODULE + "/ilnpnet", "TRACE": MODULE + "/internal/ilnpwire"}


def rows(plan: str) -> dict[str, Json]:
    # Two rows also need live observations. Keep their original layers so
    # a unit-layer pass cannot be counted as a full variant pass.
    selected = [line for line in plan.splitlines() if line.startswith("| ") and
                {"Go", "KUnit"}.intersection(line.strip("|").split("|")[-1].strip().split(", "))]
    return plan_rows("\n".join(selected), "| ", 170)


def go_results(required: set[str], events: Iterable[Json]) -> dict[str, Json]:
    passed: dict[str, Json] = {}
    for event in events:
        name = event.get("Test", "")
        case = name.partition("/")[2]
        if not case.startswith(("TRACE-", "GO-", "NID-", "WIRE-")) or event["Action"] not in ("skip", "pass", "fail"):
            continue
        group = case.partition("/")[0] if case.startswith("NID-") else case.partition("-")[0]
        if (case not in required or event["Action"] != "pass" or case in passed
                or event["Package"] != PACKAGES.get(group)):
            raise ValueError(f"unexpected Go result for {case}")
        passed[case] = dict(package=event["Package"], test=name, seconds=event["Elapsed"])
    if required != passed.keys():
        raise ValueError(f"missing Go results for {sorted(required - passed.keys())}")
    return passed


def reconcile(plan: str, events: Iterable[Json], passed: dict[str, list[str]]) -> Json:
    selected = rows(plan)
    go = go_results({case for case, row in selected.items() if "Go" in row["layers"]}, events)
    if len(go) != 77:
        raise ValueError("expected 77 Go cases")
    names = {case: "ilnp_test_isolation" if case == "NETNS-001" else case
             for case, row in selected.items() if "KUnit" in row["layers"]}
    expected = (set(runner.KUNIT_CASES) - set(runner.KUNIT_BASE)) | {"ilnp_test_isolation"}
    if (set(names.values()) != expected
            or passed != {role: list(runner.KUNIT_CASES) for role in ("client", "server")}):
        raise ValueError("KUnit plan or endpoint results differ")
    for case, row in selected.items():
        observed: Json = {}
        if case in go:
            observed["Go"] = go[case]
        if case in names:
            observed["KUnit"] = {role: names[case] for role in passed}
        row.update(observed=observed, pending=[layer for layer in row["layers"] if layer not in observed])
    remaining = {case: row["pending"] for case, row in selected.items() if row["pending"]}
    if remaining != {"NID-003": ["KVM"], "NETNS-001": ["Namespace"]}:
        raise ValueError("unexpected live layers in unit plan")
    return dict(kunit=passed, variants=list(selected.values()))


def report(out: Path) -> Json:
    kernel = (out / "kernel.sha256").read_text().split()[1]
    path = out / "handover"
    run = result(path, "c-handover", "12")
    passed = {role: runner.check_kunit((path / f"{role}.log").read_text(errors="replace"))
              for role in ("client", "server")}
    if run["kernel"] != kernel or run["kunit"] != dict(
            version=runner.KUNIT_VERSION, required=list(runner.KUNIT_CASES), passed=passed):
        raise ValueError("kernel or KUnit evidence differs from boot logs")
    with (out / "go.jsonl").open() as events:
        return reconcile((out / "plan.md").read_text(), map(json.loads, events), passed)


if __name__ == "__main__":
    print(json.dumps(report(Path(sys.argv[1])), indent=2))
