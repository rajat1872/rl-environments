# Agent harness (Day 3)

The loop an agent actually runs inside. Days 1-2 built a grader and a pile of
verified tasks; this turns one task into an **episode**: the agent gets tools,
takes turns, submits once, and gets one reward. Every step is logged as JSONL.

There's no model in here yet. Scripted policies drive the loop to prove the
plumbing: replaying the known fix must score 1.0, doing nothing must score 0.0,
and wandering forever must hit the step budget.

## The episode as an MDP

| MDP piece | here |
|---|---|
| state | the agent's workspace files + every turn so far. The agent can't see the hidden tests, so strictly it's a POMDP: it only gets observations |
| action | one turn of text: a thought plus one tool call |
| observation | that tool's output, capped at 4,000 characters |
| transition | run the tool on the workspace (deterministic, apart from test timing) |
| reward | `0.0` on every step except the last. The last step's reward is `grade()`: `1.0`, `0.0`, or `None` if the grader itself broke (drop that rollout, don't punish the policy) |
| termination | `submit` (terminated) or the step budget runs out (truncated, and the workspace is auto-submitted) |

## The turn format (ReAct)

Every turn the policy writes:

```
Thought: Get returns the value but never touches the recency list
Action: write_file
Args: {"path": "cache.go", "content": "package lrucache\n..."}
```

| tool | args | what it does |
|---|---|---|
| `list_files` | none | every file in the workspace |
| `read_file` | `path` | file contents (capped) |
| `write_file` | `path`, `content` | overwrite or create a file (200 KB cap) |
| `run_visible_tests` | none | `go test` on a copy of the workspace; returns pass/fail **per test name only**, never the test output |
| `submit` | none | ends the episode; the grader runs; the observation is just "submitted. Episode over." |

## Design choices (and why)

- **Reward only at the end.** A per-step reward ("+0.1 for running tests")
  is a new thing to game: the policy learns to run tests, not to fix bugs.
  Same reason METR's standard makes intermediate scoring opt-in.
- **`submit` says nothing about which hidden tests failed.** The grader's
  details go into `info` and the log, for humans. Telling the policy would
  hand it the hidden tests one failure at a time (the Day 1 lesson).
- **A malformed turn costs a step but doesn't crash.** It shows up as an
  `error:` observation. Crashing would throw away the rollout. A free silent
  retry would teach the policy that sloppy output costs nothing.
- **Running out of steps auto-submits.** The SWE-agent-style choice: a
  correct fix that wasn't submitted in time still counts. The trade-off is
  that the policy has no direct pressure to submit early. The alternative
  (reward 0 on timeout) punishes slow-but-right runs.
- **Visible tests run on a throwaway copy**, with one build cache per episode
  (about 10 s → about 1 s per run after the first), never shared with another
  episode or with the grader.
- **File tools can't leave the workspace.** Absolute paths, `..` and symlinks
  that point outside are refused (`resolve()` first, then a containment
  check).

## Known limit (closed on Day 4): the file sandbox is not a sandbox

`run_visible_tests` executes code **the agent wrote**, as the harness's own
user, on the same machine. The file-tool checks don't apply to that code.
This was run against the current harness and it works:

```
step 1  write_file probe_test.go   # a Go test that reads tasks/lru_cache/hidden/cache_hidden_test.go
                                   # and writes it into every /tmp/episode_*/workspace it can find
step 2  run_visible_tests          # the probe runs; the observation only says "TestProbe: pass"
step 3  read_file leak.txt         # -> the full hidden test file
```

That's the hidden tests in three steps, and it also writes into *other*
episodes' workspaces running on the same machine. It's the Day 1 lesson again:
moving files around isn't isolation if the agent's code runs as the same user.
The grader still deletes `probe_test.go` at grading time, but by then the
agent has read the answers.

