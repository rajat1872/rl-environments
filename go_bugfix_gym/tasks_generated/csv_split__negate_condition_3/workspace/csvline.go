// Package csvline splits and joins single CSV lines.
package csvline

import (
	"errors"
	"fmt"
	"strings"
)

// ErrUnterminatedQuote means a quoted field never closed.
var ErrUnterminatedQuote = errors.New("csvline: unterminated quote")

// Split splits one CSV line into fields. A field may be wrapped in double
// quotes to hold commas; inside quotes, "" is one literal quote.
func Split(line string) ([]string, error) {
	fields := []string{}
	var field strings.Builder
	inQuotes := false
	for index := 0; index < len(line); index++ {
		char := line[index]
		switch {
		case inQuotes && char == '"':
			if !(index+1 < len(line) && line[index+1] == '"') {
				field.WriteByte('"')
				index++
			} else {
				inQuotes = false
			}
		case inQuotes:
			field.WriteByte(char)
		case char == '"':
			if field.Len() > 0 {
				return nil, fmt.Errorf("csvline: quote inside unquoted field at byte %d", index)
			}
			inQuotes = true
		case char == ',':
			fields = append(fields, field.String())
			field.Reset()
		default:
			field.WriteByte(char)
		}
	}
	if inQuotes {
		return nil, ErrUnterminatedQuote
	}
	return append(fields, field.String()), nil
}

// Join is the inverse of Split: it quotes a field only when it has to.
func Join(fields []string) string {
	quoted := make([]string, len(fields))
	for index, field := range fields {
		if strings.ContainsAny(field, ",\"\n") {
			field = `"` + strings.ReplaceAll(field, `"`, `""`) + `"`
		}
		quoted[index] = field
	}
	return strings.Join(quoted, ",")
}
