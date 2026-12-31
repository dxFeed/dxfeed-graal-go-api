// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package ipf

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/auth"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
)

// requestWait limits a wait for something that shall happen at once; it is long for the sake of slow CI machines and
// shorter than the read timeout of QD.
const requestWait = 20 * time.Second

const profilesFile = "testdata/profiles.ipf"

// silentServer accepts the requests and does not end them until the client closes the connection or the test ends.
type silentServer struct {
	*httptest.Server
	started chan struct{} // gets a value for each request
	closed  chan struct{} // gets a value for each connection that the client closed
}

// startSilentServer starts the server; it sends prefix before it falls silent.
func startSilentServer(t *testing.T, prefix string) *silentServer {
	t.Helper()
	const maxRequests = 1000
	s := &silentServer{started: make(chan struct{}, maxRequests), closed: make(chan struct{}, maxRequests)}
	end := make(chan struct{})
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
		close(end)
		s.Server.Close()
	})
	return s
}

// receive waits for a value of the channel.
func receive[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(requestWait):
		t.Fatalf("%s: nothing within %v", what, requestWait)
		panic("unreachable")
	}
}

// readAsync calls Read on another goroutine.
func readAsync(ctx context.Context, request *InstrumentProfileRequest) <-chan error {
	result := make(chan error, 1)
	go func() {
		_, err := request.Read(ctx)
		result <- err
	}()
	return result
}

func newReader(t *testing.T) *InstrumentProfileReader {
	t.Helper()
	reader, err := NewInstrumentProfileReader()
	if err != nil {
		t.Fatalf("new reader: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	return reader
}

// TestRequestResult checks that a request returns the profiles and the errors of InstrumentProfileReader, all the
// fields included.
func TestRequestResult(t *testing.T) {
	reader := newReader(t)
	empty := filepath.Join(t.TempDir(), "empty.ipf")
	if err := os.WriteFile(empty, []byte("##COMPLETE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.FileServer(http.Dir("testdata")))
	defer server.Close()
	for _, address := range []string{profilesFile, server.URL + "/profiles.ipf", empty} {
		want, err := reader.ReadFromFile(address)
		if err != nil {
			t.Fatalf("ReadFromFile(%s): %v", address, err)
		}
		got, err := NewInstrumentProfileRequest(address).Read(context.Background())
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Read of %s = %v, %v; want %v", address, got, err, want)
		}
		if (address == empty) != (len(got) == 0) {
			t.Errorf("Read of %s = %d profiles", address, len(got))
		}
	}
	for _, address := range []string{filepath.Join(t.TempDir(), "missing.ipf"), server.URL + "/missing.ipf"} {
		_, wantErr := reader.ReadFromFile(address)
		_, err := NewInstrumentProfileRequest(address).Read(context.Background())
		if wantErr == nil || err == nil || err.Error() != wantErr.Error() {
			t.Errorf("Read of %s: error %v; want %v", address, err, wantErr)
		}
	}
}

// TestRequestCredentials checks the credentials that the server gets: the last ones win.
func TestRequestCredentials(t *testing.T) {
	var mu sync.Mutex
	var header string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		header = r.Header.Get("Authorization")
		mu.Unlock()
		_, _ = w.Write([]byte("#STOCK::=TYPE,SYMBOL\nSTOCK,A\n##COMPLETE\n"))
	}))
	defer server.Close()
	token, err := auth.NewBearer("token-secret")
	if err != nil {
		t.Fatal(err)
	}
	basic, err := auth.NewBasicUser("user", "password-secret")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		change func(*InstrumentProfileRequest)
		want   string
	}{
		"none":              {func(*InstrumentProfileRequest) {}, ""},
		"password":          {func(r *InstrumentProfileRequest) { r.WithUserAndPassword("user", "password-secret") }, basic.HTTPAuthorization()},
		"token":             {func(r *InstrumentProfileRequest) { r.WithToken(token) }, token.HTTPAuthorization()},
		"password by token": {func(r *InstrumentProfileRequest) { r.WithUserAndPassword("a", "b").WithToken(token) }, token.HTTPAuthorization()},
		"token by password": {func(r *InstrumentProfileRequest) { r.WithToken(token).WithUserAndPassword("user", "password-secret") }, basic.HTTPAuthorization()},
		"removed":           {func(r *InstrumentProfileRequest) { r.WithUserAndPassword("a", "b").WithToken(nil) }, ""},
	} {
		request := NewInstrumentProfileRequest(server.URL + "/a.ipf")
		c.change(request)
		if text := fmt.Sprintf("%v %+v %#v", request, request, request); strings.Contains(text, "secret") {
			t.Errorf("%s: printing the request shows the secret: %s", name, text)
		}
		for i := 0; i < 2; i++ { // Read may be repeated
			if profiles, err := request.Read(context.Background()); err != nil || len(profiles) != 1 {
				t.Errorf("%s: Read = %v, %v; want one profile", name, profiles, err)
			}
			mu.Lock()
			if header != c.want {
				t.Errorf("%s: Authorization = %q; want %q", name, header, c.want)
			}
			mu.Unlock()
		}
	}
}

