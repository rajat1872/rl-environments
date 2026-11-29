"""Oracle fix for lru_cache: a successful Get must move the key to the front."""

from pathlib import Path


def apply(workspace: Path) -> None:
    source_file = workspace / "cache.go"
    source = source_file.read_text()
    buggy = "\treturn node.Value.(*entry).value, true\n}"
    fixed = "\tcache.recency.MoveToFront(node)\n\treturn node.Value.(*entry).value, true\n}"
    assert buggy in source, "oracle patch no longer matches cache.go"
    source_file.write_text(source.replace(buggy, fixed, 1))
