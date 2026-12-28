// Package protocol implements the gateway side of PROTOCOL.md.
package protocol

import (
	"encoding/binary"
	"errors"
	"unicode/utf8"
)

const (
	fieldCount = 11
	maxBytes   = 16 << 10
)

// Encode serializes validated fields using the server's release order.
func Encode(fields []string, order []int) ([]byte, error) {
	if len(fields) != fieldCount || len(order) != fieldCount {
		return nil, errors.New("expected 11 fields and indices")
	}
	var seen [fieldCount]bool
	var out []byte
	for _, i := range order {
		if i < 0 || i >= fieldCount || seen[i] {
			return nil, errors.New("invalid field permutation")
		}
		seen[i] = true
		field := fields[i]
		if len(field) > maxBytes-len(out)-4 || !utf8.ValidString(field) {
			return nil, errors.New("invalid UTF-8 or oversized message")
		}
		out = binary.BigEndian.AppendUint32(out, uint32(len(field)))
		out = append(out, field...)
	}
	return out, nil
}
