// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
)

// ErrEventQueueClosed is returned by Poll of an event queue that is closed: by its Close, or, for an EventQueue, by
// the close of its subscription. Check it with errors.Is.
var ErrEventQueueClosed = errors.New("dxfeed: the event queue is closed")

// EventQueue receives the events of one subscription on the goroutine that polls it, without listeners: Poll waits
// for events and returns them, in the order of the SDK. Create it with NewEventQueue before the symbols are added to
// a subscription attached to a feed.
//
// Poll a queue from one goroutine at a time; the polls of a queue are serialized, and a snapshot of indexed or time
// series events is split between polls that run on several goroutines. The event listeners of the subscription are
// called by Poll, on the polling goroutine; do not poll the queue from such a listener, that poll fails.
//
// Until the next poll the SDK keeps the events in the buffers of the subscription, as it does for a listener that is
// slow to return: a newer event of a symbol may replace the older one, and an overflow drops the oldest events, which
// DroppedEvents counts.
//
// Close the queue when it is no longer needed: it is not closed by the garbage collector. Closing the subscription
// closes the queue as well, and Poll returns ErrEventQueueClosed then, but Close is still needed to release it.
type EventQueue struct {
	queue eventQueue
}

// NewEventQueue creates a queue bound to the subscription. The subscription must have no executor (see
// DXFeedSubscription.SetExecutor) and no queue; it gets the executor of the queue for the rest of its life. If the
// subscription is attached to a feed, it must have no symbols yet. A subscription that has symbols must get its event
// listeners before the queue: the SDK refuses a listener added after it.
func NewEventQueue(sub *DXFeedSubscription) (*EventQueue, error) {
	if err := checkQueueSubscription(sub); err != nil {
		return nil, err
	}
	h, err := native.NewBoundEventQueue(*sub.sub)
	if err != nil {
		return nil, err
	}
	return &EventQueue{queue: eventQueue{h: h}}, nil
}

// Poll waits for the events of the subscription and returns them. It stops retrieving after limit events (0: no
// limit); the limit does not split a batch of the SDK, so a poll may return more events. It waits up to the
// timeout, rounded up to whole milliseconds; a negative timeout waits without bound, and 0 does not wait. When no events
// arrive before the timeout or the queue is woken up (WakeUp), it returns no events and no error. When the queue is
// closed, it returns ErrEventQueueClosed. If the events cannot be converted or an event listener of the subscription
// fails, Poll fails, and the events it retrieved are dropped and counted (DroppedEvents).
func (q *EventQueue) Poll(timeout time.Duration, limit int) ([]any, error) {
	timeoutMs, limit32, err := pollArgs(timeout, limit)
	if err != nil {
		return nil, err
	}
	if !q.queue.enter() {
		return nil, ErrEventQueueClosed
	}
	defer q.queue.leave()
	events, status, err := q.queue.h.Poll(timeoutMs, limit32)
	return pollResult(events, status, err)
}

// WakeUp ends the poll in progress, or else the next poll, with no events and no error. It lets another goroutine
// stop a poll with a long timeout without closing the queue. It does nothing after Close.
func (q *EventQueue) WakeUp() error {
	return q.queue.wakeUp()
}

// DroppedEvents returns the number of the events of the subscription that were lost: those that the SDK dropped
// because of a buffer overflow as of the last poll, and those that the queue dropped itself (a batch that failed to
// convert or whose listener failed, the events of a closed queue). Compare it after each poll to detect a gap before
// the returned events. After Close it returns the number as of the Close.
func (q *EventQueue) DroppedEvents() (int64, error) {
	return q.queue.droppedEvents()
}

// Close closes the queue and releases it. A poll in progress returns ErrEventQueueClosed, and so does every later
// poll; the events still in the queue are dropped. The subscription keeps the executor of the closed queue, which runs
// its work at once without calling the event listeners. Close may be called from any goroutine, also from an event
// listener during a poll, and more than once.
func (q *EventQueue) Close() error {
	return q.queue.close()
}

