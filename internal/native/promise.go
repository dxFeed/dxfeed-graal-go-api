// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
#include <stdlib.h>
extern void OnPromiseDone(graal_isolatethread_t *thread, dxfg_promise_t *promise, void *user_data);
*/
import "C"
import (
	"context"
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	goevents "github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
)

// ErrPromiseCancelled is the error of a promise that was cancelled.
var ErrPromiseCancelled = errors.New("dxfeed: the promise is cancelled")

// promiseKind tells how the result of a promise is read.
type promiseKind int

const (
	// promiseOfEvent is a promise of one event (dxfg_v4_promise_event_t).
	promiseOfEvent promiseKind = iota
	// promiseOfEvents is a promise of a list of events (dxfg_v4_promise_events_t).
	promiseOfEvents
	// promiseOfProfiles is a promise of a list of profiles (dxfg_v4_promise_instrument_profiles_t). Its result is the
	// native list, which the caller releases.
	promiseOfProfiles
)

// promiseOwner releases the native memory of one or more promises once all of them are done: a handle of its own, or
// the list that holds the handles of several promises.
type promiseOwner struct {
	pending  atomic.Int32
	promises []*PromiseHandle
	release  func(thread *isolateThread) error
}

// done counts a done promise and releases the memory after the last one.
func (o *promiseOwner) done() {
	if o.pending.Add(-1) != 0 {
		return
	}
	// The SDK needs the promise until the handler returns, so the release runs after it, on another goroutine. It
	// waits for the running Cancel calls, and later ones do nothing.
	go func() {
		for _, p := range o.promises {
			p.mu.Lock()
			p.released = true
			p.mu.Unlock()
		}
		if err := executeInIsolateThread(o.release); err != nil {
			log.Printf("dxfeed: release a promise: %v", err)
		}
	}()
}

// promiseSet holds the pending promises of a feed, so that closing the endpoint cancels them: the SDK cancels them too,
// but its executor is shut down by then and their handlers are never called.
type promiseSet struct {
	mu      sync.Mutex
	pending map[*PromiseHandle]struct{}
	closed  bool
}

// add adds the promises; it reports false, adding nothing, when the endpoint is closed.
func (s *promiseSet) add(promises []*PromiseHandle) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	if s.pending == nil {
		s.pending = make(map[*PromiseHandle]struct{})
	}
	for _, p := range promises {
		s.pending[p] = struct{}{}
	}
	return true
}

func (s *promiseSet) remove(p *PromiseHandle) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pending, p)
}

// close cancels the pending promises; later promises are cancelled at once.
func (s *promiseSet) close() {
	s.mu.Lock()
	s.closed = true
	pending := s.pending
	s.pending = nil
	s.mu.Unlock()
	for p := range pending {
		p.finishCancelled()
	}
}

// PromiseHandle is a native promise of the result of a feed request. The result is read once, when the promise is
// done; after that the native promise is released.
type PromiseHandle struct {
	ptr   *C.dxfg_v4_promise_t
	kind  promiseKind
	owner *promiseOwner
	set   *promiseSet

	// finished is set by the first of the handler, a failed start and the closing of the endpoint; only that one
	// finishes the promise. The handler that comes later touches nothing: the memory may be released by then.
	finished atomic.Bool

	// mu guards the calls to the native promise against its release; released is set under it. The handler never
	// takes it, so Cancel may hold it while the SDK runs the handler.
	mu       sync.Mutex
	released bool

	done      chan struct{}
	result    interface{}
	err       error
	cancelled bool
}

//export OnPromiseDone
func OnPromiseDone(thread *C.graal_isolatethread_t, _ *C.dxfg_promise_t, userData unsafe.Pointer) {
	defer recoverCallback("promise handler")
	p, ok := Restore(userData).(*PromiseHandle)
	Unref(userData)
	if !ok || !p.claim() {
		return
	}
	p.complete(&isolateThread{ptr: thread})
}

// claim reports whether the caller is the one to finish the promise.
func (p *PromiseHandle) claim() bool {
	if !p.finished.CompareAndSwap(false, true) {
		return false
	}
	p.set.remove(p)
	return true
}

// finish marks the claimed promise done with the error and lets the owner release the memory.
func (p *PromiseHandle) finish(err error) {
	p.err = err
	close(p.done)
	p.owner.done()
}

