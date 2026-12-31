// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"
	"slices"
	"testing"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
)

// TestIsolateLines checks the heap and GC lines of the PerfTest report against the format of the other APIs.
func TestIsolateLines(t *testing.T) {
	tests := []struct {
		name  string
		stats api.RuntimeStatistics
		err   error
		want  []string
	}{
		{"serial GC", api.RuntimeStatistics{HeapUsedBytes: 37.5 * (1 << 20), YoungGCCount: 1, FullGCCount: 0,
			YoungGCTimeMs: 47, FullGCTimeMs: 0}, nil, []string{
			"Isolate heap used              : 37.500 (MByte)",
			"Isolate GC count (young/full)  : 1 / 0",
			"Isolate GC time (young/full)   : 47 ms / 0 ms",
		}},
		{"no grouping", api.RuntimeStatistics{HeapUsedBytes: 1, YoungGCCount: 12345, FullGCCount: 2,
			YoungGCTimeMs: 1234567, FullGCTimeMs: 1000}, nil, []string{
			"Isolate heap used              : 0.000 (MByte)",
			"Isolate GC count (young/full)  : 12345 / 2",
			"Isolate GC time (young/full)   : 1234567 ms / 1000 ms",
		}},
		{"G1", api.RuntimeStatistics{HeapUsedBytes: 3 << 20, YoungGCCount: -1, FullGCCount: -1, YoungGCTimeMs: -1,
			FullGCTimeMs: -1}, nil, []string{
			"Isolate heap used              : 3.000 (MByte)",
			"Isolate GC count (young/full)  : n/a / n/a",
			"Isolate GC time (young/full)   : n/a / n/a",
		}},
		{"failed call", api.RuntimeStatistics{HeapUsedBytes: 5, YoungGCCount: 5}, errors.New("failed"), []string{
			"Isolate heap used              : n/a",
			"Isolate GC count (young/full)  : n/a / n/a",
			"Isolate GC time (young/full)   : n/a / n/a",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isolateLines(tt.stats, tt.err); !slices.Equal(got, tt.want) {
				t.Errorf("got\n%q\nwant\n%q", got, tt.want)
			}
		})
	}
}
