// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestProfileRequestStartedAfterShutdown checks a read that passed the check of the shutdown before it and starts after
// it: the SDK does not cancel such a read, await does. It runs in a child process, for the shutdown is irreversible.
func TestProfileRequestStartedAfterShutdown(t *testing.T) {
	const child = "DXFEED_TEST_PROFILE_REQUEST_CHILD"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1")
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "--- PASS: "+t.Name()) {
			t.Fatalf("child failed: %v\n%s", err, out)
		}
		return
	}
	end := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-end:
		}
	}))
	defer server.Close()
	defer close(end)
	if err := Shutdown(); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	promise, err := (&ProfileRequest{Address: server.URL}).start()
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := promise.await(context.Background())
		result <- err
	}()
	select {
	case err := <-result:
		if !errors.Is(err, ErrShutdown) {
			t.Errorf("await = %v; want ErrShutdown", err)
		}
	case <-time.After(20 * time.Second): // shorter than the read timeout of QD
		t.Error("the read goes on after the shutdown")
	}
}
