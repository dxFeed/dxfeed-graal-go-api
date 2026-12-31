// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/auth"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
)

const (
	loginUser   = "user"
	loginSymbol = "LOGIN-TEST"
	loginWait   = 30 * time.Second
)

// loginServer is a publisher on the local port that requires a login of loginUser with a password.
type loginServer struct {
	endpoint  *api.DXEndpoint
	publisher *api.DXPublisher
	bid       float64
}

func startLoginServer(t *testing.T, port, password string) *loginServer {
	t.Helper()
	endpoint, err := api.NewEndpoint(api.Publisher)
	if err != nil {
		t.Fatal(err)
	}
	if err := endpoint.Connect(":" + port + "[auth=" + loginUser + ":" + password + "]"); err != nil {
		_ = endpoint.Close()
		t.Fatal(err)
	}
	waitListening(port)
	publisher, err := endpoint.GetPublisher()
	if err != nil {
		_ = endpoint.Close()
		t.Fatal(err)
	}
	return &loginServer{endpoint: endpoint, publisher: publisher}
}

// stop closes the server and waits until its port is free.
func (s *loginServer) stop(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), loginWait)
	defer cancel()
	if err := s.endpoint.CloseAndAwaitTermination(ctx); err != nil {
		t.Fatal(err)
	}
}

// restart replaces the server with one that takes another password, so the client connects again.
func (s *loginServer) restart(t *testing.T, port, password string) *loginServer {
	t.Helper()
	s.stop(t)
	return startLoginServer(t, port, password)
}

type quoteCounter struct{ n atomic.Int64 }

func (c *quoteCounter) Update(events []interface{}) { c.n.Add(int64(len(events))) }

// loginClient is a feed subscribed to the quotes of loginSymbol, counting them.
type loginClient struct {
	endpoint *api.DXEndpoint
	quotes   quoteCounter
}

func newLoginClient(t *testing.T) *loginClient {
	t.Helper()
	endpoint, err := api.NewEndpoint(api.Feed)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = endpoint.Close() })
	c := &loginClient{endpoint: endpoint}
	feed, err := endpoint.GetFeed()
	if err != nil {
		t.Fatal(err)
	}
	subscription, err := feed.CreateSubscription(eventcodes.Quote)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = subscription.Close() })
	if err := subscription.AddListener(&c.quotes); err != nil {
		t.Fatal(err)
	}
	if err := subscription.AddSymbol(osub.String(loginSymbol)); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c *loginClient) connect(t *testing.T, handler *api.LoginHandler, port string) {
	t.Helper()
	address, err := handler.Address("127.0.0.1:" + port + "[reconnectDelay=100]")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.endpoint.Connect(address); err != nil {
		t.Fatal(err)
	}
}

// dataFlows publishes quotes until the client gets a new one, within the time.
func dataFlows(t *testing.T, s *loginServer, c *loginClient, within time.Duration) bool {
	t.Helper()
	before := c.quotes.n.Load()
	for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		s.bid++
		q := quote.NewQuote(loginSymbol)
		q.SetBidPrice(s.bid)
		if err := s.publisher.Publish([]interface{}{q}); err != nil {
			t.Fatal(err)
		}
		if c.quotes.n.Load() > before {
			return true
		}
	}
	return false
}