// finishCancelled finishes the promise as cancelled unless it is finished already. A handler that the SDK never calls
// keeps its user data saved: freeing it is not safe while the handler may still come.
func (p *PromiseHandle) finishCancelled() {
	if p.claim() {
		p.cancelled = true
		p.finish(ErrPromiseCancelled)
	}
}

// complete reads the outcome of the claimed promise, marks it done and lets the owner release the memory.
func (p *PromiseHandle) complete(thread *isolateThread) {
	defer p.owner.done()
	defer close(p.done)
	var hasResult C.int32_t
	if err := checkStatus(thread, C.dxfg_v4_Promise_hasResult(thread.ptr, p.ptr, &hasResult)); err != nil {
		p.err = err
		return
	}
	if hasResult != 0 {
		p.result, p.err = p.takeResult(thread)
		return
	}
	var cancelled C.int32_t
	if err := checkStatus(thread, C.dxfg_v4_Promise_isCancelled(thread.ptr, p.ptr, &cancelled)); err != nil {
		p.err = err
		return
	}
	if cancelled != 0 {
		p.cancelled = true
		p.err = ErrPromiseCancelled
		return
	}
	p.err = p.takeException(thread)
}

func (p *PromiseHandle) takeResult(thread *isolateThread) (interface{}, error) {
	switch p.kind {
	case promiseOfEvent:
		var event *C.dxfg_v4_event_type_t
		if err := checkStatus(thread, C.dxfg_v4_Promise_EventType_getResult(thread.ptr,
			(*C.dxfg_v4_promise_event_t)(unsafe.Pointer(p.ptr)), &event)); err != nil {
			return nil, err
		}
		return takeEvent(thread, event)
	case promiseOfProfiles:
		var list *C.dxfg_v4_instrument_profile_list
		if err := checkStatus(thread, C.dxfg_v4_Promise_List_InstrumentProfile_getResult(thread.ptr,
			(*C.dxfg_v4_promise_instrument_profiles_t)(unsafe.Pointer(p.ptr)), &list)); err != nil {
			return nil, err
		}
		return list, nil
	default:
		var list *C.dxfg_v4_event_type_list
		if err := checkStatus(thread, C.dxfg_v4_Promise_List_EventType_getResult(thread.ptr,
			(*C.dxfg_v4_promise_events_t)(unsafe.Pointer(p.ptr)), &list)); err != nil {
			return nil, err
		}
		return takeEvents(thread, list)
	}
}

func (p *PromiseHandle) takeException(thread *isolateThread) error {
	var exception *C.dxfg_v4_exception_t
	if err := checkStatus(thread, C.dxfg_v4_Promise_getException(thread.ptr, p.ptr, &exception)); err != nil {
		return err
	}
	if exception == nil {
		return errors.New("native: the promise is done without a result or an exception")
	}
	defer C.dxfg_v4_Exception_release(thread.ptr, exception)
	return javaError(exception)
}

// Done returns a channel that is closed when the promise is done.
func (p *PromiseHandle) Done() <-chan struct{} {
	return p.done
}

// Result returns the result of a done promise: an event (or nil) for a promise of an event, a non-nil list of events
// for a promise of a list. It must be called after Done is closed.
func (p *PromiseHandle) Result() (interface{}, error) {
	return p.result, p.err
}

// await waits until the promise is done and returns its result. When the context is done first, it cancels the promise
// and returns the error of the context; an outcome that is there at the same moment wins. A promise that the shutdown
// of the SDK cancelled returns ErrShutdown.
func (p *PromiseHandle) await(ctx context.Context) (interface{}, error) {
	if IsShutdown() {
		// The request may have started after the shutdown cancelled the others: nothing else would end it.
		if err := p.Cancel(); err != nil {
			log.Printf("dxfeed: cancel a request: %v", err)
		}
	}
	select {
	case <-p.done:
		return p.requestResult()
	case <-ctx.Done():
	}
	select {
	case <-p.done:
		return p.requestResult()
	default:
	}
	if err := p.Cancel(); err != nil {
		log.Printf("dxfeed: cancel a request: %v", err)
	}
	return nil, ctx.Err()
}

func (p *PromiseHandle) requestResult() (interface{}, error) {
	if p.cancelled && IsShutdown() {
		return nil, ErrShutdown
	}
	return p.Result()
}

