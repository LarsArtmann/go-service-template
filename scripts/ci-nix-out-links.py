#!/usr/bin/env python3
"""Guard the out-links of `nix build` in the GitHub Actions workflows.

Every `nix build` re-points a workspace symlink: the default `result`, or the
path given to its `--out-link` (`name`, `name-1`, ... for several outputs). A
step that reads a link which two or more earlier builds in the same job
produced gets whichever output was built last. CI run 47264562905 failed
that way with `archive not found: result/layout`: a docs step inserted
between the packaging step and the smoke step ran one more `nix build`.

Rule, per job and in step order: a read of a link with two or more builds of
that link before it is a finding. Give the build you read its own
`--out-link <name>`, or `--no-link` to a build nothing reads.

Usage:

  ci-nix-out-links.py               check .github/workflows/*.{yml,yaml}
  ci-nix-out-links.py --self-test   prove the rule on inline fixtures first
  ci-nix-out-links.py PATH...       check these workflow files instead

Exit 0 when clean, 1 on findings, 2 on a usage or parse error. A read is the
link's name as a path component of a step's `run` text. A composite action or
a reusable workflow that runs `nix build` shares the caller's links and is not
analyzed. Needs PyYAML.
"""

from __future__ import annotations

import argparse
import re
import shlex
import sys
from collections.abc import Iterator
from dataclasses import dataclass
from pathlib import Path

import yaml  # type: ignore[import-untyped]

WORKFLOWS_DIR = Path(".github/workflows")
WORKFLOW_SUFFIXES = (".yml", ".yaml")
DEFAULT_LINK = "result"
LINK_FLAGS = ("--out-link", "-o")
UNLINK_FLAGS = ("--no-link",)
AMBIGUOUS_BUILDS = 2

BUILD_COMMAND = re.compile(r"(?<![\w-])nix\s+(?:-{1,2}[\w-]+\s+)*build(?=\s|$)")


@dataclass(frozen=True)
class Build:
    """One `nix build` invocation: where it ran and the link it re-points."""

    step: int
    start: int
    end: int
    link: str | None


@dataclass(frozen=True)
class Finding:
    file: str
    job: str
    reader: str
    link: str
    earlier_builds: int


class WorkflowError(Exception):
    """A workflow file cannot be read, parsed or found."""


def unfold(script: str) -> str:
    return script.replace("\\\n", " ")


def command_end(script: str, start: int) -> int:
    """Index of the shell operator that ends the command beginning at `start`."""
    quote = ""
    depth = 0
    index = start
    while index < len(script):
        char = script[index]
        if char == "\\" and quote != "'":
            index += 2
            continue
        if quote:
            quote = "" if char == quote else quote
        elif char in "'\"":
            quote = char
        elif char == "#" and script[index - 1].isspace():
            return index
        elif char == "(":
            depth += 1
        elif char == ")":
            if depth == 0:
                return index
            depth -= 1
        elif depth == 0 and char in ";|&\n":
            redirects = (
                script[index - 1 : index] == ">" or script[index + 1 : index + 2] == ">"
            )
            if not (char == "&" and redirects):
                return index
        index += 1
    return len(script)


def link_of(arguments: list[str]) -> str | None:
    """The link a build re-points: its `--out-link` name, the default, or none."""
    link: str | None = DEFAULT_LINK
    position = 0
    while position < len(arguments):
        argument = arguments[position]
        if argument in LINK_FLAGS and position + 1 < len(arguments):
            link = Path(arguments[position + 1]).name
            position += 2
            continue
        if argument.startswith("--out-link="):
            link = Path(argument.partition("=")[2]).name
        elif argument.startswith("-o") and not argument.startswith("--"):
            link = Path(argument[2:]).name
        elif argument in UNLINK_FLAGS:
            link = None
        position += 1
    return link


def tokenize(command: str) -> list[str]:
    try:
        return shlex.split(command)
    except ValueError:
        return command.split()


def step_builds(step: int, script: str) -> Iterator[Build]:
    for match in BUILD_COMMAND.finditer(script):
        end = command_end(script, match.start())
        yield Build(
            step, match.start(), end, link_of(tokenize(script[match.end() : end]))
        )


