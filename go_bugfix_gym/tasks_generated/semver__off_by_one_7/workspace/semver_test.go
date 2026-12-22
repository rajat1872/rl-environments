package semver

import "testing"

func TestParseCore(t *testing.T) {
	version, err := Parse("1.2.3")
	if err != nil || version.Major != 1 || version.Minor != 2 || version.Patch != 3 {
		t.Fatalf("Parse(1.2.3) = %+v, %v", version, err)
	}
}

func TestCompareMajor(t *testing.T) {
	older, _ := Parse("1.9.9")
	newer, _ := Parse("2.0.0")
	if Compare(older, newer) != -1 {
		t.Fatalf("1.9.9 should sort before 2.0.0")
	}
}
