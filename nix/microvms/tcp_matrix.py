"""Inputs and host assertions for the T06 namespace rows."""
import errno
import hashlib
from collections.abc import Iterator
from typing import Any

type Json = dict[str, Any]

MSS = {4: {1500: 1420, 1280: 1200}, 12: {1500: 1412, 1280: 1192}}


def cases() -> Iterator[Json]:
    # The no-opt-in pair distinguishes a lab-wide stall from an ILNP regression.
    for size in (None, 4, 12):
        for receiver in ("server", "client"):
            yield dict(case="TCP-006", size=size, receiver=receiver)
    for size, limits in MSS.items():
        for n in (0, 1, 63, 64, 65):
            yield dict(case=f"TCP-002/{n}", size=size, length=n)
        for case in ("TCP-003", "TCP-004", "TCP-007"):
            yield dict(case=case, size=size)
        yield dict(case=f"MTU-001/{size}", size=size)
        for mtu, limit in limits.items():
            for n in (limit - 1, limit, limit + 1):
                yield dict(case=f"MTU-002/{size}-{mtu}-{n}", size=size, mtu=mtu, length=n)


def check(inputs: Json, row: Json) -> None:
    case, size = inputs["case"], inputs["size"]
    mtu, length = inputs.get("mtu", 1500), inputs.get("length")
    if (row["case"], row["size"]) != (case, size) or row["residual"] != []:
        raise ValueError(f"{case} wrong case, nonce or cleanup")
    client, server = row["before"]
    a, b = ["2001:db8:1::1", 40000, 0, 0], ["2001:db8:1::2", 9002, 0, 0]
    if (row["before"] != row["after"] or client[1:] != [a, b] or server[1:] != [b, a]
            or min(client[0], server[0]) <= 0 or client[0] == server[0]):
        raise ValueError(f"{case} socket identity changed")
    expected = "ECONNRESET" if case == "TCP-007" else "ordered EOFs"
    if row["close"] != expected:
        raise ValueError(f"{case} expected {expected}")
    if case.startswith("TCP-002/"):
        if row["length"] != length or row["delimiter"] != "ff656e64":
            raise ValueError("wrong record or delimiter")
    elif case == "TCP-003":
        before, after = row["retransmits"]
        if not 0 <= before < after or row["next"] != "next":
            raise ValueError("missing retransmission or recovery")
    elif case == "TCP-004":
        if row["state"] != "TIME_WAIT" or row["bind_errno"] != errno.EADDRINUSE:
            raise ValueError("closed tuple was not retained")
    elif case == "TCP-006":
        data = hashlib.shake_256(b"TCP-006").digest(256 * 1024)
        initial, paused, resumed = row["windows"]
        # Linux doubles the requested socket buffer for bookkeeping.
        if (row["receiver"] != inputs["receiver"] or row["rcvbuf"] != 16384 or row["pause_ns"] < 500_000_000 or row["blocked"] < 2
                or not 0 < row["paused"] < len(data) or not 0 <= paused < initial or resumed <= 0
                or not 0 < row["drain_ns"] <= 8_000_000_000
                or row["received"] != len(data) or row["digest"] != hashlib.sha256(data).hexdigest()
                or row["next"] != "next"):
            raise ValueError("missing backpressure or recovery")
    elif case == "TCP-007":
        if row["offers"] < 2:
            raise ValueError("missing LU retry")
    elif case.startswith("MTU-"):
        target = 1280 if length is None else mtu
        paths = [[dict(mtu=m, timestamps=True, offloads=False, mss=MSS[size][m])] * 2
                 for m in (mtu, target)]
        if row["paths"] != paths:
            raise ValueError(f"wrong MSS or link settings: {row['paths']}")
        limit = MSS[size][target]
        total = 3 if length is None else length
        forward, reverse = row["packets"]
        for packets in (forward, reverse):
            payload = [n - (target - limit) for n in packets]
            if (row["echoed"] != total or sum(payload) != total
                    or any(n <= 0 or n > limit for n in payload)):
                raise ValueError(f"wrong packet sizes for {case}: {packets}")
    else:
        raise ValueError(case)
