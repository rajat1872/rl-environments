# rl-environments

RL environments for LLM agents: tasks, verifiers, reward-hacking tests and
eval harnesses. One shipped piece of work per day.

An environment is a harness plus tasks plus rewards. The hard part is the
reward. If an agent can score without doing the task, RL will find that path.
Everything here is built and tested against that.

## Environments

| env | what | status |
|---|---|---|
| [`go_bugfix_gym`](go_bugfix_gym/) | Fix a planted bug in a Go module; graded on hidden tests by a grader hardened against known reward hacks | 3 hand-written + 12 generated tasks; [task factory](go_bugfix_gym/factory/) with execution QA; [ReAct agent harness](go_bugfix_gym/harness/) with JSONL trajectories; [Docker sandbox](go_bugfix_gym/README.md#sandbox-day-4) per test run (no network, workspace read-only); 14 grader tests, 34 required-test checks, 24 harness tests, 7 sandbox tests; [grader audit](go_bugfix_gym/audit/): precision 0.67 → 1.00 on 17 labelled patches, 13 audit tests; [pass@k / pass^k](go_bugfix_gym/README.md#passk-and-passk-day-6); [baselines](go_bugfix_gym/baselines/): any OpenAI-compatible model × every task × k samples, pass^k table and difficulty buckets |
| [`environments/go_bugfix`](environments/go_bugfix/) | The same tasks as a [verifiers](https://github.com/PrimeIntellect-ai/verifiers) v1 environment: any verifiers harness can attempt them, prime-rl can train on them | `vf-validate`: 15/15 gold fixes score 1.0 and 15/15 untouched workspaces score 0.0 in Docker; reuses the audited grader |

## Layout

- [`PLAN.md`](PLAN.md): the 30-day build plan
- [`PROGRESS.md`](PROGRESS.md): what has shipped and been reviewed
- [`papers/`](papers/): a plain-English breakdown of each landmark paper in the plan
- [`environments/`](environments/): environments packaged for verifiers (`pip install -e . -e environments/<name>`)

## Tests

Setup, once: `python3 -m venv .venv && .venv/bin/pip install pytest`, then
`source .venv/bin/activate`. Go 1.22+ must be on PATH.

| run | terminal | VS Code |
|---|---|---|
| everything | `pytest` or `python run_all_tests.py` | Testing panel (beaker icon) → Run Tests at the top, or open `run_all_tests.py` → ▶ Run Python File |
| one environment | `pytest <env>/tests` | Testing panel → ▶ on that environment's folder |
| one file | `python <env>/tests/test_x.py` | open the file → ▶ Run Python File (top right) |
| one test | `pytest <file>::<test_name>` | ▶ next to the test's `def` |

[`pytest.ini`](pytest.ini) points pytest at `*/tests`, so every environment's
tests are in the full run, new ones included, with no config change. In VS
Code, pick `.venv` as the interpreter and set
`"python.testing.pytestEnabled": true`. Leave `python.testing.pytestArgs`
unset, or new environments' tests won't show up.

### Rules for new tests

Every new test file must work from every row of the table above:

1. Put it at `<env>/tests/test_<what>.py`. Anywhere else is outside the full run.
2. Import the environment by package path from the repo root
   (`from go_bugfix_gym.grader.grade import grade`). No relative imports, no
   `sys.path` edits.
3. Right after `import pytest`, and above the environment imports, add the
   block below so ▶ Run Python File goes through pytest. At the bottom of the
   file it never runs, because the environment import fails first.
   ```python
   if __name__ == "__main__":
       # The editor's Run button runs this file as a plain script; tests only work under pytest.
       raise SystemExit(pytest.main([__file__, "-v"]))
   ```
4. Each test passes on its own, not just in the full run: build its state in
   the test or a fixture, and write files under `tmp_path`.

[`go_bugfix_gym/tests/test_grader.py`](go_bugfix_gym/tests/test_grader.py) follows all four.

MIT licensed.
