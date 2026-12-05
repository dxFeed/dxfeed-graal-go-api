// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package model

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/internal/apibridge"
	"github.com/dxfeed/dxfeed-graal-go-api/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/events/order"
)

// ErrOrderBookModelClosed is returned by the methods of an OrderBookModel after its Close.
var ErrOrderBookModelClosed = errors.New("model: the order book model is closed")

// OrderBookModelFilter chooses the scopes of the orders that an OrderBookModel shows. The names and values are those of
// the Java OrderBookModelFilter.
type OrderBookModelFilter int32

const (
	// OrderBookModelFilterComposite shows only the composite orders: the best bid and offer of the market.
	OrderBookModelFilterComposite OrderBookModelFilter = iota
	// OrderBookModelFilterRegional shows only the regional orders: the best bid and offer of each exchange.
	OrderBookModelFilterRegional
	// OrderBookModelFilterAggregate shows only the aggregate orders: price levels or the best orders of market makers.
	OrderBookModelFilterAggregate
	// OrderBookModelFilterOrder shows only the individual orders.
	OrderBookModelFilterOrder
	// OrderBookModelFilterCompositeRegional shows the composite and the regional orders.
	OrderBookModelFilterCompositeRegional
	// OrderBookModelFilterCompositeRegionalAggregate shows all orders but the individual ones.
	OrderBookModelFilterCompositeRegionalAggregate
	// OrderBookModelFilterAll shows the orders of all scopes; it is the default.
	OrderBookModelFilterAll
)

var orderBookModelFilterNames = [...]string{
	"COMPOSITE", "REGIONAL", "AGGREGATE", "ORDER", "COMPOSITE_REGIONAL", "COMPOSITE_REGIONAL_AGGREGATE", "ALL",
}

// String returns the Java name of the filter, such as "COMPOSITE_REGIONAL".
func (f OrderBookModelFilter) String() string {
	if f >= 0 && int(f) < len(orderBookModelFilterNames) {
		return orderBookModelFilterNames[f]
	}
	return fmt.Sprintf("OrderBookModelFilter(%d)", int32(f))
}

// OrderBookModelListener is notified when the order book of an OrderBookModel changes: it reads the orders with
// GetBuyOrders and GetSellOrders of the model.
type OrderBookModelListener interface {
	ModelChanged(model *OrderBookModel)
}

// OrderBookModel is the order book of a symbol as the Java OrderBookModel builds it: the composite, regional, aggregate
// and individual orders of the symbol, chosen by a filter, with the sizes of all orders but the individual ones
// multiplied by the lot size. Where an order of a more detailed scope exists, it hides the less detailed one. The buy
// orders are sorted from the highest price, the sell orders from the lowest.
//
// The methods may be called from any goroutine and from a listener. Each model has a goroutine of its own that runs
// the work of the model and calls its listeners; a method called from another goroutine passes its work to that
// goroutine and waits for it. So the listener calls of a model never overlap, and a listener must not block: while it
// runs, the model neither changes nor answers the other goroutines. Each model takes a goroutine, an event queue of the
// SDK and an operating system thread until Close.
//
// The getters return snapshots: a later change of the book does not change them. Close the model when it is no longer
// needed. After Close the methods return ErrOrderBookModelClosed, after api.Shutdown they return api.ErrShutdown or
// ErrOrderBookModelClosed; unlike the Java model, a closed model does not keep its orders.
type OrderBookModel struct {
	h        *native.OrderBookModelHandle
	queue    *api.SharedEventQueue
	executor *api.EventQueueExecutor

	driver atomic.Int64  // the goroutine id of the driver
	done   chan struct{} // closed when the driver exits
	closed atomic.Bool

	opsMu   sync.Mutex
	ops     []orderBookOp
	stopped bool // the driver takes no more operations; guarded by opsMu

	listenersMu sync.Mutex
	listeners   []OrderBookModelListener

	handleMu    sync.RWMutex // Attach and Detach hold it for reading, freeing the handle for writing
	cleanupOnce sync.Once
	cleanupErr  error
}

type orderBookOp struct {
	f    func() error
	done chan error
}

// NewOrderBookModel creates a model with the filter ALL, the lot size 1 and no symbol, not attached to a feed. After
// api.Shutdown it returns api.ErrShutdown.
func NewOrderBookModel() (*OrderBookModel, error) {
	m := &OrderBookModel{done: make(chan struct{})}
	h, err := native.NewOrderBookModel(m.modelChanged)
	if err != nil {
		return nil, err
	}
	m.h = h
	fail := func(err error) (*OrderBookModel, error) {
		var errs []error
		errs = append(errs, err, h.Free())
		if m.executor != nil {
			errs = append(errs, m.executor.Close())
		}
		if m.queue != nil {
			errs = append(errs, m.queue.Close())
		}
		return nil, errors.Join(errs...)
	}
	if m.queue, err = api.NewSharedEventQueue(); err != nil {
		return fail(err)
	}
	if m.executor, err = m.queue.Executor(); err != nil {
		return fail(err)
	}
	if err = h.SetExecutor(apibridge.ExecutorHandle(m.executor)); err != nil {
		return fail(err)
	}
	started := make(chan struct{})
	go m.drive(started)
	<-started
	return m, nil
}

