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

**Audit of the Day 1 hand-written tasks.** The first run (12 s) found a wrong label:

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

The same problem was also found by hand: running the hidden tests by name on
the buggy code ([`tests/test_required_tests.py`](../tests/test_required_tests.py))
showed this test never failed. It was rewritten so the key it expects evicted
depends on `Get` refreshing recency, and the audit now prints `ok` for all three.

**Generation on Day 2** (29 mutation sites across 3 packages, 1 min 48 s, after that rewrite; superseded by the scale-up below):

```
lru_cache: 9 mutation sites, 4 tests
  site  0 line  36 delete_call         'call statement' -> '(deleted)'  accepted  breaks 2/4
  site  1 line  33 negate_condition           'if cond' -> 'if !(cond)' too_broad  breaks 4/4
  site  2 line  34 off_by_one                       '0' -> '1'          no_test_catches_it
  ...
kept 12 tasks; rejected: {"does_not_compile": 1, "no_test_catches_it": 4, "too_broad": 12}

proving every kept task with the real grader (oracle must PASS, no-op must FAIL):
  ok   lru_cache__delete_call_0: oracle=PASS no-op=FAIL
  ...   (12/12 ok)
```

- `lru_cache__delete_call_0` regenerates the Day 1 task from scratch, with the
  same labels as the hand-written `task.json`: both hidden tests are
  `fail_to_pass`. Generated against the old test, it had listed
  `TestHiddenMixedAccessPattern` as `pass_to_pass`, which was right for that
  test and was the factory's own evidence that the hand-written label was wrong.
- **The 4 `no_test_catches_it` mutants are test gaps, found for free.** For
  example, `lru_cache` site 2 turns `return 0, false` into `return 1, false` on
  a cache miss and *no test notices*: nothing checks the value returned for a
  missing key. Others are equivalent mutants, like flipping `>` to `>=` where
  equal values give the same result.

## Scale-up: 31 source packages

The factory needs correct code with good tests, so 28 more packages were added in
[`sources/`](sources/). Each one has the same layout as a hand-written task, minus the
bug: `workspace/` (go.mod, one source file, 2 visible tests) and `hidden/` (8-15 hidden
tests, one behaviour each). `source_packages()` reads them next to the 3 hand-written tasks.

bigint, binary_search, bitset, circuit_breaker, csv_split, dijkstra, event_bus,
glob_match, json_pointer, ledger, levenshtein, lfu_cache, matrix, min_heap,
query_builder, retry_backoff, ring_buffer, roman, rpn_calc, run_length, semver,
sliding_window, topo_sort, trie, ttl_cache, union_find, varint, word_freq

All are small, pure Go, and deterministic: the time-based ones (circuit_breaker,
retry_backoff, sliding_window, ttl_cache) take an injected clock or sleep function.

Two test-design rules raise the yield without touching the QA rules:

- **One behaviour per hidden test.** With 13-17 tests per package a mutant usually
  breaks a few of them, so `too_broad` (more than 60% failing) drops from 12 of 29 sites
  on Day 2 to 121 of 849.
- **A panic fails only its own test.** Each hidden test starts with
  `defer failOnPanic(t)`. Without it, one index-out-of-range panic kills the test binary,
  every later test is reported as not passing, and the mutant is either rejected as
  `too_broad` or labelled with `fail_to_pass` tests it never touched.

### Real output

`python -m go_bugfix_gym.factory.build_tasks --max-per-source 6`, from an empty
`tasks_generated/`:

```
kept 173 tasks; rejected: {"does_not_compile": 22, "hangs": 10, "no_test_catches_it": 105, "over_cap": 418, "too_broad": 121}

proving every kept task with the real grader (oracle must PASS, no-op must FAIL):
  ok   lru_cache__delete_call_0: oracle=PASS no-op=FAIL
  ...   (173/173 ok, 0 FAIL)

real	76m14.739s
```

Most of that time is the grader proof (two fresh-cache grades per task). A `--no-prove`
dry run of the same judging took 10 min 16.5 s. Mutants that allocate without bound
(e.g. a flipped loop condition that keeps appending) were run inside a 3 GB memory cgroup
so they could not take the machine down. The kernel kills such a test binary and the
factory judges whatever results the run reported, like any other crash.

Per package (from the same log; "passed QA" = accepted before the cap of 6 per package):

