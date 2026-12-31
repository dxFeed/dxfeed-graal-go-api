// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
#include <stdlib.h>
*/
import "C"
import (
	"github.com/dxfeed/dxfeed-graal-go-api/v2/internal/native/mappers"
	"unsafe"
)

// eventMapper converts native events to Go events. The events of a list come from shared allocations
// (mappers.Batch); the symbols are interned in the cache of a mapper that has one: that of a listener or an event
// queue, which receive the same symbols again and again.
type eventMapper struct {
	mappers map[int32]mappers.MapperInterface
	symbols *mappers.SymbolCache
}

// newEventMapper returns a mapper without a symbol cache, for the events received once.
func newEventMapper() eventMapper {
	return eventMapper{mappers: mappers.AvailableMappers()}
}

// newCachingEventMapper returns a mapper with a symbol cache of its own.
func newCachingEventMapper() eventMapper {
	return eventMapper{mappers: mappers.AvailableMappers(), symbols: mappers.NewSymbolCache()}
}

// newBatch returns the batch of the elements; the caller closes it.
func (m eventMapper) newBatch(elements []*C.dxfg_v4_event_type_t) *mappers.Batch {
	b := mappers.NewBatch(m.symbols)
	for _, event := range elements {
		if event != nil {
			b.Count(int32(event.clazz))
		}
	}
	return b
}

func (m eventMapper) goEvents(eventsList *C.dxfg_v4_event_type_list) []interface{} {
	if eventsList == nil || eventsList.elements == nil || int(eventsList.size) == 0 {
		return nil
	}
	elements := unsafe.Slice(eventsList.elements, int(eventsList.size))
	b := m.newBatch(elements)
	defer b.Close()
	list := make([]interface{}, 0, len(elements))
	for _, event := range elements {
		if goEvent := m.goEvent(event, b); goEvent != nil {
			list = append(list, goEvent)
		}
	}
	return list
}

// goTaggedEvents converts a tagged list of an event queue; an event without a mapper is skipped with its tag.
func (m eventMapper) goTaggedEvents(eventsList *C.dxfg_v4_tagged_event_list) []TaggedEvent {
	if eventsList == nil || eventsList.elements == nil || eventsList.tags == nil || int(eventsList.size) == 0 {
		return nil
	}
	size := int(eventsList.size)
	elements := unsafe.Slice(eventsList.elements, size)
	tags := unsafe.Slice(eventsList.tags, size)
	b := m.newBatch(elements)
	defer b.Close()
	list := make([]TaggedEvent, 0, size)
	for i, event := range elements {
		if goEvent := m.goEvent(event, b); goEvent != nil {
			list = append(list, TaggedEvent{Tag: int64(tags[i]), Event: goEvent})
		}
	}
	return list
}

// goEvent converts one event, taken from the batch when it is not nil. It returns nil for an event class that has no
// Go mapper yet; such events are skipped and their class is reported once.
func (m eventMapper) goEvent(event *C.dxfg_v4_event_type_t, b *mappers.Batch) interface{} {
	if event == nil {
		return nil
	}
	clazz := int32(event.clazz)
	if b != nil {
		b.Next(clazz)
	}
	mapper := m.mappers[clazz]
	if mapper == nil {
		reportUnmappedClazz(clazz)
		return nil
	}
	return mapper.GoEvent(unsafe.Pointer(event), b)
}
