package jsonpointer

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

func sampleDocument() map[string]any {
	return map[string]any{
		"users": []any{
			map[string]any{"name": "ada"},
			map[string]any{"name": "linus"},
		},
		"a/b": 1.0,
		"m~n": 2.0,
		"~1":  3.0,
		"":    4.0,
		"n":   5.0,
	}
}

func TestHiddenEmptyPointerIsWholeDocument(t *testing.T) {
	defer failOnPanic(t)
	document := sampleDocument()
	got, err := Get(document, "")
	if err != nil || !reflect.DeepEqual(got, document) {
		t.Fatalf("Get(\"\") = %v, %v", got, err)
	}
}

func TestHiddenPointerWithoutSlashErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Get(sampleDocument(), "users"); err == nil {
		t.Fatalf("Get(users) without a leading slash should fail")
	}
}

func TestHiddenNestedArrayThenKey(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Get(sampleDocument(), "/users/1/name"); err != nil || got != "linus" {
		t.Fatalf("Get(/users/1/name) = %v, %v", got, err)
	}
}

func TestHiddenFirstArrayElement(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Get(sampleDocument(), "/users/0/name"); err != nil || got != "ada" {
		t.Fatalf("Get(/users/0/name) = %v, %v", got, err)
	}
}

func TestHiddenIndexEqualToLengthErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Get(sampleDocument(), "/users/2"); err == nil {
		t.Fatalf("index 2 of a 2-element array should fail")
	}
}

func TestHiddenNegativeIndexErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Get(sampleDocument(), "/users/-1"); err == nil {
		t.Fatalf("index -1 should fail")
	}
}

func TestHiddenLeadingZeroIndexErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Get(sampleDocument(), "/users/01"); err == nil {
		t.Fatalf("index 01 should fail")
	}
}

func TestHiddenTildeOneIsSlash(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Get(sampleDocument(), "/a~1b"); err != nil || got != 1.0 {
		t.Fatalf("Get(/a~1b) = %v, %v", got, err)
	}
}

func TestHiddenTildeZeroIsTilde(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Get(sampleDocument(), "/m~0n"); err != nil || got != 2.0 {
		t.Fatalf("Get(/m~0n) = %v, %v", got, err)
	}
}

func TestHiddenUnescapeOrder(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Get(sampleDocument(), "/~01"); err != nil || got != 3.0 {
		t.Fatalf("Get(/~01) = %v, %v; ~01 means the key ~1", got, err)
	}
}

func TestHiddenEmptyKey(t *testing.T) {
	defer failOnPanic(t)
	if got, err := Get(sampleDocument(), "/"); err != nil || got != 4.0 {
		t.Fatalf("Get(/) = %v, %v; / names the empty key", got, err)
	}
}

func TestHiddenStepIntoScalarErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, err := Get(sampleDocument(), "/n/x"); err == nil {
		t.Fatalf("stepping into a number should fail")
	}
}

func TestHiddenEscapeRoundTrip(t *testing.T) {
	defer failOnPanic(t)
	for _, key := range []string{"a/b", "m~n", "~1", "/~/"} {
		if got := Unescape(Escape(key)); got != key {
			t.Fatalf("Unescape(Escape(%q)) = %q", key, got)
		}
	}
}

func TestHiddenEscapeEncodesBoth(t *testing.T) {
	defer failOnPanic(t)
	if got := Escape("a/~b"); got != "a~1~0b" {
		t.Fatalf("Escape(a/~b) = %q, want a~1~0b", got)
	}
}
