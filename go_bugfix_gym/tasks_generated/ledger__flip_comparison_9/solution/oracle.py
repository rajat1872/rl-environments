"""Oracle fix: restore the original, unmutated source file."""

from pathlib import Path


def apply(workspace: Path) -> None:
    original = Path(__file__).parent / "original_ledger.go"
    (workspace / "ledger.go").write_text(original.read_text())
