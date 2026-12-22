# Progress

A day counts only after its artifact ships **and** its 5-question review is
passed in full.

| day | artifact | review |
|---|---|---|
| 1 | [`go_bugfix_gym` v0: hardened grader + 8 adversarial tests](go_bugfix_gym/) | passed 5/5, 2026-12-03 (3 retries) |
| 2 | [task factory: AST mutation + execution QA, 12 verified tasks](go_bugfix_gym/factory/) | passed 5/5, 2026-12-06 (4 retries) |
| 3 | [agent harness: ReAct loop, workspace-confined tools, JSONL trajectories](go_bugfix_gym/harness/) | passed 5/5, 2026-12-08 (1 retry) |
| 4 | [Docker sandbox: container per test run, no network, read-only workspace, memory floor vs kill ceiling, infra errors split from task failures](go_bugfix_gym/README.md#sandbox-day-4) | passed 5/5, 2026-12-10 (0 retries) |
| 5 | [grader audit: 17 labelled patches, two independent judges, precision 0.67 → 1.00, recall 0.86 → 1.00](go_bugfix_gym/audit/) | passed 5/5, 2026-12-13 (1 retry) |
| 6 | [verifiers v1 environment (`vf-validate` 15/15 in Docker) + pass@k / pass^k metrics](environments/go_bugfix/) | pending |

Outside the daily plan:

- 2026-12-22, [scale-up](SCALE_UP.md): 28 more source packages for the factory
  (31 in all, 385 hidden tests). One run: 849 mutation sites, 591 passed execution QA,
  173 tasks kept (cap 6 per package), 173/173 oracle PASS and no-op FAIL. `vf-validate`
  in Docker at `-c 2`: 176/176 valid (3 hand-written + 173 generated).