// IsCancelled reports whether a done promise was cancelled. It must be called after Done is closed.
func (p *PromiseHandle) IsCancelled() bool {
	return p.cancelled
}

// Cancel cancels the promise; it does nothing if the promise is done.
func (p *PromiseHandle) Cancel() error {
	return executeInIsolateThread(p.cancel)
}

// cancel cancels the promise on the given isolate thread unless it is finished or its memory is released. The lock
// keeps the release away from the native call.
func (p *PromiseHandle) cancel(thread *isolateThread) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.released || p.finished.Load() {
		return nil
	}
	return checkStatus(thread, C.dxfg_v4_Promise_cancel(thread.ptr, p.ptr))
}

// whenDone adds the handler unless the promise is finished or released already, which the closing of the endpoint
// does. The lock keeps the release away from the native call; a handler run here takes no lock.
func (p *PromiseHandle) whenDone(thread *isolateThread, userData unsafe.Pointer) (status C.int32_t, skipped bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.released || p.finished.Load() {
		return 0, true
	}
	return C.dxfg_v4_Promise_whenDone(thread.ptr, p.ptr, (*[0]byte)(C.OnPromiseDone), userData), false
}

// newPromises wraps the native promises that owner releases, adds them to the pending promises of the feed and adds the
// handler to each of them. On an error the promises that got no handler fail with it, so that the owner still releases
// the memory. When the endpoint is closed, the promises are cancelled at once.
func newPromises(thread *isolateThread, set *promiseSet, ptrs []*C.dxfg_v4_promise_t, kind promiseKind,
	release func(thread *isolateThread) error) ([]*PromiseHandle, error) {
	owner := &promiseOwner{release: release}
	if len(ptrs) == 0 {
		owner.pending.Store(1)
		owner.done()
		return []*PromiseHandle{}, nil
	}
	owner.pending.Store(int32(len(ptrs)))
	promises := make([]*PromiseHandle, len(ptrs))
	for i, ptr := range ptrs {
		promises[i] = &PromiseHandle{ptr: ptr, kind: kind, owner: owner, set: set, done: make(chan struct{})}
	}
	owner.promises = promises
	if !set.add(promises) {
		for _, p := range promises {
			p.finishCancelled()
		}
		return promises, nil
	}
	for i, p := range promises {
		userData := Save(p)
		status, skipped := p.whenDone(thread, userData)
		if skipped {
			// The endpoint was closed meanwhile: the promise is cancelled and may be released.
			Unref(userData)
			continue
		}
		if err := checkStatus(thread, status); err != nil {
			Unref(userData)
			// The promises with a handler are cancelled first, so that their handlers run. The promises without a
			// handler are still pending for the owner then, so it cannot release the memory under the cancel calls;
			// they are done after them, failed with the error.
			for _, started := range promises[:i] {
				_ = started.cancel(thread)
			}
			for _, rest := range promises[i:] {
				if rest.claim() {
					rest.finish(err)
				}
			}
			return nil, err
		}
	}
	return promises, nil
}

// newPromise wraps one native promise whose handle is released on its own.
func newPromise(thread *isolateThread, set *promiseSet, ptr *C.dxfg_v4_promise_t,
	kind promiseKind) (*PromiseHandle, error) {
	release := func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_JavaObjectHandler_release(thread.ptr,
			(*C.dxfg_v4_java_object_handler)(unsafe.Pointer(ptr))))
	}
	promises, err := newPromises(thread, set, []*C.dxfg_v4_promise_t{ptr}, kind, release)
	if err != nil {
		return nil, err
	}
	return promises[0], nil
}

// GetLastEventPromise requests the last event of the class for the symbol.
func (f *DXFeedHandle) GetLastEventPromise(eventType int32, symbol osub.Symbol) (*PromiseHandle, error) {
	if err := checkEventType("request the last event", eventType); err != nil {
		return nil, err
	}
	var result *PromiseHandle
	err := withCSymbol(symbol, func(cSymbol *C.dxfg_v4_symbol_t) error {
		return executeInIsolateThread(func(thread *isolateThread) error {
			var ptr *C.dxfg_v4_promise_event_t
			if err := checkStatus(thread, C.dxfg_v4_DXFeed_getLastEventPromise(thread.ptr, f.ptr(),
				C.dxfg_v4_event_clazz_t(eventType), cSymbol, &ptr)); err != nil {
				return err
			}
			var err error
			result, err = newPromise(thread, &f.promises, &ptr.handler, promiseOfEvent)
			return err
		})
	})
	return result, err
}

