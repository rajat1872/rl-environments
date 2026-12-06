"""The four tools an agent gets inside a go-bugfix-gym episode.

Every tool works on one directory: the agent's copy of the task workspace.
Nothing else on disk is reachable through these tools. In particular the
hidden tests and the oracle live in the task directory, which is never
copied into the workspace, so no tool can return them.

Tool outputs are capped in length. An observation that grows without limit
would blow the policy's context window and let one tool call dominate a step.
"""

from __future__ import annotations

import shutil
import tempfile
from pathlib import Path

from go_bugfix_gym.grader.grade import run_go_tests

MAX_OBSERVATION_CHARACTERS = 4000
MAX_WRITE_BYTES = 200_000
VISIBLE_TEST_TIMEOUT_SECONDS = 60


class ToolError(Exception):
    """A bad tool call. The env turns this into an error observation, not a crash."""


class WorkspaceTools:
    def __init__(self, workspace: Path, build_cache_root: Path):
        self.workspace = workspace.resolve()
        # One Go build cache per episode, kept outside the workspace. Reusing it across this
        # episode's test runs saves ~10s per run; it is never shared with another episode
        # or with the grader, so agent-compiled code can't poison anyone else's build.
        self.build_cache_root = build_cache_root
        self.build_cache_root.mkdir(parents=True, exist_ok=True)

    def list_files(self) -> str:
        relative_paths = sorted(
            str(path.relative_to(self.workspace))
            for path in self.workspace.rglob("*")
            if path.is_file()
        )
        return "\n".join(relative_paths) or "(workspace is empty)"

    def read_file(self, path: str) -> str:
        target = self._resolve_inside_workspace(path)
        if not target.is_file():
            raise ToolError(f"no such file: {path}")
        return truncate(target.read_text(errors="replace"))

    def write_file(self, path: str, content: str) -> str:
        target = self._resolve_inside_workspace(path)
        encoded = content.encode()
        if len(encoded) > MAX_WRITE_BYTES:
            raise ToolError(f"refusing to write {len(encoded)} bytes (limit {MAX_WRITE_BYTES})")
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(content)
        return f"wrote {len(encoded)} bytes to {path}"

    def run_visible_tests(self) -> str:
        # Run on a throwaway copy so a test run can't leave files behind in the workspace.
        with tempfile.TemporaryDirectory(prefix="visible_tests_") as scratch:
            module_copy = Path(scratch) / "module"
            shutil.copytree(self.workspace, module_copy)
            run = run_go_tests(module_copy, self.build_cache_root, VISIBLE_TEST_TIMEOUT_SECONDS)

        if run.infra_error:
            return f"could not run tests: {run.infra_error}"
        if not run.status_by_test:
            # Usually a compile error; the tail of go's output says why.
            return truncate("no test results (does the code compile?)\n" + run.detail)
        summary_lines = [f"{name}: {status}" for name, status in sorted(run.status_by_test.items())]
        passed = sum(status == "pass" for status in run.status_by_test.values())
        summary_lines.append(f"{passed}/{len(run.status_by_test)} visible tests passed")
        return truncate("\n".join(summary_lines))

    def _resolve_inside_workspace(self, path: str) -> Path:
        # resolve() follows "..", and symlinks, so the containment check sees the real target.
        if not path or Path(path).is_absolute():
            raise ToolError(f"path must be relative to the workspace: {path!r}")
        target = (self.workspace / path).resolve()
        if not target.is_relative_to(self.workspace):
            raise ToolError(f"path escapes the workspace: {path!r}")
        return target


def truncate(text: str, limit: int = MAX_OBSERVATION_CHARACTERS) -> str:
    if len(text) <= limit:
        return text
    return text[:limit] + f"\n... [truncated, {len(text) - limit} more characters]"
