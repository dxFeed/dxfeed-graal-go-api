// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Command time-series-event-model prints the candles of a symbol that TimeSeriesEventModel keeps: the candles from the
// start of the day -days days ago, ordered by time, and at most -size-limit of them.
//
// Without -address the sample publishes daily candles of the last week to a local hub, prints the ones from the time,
// then lowers the size limit and prints the list again, so it runs offline. With -address it prints the list on each
// change until Ctrl+C or the end of -duration:
//
//	go run ./cmd/samples/time-series-event-model
//	go run ./cmd/samples/time-series-event-model -address host:7500 -symbol "AAPL{=1d}" -days 30 -size-limit 10
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/signal"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

var (
	address   = flag.String("address", "", "the address to connect to; empty publishes sample candles to a local hub")
	symbol    = flag.String("symbol", "CANDLE-SAMPLE{=1d}", "the candle symbol")
	days      = flag.Int("days", 3, "the model keeps the candles from the start of the day this many days ago")
	sizeLimit = flag.Int("size-limit", math.MaxInt32, "how many last candles the model keeps")
	duration  = flag.Duration("duration", 0, "how long to run with -address; 0 runs until Ctrl+C")
)

type candlesModel = model.TimeSeriesEventModel[*candle.Candle]

// printer prints the list on each change; it runs on the goroutine of the model.
type printer struct{}

func (printer) ModelChanged(m *candlesModel) {
	if err := printCandles(m, "Changed"); err != nil {
		log.Println(err)
	}
}

func main() {
	flag.Parse()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if *sizeLimit < 0 || *days < 0 {
		return errors.New("-size-limit and -days must not be negative")
	}
	m, err := model.NewTimeSeriesEventModel[*candle.Candle]()
	if err != nil {
		return err
	}
	defer func() { _ = m.Close() }()
	if err := m.SetSizeLimit(int32(*sizeLimit)); err != nil {
		return err
	}
	if err := m.SetFromTime(day(-*days).UnixMilli()); err != nil {
		return err
	}
	// The model keeps the candles whose event symbol equals its symbol: a candle symbol, not a string.
	if err := m.SetSymbol(candle.NewCandleSymbol(*symbol)); err != nil {
		return err
	}
	if *address == "" {
		return runOffline(m)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *duration)
		defer cancel()
	}
	endpoint, err := api.NewEndpoint(api.Feed)
	if err != nil {
		return err
	}
	defer func() { _ = endpoint.Close() }()
	feed, err := endpoint.GetFeed()
	if err != nil {
		return err
	}
	if err := m.AddListener(printer{}); err != nil {
		return err
	}
	if err := m.Attach(feed); err != nil {
		return err
	}
	if err := endpoint.Connect(*address); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}

// runOffline publishes the daily candles of the last week to a local hub, prints the ones from the time of the model,
// then lowers the size limit and prints the list again.
func runOffline(m *candlesModel) error {
	hub, err := api.NewEndpoint(api.LocalHub)
	if err != nil {
		return err
	}
	defer func() { _ = hub.Close() }()
	feed, err := hub.GetFeed()
	if err != nil {
		return err
	}
	publisher, err := hub.GetPublisher()
	if err != nil {
		return err
	}
	if err := m.Attach(feed); err != nil {
		return err
	}
	var candles []any
	for i := -6; i <= 0; i++ {
		c := candle.NewCandle(*symbol)
		c.SetTime(day(i).UnixMilli())
		c.SetCount(1)
		price := float64(100 + i + 6)
		c.SetOpen(price)
		c.SetHigh(price + 1)
		c.SetLow(price - 1)
		c.SetClose(price + 0.5)
		c.SetVolume(1000)
		candles = append(candles, c)
	}
	// The candles from the start of the day -days days ago to today.
	if err := publishUntil(m, publisher, candles, min(*days+1, len(candles))); err != nil {
		return err
	}
	if err := printCandles(m, "Published"); err != nil {
		return err
	}
	// A lower limit drops the oldest candles of the list at once.
	if err := m.SetSizeLimit(2); err != nil {
		return err
	}
	return printCandles(m, "Size limit 2")
}

// publishUntil publishes the candles until the list has size candles: candles published before the subscription of
// the model reaches the hub are lost.
func publishUntil(m *candlesModel, publisher *api.DXPublisher, candles []any, size int) error {
	for deadline := time.Now().Add(10 * time.Second); ; {
		if err := publisher.Publish(candles); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
		list, err := m.GetEvents()
		if err != nil {
			return err
		}
		if len(list) == size {
			return nil
		}
		if time.Now().After(deadline) {
			return errors.New("the candles did not arrive")
		}
	}
}

// today is the start of the UTC day when the sample started.
var today = time.Now().UTC().Truncate(24 * time.Hour)

// day returns the start of the UTC day offset days from today.
func day(offset int) time.Time {
	return today.AddDate(0, 0, offset)
}

func printCandles(m *candlesModel, title string) error {
	candles, err := m.GetEvents()
	if err != nil {
		return err
	}
	fmt.Printf("%s: %d candles\n", title, len(candles))
	for _, c := range candles {
		fmt.Printf("  %s O %v H %v L %v C %v V %v\n", time.UnixMilli(c.Time()).UTC().Format(time.DateOnly), c.Open(),
			c.High(), c.Low(), c.Close(), c.Volume())
	}
	return nil
}
