// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
*/
import "C"
import (
	"errors"
	"sync/atomic"
)

// ErrShutdown is returned by the calls that would register a Go callback with the SDK after Shutdown: the SDK never
// calls a listener created after its shutdown. The requests that the shutdown cancels return it too.
var ErrShutdown = errors.New("native: the SDK is shut down")

// shutdownStarted is set by the first Shutdown, before the SDK call; it is never cleared.
var shutdownStarted atomic.Bool

// IsShutdown reports whether Shutdown was called.
func IsShutdown() bool {
	return shutdownStarted.Load()
}

// checkNotShutdown returns ErrShutdown after Shutdown.
func checkNotShutdown() error {
	if shutdownStarted.Load() {
		return ErrShutdown
	}
	return nil
}

// Shutdown deactivates all listeners and event queues of the SDK, then closes all endpoints and waits for them
// (dxfg_v4_system_shutdown). It is irreversible; a repeated call is allowed.
func Shutdown() error {
	shutdownStarted.Store(true)
	return executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_system_shutdown(thread.ptr))
	})
}

// CloseAllAndAwaitTermination closes all endpoints of the SDK, the default ones included, and waits for them
// (dxfg_v4_system_close_all_and_await_termination). It does not stop the listeners.
func CloseAllAndAwaitTermination() error {
	return executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_system_close_all_and_await_termination(thread.ptr))
	})
}
