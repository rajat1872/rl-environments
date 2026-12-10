"""Run `go test` inside a throwaway Docker container.

Turned on with GO_BUGFIX_SANDBOX=docker. Every call gets a brand new container
that can see exactly one folder, the module under test, read-only. So agent
code that runs during a test can't read the hidden tests, the oracle, other
episodes or the network, and can't leave files behind.

What counts as whose fault:
  - docker missing, daemon down, image missing      -> infra error, reward None
  - test code runs past the timeout                  -> task failure (agent's code hung)
  - killed for going over the memory ceiling         -> task failure (see README:
    the ceiling sits far above what any correct fix needs, and treating it as
    infra would let a failing policy turn a 0 into a dropped rollout)
"""

from __future__ import annotations

import os
import shutil
import subprocess
import uuid
from pathlib import Path

DEFAULT_IMAGE = "golang:1.26-bookworm"
MEMORY_FLOOR = "512m"      # --memory-reservation: what we ask the host to keep for us
MEMORY_CEILING = "2g"      # --memory: the hard kill line
CPU_CEILING = "2"
MAX_PROCESSES = 256        # stops fork bombs
NOBODY = "65534:65534"     # run as an unprivileged user, never root
CONTAINER_START_GRACE_SECONDS = 15  # container start-up isn't the agent's time

# Exit codes `docker run` uses for its own failures, not the container's.
DOCKER_FAILED_TO_RUN = {125: "docker could not create the container",
                        126: "command in the image could not be run",
                        127: "command not found in the image"}


def run_go_tests_in_container(module_dir: Path, cache_dir: Path, timeout_seconds: int):
    # Imported here because grade.py imports this module lazily; keeps one GoTestRun type.
    from .grade import GoTestRun, parse_go_test_json, tail

    docker_binary = shutil.which("docker")
    if docker_binary is None:
        return GoTestRun({}, "", infra_error="docker not found on PATH")

    image = os.environ.get("GO_BUGFIX_IMAGE", DEFAULT_IMAGE)
    memory_ceiling = os.environ.get("GO_BUGFIX_MEMORY_CEILING", MEMORY_CEILING)
    cache_dir.mkdir(parents=True, exist_ok=True)
    cache_dir.chmod(0o777)  # the container's user (nobody) must be able to write its build cache
    container_name = f"gobugfix-{uuid.uuid4().hex[:12]}"

    command = [
        docker_binary, "run", "--name", container_name,
        "--network", "none",
        "--read-only", "--tmpfs", "/tmp:rw,exec,size=512m",
        "--memory", memory_ceiling, "--memory-swap", memory_ceiling,
        "--memory-reservation", MEMORY_FLOOR,
        "--cpus", CPU_CEILING, "--pids-limit", str(MAX_PROCESSES),
        "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
        "--user", NOBODY,
        "-v", f"{module_dir.resolve()}:/workspace:ro",
        "-v", f"{cache_dir.resolve()}:/cache",
        "-w", "/workspace",
        "-e", "HOME=/tmp", "-e", "GOCACHE=/cache", "-e", "GOPATH=/tmp/gopath",
        "-e", "GOPROXY=off", "-e", "GOFLAGS=-mod=mod", "-e", "GOTOOLCHAIN=local",
        "-e", "CGO_ENABLED=0",
        image, "go", "test", "-json", "-count=1", "./...",
    ]

    try:
        try:
            completed = subprocess.run(command, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
                                       timeout=timeout_seconds + CONTAINER_START_GRACE_SECONDS)
        except subprocess.TimeoutExpired:
            # Killing the docker client doesn't stop the container; the finally block does.
            return GoTestRun({}, f"timed out after {timeout_seconds}s; container killed")
        except OSError as error:
            return GoTestRun({}, "", infra_error=f"could not start docker: {error}")

        output = completed.stdout
        if completed.returncode in DOCKER_FAILED_TO_RUN:
            return GoTestRun({}, tail(output), infra_error=f"{DOCKER_FAILED_TO_RUN[completed.returncode]}: "
                                                          f"{tail(output, max_lines=3)}")
        if _was_oom_killed(docker_binary, container_name):
            return GoTestRun({}, f"killed: went over the {memory_ceiling} memory ceiling\n" + tail(output))
        return GoTestRun(parse_go_test_json(output), tail(output))
    finally:
        # Removes the container whatever happened, and kills it if it's still running.
        subprocess.run([docker_binary, "rm", "-f", container_name], capture_output=True)


def _was_oom_killed(docker_binary: str, container_name: str) -> bool:
    inspect = subprocess.run([docker_binary, "inspect", "-f", "{{.State.OOMKilled}}", container_name],
                             capture_output=True, text=True)
    return inspect.stdout.strip() == "true"
