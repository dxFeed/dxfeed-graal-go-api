// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers_test

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"unsafe"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native/mappers"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/greeks"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/marketmaker"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/misc"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/optionsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/order"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/orderimbalance"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/profile"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/series"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/summary"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/theoprice"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/trade"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/underlying"
)

// eventsWithDefaults returns one event of every type that has a mapper, as its constructor makes it.
func eventsWithDefaults() []events.EventType {
	return []events.EventType{
		candle.NewCandle("CANDLE{=d}"), candle.NewDailyCandle("DAILY{=d}"), greeks.NewGreeks("GREEKS"),
		marketmaker.NewMarketMaker("MM"), misc.NewMessage("MESSAGE"), misc.NewTextMessage("TEXT_MESSAGE"),
		misc.NewConfiguration("CONFIGURATION"), misc.NewTextConfiguration("TEXT_CONFIGURATION"),
		optionsale.NewOptionSale("OPTION_SALE"), order.NewOrder("ORDER"), order.NewAnalyticOrder("ANALYTIC"),
		order.NewSpreadOrder("SPREAD"), order.NewOtcMarketsOrder("OTC"), order.NewNuamOrder("NUAM_ORDER"),
		orderimbalance.NewOrderImbalance("IMBALANCE"), profile.NewProfile("PROFILE"), quote.NewQuote("QUOTE"),
		series.NewSeries("SERIES"), summary.NewSummary("SUMMARY"), theoprice.NewTheoPrice("THEO"),
		timeandsale.NewTimeAndSale("TNS"), timeandsale.NewNuamTimeAndSale("NUAM_TNS"), trade.NewTrade("TRADE"),
		trade.NewTradeETH("TRADE_ETH"), trade.NewNuamTrade("NUAM_TRADE"), underlying.NewUnderlying("UNDERLYING"),
	}
}

// convert maps the events to C memory and back through one batch with the cache, as a listener call does.
func convert(t testing.TB, all []events.EventType, cache *mappers.SymbolCache) []any {
	available := mappers.AvailableMappers()
	var a mappers.Allocator
	defer a.Free()
	natives := make([]unsafe.Pointer, len(all))
	for i, event := range all {
		natives[i] = available[event.Type().NativeCode()].CEvent(&a, event)
	}
	b := mappers.NewBatch(cache)
	defer b.Close()
	for _, event := range all {
		b.Count(event.Type().NativeCode())
	}
	got := make([]any, len(all))
	for i, event := range all {
		code := event.Type().NativeCode()
		b.Next(code)
		got[i] = available[code].GoEvent(natives[i], b)
	}
	return got
}

// TestBatchEqualsSingle converts every event, with its defaults and with every string set, several times in one
// batch and checks that each comes back equal, field by field, to the event and to the one converted without a batch.
func TestBatchEqualsSingle(t *testing.T) {
	var all []events.EventType
	for i := 0; i < 3; i++ {
		all = append(all, eventsWithDefaults()...)
		all = append(all, eventsWithAllStrings()...)
	}
	available := mappers.AvailableMappers()
	got := convert(t, all, mappers.NewSymbolCache())
	for i, event := range all {
		native := available[event.Type().NativeCode()].CEvent(nil, event)
		single := available[event.Type().NativeCode()].GoEvent(native, nil)
		available[event.Type().NativeCode()].FreeCEvent(native)
		if !deepEqual(reflect.ValueOf(got[i]), reflect.ValueOf(single)) {
			t.Errorf("%T: the batch gives\n %v\nwithout a batch\n %v", event, got[i], single)
		}
		if fmt.Sprint(got[i]) != fmt.Sprint(event) {
			t.Errorf("%T changed:\n got %v\nwant %v", event, got[i], event)
		}
	}
}

