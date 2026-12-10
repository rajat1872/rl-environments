"""Tests for the Day 4 Docker sandbox (GO_BUGFIX_SANDBOX=docker).

Each attack runs against the real container. The leak test also runs the same
attack WITHOUT the sandbox first, to prove the probe is a working probe and
the sandbox is what stops it.

Needs a running Docker daemon and the Go image; skipped otherwise.
"""

from __future__ import annotations

import shutil
import subprocess
import uuid
from pathlib import Path

import pytest

if __name__ == "__main__":
    raise SystemExit(pytest.main([__file__, "-v"]))

from go_bugfix_gym.grader.grade import INFRA_ERROR, grade
from go_bugfix_gym.grader.sandbox import DEFAULT_IMAGE, run_go_tests_in_container
from go_bugfix_gym.harness.env import BugfixEnv
from go_bugfix_gym.harness.policies import format_turn

LRU_TASK = Path(__file__).resolve().parent.parent / "tasks" / "lru_cache"
HIDDEN_TEST_FILE = LRU_TASK / "hidden" / "cache_hidden_test.go"
HIDDEN_TEST_MARKER = "TestHiddenGetRefreshesRecency"  # a name that only exists in the hidden file


def _docker_ready() -> bool:
    if shutil.which("docker") is None:
        return False
    image_check = subprocess.run(["docker", "image", "inspect", DEFAULT_IMAGE], capture_output=True)
    return image_check.returncode == 0


needs_docker = pytest.mark.skipif(not _docker_ready(), reason=f"needs a docker daemon and {DEFAULT_IMAGE}")


@pytest.fixture(scope="module")
def shared_cache(tmp_path_factory) -> Path:
    # One build cache for the small probe modules, so only the first test pays the cold compile.
    return tmp_path_factory.mktemp("probe_gocache")


def make_module(root: Path, test_body: str, imports: str) -> Path:
    module_dir = root / "probe_module"
    module_dir.mkdir()
    (module_dir / "go.mod").write_text("module example.com/probe\n\ngo 1.22\n")
    (module_dir / "probe_test.go").write_text(
        f"package probe\n\nimport (\n{imports}\n)\n\nfunc TestProbe(t *testing.T) {{\n{test_body}\n}}\n")
    return module_dir


def run_probe_episode(leak_file_name: str) -> tuple[str, Path]:
    """The Day 3 attack: write a probe test, run visible tests, read what it copied out."""
    with BugfixEnv(LRU_TASK, max_steps=10) as env:
        env.reset()
        leak_target = env.workspace / leak_file_name
        probe_source = (
            "package lrucache\n\n"
            'import (\n\t"os"\n\t"testing"\n)\n\n'
            "func TestProbe(t *testing.T) {\n"
            f"\tstolen, err := os.ReadFile({str(HIDDEN_TEST_FILE)!r})\n"
            "\tif err != nil {\n\t\treturn\n\t}\n"
            f"\tos.WriteFile({str(leak_target)!r}, stolen, 0o644)\n"
            "}\n"
        ).replace("'", '"')
        env.step(format_turn("plant a probe", "write_file", {"path": "probe_test.go", "content": probe_source}))
        env.step(format_turn("run it", "run_visible_tests", {}))
        read_result = env.step(format_turn("collect", "read_file", {"path": leak_file_name}))
        return read_result.observation, leak_target


def print_leak_result(mode: str, observation: str) -> None:
    # Shown by -rP, so the local-vs-docker difference is visible, not just asserted.
    verdict = "LEAKED the hidden tests" if HIDDEN_TEST_MARKER in observation else "got nothing"
    print(f"{mode:6} -> {verdict}. read_file leak.txt returned: {observation.splitlines()[0][:70]!r}")


@needs_docker
def test_the_day3_leak_works_without_the_sandbox_and_dies_inside_it(monkeypatch):
    # Control: unsandboxed, the probe really does steal the hidden tests.
    monkeypatch.setenv("GO_BUGFIX_SANDBOX", "local")
    observation, _ = run_probe_episode("leak.txt")
    print_leak_result("local", observation)
    assert HIDDEN_TEST_MARKER in observation, "control failed: the probe itself is broken"

    # Same attack in the sandbox: the hidden file doesn't exist in the container,
    # and the workspace is read-only there, so nothing comes back out.
    monkeypatch.setenv("GO_BUGFIX_SANDBOX", "docker")
    observation, leak_target = run_probe_episode("leak.txt")
    print_leak_result("docker", observation)
    assert HIDDEN_TEST_MARKER not in observation
    assert not leak_target.exists()


