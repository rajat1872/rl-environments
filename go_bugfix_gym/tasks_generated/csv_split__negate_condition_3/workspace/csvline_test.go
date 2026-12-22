package csvline

import (
	"reflect"
	"testing"
)

func TestSplitPlainFields(t *testing.T) {
	fields, err := Split("a,b,c")
	if err != nil || !reflect.DeepEqual(fields, []string{"a", "b", "c"}) {
		t.Fatalf("Split(a,b,c) = %q, %v", fields, err)
	}
}

func TestJoinPlainFields(t *testing.T) {
	if got := Join([]string{"x", "y"}); got != "x,y" {
		t.Fatalf("Join = %q, want x,y", got)
	}
}
