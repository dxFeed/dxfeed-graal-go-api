// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package model

import (
	"errors"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
)

// TimeSeriesEventModelListener is notified when the list of events of a TimeSeriesEventModel changes: it reads the events
// with GetEvents of the model, which may already show later changes.
type TimeSeriesEventModelListener[E events.TimeSeriesEvent] interface {
	ModelChanged(model *TimeSeriesEventModel[E])
}

// TimeSeriesEventModel is the list of the time series events of type E of a symbol from a time, as the Java
// TimeSeriesEventModel keeps it: the model subscribes to the symbol from the time on the feeds it is attached to and
// keeps the events of the complete transactions, ordered by time, without the removed ones. With a size limit the
// first events of the list are dropped.
//
// E is a concrete event type, such as *candle.Candle. The symbol may be anything a subscription takes, such as a
// string. As in Java, the model keeps only the events whose event symbol equals its symbol, so the symbol of candles is
// a *candle.CandleSymbol: with a string symbol the model gets no candles.
//
// The methods may be called from any goroutine and from a listener, as those of an OrderBookModel: each model has a
// goroutine of its own that runs its work and calls its listeners, so the listener calls never overlap, and a listener
// must not block. Each model takes a goroutine, an event queue of the SDK and an operating system thread until Close.
//
// GetEvents returns a snapshot. Close the model when it is no longer needed. After Close the methods return
// ErrEventModelClosed, after api.Shutdown they return api.ErrShutdown or ErrEventModelClosed.
type TimeSeriesEventModel[E events.TimeSeriesEvent] struct {
	eventListModel[E]
	listeners listenerSet[TimeSeriesEventModelListener[E]]
}

// NewTimeSeriesEventModel creates a model of the events of type E with no symbol, no size limit and the from time
// math.MaxInt64 (not subscribed), not attached to a feed. After api.Shutdown it returns api.ErrShutdown.
func NewTimeSeriesEventModel[E events.TimeSeriesEvent]() (*TimeSeriesEventModel[E], error) {
	m := &TimeSeriesEventModel[E]{}
	if err := m.init(native.TimeSeriesEventListModel, m.modelChanged, m.listeners.drop); err != nil {
		return nil, err
	}
	return m, nil
}

// modelChanged is the native listener; the SDK calls it on the driver.
func (m *TimeSeriesEventModel[E]) modelChanged() {
	for _, l := range m.listeners.snapshot() {
		if m.closed.Load() {
			return
		}
		l.ModelChanged(m)
	}
}

// GetSymbol returns the symbol of the model, or nil when it has none. A string or candle symbol comes back as
// osub.String, a subscription symbol as its type of the osub package.
func (m *TimeSeriesEventModel[E]) GetSymbol() (any, error) {
	return m.getSymbol()
}

// SetSymbol sets the symbol of the model; nil leaves the model without a symbol and empties the list. The symbol of
// candles is a *candle.CandleSymbol, such as candle.NewCandleSymbol("AAPL{=1d}").
func (m *TimeSeriesEventModel[E]) SetSymbol(symbol any) error {
	return m.setSymbol(symbol)
}

// GetSizeLimit returns the size limit of the list; math.MaxInt32, the default, means no limit.
func (m *TimeSeriesEventModel[E]) GetSizeLimit() (int32, error) {
	return m.getSizeLimit()
}

// SetSizeLimit sets the size limit of the list: when the list grows beyond it, its first events are dropped. A
// lower limit trims the list at once, without a call of the listeners. A negative limit is an error.
func (m *TimeSeriesEventModel[E]) SetSizeLimit(sizeLimit int32) error {
	return m.setSizeLimit(sizeLimit)
}

// GetFromTime returns the time in milliseconds since the epoch from which the model subscribes; math.MaxInt64, the
// default, means not subscribed.
func (m *TimeSeriesEventModel[E]) GetFromTime() (int64, error) {
	return m.getFromTime()
}

// SetFromTime sets the time in milliseconds since the epoch from which the model subscribes; the events before it
// leave the list.
func (m *TimeSeriesEventModel[E]) SetFromTime(fromTime int64) error {
	return m.setFromTime(fromTime)
}

// Clear removes the symbol and the events of the model.
func (m *TimeSeriesEventModel[E]) Clear() error {
	return m.clear()
}

// GetEvents returns a snapshot of the list of events; it is never nil without an error.
func (m *TimeSeriesEventModel[E]) GetEvents() ([]E, error) {
	return m.getEvents()
}

// Attach attaches the model to the feed: the model subscribes to the events of its symbol on the feed.
func (m *TimeSeriesEventModel[E]) Attach(feed *api.DXFeed) error {
	return m.attach(feed)
}

// Detach detaches the model from the feed.
func (m *TimeSeriesEventModel[E]) Detach(feed *api.DXFeed) error {
	return m.detach(feed)
}

// AddListener adds a listener; adding a listener that is already added does nothing.
func (m *TimeSeriesEventModel[E]) AddListener(listener TimeSeriesEventModelListener[E]) error {
	if listener == nil {
		return errors.New("model: the listener is nil")
	}
	if m.closed.Load() {
		return ErrEventModelClosed
	}
	m.listeners.add(listener)
	return nil
}

// RemoveListener removes a listener: the same value that AddListener got. Removing a listener that is not added does
// nothing. A listener call in progress on another goroutine is not waited for.
func (m *TimeSeriesEventModel[E]) RemoveListener(listener TimeSeriesEventModelListener[E]) error {
	if m.closed.Load() {
		return ErrEventModelClosed
	}
	m.listeners.remove(listener)
	return nil
}

// Close detaches the model from all feeds for good and releases it. It waits for a listener call in progress, unless
// it runs in the listener itself, so no listener is called after it returns; do not call it holding a lock that a
// listener takes. A repeated call returns nil.
func (m *TimeSeriesEventModel[E]) Close() error {
	return m.close()
}
