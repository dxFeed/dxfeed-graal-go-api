// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers

import (
	"fmt"
	"reflect"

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

// template is the start of a received event: a copy of value, made by the constructor of the event, so that the
// event has the defaults (NaN and others) in the fields that the native event does not carry. symbol is the offset
// of the event symbol field, a *string, which newEvent sets to a slot of each event's own: the SetEventSymbol
// methods of some events write through the pointer, which a copy shares with the template.
type template[T any] struct {
	value  T
	symbol uintptr
}

// newTemplate returns the template of the event; it panics at the start when the event has no eventSymbol field of
// type *string, so that a change of an event cannot go unnoticed.
func newTemplate[T any](event *T) template[T] {
	eventType := reflect.TypeOf((*T)(nil)).Elem()
	field, ok := eventType.FieldByName("eventSymbol")
	if !ok || field.Type != reflect.TypeOf((*string)(nil)) {
		panic(fmt.Sprintf("mappers: %v has no eventSymbol *string field", eventType))
	}
	// The offset of a promoted field is the sum of the offsets of the embedded structs on its path.
	var offset uintptr
	t := eventType
	for _, index := range field.Index {
		if t.Kind() != reflect.Struct {
			panic(fmt.Sprintf("mappers: the eventSymbol field of %v is behind a pointer", eventType))
		}
		f := t.Field(index)
		offset += f.Offset
		t = f.Type
	}
	checkNoReferences(reflect.ValueOf(event).Elem(), eventType, 0, offset)
	return template[T]{value: *event, symbol: offset}
}

// checkNoReferences panics when a field of the template, other than the symbol at symbolOffset, holds a reference
// (a pointer, slice, map and so on): every copy of the template would share what it refers to.
func checkNoReferences(v reflect.Value, eventType reflect.Type, offset, symbolOffset uintptr) {
	for i := 0; i < v.NumField(); i++ {
		f := v.Field(i)
		fieldOffset := offset + v.Type().Field(i).Offset
		switch f.Kind() {
		case reflect.Struct:
			checkNoReferences(f, eventType, fieldOffset, symbolOffset)
		case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Interface, reflect.Func, reflect.Chan:
			if !f.IsNil() && fieldOffset != symbolOffset {
				panic(fmt.Sprintf("mappers: the template of %v shares the field %s", eventType, v.Type().Field(i).Name))
			}
		default:
		}
	}
}

// The templates of the received events; they are only read.
var (
	analyticOrderTemplate     = newTemplate(order.NewAnalyticOrder(""))
	configurationTemplate     = newTemplate(misc.NewConfiguration(""))
	greeksTemplate            = newTemplate(greeks.NewGreeks(""))
	marketMakerTemplate       = newTemplate(marketmaker.NewMarketMaker(""))
	messageTemplate           = newTemplate(misc.NewMessage(""))
	nuamOrderTemplate         = newTemplate(order.NewNuamOrder(""))
	nuamTimeAndSaleTemplate   = newTemplate(timeandsale.NewNuamTimeAndSale(""))
	nuamTradeTemplate         = newTemplate(trade.NewNuamTrade(""))
	optionSaleTemplate        = newTemplate(optionsale.NewOptionSale(""))
	orderImbalanceTemplate    = newTemplate(orderimbalance.NewOrderImbalance(""))
	orderTemplate             = newTemplate(order.NewOrder(""))
	otcMarketsOrderTemplate   = newTemplate(order.NewOtcMarketsOrder(""))
	profileTemplate           = newTemplate(profile.NewProfile(""))
	quoteTemplate             = newTemplate(quote.NewQuote(""))
	seriesTemplate            = newTemplate(series.NewSeries(""))
	spreadOrderTemplate       = newTemplate(order.NewSpreadOrder(""))
	summaryTemplate           = newTemplate(summary.NewSummary(""))
	textConfigurationTemplate = newTemplate(misc.NewTextConfiguration(""))
	textMessageTemplate       = newTemplate(misc.NewTextMessage(""))
	theoPriceTemplate         = newTemplate(theoprice.NewTheoPrice(""))
	timeAndSaleTemplate       = newTemplate(timeandsale.NewTimeAndSale(""))
	tradeETHTemplate          = newTemplate(trade.NewTradeETH(""))
	tradeTemplate             = newTemplate(trade.NewTrade(""))
	underlyingTemplate        = newTemplate(underlying.NewUnderlying(""))
)
