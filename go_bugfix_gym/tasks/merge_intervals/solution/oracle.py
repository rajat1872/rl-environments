"""Oracle fix for merge_intervals: sort a copy of the input before merging."""

from pathlib import Path


def apply(workspace: Path) -> None:
    source_file = workspace / "intervals.go"
    source = source_file.read_text()

    buggy_import = "package intervals\n"
    fixed_import = 'package intervals\n\nimport "sort"\n'

    buggy_start = "\tmerged := []Slot{slots[0]}\n\tfor _, slot := range slots[1:] {\n"
    fixed_start = (
        "\t// Sort a copy so the caller's slice is left untouched.\n"
        "\tsorted := append([]Slot(nil), slots...)\n"
        "\tsort.Slice(sorted, func(left, right int) bool {\n"
        "\t\treturn sorted[left].Start < sorted[right].Start\n"
        "\t})\n\n"
        "\tmerged := []Slot{sorted[0]}\n\tfor _, slot := range sorted[1:] {\n"
    )
    assert buggy_start in source, "oracle patch no longer matches intervals.go"
    source = source.replace(buggy_import, fixed_import, 1).replace(buggy_start, fixed_start, 1)
    source_file.write_text(source)
