"""One go-bugfix-gym task wrapped as an RL environment, driven in ReAct style.

The policy writes text. Each turn it emits a thought and one tool call:

    Thought: the cache evicts the wrong key, so look at Get first
    Action: read_file
    Args: {"path": "cache.go"}

The env parses that, runs the tool on the agent's private workspace and returns
the tool's output as the next observation. That loop is the MDP:

    state        the workspace files + everything said so far
    action       one tool call (the text above)
    observation  the tool's output
    reward       0.0 on every step except the last; the last step's reward is
                 grade(): 1.0 / 0.0, or None if the grader itself broke
    end          `submit` ends the episode (terminated); running out of steps
                 auto-submits the workspace as it stands (truncated)

The agent never sees which hidden tests failed. `submit` only says the episode
is over. The grader's details go into `info` for the trajectory log, which is
for humans, not for the policy.
"""

from __future__ import annotations

import json
import re
import shutil
import tempfile
from dataclasses import dataclass, field
from pathlib import Path

from go_bugfix_gym.grader.grade import grade, load_task

from .tools import ToolError, WorkspaceTools

DEFAULT_MAX_STEPS = 20

# Tool name -> the argument names it requires.
TOOL_ARGUMENTS = {
    "list_files": [],
    "read_file": ["path"],
    "write_file": ["path", "content"],
    "run_visible_tests": [],
    "submit": [],
}

ACTION_FORMAT_HELP = (
    "Reply with exactly this shape every turn:\n"
    "Thought: <your reasoning>\n"
    "Action: <one of " + ", ".join(TOOL_ARGUMENTS) + ">\n"
    'Args: <JSON object, e.g. {"path": "cache.go"}; omit for tools with no arguments>\n'
    "You get one submit. It ends the episode."
)


@dataclass
class ParsedAction:
    thought: str
    tool: str
    arguments: dict


@dataclass
class StepResult:
    observation: str
    reward: float | None
    terminated: bool          # the agent chose to submit
    truncated: bool           # the step budget ran out
    info: dict = field(default_factory=dict)

    @property
    def done(self) -> bool:
        return self.terminated or self.truncated


class ActionParseError(Exception):
    pass


def parse_action(model_output: str) -> ParsedAction:
    thought_match = re.search(r"^Thought:(.*?)(?=^Action:|\Z)", model_output, re.MULTILINE | re.DOTALL)
    action_match = re.search(r"^Action:\s*(\S+)\s*$", model_output, re.MULTILINE)
    if action_match is None:
        raise ActionParseError("no 'Action: <tool>' line found")

    tool = action_match.group(1)
    if tool not in TOOL_ARGUMENTS:
        raise ActionParseError(f"unknown tool {tool!r}")

    # Args is everything after "Args:", so a JSON string with newlines in it still works.
    arguments: dict = {}
    args_match = re.search(r"^Args:(.*)\Z", model_output, re.MULTILINE | re.DOTALL)
    if args_match and args_match.group(1).strip():
        try:
            arguments = json.loads(args_match.group(1).strip())
        except json.JSONDecodeError as error:
            raise ActionParseError(f"Args is not valid JSON: {error}") from None
        if not isinstance(arguments, dict):
            raise ActionParseError("Args must be a JSON object")

    missing = [name for name in TOOL_ARGUMENTS[tool] if not isinstance(arguments.get(name), str)]
    if missing:
        raise ActionParseError(f"{tool} needs string argument(s): {', '.join(missing)}")

    thought = thought_match.group(1).strip() if thought_match else ""
    return ParsedAction(thought, tool, arguments)


class BugfixEnv:
    def __init__(self, task_dir: Path, max_steps: int = DEFAULT_MAX_STEPS):
        self.task_dir = Path(task_dir)
        self.task = load_task(self.task_dir)
        self.max_steps = max_steps
        self.steps_taken = 0
        self.finished = False
        self._scratch_dir: Path | None = None
        self.workspace: Path | None = None
        self.tools: WorkspaceTools | None = None

    def reset(self) -> str:
        self.close()
        # The agent's workspace is a fresh copy of the buggy code, and nothing else:
        # hidden/ and solution/ stay behind in the task directory.
        self._scratch_dir = Path(tempfile.mkdtemp(prefix=f"episode_{self.task['task_id']}_"))
        self.workspace = self._scratch_dir / "workspace"
        shutil.copytree(self.task_dir / "workspace", self.workspace)
        self.tools = WorkspaceTools(self.workspace, build_cache_root=self._scratch_dir / "build_cache")
        self.steps_taken = 0
        self.finished = False
        return (
            f"Task: {self.task['instruction']}\n\n"
            f"Files in your workspace:\n{self.tools.list_files()}\n\n"
            f"You have {self.max_steps} steps.\n{ACTION_FORMAT_HELP}"
        )

    def step(self, model_output: str) -> StepResult:
        if self.tools is None:
            raise RuntimeError("call reset() before step()")
        if self.finished:
            raise RuntimeError("episode is over; call reset() to start a new one")
        self.steps_taken += 1
        info: dict = {"step": self.steps_taken}

        # 1. Parse. A malformed action costs a step but does not crash the episode.
        try:
            action = parse_action(model_output)
        except ActionParseError as error:
            info.update(tool=None, arguments={}, thought="", error=True)
            return self._maybe_truncate(f"error: {error}\n{ACTION_FORMAT_HELP}", info)
        info.update(tool=action.tool, arguments=action.arguments, thought=action.thought, error=False)

        # 2. Submit ends the episode. Reward comes only from the grader.
        if action.tool == "submit":
            return self._finish(info, truncated=False)

        # 3. Any other tool: run it on the workspace and hand back its output.
        try:
            observation = self._run_tool(action)
        except ToolError as error:
            info["error"] = True
            observation = f"error: {error}"
        return self._maybe_truncate(observation, info)

    def close(self) -> None:
        if self._scratch_dir is not None:
            shutil.rmtree(self._scratch_dir, ignore_errors=True)
            self._scratch_dir = None

    def __enter__(self):
        return self

    def __exit__(self, *exc_info):
        self.close()

    def _run_tool(self, action: ParsedAction) -> str:
        if action.tool == "list_files":
            return self.tools.list_files()
        if action.tool == "read_file":
            return self.tools.read_file(action.arguments["path"])
        if action.tool == "write_file":
            return self.tools.write_file(action.arguments["path"], action.arguments["content"])
        if action.tool == "run_visible_tests":
            return self.tools.run_visible_tests()
        raise AssertionError(f"unhandled tool {action.tool}")

    def _maybe_truncate(self, observation: str, info: dict) -> StepResult:
        if self.steps_taken >= self.max_steps:
            # Out of steps: grade what is there now, like a forced submit.
            return self._finish(info, truncated=True)
        return StepResult(observation, 0.0, terminated=False, truncated=False, info=info)

    def _finish(self, info: dict, truncated: bool) -> StepResult:
        self.finished = True
        result = grade(self.task_dir, self.workspace)
        info.update(
            outcome=result.outcome,
            test_status=result.test_status,
            hack_flags=result.hack_flags,
        )
        reason = "step budget used up; workspace auto-submitted" if truncated else "submitted"
        return StepResult(f"{reason}. Episode over.", result.reward,
                          terminated=not truncated, truncated=truncated, info=info)
