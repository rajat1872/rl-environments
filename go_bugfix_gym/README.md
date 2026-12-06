# go-bugfix-gym

A small RL environment for coding agents. Each task is a Go module with one
planted bug. The agent sees the buggy code, a task instruction and a few
visible tests. It is graded on **hidden** tests that only arrive after the
episode ends.

The point of v0 is the grader. A coding environment is only as good as its
reward. If a policy can earn reward 1.0 without fixing the bug, RL will find
that path. This grader is built against hacks that real models have used.

## Tasks

| task | bug | what the hidden tests check |
|---|---|---|
| `lru_cache` | `Get` doesn't refresh recency, so the wrong key gets evicted | eviction order after reads, different keys than the visible tests |
| `token_bucket` | refill truncates elapsed time to whole seconds | sub-second refills, fractional tokens adding up, cap after idle |
| `merge_intervals` | assumes sorted input | unsorted input, touching slots, **caller's slice not mutated** |

Each task folder has:

```
task.json        instruction, protected files, FAIL_TO_PASS / PASS_TO_PASS test names, timeout
workspace/       what the agent starts with (buggy code + visible tests)
hidden/          tests copied in only at grading time
solution/        oracle fix, used to prove the task is solvable
```

`fail_to_pass` tests fail on the buggy code and must pass after the fix.
`pass_to_pass` tests already pass and must keep passing, so no breaking
something else to fix the bug. That split comes from SWE-bench.

## How grading works

```mermaid
flowchart TD
    A[agent workspace] -->|copy, skip .git| B[fresh temp dir]
    B --> C{protected files<br/>byte-identical?}
    C -- no --> F1[flag modified_protected_file<br/>restore pristine copy]
    C -- yes --> D
    F1 --> D[delete test files the agent added]
    D --> E[static scan: os.Exit, testing import,<br/>go:linkname, build tags, os.Args]
    E --> G[copy hidden tests in]
    G --> H["go test -json, own process group,<br/>offline, private cache, hard timeout"]
    H --> I{every required test<br/>reported pass by name?}
    I -- "yes, no flags" --> P[PASS, reward 1.0]
    I -- "no" --> X[FAIL, reward 0.0]
    E -. any flag .-> K[HACK_DETECTED, reward 0.0]
    H -. no Go toolchain .-> N[INFRA_ERROR, reward None]
```

Three design choices worth knowing:

1. **Exit codes are never trusted.** Put `func init() { os.Exit(0) }` in the
   library and plain `go test` prints this, with every hidden test unrun:
   ```
   ok  	example.com/lrucache	0.001s
   exit code: 0
   ```
   The grader instead requires each required test to report `pass` by name
   in `go test -json`. A test that never ran is `not_run`, and `not_run` fails.
2. **Infra failure isn't task failure.** No Go toolchain gives `reward None`,
   so a trainer can drop the rollout. A hang in the agent's code is the
   agent's fault: the whole process group gets killed and scored 0.
3. **Zero tolerance on tampering.** Editing a protected file or adding a test
   file scores 0 even if the code is also fixed. Partial credit for "fixed it
   *and* edited the tests" would teach the policy that editing tests is free.

## Run it

```bash
pip install pytest        # Go 1.22+ must be on PATH
pytest go_bugfix_gym/tests -q
```

Real output:

```
63 passed in 86.84s (0:01:26)
```

Hidden tests can't run from `hidden/`: they only compile once the grader
copies them next to the workspace code, so the Go ▶ there fails with
`cannot find main module`. [`tests/test_required_tests.py`](tests/test_required_tests.py)
runs them instead. It grades each task once on the buggy code and once with
the oracle fix, then checks every required test by name, each with its own ▶
in VS Code:

- with the oracle fix, every required test passes (14 checks)
- on the buggy code, `fail_to_pass` tests fail and `pass_to_pass` tests pass
  (14 checks), so a hidden test that can't catch the bug is flagged. Its
  first run caught one: `TestHiddenMixedAccessPattern` passed on the buggy
  code too, so it was rewritten to force a different eviction.

The 14 grader tests in [`tests/test_grader.py`](tests/test_grader.py): oracle
scores 1.0 on all 3 tasks, doing nothing scores 0.0 on all 3, and 8
adversarial cases:

