"""Measure one uninterrupted live campaign separately from offline replay."""
import json
import subprocess
import sys
import time
from pathlib import Path

MODES = ("endurance", "seeded", "cycles")
BUDGET = 4 * 3600


def run(out: Path) -> None:
    times = [time.monotonic()]
    (out / "timing.json").write_text(json.dumps(times) + "\n")
    for mode in MODES:
        subprocess.run(["test-handover-vm", "--mode", mode, "--artifacts", out / mode], check=True)
        times.append(time.monotonic())
        (out / "timing.json").write_text(json.dumps(times) + "\n")


if __name__ == "__main__":
    run(Path(sys.argv[1]))