// SharedEventQueue receives the events of several subscriptions on the goroutine that polls it, each event with the
// tag of its subscription, so that one goroutine serves many subscriptions. Its executor (Executor) runs the
// notifications of models, endpoints and subscriptions in the polls as well.
//
// The rules of EventQueue apply: poll from one goroutine at a time, do not poll from a listener, and Close the queue
// when it is no longer needed.
type SharedEventQueue struct {
	queue eventQueue
}

// TaggedEvent is an event of a SharedEventQueue with the tag of the subscription that delivered it.
type TaggedEvent struct {
	// Tag is the tag given to SharedEventQueue.Attach for the subscription.
	Tag int64
	// Event is the event, of the same type that an event listener receives.
	Event any
}

// NewSharedEventQueue creates a shared queue with no subscriptions. It stays open until Close, also with nothing
// attached.
func NewSharedEventQueue() (*SharedEventQueue, error) {
	h, err := native.NewSharedEventQueue()
	if err != nil {
		return nil, err
	}
	return &SharedEventQueue{queue: eventQueue{h: h}}, nil
}

// Attach attaches the subscription to the queue with a tag that Poll returns with each of its events. The rules of
// NewEventQueue apply to the subscription: no executor and no queue, and no symbols yet if it is attached to a feed.
// The subscription leaves the queue when it closes; the events it delivered before stay in the queue.
func (q *SharedEventQueue) Attach(sub *DXFeedSubscription, tag int64) error {
	if err := checkQueueSubscription(sub); err != nil {
		return err
	}
	if !q.queue.enter() {
		return ErrEventQueueClosed
	}
	defer q.queue.leave()
	return q.queue.h.Attach(*sub.sub, tag)
}

// Executor returns the executor of the queue: the notifications posted to it run in the polls, on the polling
// goroutine. Give it to EndpointBuilder.WithExecutor, DXFeedSubscription.SetExecutor or the WithExecutor of the
// models, so that their listeners run in the polls, between the events of the attached subscriptions. A subscription
// with this executor is not attached: its events reach its listeners, not the result of Poll.
//
// DXEndpoint.CloseAndAwaitTermination of an endpoint with this executor, or of the endpoint of a subscription with it,
// and DXFeed.DetachSubscriptionAndClear of such a subscription wait until a poll runs their pending work or the queue
// is closed: do not call them on the polling goroutine.
//
// Each call returns a new executor; close it when nothing is built with it anymore. After the queue is closed, the
// executor runs the posted work at once, without calling the listeners of the application. ProcessAllPendingTasks of
// an InPlaceExecutor does not apply to it.
func (q *SharedEventQueue) Executor() (*EventQueueExecutor, error) {
	if !q.queue.enter() {
		return nil, ErrEventQueueClosed
	}
	defer q.queue.leave()
	h, err := q.queue.h.Executor()
	if err != nil {
		return nil, err
	}
	return &EventQueueExecutor{h: h}, nil
}

// Poll polls the queue as EventQueue.Poll does and returns each event with the tag of its subscription. The
// listeners of the models and the subscriptions on the queue's executor run in the poll too; a poll in which only they
// ran returns no events.
func (q *SharedEventQueue) Poll(timeout time.Duration, limit int) ([]TaggedEvent, error) {
	timeoutMs, limit32, err := pollArgs(timeout, limit)
	if err != nil {
		return nil, err
	}
	if !q.queue.enter() {
		return nil, ErrEventQueueClosed
	}
	defer q.queue.leave()
	tagged, status, err := q.queue.h.PollTagged(timeoutMs, limit32)
	if err != nil {
		return nil, err
	}
	if status == native.PollClosed {
		return nil, ErrEventQueueClosed
	}
	if len(tagged) == 0 {
		return nil, nil
	}
	events := make([]TaggedEvent, len(tagged))
	for i, e := range tagged {
		events[i] = TaggedEvent{Tag: e.Tag, Event: e.Event}
	}
	return events, nil
}

// WakeUp ends the poll in progress, or else the next poll, with no events and no error. It does nothing after Close.
func (q *SharedEventQueue) WakeUp() error {
	return q.queue.wakeUp()
}

// DroppedEvents returns the number of the events of the attached subscriptions that were lost, as
// EventQueue.DroppedEvents does. The events that the models drop are not counted.
func (q *SharedEventQueue) DroppedEvents() (int64, error) {
	return q.queue.droppedEvents()
}

