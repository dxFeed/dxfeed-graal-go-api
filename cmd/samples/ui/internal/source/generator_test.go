// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package source

import (
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
)

func TestGeneratorSeries(t *testing.T) {
	const symbol = "T{=15m}"
	period := (15 * time.Minute).Milliseconds()
	now := time.Date(2026, 12, 7, 10, 7, 0, 0, time.UTC).UnixMilli()
	g := newGenerator(nil)

	history := g.addSeries(symbol, 0, now)
	if len(history) != maxHistory+1 {
		t.Fatalf("%d candles from time 0; want %d", len(history), maxHistory+1)
	}
	for i, e := range history {
		c := e.(*candle.Candle)
		if c.Time()%period != 0 || i > 0 && c.Time()-history[i-1].(*candle.Candle).Time() != period {
			t.Fatalf("candle %d at %d is not on the 15-minute grid", i, c.Time())
		}
	}
	last := history[len(history)-1].(*candle.Candle)
	if last == g.series[symbol].last {
		t.Error("the published last candle is the one the ticks change")
	}

	events := g.tick(now + period)
	if len(events) != 1 {
		t.Fatalf("a tick returned %d events; want the last candle", len(events))
	}
	if c := events[0].(*candle.Candle); c.Time() != last.Time()+period || c.Open() != last.Close() {
		t.Errorf("after the period the last candle starts at %d with open %v; want %d and %v",
			c.Time(), c.Open(), last.Time()+period, last.Close())
	}

	g.removed(eventcodes.Candle, []osub.Symbol{osub.String(symbol)})
	if len(g.series) != 0 || len(g.tick(now+2*period)) != 0 {
		t.Error("the generator still has the removed series")
	}
	if g.addSeries("T", 0, now) != nil {
		t.Error("a symbol without a period got a history")
	}
}

func TestGeneratorTrades(t *testing.T) {
	g := newGenerator(nil)
	const now = 1_000_000
	history := g.addTrades("T", now)
	if len(history) != tradeHistory {
		t.Fatalf("%d trades of history; want %d", len(history), tradeHistory)
	}
	for i, e := range history {
		if at := e.(*timeandsale.TimeAndSale).Time(); at >= now || i > 0 && at <= history[i-1].(*timeandsale.TimeAndSale).Time() {
			t.Fatalf("trade %d of the history at %d is not before now and after the previous one", i, at)
		}
	}
	if g.addTrades("T", now) != nil {
		t.Error("a subscribed symbol got the history again")
	}
	if events := g.tick(now); len(events) != 1 {
		t.Fatalf("a tick returned %d events; want a trade", len(events))
	}
	g.removed(eventcodes.TimeAndSale, []osub.Symbol{osub.String("T")})
	if events := g.tick(2); len(events) != 0 {
		t.Errorf("a tick returned %d events after the symbol was removed", len(events))
	}
}
