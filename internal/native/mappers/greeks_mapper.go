// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers

/*
#include "dxfg_api.h"
#include <stdlib.h>
*/
import "C"
import (
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/greeks"
	"unsafe"
)

type GreeksMapper struct{}

func (m GreeksMapper) CEvent(a *Allocator, event interface{}) unsafe.Pointer {
	g := event.(*greeks.Greeks)
	n := (*C.dxfg_v4_greeks_t)(a.calloc(unsafe.Sizeof(C.dxfg_v4_greeks_t{})))
	n.market_event.event_type.clazz = C.DXFG_EVENT_GREEKS
	n.market_event.event_symbol = a.cString(*g.EventSymbol())
	n.market_event.event_time = C.int64_t(g.EventTime())
	n.event_flags = C.int32_t(g.EventFlags())
	n.index = C.int64_t(g.Index())
	n.price = C.double(g.Price())
	n.volatility = C.double(g.Volatility())
	n.delta = C.double(g.Delta())
	n.gamma = C.double(g.Gamma())
	n.theta = C.double(g.Theta())
	n.rho = C.double(g.Rho())
	n.vega = C.double(g.Vega())
	return unsafe.Pointer(n)
}

func (m GreeksMapper) GoEvent(native unsafe.Pointer, b *Batch) interface{} {
	n := (*C.dxfg_v4_greeks_t)(native)
	g := newEvent(b, &greeksTemplate, n.market_event.event_symbol)
	g.SetEventTime(int64(n.market_event.event_time))
	g.SetEventFlags(int32(n.event_flags))
	g.SetIndex(int64(n.index))
	g.SetPrice(float64(n.price))
	g.SetVolatility(float64(n.volatility))
	g.SetDelta(float64(n.delta))
	g.SetGamma(float64(n.gamma))
	g.SetTheta(float64(n.theta))
	g.SetRho(float64(n.rho))
	g.SetVega(float64(n.vega))
	return g
}

// FreeCEvent frees an event made by CEvent.
func (GreeksMapper) FreeCEvent(event unsafe.Pointer) {
	n := (*C.dxfg_v4_greeks_t)(event)
	cFree(unsafe.Pointer(n.market_event.event_symbol))
	cFree(event)
}
