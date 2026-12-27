"""Read-only replay of the release suites and their P0/P1 plan coverage."""
import hashlib
import json
import subprocess
import sys
from collections import Counter
from pathlib import Path

import contract
import controls_report
import delivery_report
import locators
import path_report
import sessions
import tcp_report
import unit_report
import wire
from sessions import read, result
from wire import Json

SUITES = {"unit": 170, "wire": 51, "contract": 31, "locators": 73, "sessions": 22,
          "tcp": 36, "paths": 16, "delivery": 20, "controls": 5}


def required(plan: str) -> tuple[dict[str, Json], dict[str, str]]:
    priorities: dict[str, str] = {}
    selected = []
    for line in plan.splitlines():
        cells = line.split("|")
        if len(cells) == 11 and cells[-3].strip() in ("P0", "P1"):
            priorities[cells[1].strip()] = cells[-3].strip()
            selected.append(line)
    rows = wire.plan_rows("\n".join(selected), "| ", 286)
    if Counter(priorities.values()) != {"P0": 185, "P1": 101}:
        raise ValueError("wrong P0/P1 split")
    return rows, priorities


def reconcile(plan: str, suites: dict[str, list[Json]]) -> list[Json]:
    rows, priorities = required(plan)
    if suites.keys() != SUITES.keys():
        raise ValueError("missing or extra suite")
    # Unit observations overlap several live reports. Count each ID once
    # and retain the source of every layer, including the two pending ones.
    units: dict[str, Json] = {}
    cases: dict[str, str] = {}
    for name, count in SUITES.items():
        if len(suites[name]) != count:
            raise ValueError(f"expected {count} {name} rows")
        for row in suites[name]:
            case = row["id"]
            if case not in rows or any(row[k] != v for k, v in rows[case].items()) or not row["observed"]:
                raise ValueError(f"wrong plan or empty evidence for {case}")
            if name == "unit":
                layers = set(row["layers"]) & {"Go", "KUnit"}
                if (not layers or row["observed"].keys() != layers or case in units
                        or row["pending"] != [k for k in row["layers"] if k not in layers]):
                    raise ValueError(f"wrong unit layers for {case}")
                units[case] = row["observed"]
            else:
                if case in cases or row["verdict"] != "pass":
                    raise ValueError(f"duplicate or failed result for {case}")
                cases[case] = name

    variants = []
    for case, row in rows.items():
        sources: dict[str, str] = {}
        for layer in row["layers"]:
            if layer in ("Go", "KUnit"):
                if layer not in units.get(case, {}):
                    raise ValueError(f"missing {layer} for {case}")
                sources[layer] = "unit"
            elif case in cases:
                sources[layer] = cases[case]
            else:
                raise ValueError(f"missing {layer} for {case}")
        variants.append(dict(row, priority=priorities[case], sources=sources, verdict="pass"))
    return variants


def digest(path: Path) -> str:
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def builds(out: Path) -> dict[str, Json]:
    reference = out / "contract"
    subprocess.run(["sha256sum", "--check", "--quiet", "SHA256SUMS"], cwd=reference / "series", check=True)
    kernels = {k: v + "/bzImage" for k, v in read(reference / "build.json")["kernels"].items()}
    kernels["kunit"] = (out / "wire/kernel.sha256").read_text().split()[1]
    images = {k: digest(Path(v)) for k, v in kernels.items()}
    if len(set(images.values())) != 4:
        raise ValueError("expected four distinct kernel images")
    configs = {k: digest(reference / f"{k}.config") for k in ("enabled", "disabled", "stock")}
    configs["kunit"] = digest(out / "wire/kernel.config")
    for name in sorted(SUITES.keys() - {"controls"}):
        path = out / name
        if (path / "plan.md").read_bytes() != (out / "plan.md").read_bytes():
            raise ValueError(f"plan differs in {name}")
        if name == "contract":
            names = ["disabled", "enabled", "stock"]
        else:
            for file in ("SHA256SUMS", "commits"):
                if (path / file).read_bytes() != (reference / "series" / file).read_bytes():
                    raise ValueError(f"patches differ in {name}")
            names = (["enabled", "kunit"] if name == "tcp" else
                     ["enabled"] if name in ("paths", "delivery") else ["kunit"])
        single = names == ["kunit"]
        manifest = path / ("kernel.sha256" if single else "kernels.sha256")
        if manifest.read_text().splitlines() != [f"{images[k]}  {kernels[k]}" for k in names]:
            raise ValueError(f"kernel mismatch in {name}")
        for k in names:
            if digest(path / ("kernel.config" if single else f"{k}.config")) != configs[k]:
                raise ValueError(f"config mismatch in {name}")
    return {k: dict(image=v, sha256=images[k], config_sha256=configs[k]) for k, v in kernels.items()}


