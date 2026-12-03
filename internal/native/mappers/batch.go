// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers

/*
#include "dxfg_api.h"
*/
import "C"
import (
	"strings"
	"sync"
	"unsafe"
)

// maxSlab is the largest number of events of one class that share an allocation. An event kept by the application
// keeps its whole slab alive, so the slab is bounded whatever the size of the list: an event queue poll, a query or a
// time series may return thousands of events of which the application keeps a few.
const maxSlab = 64

// clazzLimit bounds the event classes counted by a batch; a larger class is allocated event by event.
const clazzLimit = 64

// Batch converts the events of one native list with few allocations: the events of a class come from slabs of up
// to maxSlab events, and so do the event symbols of the events that keep them by pointer. A nil *Batch allocates
// each event and each symbol on its own. A Batch is used by one goroutine and for one list only.
type Batch struct {
	// counts are the events of each class not yet taken from a slab; left is the number of the events not yet taken.
	counts [clazzLimit]int32
	left   int32
	// clazz is the class of the event being converted.
	clazz int32
	// slabs hold a *slab[T] for each class that has taken an event.
	slabs [clazzLimit]any
	// symbols are the free symbol slots.
	symbols []string
	cache   *SymbolCache
}

// slab is the rest of an allocation of the events of a class.
type slab[T any] struct{ items []T }

// NewBatch returns a batch that interns the symbols in the cache when it is not nil; Count tells it the classes of
// the events of the list first. The caller must call Close when the list is converted.
func NewBatch(cache *SymbolCache) *Batch {
	b := &Batch{cache: cache}
	if cache != nil {
		cache.mu.Lock()
	}
	return b
}

// Close ends the use of the batch and releases its cache.
func (b *Batch) Close() {
	if b.cache != nil {
		b.cache.mu.Unlock()
	}
}

// Count counts an event of the class in the list.
func (b *Batch) Count(clazz int32) {
	b.left++
	if clazz >= 0 && clazz < clazzLimit {
		b.counts[clazz]++
	}
}

// Next tells the batch that the next event to convert has the class.
func (b *Batch) Next(clazz int32) {
	b.clazz = clazz
	b.left--
}

// newEvent returns a new event of the batch: a copy of the template with the symbol in a slot of its own.
func newEvent[T any](b *Batch, t *template[T], symbol *C.char) *T {
	e := takeEvent[T](b)
	*e = t.value
	*(**string)(unsafe.Add(unsafe.Pointer(e), t.symbol)) = b.symbol(symbol)
	return e
}

// takeEvent returns a zero event from the slab of the class of the batch.
func takeEvent[T any](b *Batch) *T {
	if b == nil || b.clazz < 0 || b.clazz >= clazzLimit {
		return new(T)
	}
	s, ok := b.slabs[b.clazz].(*slab[T])
	if !ok {
		if b.slabs[b.clazz] != nil {
			// The class has a slab of another type: Next was not told the class of this event.
			return new(T)
		}
		s = &slab[T]{}
		b.slabs[b.clazz] = s
	}
	if len(s.items) == 0 {
		n := min(max(b.counts[b.clazz], 1), maxSlab)
		b.counts[b.clazz] = max(b.counts[b.clazz]-n, 0)
		s.items = make([]T, n)
	}
	e := &s.items[0]
	s.items = s.items[1:]
	return e
}

// symbol returns a pointer to the event symbol: a slot of its own for each event, with the string data shared
// through the cache.
func (b *Batch) symbol(c *C.char) *string {
	if b == nil {
		s := C.GoString(c)
		return &s
	}
	if len(b.symbols) == 0 {
		b.symbols = make([]string, min(max(b.left+1, 1), maxSlab))
	}
	p := &b.symbols[0]
	b.symbols = b.symbols[1:]
	*p = b.String(c)
	return p
}

// String returns the Go string of the C string, empty for NULL, taken from the cache of the batch when it has one.
func (b *Batch) String(c *C.char) string {
	if c == nil {
		return ""
	}
	if b == nil || b.cache == nil {
		return C.GoString(c)
	}
	return b.cache.intern(c)
}

// SymbolCache interns the event symbols received by one listener or one event queue, so that a symbol received
// again takes no allocation. It holds at most maxCachedSymbols symbols and starts over when it is full.
type SymbolCache struct {
	mu      sync.Mutex
	symbols map[string]string
}

// maxCachedSymbols bounds the memory of a cache; a feed of more symbols still works, with more allocations.
const maxCachedSymbols = 65536

// NewSymbolCache returns an empty cache.
func NewSymbolCache() *SymbolCache { return &SymbolCache{symbols: map[string]string{}} }

// intern returns the string of the C string; the caller holds the lock.
func (c *SymbolCache) intern(s *C.char) string {
	key := unsafe.String((*byte)(unsafe.Pointer(s)), cStringLength(s))
	if symbol, ok := c.symbols[key]; ok {
		return symbol
	}
	symbol := strings.Clone(key)
	if len(c.symbols) >= maxCachedSymbols {
		clear(c.symbols)
	}
	c.symbols[symbol] = symbol
	return symbol
}

// cStringLength returns the length of a C string, without a call to C.
func cStringLength(s *C.char) int {
	n := 0
	for p := unsafe.Pointer(s); *(*byte)(unsafe.Add(p, n)) != 0; n++ {
	}
	return n
}
