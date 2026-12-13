"""pass@k / pass^k: the estimators and the per-task averaging."""

from math import isclose

import pytest

if __name__ == "__main__":
    # The editor's Run button runs this file as a plain script; tests only work under pytest.
    raise SystemExit(pytest.main([__file__, "-v"]))

from go_bugfix_gym.metrics.pass_at_k import pass_at_k, pass_hat_k, summarize


def test_k_equals_one_is_the_plain_success_rate():
    assert pass_at_k(8, 3, 1) == pytest.approx(3 / 8)
    assert pass_hat_k(8, 3, 1) == pytest.approx(3 / 8)


def test_at_least_one_vs_all_k():
    # 4 of 8 attempts passed. Any 5 picked must include a pass; no 5 picked can all pass.
    assert pass_at_k(8, 4, 5) == 1.0
    assert pass_hat_k(8, 4, 5) == 0.0
    # 2 picked from 8 with 4 passes: C(4,2)/C(8,2) = 6/28 both pass, 1 - 6/28 at least one.
    assert isclose(pass_hat_k(8, 4, 2), 6 / 28)
    assert isclose(pass_at_k(8, 4, 2), 1 - 6 / 28)


def test_edges():
    assert pass_at_k(8, 0, 8) == 0.0 and pass_hat_k(8, 8, 8) == 1.0
    with pytest.raises(ValueError):
        pass_at_k(4, 1, 5)        # k larger than the samples we have
    with pytest.raises(ValueError):
        pass_hat_k(4, 5, 1)       # more correct than sampled


def test_pass_at_k_never_below_pass_hat_k():
    for samples in range(1, 9):
        for correct in range(samples + 1):
            for k in range(1, samples + 1):
                assert pass_at_k(samples, correct, k) >= pass_hat_k(samples, correct, k) - 1e-12


def test_summarize_weights_tasks_equally_and_drops_infra():
    rows = (
        [{"task_id": "easy", "reward": 1.0}] * 4
        + [{"task_id": "hard", "reward": 0.0}] * 3 + [{"task_id": "hard", "reward": 1.0}]
        + [{"task_id": "hard", "reward": None}]          # infra: dropped, not a failure
    )
    summary = summarize(rows, ks=[1, 4, 8])
    assert summary["dropped_infra"] == 1
    assert summary["skipped_ks"] == [8]                 # only 4 usable samples per task
    assert summary["per_task"]["hard"]["samples"] == 4
    assert summary["mean"]["pass@1"] == pytest.approx((1.0 + 0.25) / 2)
    assert summary["mean"]["pass^4"] == pytest.approx((1.0 + 0.0) / 2)
    assert summary["mean"]["pass@4"] == pytest.approx((1.0 + 1.0) / 2)
