"""Routed T06 fixtures. Link numbers are the access interfaces on the router."""
import re
import secrets

CASES = {
    "MTU-003": [1500, 1280, 1500],
    **{f"MTU-004/{n}": [1500, n] for n in (1279, 1280, 1281)},
}


def configure(router, client, server, link, prefix, gateway, mtu):
    # Give the fixed peer the reverse path MTU before the first segment
    # on this locator. This test exercises route changes, not ICMP PTB.
    if mtu >= 1280:
        server.ip("-6", "route", "add", prefix + "/64", "via", gateway, "dev", "s0", "mtu", str(mtu))
    for guest, dev in ((router, f"r{link}"), (client, f"c{link}")):
        guest.ip("link", "set", dev, "mtu", str(mtu))


def check_device(guest, dev, mtu):
    state = guest.call("mtu", dev)
    if state != dict(mtu=mtu, up=True, offloads=False):
        raise ValueError(f"unexpected device state on {dev}: {state}")


def bulk(client, server, port, link, journal):
    marker = secrets.token_hex(16)
    replies = [client.call("marker", "bulk " + marker, port), server.call("bulk-result", port)]
    parsed = [re.fullmatch(r"bulk ([1-9]\d*) ([1-9]\d*)", reply) for reply in replies]
    if not all(parsed) or parsed[0][1] != parsed[1][1]:
        raise ValueError(f"inconsistent bulk replies: {replies}")
    seq = int(parsed[0][1])
    journal.append(dict(Link=link, Port=port, Marker=marker, Control="bulk", Sequence=seq))
    return dict(link=link, sequence=seq, mss=[int(m[2]) for m in parsed])


def check(schedule, wire, journal, samples):
    mtus = CASES[schedule["case"]]
    links = [i if mtu >= 1280 else 0 for i, mtu in enumerate(mtus)]
    controls = [e for e in journal if "Control" in e]
    if ([s["link"] for s in samples] != links
            or [(e["Control"], e["Link"], e["Sequence"]) for e in controls]
            != [("bulk", s["link"], s["sequence"]) for s in samples]):
        raise ValueError("missing or unexpected bulk sample")
    overhead = 76 + schedule["nonce_bytes"]
    lengths = wire["DataLengths"]
    if len(lengths) != 4:
        raise ValueError("incomplete packet length evidence")
    for i, pair in enumerate(lengths):
        if i not in links and pair != [None, None]:
            raise ValueError(f"traffic on unused r{i}")
    for sample in samples:
        i, values = sample["link"], sample["mss"]
        maximum = mtus[i] - overhead
        minimum = (1280 - overhead) if i == 2 else maximum
        if len(values) != 2 or not all(minimum <= value <= maximum for value in values):
            raise ValueError(f"wrong MSS on r{i}: {values}")
        for mss, packets in zip(values, lengths[i], strict=True):
            if (not packets or min(packets) <= overhead or max(packets) != mss + overhead
                    or sum(n - overhead for n in packets) < 4096):
                raise ValueError(f"unexpected data sizes on r{i}: {packets}")