// GetLastEventsPromises requests the last events of the class for the symbols, one promise per symbol in the order
// of the symbols.
func (f *DXFeedHandle) GetLastEventsPromises(eventType int32, symbols []osub.Symbol) ([]*PromiseHandle, error) {
	if err := checkEventType("request the last events", eventType); err != nil {
		return nil, err
	}
	cSymbols, err := newCSymbolList(symbols)
	if err != nil {
		return nil, err
	}
	defer freeCSymbolList(cSymbols)
	var result []*PromiseHandle
	err = executeInIsolateThread(func(thread *isolateThread) error {
		var list *C.dxfg_v4_promise_list
		if err := checkStatus(thread, C.dxfg_v4_DXFeed_getLastEventsPromises(thread.ptr, f.ptr(),
			C.dxfg_v4_event_clazz_t(eventType), cSymbols, &list)); err != nil {
			return err
		}
		release := func(thread *isolateThread) error {
			return checkStatus(thread, C.dxfg_v4_promise_list_release(thread.ptr, list))
		}
		var ptrs []*C.dxfg_v4_promise_t
		if list != nil && list.list.size > 0 {
			for _, h := range unsafe.Slice(list.list.elements, int(list.list.size)) {
				ptrs = append(ptrs, (*C.dxfg_v4_promise_t)(unsafe.Pointer(h)))
			}
		}
		var err error
		result, err = newPromises(thread, &f.promises, ptrs, promiseOfEvent, release)
		return err
	})
	return result, err
}

// GetIndexedEventsPromise requests the indexed events of the class for the symbol and the source.
func (f *DXFeedHandle) GetIndexedEventsPromise(eventType int32, symbol osub.Symbol,
	source goevents.IndexedEventSourceInterface) (*PromiseHandle, error) {
	if err := checkEventType("request the indexed events", eventType); err != nil {
		return nil, err
	}
	if _, ok := symbol.(*osub.IndexedEventSubscriptionSymbol); ok {
		return nil, errors.New("cannot request the indexed events: the symbol must not be an indexed event " +
			"subscription symbol")
	}
	cSource, err := newCIndexedEventSource(source)
	if err != nil {
		return nil, err
	}
	defer freeCIndexedEventSource(cSource)
	var result *PromiseHandle
	err = withCSymbol(symbol, func(cSymbol *C.dxfg_v4_symbol_t) error {
		return executeInIsolateThread(func(thread *isolateThread) error {
			var ptr *C.dxfg_v4_promise_events_t
			if err := checkStatus(thread, C.dxfg_v4_DXFeed_getIndexedEventsPromise(thread.ptr, f.ptr(),
				C.dxfg_v4_event_clazz_t(eventType), cSymbol, cSource, &ptr)); err != nil {
				return err
			}
			var err error
			result, err = newPromise(thread, &f.promises, &ptr.base, promiseOfEvents)
			return err
		})
	})
	return result, err
}

// GetTimeSeriesPromise requests the time series events of the class for the symbol from fromTime to toTime
// (inclusive, milliseconds since the epoch).
func (f *DXFeedHandle) GetTimeSeriesPromise(eventType int32, symbol osub.Symbol, fromTime,
	toTime int64) (*PromiseHandle, error) {
	if err := checkEventType("request the time series", eventType); err != nil {
		return nil, err
	}
	if _, ok := symbol.(*osub.TimeSeriesSubscriptionSymbol); ok {
		return nil, errors.New("cannot request the time series: the symbol must not be a time series subscription " +
			"symbol")
	}
	var result *PromiseHandle
	err := withCSymbol(symbol, func(cSymbol *C.dxfg_v4_symbol_t) error {
		return executeInIsolateThread(func(thread *isolateThread) error {
			var ptr *C.dxfg_v4_promise_events_t
			if err := checkStatus(thread, C.dxfg_v4_DXFeed_getTimeSeriesPromise(thread.ptr, f.ptr(),
				C.dxfg_v4_event_clazz_t(eventType), cSymbol, C.int64_t(fromTime), C.int64_t(toTime),
				&ptr)); err != nil {
				return err
			}
			var err error
			result, err = newPromise(thread, &f.promises, &ptr.base, promiseOfEvents)
			return err
		})
	})
	return result, err
}
