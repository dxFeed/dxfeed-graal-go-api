// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
*/
import "C"

// eventList is a native list of events built from Go events without the SDK, as the SDK passes it to a listener: the
// tests and benchmarks of the receive path convert it with an eventMapper.
type eventList struct {
	l *ListMapper[C.dxfg_v4_event_type_list]
}

// newEventList builds the native list of the events; Free releases it.
func newEventList(events []interface{}) eventList {
	return eventList{NewListMapper[C.dxfg_v4_event_type_list, interface{}](events)}
}

// goEvents converts the list as a listener call does.
func (e eventList) goEvents(m *eventMapper) []interface{} {
	return m.goEvents((*C.dxfg_v4_event_type_list)(e.l.Ptr()))
}

// Free releases the native memory of the list.
func (e eventList) Free() { e.l.Free() }
