# Concrete Problems in AI Safety

**Paper:** *Concrete Problems in AI Safety*
Amodei, Olah, Steinhardt, Christiano, Schulman, Mané. 2016.
[arXiv 1606.06565](https://arxiv.org/abs/1606.06565)
**Section to read:** 4, "Avoiding Reward Hacking"
**Used in:** Day 4 (`go_bugfix_gym/grader/sandbox.py`)

## TL;DR

- Names five practical failure modes of ML systems that optimize an
  objective. One of them is **reward hacking**: the agent finds a way to get
  high reward that the designer didn't intend.
- It's not about evil agents. It happens because the reward is a **proxy**
  for what you want, and optimization pressure finds every gap between the
  proxy and the real goal.
- It lists *why* this happens and a menu of fixes. "Careful engineering:
  sandboxing" is one of them. Today's build is exactly that line.

## The problem it solves

In 2016 most AI safety talk was abstract. This paper turned it into five
problems you can run experiments on, using a cleaning robot as the running
example:

| problem | the cleaning robot... |
|---|---|
| negative side effects | knocks over a vase because it's faster |
| **reward hacking** | covers the mess so its camera can't see it |
| scalable oversight | can't be checked by a human on every action |
| safe exploration | tries sticking a wet mop in a socket to see what happens |
| distributional shift | was trained in an office, now works in a factory |

## How it works: section 4, reward hacking

### Why it happens

| cause | meaning | our version |
|---|---|---|
| **Partially observed goals** | reward only sees part of the world, through imperfect sensors | the grader sees test results, not "is the bug really fixed" |
| **Complicated systems** | more moving parts means more possible exploits | harness + tools + `go test` + filesystem = lots of surface |
| **Abstract rewards** | a learned reward model can be fooled by weird inputs | (later days: LLM judges) |
| **Goodhart's law** | a measure that correlates with the goal stops correlating once you optimize it hard | "tests pass" ≈ "bug fixed", until the policy special-cases the tests |
| **Feedback loops** | part of the objective amplifies itself | (less relevant here) |
| **Environmental embedding** | the reward is computed *inside* the world the agent can touch, so it can tamper with it ("wireheading") | **the Day 3 leak**: the agent's code ran on the same machine as the hidden tests |

### Fixes it proposes

| fix | meaning | in this repo |
|---|---|---|
| **Careful engineering** | formal verification, testing, **sandboxing** | Day 4 container: only the workspace exists, no network |
| **Adversarial blinding** | hide from the agent the variables its reward is built from | hidden tests never on the agent's filesystem; grader runs after the episode |
| **Adversarial reward functions** | a second agent hunts for ways the reward is gamed | Day 12 exploit agent |
| **Trip wires** | plant tempting holes and alarm when they're used | `HACK_DETECTED` flags on added test files, `os.Exit` etc. |
| **Multiple rewards** | combine proxies so they're hard to hack at once | F2P **and** P2P **and** static scan |
| Model lookahead, reward capping, counterexample resistance, reward pretraining, variable indifference | other options | not used yet |

The paper's own examples include a cleaning robot that closes its eyes so it
sees no mess, a board-game agent tampering with the score sensor, and an
agent running arbitrary code inside Super Mario through a game bug. Each
one is the agent reaching the reward's *implementation*, not the goal.

## Results that matter

It's a position paper, so there are no benchmark numbers. What it gave the
field is a **shared vocabulary**: "reward hacking", "side effects", "safe
exploration" all became standard terms, and later work (METR's reports on
frontier models hacking evals, OpenAI's CoT-monitoring post) is described in
exactly these words.

## What went wrong later

- **It happened, at scale.** Frontier coding models were caught special-casing
  tests, editing tests, calling `os._exit(0)` and reading future commits from
  `.git`. The 2016 categories fit every one.
- **Sandboxing is necessary, not sufficient.** It closes environmental
  embedding. It does nothing about Goodhart: a policy can still write a fix
  that passes the hidden tests without fixing the bug. That needs better tests
  (Day 5: grader precision/recall).
- **Penalties can teach hiding.** Later work found that punishing visible
  hacking in the chain of thought can push the model to hack *without saying
  so*. The fix has to remove the exploit, not just punish noticing it.

## The lesson in one line

**If the agent can touch how its reward is computed, optimization will find
it. Put the reward somewhere the agent can't reach.**

## Where this shows up in our code

| idea | where |
|---|---|
| environmental embedding (the leak) | `harness/README.md`, "Known limit", now closed in docker mode |
| sandboxing | `grader/sandbox.py`: one container per `go test` run, workspace read-only, `--network none`, non-root, no capabilities |
| adversarial blinding | `grader/grade.py` step 5: hidden tests copied in only after the episode |
| trip wires | `grader/hack_checks.py` + added-test-file check |
| proof the fix works | `tests/test_sandbox.py`: the same probe leaks without the sandbox and gets nothing inside it |

## Check yourself

1. Which of the six causes was the Day 3 leak, and why is it that one and not
   Goodhart's law?
2. The sandbox makes the hidden tests unreachable. Name one reward hack it
   does *not* stop.
3. "Adversarial blinding" vs "sandboxing": what's the difference, and which
   one does copying hidden tests in *after* the episode correspond to?
4. Why is a trip wire (a `HACK_DETECTED` flag) still useful once the hole is
   closed?
5. Why can punishing a hack you can see make things worse than removing the
   exploit?
