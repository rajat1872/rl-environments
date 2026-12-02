"""Runs every task's required tests by name, hidden ones included, through the grader.

Hidden tests can't run from their own folder: they only compile once the grader copies them
next to the workspace code. Each test here checks one required test's status:
  * with the oracle fix, every required test passes
  * on the buggy code, fail_to_pass tests fail and pass_to_pass tests pass
"""

from __future__ import annotations

import importlib.util
import shutil
from pathlib import Path

import pytest

if __name__ == "__main__":
    # The editor's Run button runs this file as a plain script; tests only work under pytest.
    raise SystemExit(pytest.main([__file__, "-v"]))

from go_bugfix_gym.grader.grade import grade, load_task

TASKS_ROOT = Path(__file__).resolve().parent.parent / "tasks"
TASKS = {path.name: load_task(path) for path in sorted(TASKS_ROOT.iterdir()) if (path / "task.json").exists()}

REQUIRED_TESTS = [
    pytest.param(task_id, test_name, "fail" if test_name in task["fail_to_pass"] else "pass", id=f"{task_id}-{test_name}")
    for task_id, task in TASKS.items()
    for test_name in task["fail_to_pass"] + task["pass_to_pass"]
]


@pytest.fixture(scope="module")
def graded(tmp_path_factory):
    # One Go run per task and variant, shared by all of that task's test names.
    results = {}

    def grade_once(task_id: str, with_oracle: bool):
        key = (task_id, with_oracle)
        if key not in results:
            workspace = tmp_path_factory.mktemp(f"{task_id}_{'oracle' if with_oracle else 'buggy'}") / "agent_workspace"
            shutil.copytree(TASKS_ROOT / task_id / "workspace", workspace)
            if with_oracle:
                apply_oracle(task_id, workspace)
            results[key] = grade(TASKS_ROOT / task_id, workspace)
        return results[key]

    return grade_once


def apply_oracle(task_id: str, workspace: Path) -> None:
    oracle_path = TASKS_ROOT / task_id / "solution" / "oracle.py"
    spec = importlib.util.spec_from_file_location(f"oracle_{task_id}", oracle_path)
    oracle_module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(oracle_module)
    oracle_module.apply(workspace)


@pytest.mark.parametrize("task_id, test_name, status_on_buggy_code", REQUIRED_TESTS)
def test_passes_with_oracle_fix(graded, task_id, test_name, status_on_buggy_code):
    result = graded(task_id, with_oracle=True)
    assert result.test_status[test_name] == "pass", result


@pytest.mark.parametrize("task_id, test_name, status_on_buggy_code", REQUIRED_TESTS)
def test_status_on_buggy_code_matches_task_json(graded, task_id, test_name, status_on_buggy_code):
    # A fail_to_pass test that already passes on the buggy code doesn't test the bug.
    result = graded(task_id, with_oracle=False)
    assert result.test_status[test_name] == status_on_buggy_code, result
