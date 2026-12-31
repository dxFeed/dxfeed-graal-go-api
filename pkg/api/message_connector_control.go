// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native"
)

// ErrMessageConnectorClosed is returned by the methods of a MessageConnector after its Close. Check it with errors.Is.
var ErrMessageConnectorClosed = native.ErrMessageConnectorClosed

// MessageConnector controls one message connector of an endpoint, such as the connection to one of several addresses:
// it stops, starts and reconnects this connector, while the others go on. DXEndpoint.MessageConnectors returns the
// connectors of an endpoint.
//
// A stopped connector stays in the endpoint and starts again only through a MessageConnector: with Start, Restart or
// Reconnect. DXEndpoint.Reconnect and a DXEndpoint.Connect to the same address leave it stopped, so an endpoint with
// all its connectors stopped stays not connected.
//
// A connector that its endpoint closed (with a Connect to another address, a Disconnect or the close of the endpoint)
// cannot be started again: the methods succeed and change nothing except the reconnect delay.
//
// The methods may be called from any goroutine. Close the object when it is no longer needed: it is not closed by the
// garbage collector.
type MessageConnector struct {
	h *native.MessageConnectorHandle
}

// MessageConnectors returns an object that controls each message connector of the endpoint, in the order of
// Connectors. Each call returns new objects of the current connectors; a Connect to another address replaces the
// connectors. Close each object. To only read the connectors, call Connectors.
func (e *DXEndpoint) MessageConnectors() ([]*MessageConnector, error) {
	handles, err := e.endpointHandle.MessageConnectors()
	if err != nil {
		return nil, err
	}
	result := make([]*MessageConnector, len(handles))
	for i, h := range handles {
		result[i] = &MessageConnector{h: h}
	}
	return result, nil
}

// Info returns a snapshot of the connector.
func (c *MessageConnector) Info() (MessageConnectorInfo, error) {
	d, err := c.h.Info()
	if err != nil {
		return MessageConnectorInfo{}, err
	}
	return newMessageConnectorInfo(d), nil
}

// Start starts a stopped connector: it connects or listens again with the address and the settings it had. It does
// nothing if the connector is started.
func (c *MessageConnector) Start() error {
	return c.h.Start()
}

// Stop closes the connections of the connector, and a server stops listening; the connector does not connect again
// until it is started. The call does not wait until the threads of the connector end: call StopAndWait instead of it
// for that, not after it.
func (c *MessageConnector) Stop() error {
	return c.h.Stop()
}

// StopAndWait stops the connector, as Stop, and waits until the threads that read and write its connections end. It
// waits only if it stops a started connector itself: if the connector is already stopped, it returns at once, while
// its threads may still be ending. The wait goes on for as long as other goroutines keep restarting the connector.
//
// If ctx is already done, the call stops the connector without a wait and returns ctx.Err(). If ctx ends during the
// call, it returns ctx.Err(), and the stop and the wait go on in the background, also after Close.
//
// In a MessageConnectorListener the call holds up the later calls of the connector listeners of all endpoints. Do not
// wait in a listener of the log (logging.SetListener): the threads of the connector may wait for that listener.
func (c *MessageConnector) StopAndWait(ctx context.Context) error {
	if ctx.Err() != nil {
		if err := c.h.Stop(); err != nil {
			return err
		}
		return ctx.Err()
	}
	stop, err := c.h.PrepareStopAndWait()
	if err != nil {
		return err
	}
	return runWithContext(ctx, stop)
}

// Restart stops the connector and starts it again, so its connections are closed and opened anew and a server listens
// anew. A stopped connector is started.
func (c *MessageConnector) Restart() error {
	return c.h.Restart()
}

// Reconnect closes the connections of the connector and connects again. A stopped connector is started, unlike with
// DXEndpoint.Reconnect.
func (c *MessageConnector) Reconnect() error {
	return c.h.Reconnect()
}

// ReconnectDelay returns the reconnect delay of the connector: the minimum time between the starts of two connects
// after a failed connect or a dropped connection. The SDK extends the rest of the delay randomly up to twice, so that
// clients do not reconnect all at once; a connection that lasted longer than the delay is connected again without a
// pause.
func (c *MessageConnector) ReconnectDelay() (time.Duration, error) {
	millis, err := c.h.ReconnectDelayMillis()
	if err != nil {
		return 0, err
	}
	if millis > math.MaxInt64/int64(time.Millisecond) {
		return math.MaxInt64, nil
	}
	return time.Duration(millis) * time.Millisecond, nil
}

// SetReconnectDelay sets the reconnect delay of the connector: see ReconnectDelay. A new delay restarts a started
// connector, so its connections are closed and opened anew; the same delay changes nothing. The SDK keeps whole
// milliseconds: a shorter delay is rounded up to 1 ms. A negative delay is an error.
func (c *MessageConnector) SetReconnectDelay(delay time.Duration) error {
	if delay < 0 {
		return fmt.Errorf("dxfeed: the reconnect delay is negative: %v", delay)
	}
	millis := delay.Milliseconds()
	if millis == 0 && delay > 0 {
		millis = 1
	}
	return c.h.SetReconnectDelayMillis(millis)
}

// Close releases the object; the connector goes on as it is. The other methods return ErrMessageConnectorClosed after
// it, later calls of Close do nothing. The object may be closed before or after its endpoint.
func (c *MessageConnector) Close() error {
	return c.h.Close()
}
