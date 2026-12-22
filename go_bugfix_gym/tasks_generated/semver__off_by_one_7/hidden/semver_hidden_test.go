package semver

import (
	"reflect"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func mustParse(t *testing.T, text string) Version {
	t.Helper()
	version, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	return version
}

func TestHiddenParseStripsV(t *testing.T) {
	defer failOnPanic(t)
	if got := mustParse(t, "v4.5.6").String(); got != "4.5.6" {
		t.Fatalf("Parse(v4.5.6).String() = %q", got)
	}
}

func TestHiddenParseRejectsTwoParts(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Parse("1.2"); err == nil {
		t.Fatalf("Parse(1.2) should fail")
	}
}

func TestHiddenParseRejectsLeadingZero(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Parse("1.02.3"); err == nil {
		t.Fatalf("Parse(1.02.3) should fail: leading zero")
	}
}

func TestHiddenParseAcceptsZero(t *testing.T) {
	defer failOnPanic(t)
	if got := mustParse(t, "0.0.0"); got.Major != 0 || got.Minor != 0 || got.Patch != 0 {
		t.Fatalf("Parse(0.0.0) = %+v", got)
	}
}

func TestHiddenParseRejectsEmptyNumber(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Parse("1..3"); err == nil {
		t.Fatalf("Parse(1..3) should fail")
	}
}

func TestHiddenParseRejectsEmptyIdentifier(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Parse("1.0.0-rc..1"); err == nil {
		t.Fatalf("Parse(1.0.0-rc..1) should fail")
	}
}

func TestHiddenParsePrereleaseIdentifiers(t *testing.T) {
	defer failOnPanic(t)
	if got := mustParse(t, "1.0.0-beta.2").Prerelease; !reflect.DeepEqual(got, []string{"beta", "2"}) {
		t.Fatalf("Prerelease = %v, want [beta 2]", got)
	}
}

func TestHiddenCompareMinor(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "1.10.0"), mustParse(t, "1.9.0")) != 1 {
		t.Fatalf("1.10.0 should sort after 1.9.0")
	}
}

func TestHiddenComparePatch(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "1.0.1"), mustParse(t, "1.0.2")) != -1 {
		t.Fatalf("1.0.1 should sort before 1.0.2")
	}
}

func TestHiddenEqualVersionsCompareZero(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "3.1.4-rc.1"), mustParse(t, "v3.1.4-rc.1")) != 0 {
		t.Fatalf("equal versions should compare 0")
	}
}

func TestHiddenPrereleaseBeforeRelease(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "1.0.0-rc.1"), mustParse(t, "1.0.0")) != -1 {
		t.Fatalf("1.0.0-rc.1 should sort before 1.0.0")
	}
}

func TestHiddenReleaseAfterPrerelease(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "1.0.0"), mustParse(t, "1.0.0-alpha")) != 1 {
		t.Fatalf("1.0.0 should sort after 1.0.0-alpha")
	}
}

func TestHiddenNumericIdentifiersCompareAsNumbers(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "1.0.0-rc.2"), mustParse(t, "1.0.0-rc.10")) != -1 {
		t.Fatalf("rc.2 should sort before rc.10")
	}
}

func TestHiddenNumericBeforeAlphanumeric(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "1.0.0-1"), mustParse(t, "1.0.0-alpha")) != -1 {
		t.Fatalf("numeric identifier 1 should sort before alpha")
	}
}

func TestHiddenLongerPrereleaseSortsLater(t *testing.T) {
	defer failOnPanic(t)
	if Compare(mustParse(t, "1.0.0-alpha.1"), mustParse(t, "1.0.0-alpha")) != 1 {
		t.Fatalf("alpha.1 should sort after alpha")
	}
}