func TestRequestValidation(t *testing.T) {
	const tooLong = (math.MaxInt32 + 1) * time.Millisecond
	for want, change := range map[string]func(*InstrumentProfileRequest){
		"connect timeout: the timeout -1ns is negative": func(r *InstrumentProfileRequest) { r.WithConnectTimeout(-1) },
		"read timeout: the timeout -1s is negative":     func(r *InstrumentProfileRequest) { r.WithReadTimeout(-time.Second) },
		"connect timeout: the timeout 596h31m23.648s":   func(r *InstrumentProfileRequest) { r.WithConnectTimeout(tooLong) },
		"read timeout: the timeout 596h31m23.648s":      func(r *InstrumentProfileRequest) { r.WithReadTimeout(tooLong) },
		"NUL": func(r *InstrumentProfileRequest) { r.WithUserAndPassword("user", "secret\x00") },
	} {
		request := NewInstrumentProfileRequest(profilesFile)
		change(request)
		if _, err := request.Read(context.Background()); err == nil || !strings.Contains(err.Error(), want) ||
			strings.Contains(err.Error(), "secret") {
			t.Errorf("Read = %v; want an error with %q", err, want)
		}
	}
	for _, timeout := range []time.Duration{0, 1, time.Second, tooLong - time.Millisecond} {
		if _, err := NewInstrumentProfileRequest(profilesFile).WithConnectTimeout(timeout).WithReadTimeout(timeout).
			Read(context.Background()); err != nil {
			t.Errorf("timeout %v: %v", timeout, err)
		}
	}
}

// TestRequestCancel cancels reads that wait for the first byte and for the rest of the response: the call ends with the
// error of the context, and the server sees the connection closed.
func TestRequestCancel(t *testing.T) {
	for name, prefix := range map[string]string{"no response": "", "partial response": "#STOCK::=TYPE,SYMBOL\nSTOCK,A\n"} {
		t.Run(name, func(t *testing.T) {
			server := startSilentServer(t, prefix)
			request := NewInstrumentProfileRequest(server.URL + "/a.ipf")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			result := readAsync(ctx, request)
			receive(t, "the request", server.started)
			cancel()
			if err := receive(t, "the end of the cancelled call", result); !errors.Is(err, context.Canceled) {
				t.Errorf("the cancelled call = %v; want context.Canceled", err)
			}
			receive(t, "the closed connection", server.closed)

			ctx, cancel = context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			if _, err := request.Read(ctx); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("the call with a deadline = %v; want context.DeadlineExceeded", err)
			}
		})
	}
}

func TestRequestContextDone(t *testing.T) {
	server := startSilentServer(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < 100; i++ { // a single request could be cancelled before it connects
		if _, err := NewInstrumentProfileRequest(server.URL).Read(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("the call with a done context = %v; want context.Canceled", err)
		}
	}
	select {
	case <-server.started:
		t.Error("the call with a done context made a request")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestRequestReadTimeout(t *testing.T) {
	server := startSilentServer(t, "")
	start := time.Now()
	err := receive(t, "the read timeout", readAsync(context.Background(),
		NewInstrumentProfileRequest(server.URL).WithReadTimeout(300*time.Millisecond)))
	if err == nil || !strings.Contains(err.Error(), "SocketTimeout") {
		t.Errorf("Read = %v; want a SocketTimeoutException", err)
	}
	if d := time.Since(start); d < 250*time.Millisecond {
		t.Errorf("Read ended after %v, before the read timeout", d)
	}
	receive(t, "the closed connection", server.closed)
}

// TestRequestManyCalls runs more reads than the SDK does at once: those that wait for their turn end with the context
// too, and the threads are free for the next reads.
func TestRequestManyCalls(t *testing.T) {
	const calls = 40
	server := startSilentServer(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	request := NewInstrumentProfileRequest(server.URL)
	results := make([]<-chan error, calls)
	for i := range results {
		results[i] = readAsync(ctx, request)
	}
	for i := 0; i < 16; i++ {
		receive(t, "a request", server.started)
	}
	cancel()
	for _, result := range results {
		if err := receive(t, "a cancelled call", result); !errors.Is(err, context.Canceled) {
			t.Errorf("a cancelled call = %v; want context.Canceled", err)
		}
	}
	if err := receive(t, "a read after the cancelled ones", readAsync(context.Background(),
		NewInstrumentProfileRequest(profilesFile))); err != nil {
		t.Errorf("a read after the cancelled ones: %v", err)
	}
}

// TestRequestCancelAtTheEnd cancels reads around the moment when they end: each one returns either all the profiles or
// the error of the context. A cancelled read neither breaks another read of the same server, whose connections stay
// alive here, nor keeps a local file open: Windows would not let the test remove it.
func TestRequestCancelAtTheEnd(t *testing.T) {
	data, err := os.ReadFile(profilesFile)
	if err != nil {
		t.Fatal(err)
	}
	content := []byte(strings.Repeat(string(data), 100))
	t.Run("server", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(content) }))
		defer server.Close()
		cancelAtTheEnd(t, server.URL)
	})
	t.Run("file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "profiles.ipf")
		if err := os.WriteFile(file, content, 0o600); err != nil {
			t.Fatal(err)
		}
		cancelAtTheEnd(t, file)
	})
}

