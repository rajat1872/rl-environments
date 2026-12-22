import asyncio, sys
from openenv.core.env_server.mcp_types import CallToolAction
from forecasting_env.models import seasonal_naive_quantiles
from forecasting_env.server.forecasting_environment import ForecastingEnvironment

async def trial(env, seed):
    view = env.reset(seed=seed).metadata
    quantiles = seasonal_naive_quantiles(view["history"], view["seasonal_periods"][0], view["horizon"], view["quantile_levels"]).tolist()
    action = CallToolAction(tool_name="submit_forecast", arguments={"quantiles": quantiles})
    results = await asyncio.gather(*(env.step_async(action) for _ in range(4)))
    return sum(result.error is None for result in results)

async def main():
    env = ForecastingEnvironment(secret="s")
    scored = [await trial(env, seed) for seed in range(int(sys.argv[1]))]
    print("episodes with more than one scored submission:", sum(s > 1 for s in scored), "/", len(scored), "max scored in one episode:", max(scored))
asyncio.run(main())
