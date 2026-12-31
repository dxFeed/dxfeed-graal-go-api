// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
#include <stdlib.h>
extern void OnEventListModelChanged(graal_isolatethread_t *thread, dxfg_event_type_list *events, void *user_data);
*/
import "C"
import (
	"errors"
	"unsafe"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
)

// EventListModelKind selects the model of the SDK behind an EventListModelHandle.
type EventListModelKind int

const (
	// IndexedEventListModel is an IndexedEventModel of the SDK.
	IndexedEventListModel EventListModelKind = iota
	// TimeSeriesEventListModel is a TimeSeriesEventModel of the SDK.
	TimeSeriesEventListModel
)

// EventListModelListenerFunc is called when the list of events of a model changes.
type EventListModelListenerFunc func()

//export OnEventListModelChanged
func OnEventListModelChanged(thread *C.graal_isolatethread_t, events *C.dxfg_event_type_list, userData unsafe.Pointer) {
	defer recoverCallback("event list model listener")
	// The SDK frees the events after the call; the model reads its list on its own.
	if listener, ok := Restore(userData).(EventListModelListenerFunc); ok {
		listener()
	}
}

// EventListModelHandle is a native indexed or time series event model with a listener on its list of events. The
// model is not thread-safe: the caller runs every call but Attach, Detach and Close on one goroutine at a time
// (dxfg_event_model.h, "Threads").
type EventListModelHandle struct {
	kind     EventListModelKind
	model    Handler
	list     Handler // the live list of events, which has the listener
	listener *nativeListener
}

// NewEventListModel creates a model of the kind for the event type, a dxfg_event_clazz_t, and adds the listener to
// its list of events.
func NewEventListModel(kind EventListModelKind, eventType int32, listener EventListModelListenerFunc) (
	*EventListModelHandle, error) {
	if kind != IndexedEventListModel && kind != TimeSeriesEventListModel {
		return nil, errors.New("native: unknown event list model kind")
	}
	if err := checkNotShutdown(); err != nil {
		return nil, err
	}
	userData := Save(listener)
	h := &EventListModelHandle{kind: kind}
	err := executeInIsolateThread(func(thread *isolateThread) error {
		var l *C.dxfg_v4_observable_list_model_listener_t
		err := checkStatus(thread, C.dxfg_v4_ObservableListModelListener_new(thread.ptr,
			(*[0]byte)(C.OnEventListModelChanged), userData, &l))
		if l != nil {
			h.listener = &nativeListener{handle: NewJavaHandle(unsafe.Pointer(l)), userData: userData}
		}
		if err != nil {
			return err
		}
		var m unsafe.Pointer
		clazz := C.dxfg_v4_event_clazz_t(eventType)
		if kind == IndexedEventListModel {
			var model *C.dxfg_v4_indexed_event_model_t
			err = checkStatus(thread, C.dxfg_v4_IndexedEventModel_new(thread.ptr, clazz, &model))
			m = unsafe.Pointer(model)
		} else {
			var model *C.dxfg_v4_time_series_event_model_t
			err = checkStatus(thread, C.dxfg_v4_TimeSeriesEventModel_new(thread.ptr, clazz, &model))
			m = unsafe.Pointer(model)
		}
		if m != nil {
			h.model = NewJavaHandle(m)
		}
		if err != nil {
			return err
		}
		var list *C.dxfg_v4_observable_list_model_t
		if kind == IndexedEventListModel {
			err = checkStatus(thread, C.dxfg_v4_IndexedEventModel_getEventsList(thread.ptr,
				(*C.dxfg_v4_indexed_event_model_t)(m), &list))
		} else {
			err = checkStatus(thread, C.dxfg_v4_TimeSeriesEventModel_getEventsList(thread.ptr,
				(*C.dxfg_v4_time_series_event_model_t)(m), &list))
		}
		if list != nil {
			h.list = NewJavaHandle(unsafe.Pointer(list))
		}
		if err != nil {
			return err
		}
		if list == nil {
			return errors.New("native: the SDK returned no event list")
		}
		return checkStatus(thread, C.dxfg_v4_ObservableListModel_addListener(thread.ptr, list, l))
	})
	if h.listener == nil {
		Unref(userData)
	}
	if err == nil && (h.model == nil || h.listener == nil) {
		err = errors.New("native: the SDK returned no event list model")
	}
	if err != nil {
		return nil, errors.Join(err, h.Free())
	}
	return h, nil
}

