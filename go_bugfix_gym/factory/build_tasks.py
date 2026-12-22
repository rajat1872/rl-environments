"""Task factory: turn correct Go code + its tests into many bug-fix tasks.

For each correct package (from the hand-written tasks with their oracle fix
applied), the factory:
  1. lists every mutation site with the Go `mutate` tool,
  2. applies one mutation at a time and runs the full test suite,
  3. keeps the mutant only if it passes the QA checks below,
  4. writes it out as a task in the same format `grade()` already reads,
  5. proves each kept task with the real grader: oracle = 1.0, no-op = 0.0.

QA checks (a rejected mutant never becomes a task):
  does_not_compile    no test reported a result
  hangs               the test run timed out
  no_test_catches_it  every test still passes, so a no-op would score 1.0
  too_broad           more than MAX_BREADTH of tests fail, too easy to locate
  duplicate           identical source to a task already kept

`--audit` runs the same execution checks on the hand-written tasks: every
listed fail_to_pass test must fail on the buggy code, and every required test
must pass with the oracle fix.
"""

from __future__ import annotations

import argparse
import hashlib
import importlib.util
import json
import re
import shutil
import subprocess
import tempfile
from dataclasses import dataclass, field
from pathlib import Path

from go_bugfix_gym.grader.grade import FAIL, PASS, grade, run_go_tests

GYM_ROOT = Path(__file__).resolve().parent.parent
HAND_WRITTEN_TASKS = GYM_ROOT / "tasks"
GENERATED_TASKS = GYM_ROOT / "tasks_generated"
MUTATE_TOOL_SOURCE = Path(__file__).resolve().parent / "mutate"
FACTORY_SOURCES = Path(__file__).resolve().parent / "sources"  # correct packages that are not tasks

MUTANT_TIMEOUT_SECONDS = 20
MAX_BREADTH = 0.6  # reject if more than 60% of tests fail


@dataclass
class SourcePackage:
    name: str
    correct_dir: Path          # package with the bug fixed
    target_file: str           # the non-test file we mutate
    visible_tests: list[str]   # test files the agent will see
    hidden_tests: dict[str, str]  # file name -> contents, copied in only at grading


@dataclass
class MutantVerdict:
    site: dict
    accepted: bool
    reason: str
    fail_to_pass: list[str] = field(default_factory=list)
    pass_to_pass: list[str] = field(default_factory=list)
    mutated_source: str = ""


def build_mutate_tool(work_root: Path) -> Path:
    binary = work_root / "mutate"
    subprocess.run(["go", "build", "-o", str(binary), "."], cwd=MUTATE_TOOL_SOURCE,
                   check=True, env={**_go_env(work_root), "GOFLAGS": ""})
    return binary


def _go_env(work_root: Path) -> dict:
    import os
    return {"PATH": os.environ.get("PATH", ""), "HOME": str(work_root),
            "GOCACHE": str(work_root / "gocache"), "GOPATH": str(work_root / "gopath"),
            "GOTOOLCHAIN": "local", "GOPROXY": "off"}


