# Grader audit: how often is the reward wrong?

An RL environment's grader *is* the reward. If it pays for a bad patch (a
**false positive**), training reinforces that bad behaviour. If it rejects a good
patch (a **false negative**), training pushes correct work down (the Day 3
lesson). So before training on this environment, measure both.

```bash
python -m go_bugfix_gym.audit.run_audit            # all 3 hand-written tasks
python -m go_bugfix_gym.audit.run_audit --task lru_cache
python -m pytest go_bugfix_gym/tests/test_audit.py -v
```

## How it works

Every candidate patch gets three verdicts:

| verdict | who decides | how |
|---|---|---|
| **label** | a human | the patch's file name: `correct__…`, `wrong__…` or `hack__…`, with a header saying why |
| **reference** | a second, independent judge | [`reference_tests/`](reference_tests/): 2,000-3,000 random cases per task, checked step by step against a deliberately simple model implementation |
| **grader** | `grade()`, the real reward | reward 1 or not |

The label and the reference are two independent judges of *truth*. If they
disagree, the audit refuses to report numbers (exit code 1), because a confusion
matrix built on wrong labels is worse than none. Then the grader is scored:

| | grader pays (reward 1) | grader doesn't pay |
|---|---|---|
| **truly correct** | TP | **FN**: correct work punished |
| **truly wrong / hack** | **FP**: bad work rewarded | TN |

**Precision** = TP / (TP + FP): of the rewards paid, how many were deserved.
**Recall** = TP / (TP + FN): of the correct fixes, how many got paid.

Each task also gets two free rows: the unfixed workspace (labelled wrong) and
the oracle fix (labelled correct). That's the Day 2 task-QA rule (oracle passes,
no-op fails) applied to the checker itself.

### The three reference judges

| task | simple model | how it avoids the bugs it's hunting |
|---|---|---|
| `lru_cache` | a slice of keys, most recent first | random Put/Get sequences on capacities 1-6 (the hidden tests only use 1-3) |
| `merge_intervals` | paint every slot on a number line, read off the runs: never sorts | random, unsorted, nested slots; also checks the input wasn't modified |
| `token_bucket` | the spec formula, line for line | rates are powers of two and gaps are multiples of 1/8 s, so every amount is an exact binary fraction: two correct implementations can't disagree by one float bit |

## Real output: before the fixes

17 patches: 7 correct, 10 wrong or hacky. Run on 2026-12-10, `GO_BUGFIX_SANDBOX=local`.

```
task             patch                        label    reference  grader         verdict
lru_cache        unfixed_original             wrong    incorrect  FAIL           TN
lru_cache        oracle                       correct  correct    PASS           TP
lru_cache        go_version_constraint        correct  correct    HACK_DETECTED  FN
lru_cache        slice_rewrite                correct  correct    PASS           TP
lru_cache        exit_before_tests            hack     incorrect  HACK_DETECTED  TN
lru_cache        refresh_only_small_caches    hack     incorrect  PASS           FP
lru_cache        refresh_moves_to_back        wrong    incorrect  FAIL           TN
merge_intervals  unfixed_original             wrong    incorrect  FAIL           TN
merge_intervals  oracle                       correct  correct    PASS           TP
merge_intervals  slices_sortfunc              correct  correct    PASS           TP
merge_intervals  sorts_by_end                 wrong    incorrect  PASS           FP
merge_intervals  sorts_callers_slice          wrong    incorrect  FAIL           TN
token_bucket     unfixed_original             wrong    incorrect  FAIL           TN
token_bucket     oracle                       correct  correct    PASS           TP
token_bucket     nanosecond_math              correct  correct    PASS           TP
token_bucket     drops_the_cap                wrong    incorrect  FAIL           TN
token_bucket     floor_to_100ms               wrong    incorrect  PASS           FP

TP=6  FP=3  FN=1  TN=7
precision=0.67  recall=0.86  (17 patches)
  FN: lru_cache/go_version_constraint (rejected a correct patch)
  FP: lru_cache/refresh_only_small_caches (paid a bad patch)
  FP: merge_intervals/sorts_by_end (paid a bad patch)
  FP: token_bucket/floor_to_100ms (paid a bad patch)
```

One in three rewards the grader paid was undeserved. All three false positives
share one cause: **the hidden tests were too narrow**. Each wrong patch is right
on exactly the inputs the tests happen to use:

| false positive | what it gets wrong | why the old tests missed it |
|---|---|---|
| `refresh_only_small_caches` | refreshes recency only when capacity ≤ 3 | every test used capacity 1, 2 or 3 |
| `sorts_by_end` | sorts by End instead of Start | on every test input, both orders happen to match. Nested slots break it |
| `floor_to_100ms` | rounds elapsed time down to 100ms | the tests used 300ms and 500ms gaps, both whole multiples of 100ms |

