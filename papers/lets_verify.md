# Let's Verify Step by Step

**Paper:** *Let's Verify Step by Step*
Lightman, Kosaraju, Burda, Edwards, Baker, Lee, Leike, Schulman, Sutskever, Cobbe. OpenAI, 2023.
[arXiv 2305.20050](https://arxiv.org/abs/2305.20050)
**Sections to read:** 1-2 (setup), 3 (large-scale: outcome vs process), 4.2 (active learning)
**Used in:** Day 5 (`go_bugfix_gym/audit`)

## TL;DR

- Two ways to train a reward model for multi-step reasoning: grade only the
  **final answer** (outcome supervision, ORM), or grade **every step** (process
  supervision, PRM).
- With humans labelling 800,000 individual steps of math solutions, the process
  reward model picked correct solutions much more reliably: the best-of-N system
  solved 78% of a representative subset of the MATH test set.
- Outcome rewards can't tell "right answer, sound reasoning" from "right answer,
  broken reasoning". Process rewards can, so they're harder to game.

## The problem it solves

A model writes a 10-step solution. To train it, or to pick the best of many
attempts, something has to score that solution.

- **Outcome supervision:** check the final answer. Cheap and automatic, but a
  solution with a wrong step 4 that luckily lands on the right number scores 1.0.
  The reward can't see *why* it was right.
- **Process supervision:** a human marks each step positive, negative or
  neutral. Expensive, but it finds the first wrong step, and a lucky guess no
  longer scores as well as real reasoning.

The question: is the expensive version actually better, given equal compute?

## How it works

1. A generator model writes many step-by-step solutions to MATH problems.
2. Humans label each step. That's **PRM800K**: 800,000 step-level labels.
3. Two reward models are trained:
   - **ORM:** predicts "is the final answer correct?" for the whole solution.
   - **PRM:** predicts "is this step correct?" for every step. A solution's score
     is the product of its steps' probabilities of being correct.
4. Evaluation is **best-of-N**: sample N solutions, let each reward model pick
   its favourite, and check whether that pick is right. A better reward model
   picks right more often, especially as N grows and there are more convincing
   wrong answers to resist.
5. **Active learning:** show labellers the solutions most likely to fool the
   current PRM (convincing-looking, wrong answer), not random ones. Each label
   then teaches more.

## Results that matter

| reward model | best-of-1860 on the MATH subset |
|---|---|
| majority voting (no reward model) | 69.6% |
| outcome reward model (ORM) | 72.4% |
| **process reward model (PRM)** | **78.2%** |

- The gap *grows* with N: more samples means more convincing wrong answers, and
  only the PRM reliably rejects them.
- Active learning made process labels about 2.6x more data-efficient.
- The PRM also generalized better to newer problems (AP Calculus, AMC) outside
  its training distribution.

## What went wrong later

- **It's expensive.** 800K human step labels is not something most teams can
  buy. Later work (Math-Shepherd and others) generates step labels
  automatically, by rolling out from each step and checking whether it can still
  reach the right answer.
- **For RL, outcome rewards won anyway.** DeepSeek-R1 (Day 20) trained with
  plain rule-based outcome rewards and explicitly avoided neural PRMs, because a
  learned reward model being optimized against gets **reward-hacked** (Day 12's
  topic). A PRM is a great *judge* for picking answers, and a fragile *target*
  for training.
- **"What is a step?"** For agents, a step is a tool call with side effects. A
  per-step judge for a coding agent is closer to "did this edit move us toward
  passing tests", which is an open research area.

## The lesson in one line

**A reward that only checks the final answer can't tell lucky from right. Know
what your grader can't see, and measure how often that matters.**

## Where this shows up in our code

| paper idea | here |
|---|---|
| outcome supervision | `grade()`: binary, hidden tests on the final workspace only |
| the ORM's blind spot (right answer, broken reasoning) | the audit's false positives: `sorts_by_end` and `floor_to_100ms` produce the right output on every test input, for the wrong reason |
| a stronger judge to check the cheap one | the reference tests in `audit/reference_tests/`: thousands of cases vs a simple model, used to *measure* the grader, not as the training reward |
| active learning: label what fools the current judge | how the audit's patches were chosen: written to fool the grader (right on the tests' inputs only), not at random |

## Check yourself

1. ORM vs PRM in one line each: what does each one grade?
2. Why does the PRM's advantage grow as N (samples per problem) grows?
3. Our grader is outcome-based. Name a patch from today's audit that an outcome
   check rewarded for the wrong reason, and what extra check caught it.
4. If process supervision judges better, why did DeepSeek-R1 deliberately use
   outcome rewards for RL training?
5. What did active learning change about *which* solutions humans labelled, and
   why does that make each label worth more?
