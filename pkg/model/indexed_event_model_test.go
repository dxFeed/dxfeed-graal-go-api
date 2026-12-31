// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package model_test

import (
	"errors"
	"math"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/order"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

// The events are published through a local hub, and the model keeps their list on its own goroutine. The expected
// order is that of the Java models: by source id and index for indexed events, by time for time series events.

type orderListModel = model.IndexedEventModel[*order.Order]

// listListener counts the calls of a listener of a list model and runs an action in each.
type listListener[M any] struct {
	calls  atomic.Int32
	action func(m *M)
}

func (l *listListener[M]) ModelChanged(m *M) {
	l.calls.Add(1)
	if l.action != nil {
		l.action(m)
	}
}

func newOrderListModel(t *testing.T) *orderListModel {
	t.Helper()
	m, err := model.NewIndexedEventModel[*order.Order]()
	if err != nil {
		t.Fatalf("NewIndexedEventModel: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

// attachList sets the symbol of the model and attaches it to the fixture's feed.
func attachList(t *testing.T, f *orderFixture, m *orderListModel, symbol any) {
	t.Helper()
	if err := m.SetSymbol(symbol); err != nil {
		t.Fatalf("SetSymbol: %v", err)
	}
	if err := m.Attach(f.feed); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	f.process()
}

// orderKeys returns the events of the model as "source:index".
func orderKeys(t *testing.T, m *orderListModel) []string {
	t.Helper()
	orders, err := m.GetEvents()
	if err != nil {
		t.Fatalf("GetEvents: %v", err)
	}
	keys := []string{}
	for _, o := range orders {
		keys = append(keys, *o.OrderSourceName()+":"+itoa(o.Index()&math.MaxUint32))
	}
	return keys
}

func hasOrderKeys(t *testing.T, m *orderListModel, want ...string) func() bool {
	return func() bool { return reflect.DeepEqual(orderKeys(t, m), append([]string{}, want...)) }
}

// publishOrdersUntil publishes the orders until check holds: orders published before the subscription reaches the hub
// are lost.
func publishOrdersUntil(t *testing.T, f *orderFixture, m *orderListModel, orders []*order.Order, check func() bool) {
	t.Helper()
	for deadline := time.Now().Add(bookWait); ; {
		f.publish(orders...)
		f.process()
		if check() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the list did not reach the expected state: %v", orderKeys(t, m))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func listOrders(t *testing.T) []*order.Order {
	ntv := order.NtvL3()
	return []*order.Order{
		newOrder(t, 3, ntv, 3, 0), newOrder(t, 1, ntv, 1, 0), newOrder(t, 2, order.Default(), 2, 0),
		newOrder(t, 4, ntv, 4, 0),
	}
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	var b []byte
	for ; v > 0; v /= 10 {
		b = append([]byte{byte('0' + v%10)}, b...)
	}
	return sign + string(b)
}

func TestIndexedEventModelDefaults(t *testing.T) {
	m := newOrderListModel(t)
	if symbol, err := m.GetSymbol(); symbol != nil || err != nil {
		t.Errorf("GetSymbol = %v, %v; want nil", symbol, err)
	}
	if limit, err := m.GetSizeLimit(); limit != math.MaxInt32 || err != nil {
		t.Errorf("GetSizeLimit = %d, %v; want MaxInt32", limit, err)
	}
	if orders, err := m.GetEvents(); orders == nil || len(orders) != 0 || err != nil {
		t.Errorf("GetEvents = %v, %v; want empty", orders, err)
	}
	if err := m.SetSizeLimit(-1); err == nil {
		t.Error("SetSizeLimit(-1) succeeded")
	}
	if _, err := model.NewIndexedEventModel[events.IndexedEvent](); err == nil {
		t.Error("NewIndexedEventModel of an interface type succeeded")
	}
}

func TestIndexedEventModelOrdersBySourceAndIndex(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newOrderListModel(t)
	listener := &listListener[orderListModel]{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachList(t, f, m, testSymbol)
	publishOrdersUntil(t, f, m, listOrders(t), hasOrderKeys(t, m, "DEFAULT:2", "NTV:1", "NTV:3", "NTV:4"))
	if listener.calls.Load() == 0 {
		t.Error("the listener was not called")
	}
	if symbol, err := m.GetSymbol(); symbol != osub.String(testSymbol) || err != nil {
		t.Errorf("GetSymbol = %#v, %v; want osub.String(%q)", symbol, err, testSymbol)
	}

	// A removal removes the order with its index.
	publishOrdersUntil(t, f, m, []*order.Order{newOrder(t, 3, order.NtvL3(), 0, events.RemoveEvent.Flag())},
		hasOrderKeys(t, m, "DEFAULT:2", "NTV:1", "NTV:4"))

	// The size limit drops the first events of the list, without a notification.
	if err := m.SetSizeLimit(2); err != nil {
		t.Fatalf("SetSizeLimit: %v", err)
	}
	if got := orderKeys(t, m); !reflect.DeepEqual(got, []string{"NTV:1", "NTV:4"}) {
		t.Errorf("events with the size limit 2 = %v", got)
	}
	if limit, err := m.GetSizeLimit(); limit != 2 || err != nil {
		t.Errorf("GetSizeLimit = %d, %v; want 2", limit, err)
	}

	// Clear removes the symbol and the events, and notifies the listeners.
	calls := listener.calls.Load()
	if err := m.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if got := orderKeys(t, m); len(got) != 0 {
		t.Errorf("events after Clear = %v", got)
	}
	if symbol, err := m.GetSymbol(); symbol != nil || err != nil {
		t.Errorf("GetSymbol after Clear = %v, %v; want nil", symbol, err)
	}
	eventually(t, "a notification of Clear", func() bool { return listener.calls.Load() > calls })
}

func TestIndexedEventModelChangeInListener(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newOrderListModel(t)
	listener := &listListener[orderListModel]{action: func(m *orderListModel) {
		if err := m.SetSizeLimit(3); err != nil {
			t.Errorf("SetSizeLimit in the listener: %v", err)
		}
		if _, err := m.GetEvents(); err != nil {
			t.Errorf("GetEvents in the listener: %v", err)
		}
	}}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachList(t, f, m, testSymbol)
	publishOrdersUntil(t, f, m, listOrders(t), hasOrderKeys(t, m, "NTV:1", "NTV:3", "NTV:4"))
}

func TestIndexedEventModelConcurrentCalls(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newOrderListModel(t)
	attachList(t, f, m, testSymbol)
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for n := int32(1); ; n++ {
				select {
				case <-stop:
					return
				default:
				}
				var err error
				switch i {
				case 0:
					err = m.SetSizeLimit(n%5 + 1)
				case 1:
					_, err = m.GetEvents()
				case 2:
					_, err = m.GetSymbol()
				default:
					_, err = m.GetSizeLimit()
				}
				if err != nil {
					t.Errorf("goroutine %d: %v", i, err)
					return
				}
			}
		}(i)
	}
	for i := 0; i < 20; i++ {
		f.publish(listOrders(t)...)
		f.process()
		time.Sleep(10 * time.Millisecond)
	}
	close(stop)
	wg.Wait()
	if err := m.SetSizeLimit(math.MaxInt32); err != nil {
		t.Fatalf("SetSizeLimit: %v", err)
	}
	// The hub passes on only changed events, so the dropped ones come back with new sizes.
	changed := listOrders(t)
	for _, o := range changed {
		o.SetSize(o.Size() + 10)
	}
	publishOrdersUntil(t, f, m, changed, hasOrderKeys(t, m, "DEFAULT:2", "NTV:1", "NTV:3", "NTV:4"))
}

func TestIndexedEventModelRemoveListenerAndDetach(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newOrderListModel(t)
	listener := &listListener[orderListModel]{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	if err := m.AddListener(nil); err == nil {
		t.Error("AddListener(nil) succeeded")
	}
	attachList(t, f, m, testSymbol)
	publishOrdersUntil(t, f, m, listOrders(t), hasOrderKeys(t, m, "DEFAULT:2", "NTV:1", "NTV:3", "NTV:4"))
	if err := m.RemoveListener(listener); err != nil {
		t.Fatalf("RemoveListener: %v", err)
	}
	calls := listener.calls.Load()
	if err := m.Detach(f.feed); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	f.publish(newOrder(t, 5, order.NtvL3(), 5, 0))
	f.process()
	time.Sleep(200 * time.Millisecond)
	if got := orderKeys(t, m); len(got) != 4 {
		t.Errorf("events after Detach = %v, want the 4 earlier ones", got)
	}
	if got := listener.calls.Load(); got != calls {
		t.Errorf("a removed listener was called: %d calls, want %d", got, calls)
	}
	if err := m.Attach(f.feed); err != nil {
		t.Fatalf("Attach: %v", err)
	}
	f.process()
	publishOrdersUntil(t, f, m, []*order.Order{newOrder(t, 5, order.NtvL3(), 5, 0)},
		func() bool { return len(orderKeys(t, m)) == 5 })
}

func TestIndexedEventModelClose(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newOrderListModel(t)
	attachList(t, f, m, testSymbol)
	if err := m.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	if _, err := m.GetEvents(); !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("GetEvents after Close: %v", err)
	}
	if err := m.SetSymbol(testSymbol); !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("SetSymbol after Close: %v", err)
	}
	if err := m.Attach(f.feed); !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("Attach after Close: %v", err)
	}
	if err := m.AddListener(&listListener[orderListModel]{}); !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("AddListener after Close: %v", err)
	}
}

func TestIndexedEventModelCloseInListener(t *testing.T) {
	f := newFixture[*order.Order](t)
	m := newOrderListModel(t)
	closed := make(chan error, 1)
	listener := &listListener[orderListModel]{}
	listener.action = func(m *orderListModel) {
		if listener.calls.Load() == 1 {
			closed <- m.Close()
		}
	}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachList(t, f, m, testSymbol)
	for deadline := time.Now().Add(bookWait); ; {
		f.publish(listOrders(t)...)
		f.process()
		select {
		case err := <-closed:
			if err != nil {
				t.Fatalf("Close in the listener: %v", err)
			}
		case <-time.After(20 * time.Millisecond):
			if time.Now().After(deadline) {
				t.Fatal("the listener was not called")
			}
			continue
		}
		break
	}
	f.publish(newOrder(t, 9, order.NtvL3(), 9, 0))
	f.process()
	time.Sleep(200 * time.Millisecond)
	if calls := listener.calls.Load(); calls != 1 {
		t.Errorf("listener calls = %d, want 1", calls)
	}
	if _, err := m.GetEvents(); !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("GetEvents after Close: %v", err)
	}
}

