// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package ipf

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ipfOf returns a source with the symbols.
func ipfOf(symbols ...string) string {
	return "#STOCK::=TYPE,SYMBOL\nSTOCK," + strings.Join(symbols, "\nSTOCK,") + "\n##COMPLETE\n"
}

// ipfServer is a local HTTP server of one source that a test changes.
type ipfServer struct {
	*httptest.Server
	mu       sync.Mutex
	content  string
	modified time.Time
	status   int
	reads    int // the GET requests
	user     string
	password string
}

func startIPFServer(t *testing.T, symbols ...string) *ipfServer {
	t.Helper()
	s := &ipfServer{modified: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), status: http.StatusOK}
	s.content = ipfOf(symbols...)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if r.Method == http.MethodGet {
			s.reads++
		}
		s.user, s.password, _ = r.BasicAuth()
		if s.status != http.StatusOK {
			w.WriteHeader(s.status)
			return
		}
		if !s.modified.IsZero() {
			w.Header().Set("Last-Modified", s.modified.Format(http.TimeFormat))
		}
		_, _ = w.Write([]byte(s.content))
	}))
	t.Cleanup(s.Close)
	return s
}

// set changes the symbols of the source and its modification time.
func (s *ipfServer) set(symbols ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.content = ipfOf(symbols...)
	s.modified = s.modified.Add(time.Hour)
}

func (s *ipfServer) fail(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

func (s *ipfServer) readCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reads
}

