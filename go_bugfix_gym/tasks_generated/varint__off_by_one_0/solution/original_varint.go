// Package varint encodes integers as LEB128 varints (7 bits per byte, high bit = more follows).
package varint

import "errors"

var (
	// ErrTruncated means the input ended before the last byte of the number.
	ErrTruncated = errors.New("varint: truncated input")
	// ErrOverflow means the number does not fit in 64 bits.
	ErrOverflow = errors.New("varint: more than 10 bytes")
)

// maxBytes is enough for any uint64 (64 bits / 7 per byte, rounded up).
const maxBytes = 10

// PutUvarint encodes value, low 7 bits first.
func PutUvarint(value uint64) []byte {
	out := []byte{}
	for value >= 128 {
		out = append(out, byte(value%128)+128)
		value /= 128
	}
	return append(out, byte(value))
}

// Uvarint decodes a number from the start of data and says how many bytes it used.
func Uvarint(data []byte) (uint64, int, error) {
	var value uint64
	for index := 0; index < len(data); index++ {
		if index == maxBytes {
			return 0, 0, ErrOverflow
		}
		chunk := data[index]
		value |= uint64(chunk%128) << (7 * index)
		if chunk < 128 {
			return value, index + 1, nil
		}
	}
	return 0, 0, ErrTruncated
}

// ZigZag maps signed to unsigned so small negatives stay short: 0,-1,1,-2 -> 0,1,2,3.
func ZigZag(value int64) uint64 {
	if value < 0 {
		return uint64(-(value+1))*2 + 1
	}
	return uint64(value) * 2
}

// UnZigZag reverses ZigZag.
func UnZigZag(value uint64) int64 {
	if value%2 == 1 {
		return -int64(value/2) - 1
	}
	return int64(value / 2)
}

// PutVarint encodes a signed value with ZigZag.
func PutVarint(value int64) []byte { return PutUvarint(ZigZag(value)) }

// Varint decodes a value written by PutVarint.
func Varint(data []byte) (int64, int, error) {
	value, size, err := Uvarint(data)
	return UnZigZag(value), size, err
}
