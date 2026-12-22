package varint

import (
	"bytes"
	"testing"
)

func TestSmallValueIsOneByte(t *testing.T) {
	if got := PutUvarint(5); !bytes.Equal(got, []byte{5}) {
		t.Fatalf("PutUvarint(5) = %v, want [5]", got)
	}
}

func TestDecodeOneByte(t *testing.T) {
	value, size, err := Uvarint([]byte{42})
	if err != nil || value != 42 || size != 1 {
		t.Fatalf("Uvarint([42]) = %d, %d, %v", value, size, err)
	}
}