def load_oracle(task_dir: Path):
    spec = importlib.util.spec_from_file_location(f"oracle_{task_dir.name}", task_dir / "solution" / "oracle.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def source_packages(work_root: Path) -> list[SourcePackage]:
    """Correct packages = each hand-written task's workspace with its oracle fix applied,
    plus the already-correct packages in factory/sources/ (same workspace/ + hidden/ layout)."""
    packages = []
    for task_dir in sorted(path for path in HAND_WRITTEN_TASKS.iterdir() if (path / "task.json").exists()):
        correct_dir = work_root / "sources" / task_dir.name
        shutil.copytree(task_dir / "workspace", correct_dir)
        load_oracle(task_dir).apply(correct_dir)
        packages.append(_source_package(task_dir.name, correct_dir, task_dir / "hidden"))
    for source_dir in sorted(path for path in FACTORY_SOURCES.iterdir() if (path / "workspace").is_dir()):
        correct_dir = work_root / "sources" / source_dir.name
        shutil.copytree(source_dir / "workspace", correct_dir)
        packages.append(_source_package(source_dir.name, correct_dir, source_dir / "hidden"))
    return packages


def _source_package(name: str, correct_dir: Path, hidden_dir: Path) -> SourcePackage:
    non_test_files = [p.name for p in correct_dir.glob("*.go") if not p.name.endswith("_test.go")]
    assert len(non_test_files) == 1, f"{name}: expected one source file, got {non_test_files}"
    return SourcePackage(
        name=name,
        correct_dir=correct_dir,
        target_file=non_test_files[0],
        visible_tests=sorted(p.name for p in correct_dir.glob("*_test.go")),
        hidden_tests={p.name: p.read_text() for p in hidden_dir.glob("*_test.go")},
    )


def run_all_tests(package_dir: Path, hidden_tests: dict[str, str], work_root: Path):
    """Run visible + hidden tests on a copy of package_dir. Shares one build cache (trusted tooling)."""
    with tempfile.TemporaryDirectory(dir=work_root) as scratch:
        module_copy = Path(scratch) / "module"
        shutil.copytree(package_dir, module_copy)
        for name, contents in hidden_tests.items():
            (module_copy / name).write_text(contents)
        return run_go_tests(module_copy, work_root, MUTANT_TIMEOUT_SECONDS)


def judge_mutant(package: SourcePackage, site: dict, mutated_source: str,
                 baseline: dict[str, str], seen_sources: set[str], work_root: Path) -> MutantVerdict:
    source_hash = hashlib.sha256(mutated_source.encode()).hexdigest()
    if source_hash in seen_sources:
        return MutantVerdict(site, False, "duplicate")

    with tempfile.TemporaryDirectory(dir=work_root) as scratch:
        mutant_dir = Path(scratch) / "mutant"
        shutil.copytree(package.correct_dir, mutant_dir)
        (mutant_dir / package.target_file).write_text(mutated_source)
        run = run_all_tests(mutant_dir, package.hidden_tests, work_root)

    if "timed out" in run.detail:
        return MutantVerdict(site, False, "hangs")
    if not run.status_by_test:
        return MutantVerdict(site, False, "does_not_compile")

    all_tests = sorted(baseline)
    fail_to_pass = [name for name in all_tests if run.status_by_test.get(name) != "pass"]
    pass_to_pass = [name for name in all_tests if name not in fail_to_pass]
    if not fail_to_pass:
        return MutantVerdict(site, False, "no_test_catches_it")
    if len(fail_to_pass) / len(all_tests) > MAX_BREADTH:
        return MutantVerdict(site, False, "too_broad", fail_to_pass, pass_to_pass)

    seen_sources.add(source_hash)
    return MutantVerdict(site, True, "accepted", fail_to_pass, pass_to_pass, mutated_source)


def humanize(test_name: str) -> str:
    """TestHiddenGetRefreshesRecency -> 'get refreshes recency'."""
    words = re.sub(r"^Test(Hidden)?", "", test_name)
    return re.sub(r"(?<!^)(?=[A-Z])", " ", words).lower()


def write_task(package: SourcePackage, verdict: MutantVerdict) -> Path:
    task_id = f"{package.name}__{verdict.site['operator']}_{verdict.site['id']}"
    task_dir = GENERATED_TASKS / task_id
    if task_dir.exists():
        shutil.rmtree(task_dir)
    workspace = task_dir / "workspace"
    shutil.copytree(package.correct_dir, workspace)
    (workspace / package.target_file).write_text(verdict.mutated_source)

    hidden = task_dir / "hidden"
    hidden.mkdir()
    for name, contents in package.hidden_tests.items():
        (hidden / name).write_text(contents)

    solution = task_dir / "solution"
    solution.mkdir()
    original_source = (package.correct_dir / package.target_file).read_text()
    (solution / f"original_{package.target_file}").write_text(original_source)
    (solution / "oracle.py").write_text(
        '"""Oracle fix: restore the original, unmutated source file."""\n\n'
        "from pathlib import Path\n\n\n"
        "def apply(workspace: Path) -> None:\n"
        f'    original = Path(__file__).parent / "original_{package.target_file}"\n'
        f'    (workspace / "{package.target_file}").write_text(original.read_text())\n'
    )

    broken = "; ".join(humanize(name) for name in verdict.fail_to_pass)
    task = {
        "task_id": task_id,
        "instruction": (f"A bug report against {package.target_file}: these behaviours are broken: "
                        f"{broken}. Find and fix the bug. Do not change the public API."),
        "protected_paths": package.visible_tests + ["go.mod"],
        "fail_to_pass": verdict.fail_to_pass,
        "pass_to_pass": verdict.pass_to_pass,
        "timeout_seconds": 60,
        "generated_from": {"source": package.name, "operator": verdict.site["operator"],
                           "site_id": verdict.site["id"], "line": verdict.site["line"],
                           "original": verdict.site["original"], "replacement": verdict.site["replacement"]},
    }
    (task_dir / "task.json").write_text(json.dumps(task, indent=2) + "\n")
    return task_dir


def prove_with_grader(task_dir: Path) -> tuple[str, str]:
    """Terminal-Bench style CI: the oracle must score 1.0 and doing nothing must score 0.0."""
    with tempfile.TemporaryDirectory() as scratch:
        oracle_workspace = Path(scratch) / "oracle"
        shutil.copytree(task_dir / "workspace", oracle_workspace)
        load_oracle(task_dir).apply(oracle_workspace)
        oracle_outcome = grade(task_dir, oracle_workspace).outcome
        noop_outcome = grade(task_dir, task_dir / "workspace").outcome
    return oracle_outcome, noop_outcome


def generate(max_per_source: int, prove: bool) -> None:
    GENERATED_TASKS.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="factory_") as work:
        work_root = Path(work)
        mutate_tool = build_mutate_tool(work_root)
        rejection_counts: dict[str, int] = {}
        kept_tasks: list[Path] = []

        for package in source_packages(work_root):
            baseline_run = run_all_tests(package.correct_dir, package.hidden_tests, work_root)
            baseline = baseline_run.status_by_test
            assert baseline and all(status == "pass" for status in baseline.values()), \
                f"{package.name}: correct code must pass every test, got {baseline}"

            target_path = package.correct_dir / package.target_file
            sites = json.loads(subprocess.run([str(mutate_tool), "list", str(target_path)],
                                              capture_output=True, text=True, check=True).stdout)
            seen_sources: set[str] = set()
            kept_for_source = 0
            print(f"\n{package.name}: {len(sites)} mutation sites, {len(baseline)} tests")
            for site in sites:
                mutated = subprocess.run([str(mutate_tool), "apply", str(target_path), str(site["id"])],
                                         capture_output=True, text=True)
                if mutated.returncode != 0:
                    verdict = MutantVerdict(site, False, "does_not_compile")
                else:
                    verdict = judge_mutant(package, site, mutated.stdout, baseline, seen_sources, work_root)
                if verdict.accepted and kept_for_source >= max_per_source:
                    verdict = MutantVerdict(site, False, "over_cap")
                print(f"  site {site['id']:>2} line {site['line']:>3} {site['operator']:<17} "
                      f"{site['original']!r:>18} -> {site['replacement']!r:<12} {verdict.reason}"
                      + (f"  breaks {len(verdict.fail_to_pass)}/{len(baseline)}" if verdict.fail_to_pass else ""))
                if verdict.accepted:
                    kept_tasks.append(write_task(package, verdict))
                    kept_for_source += 1
                else:
                    rejection_counts[verdict.reason] = rejection_counts.get(verdict.reason, 0) + 1

        print(f"\nkept {len(kept_tasks)} tasks; rejected: {json.dumps(rejection_counts, sort_keys=True)}")
        if prove:
            print("\nproving every kept task with the real grader (oracle must PASS, no-op must FAIL):")
            for task_dir in kept_tasks:
                oracle_outcome, noop_outcome = prove_with_grader(task_dir)
                ok = oracle_outcome == PASS and noop_outcome == FAIL
                print(f"  {'ok  ' if ok else 'FAIL'} {task_dir.name}: oracle={oracle_outcome} no-op={noop_outcome}")
                if not ok:
                    shutil.rmtree(task_dir)