// call runs f with the model, or fails if the model is released.
func (h *EventListModelHandle) call(f func(thread *isolateThread, model unsafe.Pointer) C.int32_t) error {
	if h.model == nil || h.model.Ptr() == nil {
		return errors.New("native: the event list model is released")
	}
	model := h.model.Ptr()
	return executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, f(thread, model))
	})
}

// either calls indexed or timeSeries with the model, by the kind of the handle.
func (h *EventListModelHandle) either(indexed func(*isolateThread, *C.dxfg_v4_indexed_event_model_t) C.int32_t,
	timeSeries func(*isolateThread, *C.dxfg_v4_time_series_event_model_t) C.int32_t) error {
	return h.call(func(thread *isolateThread, model unsafe.Pointer) C.int32_t {
		if h.kind == IndexedEventListModel {
			return indexed(thread, (*C.dxfg_v4_indexed_event_model_t)(model))
		}
		return timeSeries(thread, (*C.dxfg_v4_time_series_event_model_t)(model))
	})
}

// timeSeries calls f with the model, or fails if the model is not a time series model.
func (h *EventListModelHandle) timeSeries(f func(*isolateThread, *C.dxfg_v4_time_series_event_model_t) C.int32_t) error {
	if h.kind != TimeSeriesEventListModel {
		return errors.New("native: not a time series event model")
	}
	return h.call(func(thread *isolateThread, model unsafe.Pointer) C.int32_t {
		return f(thread, (*C.dxfg_v4_time_series_event_model_t)(model))
	})
}

// SetExecutor sets the executor that runs the work of the model and its listener calls.
func (h *EventListModelHandle) SetExecutor(executor *ExecutorHandle) error {
	e := executor.ptr()
	if e == nil {
		return errors.New("native: the executor is nil or closed")
	}
	return h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_setExecutor(thread.ptr, m, e)
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_setExecutor(thread.ptr, m, e)
	})
}

// Attach attaches the model to the feed; it is thread-safe.
func (h *EventListModelHandle) Attach(feed *DXFeedHandle) error {
	if feed == nil || feed.ptr() == nil {
		return errors.New("native: the feed is nil or closed")
	}
	return h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_attach(thread.ptr, m, feed.ptr())
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_attach(thread.ptr, m, feed.ptr())
	})
}

// Detach detaches the model from the feed; it is thread-safe.
func (h *EventListModelHandle) Detach(feed *DXFeedHandle) error {
	if feed == nil || feed.ptr() == nil {
		return errors.New("native: the feed is nil or closed")
	}
	return h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_detach(thread.ptr, m, feed.ptr())
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_detach(thread.ptr, m, feed.ptr())
	})
}

// Close detaches the model from all feeds for good; it is thread-safe. Later calls do nothing.
func (h *EventListModelHandle) Close() error {
	if h.model == nil || h.model.Ptr() == nil {
		return nil
	}
	return h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_close(thread.ptr, m)
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_close(thread.ptr, m)
	})
}

// Clear removes the symbol and the events of the model.
func (h *EventListModelHandle) Clear() error {
	return h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_clear(thread.ptr, m)
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_clear(thread.ptr, m)
	})
}

// Symbol returns the symbol of the model, or nil when it has none.
func (h *EventListModelHandle) Symbol() (osub.Symbol, error) {
	var symbol osub.Symbol
	var convErr error
	take := func(thread *isolateThread, status C.int32_t, s *C.dxfg_v4_symbol_t) C.int32_t {
		if s != nil {
			symbol, convErr = goSymbol(s)
			C.dxfg_v4_Symbol_release(thread.ptr, s)
		}
		return status
	}
	err := h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		var s *C.dxfg_v4_symbol_t
		status := C.dxfg_v4_IndexedEventModel_getSymbol(thread.ptr, m, &s)
		return take(thread, status, s)
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		var s *C.dxfg_v4_symbol_t
		status := C.dxfg_v4_TimeSeriesEventModel_getSymbol(thread.ptr, m, &s)
		return take(thread, status, s)
	})
	if err != nil {
		return nil, err
	}
	return symbol, convErr
}

