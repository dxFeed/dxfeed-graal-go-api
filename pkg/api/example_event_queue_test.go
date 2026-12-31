// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
)

// An event queue receives the events of a subscription on the goroutine that polls it, without listeners. The queue
// is created before the symbols are added, and closed before the endpoint.
func ExampleEventQueue() {
	endpoint, feed, publisher := localHub()
	defer func() { _ = endpoint.CloseAndAwaitTermination(context.Background()) }()

	subscription, err := feed.CreateSubscription(eventcodes.Quote)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = subscription.Close() }()
	queue, err := api.NewEventQueue(subscription)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = queue.Close() }()
	if err := subscription.AddSymbol(osub.String("AAPL")); err != nil {
		log.Fatal(err)
	}

	q := quote.NewQuote("AAPL")
	q.SetBidPrice(189.5)
	q.SetAskPrice(189.75)
	if err := publisher.Publish([]interface{}{q}); err != nil {
		log.Fatal(err)
	}

	// Poll until the event arrives: a poll returns no events when its timeout passes first.
	for {
		events, err := queue.Poll(100*time.Millisecond, 0)
		if errors.Is(err, api.ErrEventQueueClosed) {
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		if len(events) > 0 {
			received := events[0].(*quote.Quote)
			fmt.Println(*received.EventSymbol(), received.BidPrice(), received.AskPrice())
			return
		}
	}
	// Output:
	// AAPL 189.5 189.75
}
