// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package events_test

import (
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/greeks"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/marketmaker"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/optionsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/order"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/series"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/theoprice"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/underlying"
)

// The indexed and time series events implement IndexedEvent.
var (
	_ events.IndexedEvent = (*candle.Candle)(nil)
	_ events.IndexedEvent = (*candle.DailyCandle)(nil)
	_ events.IndexedEvent = (*greeks.Greeks)(nil)
	_ events.IndexedEvent = (*order.Order)(nil)
	_ events.IndexedEvent = (*order.AnalyticOrder)(nil)
	_ events.IndexedEvent = (*order.SpreadOrder)(nil)
	_ events.IndexedEvent = (*order.OtcMarketsOrder)(nil)
	_ events.IndexedEvent = (*order.NuamOrder)(nil)
	_ events.IndexedEvent = (*timeandsale.NuamTimeAndSale)(nil)
	_ events.IndexedEvent = (*optionsale.OptionSale)(nil)
	_ events.IndexedEvent = (*marketmaker.MarketMaker)(nil)
	_ events.IndexedEvent = (*series.Series)(nil)
	_ events.IndexedEvent = (*theoprice.TheoPrice)(nil)
	_ events.IndexedEvent = (*timeandsale.TimeAndSale)(nil)
	_ events.IndexedEvent = (*underlying.Underlying)(nil)
)
