// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers

/*
#include "dxfg_api.h"
#include <stdlib.h>
*/
import "C"
import (
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/trade"
	"unsafe"
)

type TradeETHMapper struct {
}

func (t TradeETHMapper) GoEvent(native unsafe.Pointer, b *Batch) interface{} {
	tradeNative := (*C.dxfg_v4_trade_eth_t)(native)
	tradeEvent := newEvent(b, &tradeETHTemplate, tradeNative.trade_base.market_event.event_symbol)
	tradeFromC(&tradeEvent.TradeBase, &tradeNative.trade_base)
	return tradeEvent
}

func (t TradeETHMapper) CEvent(a *Allocator, event interface{}) unsafe.Pointer {
	q := (*C.dxfg_v4_trade_eth_t)(a.calloc(unsafe.Sizeof(C.dxfg_v4_trade_eth_t{})))
	tradeToC(a, &q.trade_base, &event.(*trade.TradeETH).TradeBase, C.DXFG_EVENT_TRADE_ETH)
	return unsafe.Pointer(q)
}

// FreeCEvent frees an event made by CEvent.
func (TradeETHMapper) FreeCEvent(event unsafe.Pointer) {
	n := (*C.dxfg_v4_trade_eth_t)(event)
	cFree(unsafe.Pointer(n.trade_base.market_event.event_symbol))
	cFree(event)
}
