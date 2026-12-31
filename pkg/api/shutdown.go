// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api

import "github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"

// ErrShutdown is returned after [Shutdown] by the calls that would give the SDK a new Go callback: creating an
// endpoint (it has a connection state listener), adding an event, subscription change or message connector listener,
// creating an event queue or a login handler, setting a log listener and the like. The SDK never calls a listener
// created after its shutdown, so the Go API refuses it at once. Shutdown also cancels the requests of
// candlewebservice.HistoryEndpoint.GetTimeSeriesContext and ipf.InstrumentProfileRequest.Read: they return it, and so do
// the later ones. The other calls, closing and releasing the objects among them, work as before.
var ErrShutdown = native.ErrShutdown

// Shutdown stops the SDK at the end of a program: it deactivates all listeners and event queues, so that no listener
// is called after it returns and the polls of the queues report a closed queue, then closes all endpoints, the default
// ones and the Instrument Profile connections included, and waits until they terminate.
//
// Shutdown is irreversible: the SDK never calls the listeners created afterwards, so the Go API returns [ErrShutdown]
// for them and for new endpoints. A repeated call is allowed. The completion handlers of the promises are still
// called, and the function of a [LoginHandler] that started on its goroutine before may still be running. Close and
// release the objects as usual after it.
//
// Shutdown blocks until the endpoints terminate. Do not call it from a listener, an event handler or another callback
// of the SDK, and not while holding a lock that such a callback takes: it may deadlock.
func Shutdown() error {
	return native.Shutdown()
}

// CloseAllAndAwaitTermination closes all endpoints, the default ones and the Instrument Profile connections included,
// and waits until they terminate. Unlike [Shutdown], it does not stop the listeners: the listeners of the closed
// endpoints get no more events, but new endpoints and listeners work as usual. The closed objects still need to be
// closed or released as usual. It also cancels the running requests of
// candlewebservice.HistoryEndpoint.GetTimeSeriesContext and ipf.InstrumentProfileRequest.Read: they return
// [ErrPromiseCancelled], and the later ones work as usual.
//
// It blocks until the endpoints terminate. Do not call it from a listener, an event handler or another callback of the
// SDK, and not while holding a lock that such a callback takes: it may deadlock.
func CloseAllAndAwaitTermination() error {
	return native.CloseAllAndAwaitTermination()
}
