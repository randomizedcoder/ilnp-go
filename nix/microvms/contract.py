"""Reconcile T03 against native socket calls and the three live controls."""
import errno
import hashlib
import json
import sys
from collections.abc import Iterator
from pathlib import Path
from typing import Any

from wire import Json, plan_rows


def native_calls(case: str) -> list[str]:
    """Independent expected syscall transcripts for the x86_64 C fixture."""
    def strict(size: int = 4, length: int = 4, error: int = 0) -> str:
        return f"strict {size} {length} {error}"

    def plain(size: int = 0) -> str:
        return f"info 44 0 44 0 {size} 0 :: :: 165"

    def query(capacity: int, local: int, peer: int, client: bool) -> str:
        if capacity < 44:
            return f"info {capacity} {errno.EINVAL}"
        src, dst = (1, 2) if client else (2, 1)
        return (f"info {capacity} 0 44 1 {local} {peer} "
                f"2001:db8:1::{src} 2001:db8:1::{dst} 165")

    group, variant = case.split("/")
    if group == "ABI-003":
        return [strict(int(variant), error=errno.EINVAL), plain(), strict(), plain(4)]
    if group == "ABI-004":
        return [strict(error=errno.EOPNOTSUPP),
                f"info 44 {errno.EOPNOTSUPP}" if variant == "UDP" else plain()]
    if group == "ABI-009":
        return [plain()] if variant == "fresh" else [strict(), plain(4)]
    if group == "ABI-011":
        length = int(variant)
        return [strict(length=length, error=0 if length == 4 else errno.EINVAL),
                plain(4 if length == 4 else 0)]
    repeat = strict(error=errno.EALREADY)
    if case == "ABI-005/unconnected":
        return [strict(), repeat, plain(4)]
    if case not in ("ABI-001/4", "ABI-002/12", "ABI-005/listening", "ABI-005/connected") and group != "ABI-008":
        raise ValueError(f"unknown native case {case}")
    client = 12 if group == "ABI-002" else 4
    server = 12 if group == "ABI-008" else client
    calls = [strict(client), strict(server)]
    if group == "ABI-005":
        calls.append(repeat)
    for local, peer, is_client in ((client, server, True), (server, client, False)):
        if group == "ABI-008":
            calls.append(query(int(variant), local, peer, is_client))
        calls.append(query(44, local, peer, is_client))
    return calls


def records(path: Path) -> list[Any]:
    return [json.loads(line) for line in path.read_text().splitlines()]


def refusal(path: Path, disabled: bool) -> Json:
    """Check that the same ordinary service echoed fresh markers around the refusal."""
    port = 9001 if disabled else 9002
    operation = "disabled" if disabled else "reject-plain"
    expected = "ENOPROTOOPT" if disabled else "rejected"
    events = []
    for _, args, reply in records(path / "client.jsonl"):
        if args[:2] == ["echo", port]:
            if reply["ok"] != args[2]:
                raise ValueError(f"{path.name} ordinary echo mismatch")
            events.append(args[2])
        elif args[:1] == [operation]:
            events.append(reply["ok"])
    if len(events) != 3 or events[1] != expected or events[0] == events[2]:
        raise ValueError(f"{path.name} missing control or refusal: {events}")
    observed: Json = {"client": expected, "port": port, "echoes": [events[0], events[2]]}
    if disabled:
        server = [reply["ok"] for _, args, reply in records(path / "server.jsonl") if args == ["disabled"]]
        if server != [expected]:
            raise ValueError(f"disabled server: {server}")
        observed["server"] = server[0]
    return observed


def migration(wire: Json, queries: list[Json], nonce: str = "12", blocked: bool = False) -> Json:
    if (wire["Flows"], wire["Markers"], wire["Exchanges"]) != (1, 31 if blocked else 21, 2):
        raise ValueError(f"unexpected C handover counts: {wire}")
    cookies: dict[str, str] = {}
    expected: list[Json] = []
    steps = ((10, 0), (20, 0), (22, 1), (33, 1)) if blocked else ((10, 0), (12, 1), (23, 1))
    for barrier, link in steps:
        mobile = f"2001:db8:10:{link}:14:4fff:ff20:ee65"
        fixed = "2001:db8:1140:1000:14:4fff:ff20:ee64"
        for role, src, dst in (("client", mobile, fixed), ("server", fixed, mobile)):
            if len(queries) <= len(expected):
                raise ValueError("incomplete C migration queries")
            sockets = queries[len(expected)]["sockets"]
            if len(sockets) != 1 or int(next(iter(sockets))) <= 0:
                raise ValueError(f"unexpected {role} sockets {sockets}")
            cookie = cookies.setdefault(role, next(iter(sockets)))
            expected.append(dict(barrier=barrier, link=link, role=role, sockets={cookie: [nonce, src, dst]}))
    if queries != expected:
        raise ValueError(f"unexpected C migration queries: {queries}")
    return {"C": queries, "KVM": wire}


def reconcile(rows: dict[str, Json], native: dict[str, list[str]], live: dict[str, Json]) -> Iterator[Json]:
    required = {case for case, row in rows.items() if row["layers"] == ["C"]}
    if required != native.keys():
        raise ValueError(f"native missing {required - native.keys()}, extra {native.keys() - required}")
    for case, row in rows.items():
        if case in native:
            expected = native_calls(case)
            if expected != native[case]:
                raise ValueError(f"{case} expected {expected}, got {native[case]}")
            observed = {"C": native[case]}
        else:
            observed = live[case]
        if set(row["layers"]) != observed.keys():
            raise ValueError(f"{case} missing layer evidence")
        yield dict(row, observed=observed, verdict="pass")


def report(out: Path) -> list[Json]:
    rows = plan_rows((out / "plan.md").read_text(), "| ABI-", 31)
    kernels = json.loads((out / "build.json").read_text())["kernels"]
    results: dict[str, Json] = {}
    for mode in ("ipv6", "disabled", "abi", "strict-errors", "c-handover"):
        result = json.loads((out / mode / "result.json").read_text())
        kernel = {"ipv6": "stock", "disabled": "disabled"}.get(mode, "enabled")
        nonce = "12" if mode in ("strict-errors", "c-handover") else None
        if (result["pass"] is not True or result["verdict"] != "pass" or result["mode"] != mode
                or result["nonce_size"] != nonce or result["kernel"] != kernels[kernel] + "/bzImage"):
            raise ValueError(f"wrong kernel, mode or verdict for {mode}")
        for name, digest in result["artifacts"].items():
            with (out / mode / name).open("rb") as f:
                if hashlib.file_digest(f, "sha256").hexdigest() != digest:
                    raise ValueError(f"hash mismatch: {mode}/{name}")
        results[mode] = result
    live = {
        "ABI-006": {"KVM": refusal(out / "disabled", True)},
        "ABI-007": migration(results["c-handover"]["wire"], records(out / "c-handover/queries.jsonl")),
        "ABI-010": {"KVM": refusal(out / "strict-errors", False)},
    }
    return list(reconcile(rows, results["abi"]["cases"], live))


if __name__ == "__main__":
    root = Path(sys.argv[1])
    (root / "variants.json").write_text(json.dumps(report(root), indent=2) + "\n")