const eventListShutdownChild = "DXFEED_GO_TEST_EVENT_LIST_SHUTDOWN"

// TestEventListModelShutdown checks that after api.Shutdown no listener is called, the methods fail and no model is
// created.
func TestEventListModelShutdown(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestEventListModelShutdownChild$", "-test.v")
	cmd.Env = append(os.Environ(), eventListShutdownChild+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: TestEventListModelShutdownChild") {
		t.Fatalf("child failed: %v\n%s", err, out)
	}
}

// TestEventListModelShutdownChild runs only as the child process of TestEventListModelShutdown.
func TestEventListModelShutdownChild(t *testing.T) {
	if os.Getenv(eventListShutdownChild) == "" {
		t.Skip("runs only as a child process")
	}
	f := newFixture[*order.Order](t)
	m := newOrderListModel(t)
	listener := &listListener[orderListModel]{}
	if err := m.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	attachList(t, f, m, testSymbol)
	publishOrdersUntil(t, f, m, listOrders(t), func() bool { return len(orderKeys(t, m)) == 4 })
	if err := api.Shutdown(); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	calls := listener.calls.Load()
	eventually(t, "the model to stop", func() bool {
		_, err := m.GetSizeLimit()
		return errors.Is(err, api.ErrShutdown)
	})
	if err := m.SetSizeLimit(5); !errors.Is(err, api.ErrShutdown) && !errors.Is(err, model.ErrEventModelClosed) {
		t.Errorf("SetSizeLimit after the shutdown: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	if got := listener.calls.Load(); got != calls {
		t.Errorf("listener called after the shutdown: %d calls, want %d", got, calls)
	}
	if _, err := model.NewIndexedEventModel[*order.Order](); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("NewIndexedEventModel after the shutdown: %v, want ErrShutdown", err)
	}
	if err := m.Close(); err != nil {
		t.Errorf("Close after the shutdown: %v", err)
	}
}
