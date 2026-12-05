// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
#include <stdlib.h>
extern void OnOrderBookModelChanged(graal_isolatethread_t *thread, dxfg_order_book_model_t *model, void *user_data);
*/
import "C"
import (
	"errors"
	"unsafe"
)

// OrderBookModelListenerFunc is called when the order book of a model changes.
type OrderBookModelListenerFunc func()

//export OnOrderBookModelChanged
func OnOrderBookModelChanged(thread *C.graal_isolatethread_t, model *C.dxfg_order_book_model_t, userData unsafe.Pointer) {
	defer recoverCallback("order book model listener")
	if listener, ok := Restore(userData).(OrderBookModelListenerFunc); ok {
		listener()
	}
}

// OrderBookModelHandle is a native order book model with its listener. The model is not thread-safe: the caller runs
// every call but Attach, Detach and Close on one goroutine at a time (dxfg_event_model.h, "Threads").
type OrderBookModelHandle struct {
	model    Handler
	listener *nativeListener
}

// NewOrderBookModel creates a model with the filter ALL and the lot size 1, and adds the listener to it.
func NewOrderBookModel(listener OrderBookModelListenerFunc) (*OrderBookModelHandle, error) {
	if err := checkNotShutdown(); err != nil {
		return nil, err
	}
	userData := Save(listener)
	h := &OrderBookModelHandle{}
	err := executeInIsolateThread(func(thread *isolateThread) error {
		var l *C.dxfg_v4_order_book_model_listener_t
		err := checkStatus(thread, C.dxfg_v4_OrderBookModelListener_new(thread.ptr,
			(*[0]byte)(C.OnOrderBookModelChanged), userData, &l))
		if l != nil {
			h.listener = &nativeListener{handle: NewJavaHandle(unsafe.Pointer(l)), userData: userData}
		}
		if err != nil {
			return err
		}
		var m *C.dxfg_v4_order_book_model_t
		err = checkStatus(thread, C.dxfg_v4_OrderBookModel_new(thread.ptr, &m))
		if m != nil {
			h.model = NewJavaHandle(unsafe.Pointer(m))
		}
		if err != nil {
			return err
		}
		return checkStatus(thread, C.dxfg_v4_OrderBookModel_addListener(thread.ptr, m, l))
	})
	if h.listener == nil {
		Unref(userData)
	}
	if err == nil && (h.model == nil || h.listener == nil) {
		err = errors.New("native: the SDK returned no order book model")
	}
	if err != nil {
		return nil, errors.Join(err, h.Free())
	}
	return h, nil
}

// call runs f with the model, or fails if the model is released.
func (h *OrderBookModelHandle) call(f func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t) error {
	model := h.ptr()
	if model == nil {
		return errors.New("native: the order book model is released")
	}
	return executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, f(thread, model))
	})
}

func (h *OrderBookModelHandle) ptr() *C.dxfg_v4_order_book_model_t {
	if h.model == nil {
		return nil
	}
	return (*C.dxfg_v4_order_book_model_t)(h.model.Ptr())
}

// SetExecutor sets the executor that runs the work of the model and its listener calls.
func (h *OrderBookModelHandle) SetExecutor(executor *ExecutorHandle) error {
	e := executor.ptr()
	if e == nil {
		return errors.New("native: the executor is nil or closed")
	}
	return h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_setExecutor(thread.ptr, model, e)
	})
}

// Attach attaches the model to the feed; it is thread-safe.
func (h *OrderBookModelHandle) Attach(feed *DXFeedHandle) error {
	return h.withFeed(feed, func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t, f *C.dxfg_v4_feed_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_attach(thread.ptr, model, f)
	})
}

// Detach detaches the model from the feed; it is thread-safe.
func (h *OrderBookModelHandle) Detach(feed *DXFeedHandle) error {
	return h.withFeed(feed, func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t, f *C.dxfg_v4_feed_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_detach(thread.ptr, model, f)
	})
}

func (h *OrderBookModelHandle) withFeed(feed *DXFeedHandle,
	f func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t, feed *C.dxfg_v4_feed_t) C.int32_t) error {
	if feed == nil || feed.ptr() == nil {
		return errors.New("native: the feed is nil or closed")
	}
	return h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return f(thread, model, feed.ptr())
	})
}

// Close detaches the model from all feeds for good; it is thread-safe. Later calls do nothing.
func (h *OrderBookModelHandle) Close() error {
	if h.ptr() == nil {
		return nil
	}
	return h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_close(thread.ptr, model)
	})
}

// Clear clears the symbol and the orders of the model.
func (h *OrderBookModelHandle) Clear() error {
	return h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_clear(thread.ptr, model)
	})
}

