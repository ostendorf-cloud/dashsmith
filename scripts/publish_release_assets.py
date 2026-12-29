# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
"""Attach signed archives to draft releases or publish the completed drafts."""

import argparse
import os
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Callable, Mapping, Sequence
from pathlib import Path

Run = Callable[..., "subprocess.CompletedProcess[str]"]


class PublishError(Exception):
    """A step failed. The message says which."""


def run(
    args: Sequence[str],
    *,
    cwd: str | None = None,
    env: Mapping[str, str] | None = None,
    capture: bool = False,
) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        list(args),
        cwd=cwd,
        env=None if env is None else {**os.environ, **env},
        check=True,
        timeout=1200,
        text=True,
        capture_output=capture,
    )


def read_draft_state(tag: str, runner: Run) -> bool:
    """True for a draft, False for a published release. Anything else is an error."""
    try:
        result = runner(
            ["gh", "release", "view", tag, "--json", "isDraft", "--jq", ".isDraft"],
            capture=True,
        )
    except subprocess.CalledProcessError as error:
        raise PublishError(f"cannot read the release for {tag}") from error
    value = result.stdout.strip()
    if value == "true":
        return True
    if value == "false":
        return False
    raise PublishError(f"unexpected isDraft value for {tag}: {value}")


def build_and_attach(tag: str, directory: str, runner: Run, keep: Path) -> None:
    runner(
        ["goreleaser", "release", "--clean", "--skip=announce,validate,publish"],
        cwd=directory,
        env={"GORELEASER_CURRENT_TAG": tag},
    )
    dist = Path(directory) / "dist"
    archives = [
        dist / f"dashsmith_{system}_{arch}.{extension}"
        for system, extension in (("darwin", "tar.gz"), ("linux", "tar.gz"), ("windows", "zip"))
        for arch in ("amd64", "arm64")
    ]
    manifest = dist / f"dashsmith_{tag.removeprefix('v')}_checksums.txt"
    bundle = dist / f"{manifest.name}.sigstore.json"
    assets = [*archives, manifest, bundle]
    for asset in assets:
        if not asset.is_file():
            raise PublishError(f"missing {asset.name} for {tag}")

    runner(["gh", "release", "upload", tag, *map(str, assets), "--clobber"])
    target = keep / tag
    target.mkdir(parents=True, exist_ok=True)
    for file in [*archives, manifest]:
        shutil.copy2(file, target)


def attach_all(tags: list[str], runner: Run, keep: Path) -> bool:
    built = False
    for tag in tags:
        if not read_draft_state(tag, runner):
            continue
        # A retry can build tags from different commits. Keep the running script in place.
        with tempfile.TemporaryDirectory() as directory:
            runner(["git", "worktree", "add", "--quiet", "--detach", directory, f"refs/tags/{tag}"])
            try:
                build_and_attach(tag, directory, runner, keep)
                built = True
            finally:
                runner(["git", "worktree", "remove", "--force", directory])
    return built


def publish_all(tags: list[str], runner: Run) -> None:
    # Finish every lookup before making any draft public.
    drafts = [tag for tag in tags if read_draft_state(tag, runner)]
    for tag in drafts:
        runner(["gh", "release", "edit", tag, "--draft=false"])


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("attach", "publish"))
    args = parser.parse_args(argv)
    tags = [line.strip() for line in os.environ["TAGS"].splitlines() if line.strip()]
    try:
        if args.mode == "attach":
            built = attach_all(tags, run, Path(os.environ["ATTEST_DIR"]))
            with Path(os.environ["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as output:
                output.write(f"attest={str(built).lower()}\n")
        else:
            publish_all(tags, run)
    except (PublishError, subprocess.SubprocessError, OSError) as error:
        print(error, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