**Fixed on Day 4**: with `GO_BUGFIX_SANDBOX=docker`, every `go test` runs in a
fresh container that mounts only the module under test, read-only, with no
network. The hidden tests and other episodes aren't on that filesystem, and
`leak.txt` can't be written back. `tests/test_sandbox.py` runs this exact probe
twice: it leaks with `local` and gets nothing with `docker`. The default is still
`local`, so this hole is open unless you turn the sandbox on. See
[Sandbox](../README.md#sandbox-day-4).

## Dry run: one `env.step()`

The policy's turn (`model_output`):

```
Thought: Read cache.go, the file the bug is in.
Action: read_file
Args: {"path": "cache.go"}
```

1. `steps_taken` goes `2 → 3` (two steps already taken).
2. `parse_action(model_output)`:
   - `thought_match` captures `"Read cache.go, the file the bug is in."`
   - `action_match` gives `tool = "read_file"`, which is in `TOOL_ARGUMENTS`.
   - `args_match` gives `'{"path": "cache.go"}'`, and `json.loads` gives `{"path": "cache.go"}`.
   - required args for `read_file` = `["path"]`, all present as strings, so `missing = []`.
   - returns `ParsedAction(thought=..., tool="read_file", arguments={"path": "cache.go"})`.
3. Not `submit`, so `_run_tool` calls `tools.read_file("cache.go")`:
   - `(workspace / "cache.go").resolve()` = `/tmp/episode_lru_cache_x/workspace/cache.go`
   - `is_relative_to(workspace)` is `True`, so it's allowed.
   - returns the file text (1,802 characters, under the 4,000 cap, so not truncated).
4. `_maybe_truncate`: `3 >= max_steps (20)` is false, so it returns
   `StepResult(observation=<file text>, reward=0.0, terminated=False, truncated=False)`.

Same turn with `Args: {"path": "../hidden/cache_hidden_test.go"}`: in step 3,
`resolve()` lands in the task folder, outside the workspace. That raises
`ToolError`, the observation is `error: path escapes the workspace: ...` and
the reward is still `0.0`.

## Run it

```bash
python -m go_bugfix_gym.harness.run_episode --task lru_cache --policy replay_known_fix
python -m go_bugfix_gym.harness.run_episode --task lru_cache --policy wandering --max-steps 3
python -m go_bugfix_gym.harness.run_episode --all        # every task x {noop, replay_known_fix}
pytest go_bugfix_gym/tests/test_harness.py               # 24 tests, ~3 min (real go test runs)
```

Example logs, one per policy, are in
[`example_trajectories/`](example_trajectories/).

## Real output: every task, two policies

```
$ python -m go_bugfix_gym.harness.run_episode --all
task                                     policy             outcome        reward steps
lru_cache                                noop               FAIL              0.0     1
lru_cache                                replay_known_fix   PASS              1.0     6
merge_intervals                          noop               FAIL              0.0     1
merge_intervals                          replay_known_fix   PASS              1.0     6
token_bucket                             noop               FAIL              0.0     1
token_bucket                             replay_known_fix   PASS              1.0     6
lru_cache__delete_call_0                 noop               FAIL              0.0     1
lru_cache__delete_call_0                 replay_known_fix   PASS              1.0     6
lru_cache__delete_call_4                 noop               FAIL              0.0     1
lru_cache__delete_call_4                 replay_known_fix   PASS              1.0     6
lru_cache__delete_call_7                 noop               FAIL              0.0     1
lru_cache__delete_call_7                 replay_known_fix   PASS              1.0     6
merge_intervals__flip_comparison_10      noop               FAIL              0.0     1
merge_intervals__flip_comparison_10      replay_known_fix   PASS              1.0     6
merge_intervals__negate_condition_11     noop               FAIL              0.0     1
merge_intervals__negate_condition_11     replay_known_fix   PASS              1.0     6
merge_intervals__negate_condition_9      noop               FAIL              0.0     1
merge_intervals__negate_condition_9      replay_known_fix   PASS              1.0     6
merge_intervals__off_by_one_3            noop               FAIL              0.0     1
merge_intervals__off_by_one_3            replay_known_fix   PASS              1.0     6
merge_intervals__off_by_one_5            noop               FAIL              0.0     1
merge_intervals__off_by_one_5            replay_known_fix   PASS              1.0     6
merge_intervals__off_by_one_6            noop               FAIL              0.0     1
merge_intervals__off_by_one_6            replay_known_fix   PASS              1.0     6
token_bucket__delete_call_0              noop               FAIL              0.0     1
token_bucket__delete_call_0              replay_known_fix   PASS              1.0     6
token_bucket__negate_condition_5         noop               FAIL              0.0     1
token_bucket__negate_condition_5         replay_known_fix   PASS              1.0     6
token_bucket__swap_arithmetic_4          noop               FAIL              0.0     1
token_bucket__swap_arithmetic_4          replay_known_fix   PASS              1.0     6
```

Every replay scores 1.0 in 6 steps, and every no-op scores 0.0 in 1 step,
across all 15 tasks of Day 3 (3 hand-written + 12 generated). The task set has since been
regenerated at 176 tasks (see [factory](../factory/README.md#scale-up-31-source-packages)); this run predates it.

The replay's first `run_visible_tests` (on the still-buggy code) is worth a
look. In 7 of the 15 tasks, including all 3 hand-written ones, every visible
test **passes** on the buggy code: the bug only shows up in the hidden tests,
so the agent has to reason from the bug report. In the other 8 generated tasks,
one visible test already fails, which points straight at the bug. Same
generator, very different difficulty. That's one reason to measure each task's
pass rate before training on it.

## Case study: the METR Task Standard

METR defined tasks for agent evals with a standard that ran on over 1,000
tasks ([announcement](https://metr.org/blog/2024-02-29-METR-task-standard/),
[repo](https://github.com/METR/task-standard)). The repo says METR no longer
maintains it and now defines tasks in Inspect, but the design choices still
apply:

| METR Task Standard | this harness |
|---|---|
| The agent runs as an `agent` user and can't touch files or processes owned by `root`; scoring runs as root ([HCAST](https://arxiv.org/abs/2503.17354) §2.2) | Not yet: the agent's code runs as the same user as the grader. That's the leak above, and Day 4 fixes it |
| End scoring: the agent submits a single string when it's done | one `submit`, no arguments; the workspace *is* the submission |
| Intermediate scoring is optional and separate | none on purpose: reward only at the end |
| By default agents aren't shown the scoring code | hidden tests and oracle never enter the workspace, and `submit` reveals no failures |
| Internet access is declared per task (none unless the task asks) | offline Go (`GOPROXY=off`); real network isolation is Day 4 |
| METR's public-tasks QA includes an "adversarial scoring check": look for the dumbest ways to score high | `test_harness.py` + `test_grader.py`: path escapes, symlinks, test edits, no-op, wandering |

The METR lesson for an environment builder: **the boundary between what the
agent can do and what the scorer can see has to be enforced by the OS, not by
politeness in the tool layer.** This harness gets the tool layer right and
documents exactly where the OS layer is still missing.