| package | sites | tests | passed QA | kept | too_broad | no_test_catches_it | does_not_compile | hangs | duplicate |
|---|---|---|---|---|---|---|---|---|---|
| lru_cache | 9 | 5 | 3 | 3 | 5 | 1 | 0 | 0 | 0 |
| merge_intervals | 13 | 6 | 3 | 3 | 7 | 2 | 1 | 0 | 0 |
| token_bucket | 7 | 6 | 2 | 2 | 4 | 1 | 0 | 0 | 0 |
| bigint | 74 | 16 | 62 | 6 | 6 | 5 | 1 | 0 | 0 |
| binary_search | 29 | 17 | 20 | 6 | 0 | 5 | 0 | 4 | 0 |
| bitset | 52 | 15 | 32 | 6 | 2 | 18 | 0 | 0 | 0 |
| circuit_breaker | 10 | 14 | 9 | 6 | 0 | 1 | 0 | 0 | 0 |
| csv_split | 20 | 16 | 12 | 6 | 4 | 2 | 2 | 0 | 0 |
| dijkstra | 22 | 13 | 9 | 6 | 10 | 3 | 0 | 0 | 0 |
| event_bus | 7 | 15 | 6 | 6 | 0 | 0 | 1 | 0 | 0 |
| glob_match | 28 | 17 | 23 | 6 | 1 | 4 | 0 | 0 | 0 |
| json_pointer | 20 | 16 | 16 | 6 | 2 | 2 | 0 | 0 | 0 |
| ledger | 25 | 15 | 16 | 6 | 7 | 2 | 0 | 0 | 0 |
| levenshtein | 37 | 16 | 19 | 6 | 11 | 7 | 0 | 0 | 0 |
| lfu_cache | 20 | 15 | 16 | 6 | 2 | 1 | 1 | 0 | 0 |
| matrix | 38 | 17 | 36 | 6 | 0 | 1 | 0 | 1 | 0 |
| min_heap | 53 | 14 | 30 | 6 | 8 | 12 | 0 | 3 | 0 |
| query_builder | 46 | 17 | 41 | 6 | 0 | 1 | 4 | 0 | 0 |
| retry_backoff | 19 | 15 | 15 | 6 | 0 | 4 | 0 | 0 | 0 |
| ring_buffer | 24 | 14 | 19 | 6 | 3 | 2 | 0 | 0 | 0 |
| roman | 49 | 17 | 42 | 6 | 3 | 4 | 0 | 0 | 0 |
| rpn_calc | 29 | 15 | 7 | 6 | 17 | 5 | 0 | 0 | 0 |
| run_length | 21 | 15 | 18 | 6 | 1 | 1 | 1 | 0 | 0 |
| semver | 67 | 17 | 50 | 6 | 8 | 7 | 2 | 0 | 0 |
| sliding_window | 12 | 13 | 8 | 6 | 3 | 1 | 0 | 0 | 0 |
| topo_sort | 21 | 15 | 8 | 6 | 9 | 0 | 4 | 0 | 0 |
| trie | 19 | 16 | 12 | 6 | 4 | 0 | 3 | 0 | 0 |
| ttl_cache | 14 | 15 | 9 | 6 | 1 | 3 | 1 | 0 | 0 |
| union_find | 8 | 14 | 5 | 5 | 0 | 1 | 0 | 2 | 0 |
| varint | 44 | 16 | 39 | 6 | 0 | 5 | 0 | 0 | 0 |
| word_freq | 12 | 15 | 4 | 4 | 3 | 4 | 1 | 0 | 0 |
| **total (31)** | 849 | | 591 | 173 | 121 | 105 | 22 | 10 | 0 |

| | Day 2 (3 packages) | now (31 packages) |
|---|---|---|
| mutation sites | 29 | 849 |
| passed execution QA | 12 (41%) | 591 (69.6%) |
| kept (cap 6 per package) | 12 | 173 |
| rejected by QA | 17 | 258: `too_broad` 121, `no_test_catches_it` 105, `does_not_compile` 22, `hangs` 10, `duplicate` 0 |
| hidden tests (unique, per package) | 11 | 385 |

The cap is the existing default. Without it there would be 591 tasks, but most of the extra
ones are near-duplicates within one package, and every task costs ~40 s of `vf-validate`.

