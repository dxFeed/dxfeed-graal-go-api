// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Command indexed-event-model prints the orders of a symbol that IndexedEventModel keeps: the orders of all sources,
// ordered by source and index, without the removed ones, and at most -size-limit of them.
//
// Without -address the sample publishes a few orders to a local hub, then removes one and lowers the size limit, and
// prints the list after each step, so it runs offline. With -address it prints the list on each change until Ctrl+C or
// the end of -duration:
//
//	go run ./cmd/samples/indexed-event-model
//	go run ./cmd/samples/indexed-event-model -address host:7500 -symbol AAPL -size-limit 20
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
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/order"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/side"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

var (
	address   = flag.String("address", "", "the address to connect to; empty publishes sample orders to a local hub")
	symbol    = flag.String("symbol", "ORDERS-SAMPLE", "the symbol of the orders")
	sizeLimit = flag.Int("size-limit", math.MaxInt32, "how many last orders the model keeps")
	duration  = flag.Duration("duration", 0, "how long to run with -address; 0 runs until Ctrl+C")
)

type ordersModel = model.IndexedEventModel[*order.Order]

// printer prints the list on each change; it runs on the goroutine of the model.
type printer struct{}

func (printer) ModelChanged(m *ordersModel) {
	if err := printOrders(m, "Changed"); err != nil {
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
	if *sizeLimit < 0 {
		return errors.New("-size-limit is negative")
	}
	m, err := model.NewIndexedEventModel[*order.Order]()
	if err != nil {
		return err
	}
	defer func() { _ = m.Close() }()
	if err := m.SetSizeLimit(int32(*sizeLimit)); err != nil {
		return err
	}
	if err := m.SetSymbol(*symbol); err != nil {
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

// runOffline publishes orders of two sources to a local hub, removes one of them and lowers the size limit, and prints
// the list after each step.
func runOffline(m *ordersModel) error {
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
	orders := []any{
		newOrder(order.NtvL3(), 3, 103, 0),
		newOrder(order.NtvL3(), 1, 101, 0),
		newOrder(order.Default(), 2, 102, 0),
		newOrder(order.NtvL3(), 4, 104, 0),
	}
	if err := publishUntil(m, publisher, orders, 4); err != nil {
		return err
	}
	if err := printOrders(m, "Published"); err != nil {
		return err
	}
	removed := []any{newOrder(order.NtvL3(), 3, 103, events.RemoveEvent.Flag())}
	if err := publishUntil(m, publisher, removed, 3); err != nil {
		return err
	}
	if err := printOrders(m, "Removed NTV 3"); err != nil {
		return err
	}
	// A lower limit drops the first orders of the list at once.
	if err := m.SetSizeLimit(2); err != nil {
		return err
	}
	return printOrders(m, "Size limit 2")
}

// publishUntil publishes the orders until the list has size orders: orders published before the subscription of the
// model reaches the hub are lost.
func publishUntil(m *ordersModel, publisher *api.DXPublisher, orders []any, size int) error {
	for deadline := time.Now().Add(10 * time.Second); ; {
		if err := publisher.Publish(orders); err != nil {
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
			return errors.New("the orders did not arrive")
		}
	}
}

func newOrder(source *order.Source, index int64, price float64, flags int32) *order.Order {
	o := order.NewOrder(*symbol)
	_ = o.SetIndex(index)
	o.SetOrderSource(source)
	o.SetEventFlags(flags)
	o.SetSide(side.Buy)
	o.SetPrice(price)
	o.SetSize(1)
	return o
}

func printOrders(m *ordersModel, title string) error {
	orders, err := m.GetEvents()
	if err != nil {
		return err
	}
	fmt.Printf("%s: %d orders\n", title, len(orders))
	for _, o := range orders {
		source := ""
		if s := o.OrderSourceName(); s != nil {
			source = *s
		}
		fmt.Printf("  %s %d: %v %v x %v\n", source, o.Index()&math.MaxUint32, o.Side(), o.Price(), o.Size())
	}
	return nil
}
