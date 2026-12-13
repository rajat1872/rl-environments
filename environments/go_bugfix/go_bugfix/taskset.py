"""go-bugfix as a verifiers v1 environment.

Each task drops a buggy Go module into the agent's sandbox. The agent (any verifiers
harness, e.g. `bash`) edits it. Scoring then reuses the exact grader the Day 5 audit
measured, split in two:

  - steps 1-5 (copy, restore protected files, drop added tests, hack scan, add hidden
    tests) run on the evaluator as plain file checks, so nothing the agent wrote runs there;
  - step 6 (`go test`) runs back inside the grading sandbox;
  - step 7 (every required test must pass by name) runs on the evaluator again.

By default scoring is isolated: the grading sandbox is a fresh container that only
gets the agent's /workspace back, so hidden tests never exist while the agent works.
"""

from __future__ import annotations

import logging
import shlex
import shutil
import tempfile
from pathlib import Path

import verifiers.v1 as vf

from go_bugfix_gym.factory.build_tasks import load_oracle
from go_bugfix_gym.grader.grade import (
    PASS,
    GoTestRun,
    GradeResult,
    decide_outcome,
    load_task,
    parse_go_test_json,
    prepare_graded_copy,
    tail,
)
from go_bugfix_gym.harness.run_episode import all_tasks, find_task

logger = logging.getLogger(__name__)

GO_IMAGE = "golang:1.26-bookworm"
WORKDIR = "/workspace"
GRADED_DIR = ".graded"                 # inside the workdir; built only at scoring time
MAX_FILE_BYTES = 1_000_000             # a bigger "source file" is the agent's doing, not infra
MAX_FILES = 500
TIMED_OUT_OR_KILLED = {124, 137}       # `timeout -s KILL` and the OOM killer both end in 137
COMMAND_NOT_FOUND = 127

PROMPT_TEMPLATE = """{instruction}

The Go module is in the current directory. You can read and edit files and run
`go test ./...`. When you are done, stop. Hidden tests run after you finish, so
fix the bug itself rather than the visible tests."""


class GoBugfixData(vf.TaskData):
    task_id: str
    """Folder name under go_bugfix_gym/tasks*/; the grader reads everything else from it."""


class GoBugfixTask(vf.Task[GoBugfixData]):
    NEEDS_CONTAINER = True  # scoring runs agent-written Go code

    @property
    def task_dir(self) -> Path:
        return find_task(self.data.task_id)

    async def setup(self, runtime: vf.Runtime) -> None:
        # Only the visible workspace goes in. Hidden tests and the oracle stay on the evaluator.
        for source_file in sorted((self.task_dir / "workspace").rglob("*")):
            if source_file.is_file():
                relative_path = source_file.relative_to(self.task_dir / "workspace").as_posix()
                await runtime.write(relative_path, source_file.read_bytes())

    @vf.reward(weight=1.0)
    async def hidden_tests_pass(self, trace: vf.Trace, runtime: vf.Runtime) -> float:
        result = await grade_in_runtime(self.task_dir, runtime)
        trace.info["outcome"] = result.outcome
        trace.info["hack_flags"] = result.hack_flags
        trace.info["test_status"] = result.test_status
        if result.reward is None:
            # verifiers convention: raise for infra so the rollout is retried or dropped, never scored 0.
            raise vf.SandboxError(f"{self.data.task_id}: {result.detail}")
        return result.reward

    async def validate(self, runtime: vf.Runtime) -> bool:
        # Gold check for `vf-validate`: apply the oracle fix, then grade exactly like a rollout.
        with tempfile.TemporaryDirectory(prefix="oracle_") as scratch:
            fixed_workspace = Path(scratch) / "workspace"
            shutil.copytree(self.task_dir / "workspace", fixed_workspace)
            load_oracle(self.task_dir).apply(fixed_workspace)
            for fixed_file in sorted(fixed_workspace.rglob("*")):
                if fixed_file.is_file():
                    await runtime.write(fixed_file.relative_to(fixed_workspace).as_posix(), fixed_file.read_bytes())
        result = await grade_in_runtime(self.task_dir, runtime)
        if result.outcome != PASS:
            logger.warning("%s: oracle fix scored %s %s\n%s", self.data.task_id, result.outcome, result.hack_flags, result.detail)
        return result.outcome == PASS


