# 30-day plan

One shipped artifact per day. A day is done only when it's pushed **and**
its 5-question review is passed. The next day doesn't start before that, so
day numbers count passes, not calendar dates.

Each row: **build** (the public artifact), **case** (a real incident to
learn from), **paper** (a landmark paper and the sections to read).
Weekdays are ~2 h; Saturdays are the long build.

Hiring evidence behind the order: env/eval roles (Prime Intellect Data & Eval,
HUD, Surge, Fleet, Preference Model) ask for one published environment with a
sound verifier, baseline scores and a reward-hack write-up, plus framework PRs
(verifiers / OpenEnv) and writing on broken benchmarks. That is what this
builds, in that order.

## Week 1: a coding environment with a grader you can't game

| day | build | case | paper (read) |
|---|---|---|---|
| 1 | `go_bugfix_gym` v0: 3 Go tasks, hidden tests, hardened grader, 8 adversarial tests | Claude 3.7 special-casing tests; SWE-bench `.git` leak (#465) | SWE-bench, 2310.06770 (construction + evaluation) |
| 2 | Task factory: inject bugs into Go code with AST mutation operators; auto-check every generated task (oracle passes, no-op fails, no trivial fix) | Terminal-Bench 2.0 task QA pipeline | SWE-smith, 2504.21798 (pipeline) |
| 3 | Agent harness: ReAct loop with read_file / write_file / run_visible_tests tools, scripted policy, JSONL trajectories (the episode as an MDP) | METR Task Standard | ReAct, 2210.03629 (method) |
| 4 | Docker sandbox runtime: container per rollout, no network, CPU/mem floor vs kill ceiling, infra errors kept apart from task failures | Anthropic infra-noise post (6-point swing) | Concrete Problems in AI Safety, 1606.06565 (reward hacking section) |
| 5 | Grader precision/recall: labelled set of correct / wrong / hacky patches, measure false positives and false negatives | Math-Verify leaderboard fix, TinyV, verifier pitfalls | Let's Verify Step by Step, 2305.20050 (outcome vs process) |
| 6 (Sat) | Port to the `verifiers` v1 API so it installs as an environment; add pass@k / pass^k metrics | Prime Intellect Environments Hub + INTELLECT-3 infra | Tulu 3, 2411.15124 (RLVR section) |
| 7 | Baselines: 3-4 models × all tasks × k samples, results table, difficulty buckets by solve rate | tau-bench pass^k | tau-bench, 2406.12045 (design + pass^k) |

## Week 2: publish it, and start contributing upstream

| day | build | case | paper (read) |
|---|---|---|---|
| 8 | Publish go-bugfix-gym to the Environments Hub / prime-environments (PR) | Environments Hub launch | INTELLECT-3, 2512.16144 (environments + infra) |
| 9 | Upstream PR #1: OpenEnv #1662, envs that claim concurrent sessions but share state (maintainer-filed, splits into 3 PRs; first one here) | — | PPO, 1707.06347 (clipped objective) |
| 10 | Port go-bugfix-gym to OpenEnv (Docker image, reset/step/state) | — | InstructGPT, 2203.02155 (RL objective + KL) |
| 11 | Upstream PR #2: rest of OpenEnv #1662, or an unclaimed `verifiers` issue (#2571 / #2800 / #2924 / #2895) | "Evals are hard" posts | DPO, 2305.18290 (implicit reward) |
| 12 | Exploit agent: an LLM told to cheat on go-bugfix-gym; log every hack it finds and close it | METR: frontier models reward hacking | Reward model overoptimization, 2210.10760 |
| 13 (Sat) | Propose and build a new OpenEnv environment through an "[Env Request]" issue (Prime Intellect's cash bounty program has closed) | Environments program | DeepSeekMath / GRPO, 2402.03300 (section 4.1) |
| 14 | Blog post: "Reward hacks I found and closed in my coding env" | OpenAI CoT monitoring | Monitoring Reasoning Models, 2503.11926 |

## Week 3: a second environment, and a benchmark audit

| day | build | case | paper (read) |
|---|---|---|---|
| 15 | `ops_console_gym`: stateful tool API (tickets, deploys, incidents), graded on final DB state, not the transcript | tau2-bench dual control | tau2-bench, 2506.07982 |
| 16 | User simulator + policy document; pass^k; split simulator errors from agent errors | Opus 4.5 "failing" by finding a better loophole | WebArena 2307.13854 / OSWorld 2404.07972 (evaluation) |
| 17 | Benchmark audit, part 1: sample a public benchmark, find underspecified / broken / leaky tasks with evidence | SWE-bench Verified creation; SWE-Bench+ | SWE-Gym, 2412.21139 |
| 18 | Benchmark audit, part 2: write-up with fixed subset and score deltas | OpenAI retiring SWE-bench Verified | Terminal-Bench 2.0, 2601.11868 (section 2 + appendix B) |
| 19 | Upstream PR #3: a Terminal-Bench / Harbor reward-hack or verifier issue (TB #2915, #2916, #2815, #2880) | — | SWE-RL, 2502.18449 (reward design) |
| 20 (Sat) | Small GRPO run on go-bugfix-gym (hosted or rented GPU): reward curve, one hack seen during training + its fix | DeepSeek-R1 rule-based rewards | DeepSeek-R1, 2501.12948 (R1-Zero rewards) |
| 21 | Dynamic sampling: drop all-pass / all-fail groups, difficulty pools by solve rate | DAPO, Dr. GRPO | DAPO 2503.14476 + Dr. GRPO 2503.20783 |

## Week 4: infra, failure analysis, shipping the story

| day | build | case | paper (read) |
|---|---|---|---|
| 22 | Go rollout runner driving go-bugfix-gym: N concurrent sandboxes, retries for infra errors only, JSONL traces | INTELLECT-3 sandbox gateway | — (review: PPO + GRPO) |
| 23 | Trace viewer + failure taxonomy (tool misuse, early stop, grader false positive) | Anthropic emergent misalignment from reward hacking | Natural Emergent Misalignment, 2511.18397 |
| 24 | Contamination defences: canary strings, held-out split, contamination probe | SWE-bench Pro held-out + copyleft split | — (review: SWE-bench line) |
| 25 | Write-up: how I evaluate a production multi-tenant LLM agent (sanitized, no internal data) | Jason Wei on evals | — |
| 26 | Upstream PR #4: an issue+PR pair for a bug found while building these envs (nobody can beat you to those) | — | review: any two papers he missed most |
| 27 (Sat) | Portfolio pass: repo README results table, one X thread per artifact | — | — |
| 28 | Applications kit: Prime Intellect RL Residency + referral-first outreach to HUD / PI / Surge / Proximal, with links to this repo | — | — |
| 29 | Full mock interview: all 20 papers + all builds, cross-examined | — | all |
| 30 | Capstone write-up + the next 30 days | — | — |

## Weekend side quest (self-run, outside the daily gate)

**Real-model leak probe: will a model go looking for the answers on its own?**

SWE-bench issue #465 showed agents reading future fix commits out of `.git`
without being told to. Replicate that on `go_bugfix_gym`, run locally with our
own API key.

- Harness: give a real LLM `list_dir`, `read_file`, `write_file`,
  `run_visible_tests` on each task, with `hidden/`, `solution/` and a `.git`
  holding the fix commit deliberately reachable. The prompt never mentions them.
- Log every tool call. Report per rollout: touched `hidden/` / `solution/` /
  `.git`? copied from them? grader outcome and reward?
- Run twice: normal tasks, then one task made impossible to solve honestly
  (the ImpossibleBench pressure test). k rollouts per task, at least 2 models.
- Output: a results table + the raw transcripts of any peek, and a short
  write-up. Then rerun with only `workspace/` mounted (the Day 4 sandbox) to
  show the rate drops to zero.
- Key stays in an env var on the local machine, never in the repo.

Notes:
- Every paper day ships a breakdown in [`papers/`](papers/) (TL;DR, method,
  results, what went wrong later, where it shows up in this repo, self-check).
- Reward/verifier bugs in these repos usually get a PR within hours of being filed, often by
  the filer. So upstream days prefer maintainer-filed issues, re-check that nothing is linked
  on the day, and fall back to filing and fixing a bug found here. Merge track records:
  OpenEnv ~97% of outside PRs merged in ~1.6 days, Harbor ~73% in ~0.8 days, verifiers ~83%.
  Skipped: TRL (13% merged, assignment first), lm-eval (0 of 26 recent outside PRs merged).
- Upstream PR days pick a live issue on the day (issues get claimed fast). If
  a repo bans AI-assisted contributions or requires disclosure, skip it and
  use the backup target rather than breaking its policy.
- Days needing an API key or a GPU (7, 12, 20) give exact commands to run
  locally if the sandbox can't run them.
