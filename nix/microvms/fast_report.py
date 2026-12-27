"""Replay a development subset with the same assertions as the full suites."""
import hashlib
import json
import subprocess
import sys
from pathlib import Path

import delivery_report
import path_report
import runner
import tcp_report
from contract import records
from wire import Json

CASES = (
    ("paths", "MOVE-001-c-12"),
    ("paths", "MOVE-001-go-4"),
    ("recovery", "MOVE-008-go-4"),
    ("conditions", "MOVE-010-go-12"),
    ("shared", "MULTI-001-go-12"),
)


def report(root: Path, trace: str | Path = "ilnp-trace") -> dict[str, Json]:
    images = []
    for line in (root / "kernels.sha256").read_text().splitlines():
        digest, image = line.split()
        with open(image, "rb") as stream:
            if hashlib.file_digest(stream, "sha256").hexdigest() != digest:
                raise ValueError("kernel image mismatch")
        images.append(image)
    enabled, kunit = images
    if enabled == kunit:
        raise ValueError("expected distinct enabled and KUnit kernels")
    runs: dict[str, Json] = {}
    for group, name in CASES:
        path = root / group / name
        plan = runner.variant(name)
        if group == "shared":
            observed = tcp_report.stream_run(path, kunit, plan["case"], plan["nonce_bytes"])
            wire = json.loads(subprocess.check_output(
                [trace, "-dir", path, "-nonce", str(plan["nonce_bytes"])], timeout=15))
            if wire != observed["wire"]:
                raise ValueError("shared trace mismatch")
            observed["timing"] = path_report.check_timing(path, plan["expect"]["moves"])
        elif group == "paths":
            observed = path_report.replay(path, enabled, plan, trace)
        else:
            observed = delivery_report.check_delivery(path, enabled, plan, trace)
        client = records(path / "client.jsonl")
        runs[name] = dict(observed=observed, client_seconds=client[-1][0] - client[0][0])
    return runs


if __name__ == "__main__":
    print(json.dumps(report(Path(sys.argv[1])), sort_keys=True, indent=2))
