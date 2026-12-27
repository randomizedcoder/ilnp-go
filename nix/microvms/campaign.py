"""Collect one fresh set of T13 build results from a fixed flake snapshot."""
import argparse
import json
import os
import subprocess
import uuid
from pathlib import Path

# Physical result files per target. Unit shares the wire handover, and
# extended links to the unit and contract outputs from this same attempt.
TARGETS = {
    "test-ilnp-unit": 1,
    "test-ilnp-contract": 5,
    "test-ilnp-extended": 78,
    "test-ilnp-debug": 16,
    "test-ilnp-soak": 34,
    "test-handover-kvm": 7,
}


def check_results(root: Path, count: int, run_id: str) -> None:
    # Several suites link to the same evidence. Check each physical file once.
    files = {p.resolve() for p in root.rglob("result.json", recurse_symlinks=True)}
    if len(files) != count:
        raise ValueError(f"{root.name}: expected {count} results, found {len(files)}")
    for path in sorted(files):
        if json.loads(path.read_text()).get("run_id") != run_id:
            raise ValueError(f"wrong or missing run ID in {path}")


def run(source: Path, out: Path) -> None:
    out.mkdir()
    run_id = str(uuid.uuid4())
    print(f"Run {run_id} in {out}", flush=True)
    with (out / "campaign.jsonl").open("x") as journal:
        for target, count in TARGETS.items():
            root = out / target
            log = out / f"{target}.log"
            command = ["nix", "build", "--impure", f"path:{source}#{target}",
                       "--out-link", str(root), "--max-jobs", "1", "--keep-failed", "-L"]
            entry = dict(run_id=run_id, target=target, command=command)
            print(f"Building {target}, see {log}", flush=True)
            print(json.dumps(dict(entry, status="started")), file=journal, flush=True)
            try:
                with log.open("x") as stream:
                    subprocess.run(command, env=dict(os.environ, ILNP_RUN_ID=run_id),
                                   stdout=stream, stderr=subprocess.STDOUT, check=True)
                check_results(root, count, run_id)
            except (Exception, KeyboardInterrupt) as error:
                print(json.dumps(dict(entry, status="failed", error=str(error))), file=journal, flush=True)
                raise
            print(json.dumps(dict(entry, status="passed", output=str(root.resolve()))), file=journal, flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(prog="test-ilnp-campaign", description=__doc__)
    parser.add_argument("out", type=Path, help="new output directory outside the checkout")
    args = parser.parse_args()
    run(Path(__file__).resolve().parents[2], args.out.absolute())
