// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package ipf

import (
	"io"
	"math"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
)

// The filter owns a native object: close it.
var _ io.Closer = (*IPFSymbolFilter)(nil)

// ErrIPFSymbolFilterClosed is returned by the methods of an IPFSymbolFilter after its Close. Check it with errors.Is.
var ErrIPFSymbolFilterClosed = native.ErrIPFSymbolFilterClosed

// IPFSymbolFilter accepts the symbols of an instrument profile source, a file or a URL. It keeps the symbols of the
// source and reads them again with Update.
//
// The methods may be called from any goroutine. Close the filter when it is no longer needed: it is not closed by the
// garbage collector.
type IPFSymbolFilter struct {
	h *native.IPFSymbolFilterHandle
}

// NewIPFSymbolFilter reads an instrument profile source and creates a filter that accepts its symbols.
//
// The specification is "ipf[<address>]" or "ipf[<address>,<option>,...]", as in a filter of a feed or of an address.
// The address is a file path, a URL or host:port, see ResolveSourceURL. In the brackets a backslash escapes the next
// character: escape a comma, a bracket or a backslash of the address with it; a Windows path may have slashes instead.
// The part in the brackets alone is a specification too; a backslash is a part of the path there. The options are:
//   - update=<period>, such as update=1h: the filter is dynamic;
//   - schedule=<trading hours>: Update does nothing during the trading sessions. It needs update; without a value it
//     uses the trading hours of the profiles;
//   - user=<name> and password=<password>: the credentials for the source.
//
// A dynamic filter updates on its own only while a feed or an address uses a filter with the same specification.
// Otherwise the program calls Update, whatever the period is.
//
// The dynamic filters with the same specification share their symbols, so an update of one is an update of all; the
// user and the password are not compared. The filters without the option update are independent.
//
// The call blocks while it reads the source, by default up to 30 seconds for the connect and 60 seconds for each read,
// and cannot be cancelled. If the source cannot be read, it returns an error.
func NewIPFSymbolFilter(specification string) (*IPFSymbolFilter, error) {
	h, err := native.NewIPFSymbolFilter(specification)
	if err != nil {
		return nil, err
	}
	return &IPFSymbolFilter{h: h}, nil
}

// Accept reports whether the filter accepts the symbol: a symbol of the source, also with attributes, such as
// "AAPL{=d}" for AAPL, or the wildcard "*".
func (f *IPFSymbolFilter) Accept(symbol string) (bool, error) {
	return f.h.Accept(symbol)
}

// Update checks the source and reads it again if its modification time has changed or is unknown. If the source cannot
// be read, the filter keeps its symbols and Update returns an error.
//
// With the option schedule Update does nothing during a trading session, and a failure is not reported: compare
// LastChecked before and after the call.
//
// The call blocks like NewIPFSymbolFilter and cannot be cancelled.
func (f *IPFSymbolFilter) Update() error {
	return f.h.Update()
}

// ForceUpdate reads the source again, whatever its modification time and the option schedule are. If the source cannot
// be read, the filter keeps its symbols and ForceUpdate returns an error; an automatic update of the same dynamic
// filter at that moment can hide the failure.
//
// The call blocks like NewIPFSymbolFilter and cannot be cancelled.
func (f *IPFSymbolFilter) ForceUpdate() error {
	return f.h.ForceUpdate()
}

// NumberOfSymbols returns the number of the symbols of the filter.
func (f *IPFSymbolFilter) NumberOfSymbols() (int, error) {
	n, err := f.h.NumberOfSymbols()
	return int(n), err
}

// LastModified returns the modification time of the source that the filter has read, or the zero time if it is unknown.
func (f *IPFSymbolFilter) LastModified() (time.Time, error) {
	return knownTime(f.h.LastModifiedMillis())
}

// LastLoaded returns the time when the symbols were read. An update that finds the same symbols does not change it.
func (f *IPFSymbolFilter) LastLoaded() (time.Time, error) {
	return knownTime(f.h.LastLoadedMillis())
}

// LastChecked returns the time of the last successful check of the source: a read, or an update that found the source
// unchanged.
func (f *IPFSymbolFilter) LastChecked() (time.Time, error) {
	return knownTime(f.h.LastCheckedMillis())
}

// UpdatePeriod returns the value of the option update, or 0 if the filter is not dynamic.
func (f *IPFSymbolFilter) UpdatePeriod() (time.Duration, error) {
	millis, err := f.h.UpdatePeriodMillis()
	if err != nil {
		return 0, err
	}
	if millis > math.MaxInt64/int64(time.Millisecond) {
		return math.MaxInt64, nil
	}
	return time.Duration(millis) * time.Millisecond, nil
}

// IsDynamic reports whether the filter has the option update with a period above zero.
func (f *IPFSymbolFilter) IsDynamic() (bool, error) {
	return f.h.IsDynamic()
}

// Close releases the filter. It does not wait for the running calls, they end as usual. The other methods return
// ErrIPFSymbolFilterClosed after it, later calls of Close do nothing.
func (f *IPFSymbolFilter) Close() error {
	return f.h.Close()
}

// knownTime converts milliseconds since the Unix epoch; 0 means an unknown time.
func knownTime(millis int64, err error) (time.Time, error) {
	if err != nil || millis == 0 {
		return time.Time{}, err
	}
	return time.UnixMilli(millis), nil
}
