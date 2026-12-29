// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

//go:build cgo

package native

import (
	"strconv"
	"strings"
)

// urlTimeout returns the timeout of QD for the connections to a URL in milliseconds: the value of the system property
// of its class URLInputStream, or def if it is not set or not a number.
//
// QD keeps the value of its first read; here it is the current one, which is the same unless the property changes later.
func urlTimeout(name string, def int32) (int32, error) {
	value, err := GetSystemProperty("com.devexperts.io.URLInputStream." + name)
	if err != nil {
		return 0, err
	}
	if millis, ok := decodeInt32(value); ok {
		return millis, nil
	}
	return def, nil
}

// decodeInt32 parses a number like Integer.decode of Java, which QD uses for the properties: decimal, hexadecimal
// (0x, #) or octal (0), with a sign.
func decodeInt32(s string) (int32, bool) {
	digits := strings.TrimLeft(s, "+-")
	sign := s[:len(s)-len(digits)]
	if len(sign) > 1 {
		return 0, false
	}
	base := 10
	switch {
	case strings.HasPrefix(digits, "0x"), strings.HasPrefix(digits, "0X"):
		digits, base = digits[2:], 16
	case strings.HasPrefix(digits, "#"):
		digits, base = digits[1:], 16
	case len(digits) > 1 && digits[0] == '0':
		digits, base = digits[1:], 8
	}
	if strings.HasPrefix(digits, "+") || strings.HasPrefix(digits, "-") {
		return 0, false
	}
	n, err := strconv.ParseInt(sign+digits, base, 32)
	return int32(n), err == nil
}
