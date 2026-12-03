// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
#include <stdlib.h>
*/
import "C"
import (
	"github.com/dxfeed/dxfeed-graal-go-api/internal/native/mappers"
	"unsafe"
)

type eventMapper struct {
	mappers map[int32]mappers.MapperInterface
}

func newEventMapper() *eventMapper {
	return &eventMapper{mappers: mappers.AvailableMappers()}
}

func (m *eventMapper) goEvents(eventsList *C.dxfg_v4_event_type_list) []interface{} {
	if eventsList == nil || eventsList.elements == nil || int(eventsList.size) == 0 {
		return nil
	}

	list := make([]interface{}, 0, int(eventsList.size))
	elementsSlice := unsafe.Slice(eventsList.elements, C.size_t(eventsList.size))

	for _, event := range elementsSlice {
		if goEvent := m.goEvent(event); goEvent != nil {
			list = append(list, goEvent)
		}
	}

	return list
}

// goTaggedEvents converts a tagged list of an event queue; an event without a mapper is skipped with its tag.
func (m *eventMapper) goTaggedEvents(eventsList *C.dxfg_v4_tagged_event_list) []TaggedEvent {
	if eventsList == nil || eventsList.elements == nil || eventsList.tags == nil || int(eventsList.size) == 0 {
		return nil
	}
	size := int(eventsList.size)
	list := make([]TaggedEvent, 0, size)
	elements := unsafe.Slice(eventsList.elements, size)
	tags := unsafe.Slice(eventsList.tags, size)
	for i, event := range elements {
		if goEvent := m.goEvent(event); goEvent != nil {
			list = append(list, TaggedEvent{Tag: int64(tags[i]), Event: goEvent})
		}
	}
	return list
}

// goEvent returns nil for an event class that has no Go mapper yet; such events are skipped and their class is
// reported once.
func (m *eventMapper) goEvent(event *C.dxfg_v4_event_type_t) interface{} {
	if event == nil {
		return nil
	}
	mapper := m.mappers[int32(event.clazz)]
	if mapper == nil {
		reportUnmappedClazz(int32(event.clazz))
		return nil
	}
	return mapper.GoEvent(unsafe.Pointer(event))
}
