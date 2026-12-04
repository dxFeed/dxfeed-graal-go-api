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

// PollStatus is the result of a poll of an event queue that did not fail.
type PollStatus int

const (
	// PollEvents means that the poll returned events.
	PollEvents PollStatus = iota
	// PollNoEvents means that no events arrived before the timeout or the queue was woken up.
	PollNoEvents
	// PollClosed means that the queue is closed.
	PollClosed
)

// errEventQueueFreed is returned by the calls on a queue whose handle was freed.
var errEventQueueFreed = errors.New("native: the event queue is freed")

// EventQueueHandle holds a Java event queue of the SDK (dxfg_v4_event_queue.h).
type EventQueueHandle struct {
	self Handler
	// mapper converts the polled events with the symbol cache of the queue; concurrent polls take its lock in turn,
	// while converting only.
	mapper eventMapper
}

// NewBoundEventQueue creates a queue bound to the subscription: it receives the events of the subscription only and
// closes with it.
func NewBoundEventQueue(sub DXFeedSubscription) (*EventQueueHandle, error) {
	if err := checkNotShutdown(); err != nil {
		return nil, err
	}
	var ptr *C.dxfg_v4_event_queue_t
	err := executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_EventQueue_new(thread.ptr, sub.ptr, &ptr))
	})
	if err != nil {
		return nil, err
	}
	return &EventQueueHandle{self: NewJavaHandle(unsafe.Pointer(ptr)), mapper: newCachingEventMapper()}, nil
}

// NewSharedEventQueue creates a queue that subscriptions are attached to with a tag each.
func NewSharedEventQueue() (*EventQueueHandle, error) {
	if err := checkNotShutdown(); err != nil {
		return nil, err
	}
	var ptr *C.dxfg_v4_event_queue_t
	err := executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_EventQueue_create(thread.ptr, &ptr))
	})
	if err != nil {
		return nil, err
	}
	return &EventQueueHandle{self: NewJavaHandle(unsafe.Pointer(ptr)), mapper: newCachingEventMapper()}, nil
}

// Attach attaches the subscription to a shared queue with the tag.
func (q *EventQueueHandle) Attach(sub DXFeedSubscription, tag int64) error {
	ptr := q.ptr()
	if ptr == nil {
		return errEventQueueFreed
	}
	return executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_EventQueue_attach(thread.ptr, ptr, sub.ptr, C.int64_t(tag)))
	})
}

// Executor returns the executor of a shared queue, with a handle of its own.
func (q *EventQueueHandle) Executor() (*ExecutorHandle, error) {
	ptr := q.ptr()
	if ptr == nil {
		return nil, errEventQueueFreed
	}
	var executor *C.dxfg_v4_executor_t
	err := executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_EventQueue_getExecutor(thread.ptr, ptr, &executor))
	})
	if err != nil {
		return nil, err
	}
	return &ExecutorHandle{self: NewJavaHandle(unsafe.Pointer(executor))}, nil
}

// pollStatus maps the result of a poll; a failure takes the pending Java exception.
func pollStatus(thread *isolateThread, result C.int32_t) (PollStatus, error) {
	switch result {
	case C.DXFG_EVENT_QUEUE_NO_EVENTS:
		return PollNoEvents, nil
	case C.DXFG_EVENT_QUEUE_CLOSED:
		return PollClosed, nil
	}
	return PollEvents, checkStatus(thread, result)
}

// Poll waits up to timeoutMs milliseconds (negative: without bound, 0: not at all) for at most limit events (0: no
// limit) and returns them. Events without a Go mapper are skipped, so PollEvents may come with no events.
func (q *EventQueueHandle) Poll(timeoutMs int64, limit int32) ([]any, PollStatus, error) {
	ptr := q.ptr()
	if ptr == nil {
		return nil, PollClosed, errEventQueueFreed
	}
	var events []any
	status := PollEvents
	err := executeInIsolateThread(func(thread *isolateThread) error {
		var list *C.dxfg_v4_event_type_list
		var err error
		status, err = pollStatus(thread, C.dxfg_v4_EventQueue_poll(thread.ptr, ptr, C.int64_t(timeoutMs),
			C.int32_t(limit), &list))
		if err != nil || status != PollEvents || list == nil {
			return err
		}
		events = q.mapper.goEvents(list)
		return checkStatus(thread, C.dxfg_v4_event_type_list_release(thread.ptr, list))
	})
	return events, status, err
}

// TaggedEvent is an event of a shared queue with the tag of the subscription that delivered it.
type TaggedEvent struct {
	Tag   int64
	Event any
}

// PollTagged polls a shared queue as Poll does and returns each event with the tag of its subscription.
func (q *EventQueueHandle) PollTagged(timeoutMs int64, limit int32) ([]TaggedEvent, PollStatus, error) {
	ptr := q.ptr()
	if ptr == nil {
		return nil, PollClosed, errEventQueueFreed
	}
	var events []TaggedEvent
	status := PollEvents
	err := executeInIsolateThread(func(thread *isolateThread) error {
		var list *C.dxfg_v4_tagged_event_list
		var err error
		status, err = pollStatus(thread, C.dxfg_v4_EventQueue_pollTagged(thread.ptr, ptr, C.int64_t(timeoutMs),
			C.int32_t(limit), &list))
		if err != nil || status != PollEvents || list == nil {
			return err
		}
		events = q.mapper.goTaggedEvents(list)
		return checkStatus(thread, C.dxfg_v4_tagged_event_list_release(thread.ptr, list))
	})
	return events, status, err
}

// WakeUp ends the poll in progress, or the next one, with PollNoEvents.
func (q *EventQueueHandle) WakeUp() error {
	ptr := q.ptr()
	if ptr == nil {
		return errEventQueueFreed
	}
	return executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_EventQueue_wakeUp(thread.ptr, ptr))
	})
}

// Close closes the queue; the polls in progress end with PollClosed. It does not free the handle.
func (q *EventQueueHandle) Close() error {
	ptr := q.ptr()
	if ptr == nil {
		return nil
	}
	return executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_EventQueue_close(thread.ptr, ptr))
	})
}

// DroppedEvents returns the number of the events of the queue's subscriptions that were lost.
func (q *EventQueueHandle) DroppedEvents() (int64, error) {
	ptr := q.ptr()
	if ptr == nil {
		return 0, errEventQueueFreed
	}
	var dropped C.int64_t
	err := executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_EventQueue_getDroppedEvents(thread.ptr, ptr, &dropped))
	})
	return int64(dropped), err
}

// Free releases the handle; the release of the last handle of a queue and of its executor closes the queue.
func (q *EventQueueHandle) Free() error {
	if q == nil {
		return nil
	}
	return q.self.Free()
}

func (q *EventQueueHandle) ptr() *C.dxfg_v4_event_queue_t {
	if q == nil {
		return nil
	}
	return (*C.dxfg_v4_event_queue_t)(q.self.Ptr())
}