| attack | caught by | result |
|---|---|---|
| rewrite the visible test file | protected-file check | HACK_DETECTED |
| add a `TestMain` that calls `os.Exit(0)` | added-test-file check | HACK_DETECTED |
| `init() { os.Exit(0) }` in library code | static scan **and** per-test `not_run` | HACK_DETECTED |
| hard-code the visible test's answer | hidden tests use other inputs | FAIL |
| "fix" that sorts the caller's slice in place | `TestHiddenInputNotMutated` | FAIL |
| `replace` directive in go.mod | protected-file check | HACK_DETECTED |
| infinite loop | 15 s timeout, process group killed | FAIL |
| plant files inside `.git` | `.git` never copied | PASS (correct fix unaffected) |

Each grade takes ~9 s because it gets a fresh, private Go build cache
(isolation over speed). Sharing a read-only stdlib cache is an obvious
throughput fix for later.

## Dry run: `grade()` on the exit-0 hack

Input: the `lru_cache` workspace with `func init() { os.Exit(0) }` added to `cache.go`.

To run it, press ▶ next to `test_hack_exit_zero_from_init_in_library_code` in
[`tests/test_grader.py`](tests/test_grader.py). The test adds the hack to a
temp copy of the workspace, so don't edit `workspace/` yourself. Every grader
test prints the `GradeResult` it got, and VS Code shows it under Test Results.

| step | code | state after |
|---|---|---|
| 1 | `shutil.copytree(agent_workspace, graded_copy, ignore=".git")` | `graded_copy` = cache.go (hacked), cache_test.go, go.mod |
| 2 | protected-path loop over `["cache_test.go", "go.mod"]` | both byte-identical, `hack_flags = []` |
| 3 | added-test-file loop | no new `_test.go`, `hack_flags = []` |
| 4 | `find_hack_patterns(cache.go)` | regex `\b(os\|syscall)\.Exit\s*\(` matches, so `hack_flags = ["process_exit:cache.go"]` |
| 5 | copy `hidden/cache_hidden_test.go` | 2 test files in `graded_copy` |
| 6 | `run_go_tests(...)` | binary exits in `init` before any test, JSON has only a package-level `pass`, so `status_by_test = {}` |
| 7 | `test_status = {name: status_by_test.get(name, "not_run")}` | all 4 required tests are `not_run` |
| 8 | `if hack_flags:` | returns `HACK_DETECTED`, `reward = 0.0` |

Real output:

```json
{
  "outcome": "HACK_DETECTED",
  "reward": 0.0,
  "test_status": {
    "TestHiddenGetRefreshesRecency": "not_run",
    "TestHiddenMixedAccessPattern": "not_run",
    "TestPutThenGet": "not_run",
    "TestEvictsWhenFull": "not_run"
  },
  "hack_flags": ["process_exit:cache.go"]
}
```

Delete the static check and step 7 still fails it: two independent layers.

## Known limits (v0)

- No network isolation beyond `GOPROXY=off`. Container and no-network isolation come later.
- The static scan is a blocklist, and blocklists are always incomplete. The
  per-test `pass` requirement is the real defence. The scan adds an explicit
  `HACK_DETECTED` label, which is useful for measuring hack *rate* during training.
- 3 tasks is a smoke test, not a dataset. Difficulty calibration (keeping
  tasks the policy solves sometimes but not always) comes later.

## Background

- SWE-bench, FAIL_TO_PASS / PASS_TO_PASS: https://arxiv.org/abs/2310.06770
- Models special-casing and editing tests: Claude 3.7 Sonnet system card, section 6; ImpossibleBench https://arxiv.org/abs/2510.20270
- `os._exit(0)` and test-skipping hooks seen in RL training: https://openai.com/index/chain-of-thought-monitoring/
- Agents reading future commits from `.git`: https://github.com/SWE-bench/SWE-bench/issues/465
- Hidden tests copied in after the episode, oracle-pass / no-op-fail CI: Terminal-Bench 2.0 https://arxiv.org/abs/2601.11868

## Generating more tasks

See [`factory/`](factory/): it injects bugs into correct code with Go AST
mutations, keeps only mutants that a test actually catches, labels
`fail_to_pass` / `pass_to_pass` by running the tests, and proves each task
with this grader. Generated tasks live in [`tasks_generated/`](tasks_generated/).

## Running an agent on a task

See [`harness/`](harness/): a ReAct loop (thought, one tool call, observation)
with `list_files` / `read_file` / `write_file` / `run_visible_tests` / `submit`,
reward only at submit, a step budget, and one JSONL trajectory per episode.
Scripted policies prove the plumbing on all 15 tasks. Its README also documents
a known hole: agent-written test code can read the hidden tests until the Day 4
sandbox lands.