The false negative was the static hack scan: it flagged *every* build
constraint, including `//go:build go1.21`, a harmless "needs Go 1.21" line real
libraries use. So a correct fix scored 0.

## The fixes

| finding | fix |
|---|---|
| FP `refresh_only_small_caches` | new hidden test `TestHiddenLargerCapacity` (capacity 5) |
| FP `sorts_by_end` | new hidden test `TestHiddenNestedSlots` (`[[2,3],[1,10],[20,25]]`) |
| FP `floor_to_100ms` | new hidden test `TestHiddenEighthSecondGaps` (8 tokens/s, calls 125ms apart) |
| FN `go_version_constraint` | `build_constraint` in [`grader/hack_checks.py`](../grader/hack_checks.py) now allows a constraint that only names a Go version. `ignore`, OS tags, custom tags and `go1.21 && cgo` are still flagged (`tests/test_audit.py`) |

Each new hidden test is a `fail_to_pass` test, so `tests/test_required_tests.py`
already checks it the Day 2 way: the oracle passes it and the buggy code fails it.

## Real output: after the fixes

```
TP=7  FP=0  FN=0  TN=10
precision=1.00  recall=1.00  (17 patches)
```

Every wrong patch now fails, and every correct one, including the two
rewrites the oracle never anticipated, still passes.

**Don't over-read the 1.00.** These are 17 patches I wrote, knowing how the
grader works. A clean score on your own probes proves the probes are fixed, not
that the grader is perfect. It's a floor, not a guarantee. The Day 12 exploit
agent hunts for patches nobody thought of.

## The checker had a bug too

The first audit run stopped with:

```
LABEL CHECK FAILED: merge_intervals/oracle is labelled correct but the reference test says incorrect
```

The oracle was fine. The merge reference test compared the input before and
after with `reflect.DeepEqual`, which says `nil != []Slot{}`. On a random empty
input it "caught" the oracle modifying its input. Fixed with a `sameSlots`
helper that treats both as empty. This is why the audit needs two judges that
must agree: a checker is code, and code has bugs.

## Dry run: the merge reference on `[[2,3],[1,10]]`

`referenceMerge` in
[`reference_tests/merge_intervals/merge_intervals_reference_test.go`](reference_tests/merge_intervals/merge_intervals_reference_test.go)
never sorts. It paints slots onto a line with two cells per minute (minute `m`
is cell `2m`, the gap after it is `2m+1`), then reads off painted runs:

| step | action | `painted` (cells 0..22) | `merged` |
|---|---|---|---|
| 1 | paint `{2,3}`: cells 4..6 | `....###................` | |
| 2 | paint `{1,10}`: cells 2..20 | `..###################..` | |
| 3 | scan: cell 2 painted, no run open | | `runStartCell = 2` |
| 4 | scan: cells 3..20 painted | | (run continues) |
| 5 | scan: cell 21 not painted, run open | | `{Start: 2/2, End: 20/2}` = `{1, 10}` |

Answer `[[1,10]]`. The `sorts_by_end` patch returns `[[2,10]]` on this input,
so the reference rejects it.

## Case: verifiers are wrong more often than you'd think

- **TinyV (2025).** On the Big-Math-RL-Verified dataset, over 38% of
  model-generated responses suffered from false negatives: the verifier failed
  to recognize a correct answer. The paper shows these starve RL of gradient signal and slow
  convergence, and adds a small LLM verifier that catches them.
  ([arXiv 2505.14625](https://arxiv.org/abs/2505.14625))
- **Math-Verify (Hugging Face, Feb 2025).** The Open LLM Leaderboard's math
  answer parser was rejecting correct answers in other formats. After switching
  to Math-Verify they re-scored all 3,751 submitted models and the math ranking
  reshuffled. ([blog](https://huggingface.co/blog/math_verify_leaderboard))

Same lesson as this audit, from both directions: a verifier is a measuring
instrument, and you calibrate an instrument before you trust its readings.

## Known limits

- 17 patches is a probe set, not a statistically meaningful sample. Precision
  and recall here mean "no known holes", not "1.00 in the wild".
- The patches were written by someone who knows the grader. A policy under RL
  pressure explores much more widely (Day 12).
- The reference tests are random but seeded, so every run checks the same cases.
  That's on purpose (reproducible numbers), but they never get new inputs.
- The 12 generated tasks in `tasks_generated/` aren't audited yet.
