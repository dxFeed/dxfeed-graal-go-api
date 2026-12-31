// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Command print-candles subscribes to the hourly candles of a symbol for the last day and prints them as they arrive,
// until Ctrl+C.
//
//	go run ./cmd/samples/print-candles -address demo.dxfeed.com:7300 -symbol AAPL
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/common"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
)

type PrintEvents func(events []interface{})

func (pr PrintEvents) Update(events []any) {
	pr(events)
}

type PrintState func(old common.ConnectionState, new common.ConnectionState)

func (pr PrintState) UpdateState(old common.ConnectionState, new common.ConnectionState) {
	pr(old, new)
}

func main() {
	// For token-based authorization, use the address format "demo.dxfeed.com:7300[login=entitle:token]".
	address := flag.String("address", "demo.dxfeed.com:7300", "the address to connect to")
	base := flag.String("symbol", "AAPL", "the symbol to print the candles of; the period is always one hour")
	flag.Parse()
	// Ctrl+C from now on ends the sample through ctx, so that the deferred calls close the endpoint.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// The candle symbol of hourly candles: the same as candle.NewCandleSymbol("AAPL{=h}").
	symbol, err := candle.NewCandleSymbolWithAttributes(*base, candle.NewCandlePeriod(1, candle.CandleTypeHour))
	if err != nil {
		panic(err)
	}
	fmt.Printf("Candle symbol %s: period %s, price %s\n", symbol, symbol.Period(), symbol.Price())

	endpoint, err := api.NewEndpoint(api.Feed)
	if err != nil {
		panic(err)
	}
	defer func(endpoint *api.DXEndpoint) {
		_ = endpoint.Close()
	}(endpoint)
	endpoint.AddListener(PrintState(func(old common.ConnectionState, new common.ConnectionState) {
		fmt.Printf("Connection state changed from %s to %s\n", old, new)
	}))

	err = endpoint.Connect(*address)
	if err != nil {
		panic(err)
	}

	feed, err := endpoint.GetFeed()
	if err != nil {
		panic(err)
	}

	subscription, err := feed.CreateSubscription(eventcodes.Candle)
	if err != nil {
		panic(err)
	}
	defer func() { _ = subscription.Close() }()

	err = subscription.AddListener(PrintEvents(func(events []interface{}) {
		for _, event := range events {
			if c, ok := event.(*candle.Candle); ok {
				fmt.Println(c)
			}
		}
	}))
	if err != nil {
		panic(err)
	}

	// Candles are time series events: request them from a time. osub.Candle(symbol) alone subscribes to the last
	// candle only.
	fromTime := time.Now().Add(-24 * time.Hour).UnixMilli()
	err = subscription.AddSymbol(osub.NewTimeSeriesSubscriptionSymbol(osub.Candle(symbol), fromTime))
	if err != nil {
		panic(err)
	}

	// Print the candles until Ctrl+C; returning from main closes the subscription and the endpoint.
	<-ctx.Done()
}
