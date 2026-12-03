# Task factory

Hand-writing bug-fix tasks doesn't scale, and hand-labelling which tests should
fail is error-prone. The factory turns **correct code + its tests** into
verified tasks automatically, the "procedural" strategy from
[SWE-smith](../../papers/swe_smith.md).

```
correct package (hand-written task + oracle fix)
   │  mutate list: every place a bug can go
   ▼
apply ONE mutation ──► run all tests (visible + hidden)
   │
   ├─ no test result?            → reject: does_not_compile
   ├─ timed out?                 → reject: hangs
   ├─ every test still passes?   → reject: no_test_catches_it   (a no-op would score 1.0)
   ├─ >60% of tests fail?        → reject: too_broad            (trivial to locate)
   ├─ same source as a kept one? → reject: duplicate
   ▼
write task: workspace (mutant + visible tests), hidden/, solution/ (original file),
            task.json with fail_to_pass / pass_to_pass LABELLED BY RUNNING THEM
   │
   ▼
prove with the real grader: oracle must PASS, doing nothing must FAIL
```

## The five mutation operators (`mutate/main.go`)

| operator | change | the human slip it imitates |
|---|---|---|
| `flip_comparison` | `<` ↔ `<=`, `>` ↔ `>=`, `==` ↔ `!=` | boundary / off-by-one |
| `swap_arithmetic` | `+` ↔ `-`, `*` ↔ `/` | wrong sign or unit |
| `negate_condition` | `if x` → `if !(x)` | inverted check |
| `off_by_one` | integer literal `n` → `n+1` | wrong constant |
| `delete_call` | drop a statement that is just a call | forgotten step (e.g. `MoveToFront`) |

Sites are numbered in a fixed walk of the syntax tree, so `apply <file> 3` is
reproducible.

## Run it

```bash
# check the hand-written tasks: does every listed test actually do its job?
python -m go_bugfix_gym.factory.build_tasks --audit

# generate tasks into go_bugfix_gym/tasks_generated/ and prove each with the grader
python -m go_bugfix_gym.factory.build_tasks --max-per-source 6
```

## Real output

**Audit of the Day 1 hand-written tasks** (12 s):

```
lru_cache:
  PROBLEM: TestHiddenMixedAccessPattern is listed fail_to_pass but PASSES on the buggy code (checks nothing)
merge_intervals: ok
token_bucket: ok
```

One of the two `fail_to_pass` tests in Day 1's `lru_cache` never actually
failed. Its access pattern evicts the same key whether or not `Get` refreshes
recency. Every Day 1 grader test still passed, because the *other*
fail-to-pass test caught the bug. A hand-written label was wrong and only
execution exposed it, which is the strongest argument for this factory.

**Generation** (29 mutation sites across 3 packages, 4 min 36 s):

```
lru_cache: 9 mutation sites, 4 tests
  site  0 line  36 delete_call  'call statement' -> '(deleted)'  accepted  breaks 1/4
  site  1 line  33 negate_condition    'if cond' -> 'if !(cond)' too_broad  breaks 4/4
  site  2 line  34 off_by_one                '0' -> '1'          no_test_catches_it
  ...
kept 12 tasks; rejected: {"does_not_compile": 1, "no_test_catches_it": 4, "too_broad": 12}

proving every kept task with the real grader (oracle must PASS, no-op must FAIL):
  ok   lru_cache__delete_call_0: oracle=PASS no-op=FAIL
  ...   (12/12 ok)
```

- `lru_cache__delete_call_0` regenerates the Day 1 task from scratch, this time
  with `TestHiddenMixedAccessPattern` correctly labelled `pass_to_pass`.
- **The 4 `no_test_catches_it` mutants are test gaps, found for free.** For
  example, `lru_cache` site 2 turns `return 0, false` into `return 1, false` on
  a cache miss and *no test notices*: nothing checks the value returned for a
  missing key. Others are equivalent mutants, like flipping `>` to `>=` where
  equal values give the same result.

## Dry run: `judge_mutant()` on `lru_cache` site 0

| step | code | state after |
|---|---|---|
| 1 | `hashlib.sha256(mutated_source)` | new hash, not in `seen_sources` |
| 2 | copy correct package, overwrite `cache.go` with the mutant | `Get` no longer calls `MoveToFront` |
| 3 | `run_all_tests(...)` | `{PutThenGet: pass, EvictsWhenFull: pass, HiddenGetRefreshesRecency: fail, HiddenMixedAccessPattern: pass}` |
| 4 | `"timed out" in run.detail` | no |
| 5 | `if not run.status_by_test` | 4 results, so it compiled |
| 6 | `fail_to_pass = [tests not passing]` | `["TestHiddenGetRefreshesRecency"]` |
| 7 | `if not fail_to_pass` | non-empty, so a no-op can't score 1.0 |
| 8 | `len(fail_to_pass) / len(all_tests) > 0.6` | 1/4 = 0.25, not too broad |
| 9 | add hash to `seen_sources`, return `accepted` | `pass_to_pass` = the other 3 |

## Known limits (v0)

- **Template issue text.** The instruction is built from failing test names
  (`humanize()`). SWE-smith found fixed templates train worse than
  LM-written issues, and test names can hint at the fix. An LM-written issue
  step is a later upgrade.
- **Only 3 source packages**, so 12 tasks. The factory is general; it needs
  more correct code with good tests to feed it.
- **Single-mutation bugs only.** SWE-smith's "combine" strategy (2+ bugs per
  task) would make harder tasks.
- `too_broad` at 60% is a crude difficulty filter. Day 21 replaces it with
  solve rates measured on real models.
