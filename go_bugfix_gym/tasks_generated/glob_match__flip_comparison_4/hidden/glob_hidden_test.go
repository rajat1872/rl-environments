package glob

import "testing"

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func expectMatch(t *testing.T, pattern, name string, want bool) {
	t.Helper()
	if got := Match(pattern, name); got != want {
		t.Fatalf("Match(%q, %q) = %v, want %v", pattern, name, got, want)
	}
}

func TestHiddenStarMatchesEmpty(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "a*", "a", true)
}

func TestHiddenStarAloneMatchesEmptyName(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "*", "", true)
}

func TestHiddenQuestionNeedsExactlyOne(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "a?c", "abc", true)
}

func TestHiddenQuestionDoesNotMatchNothing(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "a?c", "ac", false)
}

func TestHiddenQuestionDoesNotMatchTwo(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "a?", "abc", false)
}

func TestHiddenStarBacktracks(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "*ab", "aab", true)
}

func TestHiddenStarInMiddle(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "a*c", "abbbc", true)
}

func TestHiddenMultipleStars(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "*a*b*", "xxaxxbxx", true)
}

func TestHiddenMultipleStarsNoMatch(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "*a*b", "xxbxxa", false)
}

func TestHiddenPatternLongerThanName(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "abcd", "abc", false)
}

func TestHiddenNameLongerThanPattern(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "abc", "abcd", false)
}

func TestHiddenEscapedStarIsLiteral(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, `a\*`, "a*", true)
}

func TestHiddenEscapedStarIsNotWildcard(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, `a\*`, "abc", false)
}

func TestHiddenEmptyPatternMatchesOnlyEmpty(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "", "a", false)
}

func TestHiddenCaseSensitive(t *testing.T) {
	defer failOnPanic(t)
	expectMatch(t, "*.GO", "main.go", false)
}
