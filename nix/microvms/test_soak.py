"""Table-driven T11 schedules, transition transcripts and replay barriers."""
import json
import tempfile
import unittest
from collections.abc import Callable
from pathlib import Path
from typing import Any
from unittest.mock import patch

import runner
import soak
from wire import Json, plan_rows


def fixture(plan: Json) -> tuple[list[Json], list[Any], list[Json]]:
    rows: list[Json] = []
    log: list[Any] = []
    queue: list[Json] = []

    def record(args: list[Any], ok: str = "") -> None:
        log.append((len(log), args, {"ok": ok}))

    def echoes(link: int, count: int) -> None:
        for _ in range(count):
            for p in plan["ports"]:
                marker = f"{len(rows):032x}"
                rows.append(dict(Link=link, Port=p, Marker=marker))
                record(["marker", marker, p], marker)

    old = plan["initial_link"]
    record(["ip", "link", "set", f"c{old}", "up"])
    echoes(old, 10)
    for step in plan["events"]:
        new = step["to"]
        record(["ip", "link", "set", f"c{new}", "up"])
        rows.append(dict(Link=old, Set=[new, old]))
        echoes(new, 1)
        record(["ip", "link", "set", f"c{old}", "down"])
        rows.append(dict(Link=new, Set=[new]))
        if "delay_ms" in step:
            for index in (len(log)-len(plan["ports"])-2, len(log)-1):
                start = index * 10**9 + 1
                queue.append(dict(InputNS=start, OutputNS=start + step["delay_ms"] * 10**6))
        echoes(new, 10)
        old = new
    return rows, log, queue


