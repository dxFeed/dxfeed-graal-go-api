// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api_test

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/common"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
)

// shutdownChild names the child test that a shutdown test runs in a new process: the shutdown is irreversible and
// closes the endpoints of the whole process, those of the other tests among them.
const shutdownChild = "DXFEED_GO_TEST_SHUTDOWN"

const (
	shutdownSymbol = "SHUTDOWN-TEST"
	shutdownWait   = 30 * time.Second
)

// TestShutdownChild runs only as the child process of the tests below.
func TestShutdownChild(t *testing.T) {
	switch os.Getenv(shutdownChild) {
	case "":
		t.Skip("runs only as a child process")
	case "shutdown":
		testShutdown(t)
	case "close-all":
		testCloseAll(t)
	default:
		t.Fatalf("unknown mode %q", os.Getenv(shutdownChild))
	}
}

func runShutdownChild(t *testing.T, mode string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestShutdownChild$", "-test.v")
	cmd.Env = append(os.Environ(), shutdownChild+"="+mode)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: TestShutdownChild") {
		t.Fatalf("child %q failed: %v\n%s", mode, err, out)
	}
}

// TestShutdown checks that Shutdown waits for a listener call in progress, calls no listener afterwards, closes the
// event queues and the endpoints, and that the Go API refuses new callbacks after it.
func TestShutdown(t *testing.T) {
	runShutdownChild(t, "shutdown")
}

// TestCloseAllAndAwaitTermination checks that CloseAllAndAwaitTermination closes the endpoints and leaves the new
// endpoints and listeners working.
func TestCloseAllAndAwaitTermination(t *testing.T) {
	runShutdownChild(t, "close-all")
}

// connectedPair is a publisher on a local port and a feed connected to it.
type connectedPair struct {
	server, client *api.DXEndpoint
	publisher      *api.DXPublisher
	feed           *api.DXFeed
}

func newConnectedPair(t *testing.T) *connectedPair {
	t.Helper()
	port := freePort()
	server, err := api.NewEndpoint(api.Publisher)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Connect(":" + port); err != nil {
		t.Fatal(err)
	}
	waitListening(port)
	client, err := api.NewEndpoint(api.Feed)
	if err != nil {
		t.Fatal(err)
	}
	states := make(chan common.ConnectionState, 10)
	client.AddListener(stateChannel(states))
	if err := client.Connect("127.0.0.1:" + port); err != nil {
		t.Fatal(err)
	}
	for deadline := time.After(shutdownWait); ; {
		select {
		case state := <-states:
			if state == common.Connected {
				publisher, err := server.GetPublisher()
				if err != nil {
					t.Fatal(err)
				}
				feed, err := client.GetFeed()
				if err != nil {
					t.Fatal(err)
				}
				return &connectedPair{server: server, client: client, publisher: publisher, feed: feed}
			}
		case <-deadline:
			t.Fatal("the feed did not connect")
		}
	}
}

// publishUntilReceived publishes a quote until the channel gets an event: an event published before the subscription
// reaches the publisher is lost.
func publishUntilReceived(t *testing.T, publisher *api.DXPublisher, events <-chan any) {
	t.Helper()
	deadline := time.After(shutdownWait)
	for {
		if err := publisher.Publish([]any{quote.NewQuote(shutdownSymbol)}); err != nil {
			t.Fatal(err)
		}
		select {
		case <-events:
			return
		case <-time.After(100 * time.Millisecond):
		case <-deadline:
			t.Fatal("no event received")
		}
	}
}

func (p *connectedPair) checkClosed(t *testing.T) {
	t.Helper()
	for name, endpoint := range map[string]*api.DXEndpoint{"server": p.server, "client": p.client} {
		if state, err := endpoint.State(); err != nil || state != common.Closed {
			t.Errorf("%s state = %v, %v; want Closed", name, state, err)
		}
	}
}

type stateChannel chan common.ConnectionState

func (c stateChannel) UpdateState(_, state common.ConnectionState) {
	select {
	case c <- state:
	default:
	}
}

// blockingListener passes the events to a channel and blocks in its first call until release is closed.
type blockingListener struct {
	events  chan any
	release chan struct{}
}

func (l *blockingListener) Update(events []any) {
	for _, event := range events {
		l.events <- event
	}
	<-l.release
}

