// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package events

import "github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"

// StringConverter is implemented by values that can be rendered as a string.
type StringConverter interface {
	String() string
}

// EventType is implemented by all event types and reports the event code of the event.
type EventType interface {
	Type() eventcodes.EventCode
}