def replay_suites(out: Path, plan: str) -> tuple[dict[str, list[Json]], dict[str, Json]]:
    path = out / "wire"
    with (path / "go.jsonl").open() as events:
        identity = list(wire.reconcile(wire.plan_rows(plan), map(json.loads, events),
                                       read(path / "handover/result.json")))
    path = out / "locators"
    locator = wire.plan_rows(plan, ("| LOC-", "| LU-", "| TIME-"), 73)
    reports = dict(unit=unit_report.report(out / "unit"), wire=identity,
                   locators=list(locators.reconcile(locator, path / "handover", path / "timeout")),
                   contract=contract.report(out / "contract"), sessions=sessions.report(out / "sessions"),
                   tcp=tcp_report.report(out / "tcp"), paths=path_report.report(out / "paths"),
                   delivery=delivery_report.report(out / "delivery"))
    files: dict[str, Json] = {}
    suites: dict[str, list[Json]] = {}
    for name, data in reports.items():
        filename = name + ".json" if isinstance(data, dict) else "variants.json"
        path = out / name / filename
        saved = read(path)
        if json.loads(json.dumps(data)) != saved:
            raise ValueError(f"replay differs from {path}")
        files[name] = dict(path=str(path.relative_to(out)), sha256=digest(path))
        suites[name] = saved["variants"] if isinstance(saved, dict) else saved
    suites["controls"] = controls_report.report(out)
    return suites, files


def runs(out: Path, builds: dict[str, Json]) -> dict[str, Json]:
    # Count physical labs once. The unit, locator and session packages
    # link to the same wire handover. rglob skips these directory links.
    names = {v["image"]: k for k, v in builds.items()}
    evidence: dict[str, Json] = {}
    for suite in ("contract", "wire", "locators", "sessions", "tcp", "paths", "delivery",
                  "go-ilnpnet", "go-ordinary"):
        for file in sorted((out / suite).rglob("result.json")):
            path = file.parent
            saved = read(file)
            data = result(path, saved["mode"], saved["nonce_size"])
            kernel = names[data["kernel"]]
            # The path, queued delivery and T10 reports already rerun
            # ilnp-trace. Recheck the other closed captures here too.
            if "wire" in data and suite not in ("paths", "delivery", "go-ilnpnet", "go-ordinary"):
                trace = json.loads(subprocess.check_output([
                    "ilnp-trace", "-dir", path, "-nonce", data["nonce_size"],
                    "-initial-link", str(data.get("initial_link", 0))], timeout=15))
                if trace != data["wire"] or trace != read(path / "verification.json"):
                    raise ValueError(f"trace differs in {path}")
            times = [t for log in path.glob("*.jsonl") if log.stem in ("client", "server", "router")
                     for t, _, _ in contract.records(log)]
            evidence[str(file.relative_to(out))] = dict(sha256=digest(file), kernel=kernel,
                                                       transcript_seconds=max(times)-min(times))
    if len(evidence) != 78:
        raise ValueError(f"expected 78 guest runs, got {len(evidence)}")
    return evidence


def report(out: Path) -> Json:
    plan = (out / "plan.md").read_text()
    images = builds(out)
    suites, files = replay_suites(out, plan)
    variants = reconcile(plan, suites)
    return dict(plan_sha256=digest(out / "plan.md"), patches_sha256=digest(out / "contract/series/SHA256SUMS"),
                kernels=images, reports=files, runs=runs(out, images), controls=suites["controls"],
                totals=dict(Counter(row["priority"] for row in variants)), variants=variants)


if __name__ == "__main__":
    print(json.dumps(report(Path(sys.argv[1])), indent=2, sort_keys=True))