// drive runs the work of the model and the operations of the other goroutines until the queue is closed.
func (m *OrderBookModel) drive(started chan<- struct{}) {
	m.driver.Store(goroutineID())
	close(started)
	defer close(m.done)
	for {
		// A poll ends when the work of the model has run, on WakeUp and on Close; other errors leave the queue open.
		_, err := m.queue.Poll(-1, 0)
		m.runOps()
		if errors.Is(err, api.ErrEventQueueClosed) {
			break
		}
		if err != nil {
			// Do not spin on an error that repeats.
			time.Sleep(10 * time.Millisecond)
		}
	}
	m.opsMu.Lock()
	m.stopped = true
	ops := m.ops
	m.ops = nil
	m.opsMu.Unlock()
	for _, op := range ops {
		op.done <- m.stoppedErr()
	}
	if m.closed.Load() {
		m.cleanup()
	}
}

func (m *OrderBookModel) runOps() {
	m.opsMu.Lock()
	ops := m.ops
	m.ops = nil
	m.opsMu.Unlock()
	for _, op := range ops {
		op.done <- op.f()
	}
}

// stoppedErr is the error of an operation that the driver no longer runs.
func (m *OrderBookModel) stoppedErr() error {
	if !m.closed.Load() && native.IsShutdown() {
		return api.ErrShutdown
	}
	return ErrOrderBookModelClosed
}

// do runs f on the driver: at once on the driver itself, else by passing it there and waiting for it.
func (m *OrderBookModel) do(f func() error) error {
	if m.closed.Load() {
		return ErrOrderBookModelClosed
	}
	if goroutineID() == m.driver.Load() {
		return f()
	}
	op := orderBookOp{f: f, done: make(chan error, 1)}
	m.opsMu.Lock()
	if m.stopped {
		m.opsMu.Unlock()
		return m.stoppedErr()
	}
	m.ops = append(m.ops, op)
	m.opsMu.Unlock()
	if err := m.queue.WakeUp(); err != nil && m.withdraw(op) {
		return err
	}
	return <-op.done
}

// withdraw removes an operation that the driver has not taken yet; it reports whether it did.
func (m *OrderBookModel) withdraw(op orderBookOp) bool {
	m.opsMu.Lock()
	defer m.opsMu.Unlock()
	for i, o := range m.ops {
		if o.done == op.done {
			m.ops = append(m.ops[:i:i], m.ops[i+1:]...)
			return true
		}
	}
	return false
}

// modelChanged is the native listener; the SDK calls it on the driver.
func (m *OrderBookModel) modelChanged() {
	if m.closed.Load() {
		return
	}
	m.listenersMu.Lock()
	listeners := append([]OrderBookModelListener(nil), m.listeners...)
	m.listenersMu.Unlock()
	for _, l := range listeners {
		if m.closed.Load() {
			return
		}
		l.ModelChanged(m)
	}
}

// GetFilter returns the filter of the model.
func (m *OrderBookModel) GetFilter() (OrderBookModelFilter, error) {
	var filter int32
	err := m.do(func() (err error) {
		filter, err = m.h.Filter()
		return err
	})
	return OrderBookModelFilter(filter), err
}

// SetFilter sets the filter of the model; the listeners are called if the book changes.
func (m *OrderBookModel) SetFilter(filter OrderBookModelFilter) error {
	if filter < OrderBookModelFilterComposite || filter > OrderBookModelFilterAll {
		return fmt.Errorf("model: unknown order book model filter %d", int32(filter))
	}
	return m.do(func() error { return m.h.SetFilter(int32(filter)) })
}

// GetSymbol returns the symbol of the model, or "" when it has none.
func (m *OrderBookModel) GetSymbol() (string, error) {
	var symbol string
	err := m.do(func() (err error) {
		symbol, err = m.h.Symbol()
		return err
	})
	return symbol, err
}

// SetSymbol sets the symbol of the model; "" leaves the model without a symbol and empties the book.
func (m *OrderBookModel) SetSymbol(symbol string) error {
	return m.do(func() error { return m.h.SetSymbol(symbol) })
}

// GetLotSize returns the lot size of the model.
func (m *OrderBookModel) GetLotSize() (int32, error) {
	var lotSize int32
	err := m.do(func() (err error) {
		lotSize, err = m.h.LotSize()
		return err
	})
	return lotSize, err
}

