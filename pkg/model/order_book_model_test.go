// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package model_test

import (
	"errors"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/order"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/side"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

// The scenarios follow the Rust API tests of OrderBookModel, whose expected lists come from the Java model: the orders
// are published through a local hub, and the model builds the book on its own goroutine.

const (
	bookSymbol = "BOOK"
	bookWait   = 10 * time.Second
)

func bookOrder(t *testing.T, source *order.Source, scope order.Scope, s side.Side, index int64, price, size float64) *order.Order {
	t.Helper()
	o := order.NewOrder(bookSymbol)
	if err := o.SetIndex(index); err != nil {
		t.Fatalf("SetIndex: %v", err)
	}
	o.SetOrderSource(source)
	o.SetScope(scope)
	o.SetSide(s)
	o.SetPrice(price)
	o.SetSize(size)
	return o
}

// bookOrders are the orders of the Rust test: individual NTV orders on both sides and a composite buy order.
func bookOrders(t *testing.T) []*order.Order {
	return []*order.Order{
		bookOrder(t, order.NtvL3(), order.ScopeOrder, side.Buy, 1, 100, 10),
		bookOrder(t, order.NtvL3(), order.ScopeOrder, side.Buy, 2, 101, 5),
		bookOrder(t, order.NtvL3(), order.ScopeOrder, side.Sell, 3, 102, 7),
		bookOrder(t, order.Default(), order.ScopeComposite, side.Buy, 4, 99, 2),
	}
}

// countingListener counts the calls and runs an optional action in each.
type countingListener struct {
	calls  atomic.Int32
	action func(m *model.OrderBookModel)
}

func (l *countingListener) ModelChanged(m *model.OrderBookModel) {
	l.calls.Add(1)
	if l.action != nil {
		l.action(m)
	}
}

func newBookModel(t *testing.T) *model.OrderBookModel {
	t.Helper()
	m, err := model.NewOrderBookModel()
	if err != nil {
		t.Fatalf("NewOrderBookModel: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

// attachBook attaches the model with the symbol to the fixture's feed.
func attachBook(t *testing.T, f *orderFixture, m *model.OrderBookModel) {
	t.Helper()
	if err := m.SetSymbol(bookSymbol); err != nil {
		t.Fatalf("SetSymbol: %v", err)
	}
	if err := m.Attach(f.feed); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	f.process()
}

// publishUntil publishes the orders until check holds: orders published before the subscription reaches the hub are
// lost, and the model builds the book on its own goroutine.
func publishUntil(t *testing.T, f *orderFixture, orders []*order.Order, check func() bool) {
	t.Helper()
	for deadline := time.Now().Add(bookWait); ; {
		f.publish(orders...)
		if check() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the book did not reach the expected state")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// drain processes the published orders and waits until the model has run the work they posted.
func drain(t *testing.T, f *orderFixture, m *model.OrderBookModel) {
	t.Helper()
	f.process()
	if _, err := m.GetFilter(); err != nil {
		t.Fatalf("GetFilter: %v", err)
	}
}

// eventually waits until check holds.
func eventually(t *testing.T, what string, check func() bool) {
	t.Helper()
	for deadline := time.Now().Add(bookWait); !check(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

func orderList(t *testing.T, get func() ([]*order.Order, error)) (prices, sizes []float64) {
	t.Helper()
	orders, err := get()
	if err != nil {
		t.Fatalf("get orders: %v", err)
	}
	prices, sizes = []float64{}, []float64{}
	for _, o := range orders {
		prices = append(prices, o.Price())
		sizes = append(sizes, o.Size())
	}
	return prices, sizes
}

func hasPrices(t *testing.T, get func() ([]*order.Order, error), want ...float64) func() bool {
	return func() bool {
		prices, _ := orderList(t, get)
		return reflect.DeepEqual(prices, append([]float64{}, want...))
	}
}

func TestOrderBookModelDefaults(t *testing.T) {
	m := newBookModel(t)
	if filter, err := m.GetFilter(); err != nil || filter != model.OrderBookModelFilterAll {
		t.Errorf("GetFilter = %v, %v; want ALL", filter, err)
	}
	if lotSize, err := m.GetLotSize(); err != nil || lotSize != 1 {
		t.Errorf("GetLotSize = %d, %v; want 1", lotSize, err)
	}
	if symbol, err := m.GetSymbol(); err != nil || symbol != "" {
		t.Errorf("GetSymbol = %q, %v; want empty", symbol, err)
	}
	if orders, err := m.GetBuyOrders(); err != nil || orders == nil || len(orders) != 0 {
		t.Errorf("GetBuyOrders = %v, %v; want empty", orders, err)
	}
}

func TestOrderBookModelSortsFiltersAndScales(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	listener := &countingListener{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachBook(t, f, m)
	if symbol, err := m.GetSymbol(); err != nil || symbol != bookSymbol {
		t.Errorf("GetSymbol = %q, %v", symbol, err)
	}
	publishUntil(t, f, bookOrders(t), hasPrices(t, m.GetBuyOrders, 101, 100))
	if prices, _ := orderList(t, m.GetSellOrders); !reflect.DeepEqual(prices, []float64{102}) {
		t.Errorf("sell prices = %v, want [102]", prices)
	}
	eventually(t, "a listener call", func() bool { return listener.calls.Load() > 0 })

	// The lot size multiplies the sizes of all orders but the individual ones.
	if err := m.SetLotSize(100); err != nil {
		t.Fatalf("SetLotSize: %v", err)
	}
	if lotSize, err := m.GetLotSize(); err != nil || lotSize != 100 {
		t.Errorf("GetLotSize = %d, %v; want 100", lotSize, err)
	}
	if _, sizes := orderList(t, m.GetBuyOrders); !reflect.DeepEqual(sizes, []float64{5, 10}) {
		t.Errorf("buy sizes = %v, want [5 10]", sizes)
	}
	if err := m.SetLotSize(0); err == nil {
		t.Error("SetLotSize(0) succeeded")
	}

	// Without a symbol, and after Clear, the book is empty.
	if err := m.SetSymbol(""); err != nil {
		t.Fatalf("SetSymbol: %v", err)
	}
	if symbol, err := m.GetSymbol(); err != nil || symbol != "" {
		t.Errorf("GetSymbol = %q, %v; want empty", symbol, err)
	}
	eventually(t, "an empty book", hasPrices(t, m.GetBuyOrders))
	if err := m.SetSymbol(bookSymbol); err != nil {
		t.Fatalf("SetSymbol: %v", err)
	}
	f.process()
	publishUntil(t, f, bookOrders(t), hasPrices(t, m.GetBuyOrders, 101, 100))
	if err := m.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	eventually(t, "a cleared book", func() bool {
		buy, _ := orderList(t, m.GetBuyOrders)
		sell, _ := orderList(t, m.GetSellOrders)
		return len(buy) == 0 && len(sell) == 0
	})
	if symbol, err := m.GetSymbol(); err != nil || symbol != "" {
		t.Errorf("GetSymbol after Clear = %q, %v; want empty", symbol, err)
	}
}

func TestOrderBookModelCompositeFilterScaledByLotSize(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	if err := m.SetFilter(model.OrderBookModelFilterComposite); err != nil {
		t.Fatalf("SetFilter: %v", err)
	}
	attachBook(t, f, m)
	orders := []*order.Order{
		bookOrder(t, order.Default(), order.ScopeComposite, side.Buy, 4, 99, 2),
		bookOrder(t, order.NtvL3(), order.ScopeOrder, side.Buy, 1, 100, 10),
	}
	publishUntil(t, f, orders, hasPrices(t, m.GetBuyOrders, 99))
	if err := m.SetLotSize(100); err != nil {
		t.Fatalf("SetLotSize: %v", err)
	}
	if _, sizes := orderList(t, m.GetBuyOrders); !reflect.DeepEqual(sizes, []float64{200}) {
		t.Errorf("composite sizes = %v, want [200]", sizes)
	}
	// With all scopes the individual order hides the composite one.
	if err := m.SetFilter(model.OrderBookModelFilterAll); err != nil {
		t.Fatalf("SetFilter: %v", err)
	}
	prices, sizes := orderList(t, m.GetBuyOrders)
	if !reflect.DeepEqual(prices, []float64{100}) || !reflect.DeepEqual(sizes, []float64{10}) {
		t.Errorf("ALL = %v/%v, want [100]/[10]", prices, sizes)
	}
	if err := m.SetFilter(model.OrderBookModelFilter(7)); err == nil {
		t.Error("SetFilter(7) succeeded")
	}
}

func TestOrderBookModelChangeInListener(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	// The change in the listener calls it again synchronously, so the flag is not a sync.Once: its Do is not reentrant.
	var changed atomic.Bool
	listener := &countingListener{}
	listener.action = func(m *model.OrderBookModel) {
		if changed.CompareAndSwap(false, true) {
			if err := m.SetLotSize(3); err != nil {
				t.Errorf("SetLotSize in the listener: %v", err)
			}
		}
	}
	if err := m.SetFilter(model.OrderBookModelFilterComposite); err != nil {
		t.Fatalf("SetFilter: %v", err)
	}
	attachBook(t, f, m)
	orders := []*order.Order{bookOrder(t, order.Default(), order.ScopeComposite, side.Buy, 4, 99, 2)}
	publishUntil(t, f, orders, hasPrices(t, m.GetBuyOrders, 99))
	drain(t, f, m)
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	if err := m.SetLotSize(2); err != nil {
		t.Fatalf("SetLotSize: %v", err)
	}
	if calls := listener.calls.Load(); calls != 2 {
		t.Errorf("listener calls = %d, want 2", calls)
	}
	if _, sizes := orderList(t, m.GetBuyOrders); !reflect.DeepEqual(sizes, []float64{6}) {
		t.Errorf("sizes = %v, want [6]", sizes)
	}
}

func TestOrderBookModelConcurrentCalls(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	listener := &countingListener{action: func(m *model.OrderBookModel) {
		if _, err := m.GetBuyOrders(); err != nil {
			t.Errorf("GetBuyOrders in the listener: %v", err)
		}
	}}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachBook(t, f, m)
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for lot := int32(1); ; lot++ {
				select {
				case <-stop:
					return
				default:
				}
				var err error
				switch i {
				case 0:
					err = m.SetLotSize(lot%5 + 1)
				case 1:
					_, err = m.GetSellOrders()
				case 2:
					err = m.SetFilter(model.OrderBookModelFilter(lot % 7))
				default:
					_, err = m.GetFilter()
				}
				if err != nil {
					t.Errorf("goroutine %d: %v", i, err)
					return
				}
			}
		}(i)
	}
	for i := 0; i < 20; i++ {
		f.publish(bookOrders(t)...)
		time.Sleep(10 * time.Millisecond)
	}
	close(stop)
	wg.Wait()
	if err := m.SetFilter(model.OrderBookModelFilterAll); err != nil {
		t.Fatalf("SetFilter: %v", err)
	}
	publishUntil(t, f, bookOrders(t), hasPrices(t, m.GetBuyOrders, 101, 100))
}

func TestOrderBookModelRemoveListenerAndDetach(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	listener := &countingListener{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener again: %v", err)
	}
	if err := m.SetFilter(model.OrderBookModelFilterComposite); err != nil {
		t.Fatalf("SetFilter: %v", err)
	}
	if calls := listener.calls.Load(); calls != 0 {
		t.Errorf("listener calls on an empty book = %d", calls)
	}
	attachBook(t, f, m)
	publishUntil(t, f, bookOrders(t), hasPrices(t, m.GetBuyOrders, 99))
	if err := m.SetLotSize(2); err != nil {
		t.Fatalf("SetLotSize: %v", err)
	}
	drain(t, f, m)
	before := listener.calls.Load()
	if before == 0 {
		t.Fatal("the listener was not called")
	}
	if err := m.RemoveListener(&countingListener{}); err != nil {
		t.Errorf("RemoveListener of an unknown listener: %v", err)
	}
	if err := m.RemoveListener(listener); err != nil {
		t.Fatalf("RemoveListener: %v", err)
	}
	if err := m.SetLotSize(3); err != nil {
		t.Fatalf("SetLotSize: %v", err)
	}
	if calls := listener.calls.Load(); calls != before {
		t.Errorf("listener calls after RemoveListener = %d, want %d", calls, before)
	}

	// A detached model gets no updates; attached again, it gets them.
	if err := m.Detach(f.feed); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	f.process()
	moved := []*order.Order{bookOrder(t, order.Default(), order.ScopeComposite, side.Buy, 4, 98, 2)}
	f.publish(moved...)
	time.Sleep(200 * time.Millisecond)
	if prices, _ := orderList(t, m.GetBuyOrders); reflect.DeepEqual(prices, []float64{98}) {
		t.Error("a detached model got an update")
	}
	if err := m.Attach(f.feed); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	f.process()
	publishUntil(t, f, moved, hasPrices(t, m.GetBuyOrders, 98))
	if err := m.Attach(nil); err == nil {
		t.Error("Attach(nil) succeeded")
	}
}

func TestOrderBookModelClose(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	listener := &countingListener{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachBook(t, f, m)
	publishUntil(t, f, bookOrders(t), hasPrices(t, m.GetBuyOrders, 101, 100))
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	calls := listener.calls.Load()
	f.publish(bookOrder(t, order.NtvL3(), order.ScopeOrder, side.Buy, 5, 103, 1))
	time.Sleep(200 * time.Millisecond)
	if got := listener.calls.Load(); got != calls {
		t.Errorf("listener called after Close: %d calls, want %d", got, calls)
	}
	if err := m.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	for name, call := range map[string]func() error{
		"GetFilter":      func() error { _, err := m.GetFilter(); return err },
		"SetFilter":      func() error { return m.SetFilter(model.OrderBookModelFilterAll) },
		"GetSymbol":      func() error { _, err := m.GetSymbol(); return err },
		"SetSymbol":      func() error { return m.SetSymbol(bookSymbol) },
		"GetLotSize":     func() error { _, err := m.GetLotSize(); return err },
		"SetLotSize":     func() error { return m.SetLotSize(2) },
		"Clear":          m.Clear,
		"GetBuyOrders":   func() error { _, err := m.GetBuyOrders(); return err },
		"GetSellOrders":  func() error { _, err := m.GetSellOrders(); return err },
		"Attach":         func() error { return m.Attach(f.feed) },
		"Detach":         func() error { return m.Detach(f.feed) },
		"AddListener":    func() error { return m.AddListener(listener) },
		"RemoveListener": func() error { return m.RemoveListener(listener) },
	} {
		if err := call(); !errors.Is(err, model.ErrOrderBookModelClosed) {
			t.Errorf("%s after Close: %v, want ErrOrderBookModelClosed", name, err)
		}
	}
}

func TestOrderBookModelCloseInListener(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	closed := make(chan error, 1)
	listener := &countingListener{}
	listener.action = func(m *model.OrderBookModel) {
		if listener.calls.Load() == 1 {
			closed <- m.Close()
		}
	}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachBook(t, f, m)
	f.publish(bookOrders(t)...)
	select {
	case err := <-closed:
		if err != nil {
			t.Fatalf("Close in the listener: %v", err)
		}
	case <-time.After(bookWait):
		t.Fatal("the listener was not called")
	}
	for i := 0; i < 5; i++ {
		f.publish(bookOrder(t, order.NtvL3(), order.ScopeOrder, side.Buy, int64(10+i), 90, 1))
	}
	time.Sleep(200 * time.Millisecond)
	if calls := listener.calls.Load(); calls != 1 {
		t.Errorf("listener calls = %d, want 1", calls)
	}
	if _, err := m.GetFilter(); !errors.Is(err, model.ErrOrderBookModelClosed) {
		t.Errorf("GetFilter after Close: %v", err)
	}
}

// TestOrderBookModelCloseWaitsForListener checks that Close from another goroutine returns after the listener call in
// progress and that no call follows.
func TestOrderBookModelCloseWaitsForListener(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	listener := &countingListener{}
	listener.action = func(*model.OrderBookModel) {
		once.Do(func() {
			close(entered)
			<-release
		})
	}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachBook(t, f, m)
	orders := bookOrders(t)
	for deadline := time.Now().Add(bookWait); ; {
		f.publish(orders...)
		select {
		case <-entered:
		case <-time.After(20 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("the listener was not called")
			}
			continue
		}
		break
	}
	done := make(chan error, 1)
	go func() { done <- m.Close() }()
	select {
	case err := <-done:
		t.Fatalf("Close returned during a listener call: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Close: %v", err)
		}
	case <-time.After(bookWait):
		t.Fatal("Close did not return")
	}
	calls := listener.calls.Load()
	f.publish(bookOrder(t, order.NtvL3(), order.ScopeOrder, side.Buy, 20, 90, 1))
	time.Sleep(200 * time.Millisecond)
	if got := listener.calls.Load(); got != calls {
		t.Errorf("listener called after Close: %d calls, want %d", got, calls)
	}
}

func TestOrderBookModelManyModels(t *testing.T) {
	start := time.Now()
	models := make([]*model.OrderBookModel, 100)
	for i := range models {
		m, err := model.NewOrderBookModel()
		if err != nil {
			t.Fatalf("NewOrderBookModel %d: %v", i, err)
		}
		models[i] = m
	}
	for i, m := range models {
		if err := m.Close(); err != nil {
			t.Fatalf("Close %d: %v", i, err)
		}
	}
	if elapsed := time.Since(start); elapsed > 30*time.Second {
		t.Errorf("100 models took %v", elapsed)
	}
}

func TestOrderBookModelFilterNames(t *testing.T) {
	want := []string{"COMPOSITE", "REGIONAL", "AGGREGATE", "ORDER", "COMPOSITE_REGIONAL",
		"COMPOSITE_REGIONAL_AGGREGATE", "ALL"}
	for i, name := range want {
		if got := model.OrderBookModelFilter(i).String(); got != name {
			t.Errorf("filter %d = %q, want %q", i, got, name)
		}
	}
	if got := model.OrderBookModelFilter(7).String(); got != "OrderBookModelFilter(7)" {
		t.Errorf("filter 7 = %q", got)
	}
}

// orderBookShutdownChild names the child test that the shutdown test runs in a new process: the shutdown is
// irreversible and stops the listeners of the whole process.
const orderBookShutdownChild = "DXFEED_GO_TEST_ORDER_BOOK_SHUTDOWN"

// TestOrderBookModelShutdown checks that after api.Shutdown no listener is called, the methods fail and no model is
// created.
func TestOrderBookModelShutdown(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestOrderBookModelShutdownChild$", "-test.v")
	cmd.Env = append(os.Environ(), orderBookShutdownChild+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: TestOrderBookModelShutdownChild") {
		t.Fatalf("child failed: %v\n%s", err, out)
	}
}

// TestOrderBookModelShutdownChild runs only as the child process of TestOrderBookModelShutdown.
func TestOrderBookModelShutdownChild(t *testing.T) {
	if os.Getenv(orderBookShutdownChild) == "" {
		t.Skip("runs only as a child process")
	}
	f := newFixture[*order.Order](t)
	m := newBookModel(t)
	listener := &countingListener{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachBook(t, f, m)
	publishUntil(t, f, bookOrders(t), hasPrices(t, m.GetBuyOrders, 101, 100))
	if err := api.Shutdown(); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	calls := listener.calls.Load()
	eventually(t, "the model to stop", func() bool {
		_, err := m.GetFilter()
		return errors.Is(err, api.ErrShutdown)
	})
	if err := m.SetLotSize(5); !errors.Is(err, api.ErrShutdown) && !errors.Is(err, model.ErrOrderBookModelClosed) {
		t.Errorf("SetLotSize after the shutdown: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	if got := listener.calls.Load(); got != calls {
		t.Errorf("listener called after the shutdown: %d calls, want %d", got, calls)
	}
	if _, err := model.NewOrderBookModel(); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("NewOrderBookModel after the shutdown: %v, want ErrShutdown", err)
	}
	if err := m.Close(); err != nil {
		t.Errorf("Close after the shutdown: %v", err)
	}
}
