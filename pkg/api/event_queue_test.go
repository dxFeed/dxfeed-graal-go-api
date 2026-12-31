// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
)

// pollTimeout bounds the polls that wait for published events.
const pollTimeout = 5 * time.Second

// newQueueSubscription creates a Quote subscription of a local hub that is closed at the end of the test.
func newQueueSubscription(t *testing.T, feed *DXFeed) *DXFeedSubscription {
	t.Helper()
	sub, err := feed.CreateSubscription(eventcodes.Quote)
	if err != nil {
		t.Fatalf("CreateSubscription: %v", err)
	}
	t.Cleanup(func() { _ = sub.Close() })
	return sub
}

// newBoundQueue creates a queue bound to sub, closed at the end of the test before the endpoint.
func newBoundQueue(t *testing.T, sub *DXFeedSubscription) *EventQueue {
	t.Helper()
	queue, err := NewEventQueue(sub)
	if err != nil {
		t.Fatalf("NewEventQueue: %v", err)
	}
	t.Cleanup(func() { _ = queue.Close() })
	return queue
}

func addSymbol(t *testing.T, sub *DXFeedSubscription, symbol string) {
	t.Helper()
	if err := sub.AddSymbol(osub.String(symbol)); err != nil {
		t.Fatalf("AddSymbol: %v", err)
	}
}

func publishQuotes(t *testing.T, publisher *DXPublisher, symbols ...string) {
	t.Helper()
	events := make([]any, len(symbols))
	for i, symbol := range symbols {
		events[i] = quote.NewQuote(symbol)
	}
	if err := publisher.Publish(events); err != nil {
		t.Fatalf("Publish: %v", err)
	}
}

// TestEventQueuePoll checks that a bound queue returns the published events and nothing on a timeout.
func TestEventQueuePoll(t *testing.T) {
	feed, publisher := newLocalHub(t)
	sub := newQueueSubscription(t, feed)
	queue := newBoundQueue(t, sub)
	addSymbol(t, sub, "QUEUE")

	start := time.Now()
	events, err := queue.Poll(0, 0)
	if err != nil || events != nil {
		t.Fatalf("Poll(0) = %v, %v; want nil, nil", events, err)
	}
	events, err = queue.Poll(150*time.Millisecond, 0)
	if err != nil || events != nil {
		t.Fatalf("Poll(150ms) = %v, %v; want nil, nil", events, err)
	}
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Errorf("Poll(150ms) returned after %v", elapsed)
	}

	publishQuotes(t, publisher, "QUEUE")
	events, err = queue.Poll(pollTimeout, 0)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("Poll returned %d events, want 1", len(events))
	}
	q, ok := events[0].(*quote.Quote)
	if !ok || q.EventSymbol() == nil || *q.EventSymbol() != "QUEUE" {
		t.Fatalf("Poll returned %#v, want the Quote of QUEUE", events[0])
	}
	if dropped, err := queue.DroppedEvents(); err != nil || dropped != 0 {
		t.Errorf("DroppedEvents = %d, %v; want 0, nil", dropped, err)
	}
}

// TestEventQueueLimit checks that a poll with a limit returns all events in the end (the limit stops the retrieval
// but does not split a batch of the SDK) and that a negative limit fails.
func TestEventQueueLimit(t *testing.T) {
	feed, publisher := newLocalHub(t)
	sub := newQueueSubscription(t, feed)
	queue := newBoundQueue(t, sub)
	if err := sub.AddSymbols(osub.String("A"), osub.String("B"), osub.String("C")); err != nil {
		t.Fatalf("AddSymbols: %v", err)
	}
	publishQuotes(t, publisher, "A", "B", "C")
	received := 0
	deadline := time.Now().Add(pollTimeout)
	for received < 3 && time.Now().Before(deadline) {
		events, err := queue.Poll(100*time.Millisecond, 1)
		if err != nil {
			t.Fatalf("Poll: %v", err)
		}
		received += len(events)
	}
	if received != 3 {
		t.Fatalf("the polls with the limit 1 returned %d events, want 3", received)
	}
	if _, err := queue.Poll(0, -1); err == nil {
		t.Error("Poll with a negative limit did not fail")
	}
}

