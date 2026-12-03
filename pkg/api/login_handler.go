// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/dxfeed/dxfeed-graal-go-api/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/auth"
)

// ErrLoginHandlerClosed is returned by the methods of a closed LoginHandler and by the answers to its requests after
// the close. Check it with errors.Is.
//
// # Experimental
//
// This error belongs to the login handler, which is experimental: it may change or be removed in a minor release.
var ErrLoginHandlerClosed = errors.New("dxfeed: the login handler is closed")

// ErrLoginRequestAnswered is returned by an answer to a LoginRequest that is already answered. Check it with
// errors.Is.
//
// # Experimental
//
// This error belongs to the login handler, which is experimental: it may change or be removed in a minor release.
var ErrLoginRequestAnswered = errors.New("dxfeed: the login request is already answered")

// LoginHandler is a source of the tokens of the connections of an endpoint that can renew a token without a restart
// and answer the login requests of a server from Go code. Connect an endpoint to the address that Address returns.
//
// The handler keeps a current token: the initial one, the last one given to SetToken or the token of the last
// completed request. A new connection and a login request of a server send the current token, if it differs from the
// token sent before, without calling the function of the handler. The function is called when there is no current
// token or the server rejected the token that was sent; the reason of the request tells which ("LOGIN Required",
// "Access denied", "UNAUTHORIZED" for dxLink). A connection that is already authorized keeps its token until it
// connects again: call DXEndpoint.Reconnect after SetToken to switch at once.
//
// Close the handler when it is no longer needed: it is not closed by the garbage collector.
//
// # Experimental
//
// The login handler is experimental in the Graal Native SDK and in the Go API: it may change or be removed in a
// minor release.
type LoginHandler struct {
	name   string
	fn     func(*LoginRequest)
	h      *native.LoginHandlerHandle
	closed atomic.Bool
	// native orders the calls of the native handler: SetToken holds it for reading, Close for writing while it
	// releases the handler, so no call uses a released handler.
	native sync.RWMutex

	mu      sync.Mutex
	pending map[*LoginRequest]struct{}
}

// LoginRequest is a request of a server for a token, passed to the function of a LoginHandler. Answer it once with
// Complete or Fail, from any goroutine, during the call of the function or later. A request that is not answered
// stays pending until the handler is closed, which fails it.
//
// # Experimental
//
// The login handler is experimental: this type may change or be removed in a minor release.
type LoginRequest struct {
	handler *LoginHandler
	reason  string

	mu      sync.Mutex
	request *native.LoginRequestHandle // nil once answered or closed
	closed  bool
}

var loginHandlerCount atomic.Uint64

// NewLoginHandler creates a login handler with the initial token (nil for none) and the function that gets its login
// requests. The function runs on a goroutine of its own for each request, so it may block, for example to fetch a
// token over HTTP; a panic of the function is logged and fails its request.
//
// # Experimental
//
// The login handler is experimental: this function may change or be removed in a minor release.
func NewLoginHandler(initial *auth.Token, fn func(request *LoginRequest)) (*LoginHandler, error) {
	if fn == nil {
		return nil, errors.New("dxfeed: the function of a login handler is nil")
	}
	var suffix [4]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return nil, err
	}
	l := &LoginHandler{
		name:    fmt.Sprintf("go-login-%d-%s", loginHandlerCount.Add(1), hex.EncodeToString(suffix[:])),
		fn:      fn,
		pending: map[*LoginRequest]struct{}{},
	}
	h, err := native.NewLoginHandler(l.name, authorization(initial), loginDispatcher{l})
	if err != nil {
		return nil, err
	}
	l.h = h
	return l, nil
}

func authorization(token *auth.Token) *string {
	if token == nil {
		return nil
	}
	s := token.HTTPAuthorization()
	return &s
}

// Address returns the address that connects through the handler: the address with the login property of the
// handler added to its properties ("host:port[login=callback:<name>]"). It takes one address of a QTP or dxLink
// server; a group of addresses ("(a)(b)"), a file or tape address and an address that already has a login property
// are errors.
//
// # Experimental
//
// The login handler is experimental: this method may change or be removed in a minor release.
func (l *LoginHandler) Address(address string) (string, error) {
	if l.closed.Load() {
		return "", ErrLoginHandlerClosed
	}
	if strings.TrimSpace(address) == "" {
		return "", errors.New("dxfeed: the address is empty")
	}
	// The errors do not quote the address: it may hold a token or a password.
	if strings.ContainsAny(address, "()") {
		return "", errors.New("dxfeed: a login handler takes one address, not a group")
	}
	lower := strings.ToLower(address)
	if strings.HasPrefix(lower, "file:") || strings.HasPrefix(lower, "tape:") {
		return "", errors.New("dxfeed: a file or tape address has no login")
	}
	if strings.Contains(lower, "login=") {
		return "", errors.New("dxfeed: the address already has a login property")
	}
	property := "login=callback:" + l.name
	// A trailing "[...]" after the host holds the properties; "[" at the start or after "/", "@" or ":" is an IPv6
	// host ("[::1]", "dxlink:wss://[::1]").
	if strings.HasSuffix(address, "]") {
		if open := strings.LastIndexByte(address, '['); open > 0 && !strings.ContainsRune("/@:", rune(address[open-1])) {
			if open == len(address)-2 {
				return address[:open+1] + property + "]", nil
			}
			return address[:len(address)-1] + "," + property + "]", nil
		}
	}
	return address + "[" + property + "]", nil
}

