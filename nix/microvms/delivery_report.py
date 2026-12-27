"""Recheck T09 queued delivery and locator recovery."""
import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

import conditions
import delivery
import recovery
from path_report import replay
from runner import path_schedule, probes
from sessions import read
from wire import Json, plan_rows


def missing_drop(path: Path, trace: str | Path, nonce: int, events: list[Json]) -> None:
    # Change one input in a copy. Require the schedule failure specifically,
    # so a missing executable, capture or unrelated error cannot pass.
    with tempfile.TemporaryDirectory() as tmp:
        copy = Path(tmp)
        for filename in ("scenario.json", "expectations.json", "r0.pcap", "r1.pcap",
                         "r2.pcap", "r3.pcap", "rs.pcap", "s0.pcap"):
            shutil.copyfile(path / filename, copy / filename)
        (copy / "queue.json").write_text(json.dumps(events[:-1]))
        check = subprocess.run([trace, "-delivery", "-dir", copy, "-nonce", str(nonce)],
                               capture_output=True, text=True, timeout=5)
        if check.returncode == 0 or "incomplete queue schedule" not in check.stderr:
            raise ValueError(f"unexpected replay with missing drop: {check}")


def check_delivery(path: Path, kernel: str, schedule: Json, trace: str | Path) -> Json:
    case, nonce = schedule["case"], schedule["nonce_bytes"]
    observed = replay(path, kernel, schedule, trace)
    if case == conditions.READY:
        return observed
    delivered = json.loads(subprocess.check_output(
        [trace, "-delivery", "-dir", path, "-nonce", str(nonce)], timeout=5))
    expected = observed["wire"].copy()
    if case == delivery.CALIBRATE:
        expected["Packets"] -= 1
    if delivered != expected or delivered != read(path / "result.json")["delivery"]:
        raise ValueError(f"delivery mismatch in {path}")
    events = read(path / "queue.json")
    observed["delivery"] = delivered
    if case in recovery.CASES:
        observed.update(held_replies=sum(e["Action"] == "hold" for e in events),
                        dropped_replies=sum(e["Action"] == "drop" for e in events))
    elif case not in conditions.QUEUED:
        observed["pair_arrival"] = [e["Delivered"] for e in events[:2]]
        if case == delivery.CALIBRATE:
            delay = events[2]
            observed["delay_ns"] = delay["OutputNS"] - delay["InputNS"]
    if case in (delivery.CALIBRATE, recovery.RETRY, recovery.TIMEOUT):
        missing_drop(path, trace, nonce, events)
        observed["missing_drop_rejected"] = True
    return observed


def report(out: Path, trace: str | Path = "ilnp-trace") -> Json:
    kernel = (out / "kernels.sha256").read_text().split()[1]
    modes = {delivery.CALIBRATE: "calibrate", delivery.REORDER: "reorder",
             **dict.fromkeys(recovery.CASES, "recovery"), **dict.fromkeys(conditions.CASES, "conditions")}
    prefixes = tuple(f"| {case.partition('/')[0]}/" for case in modes if case != delivery.CALIBRATE)
    rows = plan_rows((out / "plan.md").read_text(), prefixes, 20)
    calibration: dict[str, Json] = {}
    for case, mode in modes.items():
        for probe in probes(case):
            for nonce in (4, 12):
                key = conditions.key(case, nonce) if case in conditions.CASES else f"{case}/{probe}-{nonce}"
                path = out / mode / key.replace("/", "-")
                schedule = path_schedule(case, probe, nonce, 17)
                observed = check_delivery(path, kernel, schedule, trace)
                if case == delivery.CALIBRATE:
                    calibration[key] = observed
                else:
                    if rows[key]["layers"] != ["KVM"]:
                        raise ValueError(f"wrong layer for {key}")
                    rows[key].update(observed=observed, verdict="pass")
    if any(row.get("verdict") != "pass" for row in rows.values()):
        raise ValueError("missing delivery variant")
    return dict(calibration=calibration, variants=list(rows.values()))


if __name__ == "__main__":
    root = Path(sys.argv[1])
    (root / "delivery.json").write_text(json.dumps(report(root), indent=2) + "\n")
