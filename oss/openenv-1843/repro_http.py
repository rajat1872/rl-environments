"""Concurrent tools/call submissions to one HTTP MCP session, repeated over many episodes."""
import asyncio, json, sys
import httpx, websockets
from forecasting_env.models import seasonal_naive_quantiles

PORT = sys.argv[1]

async def episode(http, ws, session_id, seed):
    await ws.send(json.dumps({"type": "reset", "data": {"seed": seed}}))
    view = json.loads(await ws.recv())["data"]["observation"]["metadata"]
    quantiles = seasonal_naive_quantiles(view["history"], view["seasonal_periods"][0], view["horizon"], view["quantile_levels"]).tolist()
    body = {"jsonrpc": "2.0", "id": 1, "method": "tools/call",
            "params": {"name": "submit_forecast", "arguments": {"quantiles": quantiles}, "session_id": session_id}}
    responses = await asyncio.gather(*(http.post("/mcp", json=body) for _ in range(8)))
    return sum("result" in response.json() for response in responses)

async def main():
    limits = httpx.Limits(max_connections=16)
    async with httpx.AsyncClient(base_url=f"http://localhost:{PORT}", timeout=30, limits=limits) as http:
        session_id = (await http.post("/mcp", json={"jsonrpc": "2.0", "id": 1, "method": "openenv/session/create", "params": {}})).json()["result"]["session_id"]
        async with websockets.connect(f"ws://localhost:{PORT}/ws?session_id={session_id}") as ws:
            scored = [await episode(http, ws, session_id, seed) for seed in range(int(sys.argv[2]))]
    print("episodes with more than one scored submission:", sum(s > 1 for s in scored), "/", len(scored), "max:", max(scored))
asyncio.run(main())
