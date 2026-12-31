// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package model

import (
	"errors"
	"sync"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
)

// ErrEventModelClosed is returned by the methods of an IndexedEventModel or a TimeSeriesEventModel after its Close.
var ErrEventModelClosed = errors.New("model: the event model is closed")

// eventListModel is the common part of IndexedEventModel and TimeSeriesEventModel: a model of the SDK with a list of
// events of type E, run by a driver.
type eventListModel[E events.IndexedEvent] struct {
	modelDriver
	h *native.EventListModelHandle
}

// init creates the native model of the kind; onChange is called on the driver when the list changes, onCleanup when
// the model is released.
func (m *eventListModel[E]) init(kind native.EventListModelKind, onChange func(), onCleanup func()) error {
	var zero E
	if any(zero) == nil {
		return errors.New("model: the event type must be a concrete event type, such as *order.Order")
	}
	h, err := native.NewEventListModel(kind, zero.Type().NativeCode(), onChange)
	if err != nil {
		return err
	}
	m.h = h
	return m.start(ErrEventModelClosed, h.SetExecutor, h.Close, h.Free, onCleanup)
}

func (m *eventListModel[E]) getSymbol() (any, error) {
	var symbol any
	err := m.do(func() error {
		s, err := m.h.Symbol()
		if s != nil {
			symbol = s
		}
		return err
	})
	return symbol, err
}

func (m *eventListModel[E]) setSymbol(symbol any) error {
	return m.do(func() error { return m.h.SetSymbol(symbol) })
}

func (m *eventListModel[E]) getSizeLimit() (int32, error) {
	var limit int32
	err := m.do(func() (err error) {
		limit, err = m.h.SizeLimit()
		return err
	})
	return limit, err
}

func (m *eventListModel[E]) setSizeLimit(limit int32) error {
	if limit < 0 {
		return errors.New("model: the size limit is negative")
	}
	return m.do(func() error { return m.h.SetSizeLimit(limit) })
}

func (m *eventListModel[E]) getFromTime() (int64, error) {
	var fromTime int64
	err := m.do(func() (err error) {
		fromTime, err = m.h.FromTime()
		return err
	})
	return fromTime, err
}

func (m *eventListModel[E]) setFromTime(fromTime int64) error {
	return m.do(func() error { return m.h.SetFromTime(fromTime) })
}

func (m *eventListModel[E]) clear() error {
	return m.do(m.h.Clear)
}

func (m *eventListModel[E]) getEvents() ([]E, error) {
	var received []interface{}
	err := m.do(func() (err error) {
		received, err = m.h.Events()
		return err
	})
	if err != nil {
		return nil, err
	}
	return typedEvents[E](received), nil
}

func (m *eventListModel[E]) attach(feed *api.DXFeed) error {
	return m.withFeed(feed, m.h.Attach)
}

func (m *eventListModel[E]) detach(feed *api.DXFeed) error {
	return m.withFeed(feed, m.h.Detach)
}

// listenerSet is the listeners of a model; a listener is added once and matched by ==.
type listenerSet[L comparable] struct {
	mu   sync.Mutex
	list []L
}

func (s *listenerSet[L]) add(listener L) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range s.list {
		if l == listener {
			return
		}
	}
	s.list = append(s.list, listener)
}

func (s *listenerSet[L]) remove(listener L) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, l := range s.list {
		if l == listener {
			s.list = append(s.list[:i:i], s.list[i+1:]...)
			return
		}
	}
}

func (s *listenerSet[L]) snapshot() []L {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]L(nil), s.list...)
}

func (s *listenerSet[L]) drop() {
	s.mu.Lock()
	s.list = nil
	s.mu.Unlock()
}
