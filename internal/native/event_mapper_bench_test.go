// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

import (
	"runtime"
	"strconv"
	"testing"

	"github.com/dxfeed/dxfeed-graal-go-api/pkg/events/trade"
)

// receiveBatch is the number of events in a received batch, as in NetTest with --batch 100.
const receiveBatch = 100

// receiveTrades returns a batch of trades, one for each of receiveBatch symbols.
func receiveTrades() []interface{} {
	batch := make([]interface{}, receiveBatch)
	for i := range batch {
		event := trade.NewTrade("SYM" + strconv.Itoa(i))
		event.SetTime(1700000000000 + int64(i))
		event.SetPrice(100 + float64(i))
		event.SetSize(10)
		batch[i] = event
	}
	return batch
}

// TestGoEventsOfTrades converts a native batch of trades as a listener call does and gets the same trades.
func TestGoEventsOfTrades(t *testing.T) {
	want := receiveTrades()
	list := newEventList(want)
	defer list.Free()
	got := list.goEvents(newEventMapper())
	if len(got) != len(want) {
		t.Fatalf("%d events, want %d", len(got), len(want))
	}
	for i := range want {
		g, w := got[i].(*trade.Trade), want[i].(*trade.Trade)
		if *g.EventSymbol() != *w.EventSymbol() || g.Time() != w.Time() || g.Price() != w.Price() ||
			g.Size() != w.Size() {
			t.Errorf("event %d: %v, want %v", i, g, w)
		}
	}
}

// BenchmarkGoEventsTrade converts a native batch of trades as a listener call does, without the SDK: the Go cost of
// receiving, per event.
func BenchmarkGoEventsTrade(b *testing.B) {
	list := newEventList(receiveTrades())
	defer list.Free()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if events := list.goEvents(newEventMapper()); len(events) != receiveBatch {
			b.Fatalf("%d events", len(events))
		}
	}
	b.StopTimer()
	runtime.ReadMemStats(&after)
	events := float64(b.N * receiveBatch)
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/events, "ns/event")
	b.ReportMetric(float64(after.Mallocs-before.Mallocs)/events, "allocs/event")
}
