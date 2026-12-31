// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package model_test

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

type tnsListModel = model.TimeSeriesEventModel[*timeandsale.TimeAndSale]

func newTnsListModel(t *testing.T) *tnsListModel {
	t.Helper()
	m, err := model.NewTimeSeriesEventModel[*timeandsale.TimeAndSale]()
	if err != nil {
		t.Fatalf("NewTimeSeriesEventModel: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

// tnsTimes returns the times of the events of the model.
func tnsTimes(t *testing.T, m *tnsListModel) []int64 {
	t.Helper()
	trades, err := m.GetEvents()
	if err != nil {
		t.Fatalf("GetEvents: %v", err)
	}
	times := []int64{}
	for _, tns := range trades {
		times = append(times, tns.Time())
	}
	return times
}

func hasTimes(t *testing.T, m *tnsListModel, want ...int64) func() bool {
	return func() bool { return reflect.DeepEqual(tnsTimes(t, m), append([]int64{}, want...)) }
}

func publishTnsUntil(t *testing.T, f *tnsFixture, m *tnsListModel, trades []*timeandsale.TimeAndSale, check func() bool) {
	t.Helper()
	for deadline := time.Now().Add(bookWait); ; {
		f.publish(trades...)
		f.process()
		if check() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the list did not reach the expected state: %v", tnsTimes(t, m))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func listTrades() []*timeandsale.TimeAndSale {
	return []*timeandsale.TimeAndSale{newTnsAt(3000, 3, 0), newTnsAt(1000, 1, 0), newTnsAt(2000, 2, 0),
		newTnsAt(4000, 4, 0)}
}

func TestTimeSeriesEventModelDefaults(t *testing.T) {
	m := newTnsListModel(t)
	if fromTime, err := m.GetFromTime(); fromTime != math.MaxInt64 || err != nil {
		t.Errorf("GetFromTime = %d, %v; want MaxInt64", fromTime, err)
	}
	if symbol, err := m.GetSymbol(); symbol != nil || err != nil {
		t.Errorf("GetSymbol = %v, %v; want nil", symbol, err)
	}
	if limit, err := m.GetSizeLimit(); limit != math.MaxInt32 || err != nil {
		t.Errorf("GetSizeLimit = %d, %v; want MaxInt32", limit, err)
	}
	if _, err := model.NewTimeSeriesEventModel[events.TimeSeriesEvent](); err == nil {
		t.Error("NewTimeSeriesEventModel of an interface type succeeded")
	}
}

func TestTimeSeriesEventModelFromTimeOrderAndLimit(t *testing.T) {
	f := newFixture[*timeandsale.TimeAndSale](t)
	m := newTnsListModel(t)
	listener := &listListener[tnsListModel]{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	if err := m.SetSymbol(testSymbol); err != nil {
		t.Fatalf("SetSymbol: %v", err)
	}
	if err := m.SetFromTime(1500); err != nil {
		t.Fatalf("SetFromTime: %v", err)
	}
	if err := m.Attach(f.feed); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	f.process()
	// The events before the from time are not in the list, the others are ordered by time.
	publishTnsUntil(t, f, m, listTrades(), hasTimes(t, m, 2000, 3000, 4000))
	if listener.calls.Load() == 0 {
		t.Error("the listener was not called")
	}
	if fromTime, err := m.GetFromTime(); fromTime != 1500 || err != nil {
		t.Errorf("GetFromTime = %d, %v; want 1500", fromTime, err)
	}
	if symbol, err := m.GetSymbol(); symbol != osub.String(testSymbol) || err != nil {
		t.Errorf("GetSymbol = %#v, %v; want osub.String(%q)", symbol, err, testSymbol)
	}

	// A model from the time 0 gets all events; the hub passes on only changed ones.
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	m = newTnsListModel(t)
	listener = &listListener[tnsListModel]{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	if err := m.SetSymbol(testSymbol); err != nil {
		t.Fatalf("SetSymbol: %v", err)
	}
	if err := m.SetFromTime(0); err != nil {
		t.Fatalf("SetFromTime: %v", err)
	}
	if err := m.Attach(f.feed); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	f.process()
	changed := listTrades()
	for _, tns := range changed {
		tns.SetSize(tns.Size() + 10)
	}
	publishTnsUntil(t, f, m, changed, hasTimes(t, m, 1000, 2000, 3000, 4000))

	// The size limit drops the oldest events.
	if err := m.SetSizeLimit(2); err != nil {
		t.Fatalf("SetSizeLimit: %v", err)
	}
	if got := tnsTimes(t, m); !reflect.DeepEqual(got, []int64{3000, 4000}) {
		t.Errorf("events with the size limit 2 = %v", got)
	}

	// No symbol empties the list.
	calls := listener.calls.Load()
	if err := m.SetSymbol(nil); err != nil {
		t.Fatalf("SetSymbol(nil): %v", err)
	}
	if got := tnsTimes(t, m); len(got) != 0 {
		t.Errorf("events without a symbol = %v", got)
	}
	eventually(t, "a notification of SetSymbol(nil)", func() bool { return listener.calls.Load() > calls })
}

// TestTimeSeriesEventModelCandles gets candles with a candle symbol, as the documentation says.
func TestTimeSeriesEventModelCandles(t *testing.T) {
	hub, err := api.NewEndpoint(api.LocalHub)
	if err != nil {
		t.Fatalf("NewEndpoint: %v", err)
	}
	t.Cleanup(func() { _ = hub.Close() })
	feed, err := hub.GetFeed()
	if err != nil {
		t.Fatalf("GetFeed: %v", err)
	}
	publisher, err := hub.GetPublisher()
	if err != nil {
		t.Fatalf("GetPublisher: %v", err)
	}
	m, err := model.NewTimeSeriesEventModel[*candle.Candle]()
	if err != nil {
		t.Fatalf("NewTimeSeriesEventModel: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	if err := m.SetFromTime(0); err != nil {
		t.Fatalf("SetFromTime: %v", err)
	}
	if err := m.SetSymbol(candle.NewCandleSymbol("CANDLE-MODEL{=1d}")); err != nil {
		t.Fatalf("SetSymbol: %v", err)
	}
	if err := m.Attach(feed); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	eventually(t, "the candles", func() bool {
		var published []interface{}
		for _, day := range []int64{2000, 1000} {
			c := candle.NewCandle("CANDLE-MODEL{=d}")
			c.SetTime(day * 86400)
			c.SetClose(float64(day))
			published = append(published, c)
		}
		if err := publisher.Publish(published); err != nil {
			t.Fatalf("Publish: %v", err)
		}
		candles, err := m.GetEvents()
		if err != nil {
			t.Fatalf("GetEvents: %v", err)
		}
		return len(candles) == 2 && candles[0].Close() == 1000 && candles[1].Close() == 2000
	})
}

func TestTimeSeriesEventModelClose(t *testing.T) {
	m := newTnsListModel(t)
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := m.GetFromTime(); !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("GetFromTime after Close: %v", err)
	}
	if err := m.SetFromTime(0); !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("SetFromTime after Close: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
}
