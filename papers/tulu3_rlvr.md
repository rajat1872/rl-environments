# Tülu 3: the RLVR part (Reinforcement Learning with Verifiable Rewards)

**Paper:** Lambert et al., *Tülu 3: Pushing Frontiers in Open Language Model Post-Training*, AI2, 2024. [arXiv 2411.15124](https://arxiv.org/abs/2411.15124)
**Sections to read:** 6 (RLVR), mainly 6.1 (data) and 6.2 (recipe and findings). Skip the SFT/DPO sections for this day.

## TL;DR

- RLVR is plain RL (they used PPO) where the reward model is swapped for a **checker**: 10 points if a program says the answer is right, 0 otherwise. No learned judge.
  - Before this, RLHF was the recipe: humans compare answers, a **reward model** (a neural net) learns to guess their preference, and PPO trains the policy to score high on that guess. Under that pressure the policy finds where the guess is wrong (reward hacking).
  - RLVR keeps PPO and changes only where the reward comes from: a program that knows the answer. "Plain RL" means the algorithm is nothing new.
  - Example, GSM8K's first training problem: "Natalia sold clips to 48 of her friends in April, and then she sold half as many clips in May. How many clips did Natalia sell altogether in April and May?" The checker pulls the final number out of the response: 72 scores 10, anything else 0. The working before it isn't checked.
- It is the name for what every reasoning-RL run since does: GSM8K/MATH answers checked by exact match, instruction constraints checked by code.
  - Tulu 3 (AI2, Nov 2024) didn't invent rewarding a checked answer (code RL already rewarded passing unit tests). It made it a clear recipe and gave it the name that stuck. DeepSeek-R1 (Jan 2025, Day 20) did the same at much larger scale, with GRPO instead of PPO.
  - Exact match: extract the final answer and compare it with the known one. Constraint checked by code: a few lines per rule, e.g. "no commas" is `"," not in response` and "at least 300 words" is `len(response.split()) >= 300` (illustrations, not Tulu 3's code).
- It helped the skills it targeted, a little, and still **overoptimized** when the policy was allowed to drift too far (too much KL).
  - Targeted skills are the three it trained on: GSM8K, MATH, IFEval. 8B gained 1-3 points; 70B gained nothing on GSM8K. RL only learns from problems the model *sometimes* solves (always 0 or always 10 leaves nothing to reinforce), and after SFT and DPO the model already solved most of them.
  - Checked vs unchecked: the reward sees only the final answer or the one rule. Everything else (the working, writing quality, knowledge, coding, chat, safety) earns nothing and is protected only by the KL penalty. Low β makes drifting cheap, so the model trades unchecked skills for small gains on checked ones.
  - How they knew: a separate evaluation suite the training never sees (the benchmarks' test splits, plus knowledge, coding, chat and safety benchmarks). Low-β runs reached GSM8K 89.4 and IFEval 84.8 there, but the suite's average fell, so they weren't shipped. Without a second measurement the optimizer can't see, overoptimization is invisible: the reward curve just keeps going up.

## The problem it solves

RLHF trains against a learned reward model. A learned reward model is a fuzzy proxy, and a policy optimized hard against it finds its blind spots (Day 4, Day 5). For some skills you don't need a proxy at all: a math answer is right or wrong, and "answer in exactly 3 bullet points" can be checked with a few lines of code. RLVR asks: for those skills, why not reward the check itself?

## How it works

```
prompt x  ->  policy writes y  ->  verifier(x, y)  ->  10 if correct else 0
                                                      minus  β · KL(policy || reference)
                                         PPO update  <-'
```

- **Objective:** maximize the verifier's reward minus a KL penalty that keeps the policy near the starting model. Same shape as RLHF, with the reward model replaced by `v(x, y) = α if correct else 0`, α = 10 (picked in pilot runs, not tuned).
- **Algorithm:** PPO, run after DPO. The value model starts from a general reward model. Completions that don't end properly (no EOS) get −10. Dropout off, advantages normalized.
- **Data:** about 30K prompts total, every one with a programmatic check:

| domain | prompts | check |
|---|---|---|
| GSM8K train | 7,473 | exact match on the extracted final number |
| MATH train | 7,500 | exact match after answer extraction |
| IFEval-style constraints | 14,973 | a small verifier per constraint ("no commas", "at least 300 words") |

- **KL:** they swept β over 0.1, 0.05, 0.03 and 0.01. The final 8B used 0.05.

## Results that matter

| model | GSM8K: DPO → RLVR | MATH: DPO → RLVR | IFEval: DPO → RLVR |
|---|---|---|---|
| 8B | 84.3 → 87.6 | 42.0 → 43.7 | 81.1 → 82.4 |
| 70B | 93.5 → 93.5 | 62.3 → 63.0 | 82.6 → 83.2 |

What they found while tuning it:

- **Verifiable reward alone beat verifiable reward + reward-model score.** Adding the RM score made results noisier.
- **Value model from a general RM worked best** (vs. other inits).
- **Overoptimization happens.** Lower β lets the policy drift further (more KL), and average scores across all benchmarks drop. Some 8B runs pushed GSM8K to 89.4 and IFEval to 84.8, but hurt everything else, so they weren't shipped.
- Gains shrink with scale: modest at 70B, none on GSM8K.

## What went wrong later

- **"Verifiable" is only as good as the verifier.** An exact-match checker can't see reasoning, so right-for-the-wrong-reason passes (Day 5's ORM blind spot). Answer-extraction bugs create false negatives: TinyV (Day 5) found that over 38% of responses were wrongly marked as failures.
- **PPO dropped out.** DeepSeek-R1 (Day 20) kept the verifiable reward but swapped PPO for GRPO, which drops the value model and compares samples within a group.
- **The idea took over.** Coding RL, including this repo, is RLVR: hidden tests are the verifier. The open question moved from "does it work" to "how do you build verifiers for fuzzy skills".

## The lesson in one line

**When a skill can be checked by a program, reward the check, not a model of the check. But keep a KL leash on the policy, and remember the check has blind spots too.**

## Where this shows up in our code

| paper idea | here |
|---|---|
| the verifier `v(x, y)` | `grader/grade.py`: hidden tests by name, 1.0 or 0.0, no learned judge |
| "only the verifiable reward" | the verifiers environment's single reward, `hidden_tests_pass` in `environments/go_bugfix/go_bugfix/taskset.py` |
| non-EOS completions get a penalty | the closest thing here: truncated episodes are auto-submitted and graded (Day 3), not penalized |
| measuring the policy, not one sample | `metrics/pass_at_k.py`: pass@k and pass^k over repeated rollouts |
| verifier blind spots | `audit/` (Day 5): precision/recall of the verifier itself |

## Check yourself

1. RLVR replaces one component of the RLHF objective. Which one, and what stays the same?
2. Why would adding a reward-model score on top of the verifier make results worse, not better?
3. Lower β gave higher GSM8K in some runs, but they didn't ship it. Why?
4. Name one way a "verifiable" reward can still be wrong, using a patch from our Day 5 audit.
