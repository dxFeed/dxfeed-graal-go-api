// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package ipf

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/auth"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/events"
)

// InstrumentProfileRequest reads instrument profiles from an address with timeouts and with a context that cancels the
// read; create it with NewInstrumentProfileRequest. It reads the same addresses as InstrumentProfileReader, but does not
// tell the last modification time of the source and whether it was complete.
//
//	profiles, err := ipf.NewInstrumentProfileRequest("https://example.com/profiles.ipf.gz").
//		WithUserAndPassword(user, password).WithReadTimeout(10 * time.Second).Read(ctx)
//
// A request needs no Close. Read may be called more than once and from several goroutines, but not at the same time as
// the With methods.
type InstrumentProfileRequest struct {
	address string
	// password and token are the credentials, at most one is set. They are behind pointers, so that printing the request
	// does not print them; the ones in the URL are a part of the address.
	password                    *native.ProfilePassword
	token                       *auth.Token
	connectTimeout, readTimeout *time.Duration
}

// NewInstrumentProfileRequest returns a request for the profiles of a file path or a URL without credentials; a .zip or
// .gz file is unpacked.
func NewInstrumentProfileRequest(address string) *InstrumentProfileRequest {
	return &InstrumentProfileRequest{address: address}
}

// WithUserAndPassword sets the user and the password of the basic authentication; they replace a token set before and
// take precedence over the ones in the URL.
func (r *InstrumentProfileRequest) WithUserAndPassword(user, password string) *InstrumentProfileRequest {
	r.password, r.token = &native.ProfilePassword{User: user, Password: password}, nil
	return r
}

// WithToken sets the authorization token; it replaces a user and a password set before and takes precedence over the
// ones in the URL. A nil token removes the credentials.
func (r *InstrumentProfileRequest) WithToken(token *auth.Token) *InstrumentProfileRequest {
	r.password, r.token = nil, token
	return r
}

// WithConnectTimeout sets how long the read may establish each connection; 0 means no limit but the one of the system,
// and a part of a millisecond is rounded up. Without it the timeout is 30 seconds or the value that the system property
// com.devexperts.io.URLInputStream.connectTimeout has when Read is called, in milliseconds.
func (r *InstrumentProfileRequest) WithConnectTimeout(timeout time.Duration) *InstrumentProfileRequest {
	r.connectTimeout = &timeout
	return r
}

// WithReadTimeout sets how long the server may send nothing before the read fails; it does not limit the duration of
// the whole read, which the context of Read does. 0 means no limit, and a part of a millisecond is rounded up. Without
// it the timeout is 60 seconds or the value that the system property com.devexperts.io.URLInputStream.readTimeout has
// when Read is called, in milliseconds.
func (r *InstrumentProfileRequest) WithReadTimeout(timeout time.Duration) *InstrumentProfileRequest {
	r.readTimeout = &timeout
	return r
}

// Read reads the profiles; without profiles in the source the result is nil. When the context is done first, it cancels
// the read and returns the error of the context at once; a context that is done already makes no request. It fails when
// a timeout is negative or longer than math.MaxInt32 milliseconds (almost 25 days), or a string has a NUL character.
//
// The cancel closes the connection to the server. Only a read that resolves the host name or connects goes on in the
// background until that step ends, by the connect timeout at the latest; one that sets up the tunnel of a proxy for
// HTTPS goes on until the timeouts. So keep the timeouts above 0 even if each read has a context: at most 16 of these
// reads run at once in a process, those in the background included, and further ones wait for their turn or for the end
// of their context. After the cancel of a read of a local file the file may stay open until the garbage collection of
// the SDK, so that Windows does not let it be removed or replaced.
//
// The cancel may also break another read of the same server that runs at the same time and reuses the connection: that
// read fails with a java.net.SocketException ("Socket closed") and may be repeated.
//
// api.Shutdown cancels the running reads: they return api.ErrShutdown, and so do the later ones.
// api.CloseAllAndAwaitTermination cancels the running reads too: they return api.ErrPromiseCancelled.
func (r *InstrumentProfileRequest) Read(ctx context.Context) ([]*events.InstrumentProfile, error) {
	connectTimeout, err := timeoutMillis("connect", r.connectTimeout)
	if err != nil {
		return nil, err
	}
	readTimeout, err := timeoutMillis("read", r.readTimeout)
	if err != nil {
		return nil, err
	}
	request := native.ProfileRequest{Address: r.address, ConnectTimeout: connectTimeout, ReadTimeout: readTimeout}
	switch {
	case r.password != nil:
		request.Credentials = r.password
	case r.token != nil:
		request.Credentials = &native.ProfileToken{Scheme: r.token.Scheme(), Value: r.token.Value()}
	}
	return request.Read(ctx)
}

// timeoutMillis returns the timeout in milliseconds, nil if it is not set.
func timeoutMillis(name string, timeout *time.Duration) (*int32, error) {
	if timeout == nil {
		return nil, nil
	}
	millis, err := native.TimeoutMillis(*timeout, math.MaxInt32)
	if err != nil {
		return nil, fmt.Errorf("ipf: %s timeout: %w", name, err)
	}
	result := int32(millis)
	return &result, nil
}
