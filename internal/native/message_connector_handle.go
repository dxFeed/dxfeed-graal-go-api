// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
*/
import "C"
import (
	"errors"
	"unsafe"
)

// ErrMessageConnectorClosed is returned by the methods of a MessageConnectorHandle after Close.
var ErrMessageConnectorClosed = errors.New("dxfeed: the message connector object is closed")

// MessageConnectorHandle holds a handle of a message connector of the SDK. Its methods may be called from several
// goroutines, also together with Close: the last running call releases the handle then.
type MessageConnectorHandle struct {
	*sharedHandle
}

// MessageConnectors returns a handle of each message connector of the endpoint, in the order of Connectors.
func (e *DXEndpointHandle) MessageConnectors() ([]*MessageConnectorHandle, error) {
	ptr := e.ptr()
	if ptr == nil {
		return nil, errors.New("native: the endpoint is closed")
	}
	var result []*MessageConnectorHandle
	err := executeInIsolateThread(func(thread *isolateThread) error {
		var list *C.dxfg_v4_message_connector_list
		if err := checkStatus(thread, C.dxfg_v4_DXEndpoint_getConnectors(thread.ptr, ptr, &list)); err != nil {
			return err
		}
		defer C.dxfg_v4_message_connector_list_release(thread.ptr, list)
		if list == nil || list.elements == nil || list.size <= 0 {
			return nil
		}
		for _, c := range unsafe.Slice(list.elements, int(list.size)) {
			if c == nil {
				continue
			}
			var clone *C.dxfg_v4_java_object_handler
			if err := checkStatus(thread, C.dxfg_v4_JavaObjectHandler_clone(thread.ptr,
				(*C.dxfg_v4_java_object_handler)(unsafe.Pointer(c)), &clone)); err != nil {
				return err
			}
			result = append(result, &MessageConnectorHandle{newSharedHandle(unsafe.Pointer(clone), ErrMessageConnectorClosed)})
		}
		return nil
	})
	if err != nil {
		for _, h := range result {
			err = errors.Join(err, h.Close())
		}
		return nil, err
	}
	return result, nil
}

// use runs call with the connector, which stays valid until call returns.
func (h *MessageConnectorHandle) use(call func(*isolateThread, *C.dxfg_v4_message_connector_t) error) error {
	return h.sharedHandle.use(func(thread *isolateThread, ptr unsafe.Pointer) error {
		return call(thread, (*C.dxfg_v4_message_connector_t)(ptr))
	})
}

// Info returns a snapshot of the connector.
func (h *MessageConnectorHandle) Info() (MessageConnectorData, error) {
	var d MessageConnectorData
	err := h.use(func(thread *isolateThread, c *C.dxfg_v4_message_connector_t) (err error) {
		d, err = readMessageConnector(thread, c)
		return err
	})
	return d, err
}

// Start starts a stopped connector.
func (h *MessageConnectorHandle) Start() error {
	return h.use(func(thread *isolateThread, c *C.dxfg_v4_message_connector_t) error {
		return checkStatus(thread, C.dxfg_v4_MessageConnector_start(thread.ptr, c))
	})
}

// Stop stops the connector.
func (h *MessageConnectorHandle) Stop() error {
	return h.use(func(thread *isolateThread, c *C.dxfg_v4_message_connector_t) error {
		return checkStatus(thread, C.dxfg_v4_MessageConnector_stop(thread.ptr, c))
	})
}

// PrepareStopAndWait returns a function that stops the connector and waits until its threads end. Run it once, on any
// goroutine: the handle stays valid for it, also if Close is called before it runs.
func (h *MessageConnectorHandle) PrepareStopAndWait() (func() error, error) {
	if err := h.acquire(); err != nil {
		return nil, err
	}
	return func() error {
		return h.run(func(thread *isolateThread, ptr unsafe.Pointer) error {
			return checkStatus(thread, C.dxfg_v4_MessageConnector_stopAndWait(thread.ptr,
				(*C.dxfg_v4_message_connector_t)(ptr)))
		})
	}, nil
}

// Restart stops the connector and starts it again.
func (h *MessageConnectorHandle) Restart() error {
	return h.use(func(thread *isolateThread, c *C.dxfg_v4_message_connector_t) error {
		return checkStatus(thread, C.dxfg_v4_MessageConnector_restart(thread.ptr, c))
	})
}

// Reconnect closes the connections of the connector and connects again.
func (h *MessageConnectorHandle) Reconnect() error {
	return h.use(func(thread *isolateThread, c *C.dxfg_v4_message_connector_t) error {
		return checkStatus(thread, C.dxfg_v4_MessageConnector_reconnect(thread.ptr, c))
	})
}

// ReconnectDelayMillis returns the reconnect delay of the connector.
func (h *MessageConnectorHandle) ReconnectDelayMillis() (int64, error) {
	var delay C.int64_t
	err := h.use(func(thread *isolateThread, c *C.dxfg_v4_message_connector_t) error {
		return checkStatus(thread, C.dxfg_v4_MessageConnector_getReconnectDelay(thread.ptr, c, &delay))
	})
	return int64(delay), err
}

// SetReconnectDelayMillis sets the reconnect delay of the connector.
func (h *MessageConnectorHandle) SetReconnectDelayMillis(delay int64) error {
	return h.use(func(thread *isolateThread, c *C.dxfg_v4_message_connector_t) error {
		return checkStatus(thread, C.dxfg_v4_MessageConnector_setReconnectDelay(thread.ptr, c, C.int64_t(delay)))
	})
}
