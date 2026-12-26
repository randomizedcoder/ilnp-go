"""SOAK-003. One fresh namespace pair per request in a single boot."""
import json
import re
import secrets
from pathlib import Path

COUNT = 100
BUDGET = 1800
REQUEST = 90


def check(index, args, row, boot, seen, markers):
    size = 4 if index % 2 else 12
    marker = row["echo"]
    if (args != ["cycle", index, size, marker] or row["size"] != size
            or not re.fullmatch("[0-9a-f]{32}", marker) or marker in markers):
        raise ValueError(f"wrong cycle, nonce or echo at {index}")
    if not boot or row["boot"] != boot:
        raise ValueError(f"guest changed at {index}")
    ids = row["namespaces"]
    if (len(ids) != 2 or any(type(n) is not int or n <= 0 for n in ids)
            or ids[0] == ids[1] or seen.intersection(ids)):
        raise ValueError(f"expected two fresh namespaces at {index}")
    if row["close"] != "ordered EOFs" or row["residual"] != [] or row["children"] != []:
        raise ValueError(f"incomplete teardown at {index}")
    seen.update(ids)
    markers.add(marker)


def replay(entries):
    if len(entries) != COUNT + 1 or entries[0][1:] != [[], {"ok": "client"}]:
        raise ValueError("expected one guest and 100 cycles")
    started = previous = entries[0][0]
    boot = entries[1][2]["ok"]["boot"]
    seen, markers = set(), set()
    for index, (end, args, reply) in enumerate(entries[1:], 1):
        if not 0 < end - previous <= REQUEST or end - started > BUDGET:
            raise ValueError(f"cycle {index} exceeded time budget")
        check(index, args, reply["ok"], boot, seen, markers)
        previous = end
    return dict(boot=boot, cycles=COUNT, namespaces=len(seen), echoes=len(markers), seconds=previous-started)


def run(client, progress):
    boot = None
    seen, markers = set(), set()
    for index in range(1, COUNT + 1):
        args = ["cycle", index, 4 if index % 2 else 12, secrets.token_hex(16)]
        progress(f"SOAK-003 cycle {index}")
        row = client.call(*args)
        if index == 1:
            boot = row["boot"]
        check(index, args, row, boot, seen, markers)
        print(f"SOAK-003 {index}/{COUNT} nonce={args[2]} echo verified, cleanup complete", flush=True)


def report(path):
    return replay([json.loads(line) for line in (path / "client.jsonl").read_text().splitlines()])


if __name__ == "__main__":
    import sys
    from sessions import result

    directory = Path(sys.argv[1])
    saved = result(directory, "cycles")
    observed = report(directory)
    if saved["id"] != "SOAK-003" or observed != saved["observed"]:
        raise ValueError("SOAK-003 replay differs from saved result")
    print(json.dumps(observed))
