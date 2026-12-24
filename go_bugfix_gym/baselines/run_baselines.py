"""Baselines: every policy x every task x k samples, then one results table.

The table answers three questions a team asks before training on an environment:
  1. How good are today's models out of the box? (pass@1 per policy)
  2. How reliable are they? (pass^k: did ALL k attempts work, the tau-bench metric)
  3. Which tasks are worth training on? (difficulty buckets by solve rate: a task
     every model always solves, or none ever solves, gives GRPO no signal, Day 2)

Policies (one --policies entry each):
  noop, wandering, replay_known_fix   scripted plumbing references (no model)
  coin_flip:<p>                        scripted, succeeds with probability p
  model:<name>                         a real model via any OpenAI-compatible API;
                                       reads BASELINE_BASE_URL and BASELINE_API_KEY

    # run (appends to the file and skips rollouts already in it, so a long run can resume)
    python -m go_bugfix_gym.baselines.run_baselines run --policies noop coin_flip:0.5 --samples 4 \\
        --out go_bugfix_gym/baselines/results/rollouts.jsonl
    # report
    python -m go_bugfix_gym.baselines.run_baselines report go_bugfix_gym/baselines/results/rollouts.jsonl \\
        --markdown go_bugfix_gym/baselines/results/RESULTS.md
"""

from __future__ import annotations

import argparse
import json
import os
import random
import tempfile
from collections import defaultdict
from pathlib import Path

from go_bugfix_gym.harness.env import DEFAULT_MAX_STEPS
from go_bugfix_gym.harness.policies import CoinFlipPolicy, NoOpPolicy, ReplayKnownFixPolicy, WanderingPolicy
from go_bugfix_gym.harness.run_episode import all_tasks, find_task
from go_bugfix_gym.harness.trajectory import run_episode
from go_bugfix_gym.metrics.pass_at_k import summarize

from .chat_model_policy import ChatModelPolicy, ModelCallError

SCRIPTED_POLICIES = {"noop", "wandering", "replay_known_fix"}


# ---------------------------------------------------------------- policies

def make_baseline_policy(spec: str, task_dir: Path, rng: random.Random, environment=os.environ):
    """Turn one --policies entry into a fresh policy for one episode (fresh chat history too)."""
    if spec == "noop":
        return NoOpPolicy()
    if spec == "wandering":
        return WanderingPolicy()
    if spec == "replay_known_fix":
        return ReplayKnownFixPolicy(task_dir)
    if spec.startswith("coin_flip:"):
        return CoinFlipPolicy(task_dir, float(spec.split(":", 1)[1]), rng)
    if spec.startswith("model:"):
        missing = [name for name in ("BASELINE_BASE_URL", "BASELINE_API_KEY") if not environment.get(name)]
        if missing:
            raise SystemExit(f"{spec} needs {', '.join(missing)} set in the environment")
        return ChatModelPolicy(spec.split(":", 1)[1], environment["BASELINE_BASE_URL"], environment["BASELINE_API_KEY"])
    raise SystemExit(f"unknown policy {spec!r}")


# ---------------------------------------------------------------- run