func basicToken(t *testing.T, password string) *auth.Token {
	t.Helper()
	token, err := auth.NewBasicUser(loginUser, password)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func nextRequest(t *testing.T, calls <-chan *api.LoginRequest) *api.LoginRequest {
	t.Helper()
	select {
	case r := <-calls:
		return r
	case <-time.After(loginWait):
		t.Fatalf("no login request within %v", loginWait)
		return nil
	}
}

func noRequest(t *testing.T, calls <-chan *api.LoginRequest, within time.Duration) {
	t.Helper()
	select {
	case r := <-calls:
		t.Fatalf("unexpected login request: %q", r.Reason())
	case <-time.After(within):
	}
}

// TestLoginHandler connects a feed through a login handler to a publisher that requires a login: the handler answers
// the first request, a renewed token is sent without a request, a rejected token brings a new request, and the close
// of the handler fails the pending request and stops the requests.
func TestLoginHandler(t *testing.T) {
	port := freePort()
	server := startLoginServer(t, port, "P1")
	defer func() { server.stop(t) }()

	calls := make(chan *api.LoginRequest, 16)
	handler, err := api.NewLoginHandler(nil, func(r *api.LoginRequest) { calls <- r })
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = handler.Close() }()
	client := newLoginClient(t)
	client.connect(t, handler, port)

	// The first login: no current token, so the function is asked.
	first := nextRequest(t, calls)
	if !strings.HasPrefix(first.Reason(), "LOGIN") {
		t.Errorf("the reason of the first request = %q; want LOGIN...", first.Reason())
	}
	if err := first.Complete(nil); err == nil {
		t.Error("Complete(nil) = nil; want an error")
	}
	if err := first.Complete(basicToken(t, "P1")); err != nil {
		t.Fatal(err)
	}
	if err := first.Fail("again"); !errors.Is(err, api.ErrLoginRequestAnswered) {
		t.Errorf("a second answer = %v; want ErrLoginRequestAnswered", err)
	}
	if !dataFlows(t, server, client, loginWait) {
		t.Fatal("no quotes after the first login")
	}

	// A renewed token is sent on the next connection without asking the function.
	if err := handler.SetToken(basicToken(t, "P2")); err != nil {
		t.Fatal(err)
	}
	server = server.restart(t, port, "P2")
	if !dataFlows(t, server, client, loginWait) {
		t.Fatal("no quotes with the renewed token")
	}
	noRequest(t, calls, 0)

	// The server rejects the current token: the function is asked again and answers later, from another goroutine.
	server = server.restart(t, port, "P3")
	rejected := nextRequest(t, calls)
	if !strings.Contains(rejected.Reason(), "Access denied") {
		t.Errorf("the reason after a rejected token = %q; want Access denied", rejected.Reason())
	}
	answered := make(chan error, 1)
	go func() { answered <- rejected.Complete(basicToken(t, "P3")) }()
	if err := <-answered; err != nil {
		t.Fatal(err)
	}
	if !dataFlows(t, server, client, loginWait) {
		t.Fatal("no quotes after the second login")
	}

	// The close fails the pending request and stops the requests.
	server = server.restart(t, port, "P4")
	pending := nextRequest(t, calls)
	if err := handler.Close(); err != nil {
		t.Fatal(err)
	}
	if err := pending.Complete(basicToken(t, "P4")); !errors.Is(err, api.ErrLoginHandlerClosed) {
		t.Errorf("Complete after Close = %v; want ErrLoginHandlerClosed", err)
	}
	if err := handler.SetToken(basicToken(t, "P4")); !errors.Is(err, api.ErrLoginHandlerClosed) {
		t.Errorf("SetToken after Close = %v; want ErrLoginHandlerClosed", err)
	}
	if _, err := handler.Address("127.0.0.1:" + port); !errors.Is(err, api.ErrLoginHandlerClosed) {
		t.Errorf("Address after Close = %v; want ErrLoginHandlerClosed", err)
	}
	if err := handler.Close(); err != nil {
		t.Errorf("a second Close = %v", err)
	}
	server = server.restart(t, port, "P5")
	noRequest(t, calls, 2*time.Second)
}

// TestLoginHandlerPanic checks that a panic of the function fails its request and the next request is served.
func TestLoginHandlerPanic(t *testing.T) {
	port := freePort()
	server := startLoginServer(t, port, "P1")
	defer func() { server.stop(t) }()

	var count atomic.Int32
	calls := make(chan *api.LoginRequest, 16)
	handler, err := api.NewLoginHandler(nil, func(r *api.LoginRequest) {
		if count.Add(1) == 1 {
			panic("the first request panics")
		}
		calls <- r
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = handler.Close() }()
	client := newLoginClient(t)
	client.connect(t, handler, port)

	for deadline := time.Now().Add(loginWait); count.Load() == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the function was not called")
		}
	}
	// The failed connection stays without data until the server closes it: reconnect without a token.
	if err := client.endpoint.Reconnect(); err != nil {
		t.Fatal(err)
	}
	r := nextRequest(t, calls)
	if err := r.Complete(basicToken(t, "P1")); err != nil {
		t.Fatal(err)
	}
	if !dataFlows(t, server, client, loginWait) {
		t.Fatal("no quotes after the panic")
	}
}

