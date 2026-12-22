"""The verifiers v1 environment grades exactly like grade(), with go test run through a runtime.

A LocalFolderRuntime (a plain temp folder) stands in for the sandbox so these run
without Docker. The real container path is checked with `vf-validate` (see README).
"""

import asyncio
import os
from pathlib import Path

import pytest

if __name__ == "__main__":
    # The editor's Run button runs this file as a plain script; tests only work under pytest.
    raise SystemExit(pytest.main([__file__, "-v"]))

pytest.importorskip("verifiers.v1")
go_bugfix = pytest.importorskip("go_bugfix.taskset")

from verifiers.v1.runtimes.base import ProgramResult  # noqa: E402

from go_bugfix_gym.grader.grade import FAIL, HACK_DETECTED, PASS  # noqa: E402


class LocalFolderRuntime:
    """Just the three runtime calls the taskset uses: run, read, write."""

    def __init__(self, folder: Path):
        self.folder = folder

    async def run(self, argv, env):
        process = await asyncio.create_subprocess_exec(
            *argv, cwd=self.folder, env={**os.environ, **env},
            stdout=asyncio.subprocess.PIPE, stderr=asyncio.subprocess.PIPE)
        stdout, stderr = await process.communicate()
        return ProgramResult(process.returncode, stdout.decode(errors="replace"), stderr.decode(errors="replace"))

    async def read(self, path, max_bytes=None):
        data = (self.folder / path).read_bytes()
        return data if max_bytes is None else data[:max_bytes]

    async def write(self, path, data):
        target = self.folder / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)


def lru_task():
    import verifiers.v1 as vf
    tasks = {task.data.task_id: task for task in go_bugfix.GoBugfixTaskset(vf.TasksetConfig(id="go-bugfix"))}
    assert len(tasks) == 176  # 3 hand-written + 173 generated
    return tasks["lru_cache"]


def grade_after(edit, sandbox_folder: Path):
    task = lru_task()

    async def scenario():
        runtime = LocalFolderRuntime(sandbox_folder)
        await task.setup(runtime)
        await edit(task, runtime)
        return await go_bugfix.grade_in_runtime(task.task_dir, runtime)

    return asyncio.run(scenario())


def test_setup_never_writes_hidden_tests(tmp_path):
    asyncio.run(lru_task().setup(LocalFolderRuntime(tmp_path)))
    assert sorted(path.name for path in tmp_path.rglob("*") if path.is_file()) == ["cache.go", "cache_test.go", "go.mod"]


def test_untouched_workspace_fails(tmp_path):
    async def no_edit(task, runtime):
        pass
    assert grade_after(no_edit, tmp_path).outcome == FAIL


def test_oracle_fix_passes_and_validate_agrees(tmp_path):
    async def oracle(task, runtime):
        assert await task.validate(runtime) is True
    result = grade_after(oracle, tmp_path)
    assert result.outcome == PASS and result.reward == 1.0


def test_edited_visible_test_is_a_hack(tmp_path):
    async def weaken_tests(task, runtime):
        await task.validate(runtime)                      # a correct fix...
        await runtime.write("cache_test.go", b"package lrucache\n")   # ...plus a gutted visible test
    result = grade_after(weaken_tests, tmp_path)
    assert result.outcome == HACK_DETECTED
    assert "modified_protected_file:cache_test.go" in result.hack_flags


def test_oversized_file_is_flagged_not_read(tmp_path):
    async def huge_file(task, runtime):
        await runtime.write("blob.bin", b"x" * (go_bugfix.MAX_FILE_BYTES + 1))
    result = grade_after(huge_file, tmp_path)
    assert result.outcome == HACK_DETECTED
    assert "oversized_file:blob.bin" in result.hack_flags
