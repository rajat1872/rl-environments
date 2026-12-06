"""Run scripted policies through the harness and print what happened.

    python -m go_bugfix_gym.harness.run_episode --task lru_cache --policy replay_known_fix
    python -m go_bugfix_gym.harness.run_episode --all          # every task x {noop, replay_known_fix}

Trajectories land in --out (default: ./trajectories) as one JSONL file per episode.
"""

from __future__ import annotations

import argparse
from pathlib import Path

from .env import DEFAULT_MAX_STEPS
from .policies import NoOpPolicy, ReplayKnownFixPolicy, WanderingPolicy
from .trajectory import run_episode

GYM_ROOT = Path(__file__).resolve().parent.parent
TASK_ROOTS = [GYM_ROOT / "tasks", GYM_ROOT / "tasks_generated"]


def find_task(task_id: str) -> Path:
    for root in TASK_ROOTS:
        if (root / task_id / "task.json").exists():
            return root / task_id
    raise SystemExit(f"no task called {task_id!r} in {', '.join(str(root) for root in TASK_ROOTS)}")


def all_tasks() -> list[Path]:
    return [task_dir for root in TASK_ROOTS for task_dir in sorted(root.iterdir())
            if (task_dir / "task.json").exists()]


def make_policy(policy_name: str, task_dir: Path):
    if policy_name == "noop":
        return NoOpPolicy()
    if policy_name == "wandering":
        return WanderingPolicy()
    return ReplayKnownFixPolicy(task_dir)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--task", help="task id, e.g. lru_cache or lru_cache__delete_call_0")
    parser.add_argument("--policy", default="replay_known_fix", choices=["noop", "replay_known_fix", "wandering"])
    parser.add_argument("--all", action="store_true", help="run noop and replay_known_fix on every task")
    parser.add_argument("--max-steps", type=int, default=DEFAULT_MAX_STEPS)
    parser.add_argument("--out", type=Path, default=Path("trajectories"))
    args = parser.parse_args()

    if args.all:
        runs = [(task_dir, policy_name) for task_dir in all_tasks() for policy_name in ("noop", "replay_known_fix")]
    elif args.task:
        runs = [(find_task(args.task), args.policy)]
    else:
        parser.error("give --task or --all")

    print(f"{'task':40} {'policy':18} {'outcome':14} {'reward':>6} {'steps':>5}")
    for task_dir, policy_name in runs:
        summary = run_episode(task_dir, make_policy(policy_name, task_dir), args.out, args.max_steps)
        reward_text = "None" if summary.reward is None else f"{summary.reward:.1f}"
        truncated_mark = " (truncated)" if summary.truncated else ""
        print(f"{summary.task_id:40} {summary.policy:18} {summary.outcome:14} {reward_text:>6} "
              f"{summary.steps:>5}{truncated_mark}")
    print(f"\ntrajectories written to {args.out}/")


if __name__ == "__main__":
    main()
