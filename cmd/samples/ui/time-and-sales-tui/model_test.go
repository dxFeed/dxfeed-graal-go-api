// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/tns"
)

func press(m tea.Model, keys ...tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, k := range keys {
		m, cmd = m.Update(k)
	}
	return m, cmd
}

func text(s string) []tea.KeyPressMsg {
	var keys []tea.KeyPressMsg
	for _, r := range s {
		keys = append(keys, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return keys
}

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	tab   = tea.KeyPressMsg{Code: tea.KeyTab}
	q     = tea.KeyPressMsg{Code: 'q', Text: "q"}
)

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestEnterSetsSymbol(t *testing.T) {
	var set []string
	m, cmd := press(newScreen(func(s string) error { set = append(set, s); return nil }), append(text(" IBM"), enter)...)
	if len(set) != 0 || cmd == nil {
		t.Fatal("Enter sets the symbol inside Update")
	}
	cmd()
	if len(set) != 1 || set[0] != "IBM" {
		t.Fatalf("the symbol setter got %q; want IBM", set)
	}
	if mm := m.(screen); !mm.table.Focused() || mm.input.Focused() {
		t.Error("after Enter the table has no focus")
	}
	if _, cmd := press(m, q); !quits(cmd) {
		t.Error("q in the table does not quit")
	}
	m, _ = press(m, tab)
	if !m.(screen).input.Focused() {
		t.Error("Tab in the table does not move the focus to the input")
	}
}

func TestSetSymbolError(t *testing.T) {
	m, cmd := press(newScreen(func(string) error { return errors.New("no feed") }), append(text("IBM"), enter)...)
	m, _ = m.Update(cmd())
	if !strings.Contains(m.View().Content, "no feed") {
		t.Errorf("the view has no error:\n%s", m.View().Content)
	}
}

func TestQInInput(t *testing.T) {
	m, cmd := press(newScreen(func(string) error { return nil }), q)
	if quits(cmd) {
		t.Fatal("q in the input quits")
	}
	if v := m.(screen).input.Value(); v != "q" {
		t.Errorf("the input has %q; want q", v)
	}
	if _, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}); !quits(cmd) {
		t.Error("Ctrl+C in the input does not quit")
	}
}

func TestRows(t *testing.T) {
	m := newScreen(func(string) error { return nil })
	m.symbol = "IBM"
	var mm tea.Model = m
	mm, _ = mm.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	mm, _ = mm.Update(rowsMsg{symbol: "IBM", rows: []tns.Row{{Price: "101.25"}, {Price: "99.5"}}})
	view := mm.View().Content
	first, second := strings.Index(view, "101.25"), strings.Index(view, "99.5")
	if first < 0 || second < first {
		t.Errorf("the newest trade is not in the first row:\n%s", view)
	}
	if n := strings.Count(view, "\n") + 1; n != 20 {
		t.Errorf("the view has %d lines in a terminal of 20", n)
	}

	mm, _ = mm.Update(rowsMsg{symbol: "AAPL", rows: []tns.Row{{Price: "7.77"}}})
	if strings.Contains(mm.View().Content, "7.77") {
		t.Error("the table shows the trades of a symbol it switched from")
	}
}
