"""pass@k and pass^k from repeated rollouts.

For one task, sample n attempts and count c that scored 1.0. Then for any k <= n:

  pass@k  = chance that at least one of k attempts succeeds  = 1 - C(n-c, k) / C(n, k)
  pass^k  = chance that all k attempts succeed               =     C(c, k)   / C(n, k)

Both are the unbiased estimators: they average over every way of picking k of the n
attempts instead of only looking at the first k. pass@k rewards a policy that can
solve a task sometimes (good for best-of-k with a verifier). pass^k rewards one that
solves it every time (what a user re-running an agent actually feels).

Task scores are averaged with every task weighted equally. Rollouts with reward None
(infra errors) are dropped, never counted as failures.

    python -m go_bugfix_gym.metrics.pass_at_k --results rollouts.jsonl --k 1 2 4 8
    python -m go_bugfix_gym.metrics.pass_at_k --sample 4 --success-rate 0.3 0.8 --tasks lru_cache merge_intervals token_bucket
"""

from __future__ import annotations

import argparse
import json
import random
import tempfile
from collections import defaultdict
from math import comb
from pathlib import Path


def pass_at_k(num_samples: int, num_correct: int, k: int) -> float:
    _check(num_samples, num_correct, k)
    return 1.0 - comb(num_samples - num_correct, k) / comb(num_samples, k)


def pass_hat_k(num_samples: int, num_correct: int, k: int) -> float:
    _check(num_samples, num_correct, k)
    return comb(num_correct, k) / comb(num_samples, k)


def _check(num_samples: int, num_correct: int, k: int) -> None:
    if not 0 <= num_correct <= num_samples:
        raise ValueError(f"need 0 <= correct <= samples, got correct={num_correct} samples={num_samples}")
    if not 1 <= k <= num_samples:
        raise ValueError(f"need 1 <= k <= samples, got k={k} samples={num_samples}")


def summarize(rows: list[dict], ks: list[int]) -> dict:
    """rows: one dict per rollout with "task_id" and "reward" (1.0, 0.0 or None)."""
    counts: dict[str, list[int]] = defaultdict(lambda: [0, 0])  # task -> [samples, correct]
    dropped_infra = 0
    for row in rows:
        if row["reward"] is None:
            dropped_infra += 1
            continue
        counts[row["task_id"]][0] += 1
        counts[row["task_id"]][1] += int(row["reward"] == 1.0)

    smallest_sample = min(samples for samples, _ in counts.values())
    usable_ks = [k for k in ks if k <= smallest_sample]
    per_task = {
        task_id: {"samples": samples, "correct": correct,
                  **{f"pass@{k}": pass_at_k(samples, correct, k) for k in usable_ks},
                  **{f"pass^{k}": pass_hat_k(samples, correct, k) for k in usable_ks}}
        for task_id, (samples, correct) in sorted(counts.items())
    }
    mean = {name: sum(task[name] for task in per_task.values()) / len(per_task)
            for name in next(iter(per_task.values())) if name.startswith("pass")}
    return {"tasks": len(per_task), "dropped_infra": dropped_infra, "skipped_ks": sorted(set(ks) - set(usable_ks)),
            "mean": mean, "per_task": per_task}


def sample_rollouts(samples_per_task: int, success_rate: float, seed: int, task_ids: list[str] | None) -> list[dict]:
    """Run the coin-flip policy through the real harness and grader. A demo policy, not a model."""
    from go_bugfix_gym.harness.policies import CoinFlipPolicy
    from go_bugfix_gym.harness.run_episode import all_tasks, find_task
    from go_bugfix_gym.harness.trajectory import run_episode

    rng = random.Random(seed)
    rows = []
    task_dirs = [find_task(task_id) for task_id in task_ids] if task_ids else all_tasks()
    with tempfile.TemporaryDirectory(prefix="pass_at_k_") as trajectory_root:
        for task_dir in task_dirs:
            for sample_index in range(samples_per_task):
                policy = CoinFlipPolicy(task_dir, success_rate, rng)
                summary = run_episode(task_dir, policy, Path(trajectory_root) / f"sample_{sample_index}")
                rows.append({"task_id": summary.task_id, "policy": policy.name, "reward": summary.reward})
    return rows


def print_table(title: str, summary: dict) -> None:
    print(f"\n{title}: {summary['tasks']} tasks, {summary['dropped_infra']} infra rollouts dropped")
    names = list(summary["mean"])
    print("  " + "  ".join(f"{name:>8}" for name in names))
    print("  " + "  ".join(f"{summary['mean'][name]:>8.3f}" for name in names))
    if summary["skipped_ks"]:
        print(f"  (k={summary['skipped_ks']} skipped: some task has fewer samples than k)")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--results", type=Path, help="JSONL, one rollout per line with task_id and reward")
    parser.add_argument("--sample", type=int, metavar="N", help="instead: run N coin-flip rollouts per task")
    parser.add_argument("--success-rate", type=float, nargs="+", default=[0.5])
    parser.add_argument("--k", type=int, nargs="+", default=[1, 2, 4, 8])
    parser.add_argument("--tasks", nargs="+", help="with --sample: task ids (default: all 15)")
    parser.add_argument("--seed", type=int, default=0)
    parser.add_argument("--out", type=Path, help="with --sample: also save the rollouts here")
    args = parser.parse_args()

    if args.results:
        rows = [json.loads(line) for line in args.results.read_text().splitlines() if line.strip()]
        # One table per policy: mixing two policies' rollouts on a task would blend their success rates.
        rows_by_policy = defaultdict(list)
        for row in rows:
            rows_by_policy[row.get("policy", "all rollouts")].append(row)
        for policy_name, policy_rows in sorted(rows_by_policy.items()):
            print_table(f"{args.results} [{policy_name}]", summarize(policy_rows, args.k))
        return
    if not args.sample:
        parser.error("give --results or --sample")

    all_rows = []
    for success_rate in args.success_rate:
        rows = sample_rollouts(args.sample, success_rate, args.seed, args.tasks)
        all_rows += rows
        print_table(f"coin-flip policy, success rate {success_rate}, {args.sample} samples per task",
                    summarize(rows, args.k))
    if args.out:
        args.out.write_text("".join(json.dumps(row) + "\n" for row in all_rows))


if __name__ == "__main__":
    main()