// deepEqual compares two values field by field, following pointers, with NaN equal to NaN.
func deepEqual(a, b reflect.Value) bool {
	if a.Kind() != b.Kind() {
		return false
	}
	switch a.Kind() {
	case reflect.Interface, reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		return a.Type() == b.Type() && deepEqual(a.Elem(), b.Elem())
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if !deepEqual(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Slice, reflect.Array:
		if a.Len() != b.Len() {
			return false
		}
		for i := 0; i < a.Len(); i++ {
			if !deepEqual(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Float32, reflect.Float64:
		x, y := a.Float(), b.Float()
		return x == y || math.IsNaN(x) && math.IsNaN(y)
	case reflect.Map, reflect.Func, reflect.Chan:
		return a.IsNil() && b.IsNil()
	case reflect.String:
		return a.String() == b.String()
	case reflect.Bool:
		return a.Bool() == b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() == b.Int()
	default:
		return a.Uint() == b.Uint()
	}
}

// TestBatchSymbolsOwned checks that the events of a batch share the symbol text but not the symbol pointer, and
// that more events than counted still get events of their own.
func TestBatchSymbolsOwned(t *testing.T) {
	var all []events.EventType
	for i := 0; i < 150; i++ {
		all = append(all, trade.NewTrade("SAME"), quote.NewQuote("SAME"))
	}
	got := convert(t, all, mappers.NewSymbolCache())
	first := got[0].(*trade.Trade)
	seen := map[*trade.Trade]bool{}
	for i := 0; i < len(got); i += 2 {
		tr := got[i].(*trade.Trade)
		if seen[tr] {
			t.Fatalf("event %d is shared", i)
		}
		seen[tr] = true
		if i > 0 && tr.EventSymbol() == first.EventSymbol() {
			t.Fatalf("event %d shares the symbol pointer of event 0", i)
		}
		if *tr.EventSymbol() != "SAME" || *got[i+1].(*quote.Quote).EventSymbol() != "SAME" {
			t.Fatalf("event %d: symbols %q, %q", i, *tr.EventSymbol(), *got[i+1].(*quote.Quote).EventSymbol())
		}
		if unsafe.StringData(*tr.EventSymbol()) != unsafe.StringData(*first.EventSymbol()) {
			t.Errorf("event %d: the symbol text is not shared", i)
		}
	}
	other := "OTHER"
	first.SetEventSymbol(&other)
	first.SetPrice(1)
	second := got[2].(*trade.Trade)
	if *second.EventSymbol() != "SAME" || second.Price() == 1 {
		t.Errorf("a change of event 0 changed event 1: %v", second)
	}

	// Taking more events of a class than counted.
	b := mappers.NewBatch(nil)
	defer b.Close()
	available := mappers.AvailableMappers()
	var a mappers.Allocator
	defer a.Free()
	native := available[trade.NewTrade("X").Type().NativeCode()].CEvent(&a, trade.NewTrade("X"))
	events := map[any]bool{}
	for i := 0; i < 3; i++ {
		b.Next(trade.NewTrade("X").Type().NativeCode())
		events[available[trade.NewTrade("X").Type().NativeCode()].GoEvent(native, b)] = true
	}
	if len(events) != 3 {
		t.Errorf("%d distinct events of 3 uncounted ones", len(events))
	}
}

// TestBatchDistinctSymbols converts two events of each type whose SetEventSymbol writes through the symbol pointer,
// with different symbols, and checks that each keeps its own symbol, also after a change of the other's.
func TestBatchDistinctSymbols(t *testing.T) {
	all := []events.EventType{quote.NewQuote("A"), quote.NewQuote("B"), greeks.NewGreeks("A"), greeks.NewGreeks("B"),
		summary.NewSummary("A"), summary.NewSummary("B"), timeandsale.NewTimeAndSale("A"),
		timeandsale.NewTimeAndSale("B"), underlying.NewUnderlying("A"), underlying.NewUnderlying("B"),
		timeandsale.NewNuamTimeAndSale("A"), timeandsale.NewNuamTimeAndSale("B")}
	type symbolSetter interface{ SetEventSymbol(string) }
	got := convert(t, all, mappers.NewSymbolCache())
	for i := 0; i < len(got); i += 2 {
		if fmt.Sprint(got[i]) != fmt.Sprint(all[i]) || fmt.Sprint(got[i+1]) != fmt.Sprint(all[i+1]) {
			t.Fatalf("%T: got %v and %v", all[i], got[i], got[i+1])
		}
		got[i].(symbolSetter).SetEventSymbol("C")
		if fmt.Sprint(got[i+1]) != fmt.Sprint(all[i+1]) {
			t.Errorf("%T: a change of the first event changed the second: %v", all[i], got[i+1])
		}
	}
	// The templates are intact.
	for i, event := range convert(t, all, nil) {
		if fmt.Sprint(event) != fmt.Sprint(all[i]) {
			t.Errorf("%T after the changes: %v, want %v", event, event, all[i])
		}
	}
}

// TestSymbolCacheBound fills a cache beyond its bound: it starts over and keeps converting.
func TestSymbolCacheBound(t *testing.T) {
	cache := mappers.NewSymbolCache()
	const n = 70000
	all := make([]events.EventType, n)
	for i := range all {
		all[i] = trade.NewTrade("S" + strconv.Itoa(i))
	}
	got := convert(t, all, cache)
	if size := mappers.CacheSize(cache); size == 0 || size > 65536 {
		t.Errorf("cache size %d", size)
	}
	for i, event := range got {
		if want := "S" + strconv.Itoa(i); *event.(*trade.Trade).EventSymbol() != want {
			t.Fatalf("event %d: symbol %q, want %q", i, *event.(*trade.Trade).EventSymbol(), want)
		}
	}
}

// TestSymbolCacheConcurrent converts batches with one cache from several goroutines, as concurrent listener calls do.
func TestSymbolCacheConcurrent(t *testing.T) {
	cache := mappers.NewSymbolCache()
	all := make([]events.EventType, 100)
	for i := range all {
		all[i] = trade.NewTrade("S" + strconv.Itoa(i%10))
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := 0; r < 20; r++ {
				for i, event := range convert(t, all, cache) {
					if want := "S" + strconv.Itoa(i%10); *event.(*trade.Trade).EventSymbol() != want {
						t.Errorf("symbol %q, want %q", *event.(*trade.Trade).EventSymbol(), want)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
}
