package jsonpointer

import "testing"

func TestTopLevelKey(t *testing.T) {
	document := map[string]any{"name": "gopher"}
	if got, err := Get(document, "/name"); err != nil || got != "gopher" {
		t.Fatalf("Get(/name) = %v, %v", got, err)
	}
}

func TestMissingKeyErrors(t *testing.T) {
	if _, err := Get(map[string]any{}, "/absent"); err == nil {
		t.Fatalf("Get(/absent) should fail")
	}
}
