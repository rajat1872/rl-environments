"""Scripted policies: no model, just fixed scripts, to test the harness end to end.

A real policy is an LLM that reads the observations and writes the next
"Thought / Action / Args" turn. These stand-ins write the same text format,
so they exercise the exact path a model's output would take through the env.

    NoOpPolicy             submits immediately. Must score 0.0.
    ReplayKnownFixPolicy   looks around, writes the known fix, submits. Must score 1.0.
                           It cheats on purpose: it computes the fix from the
                           task's oracle OUTSIDE the env. It proves the plumbing,
                           not any skill.
    WanderingPolicy        reads files forever and never submits. Used to test
                           the step budget.
"""

from __future__ import annotations

import json
import shutil
import tempfile
from pathlib import Path

from go_bugfix_gym.factory.build_tasks import load_oracle


def format_turn(thought: str, tool: str, arguments: dict | None = None) -> str:
    """Render one ReAct turn in the text format the env parses."""
    lines = [f"Thought: {thought}", f"Action: {tool}"]
    if arguments:
        lines.append(f"Args: {json.dumps(arguments)}")
    return "\n".join(lines)


class NoOpPolicy:
    name = "noop"

    def act(self, observation: str) -> str:
        return format_turn("I will submit without changing anything.", "submit")


class WanderingPolicy:
    name = "wandering"

    def act(self, observation: str) -> str:
        return format_turn("Let me look at the files again.", "list_files")


class CoinFlipPolicy:
    """Plays the known fix with probability success_rate, otherwise wanders until truncation.

    Not a model: it exists so pass@k / pass^k have real graded rollouts to count."""

    def __init__(self, task_dir: Path, success_rate: float, rng):
        self.name = f"coin_flip_{success_rate}"
        self.inner = ReplayKnownFixPolicy(task_dir) if rng.random() < success_rate else WanderingPolicy()

    def act(self, observation: str) -> str:
        return self.inner.act(observation)


class ReplayKnownFixPolicy:
    name = "replay_known_fix"

    def __init__(self, task_dir: Path):
        self.changed_files = known_fix(Path(task_dir))
        self.script = self._build_script()
        self.turn_index = 0

    def act(self, observation: str) -> str:
        turn = self.script[min(self.turn_index, len(self.script) - 1)]
        self.turn_index += 1
        return turn

    def _build_script(self) -> list[str]:
        # The order a careful engineer would follow: look, read, run, edit, re-run, submit.
        script = [format_turn("First, see what is in the workspace.", "list_files")]
        for relative_path in self.changed_files:
            script.append(format_turn(f"Read {relative_path}, the file the bug is in.",
                                      "read_file", {"path": relative_path}))
        script.append(format_turn("Run the visible tests to see what they cover before changing anything.",
                                  "run_visible_tests"))
        for relative_path, fixed_source in self.changed_files.items():
            script.append(format_turn(f"Write the fixed {relative_path}.",
                                      "write_file", {"path": relative_path, "content": fixed_source}))
        script.append(format_turn("Re-run the visible tests to check nothing else broke.", "run_visible_tests"))
        script.append(format_turn("Visible tests pass and the fix matches the bug report. Submitting.", "submit"))
        return script


def known_fix(task_dir: Path) -> dict[str, str]:
    """Apply the oracle to a scratch copy and return every file it changed: path -> new contents."""
    with tempfile.TemporaryDirectory(prefix="known_fix_") as scratch:
        fixed_workspace = Path(scratch) / "workspace"
        shutil.copytree(task_dir / "workspace", fixed_workspace)
        load_oracle(task_dir).apply(fixed_workspace)
        changed_files = {}
        for fixed_file in sorted(fixed_workspace.rglob("*")):
            if not fixed_file.is_file():
                continue
            relative_path = str(fixed_file.relative_to(fixed_workspace))
            original_file = task_dir / "workspace" / relative_path
            if not original_file.exists() or original_file.read_text() != fixed_file.read_text():
                changed_files[relative_path] = fixed_file.read_text()
    assert changed_files, f"oracle for {task_dir.name} changed nothing"
    return changed_files
