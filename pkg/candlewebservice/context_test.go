// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package candlewebservice

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
)

// testTimeout limits a wait for something that shall happen at once; it is long for the sake of slow CI machines and
// shorter than the read timeout of QD.
const testTimeout = 20 * time.Second

var (
	testFrom = time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC)
	testTo   = testFrom.AddDate(0, 2, 0)
)

// silentService accepts the requests and does not end them until the client closes the connection or the test ends.
type silentService struct {
	*httptest.Server
	started chan struct{} // gets a value for each request
	closed  chan struct{} // gets a value for each connection that the client closed
	release func()        // ends the requests that run with an empty response
}

// startSilentService starts the service; it sends prefix before it falls silent.
func startSilentService(t *testing.T, prefix string) *silentService {
	t.Helper()
	const maxRequests = 1000
	s := &silentService{started: make(chan struct{}, maxRequests), closed: make(chan struct{}, maxRequests)}
	end := make(chan struct{})
	var once sync.Once
	s.release = func() { once.Do(func() { close(end) }) }
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if prefix != "" {
			_, _ = w.Write([]byte(prefix))
			w.(http.Flusher).Flush()
		}
		s.started <- struct{}{}
		select {
		case <-r.Context().Done():
			s.closed <- struct{}{}
		case <-end:
		}
	}))
	t.Cleanup(func() {
		s.release()
		s.Server.Close()
	})
	return s
}

func buildText(t *testing.T, address string, change func(*HistoryEndpointBuilder)) *HistoryEndpoint {
	t.Helper()
	builder := NewHistoryEndpointBuilder().WithAddress(address).WithCompression(CompressionNone).WithFormat(FormatText)
	if change != nil {
		change(builder)
	}
	endpoint, err := builder.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return endpoint
}

func request(ctx context.Context, endpoint *HistoryEndpoint) ([]any, error) {
	return endpoint.GetTimeSeriesContext(ctx, eventcodes.Candle, osub.String("AAPL{=d}"), testFrom, testTo)
}

// receive waits for a value of the channel.
func receive[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(testTimeout):
		t.Fatalf("%s: nothing within %v", what, testTimeout)
		panic("unreachable")
	}
}

