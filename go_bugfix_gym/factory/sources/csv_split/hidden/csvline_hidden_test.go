package csvline

import (
	"errors"
	"reflect"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func splitOK(t *testing.T, line string, want []string) {
	t.Helper()
	got, err := Split(line)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Split(%q) = %q, %v; want %q", line, got, err, want)
	}
}

func TestHiddenEmptyLineIsOneEmptyField(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, "", []string{""})
}

func TestHiddenTrailingCommaAddsEmptyField(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, "a,", []string{"a", ""})
}

func TestHiddenLeadingCommaAddsEmptyField(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, ",a", []string{"", "a"})
}

func TestHiddenQuotedFieldKeepsComma(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, `"a,b",c`, []string{"a,b", "c"})
}

func TestHiddenDoubledQuoteIsLiteral(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, `"say ""hi""",x`, []string{`say "hi"`, "x"})
}

func TestHiddenEmptyQuotedField(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, `"",z`, []string{"", "z"})
}

func TestHiddenEscapedQuoteAtFieldEnd(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, `"a"""`, []string{`a"`})
}

func TestHiddenSpacesPreserved(t *testing.T) {
	defer failOnPanic(t)
	splitOK(t, " a , b ", []string{" a ", " b "})
}

func TestHiddenUnterminatedQuoteErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Split(`"abc,d`); !errors.Is(err, ErrUnterminatedQuote) {
		t.Fatalf("Split of an unterminated quote: err = %v", err)
	}
}

func TestHiddenQuoteInsideUnquotedFieldErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Split(`ab"c"`); err == nil {
		t.Fatalf("a quote in the middle of an unquoted field should fail")
	}
}

func TestHiddenJoinQuotesComma(t *testing.T) {
	defer failOnPanic(t)
	if got := Join([]string{"a,b", "c"}); got != `"a,b",c` {
		t.Fatalf("Join = %q", got)
	}
}

func TestHiddenJoinDoublesQuotes(t *testing.T) {
	defer failOnPanic(t)
	if got := Join([]string{`he said "no"`}); got != `"he said ""no"""` {
		t.Fatalf("Join = %q", got)
	}
}

func TestHiddenJoinEmptyFields(t *testing.T) {
	defer failOnPanic(t)
	if got := Join([]string{"", "", ""}); got != ",," {
		t.Fatalf("Join of three empty fields = %q, want ,,", got)
	}
}

func TestHiddenRoundTrip(t *testing.T) {
	defer failOnPanic(t)
	original := []string{"plain", "with,comma", `with "quotes"`, ""}
	splitOK(t, Join(original), original)
}
