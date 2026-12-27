// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
*/
import "C"
import (
	"errors"
	"unsafe"
)

// ErrIPFSymbolFilterClosed is returned by the methods of an IPFSymbolFilterHandle after Close.
var ErrIPFSymbolFilterClosed = errors.New("dxfeed: the IPF symbol filter is closed")

// IPFSymbolFilterHandle holds a filter of the symbols of an instrument profile source. Its methods may be called from
// several goroutines, also together with Close.
type IPFSymbolFilterHandle struct {
	*sharedHandle
}

// NewIPFSymbolFilter reads the source of the specification and creates its filter.
func NewIPFSymbolFilter(spec string) (*IPFSymbolFilterHandle, error) {
	if err := checkNoNul(spec); err != nil {
		return nil, err
	}
	var filter *C.dxfg_v4_ipf_symbol_filter_t
	err := executeInIsolateThread(func(thread *isolateThread) error {
		s, free := cString(spec)
		defer free()
		return checkStatus(thread, C.dxfg_v4_IPFSymbolFilter_create(thread.ptr, s, &filter))
	})
	if err != nil {
		return nil, err
	}
	return &IPFSymbolFilterHandle{newSharedHandle(unsafe.Pointer(filter), ErrIPFSymbolFilterClosed)}, nil
}

// call runs f with the filter, which stays valid until f returns.
func (h *IPFSymbolFilterHandle) call(f func(*C.graal_isolatethread_t, *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t) error {
	return h.use(func(thread *isolateThread, ptr unsafe.Pointer) error {
		return checkStatus(thread, f(thread.ptr, (*C.dxfg_v4_ipf_symbol_filter_t)(ptr)))
	})
}

// Accept reports whether the filter accepts the symbol.
func (h *IPFSymbolFilterHandle) Accept(symbol string) (bool, error) {
	if err := checkNoNul(symbol); err != nil {
		return false, err
	}
	s, free := cString(symbol)
	defer free()
	var accepted C.int32_t
	err := h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_accept(thread, filter, s, &accepted)
	})
	return accepted == 1, err
}

// Update reads the source again if it has changed.
func (h *IPFSymbolFilterHandle) Update() error {
	return h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_update(thread, filter)
	})
}

// ForceUpdate reads the source again.
func (h *IPFSymbolFilterHandle) ForceUpdate() error {
	return h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_forceUpdate(thread, filter)
	})
}

// NumberOfSymbols returns the number of the symbols.
func (h *IPFSymbolFilterHandle) NumberOfSymbols() (int32, error) {
	var n C.int32_t
	err := h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_getNumberOfSymbols(thread, filter, &n)
	})
	return int32(n), err
}

// LastModifiedMillis returns the modification time of the source, 0 if it is unknown.
func (h *IPFSymbolFilterHandle) LastModifiedMillis() (int64, error) {
	var millis C.int64_t
	err := h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_getLastModified(thread, filter, &millis)
	})
	return int64(millis), err
}

// LastLoadedMillis returns the time when the symbols were read.
func (h *IPFSymbolFilterHandle) LastLoadedMillis() (int64, error) {
	var millis C.int64_t
	err := h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_getLastLoaded(thread, filter, &millis)
	})
	return int64(millis), err
}

// LastCheckedMillis returns the time of the last successful check of the source.
func (h *IPFSymbolFilterHandle) LastCheckedMillis() (int64, error) {
	var millis C.int64_t
	err := h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_getLastChecked(thread, filter, &millis)
	})
	return int64(millis), err
}

// UpdatePeriodMillis returns the update period, 0 if the filter is not dynamic.
func (h *IPFSymbolFilterHandle) UpdatePeriodMillis() (int64, error) {
	var millis C.int64_t
	err := h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_getUpdateMillis(thread, filter, &millis)
	})
	return int64(millis), err
}

// IsDynamic reports whether the filter has an update period.
func (h *IPFSymbolFilterHandle) IsDynamic() (bool, error) {
	var dynamic C.int32_t
	err := h.call(func(thread *C.graal_isolatethread_t, filter *C.dxfg_v4_ipf_symbol_filter_t) C.int32_t {
		return C.dxfg_v4_IPFSymbolFilter_isDynamic(thread, filter, &dynamic)
	})
	return dynamic == 1, err
}
