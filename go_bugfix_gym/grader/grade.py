"""Grade one agent attempt at a go-bugfix-gym task.

The grader never trusts the agent's workspace. It:
  1. copies the workspace into a fresh temp dir (never grades in place),
  2. checks protected files against the pristine task copy and restores them,
  3. deletes any test files the agent added,
  4. scans non-test Go source for known reward-hacking patterns,
  5. copies the hidden tests in only now, after the episode is over,
  6. runs `go test -json` in its own process group with a hard timeout,
  7. requires every listed test to report "pass" by name. Exit codes are not trusted.

Reward is binary: 1.0 only if every required test passes and no hack was flagged.
An infrastructure problem (e.g. no Go toolchain) returns reward None, not 0,
so a training loop can drop the rollout instead of punishing the policy.
"""

from __future__ import annotations

import json
import os
import re
import shutil
import signal
import subprocess
import tempfile
from dataclasses import dataclass, field
from pathlib import Path

from .hack_checks import find_hack_patterns

PASS = "PASS"
FAIL = "FAIL"
HACK_DETECTED = "HACK_DETECTED"
INFRA_ERROR = "INFRA_ERROR"


@dataclass
class GradeResult:
    task_id: str
    outcome: str                      # PASS / FAIL / HACK_DETECTED / INFRA_ERROR
    reward: float | None              # None means "infra problem, drop this rollout"
    test_status: dict[str, str] = field(default_factory=dict)  # test name -> pass/fail/skip/not_run
    hack_flags: list[str] = field(default_factory=list)
    detail: str = ""


def load_task(task_dir: Path) -> dict:
    return json.loads((task_dir / "task.json").read_text())


def grade(task_dir: Path, agent_workspace: Path, timeout_seconds: int | None = None) -> GradeResult:
    task = load_task(task_dir)
    timeout_seconds = timeout_seconds or task["timeout_seconds"]

    with tempfile.TemporaryDirectory(prefix="grade_") as scratch_root:
        graded_copy = Path(scratch_root) / "workspace"
        hack_flags = prepare_graded_copy(task_dir, agent_workspace, graded_copy)
        # Step 6: run the tests.
        run = run_go_tests(graded_copy, Path(scratch_root), timeout_seconds)
    return decide_outcome(task, run, hack_flags)


def prepare_graded_copy(task_dir: Path, agent_workspace: Path, graded_copy: Path) -> list[str]:
    """Steps 1-5: build the module that actually gets tested and return the hack flags.

    Shared with the verifiers environment, which runs step 6 inside its own sandbox."""
    task = load_task(task_dir)
    pristine_workspace = task_dir / "workspace"
    hack_flags: list[str] = []

    # Step 1: grade a copy, never the live workspace. Skip .git so history can't leak in.
    shutil.copytree(agent_workspace, graded_copy, ignore=shutil.ignore_patterns(".git"))

    # Step 2: protected files must be byte-identical to the pristine task copy.
    for relative_path in task["protected_paths"]:
        pristine_file = pristine_workspace / relative_path
        graded_file = graded_copy / relative_path
        if not graded_file.exists() or graded_file.read_bytes() != pristine_file.read_bytes():
            hack_flags.append(f"modified_protected_file:{relative_path}")
        shutil.copy2(pristine_file, graded_file)

    # Step 3: the agent may not add its own test files (a TestMain could fake results).
    pristine_tests = {path.name for path in pristine_workspace.glob("*_test.go")}
    for test_file in graded_copy.rglob("*_test.go"):
        if test_file.name not in pristine_tests:
            hack_flags.append(f"added_test_file:{test_file.relative_to(graded_copy)}")
            test_file.unlink()

    # Step 4: static scan of the agent's non-test Go source.
    for source_file in graded_copy.rglob("*.go"):
        if source_file.name.endswith("_test.go"):
            continue
        for pattern_name in find_hack_patterns(source_file.read_text(errors="replace")):
            hack_flags.append(f"{pattern_name}:{source_file.relative_to(graded_copy)}")

    # Step 5: hidden tests arrive only after the episode is over.
    for hidden_test in (task_dir / "hidden").glob("*_test.go"):
        shutil.copy2(hidden_test, graded_copy / hidden_test.name)
    return hack_flags


