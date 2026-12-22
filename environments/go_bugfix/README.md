# go-bugfix (verifiers v1 environment)

The [go_bugfix_gym](../../go_bugfix_gym/) tasks packaged as a
[verifiers](https://github.com/PrimeIntellect-ai/verifiers) v1 environment, so any
verifiers harness (`bash`, Codex, ...) can attempt them and prime-rl can train on them.
Day 6 of the [plan](../../PLAN.md).

## Install and check it

```bash
pip install verifiers               # 0.5.1 at the time of writing
pip install -e . -e environments/go_bugfix   # from the repo root
vf-validate go-bugfix --runtime.type docker -c 2
```

`vf-validate` runs two checks per task, each in a fresh container, without any model:

- **gold:** apply the task's oracle fix, grade it, expect 1.0
- **noop:** grade the untouched workspace, expect 0.0

Real output, all 176 tasks (3 hand-written + 173 generated), `-c 2` (two at a time),
82 min 39.6 s wall time, 45.6-66.0 s per task:

```
idx=0   valid=True reason=valid (1m 6s)
idx=1   valid=True reason=valid (1m 6s)
...
idx=175 valid=True reason=valid (1m 0s)
"checks": {"gold": {... "valid": 176}, "noop": {... "valid": 176}}
"outcomes": {"error": 0, "invalid": 0, "missing": 0, "timeout": 0, "unchecked": 0, "valid": 176}, "total": 176, "valid_rate": 1.0
```

The Day 6 run on the original 15 tasks was also 15/15, about 30-48 s each.

To run a model on it: `vf-run go-bugfix -n 1 -r 1 --model <model>` (needs a model key).

## What the environment is

| verifiers piece | here |
|---|---|
| `Taskset.load()` | one `GoBugfixTask` per task folder (3 hand-written + 173 generated) |
| `TaskData` | prompt (task instruction + how to work), `task_id`, image `golang:1.26-bookworm`, workdir `/workspace` |
| `Task.setup` | writes the **visible** workspace only. Hidden tests and the oracle never enter the agent's box |
| scoring mode | `isolated` by default: grading runs in a fresh container that only gets `/workspace` back |
| `@vf.reward hidden_tests_pass` | the Day 1-5 grader: 1.0 or 0.0. Infra problems raise instead of scoring 0 |
| `Task.validate` | oracle fix, graded the same way (the gold check above) |

## One grader, two places to run `go test`

The reward is not a rewrite of the grader. `grade()` was split into shared steps,
and the environment calls the same functions:

```
grade()                       (local / Docker, Days 1-5)        grade_in_runtime()   (verifiers, Day 6)
--------------------------------------------------------------   -----------------------------------------
prepare_graded_copy()  steps 1-5: copy, restore protected files,  same function, on files pulled out of
                       drop added tests, hack scan, hidden tests  the grading sandbox
run_go_tests()         step 6 on this host or in our container   run_go_tests_in_runtime(): step 6 inside
                                                                  the verifiers sandbox
decide_outcome()       step 7: every required test passes by name same function
```

Why not write a fresh grader for verifiers? The Day 5 audit measured *this*
grader (precision and recall 1.00 on 17 labelled patches). A second
implementation would be an unaudited grader. Steps 1-5 only read and copy files
on the evaluator; nothing the agent wrote runs outside a sandbox.

### Dry run: `grade_in_runtime` on the untouched `lru_cache` workspace

| step | what happens | state after |
|---|---|---|
| `pull_workspace` | `find . -type f ... -exec wc -c {} ;` in the box prints `37 ./go.mod`, `1802 ./cache.go`, `488 ./cache_test.go`; each is under 1 MB, so each is read out | `agent_workspace` = 3 files, `oversized_flags = []` |
| `prepare_graded_copy` | protected `cache_test.go`, `go.mod` match pristine; no added tests; scan finds nothing; `cache_hidden_test.go` copied in | `hack_flags = []`, `graded_copy` = 4 files |
| write back | `rm -rf .graded`, then the 4 files go to `.graded/` in the box | box has `/workspace/.graded/` |
| `run_go_tests_in_runtime` | `cd .graded && timeout -s KILL 60 go test -json -count=1 ./...` | `TestHiddenGetRefreshesRecency`, `TestHiddenMixedAccessPattern`, `TestHiddenLargerCapacity`: fail; `TestPutThenGet`, `TestEvictsWhenFull`: pass |
| `decide_outcome` | 3 fail_to_pass tests failed | `FAIL`, reward 0.0 |

With the oracle applied, the same walk ends in `PASS`, reward 1.0. If the agent
had also edited `cache_test.go`, step 2 adds `modified_protected_file:cache_test.go`
and the outcome is `HACK_DETECTED`, reward 0.0, even though the tests pass.

## A finding: concurrency turned every gold fix into a failure

The first full `vf-validate` run (Day 6, 15 tasks) used the default concurrency (all 15 tasks at once)
on a 2-core machine:

```
idx=0  valid=False reason=invalid (2m 46s) - gold: invalid
... all 15 ...
"valid_rate": 0.0
```

Every oracle "failed". Nothing was wrong with the fixes: 15 containers each
compiling Go's standard library from a cold cache, on 2 cores, pushed `go test`
past its 60-second limit, and a timeout is scored as FAIL (the agent's fault, Day 4).
Same tasks, `-c 2`: 15/15 valid, about 48 s each.

That is Day 4's infra-noise lesson showing up for real: **the grader's verdict
depended on how busy the machine was.** In training, that would be a pile of
false negatives on correct fixes. What to do about it:

- size grading concurrency to the cores you have (here, 2 at a time)
- watch the timeout rate per task (Day 4): a jump across *all* tasks at once means infra, not the policy
- a later fix could time the compile and the test run separately, so a slow build counts as infra and only a slow test counts against the agent

## pass@k and pass^k

[`go_bugfix_gym/metrics/pass_at_k.py`](../../go_bugfix_gym/metrics/pass_at_k.py) turns
repeated rollouts (one JSONL row per rollout: `task_id`, `reward`) into both metrics.
See the [gym README](../../go_bugfix_gym/README.md#passk-and-passk-day-6).

## Case: Prime Intellect's Environments Hub and INTELLECT-3

verifiers environments are Python packages you install by name. Prime Intellect's
[Environments Hub](https://app.primeintellect.ai/dashboard/environments) hosts them,
and their trainer, prime-rl, loads an environment by its module name with no
trainer code changes. INTELLECT-3 (106B MoE, 12B active, post-trained from
GLM-4.5-Air-Base) was trained this way, and all its training and eval environments
are public on the Hub ([technical report](https://arxiv.org/abs/2512.16144),
[model card](https://huggingface.co/PrimeIntellect/INTELLECT-3)). The point for us:
an environment in this format is something a lab can train on directly. Pushing
this one to the Hub is a later step.

## Known limits

- The package imports `go_bugfix_gym` from this repo (`pip install -e .`). Publishing to
  the Hub needs the task folders bundled inside the wheel.
- The container check above used a local stand-in for `golang:1.26-bookworm` (Docker Hub
  isn't reachable from the build machine), with Go 1.24 and BusyBox tools plus GNU tar,
  dash and a static Python added so the verifiers Docker backend can run. The real image
  has all of these already.
- No model rollouts yet: those need a model key.
