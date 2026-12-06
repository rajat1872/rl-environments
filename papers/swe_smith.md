# SWE-smith

**Paper:** *SWE-smith: Scaling Data for Software Engineering Agents*
Yang, Lieret, Jimenez, Wettig, Khandpur, Zhang, Hui, Press, Schmidt, Yang. 2025.
[arXiv 2504.21798](https://arxiv.org/abs/2504.21798)
**Used in:** Day 2 (`go_bugfix_gym/factory`)

## TL;DR

- Instead of mining real bugs from GitHub (SWE-bench), **inject** bugs into
  working code and keep the ones that make existing tests fail.
- 50k tasks from 128 Python repos for about $1,360 and 20 human hours. That's
  roughly 10× more data than earlier datasets, at a fraction of the storage.
- Fine-tuning a 32B open model on agent runs over these tasks reached 40.2% on
  SWE-bench Verified, the best open-source result at the time.

## The problem it solves

SWE-bench-style data is expensive: every task needs a real merged PR with
tests, and every task gets its own environment. The earlier training sets
topped out at a few thousand tasks from 11 or fewer repos and took terabytes
of disk. You can't train an agent with RL or fine-tuning on that little.

The key flip: **you don't need a real bug, you need a real test that a bug
breaks.** Working code plus a good test suite is a bug factory.

## How it works

```
 popular Python repo (latest commit)
        │  an agent installs it and runs the tests; a human checks it
        ▼
 ONE Docker image per repo, shared by every task from that repo
        │
        ▼
 generate candidate bugs, five ways:
   LM Modify    ask an LM to introduce a bug into a function
   LM Rewrite   ask an LM to re-implement a function from its signature + docstring
   Procedural   random AST edits: change an operator, remove a conditional
   Combine      merge 2+ bugs from the same file or module
   PR Mirror    have an LM undo a real past PR
        │
        ▼
 VALIDATE: apply the bug, run the tests
   keep only if ≥1 previously passing test now fails (that's FAIL_TO_PASS)
   drop if the test run takes over 2 minutes
        │
        ▼
 an LM writes a GitHub-style issue from the diff + a failing test + test output
        │
        ▼
 ~50k tasks, 128 repos, ~295 GB total
```

## Results that matter

| strategy | kept (yield) | cost per candidate | training value (ablation, % of SWE-bench Verified solved) |
|---|---|---|---|
| Combine | 96.9% | 0¢ | not tested |
| LM Modify | 56.0% | 0.38¢ | 5.7 ±1.5, weakest |
| Procedural (AST) | 40.2% | 0¢ | 8.6 ±1.8 |
| LM Rewrite | 35.0% | 3.93¢ | 8.8 ±1.7 |
| PR Mirror | 33.8% | 5.53¢ | 9.2 ±1.7, highest |

- **Yield** = % of candidate bugs that break at least one test. **Cost** is
  the LM spend per *candidate*, in cents (paper Table 1).
- **Ablation** (Table 4): Claude 3.7 Sonnet solves 1,000 tasks of each kind,
  Qwen 2.5 Coder 7B is fine-tuned on the solved runs, then tested on SWE-bench
  Verified. Only the bug strategy changes. PR Mirror, LM Rewrite and
  Procedural are within each other's error bars: effectively a tie.
- Overall, half of all candidate bugs survived validation, at about 2.3¢ each.
- **Storage:** one image per repo (~295 GB) instead of one per task. The paper
  estimates a SWE-bench-style build of the same size at 50–150 TB.
- **Trained model:** SWE-agent-LM-32B (Qwen 2.5 Coder 32B, fine-tuned) hits
  40.2% pass@1 on SWE-bench Verified. Training data: 5,016 runs of a strong
  model on SWE-smith tasks, keeping **only the runs that solved their task**
  (rejection sampling), at most 3 per task.

Ablation findings worth remembering:
- **Free procedural AST bugs train about as well as 3.93¢ LM rewrites.** Cheap
  wins.
- **Issue text matters.** LM-written issues work as well as real ones. Fixed
  templates do worse (6.4% vs 7.7%). Showing the failing test directly also
  hurt, because the model stopped writing its own reproduction script.
- **Harder tasks weren't better training data.** No clear trend across
  difficulty tiers.
- **More repos help** roughly logarithmically: diversity beats depth.

## What went wrong / limits

- Synthetic bugs aren't real bugs. An AST operator flip is a narrower
  distribution than the bugs humans actually write. That's why PR Mirror,
  the strategy closest to real changes, trained best.
- "≥1 test fails" only proves the bug is *detectable*, not that the issue
  text describes it well enough to be fair. That's the SWE-bench Verified
  problem again, now at 50k-task scale with no human review.

## The lesson in one line

**Tests are the scarce resource, not bugs.** Given working code and good
tests, you can mint thousands of verified tasks for pennies. Validation by
execution (does a test actually fail?) is what makes them trustworthy.

## Where this shows up in our code

| SWE-smith idea | `go_bugfix_gym/factory` |
|---|---|
| Procedural AST bugs | `factory/mutate/main.go`: 5 operators on Go's syntax tree |
| keep only if ≥1 test breaks | `judge_mutant()`: rejects `no_test_catches_it` |
| drop runs over 2 min | `judge_mutant()`: rejects `hangs` (20 s cap) |
| one environment per repo, shared by tasks | one correct package per source, shared build cache |
| LM-written issue text | **not yet**: we use a fixed template (`humanize()`), the variant the paper found weaker |
| FAIL_TO_PASS computed by running, not hand-written | every generated `task.json` is labelled by execution |

## Check yourself

1. Why is "at least one previously passing test now fails" the minimum bar
   for keeping a bug?
2. Procedural bugs are free and train as well as 3.93¢ LM rewrites. Why might
   they still be a worse *distribution* than real bugs?
3. Why did showing the agent the failing test make training *worse*?
4. What does one Docker image per repo buy you, and what does it cost in
   isolation between tasks?
5. In rejection-sampling fine-tuning, why keep only trajectories that solved
   the task, and what does that throw away?
