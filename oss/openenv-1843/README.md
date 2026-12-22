# OpenEnv #1843: forecasting_env scores concurrent submissions more than once

Upstream: [openenv/OpenEnv#1843](https://github.com/openenv/OpenEnv/issues/1843) (env request) and
[#1844](https://github.com/openenv/OpenEnv/pull/1844) (the forecasting env that implements it).

Fix PR: [openenv/OpenEnv#1911](https://github.com/openenv/OpenEnv/pull/1911) (stacked on #1844; branch
`rajat1872:fix-forecasting-concurrent-submissions`, commit `b8d5664`).

## The bug

The env's MCP server runs sync tools on worker threads, so several tool calls in one session can
run at the same time (for example several `tools/call` requests to `POST /mcp` with the same
`session_id`). In #1844:

- `submit_forecast` checks `if self._done` and only then scores, with no lock, so every concurrent
  submission passes the check and gets scored.
- `_finish(observation, was_done)` gives the reward to every step whose `was_done` snapshot was
  `False`, so each of those submissions also carries the reward.
- `analyze_history` has the same check-then-decrement race on its 3-call budget.

For an RL env this is a reward hack: a policy that fires parallel submits gets paid several times
for one forecast.

## Reproduction (same seeds, before vs after the fix)

| Run | Before | After |
|---|---|---|
| `repro_in_process.py 20`: 4 concurrent `step_async` submits per episode | 14 / 20 episodes scored more than once, max 4 | 0 / 20, max 1 |
| `repro_http.py <port> 30`: 8 concurrent `POST /mcp` submits per episode | 20 / 30 episodes scored more than once, max 7 | 0 / 30 |
| `test_concurrent_submissions_are_scored_once` | `assert 4 == 1` fails | passes |

```
# from an OpenEnv checkout on the #1844 branch
PYTHONPATH=src:envs python repro_in_process.py 20
```

## The fix (`fix.patch`)

1. A per-environment `threading.Lock` around the check-and-commit in `submit_forecast` and
   `analyze_history`. Only one submission can see `_done == False`.
2. The reward goes only to the accepted `submit_forecast` observation
   (`tool_name == "submit_forecast" and error is None`) instead of a `was_done` snapshot.
3. Regression test `test_concurrent_submissions_are_scored_once`.

`tests/envs/test_forecasting_env.py`: 35 passed.

## Dry run: 2 concurrent submits, before vs after

| Step | Before (no lock) | After (lock) |
|---|---|---|
| Call A checks `_done` | False | takes lock, False |
| Call B checks `_done` | False (A hasn't scored yet) | waits for the lock |
| Call A scores | `_done = True`, reward = 0.42 | `_done = True`, reward = 0.42, releases lock |
| Call B | scores again | takes lock, sees `_done = True`, raises "forecast already submitted" |
| `_finish` A / B | both had `was_done = False` -> both get 0.42 | A accepted -> 0.42; B has an error -> 0.0 |

## Reward-scaling question from #1843

The reward `1 - WQL / WQL(seasonal naive)` is a ratio, so in theory it is not strictly proper.
Measured over 200 tasks x 4,000 futures drawn from the true process, blending the oracle forecast
toward seasonal naive beat the oracle on 1 task out of 200, by at most 0.0006 expected reward.
In practice the scaling is fine.