def step_label(step: dict, index: int) -> str:
    return str(
        step.get("name") or step.get("uses") or step.get("id") or f"step {index + 1}"
    )


def read_pattern(link: str) -> re.Pattern[str]:
    return re.compile(rf"(?<![\w-]){re.escape(link)}(-\d+)?(?![\w-])")


def job_findings(file: str, job: str, steps: list[dict]) -> list[Finding]:
    scripts = [unfold(str(step.get("run") or "")) for step in steps]
    builds = [
        build
        for index, script in enumerate(scripts)
        for build in step_builds(index, script)
    ]
    findings: list[Finding] = []
    for link in sorted({DEFAULT_LINK} | {build.link for build in builds if build.link}):
        producing = [build for build in builds if build.link == link]
        if len(producing) < AMBIGUOUS_BUILDS:
            continue
        for step_index, script in enumerate(scripts):
            for match in read_pattern(link).finditer(script):
                position = (step_index, match.start())
                if any(
                    build.step == step_index
                    and build.start <= match.start() < build.end
                    for build in producing
                ):
                    continue
                earlier = sum(
                    1 for build in producing if (build.step, build.start) < position
                )
                if earlier >= AMBIGUOUS_BUILDS:
                    findings.append(
                        Finding(
                            file,
                            job,
                            step_label(steps[step_index], step_index),
                            link,
                            earlier,
                        )
                    )
    return findings


def check_workflow(file: str, text: str) -> list[Finding]:
    try:
        document = yaml.safe_load(text)
    except yaml.YAMLError as error:
        raise WorkflowError(f"{file}: not valid YAML: {error}") from error
    jobs = (document or {}).get("jobs") or {}
    return [
        finding
        for job, definition in jobs.items()
        if isinstance(definition, dict)
        for finding in job_findings(file, str(job), definition.get("steps") or [])
    ]


def load(path: Path) -> str:
    try:
        return path.read_text(encoding="utf-8")
    except OSError as error:
        raise WorkflowError(f"{path}: cannot read: {error}") from error


def check_paths(paths: list[Path]) -> tuple[list[Finding], int]:
    if not paths:
        raise WorkflowError(
            f"no workflow files under {WORKFLOWS_DIR}: nothing was checked"
        )
    findings = [
        finding for path in paths for finding in check_workflow(str(path), load(path))
    ]
    return findings, len(paths)


def report(findings: list[Finding], files: int) -> int:
    for finding in findings:
        print(
            f'FAIL: {finding.file}: job "{finding.job}": step "{finding.reader}" reads link '
            f'"{finding.link}", but {finding.earlier_builds} earlier `nix build` command(s) '
            "in this job produce that link too and the last one wins. Give the build this step "
            "reads its own --out-link <name>, or --no-link to a build nothing reads.",
            file=sys.stderr,
        )
    if findings:
        print(f"ci-nix-out-links: {len(findings)} finding(s)", file=sys.stderr)
        return 1
    print(f"ci-nix-out-links: clean over {files} workflow file(s)")
    return 0


@dataclass(frozen=True)
class Case:
    name: str
    workflow: str
    findings: int


REGRESSION = """
name: ci
on:
  push:
jobs:
  nix-image:
    runs-on: ubuntu-latest
    steps:
      - name: Build OCI image from flake
        run: nix build .#stargazer-log-image
      - name: Container structure check
        run: nix build .#checks.x86_64-linux.container-structure
      - name: Package the image (OCI layout, daemonless)
        run: nix build .#checks.x86_64-linux.image-smoke-archive
      - name: Docs and audit-series checks
        run: |
          # two installables, one build: still the default link
          nix build .#checks.x86_64-linux.docs-command-smoke .#checks.x86_64-linux.audit-series
      - name: Boot, probe and drain the image
        run: nix shell nixpkgs#skopeo -c bash scripts/image-smoke.sh result/layout "$GITHUB_SHA"
"""