def run(policy_specs: list[str], task_dirs: list[Path], samples: int, out_path: Path,
        max_steps: int = DEFAULT_MAX_STEPS, seed: int = 0, make_policy=make_baseline_policy) -> list[dict]:
    """Run every (policy, task, sample) not already in out_path and append one row per rollout."""
    out_path.parent.mkdir(parents=True, exist_ok=True)
    done = {(row["policy"], row["task_id"], row["sample"]) for row in read_rows(out_path)}
    rng = random.Random(seed)
    new_rows = []
    with tempfile.TemporaryDirectory(prefix="baselines_") as trajectory_root, out_path.open("a") as out_file:
        for spec in policy_specs:
            for task_dir in task_dirs:
                for sample_index in range(samples):
                    task_id = task_dir.name
                    if (spec, task_id, sample_index) in done:
                        continue
                    policy = make_policy(spec, task_dir, rng)
                    episode_dir = Path(trajectory_root) / spec.replace(":", "_").replace("/", "_") / str(sample_index)
                    try:
                        summary = run_episode(task_dir, policy, episode_dir, max_steps)
                        row = {"outcome": summary.outcome, "reward": summary.reward,
                               "steps": summary.steps, "truncated": summary.truncated}
                    except ModelCallError as error:
                        # The API broke, not the model's answer: drop it like an infra error.
                        row = {"outcome": "MODEL_ERROR", "reward": None, "steps": None,
                               "truncated": False, "detail": str(error)}
                    row = {"policy": spec, "task_id": task_id, "sample": sample_index, **row}
                    out_file.write(json.dumps(row) + "\n")
                    out_file.flush()
                    new_rows.append(row)
                    reward_text = "None" if row["reward"] is None else f"{row['reward']:.1f}"
                    print(f"{spec:28} {task_id:40} sample {sample_index}  {row['outcome']:14} {reward_text:>5}", flush=True)
    return new_rows


def read_rows(path: Path) -> list[dict]:
    if not path.exists():
        return []
    return [json.loads(line) for line in path.read_text().splitlines() if line.strip()]


# ---------------------------------------------------------------- difficulty

def difficulty_bucket(solve_rate: float) -> str:
    """Bucket a task by the fraction of graded attempts that passed."""
    if solve_rate == 0.0:
        return "unsolved"           # no signal for GRPO: every group is all-0
    if solve_rate == 1.0:
        return "always solved"      # no signal either: every group is all-1
    if solve_rate <= 1 / 3:
        return "hard"
    if solve_rate < 2 / 3:
        return "medium"
    return "easy"


BUCKET_ORDER = ["unsolved", "hard", "medium", "easy", "always solved"]


def solve_rates(rows: list[dict]) -> dict[str, tuple[int, int]]:
    """task -> (correct, graded). Rollouts with reward None are left out, never counted as fails."""
    counts: dict[str, list[int]] = defaultdict(lambda: [0, 0])
    for row in rows:
        if row["reward"] is None:
            continue
        counts[row["task_id"]][0] += int(row["reward"] == 1.0)
        counts[row["task_id"]][1] += 1
    return {task_id: (correct, graded) for task_id, (correct, graded) in counts.items()}


# ---------------------------------------------------------------- report

def build_report(rows: list[dict]) -> dict:
    rows_by_policy: dict[str, list[dict]] = defaultdict(list)
    for row in rows:
        rows_by_policy[row["policy"]].append(row)

    policies = {}
    for policy, policy_rows in rows_by_policy.items():
        graded = [row for row in policy_rows if row["reward"] is not None]
        if not graded:
            policies[policy] = {"rollouts": len(policy_rows), "dropped": len(policy_rows), "metrics": {}, "k": None}
            continue
        per_task_samples = [graded_count for _, graded_count in solve_rates(graded).values()]
        largest_k = min(per_task_samples)
        summary = summarize(graded, ks=sorted({1, largest_k}))
        steps = [row["steps"] for row in graded if row["steps"] is not None]
        policies[policy] = {
            "rollouts": len(policy_rows), "dropped": len(policy_rows) - len(graded), "k": largest_k,
            "tasks": summary["tasks"], "metrics": summary["mean"],
            "mean_steps": sum(steps) / len(steps) if steps else None,
        }

    # Difficulty comes from real models only: a scripted policy's solve rate says nothing about the task.
    model_rows = [row for row in rows if row["policy"].startswith("model:")]
    task_rates = solve_rates(model_rows)
    buckets: dict[str, list[str]] = {bucket: [] for bucket in BUCKET_ORDER}
    for task_id, (correct, graded) in sorted(task_rates.items()):
        buckets[difficulty_bucket(correct / graded)].append(task_id)

    per_task = defaultdict(dict)
    for policy, policy_rows in rows_by_policy.items():
        for task_id, (correct, graded) in solve_rates(policy_rows).items():
            per_task[task_id][policy] = (correct, graded)
    return {"policies": policies, "buckets": buckets, "per_task": dict(per_task),
            "difficulty_source": sorted({row["policy"] for row in model_rows})}


