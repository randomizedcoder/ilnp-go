"""T11 debug builds. Run the existing fixtures serially or replay their closed evidence."""
import argparse
import hashlib
import json
import subprocess
from pathlib import Path

import recovery
import runner
import sessions
import tcp_report
from contract import migration, records
from delivery_report import check_delivery
from path_report import check_timing
from sessions import read, result
from wire import Json, plan_rows

SIZES = (4, 12)
MOVES = (recovery.CANCEL, recovery.RETRY)


def run(root: Path, lab: str) -> None:
    root.mkdir()
    for mode in ("stress", "tcp"):
        subprocess.run([lab, "--mode", mode, "--artifacts", root / mode], check=True)
    for size in SIZES:
        subprocess.run([lab, "--mode", "c-handover", "--nonce", str(size),
                        "--artifacts", root / f"c-{size}"], check=True)
        for case in MOVES:
            schedule = root / f"{case}-{size}.json"
            schedule.write_text(json.dumps(runner.path_schedule(case, "go", size, 17)) + "\n")
            subprocess.run([lab, "--scenario", schedule, "--artifacts", schedule.with_suffix("")], check=True)


def variants(plan: str) -> dict[str, Json]:
    rows = plan_rows(plan, "| SOAK-004/", 16)
    for kind in runner.SANITIZERS:
        for size in SIZES:
            for case in (*MOVES, "ROUTE-003", "TCP-007"):
                key = f"SOAK-004/{kind}-{size}-{case.lower()}"
                layer = "KVM" if case in MOVES else "Namespace"
                if (key not in rows or rows[key]["layers"] != [layer]
                        or rows[key]["initial"] != f"{kind.upper()}, {size} B"):
                    raise ValueError(f"plan mismatch for {key}")
    return rows


def check_config(kind: str, text: str) -> None:
    options = {line.removeprefix("CONFIG_")[:-2] for line in text.splitlines()
               if line.startswith("CONFIG_") and line.endswith("=y")}
    required = {"IPV6_ILNP", "IPV6_ILNP_KUNIT_TEST", "KUNIT", "PROVE_LOCKING", "LOCKDEP",
                "KASAN_GENERIC" if kind == "kasan" else "KCSAN_EARLY_ENABLE"}
    if not required <= options or options & {"KASAN", "KCSAN"} != {kind.upper()}:
        raise ValueError(f"wrong {kind} configuration")


def logs(path: Path, kind: str, kernel: str, data: Json) -> list[str]:
    roles = ("client",) if data["mode"] in ("stress", "tcp") else runner.ROLES
    if data["kernel"] != kernel or data["debug"] != kind or data["first_failed_barrier"] is not None:
        raise ValueError(f"wrong debug build or failed barrier in {path}")
    passed: dict[str, list[str]] = {}
    for role in roles:
        command = read(path / f"{role}.json")
        if role != "router" and command[command.index("-kernel")+1] != kernel:
            raise ValueError(f"wrong {role} boot image")
        transcript = records(path / f"{role}.jsonl")
        _, args, reply = transcript[-1]
        if args != ["kernel-log"] or "".join(reply["ok"]) != (path / f"{role}.kmsg").read_text():
            raise ValueError(f"missing final kernel log in {path}/{role}")
        runner.check_kernel_log((path / f"{role}.log").read_text(errors="replace"), role)
        log = runner.debug_log(reply["ok"], role, kind)
        if role != "router":
            passed[role] = runner.check_kunit(log)
    if data["kunit"] != dict(version=runner.KUNIT_VERSION, required=list(runner.KUNIT_CASES), passed=passed):
        raise ValueError(f"KUnit result differs in {path}")
    return list(passed)


def control(path: Path, size: int, data: Json, trace: str | Path) -> Json:
    wire = json.loads(subprocess.check_output([trace, "-dir", path, "-nonce", str(size)], timeout=10))
    if wire != data["wire"] or wire != data["observed"] or wire != read(path / "verification.json"):
        raise ValueError(f"C handover replay differs in {path}")
    migration(wire, records(path / "queries.jsonl"), str(size))
    if runner.check_c_streams(path, [9002], replay=True) != data["c_streams"]:
        raise ValueError(f"C stream differs in {path}")
    return dict(wire=wire, timing=check_timing(path, 1))


def report(out: Path, trace: str | Path = "ilnp-trace") -> Json:
    rows = variants((out / "plan.md").read_text())
    images = (out / "kernels.sha256").read_text().splitlines()
    if len(images) != 2 or len({line.split()[0] for line in images}) != 2:
        raise ValueError("expected two distinct debug kernels")
    builds: dict[str, Json] = {}
    for kind, line in zip(sorted(runner.SANITIZERS), images, strict=True):
        digest, kernel = line.split()
        with open(kernel, "rb") as f:
            if hashlib.file_digest(f, "sha256").hexdigest() != digest:
                raise ValueError(f"wrong {kind} image hash")
        check_config(kind, (out / f"{kind}.config").read_text())
        root = out / kind
        boots: dict[str, list[str]] = {}

        def checked(name: str, mode: str, size: int | None = None) -> Json:
            path = root / name
            data = result(path, mode, str(size) if size else None)
            boots[name] = logs(path, kind, kernel, data)
            return data

        checked("stress", "stress")
        output, = [reply["ok"] for _, args, reply in records(root / "stress/client.jsonl") if args == ["stress"]]
        events = sessions.stress(output)
        tcp = tcp_report.reconcile(checked("tcp", "tcp"), records(root / "tcp/client.jsonl")[:-1])
        controls: dict[str, Json] = {}
        for size in SIZES:
            prefix = f"SOAK-004/{kind}-{size}-"
            controls[str(size)] = control(root / f"c-{size}", size, checked(f"c-{size}", "c-handover", size), trace)
            route = [line for line in events["ROUTE-003"] if f"nonce={size} " in line]
            reset, = [row for row in tcp["TCP-007"] if row["size"] == size]
            rows[prefix + "route-003"].update(observed=route, verdict="pass")
            rows[prefix + "tcp-007"].update(observed=reset, verdict="pass")
            for case in MOVES:
                name = f"{case}-{size}"
                data = checked(name, "go-handover", size)
                schedule = runner.path_schedule(case, "go", size, 17)
                if data["seed"] != schedule["seed"] or data["observed"] != data["wire"]:
                    raise ValueError(f"inconsistent run summary for {name}")
                observed = check_delivery(root / name, kernel, schedule, trace)
                rows[prefix + case.lower()].update(observed=observed, verdict="pass")
        builds[kind] = dict(kernel=kernel, sha256=digest, kunit_per_boot=len(runner.KUNIT_CASES),
                            boots=boots, stress=events, controls=controls)
    return dict(builds=builds, variants=list(rows.values()))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("out", type=Path)
    parser.add_argument("--run", nargs=2, metavar=("KIND", "RUNNER"))
    args = parser.parse_args()
    if args.run:
        kind, lab = args.run
        if kind not in runner.SANITIZERS:
            parser.error("unknown kernel")
        run(args.out / kind, lab)
    else:
        print(json.dumps(report(args.out), indent=2))