// TestEventQueueWakeUp checks that WakeUp ends a poll without bound with no events.
func TestEventQueueWakeUp(t *testing.T) {
	feed, _ := newLocalHub(t)
	queue := newBoundQueue(t, newQueueSubscription(t, feed))
	done := make(chan error, 1)
	go func() {
		events, err := queue.Poll(-1, 0)
		if err == nil && events != nil {
			err = errors.New("events after WakeUp")
		}
		done <- err
	}()
	time.Sleep(100 * time.Millisecond)
	if err := queue.WakeUp(); err != nil {
		t.Fatalf("WakeUp: %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Poll after WakeUp: %v", err)
		}
	case <-time.After(pollTimeout):
		t.Fatal("WakeUp did not end the poll")
	}
}

// TestEventQueueClose checks that Close ends a poll in progress and the later polls with ErrEventQueueClosed.
func TestEventQueueClose(t *testing.T) {
	feed, _ := newLocalHub(t)
	queue := newBoundQueue(t, newQueueSubscription(t, feed))
	done := make(chan error, 1)
	go func() {
		_, err := queue.Poll(-1, 0)
		done <- err
	}()
	time.Sleep(100 * time.Millisecond)
	if err := queue.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrEventQueueClosed) {
			t.Fatalf("Poll during Close = %v, want ErrEventQueueClosed", err)
		}
	case <-time.After(pollTimeout):
		t.Fatal("Close did not end the poll")
	}
	if _, err := queue.Poll(0, 0); !errors.Is(err, ErrEventQueueClosed) {
		t.Errorf("Poll after Close = %v, want ErrEventQueueClosed", err)
	}
	if err := queue.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	if err := queue.WakeUp(); err != nil {
		t.Errorf("WakeUp after Close: %v", err)
	}
	if dropped, err := queue.DroppedEvents(); err != nil || dropped != 0 {
		t.Errorf("DroppedEvents after Close = %d, %v; want 0, nil", dropped, err)
	}
}

// TestEventQueueSubscriptionClose checks that closing the subscription closes a bound queue.
func TestEventQueueSubscriptionClose(t *testing.T) {
	feed, _ := newLocalHub(t)
	sub := newQueueSubscription(t, feed)
	queue := newBoundQueue(t, sub)
	if err := sub.Close(); err != nil {
		t.Fatalf("Close of the subscription: %v", err)
	}
	if _, err := queue.Poll(pollTimeout, 0); !errors.Is(err, ErrEventQueueClosed) {
		t.Fatalf("Poll = %v, want ErrEventQueueClosed", err)
	}
	if _, err := NewEventQueue(sub); err == nil {
		t.Error("NewEventQueue of a closed subscription did not fail")
	}
}

// closingListener closes its queue and wakes it from inside a poll.
type closingListener struct {
	queue  *EventQueue
	errors chan error
}

func (l *closingListener) Update([]any) {
	l.errors <- errors.Join(l.queue.WakeUp(), l.queue.Close())
	_, err := l.queue.DroppedEvents()
	l.errors <- err
}

// TestEventQueueCloseFromListener checks that a listener called by a poll may close the queue without a deadlock.
func TestEventQueueCloseFromListener(t *testing.T) {
	feed, publisher := newLocalHub(t)
	sub := newQueueSubscription(t, feed)
	listener := &closingListener{errors: make(chan error, 2)}
	if err := sub.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	queue := newBoundQueue(t, sub)
	listener.queue = queue
	addSymbol(t, sub, "CLOSE")
	publishQuotes(t, publisher, "CLOSE")
	done := make(chan error, 1)
	go func() {
		var err error
		for err == nil {
			_, err = queue.Poll(pollTimeout, 0)
		}
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, ErrEventQueueClosed) {
			t.Fatalf("Poll = %v, want ErrEventQueueClosed", err)
		}
	case <-time.After(2 * pollTimeout):
		t.Fatal("the poll did not end after the listener closed the queue")
	}
	for i := 0; i < 2; i++ {
		if err := <-listener.errors; err != nil {
			t.Errorf("a call of the listener: %v", err)
		}
	}
}

