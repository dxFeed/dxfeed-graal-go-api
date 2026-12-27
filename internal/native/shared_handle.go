// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

//go:build cgo

package native

import (
	"errors"
	"sync"
	"unsafe"
)

// sharedHandle holds a handle of a Java object that several goroutines use, also together with Close: Close does not
// wait for the running calls, which may take long, and the last of them releases the handle.
type sharedHandle struct {
	self      Handler
	errClosed error // the error of a call after Close

	mu     sync.Mutex
	calls  int // the calls that use the handle now
	closed bool
}

func newSharedHandle(ptr unsafe.Pointer, errClosed error) *sharedHandle {
	return &sharedHandle{self: NewJavaHandle(ptr), errClosed: errClosed}
}

// Close releases the handle, or leaves it to the last running call. Later calls do nothing.
func (h *sharedHandle) Close() error {
	h.mu.Lock()
	h.closed = true
	idle := h.calls == 0
	h.mu.Unlock()
	if !idle {
		return nil
	}
	return h.self.Free()
}

// acquire keeps the handle valid until the matching release.
func (h *sharedHandle) acquire() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return h.errClosed
	}
	h.calls++
	return nil
}

// release ends a call; the last one after Close releases the handle.
func (h *sharedHandle) release() error {
	h.mu.Lock()
	h.calls--
	last := h.closed && h.calls == 0
	h.mu.Unlock()
	if !last {
		return nil
	}
	return h.self.Free()
}

// use runs call with the handle, which stays valid until call returns.
func (h *sharedHandle) use(call func(thread *isolateThread, ptr unsafe.Pointer) error) error {
	if err := h.acquire(); err != nil {
		return err
	}
	return h.run(call)
}

// run runs call with the handle acquired before and releases it.
func (h *sharedHandle) run(call func(thread *isolateThread, ptr unsafe.Pointer) error) (err error) {
	defer func() { err = errors.Join(err, h.release()) }()
	return executeInIsolateThread(func(thread *isolateThread) error {
		return call(thread, h.self.Ptr())
	})
}