// SetToken replaces the current token of the handler; nil clears it, so the next connection or login request calls
// the function. A connection that is already authorized keeps working and sends the new token when it connects again.
//
// # Experimental
//
// The login handler is experimental: this method may change or be removed in a minor release.
func (l *LoginHandler) SetToken(token *auth.Token) error {
	l.native.RLock()
	defer l.native.RUnlock()
	if l.closed.Load() {
		return ErrLoginHandlerClosed
	}
	return l.h.SetToken(authorization(token))
}

// Close clears the current token, fails the pending requests and frees the handler: its function is not called for
// new requests, and an endpoint can no longer connect to its address. The connections already made through the
// handler keep working; a later login request of their servers fails. Close may be called from the function of the
// handler; later calls do nothing.
//
// # Experimental
//
// The login handler is experimental: this method may change or be removed in a minor release.
func (l *LoginHandler) Close() error {
	if !l.closed.CompareAndSwap(false, true) {
		return nil
	}
	// Without a token the connections bound to the released handler do not send the old one when they reconnect.
	l.native.Lock()
	err := errors.Join(l.h.SetToken(nil), l.h.Release())
	l.native.Unlock()
	l.mu.Lock()
	pending := l.pending
	l.pending = nil
	l.mu.Unlock()
	for r := range pending {
		err = errors.Join(err, r.close())
	}
	return err
}

func (l *LoginHandler) dispatch(request *native.LoginRequestHandle, reason string) {
	r := &LoginRequest{handler: l, reason: reason, request: request}
	l.mu.Lock()
	if l.closed.Load() || l.pending == nil {
		l.mu.Unlock()
		// The release of the handler fails the request.
		_ = request.Free()
		return
	}
	l.pending[r] = struct{}{}
	l.mu.Unlock()
	go l.run(r)
}

func (l *LoginHandler) run(r *LoginRequest) {
	defer func() {
		if p := recover(); p != nil {
			native.LogPanic("login handler", p)
			_ = r.Fail("the function of the login handler panicked")
		}
	}()
	l.fn(r)
}

func (l *LoginHandler) forget(r *LoginRequest) {
	l.mu.Lock()
	delete(l.pending, r)
	l.mu.Unlock()
}

// loginDispatcher passes the requests of the SDK to a LoginHandler; the native layer holds it, not the handler.
type loginDispatcher struct {
	l *LoginHandler
}

func (d loginDispatcher) OnLoginRequest(request *native.LoginRequestHandle, reason string) {
	d.l.dispatch(request, reason)
}

// Reason returns the text of the server, for example "LOGIN Required" for the first login or "Access denied" when
// the server rejected the token.
//
// # Experimental
//
// The login handler is experimental: this method may change or be removed in a minor release.
func (r *LoginRequest) Reason() string {
	return r.reason
}

// Complete answers the request with a token: the connection sends it to the server, and it becomes the current token
// of the handler unless SetToken or another request changed the current token after this request was made. A nil
// token is an error and leaves the request pending. An answer after the first one returns ErrLoginRequestAnswered,
// after the close of the handler ErrLoginHandlerClosed.
//
// # Experimental
//
// The login handler is experimental: this method may change or be removed in a minor release.
func (r *LoginRequest) Complete(token *auth.Token) error {
	if token == nil {
		return errors.New("dxfeed: the token of a login request is nil")
	}
	return r.answer(func(request *native.LoginRequestHandle) error {
		return request.Complete(token.HTTPAuthorization())
	})
}

// Fail fails the request, for example when no token can be obtained; the SDK logs the message, which must not hold a
// secret. The connection stays without data until the server closes it; to try again sooner, call SetToken and
// DXEndpoint.Reconnect. An answer after the first one returns ErrLoginRequestAnswered, after the close of the handler
// ErrLoginHandlerClosed.
//
// # Experimental
//
// The login handler is experimental: this method may change or be removed in a minor release.
func (r *LoginRequest) Fail(message string) error {
	return r.answer(func(request *native.LoginRequestHandle) error {
		return request.Fail(message)
	})
}

func (r *LoginRequest) answer(call func(*native.LoginRequestHandle) error) error {
	r.mu.Lock()
	if r.closed || r.handler.closed.Load() {
		r.mu.Unlock()
		return ErrLoginHandlerClosed
	}
	if r.request == nil {
		r.mu.Unlock()
		return ErrLoginRequestAnswered
	}
	if err := call(r.request); err != nil {
		// The request stays pending: the SDK did not take the answer.
		r.mu.Unlock()
		return err
	}
	request := r.request
	r.request = nil
	r.mu.Unlock()
	r.handler.forget(r)
	return request.Free()
}

// close drops a pending request at the close of its handler; the SDK has already failed it.
func (r *LoginRequest) close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	if r.request == nil {
		return nil
	}
	request := r.request
	r.request = nil
	return request.Free()
}