// SetSymbol sets the symbol of the model; nil unsubscribes the model and removes its events.
func (h *EventListModelHandle) SetSymbol(symbol any) error {
	var s *C.dxfg_v4_symbol_t
	if symbol != nil {
		var err error
		if s, err = newCSymbol(symbol); err != nil {
			return err
		}
		defer freeCSymbol(s)
	}
	return h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_setSymbol(thread.ptr, m, s)
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_setSymbol(thread.ptr, m, s)
	})
}

// SizeLimit returns the size limit of the list of events; math.MaxInt32 means no limit.
func (h *EventListModelHandle) SizeLimit() (int32, error) {
	var limit C.int32_t
	err := h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_getSizeLimit(thread.ptr, m, &limit)
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_getSizeLimit(thread.ptr, m, &limit)
	})
	return int32(limit), err
}

// SetSizeLimit sets the size limit of the list of events; a negative value is an error of the SDK.
func (h *EventListModelHandle) SetSizeLimit(limit int32) error {
	return h.either(func(thread *isolateThread, m *C.dxfg_v4_indexed_event_model_t) C.int32_t {
		return C.dxfg_v4_IndexedEventModel_setSizeLimit(thread.ptr, m, C.int32_t(limit))
	}, func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_setSizeLimit(thread.ptr, m, C.int32_t(limit))
	})
}

// FromTime returns the time in milliseconds from which a time series model subscribes; math.MaxInt64 means not
// subscribed.
func (h *EventListModelHandle) FromTime() (int64, error) {
	var fromTime C.int64_t
	err := h.timeSeries(func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_getFromTime(thread.ptr, m, &fromTime)
	})
	return int64(fromTime), err
}

// SetFromTime sets the time in milliseconds from which a time series model subscribes.
func (h *EventListModelHandle) SetFromTime(fromTime int64) error {
	return h.timeSeries(func(thread *isolateThread, m *C.dxfg_v4_time_series_event_model_t) C.int32_t {
		return C.dxfg_v4_TimeSeriesEventModel_setFromTime(thread.ptr, m, C.int64_t(fromTime))
	})
}

// Events returns a snapshot of the list of events; the result is never nil.
func (h *EventListModelHandle) Events() ([]interface{}, error) {
	if h.list == nil || h.list.Ptr() == nil {
		return nil, errors.New("native: the event list model is released")
	}
	list := (*C.dxfg_v4_observable_list_model_t)(h.list.Ptr())
	var result []interface{}
	err := executeInIsolateThread(func(thread *isolateThread) error {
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

// Free removes and releases the listener, releases the list, then closes and releases the model; the listener is not
// called after Free returns, except when Free runs in the listener itself. Later calls do nothing.
func (h *EventListModelHandle) Free() error {
	var errs []error
	if h.list != nil && h.list.Ptr() != nil && h.listener != nil && h.listener.handle.Ptr() != nil {
		list := (*C.dxfg_v4_observable_list_model_t)(h.list.Ptr())
		listener := (*C.dxfg_v4_observable_list_model_listener_t)(h.listener.handle.Ptr())
		errs = append(errs, executeInIsolateThread(func(thread *isolateThread) error {
			return checkStatus(thread, C.dxfg_v4_ObservableListModel_removeListener(thread.ptr, list, listener))
		}))
	}
	if h.listener != nil {
		errs = append(errs, h.listener.Release())
	}
	if h.list != nil {
		errs = append(errs, h.list.Free())
	}
	if h.model != nil {
		errs = append(errs, h.Close(), h.model.Free())
	}
	return errors.Join(errs...)
}
