// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"errors"
	"reflect"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
)

// DXFeed is the feed of an endpoint; get it with DXEndpoint.GetFeed.
type DXFeed struct {
	feed *native.DXFeedHandle
}

// CreateSubscription creates a subscription to events of the given types. Add symbols and a listener to it, and close
// it when it is no longer needed.
func (f *DXFeed) CreateSubscription(eventType ...eventcodes.EventCode) (*DXFeedSubscription, error) {
	sub, err := f.feed.CreateSubscription(nativeCodes(eventType)...)
	if err != nil {
		return nil, err
	}
	return newDXFeedSubscription(sub), nil
}

// GetLastEvent returns the last event for the type and symbol of the given lasting event, such as a *quote.Quote with
// its event symbol set. When the last event is not available (there is no subscription to the type and symbol, or the
// event has not arrived yet), the result is a copy of the given event. The call reads the local cache of the feed and
// makes no remote calls; the cache has the event only while an attached subscription is subscribed to it.
func (f *DXFeed) GetLastEvent(event interface{}) (interface{}, error) {
	return f.feed.GetLastEvent(event)
}

// GetLastEvents is the bulk version of GetLastEvent: it returns the last event for every given event, in the same
// order.
func (f *DXFeed) GetLastEvents(events []interface{}) ([]interface{}, error) {
	return f.feed.GetLastEvents(events)
}

// GetLastEventIfSubscribed returns the last event of the lasting type for the symbol, or nil if there is no
// subscription to them or the event has not arrived yet. It reads the local cache of the feed.
func (f *DXFeed) GetLastEventIfSubscribed(eventType eventcodes.EventCode, symbol osub.Symbol) (interface{}, error) {
	return f.feed.GetLastEventIfSubscribed(eventType.NativeCode(), symbol)
}

// GetIndexedEventsIfSubscribed returns the indexed events of the type for the symbol and source, ordered by index, if
// there is a subscription to them. The list is empty if there is no subscription or the events have not arrived yet;
// it is not a consistent snapshot. It reads the local cache of the feed.
func (f *DXFeed) GetIndexedEventsIfSubscribed(eventType eventcodes.EventCode, symbol osub.Symbol,
	source events.IndexedEventSourceInterface) ([]interface{}, error) {
	if !hasSource(source) {
		return nil, errNoSource
	}
	return f.feed.GetIndexedEventsIfSubscribed(eventType.NativeCode(), symbol, *source.Name())
}

// GetTimeSeriesIfSubscribed returns the time series events of the type for the symbol from fromTime to toTime
// (inclusive, in milliseconds since the epoch; math.MaxInt64 is no upper limit), ordered by time, if there is a
// subscription to them. The list is empty if there is no subscription or the events have not arrived yet; it is not a
// consistent snapshot. The symbol must not be an *osub.TimeSeriesSubscriptionSymbol. It reads the local cache of the
// feed.
func (f *DXFeed) GetTimeSeriesIfSubscribed(eventType eventcodes.EventCode, symbol osub.Symbol, fromTime,
	toTime int64) ([]interface{}, error) {
	return f.feed.GetTimeSeriesIfSubscribed(eventType.NativeCode(), symbol, fromTime, toTime)
}

// errNoSource is returned for a request of indexed events without a source.
var errNoSource = errors.New("dxfeed: no indexed event source")

// hasSource reports whether the indexed event source is set and has a name.
func hasSource(source events.IndexedEventSourceInterface) bool {
	return source != nil && !isNilPointer(source) && source.Name() != nil
}

// isNilPointer reports whether the interface holds a nil pointer, such as a nil *order.Source.
func isNilPointer(value interface{}) bool {
	v := reflect.ValueOf(value)
	return v.Kind() == reflect.Ptr && v.IsNil()
}