// TestLoginHandlerCloseInFunction closes the handler from its own function.
func TestLoginHandlerCloseInFunction(t *testing.T) {
	port := freePort()
	server := startLoginServer(t, port, "P1")
	defer func() { server.stop(t) }()

	closed := make(chan error, 1)
	var handler *api.LoginHandler
	handler, err := api.NewLoginHandler(nil, func(r *api.LoginRequest) {
		closed <- handler.Close()
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = handler.Close() }()
	client := newLoginClient(t)
	client.connect(t, handler, port)
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(loginWait):
		t.Fatal("Close in the function did not return")
	}
}

func TestLoginHandlerArguments(t *testing.T) {
	if _, err := api.NewLoginHandler(nil, nil); err == nil {
		t.Error("NewLoginHandler with a nil function = nil error")
	}
	token := basicToken(t, "P1")
	a, err := api.NewLoginHandler(token, func(*api.LoginRequest) {})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = a.Close() }()
	b, err := api.NewLoginHandler(nil, func(*api.LoginRequest) {})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	addressA, err := a.Address("host:7500")
	if err != nil {
		t.Fatal(err)
	}
	addressB, err := b.Address("host:7500")
	if err != nil {
		t.Fatal(err)
	}
	if addressA == addressB {
		t.Errorf("two handlers have the same address %q", addressA)
	}
	if err := a.SetToken(nil); err != nil {
		t.Errorf("SetToken(nil) = %v", err)
	}
}

// TestLoginHandlerSetTokenDuringClose renews the token while the handler closes: each call either succeeds or returns
// ErrLoginHandlerClosed, never the error of a released native handler.
func TestLoginHandlerSetTokenDuringClose(t *testing.T) {
	token := basicToken(t, "P1")
	for i := 0; i < 10; i++ {
		handler, err := api.NewLoginHandler(nil, func(*api.LoginRequest) {})
		if err != nil {
			t.Fatal(err)
		}
		var wg, started sync.WaitGroup
		errs := make(chan error, 8)
		for j := 0; j < 8; j++ {
			wg.Add(1)
			started.Add(1)
			go func() {
				defer wg.Done()
				for first := true; ; first = false {
					if first {
						started.Done()
					}
					err := handler.SetToken(token)
					if errors.Is(err, api.ErrLoginHandlerClosed) {
						return
					}
					if err != nil {
						errs <- err
						return
					}
				}
			}()
		}
		started.Wait()
		if err := handler.Close(); err != nil {
			t.Fatal(err)
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Errorf("SetToken during Close = %v; want nil or ErrLoginHandlerClosed", err)
		}
	}
}

func TestLoginHandlerAddress(t *testing.T) {
	handler, err := api.NewLoginHandler(nil, func(*api.LoginRequest) {})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = handler.Close() }()
	plain, err := handler.Address("host:7500")
	if err != nil {
		t.Fatal(err)
	}
	property := strings.TrimSuffix(strings.TrimPrefix(plain, "host:7500["), "]")
	if !strings.HasPrefix(property, "login=callback:") {
		t.Fatalf("Address(host:7500) = %q; want host:7500[login=callback:<name>]", plain)
	}
	for _, c := range []struct{ in, want string }{
		{"host:7500[reconnectDelay=100]", "host:7500[reconnectDelay=100," + property + "]"},
		{"host:7500[]", "host:7500[" + property + "]"},
		{"[::1]:7500", "[::1]:7500[" + property + "]"},
		{"[::1]:7500[tls=true]", "[::1]:7500[tls=true," + property + "]"},
		{"dxlink:wss://host/ws", "dxlink:wss://host/ws[" + property + "]"},
		{"dxlink:wss://[::1]", "dxlink:wss://[::1][" + property + "]"},
		{"dxlink:wss://[::1][]", "dxlink:wss://[::1][" + property + "]"},
		{"dxlink:wss://user@[::1]", "dxlink:wss://user@[::1][" + property + "]"},
	} {
		if got, err := handler.Address(c.in); err != nil || got != c.want {
			t.Errorf("Address(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, in := range []string{"", " ", "(a:1[login=entitle:secret])(b:2)", "tape:secret.qds", "FILE:x.qds",
		"host:7500[login=entitle:secret]"} {
		got, err := handler.Address(in)
		if err == nil {
			t.Errorf("Address(%q) = %q; want an error", in, got)
		} else if strings.Contains(err.Error(), "secret") {
			t.Errorf("Address(%q) = %v; the error quotes the address", in, err)
		}
	}
}
