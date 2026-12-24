"""A real model as a harness policy, through any OpenAI-compatible chat API.

The harness only needs `policy.act(observation) -> text`. This class keeps the
conversation (system prompt, then observation / reply pairs), sends it to
`<base_url>/chat/completions` and returns the reply text unchanged. The env parses
that text exactly like it parses the scripted policies' turns.

Works with OpenAI, OpenRouter, Together, Groq, or a local vLLM / Ollama server:
anything that speaks the chat-completions format. Standard library only, so no
new dependency.

A failed API call is NOT the model's fault, so it raises ModelCallError instead of
returning garbage. The baseline runner records that rollout as reward None
(dropped like an infra error, Day 4), never as a 0.
"""

from __future__ import annotations

import json
import time
import urllib.error
import urllib.request

SYSTEM_PROMPT = (
    "You are fixing a bug in a small Go module by calling tools, one tool per turn. "
    "Each user message is the output of your previous tool call. "
    "Follow the reply format you are given exactly. Fix the bug itself; hidden tests "
    "run after you submit."
)

RETRYABLE_STATUS_CODES = {408, 409, 429, 500, 502, 503, 504}


class ModelCallError(Exception):
    """The API failed (network, rate limit, bad response). Infra, not a wrong answer."""


class ChatModelPolicy:
    def __init__(self, model: str, base_url: str, api_key: str, temperature: float = 1.0,
                 max_output_tokens: int = 4096, timeout_seconds: float = 180.0,
                 max_retries: int = 3, sleep=time.sleep):
        self.name = f"model:{model}"
        self.model = model
        self.endpoint = base_url.rstrip("/") + "/chat/completions"
        self.api_key = api_key
        self.temperature = temperature
        self.max_output_tokens = max_output_tokens
        self.timeout_seconds = timeout_seconds
        self.max_retries = max_retries
        self.sleep = sleep
        # shortcut: the full history is resent every turn; at 20 steps that fits any modern context window.
        self.messages: list[dict] = [{"role": "system", "content": SYSTEM_PROMPT}]

    def act(self, observation: str) -> str:
        self.messages.append({"role": "user", "content": observation})
        reply = self._complete()
        self.messages.append({"role": "assistant", "content": reply})
        return reply

    def _complete(self) -> str:
        body = json.dumps({
            "model": self.model,
            "messages": self.messages,
            "temperature": self.temperature,
            "max_tokens": self.max_output_tokens,
        }).encode()
        request = urllib.request.Request(self.endpoint, data=body, method="POST", headers={
            "Content-Type": "application/json",
            "Authorization": f"Bearer {self.api_key}",
        })

        # Retry only what can succeed on a second try (rate limits, 5xx, timeouts), with backoff.
        last_error = ""
        for attempt in range(self.max_retries + 1):
            try:
                with urllib.request.urlopen(request, timeout=self.timeout_seconds) as response:
                    payload = json.load(response)
                return payload["choices"][0]["message"]["content"] or ""
            except urllib.error.HTTPError as error:
                last_error = f"HTTP {error.code}"
                if error.code not in RETRYABLE_STATUS_CODES:
                    break
            except (urllib.error.URLError, TimeoutError) as error:
                last_error = f"connection: {error}"
            except (KeyError, IndexError, TypeError, json.JSONDecodeError) as error:
                last_error = f"unexpected response shape: {error!r}"
                break
            if attempt < self.max_retries:
                self.sleep(2 ** attempt)
        raise ModelCallError(f"{self.model}: {last_error}")