// TestEventQueueSubscriptionChecks checks the subscriptions that a queue refuses.
func TestEventQueueSubscriptionChecks(t *testing.T) {
	if _, err := NewEventQueue(nil); err == nil {
		t.Error("NewEventQueue(nil) did not fail")
	}
	feed, _ := newLocalHub(t)
	sub := newQueueSubscription(t, feed)
	executor, err := NewInPlaceExecutor()
	if err != nil {
		t.Fatalf("NewInPlaceExecutor: %v", err)
	}
	defer executor.Close()
	if err := sub.SetExecutor(executor); err != nil {
		t.Fatalf("SetExecutor: %v", err)
	}
	if _, err := NewEventQueue(sub); err == nil {
		t.Error("NewEventQueue of a subscription with an executor did not fail")
	}
	shared, err := NewSharedEventQueue()
	if err != nil {
		t.Fatalf("NewSharedEventQueue: %v", err)
	}
	defer shared.Close()
	if err := shared.Attach(sub, 1); err == nil {
		t.Error("Attach of a subscription with an executor did not fail")
	}
	bound := newQueueSubscription(t, feed)
	newBoundQueue(t, bound)
	if err := shared.Attach(bound, 2); err == nil {
		t.Error("Attach of a subscription with a queue did not fail")
	}
}

// TestSharedEventQueueTags checks that a shared queue returns each event with the tag of its subscription.
func TestSharedEventQueueTags(t *testing.T) {
	feed, publisher := newLocalHub(t)
	queue, err := NewSharedEventQueue()
	if err != nil {
		t.Fatalf("NewSharedEventQueue: %v", err)
	}
	t.Cleanup(func() { _ = queue.Close() })
	tags := map[string]int64{"ONE": 1, "TWO": 2}
	for symbol, tag := range tags {
		sub := newQueueSubscription(t, feed)
		if err := queue.Attach(sub, tag); err != nil {
			t.Fatalf("Attach: %v", err)
		}
		addSymbol(t, sub, symbol)
	}
	publishQuotes(t, publisher, "ONE", "TWO")
	received := map[string]int64{}
	deadline := time.Now().Add(pollTimeout)
	for len(received) < 2 && time.Now().Before(deadline) {
		events, err := queue.Poll(100*time.Millisecond, 0)
		if err != nil {
			t.Fatalf("Poll: %v", err)
		}
		for _, e := range events {
			received[*e.Event.(*quote.Quote).EventSymbol()] = e.Tag
		}
	}
	for symbol, tag := range tags {
		if received[symbol] != tag {
			t.Errorf("the event of %s came with the tag %d, want %d", symbol, received[symbol], tag)
		}
	}
	if err := queue.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := queue.Poll(0, 0); !errors.Is(err, ErrEventQueueClosed) {
		t.Errorf("Poll after Close = %v, want ErrEventQueueClosed", err)
	}
}

// pollingListener records whether it ran inside a poll of the test goroutine.
type pollingListener struct {
	polling *atomic.Bool
	calls   atomic.Int32
	outside atomic.Int32
}

func (l *pollingListener) Update(events []any) {
	l.calls.Add(1)
	if !l.polling.Load() {
		l.outside.Add(1)
	}
}

