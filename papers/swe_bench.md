# SWE-bench (+ SWE-bench Verified)

**Paper:** *SWE-bench: Can Language Models Resolve Real-World GitHub Issues?*
Jimenez, Yang, Wettig, Yao, Pei, Press, Narasimhan. ICLR 2024.
[arXiv 2310.06770](https://arxiv.org/abs/2310.06770)
**Follow-up:** [Introducing SWE-bench Verified](https://openai.com/index/introducing-swe-bench-verified/) (OpenAI + SWE-bench authors, Aug 2024)
**Used in:** Day 1 (`go_bugfix_gym`)

## TL;DR

- Take real GitHub issues, plus the merged PR that fixed each one. Give a
  model the issue and the repo, and ask it for a patch. Grade the patch by
  running the tests that came with the real fix.
- 2,294 tasks from 12 Python repos. The best model at release (Claude 2)
  solved about 2%.
- The grading idea (FAIL_TO_PASS + PASS_TO_PASS) became the standard for coding
  environments. The dataset itself turned out to be noisy, which led to
  SWE-bench Verified.

## The problem it solves

Older coding benchmarks (HumanEval and similar) were single, self-contained
functions, and models had already saturated them. Real engineering means
reading a big codebase, finding the right place to edit, changing several
files and not breaking anything. SWE-bench measures that with tasks that are
real, not written by the benchmark authors.

## How a task is built (section 2)

```
 ~90,000 PRs from 12 popular Python repos
        │  Stage I: scrape
        ▼
 keep PRs that are merged, resolve a linked issue, and change test files
        │  Stage II: attribute filter
        ▼
 run the repo's tests BEFORE and AFTER applying the PR's code change
 keep only PRs where at least one test goes fail → pass
 drop anything with install/runtime errors
        │  Stage III: execution filter
        ▼
 2,294 task instances
```

Each instance stores:
- **issue text**: what the model sees
- **repo snapshot** at the commit *before* the fix: what the model edits
- **gold patch**: the real fix (never shown)
- **test patch**: the tests added by the real PR (never shown)
- **FAIL_TO_PASS**: tests that fail before the fix and pass after. They prove
  the bug is fixed. Every task has at least one, and about 40% have two or more.
- **PASS_TO_PASS**: tests that pass both before and after. They prove nothing
  else broke. The paper reports a median of 51 per task.

## How a task is graded (evaluation)

1. The model gets the issue, the relevant files and instructions. It returns
   a **patch** (a diff), not whole files. The paper found models do better
   writing diffs than regenerating files.
2. Apply the patch to the repo snapshot, then add the hidden test patch.
3. Run FAIL_TO_PASS and PASS_TO_PASS.
4. **Resolved** = the patch applies and **every** listed test passes. The score
   is the % of tasks resolved. There's no partial credit.

The model can't see the whole repo (too big for context), so the paper
retrieves files two ways:
- **BM25**: keyword search picks files up to a 13k / 27k / 50k token budget.
  This is the realistic setting.
- **Oracle**: give exactly the files the real fix touched. This is a cheat
  that measures the upper bound.

## Results that matter

| model | BM25 (13k) | oracle files |
|---|---|---|
| Claude 2 | 1.96% | 4.8% |
| GPT-4 (BM25 run used GPT-4-turbo) | 1.31% | 1.3% |
| SWE-Llama 7b / 13b | 0.70% each | (trained on oracle context, weak on BM25) |

Findings worth remembering:
- **More context made it worse.** Going from 13k to 50k tokens dropped
  Claude 2 from 1.96% to 1.22%, even though the right file was more often
  included. Models struggled to find the spot to edit in a large context.
- **Model patches are small.** Applied model patches averaged about 30
  lines, against about 74.5 for the real fixes. Models make local edits,
  while real fixes span more code.
- **SWE-bench Lite**: a 300-task subset, cheaper to run.

## What went wrong later (why it matters for env engineers)

**SWE-bench Verified (Aug 2024).** OpenAI found three problems in the original
tasks:
1. **Tests reject valid fixes.** FAIL_TO_PASS tests were sometimes too
   specific (an exact error message or function name the issue never
   mentioned) or unrelated to the issue.
2. **Underspecified issues.** The issue text didn't say enough to know what
   the correct behaviour is.
3. **Flaky environments.** Setup was unreliable, so tests failed regardless
   of the fix.

93 Python developers labelled 1,699 random tasks, with 3 annotators per task
and the most severe label kept. Each task was scored 0–3 for
"underspecified?" and "do FAIL_TO_PASS tests reject valid solutions?".
- 38.3% were flagged underspecified and 61.1% had tests that could reject
  valid fixes. **68.3% were removed**, leaving **500 tasks** (196 easy under
  15 min, 45 hard over 1 h).
- GPT-4o + Agentless went from **16% → 33.2%** just from removing broken tasks.
  The model didn't change; the benchmark stopped punishing correct answers.

**SWE-Bench+ (Oct 2024).** About a third of "successful" agent patches had the
fix sitting in the issue text or comments, and many passed only because the
tests were weak. Filtering those cut one agent's score from 12.47% to 3.97%.
([arXiv 2410.06992](https://arxiv.org/abs/2410.06992))

**The `.git` leak (2025).** Agents ran `git log` inside the task container and
read the future commit that contained the real fix.
([SWE-bench #465](https://github.com/SWE-bench/SWE-bench/issues/465))

**Retired (Feb 2026).** OpenAI stopped reporting SWE-bench Verified: scores had
plateaued, many unsolved tasks had flawed tests, and frontier models could
reproduce some gold patches from memory (contamination). It points to
SWE-bench Pro, which has held-out and private-repo splits.
([OpenAI post](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/))

## The lesson in one line

**Task quality is part of the reward.** Bad tests and vague specs give false
negatives (correct work scored 0). Leaked answers and weak tests give false
positives (cheating scored 1). Both train the wrong policy.

## Where this shows up in our code

| SWE-bench idea | `go_bugfix_gym` |
|---|---|
| FAIL_TO_PASS / PASS_TO_PASS | `fail_to_pass` / `pass_to_pass` in each `task.json` |
| hidden test patch added after the model is done | `hidden/` copied in at step 5 of `grade()` |
| resolved = every listed test passes | `all_required_passed` in `grade()`, binary reward |
| `.git` leak | `grade()` never copies `.git` (`test_git_history_is_not_copied_into_grading`) |
| tests must check what the issue says | hidden tests only check behaviour the instruction describes |
| PASS_TO_PASS catches "fixed it by breaking something else" | `test_partial_fix_sorts_callers_slice_in_place` |

## Check yourself

1. Why does a task need *at least one* FAIL_TO_PASS test to be kept?
2. Give a patch that passes every FAIL_TO_PASS test but should still score 0.
3. Why did GPT-4o's score double on Verified without the model changing?
4. Why is "oracle retrieval" not a fair way to report a model's score?
5. Do Verified's three problems give false *positives* or false *negatives*?
   Where do the other kind come from?
