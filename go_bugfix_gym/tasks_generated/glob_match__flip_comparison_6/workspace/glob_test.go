package glob

import "testing"

func TestLiteralMatch(t *testing.T) {
	if !Match("main.go", "main.go") {
		t.Fatalf("identical name should match")
	}
}

func TestStarSuffix(t *testing.T) {
	if !Match("*.go", "main.go") {
		t.Fatalf("*.go should match main.go")
	}
}
