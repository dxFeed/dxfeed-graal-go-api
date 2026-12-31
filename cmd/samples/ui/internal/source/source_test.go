// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package source

import (
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

// eventually waits until the condition holds.
func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); !condition(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func open(t *testing.T) *Source {
	t.Helper()
	s, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestCandles(t *testing.T) {
	s := open(t)
	feed, err := s.Feed()
	if err != nil {
		t.Fatal(err)
	}
	m, err := model.NewTimeSeriesEventModel[*candle.Candle]()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = m.Close() }()
	const days = 30
	if err := m.SetFromTime(time.Now().Add(-days * 24 * time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if err := m.SetSymbol(candle.NewCandleSymbol("TEST{=d}")); err != nil {
		t.Fatal(err)
	}
	if err := m.Attach(feed); err != nil {
		t.Fatal(err)
	}

	var candles []*candle.Candle
	eventually(t, "the history", func() bool {
		candles, err = m.GetEvents()
		return err == nil && len(candles) >= days
	})
	if len(candles) > days+2 { // the day of the from time, and a new day if midnight passes during the test
		t.Errorf("%d candles from %d days ago", len(candles), days)
	}
	for i, c := range candles {
		if c.EventSymbol() == nil || c.EventSymbol().String() != "TEST{=d}" {
			t.Fatalf("candle %d has symbol %v", i, c.EventSymbol())
		}
		if c.Low() > c.Open() || c.Low() > c.Close() || c.High() < c.Open() || c.High() < c.Close() {
			t.Errorf("candle %d: O %v H %v L %v C %v", i, c.Open(), c.High(), c.Low(), c.Close())
		}
		if i > 0 && c.Time()-candles[i-1].Time() != 24*time.Hour.Milliseconds() {
			t.Errorf("candle %d is %d ms after the previous one", i, c.Time()-candles[i-1].Time())
		}
	}

	count := candles[len(candles)-1].Count()
	eventually(t, "a change of the last candle", func() bool {
		candles, err = m.GetEvents()
		return err == nil && len(candles) > 0 && candles[len(candles)-1].Count() > count
	})
}

func TestTrades(t *testing.T) {
	s := open(t)
	feed, err := s.Feed()
	if err != nil {
		t.Fatal(err)
	}
	m, err := model.NewIndexedEventModel[*timeandsale.TimeAndSale]()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = m.Close() }()
	if err := m.SetSizeLimit(5); err != nil {
		t.Fatal(err)
	}
	if err := m.SetSymbol("ONE"); err != nil {
		t.Fatal(err)
	}
	if err := m.Attach(feed); err != nil {
		t.Fatal(err)
	}

	var trades []*timeandsale.TimeAndSale
	eventually(t, "5 trades of ONE", func() bool {
		trades, err = m.GetEvents()
		return err == nil && len(trades) == 5
	})
	first := trades[0].Index()
	eventually(t, "newer trades", func() bool {
		trades, err = m.GetEvents()
		return err == nil && len(trades) == 5 && trades[0].Index() > first
	})
	for _, trade := range trades {
		if *trade.EventSymbol() != "ONE" || trade.Price() <= 0 || trade.Size() <= 0 ||
			trade.BidPrice() >= trade.AskPrice() {
			t.Errorf("trade %v", trade)
		}
	}

	// Another symbol: its trades come, and the generator stops the trades of the old one.
	if err := m.SetSymbol("TWO"); err != nil {
		t.Fatal(err)
	}
	eventually(t, "trades of TWO", func() bool {
		trades, err = m.GetEvents()
		return err == nil && len(trades) > 0 && *trades[0].EventSymbol() == "TWO"
	})
	eventually(t, "the generator to drop ONE", func() bool {
		s.generator.mu.Lock()
		defer s.generator.mu.Unlock()
		return s.generator.trades["ONE"] == nil && s.generator.trades["TWO"] != nil
	})
}

func TestClose(t *testing.T) {
	s, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
	if !s.Offline() {
		t.Error("a source without an address is not offline")
	}
}

func TestDescription(t *testing.T) {
	s := open(t)
	descriptions := make(chan string, 10)
	d, err := s.NewDescription(func(description string) { descriptions <- description })
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	for _, symbol := range []string{"ONE", "TWO"} {
		if err := d.SetSymbol(symbol); err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-descriptions:
			if want := symbol + " (generated sample data)"; got != want {
				t.Errorf("description %q, want %q", got, want)
			}
		case <-time.After(20 * time.Second):
			t.Fatalf("no description of %s", symbol)
		}
	}
}
