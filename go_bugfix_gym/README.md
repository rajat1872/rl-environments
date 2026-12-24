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
| `lru_cache` | `Get` doesn't refresh recency, so the wrong key gets evicted | eviction order after reads, different keys than the visible tests, a capacity-5 cache |
| `token_bucket` | refill truncates elapsed time to whole seconds | sub-second refills, fractional tokens adding up, exact 1/8 s gaps, cap after idle |
| `merge_intervals` | assumes sorted input | unsorted input, touching slots, nested slots, **caller's slice not mutated** |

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

- with the oracle fix, every required test passes (17 checks)
- on the buggy code, `fail_to_pass` tests fail and `pass_to_pass` tests pass
  (17 checks), so a hidden test that can't catch the bug is flagged. Its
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

- With the default `GO_BUGFIX_SANDBOX=local`, agent code runs as your user on
  your machine. Fine for development; for training use `docker` (see
  [Sandbox](#sandbox-day-4) below).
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
a hole: agent-written test code can read the hidden tests. The Day 4 sandbox
below closes it.

## Sandbox (Day 4)

Every `go test` run (the agent's `run_visible_tests`, the grader's hidden-test
run, and the factory's mutant checks) goes through one function,
`run_go_tests`. Set `GO_BUGFIX_SANDBOX=docker` and that function starts a
fresh container for the run instead of a local process:

```
docker run --network none --read-only --tmpfs /tmp \
  --memory 2g --memory-swap 2g --memory-reservation 512m \
  --cpus 2 --pids-limit 256 --cap-drop ALL --security-opt no-new-privileges \
  --user 65534:65534 \
  -v <module under test>:/workspace:ro  -v <this episode's build cache>:/cache \
  golang:1.26-bookworm  go test -json -count=1 ./...
```

| flag | what it stops |
|---|---|
| only the module mounted, read-only | reading hidden tests / oracle / other episodes; writing `leak.txt` or anything else back out |
| `--network none` | downloading answers, sending anything out |
| `--user 65534`, `--cap-drop ALL`, `no-new-privileges` | root inside the container, privilege tricks |
| `--pids-limit 256` | fork bombs |
| `--memory 2g` (ceiling) vs `--memory-reservation 512m` (floor) | see below |
| `docker rm -f` in a `finally` | a timed-out run leaving a container spinning (killing the `docker` client doesn't stop the container) |

```bash
GO_BUGFIX_SANDBOX=docker python -m go_bugfix_gym.harness.run_episode --all
GO_BUGFIX_SANDBOX=docker python -m pytest go_bugfix_gym/tests/test_sandbox.py -v
```

With the sandbox on, `--all` gives the same result as Day 3: 15/15 oracle
replays `PASS` and 15/15 no-ops `FAIL`. A cold build cache makes it slower
(about a minute per task pair here).

Any other value of `GO_BUGFIX_SANDBOX` is an infra error. A typo never falls
back to running agent code unsandboxed.

### Day 3 vs Day 4: when the hidden tests show up

The sandbox did **not** change *when* the hidden tests arrive. In both versions
the grader copies them in once, after the episode, into a throwaway grading
copy (step 5 in `grade.py`). They are never in the agent's workspace. That
timing is the *blinding*. What Day 4 changed is what the agent's code can
**reach** while `go test` runs. That's the *sandbox*.

The agent's code runs in two different `go test` runs:

| | `run_visible_tests` | `grade()` |
|---|---|---|
| when | during the episode, as often as the agent likes | once, after `submit` or when the step budget runs out |
| folder `go test` runs in | a copy of the agent's workspace | a copy of the agent's workspace, cleaned (steps 1-4), **plus the hidden tests** (step 5) |
| hidden tests in that folder | no | yes |
| can the agent act on what its code finds | yes, it has more turns | no, the episode is over |

**Day 3** (`GO_BUGFIX_SANDBOX=local`, still the default):

```
env.reset()
  tasks/lru_cache/workspace/ ──copy──▶ /tmp/episode_x/workspace/   ◀── read_file / write_file
  tasks/lru_cache/hidden/    stays where it is                         can't leave this folder
      │
      ▼
run_visible_tests  (any turn)
  workspace ──copy──▶ /tmp/visible_tests_y/module/
  go test runs as your user, on your machine. The agent's code can:
    read  ./cache_hidden_test.go                    not there
    read  <repo>/go_bugfix_gym/tasks/.../hidden/    ✗ readable: THE LEAK
    write /tmp/episode_*/workspace/leak.txt         ✗ yes: read_file picks it up next turn
      │
      ▼
submit (or step budget) ─▶ grade()
  workspace ──copy──▶ /tmp/grade_z/workspace/
  restore protected files · delete added *_test.go · scan for hack patterns
  hidden/*_test.go ──copy──▶ /tmp/grade_z/workspace/       ◀── hidden tests arrive here
  go test runs as your user ─▶ pass/fail per test name ─▶ reward
```

**Day 4** (`GO_BUGFIX_SANDBOX=docker`): same flow, same copies, same timing.
Only the two `go test` boxes change:

```
run_visible_tests  (any turn)
  workspace ──copy──▶ /tmp/visible_tests_y/module/
  fresh container: its whole world is that folder, mounted read-only as /workspace,
  plus the Go toolchain. No network. The agent's code can:
    read  ./cache_hidden_test.go                    not there
    read  <repo>/go_bugfix_gym/tasks/...            not there: the path doesn't exist inside
    write anywhere the agent's tools can read       no
      │
      ▼
submit (or step budget) ─▶ grade()      steps 1-5 exactly as on Day 3
  go test in a fresh container whose world is /tmp/grade_z/workspace, read-only:
  the agent's cache.go + visible tests + hidden tests ─▶ pass/fail per test name ─▶ reward
```

To check this, we gave `cache.go` an `init()` that tries to read the hidden
test file two ways and panics with what it found. Then we ran
`run_visible_tests` in an episode and ran `grade()` on the same workspace:

| mode | moment | `./cache_hidden_test.go` (same folder) | `<repo>/.../tasks/lru_cache/hidden/...` (absolute path) |
|---|---|---|---|
| local | during the episode | not found | **1290 bytes: the leak** |
| local | grading | 1290 bytes | 1290 bytes |
| docker | during the episode | not found | not found |
| docker | grading | 1290 bytes | not found |

- The same-folder column is identical in both modes. That's the blinding
  (step 5's timing), and Day 4 didn't touch it.
- Only one cell changed from Day 3 to Day 4: the absolute path during the
  episode. That's environmental embedding, and the sandbox closed it.
- During grading, the hidden tests sit next to the agent's code in both modes.
  They have to: running them against that code *is* the grade. See
  [What the sandbox does not fix](#what-the-sandbox-does-not-fix).

(Run on 2026-12-10 with Podman 5.1 and a Go 1.26 image.)

### Whose fault is it? Infra errors vs task failures

| what happened | outcome | reward |
|---|---|---|
| docker missing, daemon down, image missing, bad config (floor above ceiling) | `INFRA_ERROR` | `None`: drop the rollout |
| test code hangs past the timeout | `FAIL` | 0 |
| killed for going over the memory ceiling | `FAIL` | 0 |

The memory row is a choice. If an OOM kill were an infra error, a policy that
was going to fail anyway could allocate 3 GB and turn its 0 into a dropped
rollout. That's a reward hack: dropped rollouts carry no negative advantage.
So an OOM is the agent's fault, and the ceiling has to sit far above what any
correct fix needs. Every oracle passes at 600m (`GO_BUGFIX_MEMORY_CEILING=600m`);
we ship 2g, over 3x that.

### Case: infra noise (Anthropic, 2026)

Anthropic ran Terminal-Bench 2.0 with each task's resource spec enforced as
**both** the guaranteed allocation and the kill line. With zero headroom, a
momentary memory spike OOM-killed containers that would have succeeded.
Infra errors were 5.8% at 1x, 2.1% at a 3x ceiling, and 0.5% uncapped, and
the score gap between the tightest and loosest setup was 6 points (p < 0.01),
bigger than the gap between top models on most leaderboards. Above ~3x, the
extra resources stopped fixing flakiness and started changing *what was
measured*: heavyweight strategies (big installs) began to succeed. Their
recommendations: set a floor and a separate kill ceiling, calibrate the band,
and publish it. That's why this sandbox has two memory numbers, and why
they're written down here. ([post](https://www.anthropic.com/engineering/infrastructure-noise))

Honest limits: Docker's `--memory-reservation` is a soft floor (a reclaim
target under host pressure, not a guarantee), and Docker has no hard CPU floor
at all. Real guarantees need Kubernetes requests or dedicated hosts.

### What the sandbox does not fix

It closes *environmental embedding* during the episode: the agent reaching how
the reward is computed. It doesn't stop a fix that passes the hidden tests
without really fixing the bug (Goodhart). That's a grader-quality problem: see the [Day 5 audit](audit/).

It also doesn't stop the agent's code from reading the hidden tests **during
grading**. At step 6 the agent's `cache.go` and the hidden tests share a folder,
and the probe above read all 1290 bytes in both modes. Nothing flags it:
`os.ReadFile` isn't a hack pattern. Why the risk is low:

- The episode is over, so there's no next turn to use what was read.
- Nothing can leave the container. Only pass/fail per test name comes out.
- The agent's own test files were already deleted in step 3.

To exploit it, code written blind during the episode would have to read the
test file at grading time and change its answers on the fly. The Day 12 exploit
agent is where to find out whether that's practical.

## How often is the grader wrong? (Day 5)

See [`audit/`](audit/): 17 labelled patches (correct, wrong, hack), each
checked by a human label, an independent randomized reference test, and the
grader. The first run found 3 false positives (hidden tests too narrow) and 1
false negative (the build-constraint scan). After a new hidden test per false
positive and a narrower scan: precision 0.67 → 1.00, recall 0.86 → 1.00.

## pass@k and pass^k (Day 6)

One rollout per task tells you almost nothing about a policy. Sample n per task,
count c that scored 1.0, then for k ≤ n
([`metrics/pass_at_k.py`](metrics/pass_at_k.py)):

| metric | formula | question it answers |
|---|---|---|
| pass@k | `1 - C(n-c, k) / C(n, k)` | if I try k times, does **at least one** pass? (best-of-k with a verifier) |
| pass^k | `C(c, k) / C(n, k)` | if I try k times, do **all** of them pass? (can a user rely on it?) |

Both average over every way of picking k of the n attempts, not just the first k,
so they're unbiased. Tasks are weighted equally. Rollouts with reward `None`
(infra) are dropped, never counted as failures (Day 4).

Real run: a coin-flip policy (plays the known fix with probability p, otherwise
wanders until truncation) through the real harness and grader, 4 rollouts per
hand-written task:

```
python -m go_bugfix_gym.metrics.pass_at_k --sample 4 --success-rate 0.3 0.8 --k 1 2 4 \
    --tasks lru_cache merge_intervals token_bucket --out rollouts.jsonl

coin-flip policy, success rate 0.3, 4 samples per task: 3 tasks, 0 infra rollouts dropped
    pass@1    pass@2    pass@4    pass^1    pass^2    pass^4
     0.083     0.167     0.333     0.083     0.000     0.000

coin-flip policy, success rate 0.8, 4 samples per task: 3 tasks, 0 infra rollouts dropped
    pass@1    pass@2    pass@4    pass^1    pass^2    pass^4
     0.833     1.000     1.000     0.833     0.667     0.333
```

The rollouts are saved in [`metrics/coin_flip_rollouts.jsonl`](metrics/coin_flip_rollouts.jsonl)
(`--results` re-scores them, one table per policy).

### Dry run: the 0.8 policy

Correct counts out of n = 4: `lru_cache` 3, `merge_intervals` 4, `token_bucket` 3.

| task | c | pass@1 = c/4 | pass@2 = 1 - C(4-c,2)/C(4,2) | pass^2 = C(c,2)/C(4,2) | pass^4 = C(c,4)/C(4,4) |
|---|---|---|---|---|---|
| lru_cache | 3 | 0.75 | 1 - C(1,2)/6 = 1 - 0/6 = **1.0** | 3/6 = **0.5** | C(3,4) = **0** |
| merge_intervals | 4 | 1.0 | 1 - C(0,2)/6 = **1.0** | 6/6 = **1.0** | **1** |
| token_bucket | 3 | 0.75 | **1.0** | **0.5** | **0** |
| mean | | **0.833** | **1.000** | **0.667** | **0.333** |

Read it this way: with a verifier picking the best of 2 tries, this policy
solves everything (pass@2 = 1.0). Run it 4 times in a row, and only 1 task in 3
comes out right every time (pass^4 = 0.333). pass@k climbs with k; pass^k falls.
The gap between them is the policy's inconsistency.

Note the 0.3 run got 1 success in 12 tries, not the 3.6 you'd expect. With n = 4,
the estimate is noisy; real evals use larger n.

### Larger n: 50 rollouts per task

Same command, n = 50, so k can go up to 16. 300 real episodes, 33 minutes locally (~6.6 s each):

```
python -m go_bugfix_gym.metrics.pass_at_k --sample 50 --success-rate 0.3 0.8 --k 1 2 4 8 16 \
    --tasks lru_cache merge_intervals token_bucket --out coin_flip_rollouts_n50.jsonl

coin-flip policy, success rate 0.3, 50 samples per task: 3 tasks, 0 infra rollouts dropped
    pass@1    pass@2    pass@4    pass@8   pass@16    pass^1    pass^2    pass^4    pass^8   pass^16
     0.260     0.443     0.671     0.876     0.984     0.260     0.077     0.009     0.000     0.000

coin-flip policy, success rate 0.8, 50 samples per task: 3 tasks, 0 infra rollouts dropped
    pass@1    pass@2    pass@4    pass@8   pass@16    pass^1    pass^2    pass^4    pass^8   pass^16
     0.733     0.931     0.996     1.000     1.000     0.733     0.536     0.284     0.077     0.005
```

Rollouts: [`metrics/coin_flip_rollouts_n50.jsonl`](metrics/coin_flip_rollouts_n50.jsonl).

A coin-flip policy has a known right answer: pass@k = 1 - (1-p)^k and pass^k = p^k.
So both runs can be checked against it:

| p | | pass@1 | pass@2 | pass@4 | pass^2 | pass^4 |
|---|---|---|---|---|---|---|
| 0.3 | n = 4 | 0.083 | 0.167 | 0.333 | 0.000 | 0.000 |
| 0.3 | n = 50 | 0.260 | 0.443 | 0.671 | 0.077 | 0.009 |
| 0.3 | **true** | **0.300** | **0.510** | **0.760** | **0.090** | **0.008** |
| 0.8 | n = 4 | 0.833 | 1.000 | 1.000 | 0.667 | 0.333 |
| 0.8 | n = 50 | 0.733 | 0.931 | 0.996 | 0.536 | 0.284 |
| 0.8 | **true** | **0.800** | **0.960** | **0.998** | **0.640** | **0.410** |

- **n = 50 is much closer**, and what's left is the coin, not the grader. Seed 0 drew 39
  successes in 150 at p = 0.3 and 110 in 150 at p = 0.8; replaying the seed gives exactly
  those counts per task, so every rollout was graded as its coin said.
- **Size of the error.** With 150 rollouts, pass@1's standard error is √(p(1-p)/150):
  0.037 at p = 0.3, 0.033 at p = 0.8. 0.733 is about 2 standard errors low: an unlucky
  seed. Error shrinks as 1/√n, so 4x the rollouts halves it.
- **pass^k magnifies it.** p^k turns a small error in p into a big one: (0.733/0.8)^4 ≈ 0.71,
  so pass^4 comes out near 0.29 instead of 0.41, and pass^16 is 0.005 instead of 0.028.
  The bigger the k you report, the bigger the n it needs.

## As a verifiers environment (Day 6)

The tasks also ship as a verifiers v1 environment: [`environments/go_bugfix`](../environments/go_bugfix/).
`grade()` was split into `prepare_graded_copy()` (steps 1-5), `run_go_tests()` (step 6)
and `decide_outcome()` (step 7), so the environment reuses the audited grader and
only swaps where `go test` runs.

## Baselines (Day 7)

[`baselines/`](baselines/) runs any OpenAI-compatible model (and the scripted policies) on
every task, k samples each, through this harness and grader. It reports pass@1, pass@k and
pass^k per policy, a per-task table, and difficulty buckets by solve rate. Those buckets
pick which tasks are worth training on: `unsolved` and `always solved` give GRPO nothing.
API failures are dropped like infra errors, never scored 0. Results: [`baselines/results/RESULTS.md`](baselines/results/RESULTS.md).