FIXED = REGRESSION.replace(
    "image-smoke-archive\n", "image-smoke-archive --out-link smoke-archive\n"
).replace(
    "scripts/image-smoke.sh result/layout",
    "scripts/image-smoke.sh smoke-archive/layout",
)

CASES = (
    Case(
        "the 2026-12-04 regression: a read after two default-link builds", REGRESSION, 1
    ),
    Case("fixed: the build the step reads owns its out-link", FIXED, 0),
    Case(
        "a read between two builds of one link already happened",
        """
jobs:
  probe:
    runs-on: ubuntu-latest
    steps:
      - run: nix build .#packages.x86_64-linux.app
      - run: ./result/bin/stargazer-log version
      - run: nix build .#checks.x86_64-linux.build
""",
        0,
    ),
    Case(
        "--no-link builds re-point nothing",
        """
jobs:
  probe:
    runs-on: ubuntu-latest
    steps:
      - run: nix build --no-link .#a
      - run: nix build --no-link .#b
      - run: nix build .#c && ./result/bin/stargazer-log version
""",
        0,
    ),
    Case(
        "a build-read chain on one link flags every read from the second build on",
        """
jobs:
  probe:
    runs-on: ubuntu-latest
    steps:
      - run: |
          nix build .#a && echo built
          nix build .#b && ./result/bin/b
          nix build .#c && ./result/bin/c
""",
        2,
    ),
    Case(
        "continuation lines, the --out-link= form and a numbered sibling",
        """
jobs:
  pack:
    runs-on: ubuntu-latest
    steps:
      - run: |
          nix build .#stargazer-log-image
          nix build \\
            .#checks.x86_64-linux.image-smoke-archive \\
            --out-link=archive
      - run: nix build .#checks.x86_64-linux.container-structure
      - run: bash scripts/image-smoke.sh archive-1
""",
        0,
    ),
    Case(
        "jobs are independent",
        """
jobs:
  one:
    runs-on: ubuntu-latest
    steps:
      - run: nix build .#a
      - run: ./result/bin/a
  two:
    runs-on: ubuntu-latest
    steps:
      - run: nix build .#b
      - run: nix build .#c
      - run: ./result/bin/c
""",
        1,
    ),
    Case(
        "an out-link argument is a definition, not a read",
        """
jobs:
  pack:
    runs-on: ubuntu-latest
    steps:
      - run: nix build .#a
      - run: nix build .#b --out-link result
      - run: nix build .#c -oarchive
      - run: bash scripts/image-smoke.sh archive
""",
        0,
    ),
    Case(
        "steps without run text are skipped",
        "jobs:\n  a:\n    steps:\n      - uses: actions/checkout@v7\n",
        0,
    ),
)


def self_test() -> int:
    failures = 0
    for case in CASES:
        findings = check_workflow("fixture.yml", case.workflow)
        if len(findings) == case.findings:
            print(f"ok    {case.name}")
            continue
        failures += 1
        print(
            f"FAIL: {case.name}: expected {case.findings} finding(s), got {len(findings)}",
            file=sys.stderr,
        )
        for finding in findings:
            print(
                f"      {finding.job}: {finding.reader} reads {finding.link}",
                file=sys.stderr,
            )
    print(f"self-test: {len(CASES) - failures}/{len(CASES)} case(s) as expected")
    return 1 if failures else 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument(
        "--self-test", action="store_true", help="prove the rule on inline fixtures"
    )
    parser.add_argument(
        "paths",
        nargs="*",
        type=Path,
        help="workflow files (default: .github/workflows)",
    )
    arguments = parser.parse_args(argv)
    try:
        if arguments.self_test:
            return self_test()
        paths = arguments.paths or sorted(
            path
            for path in WORKFLOWS_DIR.iterdir()
            if path.is_file() and path.suffix in WORKFLOW_SUFFIXES
        )
        findings, files = check_paths(paths)
    except WorkflowError as error:
        print(f"ci-nix-out-links: {error}", file=sys.stderr)
        return 2
    return report(findings, files)


if __name__ == "__main__":
    sys.exit(main())
