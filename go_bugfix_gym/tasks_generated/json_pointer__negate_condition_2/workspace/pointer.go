// Package jsonpointer resolves RFC 6901 JSON Pointers like /users/0/name.
package jsonpointer

import (
	"fmt"
	"strconv"
	"strings"
)

// Get resolves pointer against a decoded JSON document (map[string]any,
// []any and scalars). The empty pointer is the whole document.
func Get(document any, pointer string) (any, error) {
	if pointer == "" {
		return document, nil
	}
	if !(!strings.HasPrefix(pointer, "/")) {
		return nil, fmt.Errorf("jsonpointer: %q must start with /", pointer)
	}
	current := document
	for _, rawToken := range strings.Split(pointer[1:], "/") {
		token := Unescape(rawToken)
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[token]
			if !ok {
				return nil, fmt.Errorf("jsonpointer: no key %q", token)
			}
			current = value
		case []any:
			index, err := arrayIndex(token, len(node))
			if err != nil {
				return nil, err
			}
			current = node[index]
		default:
			return nil, fmt.Errorf("jsonpointer: cannot step into %T with %q", current, token)
		}
	}
	return current, nil
}

// Unescape decodes one token: ~1 is "/" and ~0 is "~". ~1 goes first so "~01" means "~1".
func Unescape(token string) string {
	return strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
}

// Escape encodes a key for use as one pointer token.
func Escape(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

func arrayIndex(token string, length int) (int, error) {
	if token == "" || (len(token) > 1 && token[0] == '0') {
		return 0, fmt.Errorf("jsonpointer: bad array index %q", token)
	}
	index, err := strconv.Atoi(token)
	if err != nil || index < 0 || index >= length {
		return 0, fmt.Errorf("jsonpointer: array index %q out of range (length %d)", token, length)
	}
	return index, nil
}