// SetLotSize sets the lot size of the model: the sizes of all orders but the individual ones are multiplied by it. A
// lot size below 1 is an error.
func (m *OrderBookModel) SetLotSize(lotSize int32) error {
	return m.do(func() error { return m.h.SetLotSize(lotSize) })
}

// Clear removes the symbol and the orders of the model.
func (m *OrderBookModel) Clear() error {
	return m.do(m.h.Clear)
}

// GetBuyOrders returns a snapshot of the buy orders, from the highest price; it is never nil without an error.
func (m *OrderBookModel) GetBuyOrders() ([]*order.Order, error) {
	return m.orders(m.h.BuyOrders)
}

// GetSellOrders returns a snapshot of the sell orders, from the lowest price; it is never nil without an error.
func (m *OrderBookModel) GetSellOrders() ([]*order.Order, error) {
	return m.orders(m.h.SellOrders)
}

func (m *OrderBookModel) orders(get func() ([]interface{}, error)) ([]*order.Order, error) {
	var events []interface{}
	err := m.do(func() (err error) {
		events, err = get()
		return err
	})
	if err != nil {
		return nil, err
	}
	orders := make([]*order.Order, 0, len(events))
	for _, e := range events {
		if o, ok := e.(*order.Order); ok {
			orders = append(orders, o)
		}
	}
	return orders, nil
}

// Attach attaches the model to the feed: the model subscribes to the orders of its symbol on the feed.
func (m *OrderBookModel) Attach(feed *api.DXFeed) error {
	return m.withFeed(feed, m.h.Attach)
}

// Detach detaches the model from the feed.
func (m *OrderBookModel) Detach(feed *api.DXFeed) error {
	return m.withFeed(feed, m.h.Detach)
}

func (m *OrderBookModel) withFeed(feed *api.DXFeed, f func(*native.DXFeedHandle) error) error {
	h := apibridge.FeedHandle(feed)
	if h == nil {
		return errors.New("model: the feed is nil")
	}
	m.handleMu.RLock()
	defer m.handleMu.RUnlock()
	if m.closed.Load() {
		return ErrOrderBookModelClosed
	}
	return f(h)
}

// AddListener adds a listener; adding a listener that is already added does nothing.
func (m *OrderBookModel) AddListener(listener OrderBookModelListener) error {
	if listener == nil {
		return errors.New("model: the listener is nil")
	}
	if m.closed.Load() {
		return ErrOrderBookModelClosed
	}
	m.listenersMu.Lock()
	defer m.listenersMu.Unlock()
	for _, l := range m.listeners {
		if l == listener {
			return nil
		}
	}
	m.listeners = append(m.listeners, listener)
	return nil
}

// RemoveListener removes a listener: the same value that AddListener got. Removing a listener that is not added does
// nothing. A listener call in progress on another goroutine is not waited for.
func (m *OrderBookModel) RemoveListener(listener OrderBookModelListener) error {
	if m.closed.Load() {
		return ErrOrderBookModelClosed
	}
	m.listenersMu.Lock()
	defer m.listenersMu.Unlock()
	for i, l := range m.listeners {
		if l == listener {
			m.listeners = append(m.listeners[:i:i], m.listeners[i+1:]...)
			break
		}
	}
	return nil
}

// Close detaches the model from all feeds for good and releases it. It waits for a listener call in progress, unless
// it runs in the listener itself, so no listener is called after it returns; do not call it holding a lock that a
// listener takes. A repeated call returns nil.
func (m *OrderBookModel) Close() error {
	onDriver := goroutineID() == m.driver.Load()
	if !m.closed.CompareAndSwap(false, true) {
		if !onDriver {
			// Another Close is in progress: wait for it, so no listener is called after this one returns either.
			<-m.done
			m.cleanup()
		}
		return nil
	}
	// The read lock keeps the handle from being freed by the driver, which exits on its own after api.Shutdown.
	m.handleMu.RLock()
	err := m.h.Close()
	m.handleMu.RUnlock()
	err = errors.Join(err, m.queue.Close())
	if onDriver {
		// In a listener: the driver releases the model once the listener returns.
		return err
	}
	<-m.done
	m.cleanup()
	return errors.Join(err, m.cleanupErr)
}

// cleanup releases the native model and the executor once the driver has exited.
func (m *OrderBookModel) cleanup() {
	m.cleanupOnce.Do(func() {
		m.handleMu.Lock()
		defer m.handleMu.Unlock()
		m.listenersMu.Lock()
		m.listeners = nil
		m.listenersMu.Unlock()
		m.cleanupErr = errors.Join(m.h.Free(), m.executor.Close())
	})
}
