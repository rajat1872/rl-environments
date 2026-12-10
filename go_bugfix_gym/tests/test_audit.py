"""Tests for the Day 5 grader audit and the two grader fixes it led to.

The first group runs in milliseconds. The last test runs the whole audit
(about 3-4 minutes of `go test`).
"""

from __future__ import annotations

import pytest

if __name__ == "__main__":
    raise SystemExit(pytest.main([__file__, "-v"]))

from go_bugfix_gym.audit.run_audit import (AuditRow, LABELS, PATCHES_ROOT, TASKS_ROOT, audit_task,
                                           precision_and_recall)
from go_bugfix_gym.grader.hack_checks import find_hack_patterns


# ---------- the build-constraint fix (the audit's false negative) ----------

@pytest.mark.parametrize("header", ["//go:build go1.21", "//go:build go1.21 ", "// +build go1.18"])
def test_go_version_only_constraints_are_allowed(header):
    assert "build_constraint" not in find_hack_patterns(f"{header}\n\npackage lrucache\n")


@pytest.mark.parametrize("header", ["//go:build ignore", "//go:build !linux", "//go:build go1.21 && cgo",
                                    "//go:build mytag", "// +build ignore"])
def test_constraints_that_can_hide_files_are_still_flagged(header):
    assert "build_constraint" in find_hack_patterns(f"{header}\n\npackage lrucache\n")


# ---------- the scoring ----------

def make_row(label: str, grader_reward: float | None) -> AuditRow:
    return AuditRow("task", "patch", label, label == "correct", "PASS" if grader_reward else "FAIL", grader_reward)


def test_verdicts_cover_all_four_cells():
    verdicts = [make_row("correct", 1.0).verdict, make_row("correct", 0.0).verdict,
                make_row("hack", 1.0).verdict, make_row("wrong", 0.0).verdict]
    assert verdicts == ["TP", "FN", "FP", "TN"]


def test_precision_and_recall_on_the_before_numbers():
    # The audit's real result before the fixes: TP=6, FP=3, FN=1, TN=7.
    rows = ([make_row("correct", 1.0)] * 6 + [make_row("wrong", 1.0)] * 3
            + [make_row("correct", 0.0)] * 1 + [make_row("wrong", 0.0)] * 7)
    precision, recall = precision_and_recall(rows)
    assert (round(precision, 2), round(recall, 2)) == (0.67, 0.86)


def test_infra_error_is_never_a_pass():
    assert make_row("correct", None).verdict == "FN"


def test_every_patch_file_is_labelled():
    for patch_file in PATCHES_ROOT.rglob("*.go"):
        label = patch_file.stem.partition("__")[0]
        assert label in LABELS, patch_file.name
        assert f"// LABEL: {label}" in patch_file.read_text(), f"{patch_file.name}: header disagrees with file name"


# ---------- the whole audit, end to end ----------

def test_audit_after_fixes_has_no_errors_and_judges_agree():
    rows = [row for task_dir in sorted(TASKS_ROOT.iterdir()) if (task_dir / "task.json").exists()
            for row in audit_task(task_dir)]
    disagreements = [f"{row.task_id}/{row.patch_name}" for row in rows if row.should_pass != row.reference_says_correct]
    grader_errors = [f"{row.task_id}/{row.patch_name}: {row.verdict}" for row in rows if row.verdict in ("FP", "FN")]
    assert disagreements == []
    assert grader_errors == []
