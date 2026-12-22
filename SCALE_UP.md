# Scale-up: go_bugfix_gym to 100+ tasks

Goal: make "100+ tasks" and "several hundred hidden tests" true in this repo, so the
resume can say it. Until then the resume keeps the real numbers below.

## What we know (as of 2026-12-22)

| thing | number | where it comes from |
|---|---|---|
| tasks | 15 (3 hand-written + 12 generated) | `go_bugfix_gym/tasks/`, `go_bugfix_gym/tasks_generated/` |
| source packages fed to the factory | 3 (`lru_cache`, `merge_intervals`, `token_bucket`) | `factory/build_tasks.py` |
| mutation sites found | 29 | factory README, "Generation" output |
| kept after execution QA | 12 (41%) | same |
| rejected | 17: `too_broad` 12, `no_test_catches_it` 4, `does_not_compile` 1 | same |
| mutation operators | 5 (off-by-one, flip comparison, negate condition, delete call, swap arithmetic) | `factory/mutate/main.go` |
| hidden tests per package | 3-4 (lru 3, merge 4, token 4) | `tasks/*/hidden/*_test.go` |
| visible tests per package | 2 each | `tasks/*/workspace/*_test.go` |
| Python test suite | 59 tests | `go_bugfix_gym/tests/` (`def test` count) |
| reference-judge random cases | 7,000 (lru 2,000 + merge 3,000 + token 2,000) | `audit/reference_tests/*.go` loop bounds |
| grader audit | 17 labelled patches, precision 0.67 -> 1.00, recall 0.86 -> 1.00 | `audit/README.md` |
| verifiers validation | 15/15 valid in Docker at `-c 2`, ~30-48 s per task | `environments/go_bugfix/README.md` |
| factory run time | 1 min 48 s for 3 packages | factory README |

### Why yield is ~4 tasks per package

- `too_broad` is the biggest loss (12 of 29). With only 3-4 hidden tests per package, most
  mutants break every test, so the task can't keep any pass_to_pass test.
- `no_test_catches_it` (4) are test gaps or equivalent mutants.
- The fix is the same for both: **more, finer-grained hidden tests per package**, each
  checking one behaviour. That raises the kept rate and the test count together.

## What we want

| thing | now | target |
|---|---|---|
| source packages | 3 | 25-30 |
| hidden tests per package | 3-4 | 8-15 small, single-behaviour tests |
| total hidden tests | ~11 | 250-400 |
| generated tasks (after QA) | 12 | 100+ |
| keep rate | 41% | 50%+ (from finer tests) |
| `vf-validate` | 15/15 | 100+/100+ valid, `-c 2` |

Numbers on the resume change only after the factory output and `vf-validate` on this
repo show them.

## Plan

1. **Pick 25-30 packages.** Small, pure Go, deterministic, no network or clock unless
   injected. Mix of data structures, parsers and stateful logic, e.g. ring buffer,
   trie, min-heap, union-find, interval tree, bloom filter, consistent hash ring, LFU
   cache, sliding-window rate limiter, semver parser, CSV line splitter, JSON pointer,
   URL query builder, glob matcher, Levenshtein distance, topo sort, Dijkstra,
   base64 or varint codec, retry with backoff (fake clock), circuit breaker (fake
   clock), event bus, TTL cache (fake clock), bank-account ledger, matrix ops, roman
   numerals, bigint add/multiply.
2. **Write tests per package.** 2 visible tests (the agent sees them) and 8-15 hidden
   tests, one behaviour each, including edge cases (empty input, capacity 1,
   boundaries, duplicates).
3. **Run the factory** over all packages. Record sites, kept and rejection counts per
   package.
4. **QA every kept task** with the real grader (oracle PASS, no-op FAIL), as Day 2 does.
5. **Spot-audit:** take ~10 generated tasks at random and check each label by hand,
   or extend a reference judge to 3-5 new packages.
6. **Re-run `vf-validate go-bugfix --runtime.type docker -c 2`** on the full set. At
   ~40 s per task and 2 at a time, 100 tasks is ~35 min.
7. **Update numbers** in README, PROGRESS.md and the factory README with real output.

## Done when

- [x] `tasks_generated/` has 100+ tasks, every one oracle=PASS, no-op=FAIL: **173**, 173/173 ok
- [x] hidden test count across packages is 250+: **385** (374 new + 11 old)
- [x] `vf-validate` reports `valid_rate: 1.0` on the full set: **176/176**, `-c 2`, 82 min 39.6 s
- [x] READMEs show the real generation output (sites, kept, rejected per reason):
  [factory README](go_bugfix_gym/factory/README.md#scale-up-31-source-packages)
- [x] then, and only then, update the resume lines below

## Result (2026-12-22, all from tool output on branch `scale-up-100-tasks`)

| thing | before | after | where it comes from |
|---|---|---|---|
| source packages | 3 | 31 (3 hand-written tasks + 28 in `factory/sources/`) | factory log |
| mutation sites | 29 | 849 | factory log |
| passed execution QA | 12 (41%) | 591 (69.6%) | factory log |
| rejected by QA | 17 | 258: `too_broad` 121, `no_test_catches_it` 105, `does_not_compile` 22, `hangs` 10, `duplicate` 0 | factory log |
| over the cap of 6 per package | 0 | 418 (passed QA, not written) | factory log |
| generated tasks | 12 | 173, 173/173 oracle PASS + no-op FAIL | factory log, prove step |
| total tasks | 15 | 176 (3 + 173) | `vf-validate` total |
| hidden tests (unique, per package) | 11 | 385 | `grep '^func Test'` over `hidden/` |
| visible tests | 6 | 62 (2 per package) | same over `workspace/` |
| factory run time | 1 min 48 s | 76 min 14.7 s with grader proofs (a `--no-prove` dry run of the same judging took 10 min 16.5 s) | `time` |
| `vf-validate`, Docker, `-c 2` | 15/15 | 176/176, `valid_rate: 1.0`, 45.6-66.0 s per task | `summary.json`, log |
| Python test suite | 63 passed | 284 passed in 761.98 s (12:41) | `pytest go_bugfix_gym/tests environments -q` |
| spot-audit | - | 10 random tasks read by hand, 10/10 labels correct, none dropped | factory README |

Old-package tasks went from 12 to 8: under the Day 5 hidden tests, 4 Day 2 mutants break
more than 60% of tests (`too_broad`). `tasks_generated/` was rebuilt from one clean run.

Suggested resume lines (only these numbers):

- "Built an AST-mutation task factory with execution QA: 849 mutation sites across 31 Go
  packages, 591 passed QA (69.6%), 173 bug-fix tasks kept, each proven by the grader
  (oracle passes, no-op fails)."
- "176/176 tasks valid in Docker under verifiers `vf-validate` (gold 1.0, no-op 0.0);
  385 single-behaviour hidden tests."


## Resume lines to update after

- "29 mutants -> 12 tasks" -> real new numbers
- "15/15 tasks pass gold/no-op checks" -> "N/N tasks"
- optionally add "M hidden tests across P packages"

## Also pending (separate)

- OpenEnv: the fix PR is now open as https://github.com/openenv/OpenEnv/pull/1911 (stacked on
  #1844, commit b8d5664, refs #1843). Link it on the resume.