func cancelAtTheEnd(t *testing.T, address string) {
	t.Helper()
	request := NewInstrumentProfileRequest(address)
	if _, err := request.Read(context.Background()); err != nil { // the first read takes longer
		t.Fatal(err)
	}
	start := time.Now()
	all, err := request.Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	duration := time.Since(start)
	var finished atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				ctx, cancel := context.WithTimeout(context.Background(), duration*time.Duration(8*j+i)/40)
				profiles, err := request.Read(ctx)
				cancel()
				if errors.Is(err, context.DeadlineExceeded) && profiles == nil {
					continue
				}
				if err != nil || len(profiles) != len(all) {
					t.Errorf("Read = %d profiles, %v; want %d or a deadline", len(profiles), err, len(all))
				}
				finished.Add(1)
			}
		}(i)
	}
	wg.Wait()
	t.Logf("%d of 80 reads finished before the deadline", finished.Load())
}

// requestChild is the environment variable with the test that runs in a child process, for settings of the whole
// process.
const requestChild = "DXFEED_TEST_IPF_REQUEST_CHILD"

func runInChild(t *testing.T, test func(t *testing.T)) {
	t.Helper()
	if os.Getenv(requestChild) == t.Name() {
		test(t)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), requestChild+"="+t.Name())
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: "+t.Name()) {
		t.Fatalf("child failed: %v\n%s", err, out)
	}
}

// TestRequestDefaultTimeout checks that a request without timeouts takes the one that the system property sets for the
// other reads.
func TestRequestDefaultTimeout(t *testing.T) {
	runInChild(t, func(t *testing.T) {
		const property = "com.devexperts.io.URLInputStream.readTimeout"
		if err := api.SetSystemProperty(property, "0x12C"); err != nil { // 300 ms
			t.Fatal(err)
		}
		server := startSilentServer(t, "")
		reader := newReader(t)
		for name, read := range map[string]func() ([]*events.InstrumentProfile, error){
			"ReadFromFile": func() ([]*events.InstrumentProfile, error) { return reader.ReadFromFile(server.URL) },
			"Read": func() ([]*events.InstrumentProfile, error) {
				return NewInstrumentProfileRequest(server.URL).Read(context.Background())
			},
		} {
			result := make(chan error, 1)
			go func(read func() ([]*events.InstrumentProfile, error)) {
				_, err := read()
				result <- err
			}(read)
			if err := receive(t, name, result); err == nil || !strings.Contains(err.Error(), "SocketTimeout") {
				t.Errorf("%s = %v; want a SocketTimeoutException", name, err)
			}
		}
	})
}

// TestRequestShutdown checks that api.Shutdown ends a running read and that the later ones fail.
func TestRequestShutdown(t *testing.T) {
	runInChild(t, func(t *testing.T) {
		server := startSilentServer(t, "")
		request := NewInstrumentProfileRequest(server.URL)
		result := readAsync(context.Background(), request)
		receive(t, "the request", server.started)
		if err := api.Shutdown(); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
		if err := receive(t, "the read that the shutdown cancels", result); !errors.Is(err, api.ErrShutdown) {
			t.Errorf("the read that the shutdown cancels = %v; want ErrShutdown", err)
		}
		if _, err := request.Read(context.Background()); !errors.Is(err, api.ErrShutdown) {
			t.Errorf("a read after the shutdown = %v; want ErrShutdown", err)
		}
	})
}

// TestRequestCloseAll checks that api.CloseAllAndAwaitTermination ends a running read and that the later ones work.
func TestRequestCloseAll(t *testing.T) {
	runInChild(t, func(t *testing.T) {
		server := startSilentServer(t, "")
		result := readAsync(context.Background(), NewInstrumentProfileRequest(server.URL))
		receive(t, "the request", server.started)
		if err := api.CloseAllAndAwaitTermination(); err != nil {
			t.Fatalf("CloseAllAndAwaitTermination: %v", err)
		}
		if err := receive(t, "the cancelled read", result); !errors.Is(err, api.ErrPromiseCancelled) {
			t.Errorf("the cancelled read = %v; want ErrPromiseCancelled", err)
		}
		if _, err := NewInstrumentProfileRequest(profilesFile).Read(context.Background()); err != nil {
			t.Errorf("a read after it: %v", err)
		}
	})
}
