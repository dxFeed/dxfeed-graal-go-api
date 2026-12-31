// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
)

// turnOnSystemProperty sets a boolean system property for the test and turns it off after it.
func turnOnSystemProperty(t *testing.T, key string) {
	t.Helper()
	if err := SetSystemProperty(key, "true"); err != nil {
		t.Fatalf("SetSystemProperty(%s): %v", key, err)
	}
	t.Cleanup(func() {
		if err := SetSystemProperty(key, "false"); err != nil {
			t.Errorf("SetSystemProperty(%s): %v", key, err)
		}
	})
}

// subscribeQuotes subscribes to the quotes of a symbol and returns the collector of the received ones.
func subscribeQuotes(t *testing.T, endpoint *DXEndpoint, symbol osub.Symbol) *eventCollector {
	t.Helper()
	feed, err := endpoint.GetFeed()
	if err != nil {
		t.Fatal(err)
	}
	sub, err := feed.CreateSubscription(eventcodes.Quote)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sub.Close() })
	collector := &eventCollector{events: make(chan interface{}, 16)}
	if err := sub.AddListener(collector); err != nil {
		t.Fatal(err)
	}
	if err := sub.AddSymbol(symbol); err != nil {
		t.Fatal(err)
	}
	return collector
}

// publishQuote publishes a quote with an event time.
func publishQuote(t *testing.T, endpoint *DXEndpoint, symbol string, eventTime int64) {
	t.Helper()
	publisher, err := endpoint.GetPublisher()
	if err != nil {
		t.Fatal(err)
	}
	q := quote.NewQuote(symbol)
	q.SetEventTime(eventTime)
	q.SetBidPrice(1)
	if err := publisher.Publish([]interface{}{q}); err != nil {
		t.Fatal(err)
	}
}

// TestLocalHubSystemProperty checks that a LocalHub endpoint takes the default of a property from the system property
// and that a property of the builder wins: with dxendpoint.eventTime the received quote keeps its event time.
func TestLocalHubSystemProperty(t *testing.T) {
	const property, symbol, eventTime = "dxendpoint.eventTime", "HUB/PROPERTY", int64(1767348000000)
	receive := func(b *EndpointBuilder) int64 {
		endpoint := buildEndpoint(t, b.WithRole(LocalHub))
		collector := subscribeQuotes(t, endpoint, osub.String(symbol))
		publishQuote(t, endpoint, symbol, eventTime)
		select {
		case e := <-collector.events:
			return e.(*quote.Quote).EventTime()
		case <-time.After(10 * time.Second):
			t.Fatal("no quote received")
			return 0
		}
	}

	if got := receive(NewEndpointBuilder()); got != 0 {
		t.Errorf("event time %d without the property, want 0", got)
	}
	turnOnSystemProperty(t, property)
	if got := receive(NewEndpointBuilder()); got != eventTime {
		t.Errorf("event time %d with the system property, want %d", got, eventTime)
	}
	if got := receive(NewEndpointBuilder().WithProperty(property, "false")); got != 0 {
		t.Errorf("event time %d with the property of the builder off, want 0", got)
	}
}

// TestStreamEndpointsSystemProperty checks the same for StreamPublisher and StreamFeed: with dxfeed.wildcard.enable the
// publisher writes a tape and the feed reads its events with the wildcard symbol.
func TestStreamEndpointsSystemProperty(t *testing.T) {
	const property, symbol = "dxfeed.wildcard.enable", "STREAM/PROPERTY"
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tape := filepath.Join(t.TempDir(), "tape.txt")
	closeEndpoint := func(endpoint *DXEndpoint) {
		if err := endpoint.CloseAndAwaitTermination(ctx); err != nil {
			t.Fatal(err)
		}
	}
	write := func(b *EndpointBuilder) bool {
		endpoint := buildEndpoint(t, b.WithRole(StreamPublisher))
		if err := endpoint.Connect("tape:" + tape + "[format=text]"); err != nil {
			t.Fatal(err)
		}
		publishQuote(t, endpoint, symbol, 0)
		if err := endpoint.AwaitProcessed(ctx); err != nil {
			t.Fatal(err)
		}
		closeEndpoint(endpoint)
		data, err := os.ReadFile(tape)
		if err != nil && !os.IsNotExist(err) { // the tape is created with its first record
			t.Fatal(err)
		}
		return strings.Contains(string(data), symbol)
	}
	read := func(b *EndpointBuilder) int {
		endpoint := buildEndpoint(t, b.WithRole(StreamFeed))
		collector := subscribeQuotes(t, endpoint, osub.NewWildcardSymbol())
		if err := endpoint.Connect("file:" + tape + "[speed=max]"); err != nil {
			t.Fatal(err)
		}
		if err := endpoint.AwaitNotConnected(ctx); err != nil {
			t.Fatal(err)
		}
		closeEndpoint(endpoint)
		return len(collector.events)
	}

	if write(NewEndpointBuilder()) {
		t.Error("the tape has the quote without the property")
	}
	turnOnSystemProperty(t, property)
	if write(NewEndpointBuilder().WithProperty(property, "false")) {
		t.Error("the tape has the quote with the property of the builder off")
	}
	if !write(NewEndpointBuilder()) {
		t.Fatal("the tape has no quote with the system property")
	}
	if got := read(NewEndpointBuilder()); got != 1 {
		t.Errorf("%d quotes read with the system property, want 1", got)
	}
	if got := read(NewEndpointBuilder().WithProperty(property, "false")); got != 0 {
		t.Errorf("%d quotes read with the property of the builder off, want 0", got)
	}
}