func newQuoteSubscription(t *testing.T, feed *api.DXFeed) *api.DXFeedSubscription {
	t.Helper()
	sub, err := feed.CreateSubscription(eventcodes.Quote)
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

func testShutdown(t *testing.T) {
	pair := newConnectedPair(t)

	listener := &blockingListener{events: make(chan any, 100), release: make(chan struct{})}
	sub := newQuoteSubscription(t, pair.feed)
	if err := sub.AddListener(listener); err != nil {
		t.Fatal(err)
	}
	queueSub := newQuoteSubscription(t, pair.feed)
	queue, err := api.NewEventQueue(queueSub)
	if err != nil {
		t.Fatal(err)
	}
	pollDone := make(chan error, 1)
	go func() {
		for {
			if _, err := queue.Poll(-1, 0); err != nil {
				pollDone <- err
				return
			}
		}
	}()
	for _, s := range []*api.DXFeedSubscription{sub, queueSub} {
		if err := s.AddSymbol(osub.String(shutdownSymbol)); err != nil {
			t.Fatal(err)
		}
	}
	publishUntilReceived(t, pair.publisher, listener.events)

	// The listener is blocked in its call: Shutdown waits for it.
	done := make(chan error, 1)
	go func() { done <- api.Shutdown() }()
	select {
	case err := <-done:
		t.Fatalf("Shutdown returned during a listener call: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(listener.release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
	case <-time.After(shutdownWait):
		t.Fatal("Shutdown did not return")
	}

	select {
	case err := <-pollDone:
		if !errors.Is(err, api.ErrEventQueueClosed) {
			t.Errorf("Poll after the shutdown: %v, want ErrEventQueueClosed", err)
		}
	case <-time.After(shutdownWait):
		t.Error("the poll did not end after the shutdown")
	}
	pair.checkClosed(t)

	// No listener call follows the blocked one: the events left in the channel are those of that call. The endpoints
	// are closed, so a publish delivers nothing either; this checks that no call was queued behind the blocked one.
	for len(listener.events) > 0 {
		<-listener.events
	}
	if err := pair.publisher.Publish([]any{quote.NewQuote(shutdownSymbol)}); err != nil {
		t.Logf("Publish after the shutdown: %v", err)
	}
	select {
	case event := <-listener.events:
		t.Errorf("listener called after the shutdown: %v", event)
	case <-time.After(500 * time.Millisecond):
	}

	// New callbacks are refused.
	if _, err := api.NewEndpoint(api.LocalHub); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("NewEndpoint after the shutdown: %v, want ErrShutdown", err)
	}
	if _, err := api.NewEndpointBuilder().WithRole(api.LocalHub).Build(); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("Build after the shutdown: %v, want ErrShutdown", err)
	}
	late := newQuoteSubscription(t, pair.feed)
	if err := late.AddListener(eventChannel(make(chan any, 1))); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("AddListener after the shutdown: %v, want ErrShutdown", err)
	}
	if _, err := api.NewEventQueue(late); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("NewEventQueue after the shutdown: %v, want ErrShutdown", err)
	}
	if _, err := api.NewSharedEventQueue(); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("NewSharedEventQueue after the shutdown: %v, want ErrShutdown", err)
	}
	if _, err := api.NewLoginHandler(nil, func(*api.LoginRequest) {}); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("NewLoginHandler after the shutdown: %v, want ErrShutdown", err)
	}

	// A repeated shutdown is allowed, and the objects are closed as usual.
	if err := api.Shutdown(); err != nil {
		t.Errorf("repeated Shutdown: %v", err)
	}
	for name, closer := range map[string]func() error{
		"queue": queue.Close, "late": late.Close, "queueSub": queueSub.Close, "sub": sub.Close,
		"client": pair.client.Close, "server": pair.server.Close,
	} {
		if err := closer(); err != nil {
			t.Errorf("close %s: %v", name, err)
		}
	}
}

func testCloseAll(t *testing.T) {
	pair := newConnectedPair(t)
	if err := api.CloseAllAndAwaitTermination(); err != nil {
		t.Fatalf("CloseAllAndAwaitTermination: %v", err)
	}
	pair.checkClosed(t)

	// The listeners still work: a new local hub delivers the events.
	hub, err := api.NewEndpoint(api.LocalHub)
	if err != nil {
		t.Fatal(err)
	}
	feed, err := hub.GetFeed()
	if err != nil {
		t.Fatal(err)
	}
	publisher, err := hub.GetPublisher()
	if err != nil {
		t.Fatal(err)
	}
	events := make(eventChannel, 10)
	sub := newQuoteSubscription(t, feed)
	if err := sub.AddListener(events); err != nil {
		t.Fatal(err)
	}
	if err := sub.AddSymbol(osub.String(shutdownSymbol)); err != nil {
		t.Fatal(err)
	}
	publishUntilReceived(t, publisher, events)
	for name, closer := range map[string]func() error{
		"sub": sub.Close, "hub": hub.Close, "client": pair.client.Close, "server": pair.server.Close,
	} {
		if err := closer(); err != nil {
			t.Errorf("close %s: %v", name, err)
		}
	}
}
