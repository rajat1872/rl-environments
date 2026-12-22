package varint

import (
	"bytes"
	"errors"
	"math"
	"testing"
)

// A panic fails only the test that hit it, so the other tests still report.
func failOnPanic(t *testing.T) {
	if recovered := recover(); recovered != nil {
		t.Fatalf("panic: %v", recovered)
	}
}

func TestHiddenZeroEncodesAsOneZeroByte(t *testing.T) {
	defer failOnPanic(t)
	if got := PutUvarint(0); !bytes.Equal(got, []byte{0}) {
		t.Fatalf("PutUvarint(0) = %v", got)
	}
}

func TestHiddenLargestOneByteValue(t *testing.T) {
	defer failOnPanic(t)
	if got := PutUvarint(127); !bytes.Equal(got, []byte{127}) {
		t.Fatalf("PutUvarint(127) = %v", got)
	}
}

func TestHiddenSmallestTwoByteValue(t *testing.T) {
	defer failOnPanic(t)
	if got := PutUvarint(128); !bytes.Equal(got, []byte{0x80, 0x01}) {
		t.Fatalf("PutUvarint(128) = %#v", got)
	}
}

func TestHiddenThreeHundred(t *testing.T) {
	defer failOnPanic(t)
	if got := PutUvarint(300); !bytes.Equal(got, []byte{0xAC, 0x02}) {
		t.Fatalf("PutUvarint(300) = %#v", got)
	}
}

func TestHiddenMaxUint64IsTenBytes(t *testing.T) {
	defer failOnPanic(t)
	encoded := PutUvarint(math.MaxUint64)
	value, size, err := Uvarint(encoded)
	if len(encoded) != 10 || err != nil || value != math.MaxUint64 || size != 10 {
		t.Fatalf("max uint64: %d bytes, decoded %d, %d, %v", len(encoded), value, size, err)
	}
}

func TestHiddenDecodeMultiByte(t *testing.T) {
	defer failOnPanic(t)
	value, size, err := Uvarint([]byte{0xAC, 0x02})
	if err != nil || value != 300 || size != 2 {
		t.Fatalf("Uvarint = %d, %d, %v; want 300, 2", value, size, err)
	}
}

func TestHiddenDecodeIgnoresTrailingBytes(t *testing.T) {
	defer failOnPanic(t)
	value, size, err := Uvarint([]byte{0x05, 0xFF, 0xFF})
	if err != nil || value != 5 || size != 1 {
		t.Fatalf("Uvarint = %d, %d, %v; want 5, 1", value, size, err)
	}
}

func TestHiddenTruncatedInputErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, _, err := Uvarint([]byte{0x80, 0x80}); !errors.Is(err, ErrTruncated) {
		t.Fatalf("err = %v, want ErrTruncated", err)
	}
}

func TestHiddenEmptyInputErrors(t *testing.T) {
	defer failOnPanic(t)
	if _, _, err := Uvarint(nil); !errors.Is(err, ErrTruncated) {
		t.Fatalf("err = %v, want ErrTruncated", err)
	}
}

func TestHiddenElevenBytesOverflow(t *testing.T) {
	defer failOnPanic(t)
	data := bytes.Repeat([]byte{0x80}, 11)
	if _, _, err := Uvarint(data); !errors.Is(err, ErrOverflow) {
		t.Fatalf("err = %v, want ErrOverflow", err)
	}
}

func TestHiddenZigZagSmallValues(t *testing.T) {
	defer failOnPanic(t)
	for signed, want := range map[int64]uint64{0: 0, -1: 1, 1: 2, -2: 3, 2: 4} {
		if got := ZigZag(signed); got != want {
			t.Fatalf("ZigZag(%d) = %d, want %d", signed, got, want)
		}
	}
}

func TestHiddenZigZagExtremes(t *testing.T) {
	defer failOnPanic(t)
	if ZigZag(math.MinInt64) != math.MaxUint64 || ZigZag(math.MaxInt64) != math.MaxUint64-1 {
		t.Fatalf("ZigZag(min) = %d, ZigZag(max) = %d", ZigZag(math.MinInt64), ZigZag(math.MaxInt64))
	}
}

func TestHiddenSignedRoundTrip(t *testing.T) {
	defer failOnPanic(t)
	for _, value := range []int64{0, -1, 63, -64, 64, -65, 1 << 40, math.MinInt64, math.MaxInt64} {
		decoded, size, err := Varint(PutVarint(value))
		if err != nil || decoded != value || size != len(PutVarint(value)) {
			t.Fatalf("round trip of %d = %d, %d, %v", value, decoded, size, err)
		}
	}
}

func TestHiddenNegativeOneIsOneByte(t *testing.T) {
	defer failOnPanic(t)
	if got := PutVarint(-1); !bytes.Equal(got, []byte{1}) {
		t.Fatalf("PutVarint(-1) = %v, want [1]", got)
	}
}
