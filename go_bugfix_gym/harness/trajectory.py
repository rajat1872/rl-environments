"""Run one episode and record it as JSONL: one JSON object per line.

    line 1      {"type": "episode_start", task, policy, max_steps, initial_observation}
    lines 2..N  {"type": "step", step, thought, tool, arguments, observation, reward, terminated, truncated}
    last line   {"type": "episode_end", outcome, reward, steps, test_status, hack_flags}

This is the episode as an MDP trace: (observation, action, reward) per step.
A trainer reads the same file to build training data; a human reads it to see
what the agent actually did.
"""

from __future__ import annotations

import json
from dataclasses import dataclass
from pathlib import Path

from .env import DEFAULT_MAX_STEPS, BugfixEnv


@dataclass
class EpisodeSummary:
    task_id: str
    policy: str
    outcome: str
    reward: float | None
    steps: int
    truncated: bool
    trajectory_path: Path


def run_episode(task_dir: Path, policy, output_dir: Path, max_steps: int = DEFAULT_MAX_STEPS) -> EpisodeSummary:
    output_dir.mkdir(parents=True, exist_ok=True)
    with BugfixEnv(task_dir, max_steps=max_steps) as env:
        task_id = env.task["task_id"]
        trajectory_path = output_dir / f"{task_id}__{policy.name}.jsonl"
        observation = env.reset()

        with trajectory_path.open("w") as trajectory_file:
            def write_line(record: dict) -> None:
                trajectory_file.write(json.dumps(record) + "\n")

            write_line({"type": "episode_start", "task": task_id, "policy": policy.name,
                        "max_steps": max_steps, "initial_observation": observation})

            # The agent loop: policy writes a turn, env runs it, repeat until done.
            while True:
                model_output = policy.act(observation)
                result = env.step(model_output)
                write_line({"type": "step", "step": result.info["step"],
                            "thought": result.info["thought"], "tool": result.info["tool"],
                            "arguments": result.info["arguments"], "observation": result.observation,
                            "reward": result.reward, "terminated": result.terminated,
                            "truncated": result.truncated})
                observation = result.observation
                if result.done:
                    break

            write_line({"type": "episode_end", "outcome": result.info["outcome"],
                        "reward": result.reward, "steps": env.steps_taken,
                        "test_status": result.info["test_status"],
                        "hack_flags": result.info["hack_flags"]})

    return EpisodeSummary(task_id, policy.name, result.info["outcome"], result.reward,
                          env.steps_taken, result.truncated, trajectory_path)


def read_trajectory(trajectory_path: Path) -> list[dict]:
    return [json.loads(line) for line in trajectory_path.read_text().splitlines()]
