// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

import "testing"

func TestDecodeInt32(t *testing.T) {
	for s, want := range map[string]int32{
		"0": 0, "300": 300, "+300": 300, "-5": -5, "0x1F4": 500, "0X1f4": 500, "#1F4": 500, "-#1": -1, "010": 8,
		"2147483647": 2147483647, "-2147483648": -2147483648,
	} {
		if got, ok := decodeInt32(s); !ok || got != want {
			t.Errorf("decodeInt32(%q) = %d, %v; want %d", s, got, ok, want)
		}
	}
	for _, s := range []string{"", "-", "+-1", "1_000", "0b1", "0o7", "0x", "0x-1", "#+1", "09", " 1", "1s", "2147483648"} {
		if got, ok := decodeInt32(s); ok {
			t.Errorf("decodeInt32(%q) = %d; want a failure", s, got)
		}
	}
}