func newFilter(t *testing.T, specification string) *IPFSymbolFilter {
	t.Helper()
	f, err := NewIPFSymbolFilter(specification)
	if err != nil {
		t.Fatalf("NewIPFSymbolFilter(%q): %v", specification, err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

// wantSymbols checks that the filter has the symbols and accepts them, also with attributes, and rejects NONE.
func wantSymbols(t *testing.T, f *IPFSymbolFilter, symbols ...string) {
	t.Helper()
	if n, err := f.NumberOfSymbols(); err != nil || n != len(symbols) {
		t.Errorf("NumberOfSymbols() = %d, %v; want %d", n, err, len(symbols))
	}
	want := map[string]bool{"*": true, "NONE": false, "NONE{=d}": false, "": false}
	for _, s := range symbols {
		want[s], want[s+"{=d}"], want[s+"&Q"] = true, true, false
	}
	for s, w := range want {
		if got, err := f.Accept(s); err != nil || got != w {
			t.Errorf("Accept(%q) = %v, %v; want %v", s, got, err, w)
		}
	}
}

// times returns the times when the symbols were read and the source was checked.
func times(t *testing.T, f *IPFSymbolFilter) (loaded, checked time.Time) {
	t.Helper()
	loaded, err := f.LastLoaded()
	if err != nil {
		t.Fatalf("LastLoaded: %v", err)
	}
	if checked, err = f.LastChecked(); err != nil {
		t.Fatalf("LastChecked: %v", err)
	}
	time.Sleep(50 * time.Millisecond) // a later check gets another time, also with the 16 ms clock of Windows
	return loaded, checked
}

// TestIPFSymbolFilterFile filters by a file whose name has the characters to escape, then changes the file.
func TestIPFSymbolFilterFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my, [profiles.ipf")
	modified := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	write := func(symbols ...string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(ipfOf(symbols...)), 0o600); err != nil {
			t.Fatal(err)
		}
		modified = modified.Add(time.Hour)
		if err := os.Chtimes(path, modified, modified); err != nil {
			t.Fatal(err)
		}
	}
	write("AAPL", "IBM")
	before := time.Now().Add(-time.Second)
	escaped := strings.NewReplacer(`\`, `\\`, `,`, `\,`, `[`, `\[`, `]`, `\]`).Replace(path)
	f := newFilter(t, "ipf["+escaped+"]")
	wantSymbols(t, f, "AAPL", "IBM")
	if got, err := f.LastModified(); err != nil || !got.Equal(modified) {
		t.Errorf("LastModified() = %v, %v; want %v", got, err, modified)
	}
	loaded, checked := times(t, f)
	after := time.Now().Add(time.Second)
	if loaded.Before(before) || checked.Before(before) || loaded.After(after) || checked.After(after) {
		t.Errorf("LastLoaded() = %v, LastChecked() = %v; want about %v", loaded, checked, time.Now())
	}
	if dynamic, err := f.IsDynamic(); err != nil || dynamic {
		t.Errorf("IsDynamic() = %v, %v; want false", dynamic, err)
	}
	if period, err := f.UpdatePeriod(); err != nil || period != 0 {
		t.Errorf("UpdatePeriod() = %v, %v; want 0", period, err)
	}

	write("AAPL", "MSFT", "GOOG")
	wantSymbols(t, f, "AAPL", "IBM")
	if err := f.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	wantSymbols(t, f, "AAPL", "MSFT", "GOOG")

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := f.Update(); err == nil {
		t.Error("Update without the file: no error")
	}
	if err := f.ForceUpdate(); err == nil {
		t.Error("ForceUpdate without the file: no error")
	}
	wantSymbols(t, f, "AAPL", "MSFT", "GOOG")
}

// TestIPFSymbolFilterHTTP checks what an update of a dynamic filter reads and which times it changes.
func TestIPFSymbolFilterHTTP(t *testing.T) {
	s := startIPFServer(t, "AAPL", "IBM")
	specification := "ipf[" + s.URL + "/p.ipf,update=90m]"
	f := newFilter(t, specification)
	wantSymbols(t, f, "AAPL", "IBM")
	if dynamic, err := f.IsDynamic(); err != nil || !dynamic {
		t.Errorf("IsDynamic() = %v, %v; want true", dynamic, err)
	}
	if period, err := f.UpdatePeriod(); err != nil || period != 90*time.Minute {
		t.Errorf("UpdatePeriod() = %v, %v; want 90m", period, err)
	}

	loaded, checked := times(t, f)
	reads := s.readCount()
	if err := f.Update(); err != nil {
		t.Fatalf("Update of the same source: %v", err)
	}
	if n := s.readCount(); n != reads {
		t.Errorf("Update of the same source read it %d times", n-reads)
	}
	if l, c := times(t, f); !l.Equal(loaded) || !c.After(checked) {
		t.Errorf("Update of the same source: loaded %v -> %v, checked %v -> %v", loaded, l, checked, c)
	}
	if err := f.ForceUpdate(); err != nil {
		t.Fatalf("ForceUpdate of the same source: %v", err)
	}
	if n := s.readCount(); n != reads+1 {
		t.Errorf("ForceUpdate of the same source read it %d times; want 1", n-reads)
	}
	if l, _ := times(t, f); !l.Equal(loaded) {
		t.Errorf("ForceUpdate of the same source: loaded %v -> %v", loaded, l)
	}

	// The dynamic filters with the same specification share the symbols, a static one does not.
	same, static := newFilter(t, specification), newFilter(t, "ipf["+s.URL+"/p.ipf]")
	s.set("MSFT")
	if err := f.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	wantSymbols(t, f, "MSFT")
	wantSymbols(t, same, "MSFT")
	wantSymbols(t, static, "AAPL", "IBM")
	if l, _ := times(t, f); !l.After(loaded) {
		t.Errorf("Update of a changed source: loaded %v -> %v", loaded, l)
	}

	s.fail(http.StatusNotFound)
	loaded, checked = times(t, f)
	for name, update := range map[string]func() error{"Update": f.Update, "ForceUpdate": f.ForceUpdate} {
		if err := update(); err == nil {
			t.Errorf("%s without the source: no error", name)
		}
	}
	wantSymbols(t, f, "MSFT")
	if l, c := times(t, f); !l.Equal(loaded) || !c.Equal(checked) {
		t.Errorf("failed updates: loaded %v -> %v, checked %v -> %v", loaded, l, checked, c)
	}
}

func TestIPFSymbolFilterUnknownModificationTime(t *testing.T) {
	s := startIPFServer(t, "AAPL")
	s.mu.Lock()
	s.modified = time.Time{}
	s.mu.Unlock()
	f := newFilter(t, "ipf["+s.URL+"/p.ipf]")
	if got, err := f.LastModified(); err != nil || !got.IsZero() {
		t.Errorf("LastModified() = %v, %v; want the zero time", got, err)
	}
	s.mu.Lock()
	s.content = ipfOf("IBM")
	s.mu.Unlock()
	if err := f.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	wantSymbols(t, f, "IBM")
}

// TestIPFSymbolFilterSchedule checks that Update does nothing during a trading session, here at any time.
func TestIPFSymbolFilterSchedule(t *testing.T) {
	s := startIPFServer(t, "AAPL")
	const always = "(tz=GMT;0=00002400;1=00002400;2=00002400;3=00002400;4=00002400;5=00002400;6=00002400;7=00002400)"
	f := newFilter(t, "ipf["+s.URL+"/p.ipf,update=1h,schedule="+always+"]")
	s.set("IBM")
	_, checked := times(t, f)
	if err := f.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	wantSymbols(t, f, "AAPL")
	if _, c := times(t, f); !c.Equal(checked) {
		t.Errorf("Update during a trading session: checked %v -> %v", checked, c)
	}
	if err := f.ForceUpdate(); err != nil {
		t.Fatalf("ForceUpdate: %v", err)
	}
	wantSymbols(t, f, "IBM")
	s.fail(http.StatusNotFound)
	if err := f.ForceUpdate(); err == nil {
		t.Error("ForceUpdate without the source: no error")
	}

	// Without trading sessions Update reads the source, but does not report a failure.
	s.fail(http.StatusOK)
	f = newFilter(t, "ipf["+s.URL+"/p.ipf,update=1h,schedule=(tz=GMT;0=)]")
	s.set("MSFT")
	if err := f.Update(); err != nil {
		t.Fatalf("Update: %v", err)
	}
	wantSymbols(t, f, "MSFT")
	s.fail(http.StatusNotFound)
	_, checked = times(t, f)
	if err := f.Update(); err != nil {
		t.Errorf("a failed Update with a schedule: %v; want no error", err)
	}
	if _, c := times(t, f); !c.Equal(checked) {
		t.Errorf("a failed Update: checked %v -> %v", checked, c)
	}
}

// TestIPFSymbolFilterCredentials checks that the source gets the user and the password, and an error does not show
// them.
func TestIPFSymbolFilterCredentials(t *testing.T) {
	s := startIPFServer(t, "AAPL")
	const options = ",update=1h,user=test-user,password=test-password]"
	f := newFilter(t, "ipf["+s.URL+"/p.ipf"+options)
	s.mu.Lock()
	user, password := s.user, s.password
	s.mu.Unlock()
	if user != "test-user" || password != "test-password" {
		t.Errorf("the source got the user %q and the password %q", user, password)
	}
	s.fail(http.StatusUnauthorized)
	_, createErr := NewIPFSymbolFilter("ipf[" + s.URL + "/other.ipf" + options)
	for name, err := range map[string]error{"NewIPFSymbolFilter": createErr, "Update": f.Update()} {
		if err == nil {
			t.Errorf("%s without access: no error", name)
		} else if strings.Contains(err.Error(), "test-password") {
			t.Errorf("%s: the error shows the password: %v", name, err)
		}
	}
}

func TestNewIPFSymbolFilterErrors(t *testing.T) {
	missing := filepath.ToSlash(filepath.Join(t.TempDir(), "missing.ipf"))
	for _, specification := range []string{
		"", "ipf[]", "ipf[" + missing + "]", "ipf[testdata/profiles.ipf,unknown=1]",
		"ipf[testdata/profiles.ipf,update=often]", "ipf[testdata/profiles.ipf,schedule=]", "testdata/\x00profiles.ipf",
	} {
		if f, err := NewIPFSymbolFilter(specification); err == nil {
			_ = f.Close()
			t.Errorf("NewIPFSymbolFilter(%q): no error", specification)
		}
	}
	f := newFilter(t, "testdata/profiles.ipf")
	if _, err := f.Accept("TEST\x00"); err == nil {
		t.Error("Accept of a symbol with a NUL character: no error")
	}
}

func TestIPFSymbolFilterClose(t *testing.T) {
	f := newFilter(t, "ipf[testdata/profiles.ipf]")
	for i := 0; i < 2; i++ {
		if err := f.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}
	for name, call := range map[string]func() error{
		"Accept":          func() error { _, err := f.Accept("TEST"); return err },
		"Update":          f.Update,
		"ForceUpdate":     f.ForceUpdate,
		"NumberOfSymbols": func() error { _, err := f.NumberOfSymbols(); return err },
		"LastModified":    func() error { _, err := f.LastModified(); return err },
		"LastLoaded":      func() error { _, err := f.LastLoaded(); return err },
		"LastChecked":     func() error { _, err := f.LastChecked(); return err },
		"UpdatePeriod":    func() error { _, err := f.UpdatePeriod(); return err },
		"IsDynamic":       func() error { _, err := f.IsDynamic(); return err },
	} {
		if err := call(); !errors.Is(err, ErrIPFSymbolFilterClosed) {
			t.Errorf("%s after Close = %v; want ErrIPFSymbolFilterClosed", name, err)
		}
	}
}

// TestIPFSymbolFilterCloseDuringUpdate closes a filter while the source answers: Close does not wait, and the update
// ends as usual.
func TestIPFSymbolFilterCloseDuringUpdate(t *testing.T) {
	reading, answer := make(chan struct{}, 1), make(chan struct{})
	var first sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		created := false
		first.Do(func() { created = true })
		if !created {
			select {
			case reading <- struct{}{}:
			default:
			}
			<-answer
		}
		_, _ = w.Write([]byte(ipfOf("AAPL")))
	}))
	defer server.Close()
	var answerOnce sync.Once
	release := func() { answerOnce.Do(func() { close(answer) }) }
	defer release()

	f := newFilter(t, "ipf["+server.URL+"/p.ipf]")
	updated := make(chan error, 1)
	go func() { updated <- f.ForceUpdate() }()
	within := func(what string, done <-chan error) {
		t.Helper()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("%s: %v", what, err)
			}
		case <-time.After(20 * time.Second):
			t.Fatalf("%s does not end within 20 s", what)
		}
	}
	select {
	case <-reading:
	case <-time.After(20 * time.Second):
		t.Fatal("ForceUpdate does not read the source within 20 s")
	}
	closed := make(chan error, 1)
	go func() { closed <- f.Close() }()
	within("Close during an update", closed)
	if _, err := f.Accept("AAPL"); !errors.Is(err, ErrIPFSymbolFilterClosed) {
		t.Errorf("Accept after Close = %v; want ErrIPFSymbolFilterClosed", err)
	}
	release()
	within("ForceUpdate", updated)
}