// Close closes the queue and releases it, as EventQueue.Close does. The work of the models, endpoints and
// subscriptions on its executor runs at once from then on, without calling the listeners of the application.
func (q *SharedEventQueue) Close() error {
	return q.queue.close()
}

// EventQueueExecutor is the executor of a SharedEventQueue; see SharedEventQueue.Executor.
type EventQueueExecutor struct {
	h *native.ExecutorHandle
}

var _ Executor = (*EventQueueExecutor)(nil)

// Close releases the executor's handle; what was built with the executor keeps using it.
func (e *EventQueueExecutor) Close() error {
	return e.h.Free()
}

func (e *EventQueueExecutor) handle() *native.ExecutorHandle {
	if e == nil {
		return nil
	}
	return e.h
}

// eventQueue keeps the handle of a queue valid while a call uses it. Close does not wait for the calls in progress:
// an event listener that runs inside a poll may close the queue, so the last call to finish releases the handle.
type eventQueue struct {
	h        *native.EventQueueHandle
	mu       sync.Mutex // guards the fields below; never held during a call of the SDK
	inFlight int
	closed   bool
	closing  bool  // Close has marked the queue closed but has not stored dropped yet
	dropped  int64 // the number of the dropped events as of Close
}

// enter registers a call that uses the handle; it returns false after Close.
func (q *eventQueue) enter() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return false
	}
	q.inFlight++
	return true
}

// leave ends a call; the last one after Close releases the handle.
func (q *eventQueue) leave() {
	q.mu.Lock()
	q.inFlight--
	free := q.closed && q.inFlight == 0
	q.mu.Unlock()
	if free {
		_ = q.h.Free()
	}
}

func (q *eventQueue) wakeUp() error {
	if !q.enter() {
		return nil
	}
	defer q.leave()
	return q.h.WakeUp()
}

func (q *eventQueue) droppedEvents() (int64, error) {
	q.mu.Lock()
	if q.closed && !q.closing {
		defer q.mu.Unlock()
		return q.dropped, nil
	}
	// While Close runs, the handle is alive (Close is in flight), so the SDK still has the number.
	q.inFlight++
	q.mu.Unlock()
	defer q.leave()
	return q.h.DroppedEvents()
}

func (q *eventQueue) close() error {
	q.mu.Lock()
	if q.closed {
		q.mu.Unlock()
		return nil
	}
	// Close counts as a call, so the handle outlives it even if the polls in progress end first.
	q.closed = true
	q.closing = true
	q.inFlight++
	q.mu.Unlock()
	defer q.leave()
	err := q.h.Close()
	dropped, droppedErr := q.h.DroppedEvents()
	q.mu.Lock()
	if droppedErr == nil {
		q.dropped = dropped
	}
	q.closing = false
	q.mu.Unlock()
	return err
}

// checkQueueSubscription checks the subscription of a queue on the Go side.
func checkQueueSubscription(sub *DXFeedSubscription) error {
	if sub == nil || sub.sub == nil {
		return errors.New("dxfeed: the subscription of the event queue is nil")
	}
	if sub.closed.Load() {
		return errors.New("dxfeed: the subscription of the event queue is closed")
	}
	return nil
}

// pollArgs converts the timeout and the limit of a poll for the SDK.
func pollArgs(timeout time.Duration, limit int) (int64, int32, error) {
	if limit < 0 {
		return 0, 0, fmt.Errorf("dxfeed: the poll limit %d is negative", limit)
	}
	limit32 := int32(math.MaxInt32)
	if limit < math.MaxInt32 {
		limit32 = int32(limit)
	}
	switch {
	case timeout < 0:
		return -1, limit32, nil
	case timeout == 0:
		return 0, limit32, nil
	}
	ms := int64(timeout / time.Millisecond)
	if timeout%time.Millisecond != 0 {
		ms++
	}
	return ms, limit32, nil
}

// pollResult maps the result of a poll of a bound queue.
func pollResult(events []any, status native.PollStatus, err error) ([]any, error) {
	if err != nil {
		return nil, err
	}
	if status == native.PollClosed {
		return nil, ErrEventQueueClosed
	}
	if len(events) == 0 {
		return nil, nil
	}
	return events, nil
}