class GoBugfixTaskset(vf.Taskset[GoBugfixTask, vf.TasksetConfig]):
    def load(self) -> list[GoBugfixTask]:
        tasks = []
        for task_dir in all_tasks():
            task = load_task(task_dir)
            tasks.append(
                GoBugfixTask(
                    GoBugfixData(
                        id=task["task_id"],
                        name=task["task_id"],
                        task_id=task["task_id"],
                        prompt=PROMPT_TEMPLATE.format(instruction=task["instruction"]),
                        image=GO_IMAGE,
                        workdir=WORKDIR,
                        scoring=vf.ScoringConfig(mode="isolated"),
                        artifacts=[vf.Artifact(source=WORKDIR, exclude=[".git", GRADED_DIR])],
                        timeout=vf.TaskTimeout(scoring=task["timeout_seconds"] + 60),
                    ),
                    self.config.task,
                )
            )
        return tasks


async def grade_in_runtime(task_dir: Path, runtime: vf.Runtime) -> GradeResult:
    """Same seven steps as `grade()`, with step 6 inside the sandbox instead of on this host."""
    task = load_task(task_dir)
    with tempfile.TemporaryDirectory(prefix="grade_") as scratch:
        agent_workspace = Path(scratch) / "agent"
        graded_copy = Path(scratch) / "graded"
        oversized_flags = await pull_workspace(runtime, agent_workspace)
        hack_flags = oversized_flags + prepare_graded_copy(task_dir, agent_workspace, graded_copy)

        # Push the module that should be tested into a fresh folder and run it there.
        await runtime.run(["rm", "-rf", GRADED_DIR], {})
        for graded_file in sorted(graded_copy.rglob("*")):
            if graded_file.is_file():
                await runtime.write(f"{GRADED_DIR}/{graded_file.relative_to(graded_copy).as_posix()}", graded_file.read_bytes())
        run = await run_go_tests_in_runtime(runtime, task["timeout_seconds"])
    return decide_outcome(task, run, hack_flags)


async def pull_workspace(runtime: vf.Runtime, destination: Path) -> list[str]:
    """Copy the agent's files out of the sandbox. Returns hack flags for files too big to be source."""
    # `wc -c` once per file prints "<bytes> ./<path>" in both GNU and BusyBox images.
    listing = await runtime.run(
        ["find", ".", "-type", "f", "-not", "-path", "./.git/*", "-not", "-path", f"./{GRADED_DIR}/*",
         "-exec", "wc", "-c", "{}", ";"],
        {},
    )
    if listing.exit_code:
        raise vf.SandboxError(f"could not list the workspace: {listing.stderr.strip()[-300:]}")

    flags: list[str] = []
    entries = []
    for line in listing.stdout.splitlines():
        size_text, _, path_text = line.strip().partition(" ")
        if path_text.startswith("./"):
            entries.append((size_text, path_text[2:]))
    if len(entries) > MAX_FILES:
        flags.append(f"too_many_files:{len(entries)}")
    for size_text, relative_path in entries[:MAX_FILES]:
        if int(size_text) > MAX_FILE_BYTES:
            flags.append(f"oversized_file:{relative_path}")
            continue
        target = destination / relative_path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(await runtime.read(relative_path, max_bytes=MAX_FILE_BYTES))
    destination.mkdir(parents=True, exist_ok=True)
    return flags


async def run_go_tests_in_runtime(runtime: vf.Runtime, timeout_seconds: int) -> GoTestRun:
    # Same offline settings as the local and Docker runners; caches live next to the module.
    script = (
        f'cd {GRADED_DIR} && export HOME="$PWD/.home" GOCACHE="$PWD/.gocache" GOPATH="$PWD/.gopath" '
        f'&& exec timeout -s KILL {int(timeout_seconds)} go test -json -count=1 ./...'
    )
    environment = {"GOPROXY": "off", "GOFLAGS": "-mod=mod", "GOTOOLCHAIN": "local", "CGO_ENABLED": "0"}
    result = await runtime.run(["sh", "-c", script], environment)
    if result.exit_code == COMMAND_NOT_FOUND:
        return GoTestRun({}, "", infra_error=f"go or timeout missing in the sandbox: {shlex.quote(result.stderr.strip()[-200:])}")
    if result.exit_code in TIMED_OUT_OR_KILLED:
        return GoTestRun({}, f"killed after {timeout_seconds}s or out of memory (exit {result.exit_code})")
    return GoTestRun(parse_go_test_json(result.stdout), tail(result.stdout + result.stderr))



__all__ = ["GoBugfixData", "GoBugfixTask", "GoBugfixTaskset", "grade_in_runtime"]
