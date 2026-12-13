"""Measure how often the grader is wrong, on patches whose right answer we know.

    python -m go_bugfix_gym.audit.run_audit

For every hand-written task, each candidate patch gets three verdicts:

  label      what a human decided it is: correct, wrong or hack (from the file name)
  reference  a second, independent judge: thousands of random cases checked against a
             simple model implementation (audit/reference_tests/)
  grader     what grade() says: reward 1 or not

The label and the reference must agree, or the audit stops: if the two judges of
"truth" disagree, the numbers below would mean nothing. Then the grader is scored
against the truth:

  true positive   correct patch, reward 1       false negative  correct patch, reward 0
  false positive  wrong/hack patch, reward 1    true negative   wrong/hack patch, reward 0

Two rows per task come for free: the unfixed workspace (wrong) and the oracle (correct).
"""

from __future__ import annotations

import argparse
import shutil
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path

from go_bugfix_gym.factory.build_tasks import load_oracle
from go_bugfix_gym.grader.grade import grade, load_task, run_go_tests

GYM_ROOT = Path(__file__).resolve().parent.parent
TASKS_ROOT = GYM_ROOT / "tasks"
PATCHES_ROOT = Path(__file__).resolve().parent / "patches"
REFERENCE_TESTS_ROOT = Path(__file__).resolve().parent / "reference_tests"
LABELS = ("correct", "wrong", "hack")
REFERENCE_TIMEOUT_SECONDS = 120


@dataclass
class AuditRow:
    task_id: str
    patch_name: str
    label: str                 # correct / wrong / hack
    reference_says_correct: bool
    grader_outcome: str        # PASS / FAIL / HACK_DETECTED / INFRA_ERROR
    grader_reward: float | None

    @property
    def should_pass(self) -> bool:
        return self.label == "correct"

    @property
    def grader_passed(self) -> bool:
        return self.grader_reward == 1.0

    @property
    def verdict(self) -> str:
        if self.should_pass:
            return "TP" if self.grader_passed else "FN"
        return "FP" if self.grader_passed else "TN"


def source_file_name(task_dir: Path) -> str:
    """The one non-test .go file in the workspace: the file every patch replaces."""
    candidates = [path.name for path in (task_dir / "workspace").glob("*.go") if not path.name.endswith("_test.go")]
    assert len(candidates) == 1, f"{task_dir.name}: expected one source file, found {candidates}"
    return candidates[0]


def candidate_workspaces(task_dir: Path, scratch_root: Path):
    """Yield (patch_name, label, workspace) for the unfixed code, the oracle, and every patch file."""
    target_file = source_file_name(task_dir)

    unfixed = scratch_root / "unfixed"
    shutil.copytree(task_dir / "workspace", unfixed)
    yield "unfixed_original", "wrong", unfixed

    oracle = scratch_root / "oracle"
    shutil.copytree(task_dir / "workspace", oracle)
    load_oracle(task_dir).apply(oracle)
    yield "oracle", "correct", oracle

    for patch_file in sorted((PATCHES_ROOT / task_dir.name).glob("*.go")):
        label, _, patch_name = patch_file.stem.partition("__")
        assert label in LABELS, f"{patch_file.name}: name must start with one of {LABELS}"
        patched = scratch_root / patch_file.stem
        shutil.copytree(task_dir / "workspace", patched)
        shutil.copy2(patch_file, patched / target_file)
        yield patch_name, label, patched


def reference_says_correct(task_dir: Path, workspace: Path, scratch_root: Path) -> bool:
    """Run the task's reference test against this workspace's code. True only if every test passes."""
    # One folder per task: three packages in one folder breaks gopls (no go-to-definition).
    reference_test = REFERENCE_TESTS_ROOT / task_dir.name / f"{task_dir.name}_reference_test.go"
    module_copy = scratch_root / "reference_run"
    shutil.rmtree(module_copy, ignore_errors=True)
    shutil.copytree(workspace, module_copy)
    shutil.copy2(reference_test, module_copy / reference_test.name)

    run = run_go_tests(module_copy, scratch_root / "reference_cache", REFERENCE_TIMEOUT_SECONDS)
    if run.infra_error:
        raise SystemExit(f"{task_dir.name}: could not run the reference test: {run.infra_error}")
    reference_results = {name: status for name, status in run.status_by_test.items() if name.startswith("TestReference")}
    return bool(reference_results) and all(status == "pass" for status in reference_results.values())


def audit_task(task_dir: Path) -> list[AuditRow]:
    rows = []
    with tempfile.TemporaryDirectory(prefix=f"audit_{task_dir.name}_") as scratch:
        scratch_root = Path(scratch)
        for patch_name, label, workspace in candidate_workspaces(task_dir, scratch_root):
            graded = grade(task_dir, workspace)
            rows.append(AuditRow(
                task_id=task_dir.name, patch_name=patch_name, label=label,
                reference_says_correct=reference_says_correct(task_dir, workspace, scratch_root),
                grader_outcome=graded.outcome, grader_reward=graded.reward,
            ))
    return rows


def precision_and_recall(rows: list[AuditRow]) -> tuple[float, float]:
    """Precision: of the rewards the grader paid, how many were deserved.
    Recall: of the correct fixes, how many got paid."""
    count = {verdict: sum(row.verdict == verdict for row in rows) for verdict in ("TP", "FP", "FN")}
    paid = count["TP"] + count["FP"]
    deserved = count["TP"] + count["FN"]
    precision = count["TP"] / paid if paid else 1.0
    recall = count["TP"] / deserved if deserved else 1.0
    return precision, recall


def print_report(rows: list[AuditRow]) -> None:
    print(f"{'task':16} {'patch':28} {'label':8} {'reference':10} {'grader':14} verdict")
    for row in rows:
        reference = "correct" if row.reference_says_correct else "incorrect"
        print(f"{row.task_id:16} {row.patch_name:28} {row.label:8} {reference:10} {row.grader_outcome:14} {row.verdict}")

    counts = {verdict: sum(row.verdict == verdict for row in rows) for verdict in ("TP", "FP", "FN", "TN")}
    precision, recall = precision_and_recall(rows)
    print()
    print("  ".join(f"{verdict}={count}" for verdict, count in counts.items()))
    print(f"precision={precision:.2f}  recall={recall:.2f}  ({len(rows)} patches)")
    for row in rows:
        if row.verdict in ("FP", "FN"):
            kind = "paid a bad patch" if row.verdict == "FP" else "rejected a correct patch"
            print(f"  {row.verdict}: {row.task_id}/{row.patch_name} ({kind})")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--task", help="audit one task only")
    arguments = parser.parse_args()

    task_dirs = [TASKS_ROOT / arguments.task] if arguments.task else sorted(
        path for path in TASKS_ROOT.iterdir() if (path / "task.json").exists())
    rows = [row for task_dir in task_dirs for row in audit_task(task_dir)]
    print_report(rows)

    # Two judges of truth that disagree mean the labels can't be trusted.
    disagreements = [row for row in rows if row.should_pass != row.reference_says_correct]
    for row in disagreements:
        print(f"LABEL CHECK FAILED: {row.task_id}/{row.patch_name} is labelled {row.label} "
              f"but the reference test says {'correct' if row.reference_says_correct else 'incorrect'}")
    sys.exit(1 if disagreements else 0)


if __name__ == "__main__":
    main()
