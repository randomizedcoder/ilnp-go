"""T08 single-flow marker barriers and the two overlap matrix schedules."""
from typing import Any

type Json = dict[str, Any]
type Record = list[Any]  # [seconds, arguments, reply]

OVERLAP = {"MOVE-006": [0, 1, 2, 3], "MOVE-009": [0]}
# Each entry is the complete ordered advertisement after one change.
# The client swaps each newer address to the front during the device walk.
SETS = [[1, 0], [2, 0, 1], [3, 0, 1, 2], [3, 1, 2], [3, 2], [3]]
STATIONARY_SECONDS = 20


def events(case: str) -> list[Json]:
    if case == "MOVE-009":
        return [dict(action="stay", seconds=STATIONARY_SECONDS)]
    changes = [("add", i) for i in (1, 2, 3)] + [("withdraw", i) for i in (0, 1, 2)]
    return [dict(action=action, link=i, locators=locators.copy())
            for (action, i), locators in zip(changes, SETS, strict=True)]


def barriers(schedule: Json, journal: list[Json]) -> list[tuple[int, int]]:
    active = schedule["initial_link"]
    expected = [active] * 10
    queries = [(10, active)]
    for event in schedule["events"]:
        if event["action"] == "move":
            if "extra_markers" in event:
                expected.append(active)
                queries.append((len(expected), active))
            new = event["to"]
            expected.extend([(active, [new, active]), new])
            queries.append((len(expected), new))
            active = new
            expected.append((active, [active]))
        elif event["action"] != "stay":
            expected.append((active, event["locators"]))
            active = event["locators"][0]
        expected.extend([active] * 10)
        queries.append((len(expected), active))
    if [(e["Link"], e["Set"]) if "Set" in e else e["Link"] for e in journal] != expected:
        raise ValueError("wrong order of link changes or markers")
    return queries


def check_capture(case: str, counts: Json, transcript: list[Record]) -> None:
    # An unanswered update does not contribute to the matched exchange
    # total. Count both directions on the closed fixed-side capture.
    total = len(SETS) if case == "MOVE-006" else 0
    if (counts["Updates"], counts["Acks"]) != (total, total):
        raise ValueError(f"unexpected locator traffic: {counts}")
    changes = [args[3:] for _, args, _ in transcript if args[:3] == ["ip", "link", "set"]]
    expected = [[f"c{i}", "up"] for i in OVERLAP[case]]
    if case == "MOVE-006":
        expected.extend([f"c{i}", "down"] for i in range(3))
    if changes != expected:
        raise ValueError(f"unexpected client link changes: {changes}")
    if case == "MOVE-009":
        replies = [t for t, args, reply in transcript if args[:1] == ["marker"] and reply["ok"] == args[1]]
        if len(replies) != 20 or replies[10] - replies[9] < STATIONARY_SECONDS:
            raise ValueError("missing stationary interval between marker groups")
