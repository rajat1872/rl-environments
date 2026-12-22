// Package querystring builds and parses URL query strings with RFC 3986 escaping.
package querystring

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Encode builds "a=1&b=x%20y": keys sorted, a repeated key keeps its values' order.
func Encode(params map[string][]string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := []string{}
	for _, key := range keys {
		for _, value := range params[key] {
			pairs = append(pairs, Escape(key)+"="+Escape(value))
		}
	}
	return strings.Join(pairs, "&")
}

// Escape percent-encodes every byte except the unreserved A-Z a-z 0-9 - _ . ~
func Escape(text string) string {
	var out strings.Builder
	for index := 0; index < len(text); index++ {
		char := text[index]
		if !(isUnreserved(char)) {
			out.WriteByte(char)
			continue
		}
		fmt.Fprintf(&out, "%%%02X", char)
	}
	return out.String()
}

func isUnreserved(char byte) bool {
	return 'A' <= char && char <= 'Z' || 'a' <= char && char <= 'z' || '0' <= char && char <= '9' ||
		char == '-' || char == '_' || char == '.' || char == '~'
}

// Decode parses a query string. "+" is a literal plus, not a space.
func Decode(query string) (map[string][]string, error) {
	result := map[string][]string{}
	for _, pair := range strings.Split(query, "&") {
		if pair == "" {
			continue
		}
		rawKey, rawValue, _ := strings.Cut(pair, "=")
		key, err := Unescape(rawKey)
		if err != nil {
			return nil, err
		}
		value, err := Unescape(rawValue)
		if err != nil {
			return nil, err
		}
		result[key] = append(result[key], value)
	}
	return result, nil
}

// Unescape reverses Escape; it rejects a % that is not followed by two hex digits.
func Unescape(text string) (string, error) {
	var out strings.Builder
	for index := 0; index < len(text); index++ {
		if text[index] != '%' {
			out.WriteByte(text[index])
			continue
		}
		if index+2 >= len(text) {
			return "", fmt.Errorf("querystring: truncated escape in %q", text)
		}
		value, err := strconv.ParseUint(text[index+1:index+3], 16, 8)
		if err != nil {
			return "", fmt.Errorf("querystring: bad escape %q", text[index:index+3])
		}
		out.WriteByte(byte(value))
		index += 2
	}
	return out.String(), nil
}