// TestGetTimeSeriesContextResult checks that the request with a context returns the events and the errors of the one
// without it.
func TestGetTimeSeriesContextResult(t *testing.T) {
	service := &fakeService{}
	server := httptest.NewServer(service)
	defer server.Close()
	endpoint := buildText(t, server.URL, func(b *HistoryEndpointBuilder) {
		b.WithUserName("user").WithPassword("secret").WithConnectTimeout(time.Minute).WithReadTimeout(0)
	})
	defer func() { _ = endpoint.Close() }()
	want, err := endpoint.GetTimeSeries(eventcodes.Candle, osub.String("AAPL{=d}"), testFrom, testTo)
	if err != nil || len(want) != 1 {
		t.Fatalf("GetTimeSeries = %v, %v; want one candle", want, err)
	}
	wantRequest := service.last(t)
	got, err := request(context.Background(), endpoint)
	// The candle has NaN values, which are not equal to themselves: compare the text.
	if err != nil || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("GetTimeSeriesContext = %v, %v; want %v", got, err, want)
	}
	r := service.last(t)
	if r == wantRequest || r.URL.String() != wantRequest.URL.String() ||
		r.Header.Get("Authorization") != wantRequest.Header.Get("Authorization") {
		t.Errorf("the request %v %v differs from %v", r.URL, r.Header, wantRequest.URL)
	}

	empty := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("==DXP3\ttype=tape\n"))
	}))
	defer empty.Close()
	noEvents := buildText(t, empty.URL, nil)
	defer func() { _ = noEvents.Close() }()
	want, err = noEvents.GetTimeSeries(eventcodes.Candle, osub.String("AAPL{=d}"), testFrom, testTo)
	got, gotErr := request(context.Background(), noEvents)
	if err != nil || gotErr != nil || len(got) != 0 || (got == nil) != (want == nil) {
		t.Errorf("an empty response: GetTimeSeriesContext = %#v, %v; want %#v, %v", got, gotErr, want, err)
	}

	broken := httptest.NewServer(http.NotFoundHandler())
	defer broken.Close()
	failing := buildText(t, broken.URL, nil)
	defer func() { _ = failing.Close() }()
	_, wantErr := failing.GetTimeSeries(eventcodes.Candle, osub.String("AAPL{=d}"), testFrom, testTo)
	_, err = request(context.Background(), failing)
	if wantErr == nil || err == nil || reflect.TypeOf(err) != reflect.TypeOf(wantErr) {
		t.Errorf("a request that the service rejects: error %T %v; want %T %v", err, err, wantErr, wantErr)
	}
	for name, call := range map[string]func() ([]any, error){
		"nil symbol": func() ([]any, error) {
			return endpoint.GetTimeSeriesContext(context.Background(), eventcodes.Candle, nil, testFrom, testTo)
		},
		"reversed range": func() ([]any, error) {
			return endpoint.GetTimeSeriesContext(context.Background(), eventcodes.Candle, osub.String("A"), testTo, testFrom)
		},
	} {
		if _, err := call(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// TestGetTimeSeriesContextCancel cancels requests that wait for the first byte and for the rest of the response: the
// call ends with the error of the context, and the service sees the connection closed.
func TestGetTimeSeriesContextCancel(t *testing.T) {
	for name, prefix := range map[string]string{"no response": "", "partial response": candleTape} {
		t.Run(name, func(t *testing.T) {
			service := startSilentService(t, prefix)
			endpoint := buildText(t, service.URL, nil)
			defer func() { _ = endpoint.Close() }()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			result := make(chan error, 1)
			go func() {
				_, err := request(ctx, endpoint)
				result <- err
			}()
			receive(t, "the request", service.started)
			cancel()
			if err := receive(t, "the end of the cancelled call", result); !errors.Is(err, context.Canceled) {
				t.Errorf("the cancelled call = %v; want context.Canceled", err)
			}
			receive(t, "the closed connection", service.closed)

			ctx, cancel = context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			if _, err := request(ctx, endpoint); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("the call with a deadline = %v; want context.DeadlineExceeded", err)
			}
		})
	}
}

func TestGetTimeSeriesContextDone(t *testing.T) {
	service := startSilentService(t, "")
	endpoint := buildText(t, service.URL, nil)
	defer func() { _ = endpoint.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < 100; i++ { // a single request could be cancelled before it connects
		if _, err := request(ctx, endpoint); !errors.Is(err, context.Canceled) {
			t.Fatalf("the call with a done context = %v; want context.Canceled", err)
		}
	}
	select {
	case <-service.started:
		t.Error("the call with a done context made a request")
	case <-time.After(200 * time.Millisecond):
	}
}

// TestReadTimeout checks that the read timeout ends both kinds of requests with an error that is not the one of the
// context.
func TestReadTimeout(t *testing.T) {
	service := startSilentService(t, "")
	endpoint := buildText(t, service.URL, func(b *HistoryEndpointBuilder) { b.WithReadTimeout(300 * time.Millisecond) })
	defer func() { _ = endpoint.Close() }()
	for name, call := range map[string]func() ([]any, error){
		"GetTimeSeries": func() ([]any, error) {
			return endpoint.GetTimeSeries(eventcodes.Candle, osub.String("AAPL{=d}"), testFrom, testTo)
		},
		"GetTimeSeriesContext": func() ([]any, error) { return request(context.Background(), endpoint) },
	} {
		start := time.Now()
		result := make(chan error, 1)
		go func(call func() ([]any, error)) {
			_, err := call()
			result <- err
		}(call)
		err := receive(t, name, result)
		if err == nil || errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "SocketTimeout") {
			t.Errorf("%s = %v; want a SocketTimeoutException", name, err)
		}
		if d := time.Since(start); d < 250*time.Millisecond {
			t.Errorf("%s ended after %v, before the read timeout", name, d)
		}
		receive(t, "the closed connection of "+name, service.closed)
	}
}

func TestBuilderTimeouts(t *testing.T) {
	const tooLong = (math.MaxInt32 + 1) * time.Millisecond
	for name, change := range map[string]func(*HistoryEndpointBuilder){
		"negative connect": func(b *HistoryEndpointBuilder) { b.WithConnectTimeout(-1) },
		"negative read":    func(b *HistoryEndpointBuilder) { b.WithReadTimeout(-time.Second) },
		"long connect":     func(b *HistoryEndpointBuilder) { b.WithConnectTimeout(tooLong) },
		"long read":        func(b *HistoryEndpointBuilder) { b.WithReadTimeout(tooLong) },
	} {
		builder := NewHistoryEndpointBuilder().WithAddress("http://localhost")
		change(builder)
		if endpoint, err := builder.Build(); err == nil {
			_ = endpoint.Close()
			t.Errorf("%s timeout: no error", name)
		} else if !strings.Contains(err.Error(), strings.Fields(name)[1]+" timeout") {
			t.Errorf("%s timeout: the error %q does not name it", name, err)
		}
	}
	for _, timeout := range []time.Duration{0, 1, time.Second, tooLong - time.Millisecond} {
		endpoint, err := NewHistoryEndpointBuilder().WithAddress("http://localhost").WithConnectTimeout(timeout).
			WithReadTimeout(timeout).Build()
		if err != nil {
			t.Errorf("timeout %v: %v", timeout, err)
			continue
		}
		_ = endpoint.Close()
	}
}

// TestCloseWaitsForRequests checks that each of two Close calls waits for a running request, and that a request after
// the start of Close fails at once instead of waiting with it.
func TestCloseWaitsForRequests(t *testing.T) {
	service := startSilentService(t, "")
	endpoint := buildText(t, service.URL, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := request(ctx, endpoint)
		result <- err
	}()
	receive(t, "the request", service.started)
	closed := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { closed <- endpoint.Close() }()
	}

	// Before Close starts, a call makes a request that ends with its own deadline.
	late := make(chan error, 1)
	go func() {
		for {
			short, cancelShort := context.WithTimeout(context.Background(), 100*time.Millisecond)
			_, err := request(short, endpoint)
			cancelShort()
			if !errors.Is(err, context.DeadlineExceeded) {
				late <- err
				return
			}
		}
	}()
	if err := receive(t, "a call after the start of Close", late); !errors.Is(err, errClosed) {
		t.Errorf("a call after the start of Close = %v; want %v", err, errClosed)
	}
	select {
	case err := <-closed:
		t.Fatalf("Close = %v did not wait for the running request", err)
	case <-time.After(200 * time.Millisecond):
	}
	cancel()
	if err := receive(t, "the cancelled call", result); !errors.Is(err, context.Canceled) {
		t.Errorf("the cancelled call = %v; want context.Canceled", err)
	}
	for i := 0; i < 2; i++ {
		if err := receive(t, "Close", closed); err != nil {
			t.Errorf("Close: %v", err)
		}
	}
	if _, err := request(context.Background(), endpoint); !errors.Is(err, errClosed) {
		t.Errorf("a call after Close = %v; want %v", err, errClosed)
	}
}