// Filter returns the filter of the model, a value of dxfg_order_book_model_filter_t.
func (h *OrderBookModelHandle) Filter() (int32, error) {
	var filter C.dxfg_v4_order_book_model_filter_t
	err := h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_getFilter(thread.ptr, model, &filter)
	})
	return int32(filter), err
}

// SetFilter sets the filter of the model, a value of dxfg_order_book_model_filter_t.
func (h *OrderBookModelHandle) SetFilter(filter int32) error {
	return h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_setFilter(thread.ptr, model, C.dxfg_v4_order_book_model_filter_t(filter))
	})
}

// Symbol returns the symbol of the model, or "" when it has none.
func (h *OrderBookModelHandle) Symbol() (string, error) {
	var symbol string
	err := h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		var s *C.char
		status := C.dxfg_v4_OrderBookModel_getSymbol(thread.ptr, model, &s)
		symbol = goStringAndRelease(thread, s)
		return status
	})
	return symbol, err
}

// SetSymbol sets the symbol of the model; "" leaves the model without a symbol.
func (h *OrderBookModelHandle) SetSymbol(symbol string) error {
	return h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		if symbol == "" {
			return C.dxfg_v4_OrderBookModel_setSymbol(thread.ptr, model, nil)
		}
		s, free := cString(symbol)
		defer free()
		return C.dxfg_v4_OrderBookModel_setSymbol(thread.ptr, model, s)
	})
}

// LotSize returns the lot size of the model.
func (h *OrderBookModelHandle) LotSize() (int32, error) {
	var lotSize C.int32_t
	err := h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_getLotSize(thread.ptr, model, &lotSize)
	})
	return int32(lotSize), err
}

// SetLotSize sets the lot size of the model; a value below 1 is an error of the SDK.
func (h *OrderBookModelHandle) SetLotSize(lotSize int32) error {
	return h.call(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_setLotSize(thread.ptr, model, C.int32_t(lotSize))
	})
}

// BuyOrders returns a snapshot of the buy orders, from the highest price; the result is never nil.
func (h *OrderBookModelHandle) BuyOrders() ([]interface{}, error) {
	return h.orders(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t,
		list **C.dxfg_v4_observable_list_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_getBuyOrders(thread.ptr, model, list)
	})
}

// SellOrders returns a snapshot of the sell orders, from the lowest price; the result is never nil.
func (h *OrderBookModelHandle) SellOrders() ([]interface{}, error) {
	return h.orders(func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t,
		list **C.dxfg_v4_observable_list_model_t) C.int32_t {
		return C.dxfg_v4_OrderBookModel_getSellOrders(thread.ptr, model, list)
	})
}

// orders takes a snapshot of a live list of the model and releases the list.
func (h *OrderBookModelHandle) orders(get func(thread *isolateThread, model *C.dxfg_v4_order_book_model_t,
	list **C.dxfg_v4_observable_list_model_t) C.int32_t) ([]interface{}, error) {
	model := h.ptr()
	if model == nil {
		return nil, errors.New("native: the order book model is released")
	}
	var result []interface{}
	err := executeInIsolateThread(func(thread *isolateThread) error {
		var list *C.dxfg_v4_observable_list_model_t
		if err := checkStatus(thread, get(thread, model, &list)); err != nil {
			return err
		}
		if list == nil {
			return errors.New("native: the SDK returned no order list")
		}
		defer releaseJavaObject(thread, unsafe.Pointer(list))
		var events *C.dxfg_v4_event_type_list
		if err := checkStatus(thread, C.dxfg_v4_ObservableListModel_toArray(thread.ptr, list, &events)); err != nil {
			return err
		}
		var err error
		result, err = takeEvents(thread, events)
		return err
	})
	return result, err
}

// Free removes and releases the listener, then closes and releases the model; the listener is not called after Free
// returns, except when Free runs in the listener itself. Later calls do nothing.
func (h *OrderBookModelHandle) Free() error {
	var errs []error
	if model, l := h.ptr(), h.listener; model != nil && l != nil && l.handle.Ptr() != nil {
		listener := (*C.dxfg_v4_order_book_model_listener_t)(l.handle.Ptr())
		errs = append(errs, executeInIsolateThread(func(thread *isolateThread) error {
			return checkStatus(thread, C.dxfg_v4_OrderBookModel_removeListener(thread.ptr, model, listener))
		}))
	}
	if h.listener != nil {
		errs = append(errs, h.listener.Release())
	}
	if h.model != nil {
		errs = append(errs, h.Close(), h.model.Free())
	}
	return errors.Join(errs...)
}