The 3 old packages now keep 8 tasks, not 12. Their hidden tests grew in the Day 5
audit (lru_cache 3, merge_intervals 4, token_bucket 4), and 4 of the Day 2 mutants now break
more than 60% of the tests: `merge_intervals` sites 5, 9 and 11 break 4/6, `token_bucket`
site 0 breaks 4/6. `tasks_generated/` was emptied and rebuilt from this one run, so every
task in it carries the current hidden tests.

Low-yield packages: `union_find` has only 8 sites (2 hang when `Find`'s loop condition is
flipped) and `word_freq` has 12, of which 4 are equivalent mutants (e.g. `k <= 0` → `k < 0`
returns the same empty slice), which no test can catch.

### Spot-audit: 10 random tasks read by hand

`random.seed(2026); random.sample(sorted(tasks), 10)`. For each: read the diff between
`solution/original_*.go` and the workspace file, then check every `fail_to_pass` test
really exercises the changed line and the `pass_to_pass` ones don't need it.

| task | mutation | fail_to_pass | verdict |
|---|---|---|---|
| `dijkstra__flip_comparison_12` | relax on `candidate <= known` | equal-cost tie goes to smaller name | ok: a later equal-cost route overwrites the path, cost unchanged |
| `merge_intervals__flip_comparison_10` | `slot.Start < last.End` | touching slots | ok |
| `semver__flip_comparison_8` | leading-zero check `part[0] != '0'` | compare minor (parses `1.10.0`), rejects leading zero | ok |
| `semver__off_by_one_9` | leading-zero check reads `part[1]` | same two | ok: `10` rejected, `02` accepted |
| `varint__off_by_one_2` | encode loop `value >= 129` | smallest two-byte value, signed round trip | ok: 128 is written as one byte; 300 and max uint64 unaffected |
| `csv_split__flip_comparison_7` | doubled-quote check `!= '"'` | 5 quote tests | ok: a closing quote eats the next byte; unterminated-quote error still raised |
| `ledger__flip_comparison_9` | overdraft check `<=` | withdraw exact balance | ok |
| `ttl_cache__negate_condition_2` | `TTL` returns 0 for present keys | TTL remaining | ok: missing/expired keys still give 0 |
| `union_find__flip_comparison_7` | `Connected` inverted | 4 tests using `Connected` | ok: tests that only use `Find` stay pass_to_pass |
| `topo_sort__off_by_one_2` | `inDegree[edge[1]] += 0` (wrong index) | 5 tests with source-only nodes | ok: graphs whose sources are listed in `nodes` still sort |

None dropped.

## Dry run: `judge_mutant()` on `lru_cache` site 0

| step | code | state after |
|---|---|---|
| 1 | `hashlib.sha256(mutated_source)` | new hash, not in `seen_sources` |
| 2 | copy correct package, overwrite `cache.go` with the mutant | `Get` no longer calls `MoveToFront` |
| 3 | `run_all_tests(...)` | `{PutThenGet: pass, EvictsWhenFull: pass, HiddenGetRefreshesRecency: fail, HiddenMixedAccessPattern: fail}` |
| 4 | `"timed out" in run.detail` | no |
| 5 | `if not run.status_by_test` | 4 results, so it compiled |
| 6 | `fail_to_pass = [tests not passing]` | `["TestHiddenGetRefreshesRecency", "TestHiddenMixedAccessPattern"]` |
| 7 | `if not fail_to_pass` | non-empty, so a no-op can't score 1.0 |
| 8 | `len(fail_to_pass) / len(all_tests) > 0.6` | 2/4 = 0.5, not too broad |
| 9 | add hash to `seen_sources`, return `accepted` | `pass_to_pass` = the other 2 |

## Known limits (v0)

- **Template issue text.** The instruction is built from failing test names
  (`humanize()`). SWE-smith found fixed templates train worse than
  LM-written issues, and test names can hint at the fix. An LM-written issue
  step is a later upgrade.
- **Generated tasks are capped at 6 per package**, so 31 packages give at most 186.
  More tasks means more packages, not a higher cap.
- **Single-mutation bugs only.** SWE-smith's "combine" strategy (2+ bugs per
  task) would make harder tasks.
- `too_broad` at 60% is a crude difficulty filter. Day 21 replaces it with
  solve rates measured on real models.