class SoakTest(unittest.TestCase):
    def test_plan(self) -> None:
        plan = Path(__file__).resolve().parents[2] / "docs/linux-ilnp-testing-implementation-plan.md"
        rows = plan_rows(plan.read_text(), ("| SOAK-001 ", "| SOAK-002/"), 33)
        for seed in [None, *range(32)]:
            key = "SOAK-001" if seed is None else f"SOAK-002/seed-{seed:02}"
            row = rows.pop(key)
            with self.subTest(case=key, description=row["description"], expected=row["expected"]):
                data = soak.schedule(seed)
                with patch("soak.random.Random", side_effect=AssertionError("regenerated path")):
                    self.assertEqual(runner.resolve_scenario(data), data)
                count = 1 + ((seed or 0) % 2)
                self.assertEqual(len(data["ports"]), count)
                if seed is None:
                    self.assertEqual([e["to"] for e in data["events"]], [1, 2, 3, 0]*25)
                    self.assertEqual(data["budgets_s"]["run"], 3600)
                else:
                    size = 12 if seed % 4 >= 2 else 4
                    delay = 100 if seed >= 16 else 25
                    self.assertEqual(data["initial_link"], seed // 4 % 4)
                    self.assertEqual(data["nonce_bytes"], size)
                    self.assertEqual([e.get("delay_ms") for e in data["events"]], [delay, None, delay, None])
                    self.assertEqual(data, soak.schedule(seed))
                entries, transcript, events = fixture(data)
                moves = 100 if seed is None else 4
                wire = dict(Flows=count, Markers=(10+11*moves)*count, Exchanges=2*moves)
                runner.check_schedule(data, wire, entries)
                self.assertEqual(len(soak.barriers(data, entries)), 1+2*moves)
                soak.check_transcript(data, entries, transcript, events)
        self.assertFalse(rows)

    def test_invalid_input(self) -> None:
        for seed in (-1, 32, True, 1.0):
            with self.subTest(description="out-of-range or non-integer seed", seed=seed, expected="reject"):
                with self.assertRaises(ValueError):
                    soak.schedule(seed)
        for description, index, edit in [
            ("same link", 0, dict(to=3)), ("nonexistent link", 1, dict(to=4)),
            ("boolean link", 1, dict(to=True)), ("wrong delay", 0, dict(delay_ms=25)),
            ("delay on clean step", 1, dict(delay_ms=100)), ("skip cut", 2, dict(action="retain")),
        ]:
            with self.subTest(description=description, expected="reject before boot"):
                plan = soak.schedule(31)
                plan["events"][index].update(edit)
                with self.assertRaises(ValueError):
                    runner.resolve_scenario(plan)

    def test_reconcile(self) -> None:
        table: list[tuple[str, Callable[[list[Json], list[Any], list[Json]], object], str]] = [
            ("missing withdrawal", lambda j, t, q: j.pop(23), "order"),
            ("wrong overlap link", lambda j, t, q: j[21].update(Link=3), "order"),
            ("echo on wrong port", lambda j, t, q: t[1][1].__setitem__(2, 9003), "marker"),
            ("missing link cut", lambda j, t, q: t.pop(24), "operations"),
            ("one ns short", lambda j, t, q: q[2].update(OutputNS=q[2]["OutputNS"]-1), "delay"),
            ("no delayed packets", lambda j, t, q: q.clear(), "delay"),
            ("delay before boot", lambda j, t, q: q.append(dict(InputNS=0)), "outside"),
        ]
        for description, edit, expected in table:
            with self.subTest(description=description, expected=expected):
                plan = soak.schedule(31)
                journal, transcript, events = fixture(plan)
                edit(journal, transcript, events)
                with self.assertRaisesRegex(ValueError, expected):
                    soak.barriers(plan, journal)
                    soak.check_transcript(plan, journal, transcript, events)

    def test_checkpoints(self) -> None:
        plan = soak.schedule(0)
        journal, _, _ = fixture(plan)
        positions = [10] + [10 + 13*i + j for i in range(4) for j in (1, 2, 3, 13)] + [62]
        wire = dict(Flows=1, Exchanges=8, Markers=54, Packets=126)
        final = dict(wire, SHA256={"9002": "a"*64})
        table: list[tuple[str, Callable[[list[Json]], object], str | None]] = [
            ("all 18 checkpoints", lambda c: None, None),
            ("missing last pause", lambda c: c.pop(), "checkpoint order"),
            ("beyond closed file", lambda c: c[0]["ends"].__setitem__(0, 101), "capture boundary"),
            ("changed digest", lambda c: c[3]["result"].update(SHA256={}), "checkpoint mismatch"),
        ]
        for description, edit, expected in table:
            with self.subTest(description=description, expected=expected), tempfile.TemporaryDirectory() as tmp:
                path = Path(tmp)
                chunks = [dict(ends=[100]*5, barrier=n, result=final.copy()) for n in positions]
                edit(chunks)
                (path / "chunks.jsonl").write_text("".join(json.dumps(c)+"\n" for c in chunks))
                with patch("soak.ends", return_value=[100]*5), patch("soak.follow") as follow:
                    send = follow.return_value.__enter__.return_value
                    send.return_value = final
                    if expected:
                        with self.assertRaisesRegex(ValueError, expected):
                            soak.replay_chunks(path, plan, journal, wire)
                    else:
                        result = soak.replay_chunks(path, plan, journal, wire)
                        self.assertEqual(result, dict(chunks=18, sha256=final["SHA256"]))
                        self.assertEqual([e for call in send.call_args_list for e in call.args[1]], journal)

    def test_campaign_boundaries(self) -> None:
        import soak_run

        for description, failure, expected in [
            ("full run", None, [1, 2, 3, 4]),
            ("seeded lab failed", "seeded", [1, 2]),
        ]:
            with self.subTest(description=description, expected=expected), tempfile.TemporaryDirectory() as tmp:
                root = Path(tmp)
                started = []

                def invoke(args: list[Any], check: bool) -> None:
                    mode = args[2]
                    self.assertTrue(check)
                    self.assertEqual(args, ["test-handover-vm", "--mode", mode, "--artifacts", root / mode])
                    started.append(mode)
                    if mode == failure:
                        raise RuntimeError("stopped")

                with (patch("soak_run.subprocess.run", side_effect=invoke),
                      patch("soak_run.time.monotonic", side_effect=[1, 2, 3, 4])):
                    if failure:
                        with self.assertRaisesRegex(RuntimeError, "stopped"):
                            soak_run.run(root)
                    else:
                        soak_run.run(root)
                self.assertEqual(started, ["endurance", "seeded", "cycles"][:min(len(expected), 3)])
                self.assertEqual(json.loads((root / "timing.json").read_text()), expected)

    def test_campaign_time(self) -> None:
        from soak_report import BUDGET, check_times

        intervals: list[tuple[float, float]] = [(2*i, 2*i+1) for i in range(34)]
        table: list[tuple[str, list[float], list[tuple[float, float]], str | None]] = [
            ("serial run", [0, 1, 65, 67], intervals, None),
            ("exact four-hour limit", [0, 1, 65, BUDGET], intervals, None),
            ("one millisecond over", [0, 1, 65, BUDGET+.001], intervals, "four-hour"),
            ("missing stop", [0, 1, 65], intervals, "incomplete"),
            ("missing last run", [0, 1, 65, 67], intervals[:-1], "incomplete"),
            ("cycle outside campaign", [0, 1, 65, 66], intervals, "cycles"),
            ("endurance outside campaign", [.01, 1, 65, 67], intervals, "endurance"),
            ("seed before boot", [0, 3, 65, 67], intervals, "seeded"),
            ("overlapping seeds", [0, 1, 65, 67], intervals[:2]+[(2.5, 5)]+intervals[3:], "seeded"),
            ("clock runs backwards", [0, 1, 65, 67], intervals[:-1]+[(67, 66)], "cycles"),
        ]
        for description, times, runs, expected in table:
            with self.subTest(description=description, expected=expected or "pass"):
                if expected:
                    with self.assertRaisesRegex(ValueError, expected):
                        check_times(times, runs)
                else:
                    check_times(times, runs)
