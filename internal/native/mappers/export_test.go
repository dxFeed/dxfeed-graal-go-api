// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers

// CacheSize returns the number of the symbols in the cache.
func CacheSize(c *SymbolCache) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.symbols)
}
