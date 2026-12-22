package toposort

import (
	"reflect"
	"testing"
)

func TestDependencyComesFirst(t *testing.T) {
	order, err := Sort([]string{"app", "lib"}, [][2]string{{"lib", "app"}})
	if err != nil || !reflect.DeepEqual(order, []string{"lib", "app"}) {
		t.Fatalf("Sort = %v, %v", order, err)
	}
}

func TestNoEdgesIsAlphabetical(t *testing.T) {
	order, err := Sort([]string{"b", "a"}, nil)
	if err != nil || !reflect.DeepEqual(order, []string{"a", "b"}) {
		t.Fatalf("Sort = %v, %v", order, err)
	}
}