def render_markdown(report: dict) -> str:
    lines = ["# Baseline results", "", "Generated by `python -m go_bugfix_gym.baselines.run_baselines report`.", "",
             "## Policies", "",
             "| policy | tasks | rollouts | dropped (infra / API) | k | pass@1 | pass@k | pass^k | mean steps |",
             "|---|---|---|---|---|---|---|---|---|"]
    for policy, entry in sorted(report["policies"].items()):
        metrics, k = entry["metrics"], entry["k"]
        if not metrics:
            lines.append(f"| `{policy}` | - | {entry['rollouts']} | {entry['dropped']} | - | - | - | - | - |")
            continue
        steps = "-" if entry["mean_steps"] is None else f"{entry['mean_steps']:.1f}"
        lines.append(f"| `{policy}` | {entry['tasks']} | {entry['rollouts']} | {entry['dropped']} | {k} | "
                     f"{metrics['pass@1']:.3f} | {metrics[f'pass@{k}']:.3f} | {metrics[f'pass^{k}']:.3f} | {steps} |")

    policies = sorted(report["policies"])
    lines += ["", "## Per task (passed / graded)", "", "| task | " + " | ".join(f"`{p}`" for p in policies) + " |",
              "|---|" + "---|" * len(policies)]
    for task_id in sorted(report["per_task"]):
        cells = []
        for policy in policies:
            correct_graded = report["per_task"][task_id].get(policy)
            cells.append("-" if correct_graded is None else f"{correct_graded[0]}/{correct_graded[1]}")
        lines.append(f"| {task_id} | " + " | ".join(cells) + " |")

    lines += ["", "## Difficulty buckets", ""]
    if not report["difficulty_source"]:
        lines.append("No `model:` rollouts yet, so no buckets: scripted policies say nothing about difficulty.")
    else:
        lines.append("From: " + ", ".join(f"`{p}`" for p in report["difficulty_source"])
                     + ". Only `hard`, `medium` and `easy` tasks give GRPO a learning signal.")
        lines += ["", "| bucket | tasks | ids |", "|---|---|---|"]
        for bucket in BUCKET_ORDER:
            task_ids = report["buckets"][bucket]
            lines.append(f"| {bucket} | {len(task_ids)} | {', '.join(task_ids) or '-'} |")
    return "\n".join(lines) + "\n"


# ---------------------------------------------------------------- cli

def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    commands = parser.add_subparsers(dest="command", required=True)

    run_parser = commands.add_parser("run")
    run_parser.add_argument("--policies", nargs="+", required=True)
    run_parser.add_argument("--samples", type=int, default=4)
    run_parser.add_argument("--tasks", nargs="+", help="task ids (default: every task)")
    run_parser.add_argument("--out", type=Path, required=True)
    run_parser.add_argument("--max-steps", type=int, default=DEFAULT_MAX_STEPS)
    run_parser.add_argument("--seed", type=int, default=0)

    report_parser = commands.add_parser("report")
    report_parser.add_argument("results", type=Path)
    report_parser.add_argument("--markdown", type=Path, help="also write the table here")

    args = parser.parse_args()
    if args.command == "run":
        task_dirs = [find_task(task_id) for task_id in args.tasks] if args.tasks else all_tasks()
        run(args.policies, task_dirs, args.samples, args.out, args.max_steps, args.seed)
        return
    markdown = render_markdown(build_report(read_rows(args.results)))
    print(markdown)
    if args.markdown:
        args.markdown.write_text(markdown)


if __name__ == "__main__":
    main()
