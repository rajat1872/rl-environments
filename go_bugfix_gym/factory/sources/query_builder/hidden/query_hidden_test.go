package querystring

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

func TestHiddenKeysSorted(t *testing.T) {
	defer failOnPanic(t)
	got := Encode(map[string][]string{"b": {"2"}, "a": {"1"}, "c": {"3"}})
	if got != "a=1&b=2&c=3" {
		t.Fatalf("Encode = %q", got)
	}
}

func TestHiddenRepeatedKeyKeepsOrder(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode(map[string][]string{"tag": {"z", "a"}}); got != "tag=z&tag=a" {
		t.Fatalf("Encode = %q", got)
	}
}

func TestHiddenEmptyMapEncodesEmpty(t *testing.T) {
	defer failOnPanic(t)
	if got := Encode(map[string][]string{}); got != "" {
		t.Fatalf("Encode(empty) = %q", got)
	}
}

func TestHiddenSpaceIsPercent20(t *testing.T) {
	defer failOnPanic(t)
	if got := Escape("a b"); got != "a%20b" {
		t.Fatalf("Escape(a b) = %q", got)
	}
}

func TestHiddenUnreservedUntouched(t *testing.T) {
	defer failOnPanic(t)
	text := "AZaz09-_.~"
	if got := Escape(text); got != text {
		t.Fatalf("Escape(%q) = %q", text, got)
	}
}

func TestHiddenReservedEscaped(t *testing.T) {
	defer failOnPanic(t)
	if got := Escape("a&b=c/d"); got != "a%26b%3Dc%2Fd" {
		t.Fatalf("Escape = %q", got)
	}
}

func TestHiddenUTF8BytesEscapedUppercase(t *testing.T) {
	defer failOnPanic(t)
	if got := Escape("é"); got != "%C3%A9" {
		t.Fatalf("Escape(é) = %q", got)
	}
}

func TestHiddenLowByteHasTwoDigits(t *testing.T) {
	defer failOnPanic(t)
	if got := Escape("\n"); got != "%0A" {
		t.Fatalf("Escape(newline) = %q", got)
	}
}

func TestHiddenDecodeRoundTrip(t *testing.T) {
	defer failOnPanic(t)
	original := map[string][]string{"q": {"a b&c"}, "x/y": {"1", "2"}}
	got, err := Decode(Encode(original))
	if err != nil || !reflect.DeepEqual(got, original) {
		t.Fatalf("round trip = %v, %v", got, err)
	}
}

func TestHiddenDecodeEmptyQuery(t *testing.T) {
	defer failOnPanic(t)
	got, err := Decode("")
	if err != nil || len(got) != 0 {
		t.Fatalf("Decode(\"\") = %v, %v", got, err)
	}
}

func TestHiddenDecodeKeyWithoutValue(t *testing.T) {
	defer failOnPanic(t)
	got, err := Decode("flag&x=1")
	if err != nil || !reflect.DeepEqual(got["flag"], []string{""}) {
		t.Fatalf("Decode(flag&x=1) = %v, %v", got, err)
	}
}

func TestHiddenDecodeEscapeAtEnd(t *testing.T) {
	defer failOnPanic(t)
	got, err := Decode("k=%41")
	if err != nil || got["k"][0] != "A" {
		t.Fatalf("Decode(k=%%41) = %v, %v", got, err)
	}
}

func TestHiddenDecodeTruncatedEscapeErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Decode("k=%4"); err == nil {
		t.Fatalf("Decode(k=%%4) should fail")
	}
}

func TestHiddenDecodeBadHexErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Decode("k=%zz"); err == nil {
		t.Fatalf("Decode(k=%%zz) should fail")
	}
}

func TestHiddenDecodePlusIsLiteral(t *testing.T) {
	defer failOnPanic(t)
	got, err := Decode("k=a+b")
	if err != nil || got["k"][0] != "a+b" {
		t.Fatalf("Decode(k=a+b) = %v, %v", got, err)
	}
}
