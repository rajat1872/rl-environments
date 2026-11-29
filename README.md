# rl-environments

RL environments for LLM agents: tasks, verifiers, reward-hacking tests and
eval harnesses. One shipped piece of work per day.

An environment is a harness plus tasks plus rewards. The hard part is the
reward. If an agent can score without doing the task, RL will find that path.
Everything here is built and tested against that.

## Environments

| env | what | status |
|---|---|---|
| [`go_bugfix_gym`](go_bugfix_gym/) | Fix a planted bug in a Go module; graded on hidden tests by a grader hardened against known reward hacks | v0: 3 tasks, 14 grader tests |

## Layout

- [`PLAN.md`](PLAN.md): the 30-day build plan
- [`PROGRESS.md`](PROGRESS.md): what has shipped and been reviewed

## Run

```bash
pip install pytest   # plus Go 1.22+ on PATH
pytest -q
```

MIT licensed.
