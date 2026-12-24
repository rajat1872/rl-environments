# τ-bench: A Benchmark for Tool-Agent-User Interaction in Real-World Domains

Shunyu Yao, Noah Shinn, Pedram Razavi, Karthik Narasimhan (Sierra), June 2024.
[arXiv 2406.12045](https://arxiv.org/abs/2406.12045) · Day 7 of the plan.

## TL;DR

- An agent talks to a **simulated user** (an LLM playing a customer) while calling domain APIs under a written policy (retail returns, airline changes).
- Success is checked by comparing the **final database state** with the annotated goal state, not by reading the conversation.
- It introduced **pass^k**: the chance that *all k* tries of the same task succeed. The best model at the time (gpt-4o) passed under 50% of tasks once, and under 25% of retail tasks 8 times in a row.

## The problem it solves

Agent benchmarks before it mostly had one-shot instructions and no user. Real agents
talk to people, ask for missing information, and must follow rules ("refunds go to the
original payment method"). And a business doesn't care whether the agent *can* do the
task; it cares whether it does it **every time**. A metric that reports best-of-k hides
exactly that.

## How it works

```
user simulator (LLM, temperature 1.0) <--chat--> agent (tools + policy doc)
                                                   |
                                         API calls change a database
                                                   |
             end of conversation: final DB state == annotated goal state ?  -> 1 / 0
```

- **Two domains:** τ-retail (115 tasks) and τ-airline (50 tasks).
- **User simulator:** gpt-4-0613 at temperature 1.0. The agent ran at temperature 0.0, so the
  run-to-run variation comes from the user, just like real customers.
- **Reward:** outcome-only and checkable by code: the database either matches or it doesn't.
  Nothing scores the wording of the conversation.
- **pass^k:** with n trials per task and c successes, `pass^k = mean over tasks of C(c,k) / C(n,k)`.
  pass@k (at least one of k works) is `1 - C(n-c,k) / C(n,k)`. Same estimators as our
  `metrics/pass_at_k.py`.

## Results that matter

pass^1 (that is, plain success rate), function-calling agents:

| model | retail | airline |
|---|---|---|
| gpt-4o | 61.2 | 35.2 |
| gpt-4-turbo | 57.7 | 32.4 |
| claude-3-opus | 44.2 | 34.7 |
| mistral-large | 30.7 | 22.4 |
| gpt-3.5-turbo | 20.0 | 10.8 |
| meta-llama-3-70B | 14.8 | 14.4 |

- pass^k falls fast as k grows: gpt-4o's retail pass^8 is under 25%, against 61.2% for pass^1.
- On 36 failed gpt-4o retail conversations they traced to the agent: about 55% were wrong
  arguments or wrong information, 25% wrong decisions or broken policy rules, and 19% only
  partly handled a request with several parts.

## What went wrong later

- **The user simulator is part of the benchmark.** If the simulated user makes a mistake or
  says something ambiguous, the agent fails a task it handled correctly. The authors fixed
  four tasks whose user instructions had typos or ambiguities during their own analysis.
- **Single control.** Only the agent could act; the user just talked. τ²-bench (2025,
  [arXiv 2506.07982](https://arxiv.org/abs/2506.07982)) added a telecom domain where the
  user must also act on their own device, plus code fixes. The τ-bench repo now points
  users to τ²-bench.
- **pass^k caught on.** Sierra's own follow-up notes that pass^k has become a standard way
  labs report agent reliability. You now see it next to pass@1 in model announcements.

## The lesson in one line

**Check the end state with code, simulate the messy parts, and report pass^k, because
"works sometimes" and "works every time" are different products.**

## Where this shows up in our code

| τ-bench idea | here |
|---|---|
| reward = final state checked by code | hidden tests on the final workspace ([`grader/grade.py`](../go_bugfix_gym/grader/grade.py)) |
| pass^k | [`metrics/pass_at_k.py`](../go_bugfix_gym/metrics/pass_at_k.py), reported per policy by [`baselines/run_baselines.py`](../go_bugfix_gym/baselines/run_baselines.py) |
| models × tasks × k trials, one results table | [`baselines/`](../go_bugfix_gym/baselines/) (Day 7) |
| failure analysis by category | trajectory JSONL per rollout ([`harness/trajectory.py`](../go_bugfix_gym/harness/trajectory.py)) |
| no user simulator | our tasks have no user: the bug report is the whole instruction. Adding a simulated "issue reporter" who answers clarifying questions is the τ-bench direction for a later day. |

## Check yourself

1. gpt-4o's retail pass^1 is 61.2% but pass^8 is under 25%. In one sentence, what does that gap say about the agent?
2. The agent ran at temperature 0. Where did the run-to-run variation come from, and why is that realistic?
3. Why check the database at the end instead of grading the conversation?
4. Our Go tasks have no user. Name one failure τ-bench can measure that our environment can't.
