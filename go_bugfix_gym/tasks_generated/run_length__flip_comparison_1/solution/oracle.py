"""Oracle fix: restore the original, unmutated source file."""

from pathlib import Path


def apply(workspace: Path) -> None:
    original = Path(__file__).parent / "original_rle.go"
    (workspace / "rle.go").write_text(original.read_text())
