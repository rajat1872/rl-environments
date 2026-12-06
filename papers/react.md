# ReAct

**Paper:** *ReAct: Synergizing Reasoning and Acting in Language Models*
Yao, Zhao, Yu, Du, Shafran, Narasimhan, Cao. ICLR 2023.
[arXiv 2210.03629](https://arxiv.org/abs/2210.03629)
**Used in:** Day 3 (`go_bugfix_gym/harness`)

## TL;DR

- Let the model alternate **Thought → Action → Observation**, over and over:
  it writes a short line of reasoning, calls one tool, reads what came back,
  then decides the next step.
- Thinking without acting (chain-of-thought) makes things up. Acting without
  thinking (tool calls only) loses the plot. Interleaving the two fixes both.
- With only one or two examples in the prompt, it beat imitation-learning and
  RL baselines by 34 points of success rate on ALFWorld and 10 on WebShop.

## The problem it solves

Before ReAct there were two separate habits:

- **Reason only (chain-of-thought):** the model thinks step by step but only
  from what's in its head. When a fact is missing it invents one, and a wrong
  early step poisons everything after it (hallucination plus error
  propagation).
- **Act only:** the model issues tool calls (search, click, move) with no
  written plan. It gets real information but forgets why it's doing things,
  repeats itself and can't recover when a step fails.

ReAct puts the two in one loop, so the reasoning is grounded in real
observations and the actions follow a plan.

## How it works

The action space is the task's tools **plus "think"**. A thought changes
nothing in the world; it only updates the model's own context.

An illustration in the HotpotQA style (not copied from the paper):

```
Question: which magazine started first, Arthur's Magazine or First for Women?

Thought 1: I need both start dates. Search the first one.
Action 1:  search[Arthur's Magazine]
Obs 1:     Arthur's Magazine (1844-1846) was an American literary periodical...
Thought 2: 1844. Now the other one.
Action 2:  search[First for Women]
Obs 2:     First for Women is a woman's magazine ... started in 1989...
Thought 3: 1844 < 1989, so Arthur's Magazine was first.
Action 3:  finish[Arthur's Magazine]
```

- For question answering and fact checking (HotpotQA, FEVER) the tools are a
  tiny Wikipedia API: `search[entity]`, `lookup[string]`, `finish[answer]`.
- For interactive tasks (ALFWorld text household tasks, WebShop online
  shopping) the actions are the environment's own commands, and thoughts are
  used sparsely: plan, track progress, notice something went wrong.
- No training. It's few-shot prompting: a handful of hand-written example
  trajectories in the prompt teach the format.

## Results that matter

| benchmark | what ReAct showed |
|---|---|
| ALFWorld | +34 points absolute success over imitation/RL baselines, from 1-2 examples |
| WebShop | +10 points absolute success over imitation/RL baselines |
| HotpotQA / FEVER | fewer hallucinations than chain-of-thought, because facts come from search; best scores came from *combining* ReAct with chain-of-thought (fall back from one to the other) |

The ablation that matters most: **Act-only** (same tools, no thoughts) does
worse than ReAct. The thoughts are doing real work, not decoration.

## What went wrong later

- **Loops.** The paper's own error analysis: the model can repeat the same
  thought and action and never get out. Every agent harness since has a step
  budget for this reason (ours: `max_steps`, then auto-submit).
- **Bad observations derail it.** If a search returns nothing useful, the
  next thought is built on nothing. Garbage in, garbage reasoning out.
- **Format is fragile.** Free text has to be parsed into an action. Modern
  APIs replaced the `Action: search[...]` text with structured tool calls, but
  the Thought → tool call → result loop is the same. It's the skeleton of
  nearly every coding agent (SWE-agent, OpenHands and so on).
- **It's prompting, not learning.** ReAct doesn't improve the model. RL on
  ReAct-style trajectories (the reason this repo exists) is how you make the
  policy actually better at the loop.

## The lesson in one line

**An agent is a loop: think, call one tool, read the result, repeat. The
environment's job is to run that loop safely and score where it ends.**

## Where this shows up in our code

| ReAct idea | `go_bugfix_gym/harness` |
|---|---|
| Thought / Action / Observation turns | the turn format parsed by `parse_action()` in `env.py` |
| task-specific action space | 4 tools + `submit` in `tools.py`: `list_files`, `read_file`, `write_file`, `run_visible_tests` |
| `finish[answer]` ends the episode | `submit` ends the episode and triggers the grader |
| repeated-action loops | `max_steps` budget; on exhaustion the workspace is auto-submitted (`truncated=True`) |
| few-shot example trajectories | `ReplayKnownFixPolicy` writes a full, well-formed trajectory; the JSONL logs are the same shape a model would be trained or prompted on |
| a trajectory is (thought, action, observation)* | one JSONL line per step in `trajectory.py` |

## Check yourself

1. What goes wrong with chain-of-thought alone, and what goes wrong with
   actions alone? How does interleaving fix each one?
2. A "thought" is an action that doesn't change the environment. So why does
   adding it help, and what did the Act-only ablation show?
3. Why does every ReAct-style harness need a step budget? What did the paper
   see without one?
4. ReAct is prompting. Where does RL come in, and what would the reward be in
   this repo?
5. In our harness, why does a malformed turn cost a step instead of crashing
   the episode or being silently retried?
