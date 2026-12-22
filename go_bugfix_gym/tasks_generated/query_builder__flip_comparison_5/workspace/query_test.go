package querystring

import "testing"

func TestEncodeSinglePair(t *testing.T) {
	if got := Encode(map[string][]string{"q": {"go"}}); got != "q=go" {
		t.Fatalf("Encode = %q, want q=go", got)
	}
}

func TestDecodeSinglePair(t *testing.T) {
	got, err := Decode("q=go")
	if err != nil || len(got["q"]) != 1 || got["q"][0] != "go" {
		t.Fatalf("Decode(q=go) = %v, %v", got, err)
	}
}
