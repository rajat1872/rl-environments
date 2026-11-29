"""Oracle fix for token_bucket: keep fractional seconds when refilling."""

from pathlib import Path


def apply(workspace: Path) -> None:
    source_file = workspace / "limiter.go"
    source = source_file.read_text()
    buggy = (
        "\telapsedSeconds := int(now.Sub(limiter.lastRefill).Seconds())\n"
        "\tearnedTokens := float64(elapsedSeconds) * limiter.tokensPerSecond\n"
    )
    fixed = (
        "\telapsedSeconds := now.Sub(limiter.lastRefill).Seconds()\n"
        "\tearnedTokens := elapsedSeconds * limiter.tokensPerSecond\n"
    )
    assert buggy in source, "oracle patch no longer matches limiter.go"
    source_file.write_text(source.replace(buggy, fixed, 1))