// TestGetTimeSeriesContextManyCalls runs more requests than the SDK does at once: those that wait for their turn end
// with the context too, and the threads are free for the next requests.
func TestGetTimeSeriesContextManyCalls(t *testing.T) {
	const calls = 40
	service := startSilentService(t, "")
	endpoint := buildText(t, service.URL, nil)
	defer func() { _ = endpoint.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results := make(chan error, calls)
	for i := 0; i < calls; i++ {
		go func() {
			_, err := request(ctx, endpoint)
			results <- err
		}()
	}
	for i := 0; i < 16; i++ {
		receive(t, "a request", service.started)
	}
	cancel()
	for i := 0; i < calls; i++ {
		if err := receive(t, "a cancelled call", results); !errors.Is(err, context.Canceled) {
			t.Errorf("a cancelled call = %v; want context.Canceled", err)
		}
	}
	for i := 0; i < 16; i++ {
		receive(t, "a closed connection", service.closed)
	}

	server := httptest.NewServer(&fakeService{})
	defer server.Close()
	other := buildText(t, server.URL, nil)
	defer func() { _ = other.Close() }()
	ctx, cancel = context.WithTimeout(context.Background(), testTimeout)
	defer cancel()
	if events, err := request(ctx, other); err != nil || len(events) != 1 {
		t.Errorf("a request after the cancelled ones = %v, %v; want one candle", events, err)
	}
}

// shutdownChild is the environment variable that makes the test binary run TestGetTimeSeriesContextShutdownChild.
const shutdownChild = "DXFEED_TEST_HISTORY_SHUTDOWN_CHILD"

// TestGetTimeSeriesContextShutdown checks that api.Shutdown ends a running request and that the later ones fail. The
// shutdown is irreversible, so it runs in a child process.
func TestGetTimeSeriesContextShutdown(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestGetTimeSeriesContextShutdownChild$", "-test.v")
	cmd.Env = append(os.Environ(), shutdownChild+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: TestGetTimeSeriesContextShutdownChild") {
		t.Fatalf("child failed: %v\n%s", err, out)
	}
}

// TestGetTimeSeriesContextShutdownChild runs only as the child process of TestGetTimeSeriesContextShutdown.
func TestGetTimeSeriesContextShutdownChild(t *testing.T) {
	if os.Getenv(shutdownChild) == "" {
		t.Skip("runs only as a child process")
	}
	service := startSilentService(t, "")
	endpoint := buildText(t, service.URL, nil)
	result := make(chan error, 1)
	go func() {
		_, err := request(context.Background(), endpoint)
		result <- err
	}()
	receive(t, "the request", service.started)
	if err := api.Shutdown(); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if err := receive(t, "the request that the shutdown cancels", result); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("the request that the shutdown cancels = %v; want ErrShutdown", err)
	}
	if _, err := request(context.Background(), endpoint); !errors.Is(err, api.ErrShutdown) {
		t.Errorf("a request after the shutdown = %v; want ErrShutdown", err)
	}
	if err := endpoint.Close(); err != nil {
		t.Errorf("Close after the shutdown: %v", err)
	}
}
