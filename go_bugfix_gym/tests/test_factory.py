"""Tests for the task factory: the mutator, the QA labels and the generated tasks."""

from __future__ import annotations

import json
import subprocess
from pathlib import Path

import pytest

if __name__ == "__main__":
    # The editor's Run button runs this file as a plain script; tests only work under pytest.
    raise SystemExit(pytest.main([__file__, "-v"]))

from go_bugfix_gym.factory.build_tasks import GENERATED_TASKS, build_mutate_tool, humanize

SAMPLE_SOURCE = """package sample

func Clamp(value, limit int) int {
	if value > limit {
		return limit
	}
	record(value + 1)
	return value
}

func record(int) {}
"""


@pytest.fixture(scope="module")
def mutate_tool(tmp_path_factory) -> Path:
    return build_mutate_tool(tmp_path_factory.mktemp("mutate_build"))


@pytest.fixture
def sample_file(tmp_path) -> Path:
    path = tmp_path / "sample.go"
    path.write_text(SAMPLE_SOURCE)
    return path


def list_sites(mutate_tool: Path, path: Path) -> list[dict]:
    result = subprocess.run([str(mutate_tool), "list", str(path)], capture_output=True, text=True, check=True)
    return json.loads(result.stdout)


def apply_site(mutate_tool: Path, path: Path, site_id: int) -> str:
    result = subprocess.run([str(mutate_tool), "apply", str(path), str(site_id)],
                            capture_output=True, text=True, check=True)
    return result.stdout


def test_every_operator_finds_its_site(mutate_tool, sample_file):
    operators = {site["operator"] for site in list_sites(mutate_tool, sample_file)}
    assert operators == {"flip_comparison", "swap_arithmetic", "negate_condition", "off_by_one", "delete_call"}


def test_site_ids_are_stable_across_runs(mutate_tool, sample_file):
    assert list_sites(mutate_tool, sample_file) == list_sites(mutate_tool, sample_file)


@pytest.mark.parametrize("operator, must_contain, must_not_contain", [
    ("flip_comparison", "value >= limit", "value > limit"),
    ("swap_arithmetic", "value - 1", "value + 1"),
    ("negate_condition", "if !(value > limit)", None),
    ("off_by_one", "value + 2", None),
    ("delete_call", "return value", "record(value"),
])
def test_each_operator_changes_exactly_its_token(mutate_tool, sample_file, operator, must_contain, must_not_contain):
    site = next(site for site in list_sites(mutate_tool, sample_file) if site["operator"] == operator)
    mutated = apply_site(mutate_tool, sample_file, site["id"])
    assert must_contain in mutated
    if must_not_contain:
        assert must_not_contain not in mutated


def test_apply_with_unknown_site_fails_loudly(mutate_tool, sample_file):
    result = subprocess.run([str(mutate_tool), "apply", str(sample_file), "999"], capture_output=True, text=True)
    assert result.returncode != 0
    assert "no site with id 999" in result.stderr


def test_humanize_turns_test_names_into_report_text():
    assert humanize("TestHiddenGetRefreshesRecency") == "get refreshes recency"
    assert humanize("TestBurstUpToCapacity") == "burst up to capacity"


GENERATED = sorted(path for path in GENERATED_TASKS.glob("*") if (path / "task.json").exists())


@pytest.mark.parametrize("task_dir", GENERATED, ids=[path.name for path in GENERATED])
def test_generated_task_is_well_formed(task_dir):
    task = json.loads((task_dir / "task.json").read_text())
    assert task["fail_to_pass"], "a task nobody can fail is free reward"
    assert not set(task["fail_to_pass"]) & set(task["pass_to_pass"])
    for relative_path in task["protected_paths"]:
        assert (task_dir / "workspace" / relative_path).exists()
    assert (task_dir / "solution" / "oracle.py").exists()
    assert list((task_dir / "hidden").glob("*_test.go"))
