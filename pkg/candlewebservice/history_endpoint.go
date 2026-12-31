// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package candlewebservice downloads the history of candles and other time series events from the dxFeed candle web
// service with HistoryEndpoint, without a feed connection:
//
//	endpoint, err := candlewebservice.NewHistoryEndpointBuilder().
//		WithAddress("https://tools.dxfeed.com/candledata").
//		WithUserName(user).
//		WithPassword(password).
//		Build()
//	...
//	events, err := endpoint.GetTimeSeries(eventcodes.Candle, osub.Candle(candle.NewCandleSymbol("AAPL{=d}")), from, to)
//
// GetTimeSeriesContext is the same request with a context that cancels it.
package candlewebservice

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/auth"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
)

// Compression is the compression of the data that the service sends.
type Compression int32

const (
	// CompressionNone requests the data without compression.
	CompressionNone Compression = iota
	// CompressionZip requests the data in a zip archive; the default.
	CompressionZip
	// CompressionGzip requests the data compressed with gzip.
	CompressionGzip
)

// String returns the name of the compression, such as "Zip".
func (c Compression) String() string {
	switch c {
	case CompressionNone:
		return "None"
	case CompressionZip:
		return "Zip"
	case CompressionGzip:
		return "Gzip"
	default:
		return fmt.Sprintf("Compression(%d)", int32(c))
	}
}

// Format is the format of the data that the service sends.
type Format int32

const (
	// FormatText requests the data in the text format of the dxFeed tape files.
	FormatText Format = iota
	// FormatCsv requests the data as comma-separated values.
	FormatCsv
	// FormatBinary requests the data in the binary format of the dxFeed tape files; the default.
	FormatBinary
)

// String returns the name of the format, such as "Binary".
func (f Format) String() string {
	switch f {
	case FormatText:
		return "Text"
	case FormatCsv:
		return "Csv"
	case FormatBinary:
		return "Binary"
	default:
		return fmt.Sprintf("Format(%d)", int32(f))
	}
}

// HistoryEndpointBuilder collects the settings of a HistoryEndpoint; create it with NewHistoryEndpointBuilder. Each
// With method changes the builder and returns it, so the calls chain. A builder is not safe for concurrent use.
type HistoryEndpointBuilder struct {
	address, userName, password, authToken *string
	compression                            Compression
	format                                 Format
	connectTimeout, readTimeout            *time.Duration
}

// NewHistoryEndpointBuilder returns a builder with the zip compression and the binary format; the address, the user
// name, the password, the authentication token and the timeouts are not set.
func NewHistoryEndpointBuilder() *HistoryEndpointBuilder {
	return &HistoryEndpointBuilder{compression: CompressionZip, format: FormatBinary}
}

// WithAddress sets the address of the service, such as "https://tools.dxfeed.com/candledata"; it is required.
func (b *HistoryEndpointBuilder) WithAddress(address string) *HistoryEndpointBuilder {
	b.address = &address
	return b
}

// WithUserName sets the user name of the basic authentication.
func (b *HistoryEndpointBuilder) WithUserName(userName string) *HistoryEndpointBuilder {
	b.userName = &userName
	return b
}

// WithPassword sets the password of the basic authentication.
func (b *HistoryEndpointBuilder) WithPassword(password string) *HistoryEndpointBuilder {
	b.password = &password
	return b
}

// WithAuthToken sets the authentication token, which the requests send as a bearer token.
func (b *HistoryEndpointBuilder) WithAuthToken(authToken string) *HistoryEndpointBuilder {
	b.authToken = &authToken
	return b
}

// WithToken sets the credentials from an auth.Token: the user name and the password of a Basic token, otherwise the
// value of the token, which the requests send as a bearer token. A nil token clears the authentication token.
func (b *HistoryEndpointBuilder) WithToken(token *auth.Token) *HistoryEndpointBuilder {
	if token == nil {
		b.authToken = nil
		return b
	}
	if user, basic := token.User(); basic {
		password, _ := token.Password()
		return b.WithUserName(user).WithPassword(password)
	}
	return b.WithAuthToken(token.Value())
}

// WithCompression sets the compression of the data.
func (b *HistoryEndpointBuilder) WithCompression(compression Compression) *HistoryEndpointBuilder {
	b.compression = compression
	return b
}

// WithFormat sets the format of the data.
func (b *HistoryEndpointBuilder) WithFormat(format Format) *HistoryEndpointBuilder {
	b.format = format
	return b
}

// WithConnectTimeout sets how long a request may establish the connection to the service; 0 means no limit but the one
// of the system, and a part of a millisecond is rounded up. Without it the timeout is 30 seconds or the value of the system property
// com.devexperts.io.URLInputStream.connectTimeout.
func (b *HistoryEndpointBuilder) WithConnectTimeout(timeout time.Duration) *HistoryEndpointBuilder {
	b.connectTimeout = &timeout
	return b
}

// WithReadTimeout sets how long the service may send nothing before a request fails; it does not limit the duration of
// the whole request, which the context of GetTimeSeriesContext does. 0 means no limit, and a part of a millisecond is
// rounded up. Without it the timeout is 60 seconds or the value of the system property
// com.devexperts.io.URLInputStream.readTimeout.
func (b *HistoryEndpointBuilder) WithReadTimeout(timeout time.Duration) *HistoryEndpointBuilder {
	b.readTimeout = &timeout
	return b
}

