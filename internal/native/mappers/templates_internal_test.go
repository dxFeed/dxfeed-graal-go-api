// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package mappers

import "testing"

type templateBase struct {
	eventSymbol *string
	shared      *int
}

type templateEvent struct {
	templateBase
}

// TestNewTemplateRefusesSharedFields checks that a template whose copies would share a reference, other than the
// symbol, is refused at the start.
func TestNewTemplateRefusesSharedFields(t *testing.T) {
	symbol, shared := "", 1
	if tmpl := newTemplate(&templateEvent{templateBase: templateBase{eventSymbol: &symbol}}); tmpl.symbol != 0 {
		t.Errorf("symbol offset %d, want 0", tmpl.symbol)
	}
	defer func() {
		if recover() == nil {
			t.Error("no panic for a template with a shared field")
		}
	}()
	newTemplate(&templateEvent{templateBase: templateBase{eventSymbol: &symbol, shared: &shared}})
}
