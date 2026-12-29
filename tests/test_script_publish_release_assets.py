# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
"""Exercise the release jobs with fake commands and real temporary files."""

import contextlib
import io
import os
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from scripts import publish_release_assets as publish

ARCHIVES = {
    "dashsmith_darwin_amd64.tar.gz",
    "dashsmith_darwin_arm64.tar.gz",
    "dashsmith_linux_amd64.tar.gz",
    "dashsmith_linux_arm64.tar.gz",
    "dashsmith_windows_amd64.zip",
    "dashsmith_windows_arm64.zip",
}


class PublishTest(unittest.TestCase):
    def setUp(self) -> None:
        root = Path(self.enterContext(tempfile.TemporaryDirectory()))
        self.keep = root / "assets"
        self.output = root / "output"
        self.calls: list[list[str]] = []
        self.worktrees: dict[Path, str] = {}
        self.states = {"v1.0.0": "true", "v2.0.0": "false", "v3.0.0-rc.1": "true"}
        self.missing = ""
        self.failure = ""
        self.enterContext(patch.object(publish, "run", self.fake_tools))

    def fake_tools(
        self,
        args: list[str],
        *,
        cwd: str | None = None,
        env: dict[str, str] | None = None,
        capture: bool = False,
    ) -> subprocess.CompletedProcess[str]:
        self.calls.append(args)
        command = " ".join(args[:3])
        if command == self.failure:
            raise subprocess.CalledProcessError(1, args)
        if command == "gh release view":
            self.assertTrue(capture)
            if args[3] not in self.states:
                raise subprocess.CalledProcessError(1, args)
            return subprocess.CompletedProcess(args, 0, stdout=self.states[args[3]] + "\n")
        if command == "git worktree add":
            self.worktrees[Path(args[-2])] = args[-1]
        elif args[0] == "goreleaser":
            self.assertEqual(args[1:], ["release", "--clean", "--skip=announce,validate,publish"])
            assert env and cwd
            tag = env["GORELEASER_CURRENT_TAG"]
            self.assertEqual(self.worktrees[Path(cwd)], f"refs/tags/{tag}")
            dist = Path(cwd) / "dist"
            dist.mkdir()
            manifest = f"dashsmith_{tag[1:]}_checksums.txt"
            for name in ARCHIVES | {manifest, manifest + ".sigstore.json"}:
                # A file for a different version or platform must never fill a gap.
                if name == self.missing:
                    name = "other_" + name
                (dist / name).write_text(tag, encoding="utf-8")
        elif command == "git worktree remove":
            self.assertIn(Path(args[-1]), self.worktrees)
        elif command not in ("gh release upload", "gh release edit"):
            self.fail(f"unexpected command {command}")
        return subprocess.CompletedProcess(args, 0, stdout="")

    def invoke(self, tags: str, mode: str = "attach") -> int:
        env = {"TAGS": tags, "ATTEST_DIR": str(self.keep), "GITHUB_OUTPUT": str(self.output)}
        with patch.dict(os.environ, env), contextlib.redirect_stderr(io.StringIO()):
            return publish.main([mode])

    def commands(self, name: str) -> list[list[str]]:
        return [args for args in self.calls if " ".join(args[:3]) == name]

    def assert_cleaned(self, count: int) -> None:
        self.assertEqual(len(self.worktrees), count)
        self.assertEqual(len(self.commands("git worktree remove")), count)
        for directory in self.worktrees:
            self.assertFalse(directory.exists())

    def test_only_drafts_get_eight_assets_and_seven_attestation_inputs(self) -> None:
        self.assertEqual(self.invoke("\n".join(self.states)), 0)
        self.assert_cleaned(2)
        self.assertFalse(self.commands("gh release edit"))
        uploads = self.commands("gh release upload")
        self.assertEqual([args[3] for args in uploads], ["v1.0.0", "v3.0.0-rc.1"])
        for args in uploads:
            tag = args[3]
            manifest = f"dashsmith_{tag[1:]}_checksums.txt"
            expected = ARCHIVES | {manifest}
            self.assertEqual(args[-1], "--clobber")
            self.assertCountEqual(
                [Path(p).name for p in args[4:-1]], expected | {manifest + ".sigstore.json"}
            )
            kept = list((self.keep / tag).iterdir())
            self.assertCountEqual([p.name for p in kept], expected)
            for path in kept:
                self.assertEqual(path.read_text(encoding="utf-8"), tag)
        self.assertEqual(self.output.read_text(encoding="utf-8"), "attest=true\n")

    def test_nothing_to_attest(self) -> None:
        for tags in (" \n", "v2.0.0\n"):
            self.assertEqual(self.invoke(tags), 0)
        self.assertEqual(self.output.read_text(encoding="utf-8"), "attest=false\n" * 2)
        self.assertEqual(len(self.calls), 1)
        self.assertFalse(self.keep.exists())

    def test_incomplete_build_never_uploads(self) -> None:
        manifest = "dashsmith_1.0.0_checksums.txt"
        for name in ARCHIVES | {manifest, manifest + ".sigstore.json"}:
            with self.subTest(name=name):
                self.missing = name
                self.assertEqual(self.invoke("v1.0.0"), 1)
                self.assertFalse(self.commands("gh release upload"))
        self.assert_cleaned(8)

    def test_build_or_signing_failure_stops_upload(self) -> None:
        self.failure = "goreleaser release --clean"
        self.assertEqual(self.invoke("v1.0.0"), 1)
        self.assertFalse(self.commands("gh release upload"))
        self.assert_cleaned(1)

    def test_upload_failure_can_be_retried(self) -> None:
        self.failure = "gh release upload"
        self.assertEqual(self.invoke("v1.0.0"), 1)
        self.assertFalse(self.output.exists())
        self.failure = ""
        self.assertEqual(self.invoke("v1.0.0"), 0)
        self.assertEqual(
            [args[-1] for args in self.commands("gh release upload")], ["--clobber"] * 2
        )
        self.assertFalse(self.commands("gh release edit"))
        self.assert_cleaned(2)

    def test_failed_or_invalid_lookup_prevents_publication(self) -> None:
        for state in (None, "unknown"):
            if state:
                self.states["v4.0.0"] = state
            self.assertEqual(self.invoke("v1.0.0\nv4.0.0", "publish"), 1)
            self.assertEqual(self.invoke("v4.0.0"), 1)
        self.assertFalse(self.commands("gh release edit"))
        self.assertFalse(self.worktrees)

    def test_read_every_state_then_publish_only_drafts(self) -> None:
        self.assertEqual(self.invoke("\n".join(self.states), "publish"), 0)
        self.assertEqual(self.calls[:3], self.commands("gh release view"))
        self.assertEqual(
            self.calls[3:],
            [["gh", "release", "edit", tag, "--draft=false"] for tag in ("v1.0.0", "v3.0.0-rc.1")],
        )