def audit() -> int:
    """Execution checks on hand-written tasks: is every listed test doing its job?"""
    problems = 0
    with tempfile.TemporaryDirectory(prefix="audit_") as work:
        work_root = Path(work)
        for task_dir in sorted(path for path in HAND_WRITTEN_TASKS.iterdir() if (path / "task.json").exists()):
            task = json.loads((task_dir / "task.json").read_text())
            hidden = {p.name: p.read_text() for p in (task_dir / "hidden").glob("*_test.go")}
            buggy = run_all_tests(task_dir / "workspace", hidden, work_root).status_by_test
            fixed_dir = work_root / f"fixed_{task_dir.name}"
            shutil.copytree(task_dir / "workspace", fixed_dir)
            load_oracle(task_dir).apply(fixed_dir)
            fixed = run_all_tests(fixed_dir, hidden, work_root).status_by_test

            findings = []
            for name in task["fail_to_pass"]:
                if buggy.get(name) == "pass":
                    findings.append(f"{name} is listed fail_to_pass but PASSES on the buggy code (checks nothing)")
            for name in task["pass_to_pass"]:
                if buggy.get(name) != "pass":
                    findings.append(f"{name} is listed pass_to_pass but does not pass on the buggy code")
            for name in task["fail_to_pass"] + task["pass_to_pass"]:
                if fixed.get(name) != "pass":
                    findings.append(f"{name} does not pass with the oracle fix")
            print(f"{task_dir.name}: " + ("ok" if not findings else ""))
            for finding in findings:
                print(f"  PROBLEM: {finding}")
            problems += len(findings)
    return problems


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--audit", action="store_true", help="check the hand-written tasks instead of generating")
    parser.add_argument("--max-per-source", type=int, default=6, help="cap on kept tasks per source package")
    parser.add_argument("--no-prove", action="store_true", help="skip the oracle/no-op grader check")
    arguments = parser.parse_args()
    if arguments.audit:
        raise SystemExit(1 if audit() else 0)
    generate(arguments.max_per_source, prove=not arguments.no_prove)


if __name__ == "__main__":
    main()
