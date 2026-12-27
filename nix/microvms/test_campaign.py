"""Check campaign provenance and first-failure retention without booting guests."""
import json
import subprocess
import tempfile
import unittest
from pathlib import Path
from typing import IO, Any
from unittest.mock import patch

import campaign


class CampaignTest(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.source = self.root / "snapshot"

    def test_shared_evidence(self) -> None:
        lab = self.root / "wire"
        lab.mkdir()
        (self.root / "unit").symlink_to(lab, target_is_directory=True)
        for description, data, expected in [
            ("same lab linked twice", {"run_id": "abc"}, None),
            ("cached lab", {}, "missing run ID"),
            ("earlier campaign", {"run_id": "other"}, "wrong"),
        ]:
            with self.subTest(description=description, expected=expected or "one lab"):
                (lab / "result.json").write_text(json.dumps(data))
                if expected:
                    with self.assertRaisesRegex(ValueError, expected):
                        campaign.check_results(self.root, 1, "abc")
                else:
                    campaign.check_results(self.root, 1, "abc")
        with self.assertRaisesRegex(ValueError, "expected 2"):
            campaign.check_results(self.root, 2, "abc")

    def test_campaign(self) -> None:
        def build(command: list[str], *, env: dict[str, str], stdout: IO[str], **kwargs: Any) -> None:
            target = command[3].split("#")[1]
            self.assertEqual(command[3], f"path:{self.source}#{target}")
            self.assertIn("--impure", command)
            self.assertEqual(command[command.index("--max-jobs") + 1], "1")
            self.assertTrue(kwargs["check"])
            if target == failed:
                print("first failure", file=stdout)
                raise subprocess.CalledProcessError(1, command)
            output = Path(command[command.index("--out-link") + 1])
            for i in range(campaign.TARGETS[target]):
                path = output / str(i)
                path.mkdir(parents=True)
                (path / "result.json").write_text(json.dumps({"run_id": env["ILNP_RUN_ID"]}))

        ids: set[str] = set()
        for description, failed, expected in [
            ("stop at first failure", "test-ilnp-contract", ["passed", "failed"]),
            ("fresh attempt ends with L11", None, ["passed"] * 6),
        ]:
            out = self.root / description
            with self.subTest(description=description, expected=expected), patch("subprocess.run", side_effect=build):
                if failed:
                    with self.assertRaises(subprocess.CalledProcessError):
                        campaign.run(self.source, out)
                    self.assertEqual((out / f"{failed}.log").read_text(), "first failure\n")
                else:
                    campaign.run(self.source, out)
                journal = (out / "campaign.jsonl").read_bytes()
                rows = [json.loads(line) for line in journal.splitlines()]
                self.assertEqual([row["status"] for row in rows[1::2]], expected)
                self.assertEqual(rows[-1]["target"], failed or "test-handover-kvm")
                run_id, = {row["run_id"] for row in rows}
                self.assertNotIn(run_id, ids)
                ids.add(run_id)
                with self.assertRaises(FileExistsError):
                    campaign.run(self.source, out)
                self.assertEqual((out / "campaign.jsonl").read_bytes(), journal)
