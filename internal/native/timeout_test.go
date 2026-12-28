// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

import (
	"math"
	"testing"
	"time"
)

func TestTimeoutMillis(t *testing.T) {
	const maxInt32 = math.MaxInt32 * time.Millisecond
	for _, c := range []struct {
		timeout time.Duration
		max     int64
		want    int64 // -1 for an error
	}{
		{0, math.MaxInt32, 0},
		{1, math.MaxInt32, 1},
		{time.Millisecond, math.MaxInt32, 1},
		{time.Millisecond + 1, math.MaxInt32, 2},
		{30 * time.Second, math.MaxInt32, 30_000},
		{maxInt32, math.MaxInt32, math.MaxInt32},
		{maxInt32 + 1, math.MaxInt32, -1},
		{math.MaxInt64, math.MaxInt64, math.MaxInt64/1_000_000 + 1},
		{-1, math.MaxInt32, -1},
		{math.MinInt64, math.MaxInt64, -1},
	} {
		got, err := TimeoutMillis(c.timeout, c.max)
		if (err != nil) != (c.want < 0) || err == nil && got != c.want {
			t.Errorf("TimeoutMillis(%v, %d) = %d, %v; want %d", c.timeout, c.max, got, err, c.want)
		}
	}
}
