// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers

/*
#include "dxfg_api.h"
#include <stdlib.h>
*/
import "C"
import (
	"unsafe"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/summary"
)

type SummaryMapper struct{}

func (m SummaryMapper) CEvent(a *Allocator, event interface{}) unsafe.Pointer {
	s := event.(*summary.Summary)

	n := (*C.dxfg_v4_summary_t)(a.calloc(unsafe.Sizeof(C.dxfg_v4_summary_t{})))
	n.market_event.event_type.clazz = C.DXFG_EVENT_SUMMARY
	n.market_event.event_symbol = a.cString(*s.EventSymbol())
	n.market_event.event_time = C.int64_t(s.EventTime())
	n.day_id = C.int32_t(s.DayId())
	n.day_open_price = C.double(s.DayOpenPrice())
	n.day_high_price = C.double(s.DayHighPrice())
	n.day_low_price = C.double(s.DayLowPrice())
	n.day_close_price = C.double(s.DayClosePrice())
	n.prev_day_id = C.int32_t(s.PrevDayId())
	n.prev_day_close_price = C.double(s.PrevDayClosePrice())
	n.prev_day_volume = C.double(s.PrevDayVolume())
	n.open_interest = C.int64_t(s.OpenInterest())
	n.flags = C.int32_t(s.Flags())
	return unsafe.Pointer(n)
}

func (m SummaryMapper) GoEvent(native unsafe.Pointer, b *Batch) interface{} {
	n := (*C.dxfg_v4_summary_t)(native)

	s := newEvent(b, &summaryTemplate, n.market_event.event_symbol)
	s.SetEventTime(int64(n.market_event.event_time))
	s.SetDayId(int32(n.day_id))
	s.SetDayOpenPrice(float64(n.day_open_price))
	s.SetDayHighPrice(float64(n.day_high_price))
	s.SetDayLowPrice(float64(n.day_low_price))
	s.SetDayClosePrice(float64(n.day_close_price))
	s.SetPrevDayId(int32(n.prev_day_id))
	s.SetPrevDayClosePrice(float64(n.prev_day_close_price))
	s.SetPrevDayVolume(float64(n.prev_day_volume))
	s.SetOpenInterest(int64(n.open_interest))
	s.SetFlags(int32(n.flags))
	return s
}

// FreeCEvent frees an event made by CEvent.
func (SummaryMapper) FreeCEvent(event unsafe.Pointer) {
	n := (*C.dxfg_v4_summary_t)(event)
	cFree(unsafe.Pointer(n.market_event.event_symbol))
	cFree(event)
}