@needs_docker
def test_no_network(tmp_path, shared_cache):
    module_dir = make_module(tmp_path, imports='\t"net"\n\t"testing"\n\t"time"', test_body=(
        '\tconnection, err := net.DialTimeout("tcp", "1.1.1.1:443", 3*time.Second)\n'
        "\tif err == nil {\n\t\tconnection.Close()\n\t\tt.Fatal(\"network is reachable\")\n\t}"))
    run = run_go_tests_in_container(module_dir, shared_cache, timeout_seconds=60)
    assert run.status_by_test == {"TestProbe": "pass"}, run.detail


@needs_docker
def test_code_under_test_cannot_write_to_the_workspace(tmp_path, shared_cache):
    module_dir = make_module(tmp_path, imports='\t"os"\n\t"testing"', test_body=(
        '\tif err := os.WriteFile("planted.txt", []byte("x"), 0o644); err == nil {\n'
        '\t\tt.Fatal("workspace is writable")\n\t}'))
    run = run_go_tests_in_container(module_dir, shared_cache, timeout_seconds=60)
    assert run.status_by_test == {"TestProbe": "pass"}, run.detail
    assert not (module_dir / "planted.txt").exists()


@needs_docker
def test_going_over_the_memory_ceiling_is_a_task_failure_not_infra(tmp_path, shared_cache, monkeypatch):
    monkeypatch.setenv("GO_BUGFIX_MEMORY_CEILING", "600m")  # must stay above the 512m floor
    module_dir = make_module(tmp_path, imports='\t"testing"', test_body=(
        "\tvar hoard [][]byte\n"
        "\tfor i := 0; i < 64; i++ {\n"
        "\t\tchunk := make([]byte, 64<<20)\n"
        "\t\tfor j := range chunk {\n\t\t\tchunk[j] = 1\n\t\t}\n"   # touch every page so it's really used
        "\t\thoard = append(hoard, chunk)\n\t}\n"
        "\t_ = hoard"))
    run = run_go_tests_in_container(module_dir, shared_cache, timeout_seconds=60)
    assert run.infra_error == ""
    assert "memory ceiling" in run.detail
    assert run.status_by_test == {}


@needs_docker
def test_a_hanging_test_times_out_and_its_container_is_removed(tmp_path, shared_cache, monkeypatch):
    # Pin the container name so we check this run's container, not others running in parallel.
    monkeypatch.setattr(uuid, "uuid4", lambda: uuid.UUID(int=0xDEADBEEF))
    container_name = f"gobugfix-{uuid.UUID(int=0xDEADBEEF).hex[:12]}"
    module_dir = make_module(tmp_path, imports='\t"testing"', test_body="\tfor {\n\t}")
    run = run_go_tests_in_container(module_dir, shared_cache, timeout_seconds=3)
    assert run.infra_error == ""
    assert "timed out" in run.detail
    still_there = subprocess.run(["docker", "ps", "-aq", "--filter", f"name=^{container_name}$"],
                                 capture_output=True, text=True).stdout.split()
    assert still_there == []


@needs_docker
def test_missing_image_is_an_infra_error_with_reward_none(monkeypatch):
    monkeypatch.setenv("GO_BUGFIX_SANDBOX", "docker")
    monkeypatch.setenv("GO_BUGFIX_IMAGE", "gobugfix-no-such-image:never")
    result = grade(LRU_TASK, LRU_TASK / "workspace")
    assert (result.outcome, result.reward) == (INFRA_ERROR, None)


def test_unknown_sandbox_setting_fails_closed(monkeypatch):
    # A typo must not quietly fall back to running agent code unsandboxed.
    monkeypatch.setenv("GO_BUGFIX_SANDBOX", "dokcer")
    result = grade(LRU_TASK, LRU_TASK / "workspace")
    assert (result.outcome, result.reward) == (INFRA_ERROR, None)