// Build creates an endpoint with the current settings; later changes of the builder do not affect it. It fails when
// the address is not set or empty, the compression or the format is unknown, or a timeout is negative or longer than
// math.MaxInt32 milliseconds (almost 25 days). Close the endpoint when it is no longer needed.
func (b *HistoryEndpointBuilder) Build() (*HistoryEndpoint, error) {
	if b.address == nil || *b.address == "" {
		return nil, errors.New("candlewebservice: the address of the history endpoint is not set")
	}
	if b.compression < CompressionNone || b.compression > CompressionGzip {
		return nil, fmt.Errorf("candlewebservice: unknown compression %v", b.compression)
	}
	if b.format < FormatText || b.format > FormatBinary {
		return nil, fmt.Errorf("candlewebservice: unknown format %v", b.format)
	}
	connectTimeout, err := timeoutMillis("connect", b.connectTimeout)
	if err != nil {
		return nil, err
	}
	readTimeout, err := timeoutMillis("read", b.readTimeout)
	if err != nil {
		return nil, err
	}
	handle, err := native.NewHistoryEndpointHandle(native.HistoryEndpointSettings{
		Address:        b.address,
		UserName:       b.userName,
		Password:       b.password,
		AuthToken:      b.authToken,
		Compression:    int32(b.compression),
		Format:         int32(b.format),
		ConnectTimeout: connectTimeout,
		ReadTimeout:    readTimeout,
	})
	if err != nil {
		return nil, err
	}
	return &HistoryEndpoint{handle: handle, address: *b.address, compression: b.compression, format: b.format}, nil
}

// timeoutMillis returns the timeout in milliseconds, nil if it is not set.
func timeoutMillis(name string, timeout *time.Duration) (*int32, error) {
	if timeout == nil {
		return nil, nil
	}
	millis, err := native.TimeoutMillis(*timeout, math.MaxInt32)
	if err != nil {
		return nil, fmt.Errorf("candlewebservice: %s timeout: %w", name, err)
	}
	result := int32(millis)
	return &result, nil
}

var errClosed = errors.New("candlewebservice: the history endpoint is closed")

// HistoryEndpoint downloads time series events from the dxFeed candle web service; create it with
// NewHistoryEndpointBuilder. It may be used from several goroutines; Close waits for the running requests.
type HistoryEndpoint struct {
	// mu guards closed and the start of a request against Close. The requests do not hold it while they run: a request
	// that starts while Close waits would wait too, whatever its context says.
	mu          sync.Mutex
	closed      bool
	running     sync.WaitGroup
	handle      *native.HistoryEndpointHandle
	address     string
	compression Compression
	format      Format
}

// Address returns the address of the service.
func (e *HistoryEndpoint) Address() string { return e.address }

// Compression returns the compression of the data.
func (e *HistoryEndpoint) Compression() Compression { return e.compression }

// Format returns the format of the data.
func (e *HistoryEndpoint) Format() Format { return e.format }

// GetTimeSeries downloads the events of the type and the symbol within the time range from from to to, such as the
// candles of osub.Candle(candle.NewCandleSymbol("AAPL{=d}")) or the TimeAndSale events of osub.String("AAPL"). The
// type must be a time series event, such as Candle or TimeAndSale. It blocks while the request runs and returns the
// events in the order the service sends them, *candle.Candle values for Candle; an event of a type that the Go API
// does not support yet is skipped. The result may be empty.
func (e *HistoryEndpoint) GetTimeSeries(code eventcodes.EventCode, symbol osub.Symbol, from, to time.Time) ([]any,
	error) {
	if err := e.start(symbol, from, to); err != nil {
		return nil, err
	}
	defer e.running.Done()
	return e.handle.TimeSeries(code.NativeCode(), symbol, from.UnixMilli(), to.UnixMilli())
}

// GetTimeSeriesContext is GetTimeSeries that ends with the context: when the context is done first, it cancels the
// request and returns the error of the context at once; a context that is done already makes no request.
//
// The cancel closes the connection to the service. Only a request that resolves the host name or connects goes on in
// the background until that step ends, by the connect timeout at the latest; one that sets up the tunnel of a proxy
// for HTTPS goes on until the timeouts. So keep the timeouts above 0 even if each request has a context: at most 16 of
// these requests run at once in a process, those in the background included, and further ones wait for their turn or
// for the end of their context.
//
// api.Shutdown cancels the running requests: they return api.ErrShutdown, and so do the later ones.
func (e *HistoryEndpoint) GetTimeSeriesContext(ctx context.Context, code eventcodes.EventCode, symbol osub.Symbol, from,
	to time.Time) ([]any, error) {
	if err := e.start(symbol, from, to); err != nil {
		return nil, err
	}
	defer e.running.Done()
	return e.handle.TimeSeriesContext(ctx, code.NativeCode(), symbol, from.UnixMilli(), to.UnixMilli())
}

// start checks the arguments of a request and counts it as running, unless the endpoint is closed.
func (e *HistoryEndpoint) start(symbol osub.Symbol, from, to time.Time) error {
	if symbol == nil {
		return errors.New("candlewebservice: the symbol is nil")
	}
	if to.Before(from) {
		return fmt.Errorf("candlewebservice: the time range ends (%v) before it starts (%v)", to, from)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errClosed
	}
	e.running.Add(1)
	return nil
}

// Close waits for the running requests and releases the endpoint; the requests after it fail. It does not cancel the
// running requests: the context of GetTimeSeriesContext does. Close may be called more than once.
func (e *HistoryEndpoint) Close() error {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	e.running.Wait()
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.handle.Free()
}
