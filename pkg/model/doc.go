// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package model holds the models of the events of a feed, as the C++ and Java APIs have them.
//
// IndexedTxModel passes the complete transactions of the indexed events of a symbol, such as the orders of an order
// book, to its listener:
//
//	m, err := model.NewIndexedTxModelBuilder[*order.Order]().
//		WithFeed(feed).
//		WithSymbol("AAPL").
//		WithSources(ntv).
//		WithListener(func(source events.IndexedEventSourceInterface, orders []*order.Order, isSnapshot bool) {
//			...
//		}).
//		Build()
//	...
//	defer m.Close()
//
// TimeSeriesTxModel does the same for the time series events of a symbol from a time, such as candles:
//
//	m, err := model.NewTimeSeriesTxModelBuilder[*candle.Candle]().
//		WithFeed(feed).
//		WithSymbol("AAPL{=1d}").
//		WithFromTime(from).
//		WithListener(func(candles []*candle.Candle, isSnapshot bool) {
//			...
//		}).
//		Build()
//
// MarketDepthModel keeps the order book of a symbol on top of IndexedTxModel and passes the best buy and sell orders,
// up to a depth limit, to its listener:
//
//	m, err := model.NewMarketDepthModelBuilder[*order.Order]().
//		WithFeed(feed).
//		WithSymbol("AAPL").
//		WithSources(ntv).
//		WithDepthLimit(10).
//		WithAggregationPeriod(time.Second).
//		WithListener(func(buy, sell []*order.Order) {
//			...
//		}).
//		Build()
//
// OrderBookModel is the order book of the Java API: it merges the composite, regional, aggregate and individual orders
// of a symbol by a filter and applies a lot size; its methods may be called from any goroutine:
//
//	m, err := model.NewOrderBookModel()
//	...
//	defer m.Close()
//	err = m.SetFilter(model.OrderBookModelFilterAll)
//	err = m.SetSymbol("AAPL")
//	err = m.Attach(feed)
//	buy, err := m.GetBuyOrders()
//
// IndexedEventModel and TimeSeriesEventModel are the lists of the events of a symbol of the Java API: the indexed events
// ordered by source and index, the time series events from a time ordered by time; their methods may be called from
// any goroutine as well:
//
//	m, err := model.NewTimeSeriesEventModel[*candle.Candle]()
//	...
//	defer m.Close()
//	err = m.SetSymbol(candle.NewCandleSymbol("AAPL{=1d}"))
//	err = m.SetFromTime(from)
//	err = m.SetSizeLimit(100)
//	err = m.Attach(feed)
//	candles, err := m.GetEvents()
package model