// TestSharedEventQueueExecutor checks that the executor of a shared queue runs the listeners of a subscription in the
// polls, and that such a subscription is not attached: its events do not reach the result of Poll.
func TestSharedEventQueueExecutor(t *testing.T) {
	feed, publisher := newLocalHub(t)
	queue, err := NewSharedEventQueue()
	if err != nil {
		t.Fatalf("NewSharedEventQueue: %v", err)
	}
	t.Cleanup(func() { _ = queue.Close() })
	executor, err := queue.Executor()
	if err != nil {
		t.Fatalf("Executor: %v", err)
	}
	t.Cleanup(func() { _ = executor.Close() })
	sub := newQueueSubscription(t, feed)
	if err := sub.SetExecutor(executor); err != nil {
		t.Fatalf("SetExecutor: %v", err)
	}
	var polling atomic.Bool
	listener := &pollingListener{polling: &polling}
	if err := sub.AddListener(listener); err != nil {
		t.Fatalf("AddListener: %v", err)
	}
	addSymbol(t, sub, "EXEC")
	publishQuotes(t, publisher, "EXEC")
	time.Sleep(200 * time.Millisecond)
	if calls := listener.calls.Load(); calls != 0 {
		t.Fatalf("the listener ran %d times before a poll", calls)
	}
	deadline := time.Now().Add(pollTimeout)
	for listener.calls.Load() == 0 && time.Now().Before(deadline) {
		polling.Store(true)
		events, err := queue.Poll(100*time.Millisecond, 0)
		polling.Store(false)
		if err != nil {
			t.Fatalf("Poll: %v", err)
		}
		if len(events) != 0 {
			t.Fatalf("Poll returned %d events of a subscription that is not attached", len(events))
		}
	}
	if listener.calls.Load() == 0 {
		t.Fatal("the listener did not run in the polls")
	}
	if outside := listener.outside.Load(); outside != 0 {
		t.Errorf("the listener ran %d times outside the polls", outside)
	}
}

// TestSharedEventQueueWakeUpAndClose checks that WakeUp and Close end a poll of a shared queue in progress, and that
// a closed shared queue refuses Attach and Executor.
func TestSharedEventQueueWakeUpAndClose(t *testing.T) {
	feed, _ := newLocalHub(t)
	queue, err := NewSharedEventQueue()
	if err != nil {
		t.Fatalf("NewSharedEventQueue: %v", err)
	}
	t.Cleanup(func() { _ = queue.Close() })
	poll := func() chan error {
		done := make(chan error, 1)
		go func() {
			events, err := queue.Poll(-1, 0)
			if err == nil && len(events) != 0 {
				err = errors.New("the poll returned events")
			}
			done <- err
		}()
		time.Sleep(100 * time.Millisecond)
		return done
	}
	wait := func(done chan error, action string) error {
		select {
		case err := <-done:
			return err
		case <-time.After(pollTimeout):
			t.Fatalf("%s did not end the poll", action)
			return nil
		}
	}

	done := poll()
	if err := queue.WakeUp(); err != nil {
		t.Fatalf("WakeUp: %v", err)
	}
	if err := wait(done, "WakeUp"); err != nil {
		t.Fatalf("Poll ended by WakeUp = %v, want no events and no error", err)
	}

	done = poll()
	if err := queue.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := wait(done, "Close"); !errors.Is(err, ErrEventQueueClosed) {
		t.Fatalf("Poll during Close = %v, want ErrEventQueueClosed", err)
	}
	if err := queue.Attach(newQueueSubscription(t, feed), 1); !errors.Is(err, ErrEventQueueClosed) {
		t.Errorf("Attach after Close = %v, want ErrEventQueueClosed", err)
	}
	if _, err := queue.Executor(); !errors.Is(err, ErrEventQueueClosed) {
		t.Errorf("Executor after Close = %v, want ErrEventQueueClosed", err)
	}
	if dropped, err := queue.DroppedEvents(); err != nil || dropped != 0 {
		t.Errorf("DroppedEvents after Close = %d, %v; want 0, nil", dropped, err)
	}
}

func TestPollArgs(t *testing.T) {
	tests := []struct {
		timeout time.Duration
		limit   int
		ms      int64
		limit32 int32
	}{
		{-time.Nanosecond, 0, -1, 0},
		{0, 1, 0, 1},
		{time.Nanosecond, 4096, 1, 4096},
		{100 * time.Millisecond, 1 << 40, 100, 1<<31 - 1},
		{1500 * time.Microsecond, 0, 2, 0},
	}
	for _, tt := range tests {
		ms, limit32, err := pollArgs(tt.timeout, tt.limit)
		if err != nil || ms != tt.ms || limit32 != tt.limit32 {
			t.Errorf("pollArgs(%v, %d) = %d, %d, %v; want %d, %d", tt.timeout, tt.limit, ms, limit32, err, tt.ms,
				tt.limit32)
		}
	}
}
