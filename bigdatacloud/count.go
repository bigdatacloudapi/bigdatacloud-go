package bigdatacloud

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

// BigCount is an integer that may exceed 64 bits. IPv6 address counts
// (totalAddresses, totalAnnounced, size) use it so the exact decimal survives.
// A missing field or JSON null stays nil when the field is a pointer.
// The value is never replaced with 0.
type BigCount big.Int

// UnmarshalJSON accepts a JSON integer, including values above MaxInt64.
// A non-integer fails decoding rather than being truncated.
func (n *BigCount) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "" || s == "null" {
		return fmt.Errorf("bigdatacloud: count is null")
	}
	if len(s) >= 2 && s[0] == '"' {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return fmt.Errorf("bigdatacloud: count %s is not an integer", s)
		}
		s = strings.TrimSpace(text)
	}
	if s == "" || strings.ContainsAny(s, ".eE") {
		return fmt.Errorf("bigdatacloud: count %s is not an integer", strings.TrimSpace(string(data)))
	}
	i, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return fmt.Errorf("bigdatacloud: count %s is not an integer", s)
	}
	*n = BigCount(*i)
	return nil
}

// MarshalJSON writes the exact decimal integer.
func (n BigCount) MarshalJSON() ([]byte, error) {
	i := big.Int(n)
	return []byte(i.String()), nil
}

// String returns the exact decimal form. A nil pointer returns an empty
// string rather than panicking.
func (n *BigCount) String() string {
	if n == nil {
		return ""
	}
	i := big.Int(*n)
	return i.String()
}

// IsUint64 reports whether n is nil-safe to read as a uint64.
func (n *BigCount) IsUint64() bool {
	if n == nil {
		return false
	}
	i := big.Int(*n)
	return i.Sign() >= 0 && i.BitLen() <= 64
}

// Uint64 returns n as a uint64. The boolean is false when n is nil, negative,
// or wider than 64 bits, and the integer result is then 0.
func (n *BigCount) Uint64() (uint64, bool) {
	if !n.IsUint64() {
		return 0, false
	}
	i := big.Int(*n)
	return i.Uint64(), true
}

// Int returns a copy of the value, or nil when n is nil.
func (n *BigCount) Int() *big.Int {
	if n == nil {
		return nil
	}
	i := big.Int(*n)
	return new(big.Int).Set(&i)
}