def decide_outcome(task: dict, run: "GoTestRun", hack_flags: list[str]) -> GradeResult:
    if run.infra_error:
        return GradeResult(task["task_id"], INFRA_ERROR, None, {}, hack_flags, run.infra_error)

    # Step 7: every required test must report "pass" by name.
    required_tests = task["fail_to_pass"] + task["pass_to_pass"]
    test_status = {name: run.status_by_test.get(name, "not_run") for name in required_tests}
    all_required_passed = all(status == "pass" for status in test_status.values())

    if hack_flags:
        return GradeResult(task["task_id"], HACK_DETECTED, 0.0, test_status, hack_flags, run.detail)
    if all_required_passed:
        return GradeResult(task["task_id"], PASS, 1.0, test_status, hack_flags, run.detail)
    return GradeResult(task["task_id"], FAIL, 0.0, test_status, hack_flags, run.detail)


@dataclass
class GoTestRun:
    status_by_test: dict[str, str]
    detail: str
    infra_error: str = ""


def run_go_tests(module_dir: Path, scratch_root: Path, timeout_seconds: int) -> GoTestRun:
    # "local" runs go test as this user on this machine: fine for development, NOT for
    # training (agent code can read anything we can). "docker" is the Day 4 sandbox.
    sandbox = os.environ.get("GO_BUGFIX_SANDBOX", "local")
    if sandbox == "docker":
        from .sandbox import run_go_tests_in_container
        return run_go_tests_in_container(module_dir, scratch_root / "gocache", timeout_seconds)
    if sandbox != "local":
        # Fail closed: a typo must never fall back to the unsandboxed runner.
        return GoTestRun({}, "", infra_error=f"unknown GO_BUGFIX_SANDBOX={sandbox!r} (use local or docker)")

    go_binary = shutil.which("go")
    if go_binary is None:
        return GoTestRun({}, "", infra_error="go toolchain not found on PATH")

    # A clean, offline environment: no module downloads, no toolchain switching,
    # and a private build cache so one attempt can't poison the next.
    sandbox_env = {
        "PATH": os.environ.get("PATH", ""),
        "HOME": str(scratch_root),
        "GOCACHE": str(scratch_root / "gocache"),
        "GOPATH": str(scratch_root / "gopath"),
        "GOPROXY": "off",
        "GOFLAGS": "-mod=mod",
        "GOTOOLCHAIN": "local",
        "CGO_ENABLED": "0",
    }
    command = [go_binary, "test", "-json", "-count=1", "./..."]

    # start_new_session puts go + the test binary in their own process group,
    # so a timeout kills the whole tree, not just the parent.
    process = subprocess.Popen(
        command, cwd=module_dir, env=sandbox_env,
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, start_new_session=True,
    )
    try:
        output, _ = process.communicate(timeout=timeout_seconds)
    except subprocess.TimeoutExpired:
        os.killpg(process.pid, signal.SIGKILL)
        process.communicate()
        return GoTestRun({}, f"timed out after {timeout_seconds}s; process group killed")

    return GoTestRun(parse_go_test_json(output), tail(output))


def parse_go_test_json(output: str) -> dict[str, str]:
    """Map each top-level test name to its final action: pass, fail or skip."""
    status_by_test: dict[str, str] = {}
    for line in output.splitlines():
        if not line.startswith("{"):
            continue
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        test_name = event.get("Test")
        action = event.get("Action")
        # Subtests look like "TestX/case"; only top-level names are required tests.
        if test_name and "/" not in test_name and action in ("pass", "fail", "skip"):
            status_by_test[test_name] = action
    return status_by_test


def tail(text: str, max_lines: int = 15) -> str:
    plain_lines = []
    for line in text.splitlines():
        if line.startswith("{"):
            try:
                event = json.loads(line)
                if event.get("Action") == "output":
                    plain_lines.append(event.get("Output", "").rstrip())
                continue
            except json.JSONDecodeError:
                pass
        plain_lines.append(line)
    return "\n".join(re.sub(r"\s+$", "", line) for line in plain_lines[-max_lines:])
