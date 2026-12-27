// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

import (
	"errors"
	"testing"
	"unsafe"
)

// countingHandler counts the releases of a handle.
type countingHandler struct{ frees int }

func (h *countingHandler) Ptr() unsafe.Pointer { return nil }

func (h *countingHandler) Free() error {
	h.frees++
	return nil
}

// TestSharedHandle checks that the last call that runs at Close releases the handle, once.
func TestSharedHandle(t *testing.T) {
	errClosed := errors.New("closed")
	self := &countingHandler{}
	h := &sharedHandle{self: self, errClosed: errClosed}
	step := func(what string, err, want error, frees int) {
		t.Helper()
		if !errors.Is(err, want) || self.frees != frees {
			t.Fatalf("%s = %v with %d releases of the handle; want %v with %d", what, err, self.frees, want, frees)
		}
	}
	step("acquire", h.acquire(), nil, 0)
	step("release before Close", h.release(), nil, 0)
	step("acquire", h.acquire(), nil, 0)
	step("the second acquire", h.acquire(), nil, 0)
	step("Close during the calls", h.Close(), nil, 0)
	step("acquire after Close", h.acquire(), errClosed, 0)
	step("release of the first call", h.release(), nil, 0)
	step("release of the last call", h.release(), nil, 1)

	self = &countingHandler{}
	h = &sharedHandle{self: self, errClosed: errClosed}
	step("Close without calls", h.Close(), nil, 1)
}
