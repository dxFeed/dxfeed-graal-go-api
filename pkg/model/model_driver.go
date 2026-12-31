// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package model

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/apibridge"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
)

// modelDriver runs a model of the SDK on a goroutine of its own: the model gets a private event queue as its executor,
// the driver polls the queue, so the SDK runs the work of the model and calls its listener there, and the methods of
// the model called on other goroutines pass their work to the driver and wait for it.
type modelDriver struct {
	queue    *api.SharedEventQueue
	executor *api.EventQueueExecutor

	closedErr  error        // the error of the methods after Close
	closeModel func() error // closes the native model; it stops calling the listener
	freeModel  func() error // releases the native model
	onCleanup  func()       // drops the listeners of the model

	driver atomic.Int64  // the goroutine id of the driver
	done   chan struct{} // closed when the driver exits
	closed atomic.Bool

	opsMu   sync.Mutex
	ops     []modelOp
	stopped bool // the driver takes no more operations; guarded by opsMu

	handleMu    sync.RWMutex // Attach and Detach hold it for reading, freeing the handle for writing
	cleanupOnce sync.Once
	cleanupErr  error
}

type modelOp struct {
	f    func() error
	done chan error
}

// start creates the queue of the model, sets it as the executor with setExecutor and starts the driver. On an error it
// releases the queue and the native model.
func (d *modelDriver) start(closedErr error, setExecutor func(*native.ExecutorHandle) error,
	closeModel, freeModel func() error, onCleanup func()) error {
	d.closedErr, d.closeModel, d.freeModel, d.onCleanup = closedErr, closeModel, freeModel, onCleanup
	d.done = make(chan struct{})
	fail := func(err error) error {
		errs := []error{err, freeModel()}
		if d.executor != nil {
			errs = append(errs, d.executor.Close())
		}
		if d.queue != nil {
			errs = append(errs, d.queue.Close())
		}
		return errors.Join(errs...)
	}
	var err error
	if d.queue, err = api.NewSharedEventQueue(); err != nil {
		return fail(err)
	}
	if d.executor, err = d.queue.Executor(); err != nil {
		return fail(err)
	}
	if err = setExecutor(apibridge.ExecutorHandle(d.executor)); err != nil {
		return fail(err)
	}
	started := make(chan struct{})
	go d.drive(started)
	<-started
	return nil
}

// drive runs the work of the model and the operations of the other goroutines until the queue is closed.
func (d *modelDriver) drive(started chan<- struct{}) {
	d.driver.Store(goroutineID())
	close(started)
	defer close(d.done)
	for {
		// A poll ends when the work of the model has run, on WakeUp and on Close; other errors leave the queue open.
		_, err := d.queue.Poll(-1, 0)
		d.runOps()
		if errors.Is(err, api.ErrEventQueueClosed) {
			break
		}
		if err != nil {
			// Do not spin on an error that repeats.
			time.Sleep(10 * time.Millisecond)
		}
	}
	d.opsMu.Lock()
	d.stopped = true
	ops := d.ops
	d.ops = nil
	d.opsMu.Unlock()
	for _, op := range ops {
		op.done <- d.stoppedErr()
	}
	if d.closed.Load() {
		d.cleanup()
	}
}

func (d *modelDriver) runOps() {
	d.opsMu.Lock()
	ops := d.ops
	d.ops = nil
	d.opsMu.Unlock()
	for _, op := range ops {
		op.done <- op.f()
	}
}

// stoppedErr is the error of an operation that the driver no longer runs.
func (d *modelDriver) stoppedErr() error {
	if !d.closed.Load() && native.IsShutdown() {
		return api.ErrShutdown
	}
	return d.closedErr
}

// do runs f on the driver: at once on the driver itself, else by passing it there and waiting for it.
func (d *modelDriver) do(f func() error) error {
	if d.closed.Load() {
		return d.closedErr
	}
	if goroutineID() == d.driver.Load() {
		return f()
	}
	op := modelOp{f: f, done: make(chan error, 1)}
	d.opsMu.Lock()
	if d.stopped {
		d.opsMu.Unlock()
		return d.stoppedErr()
	}
	d.ops = append(d.ops, op)
	d.opsMu.Unlock()
	if err := d.queue.WakeUp(); err != nil && d.withdraw(op) {
		return err
	}
	return <-op.done
}

// withdraw removes an operation that the driver has not taken yet; it reports whether it did.
func (d *modelDriver) withdraw(op modelOp) bool {
	d.opsMu.Lock()
	defer d.opsMu.Unlock()
	for i, o := range d.ops {
		if o.done == op.done {
			d.ops = append(d.ops[:i:i], d.ops[i+1:]...)
			return true
		}
	}
	return false
}

// withFeed calls f with the handle of the feed while the native model cannot be freed.
func (d *modelDriver) withFeed(feed *api.DXFeed, f func(*native.DXFeedHandle) error) error {
	h := apibridge.FeedHandle(feed)
	if h == nil {
		return errors.New("model: the feed is nil")
	}
	d.handleMu.RLock()
	defer d.handleMu.RUnlock()
	if d.closed.Load() {
		return d.closedErr
	}
	return f(h)
}

// close closes the model and releases it; see OrderBookModel.Close.
func (d *modelDriver) close() error {
	onDriver := goroutineID() == d.driver.Load()
	if !d.closed.CompareAndSwap(false, true) {
		if !onDriver {
			// Another Close is in progress: wait for it, so no listener is called after this one returns either.
			<-d.done
			d.cleanup()
		}
		return nil
	}
	// The read lock keeps the handle from being freed by the driver, which exits on its own after api.Shutdown.
	d.handleMu.RLock()
	err := d.closeModel()
	d.handleMu.RUnlock()
	err = errors.Join(err, d.queue.Close())
	if onDriver {
		// In a listener: the driver releases the model once the listener returns.
		return err
	}
	<-d.done
	d.cleanup()
	return errors.Join(err, d.cleanupErr)
}

// cleanup releases the native model and the executor once the driver has exited.
func (d *modelDriver) cleanup() {
	d.cleanupOnce.Do(func() {
		d.handleMu.Lock()
		defer d.handleMu.Unlock()
		d.onCleanup()
		d.cleanupErr = errors.Join(d.freeModel(), d.executor.Close())
	})
}
