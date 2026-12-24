"""Baselines: difficulty buckets, the report, and a model policy talking to a fake chat API."""

import json
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

import pytest

if __name__ == "__main__":
    # The editor's Run button runs this file as a plain script; tests only work under pytest.
    raise SystemExit(pytest.main([__file__, "-v"]))

from go_bugfix_gym.baselines.chat_model_policy import ChatModelPolicy, ModelCallError
from go_bugfix_gym.baselines.run_baselines import build_report, difficulty_bucket, read_rows, render_markdown, run
from go_bugfix_gym.harness.policies import ReplayKnownFixPolicy
from go_bugfix_gym.harness.run_episode import find_task
from go_bugfix_gym.harness.trajectory import run_episode


def test_difficulty_buckets_at_the_edges():
    assert difficulty_bucket(0.0) == "unsolved"
    assert difficulty_bucket(1 / 8) == "hard"
    assert difficulty_bucket(1 / 3) == "hard"
    assert difficulty_bucket(0.5) == "medium"
    assert difficulty_bucket(2 / 3) == "easy"
    assert difficulty_bucket(7 / 8) == "easy"
    assert difficulty_bucket(1.0) == "always solved"


def test_report_numbers_and_buckets_come_from_model_rows_only():
    rows = (
        # model:a solves task_x 3/4, task_y 0/4, and one API failure that must be dropped
        [{"policy": "model:a", "task_id": "task_x", "sample": i, "reward": r, "steps": 6}
         for i, r in enumerate([1.0, 1.0, 1.0, 0.0])]
        + [{"policy": "model:a", "task_id": "task_y", "sample": i, "reward": 0.0, "steps": 20} for i in range(4)]
        + [{"policy": "model:a", "task_id": "task_y", "sample": 4, "reward": None, "steps": None}]
        # a scripted policy that always passes: it must NOT move task_y out of "unsolved"
        + [{"policy": "replay_known_fix", "task_id": t, "sample": 0, "reward": 1.0, "steps": 7}
           for t in ("task_x", "task_y")]
    )
    report = build_report(rows)

    model = report["policies"]["model:a"]
    assert model["dropped"] == 1 and model["k"] == 4
    assert model["metrics"]["pass@1"] == pytest.approx((3 / 4 + 0) / 2)
    assert model["metrics"]["pass^4"] == pytest.approx((0 + 0) / 2)      # task_x failed once, so not all 4
    assert model["metrics"]["pass@4"] == pytest.approx((1 + 0) / 2)
    assert report["buckets"]["easy"] == ["task_x"]
    assert report["buckets"]["unsolved"] == ["task_y"]
    assert "| unsolved | 1 | task_y |" in render_markdown(report)


def test_report_without_model_rows_says_so():
    rows = [{"policy": "noop", "task_id": "task_x", "sample": 0, "reward": 0.0, "steps": 1}]
    assert "No `model:` rollouts yet" in render_markdown(build_report(rows))


# ---------------------------------------------------------------- fake chat API

class FakeChatServer:
    """Answers /chat/completions from a script, or with an HTTP error, and records every request."""

    def __init__(self, replies=None, status=200):
        self.replies, self.status, self.requests = list(replies or []), status, []
        server = self

        class Handler(BaseHTTPRequestHandler):
            def do_POST(self):
                body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                server.requests.append({"path": self.path, "auth": self.headers.get("Authorization"), "body": body})
                if server.status != 200:
                    self.send_response(server.status)
                    self.end_headers()
                    return
                reply = server.replies.pop(0)
                payload = json.dumps({"choices": [{"message": {"role": "assistant", "content": reply}}]}).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(payload)))
                self.end_headers()
                self.wfile.write(payload)

            def log_message(self, *args):
                pass

        self.httpd = HTTPServer(("127.0.0.1", 0), Handler)
        self.base_url = f"http://127.0.0.1:{self.httpd.server_address[1]}/v1"
        threading.Thread(target=self.httpd.serve_forever, daemon=True).start()

    def close(self):
        self.httpd.shutdown()


def test_model_policy_drives_a_real_episode_to_pass(tmp_path):
    task_dir = find_task("lru_cache")
    # The "model" replies with the known-fix script, so the whole path is real except the model.
    server = FakeChatServer(replies=ReplayKnownFixPolicy(task_dir).script)
    try:
        policy = ChatModelPolicy("fake-model", server.base_url, "test-key")
        summary = run_episode(task_dir, policy, tmp_path)
    finally:
        server.close()

    assert summary.reward == 1.0 and summary.policy == "model:fake-model"
    first, last = server.requests[0], server.requests[-1]
    assert first["path"] == "/v1/chat/completions" and first["auth"] == "Bearer test-key"
    assert first["body"]["messages"][0]["role"] == "system"
    # Every turn resends the whole conversation: system + (observation, reply) pairs + the new observation.
    assert len(last["body"]["messages"]) == 1 + 2 * (len(server.requests) - 1) + 1


def test_api_failures_are_retried_then_dropped_not_scored_zero(tmp_path):
    server = FakeChatServer(status=503)
    sleeps = []
    try:
        def make_failing_policy(spec, task_dir, rng):
            return ChatModelPolicy("fake-model", server.base_url, "test-key", max_retries=2, sleep=sleeps.append)

        out_path = tmp_path / "rollouts.jsonl"
        rows = run(["model:fake-model"], [find_task("lru_cache")], 1, out_path, make_policy=make_failing_policy)
    finally:
        server.close()

    assert len(server.requests) == 3 and sleeps == [1, 2]       # 1 try + 2 retries, exponential backoff
    assert rows[0]["reward"] is None and rows[0]["outcome"] == "MODEL_ERROR"
    assert read_rows(out_path) == rows


def test_run_resumes_instead_of_repeating(tmp_path):
    out_path = tmp_path / "rollouts.jsonl"
    first = run(["noop"], [find_task("lru_cache")], 1, out_path)
    second = run(["noop"], [find_task("lru_cache")], 1, out_path)
    assert len(first) == 1 and second == [] and len(read_rows(out_path)) == 1
