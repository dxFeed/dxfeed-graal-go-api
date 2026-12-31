// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Command order-book-model prints the order book of a symbol that OrderBookModel builds: the composite, regional,
// aggregate and individual orders chosen by a filter, with the lot size applied.
//
// Without -address the sample publishes a few orders to a local hub and prints the book with the filter COMPOSITE and
// then with -filter, so it runs offline. With -address it prints the best orders of the book on each change until
// Ctrl+C or the end of -duration:
//
//	go run ./cmd/samples/order-book-model
//	go run ./cmd/samples/order-book-model -address host:7500 -symbol AAPL -filter COMPOSITE_REGIONAL -depth 5
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/order"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/side"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

var (
	address = flag.String("address", "", "the address to connect to; empty publishes sample orders to a local hub")
	symbol  = flag.String("symbol", "BOOK-SAMPLE", "the symbol of the book")
	filter  = flag.String("filter", "ALL",
		"the filter: COMPOSITE, REGIONAL, AGGREGATE, ORDER, COMPOSITE_REGIONAL, COMPOSITE_REGIONAL_AGGREGATE or ALL")
	lotSize  = flag.Int("lot-size", 1, "the lot size")
	depth    = flag.Int("depth", 10, "how many orders of each side to print")
	duration = flag.Duration("duration", 0, "how long to run with -address; 0 runs until Ctrl+C")
)

// printer prints the book on each change; it runs on the goroutine of the model.
type printer struct{}

func (printer) ModelChanged(m *model.OrderBookModel) {
	if err := printBook(m); err != nil {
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
	f, err := parseFilter(*filter)
	if err != nil {
		return err
	}
	m, err := model.NewOrderBookModel()
	if err != nil {
		return err
	}
	defer func() { _ = m.Close() }()
	if err := m.SetFilter(f); err != nil {
		return err
	}
	if err := m.SetLotSize(int32(*lotSize)); err != nil {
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

// runOffline publishes individual orders on both sides and a composite buy order to a local hub, then prints the book
// with the filter COMPOSITE and with the filter of the flag.
func runOffline(m *model.OrderBookModel) error {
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
	f, err := m.GetFilter()
	if err != nil {
		return err
	}
	if err := m.SetFilter(model.OrderBookModelFilterComposite); err != nil {
		return err
	}
	if err := m.Attach(feed); err != nil {
		return err
	}
	orders := []any{
		newOrder(order.NtvL3(), order.ScopeOrder, side.Buy, 1, 100, 10),
		newOrder(order.NtvL3(), order.ScopeOrder, side.Buy, 2, 101, 5),
		newOrder(order.NtvL3(), order.ScopeOrder, side.Sell, 3, 102, 7),
		newOrder(order.Default(), order.ScopeComposite, side.Buy, 4, 99, 2),
	}
	if err := publishUntil(m, publisher, orders, notEmpty); err != nil {
		return err
	}
	if err := printBook(m); err != nil {
		return err
	}
	// The model keeps the orders of all scopes: the filter only chooses the ones it shows.
	if err := m.SetFilter(f); err != nil {
		return err
	}
	return printBook(m)
}

// publishUntil publishes the orders until the book satisfies done, then once more: orders published before the
// subscription of the model reaches the hub are lost, and done sees only the orders that the filter shows.
func publishUntil(m *model.OrderBookModel, publisher *api.DXPublisher, orders []any,
	done func(buy, sell []*order.Order) bool) error {
	for deadline := time.Now().Add(10 * time.Second); ; {
		if err := publisher.Publish(orders); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
		buy, err := m.GetBuyOrders()
		if err != nil {
			return err
		}
		sell, err := m.GetSellOrders()
		if err != nil {
			return err
		}
		if done(buy, sell) {
			// The model ignores the orders it already has, and gets the ones of a later subscription.
			if err := publisher.Publish(orders); err != nil {
				return err
			}
			time.Sleep(50 * time.Millisecond)
			return nil
		}
		if time.Now().After(deadline) {
			return errors.New("the orders did not arrive")
		}
	}
}

func newOrder(source *order.Source, scope order.Scope, s side.Side, index int64, price, size float64) *order.Order {
	o := order.NewOrder(*symbol)
	_ = o.SetIndex(index)
	o.SetOrderSource(source)
	o.SetScope(scope)
	o.SetSide(s)
	o.SetPrice(price)
	o.SetSize(size)
	return o
}

func printBook(m *model.OrderBookModel) error {
	f, err := m.GetFilter()
	if err != nil {
		return err
	}
	buy, err := m.GetBuyOrders()
	if err != nil {
		return err
	}
	sell, err := m.GetSellOrders()
	if err != nil {
		return err
	}
	fmt.Printf("Filter %v: %d buy, %d sell\n", f, len(buy), len(sell))
	printSide("Buy", buy)
	printSide("Sell", sell)
	return nil
}

func printSide(name string, orders []*order.Order) {
	for i, o := range orders {
		if i == *depth {
			break
		}
		source := ""
		if s := o.OrderSourceName(); s != nil {
			source = *s
		}
		fmt.Printf("  %s %v x %v (%v, %s)\n", name, o.Price(), o.Size(), o.Scope(), source)
	}
}

func parseFilter(name string) (model.OrderBookModelFilter, error) {
	for f := model.OrderBookModelFilterComposite; f <= model.OrderBookModelFilterAll; f++ {
		if f.String() == name {
			return f, nil
		}
	}
	return 0, fmt.Errorf("unknown filter %q", name)
}

func notEmpty(buy, sell []*order.Order) bool {
	return len(buy)+len(sell) > 0
}
