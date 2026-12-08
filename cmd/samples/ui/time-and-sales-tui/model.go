// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/tns"
)

// widths are the widths of the columns of tns.Columns, in characters.
var widths = []int{12, 3, 10, 7, 10, 10, 4}

// lines is how many lines the view has besides the table: the input, the description and the key hint.
const lines = 3

var faint = lipgloss.NewStyle().Faint(true)

// rowsMsg is the trades of a symbol, newest first; the symbol is empty when there are no trades.
type rowsMsg struct {
	symbol string
	rows   []tns.Row
}

// descriptionMsg is the description of the instrument.
type descriptionMsg string

// errorMsg is an error to show under the table.
type errorMsg struct{ err error }

// screen is the terminal time and sales table: the symbol input has the focus first; Enter sets the symbol and moves
// the focus to the table, Tab or Esc moves it back; q quits from the table, Ctrl+C from anywhere.
type screen struct {
	input       textinput.Model
	table       table.Model
	setSymbol   func(symbol string) error
	symbol      string // the symbol the table shows
	description string
	status      string
}

func newScreen(setSymbol func(symbol string) error) screen {
	input := textinput.New()
	input.Prompt = "Symbol: "
	input.Placeholder = "type a symbol and press Enter"
	input.Focus()
	columns := make([]table.Column, len(tns.Columns))
	width := 0
	for i, title := range tns.Columns {
		columns[i] = table.Column{Title: title, Width: widths[i]}
		width += widths[i] + 2
	}
	return screen{
		input:     input,
		table:     table.New(table.WithColumns(columns), table.WithHeight(10), table.WithWidth(width)),
		setSymbol: setSymbol,
	}
}

func (m screen) Init() tea.Cmd {
	return textinput.Blink
}

func (m screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.table.SetHeight(max(3, msg.Height-lines))
		return m, nil
	case rowsMsg:
		// Skip the trades of a symbol the user has switched from while they were on the way.
		if msg.symbol == "" || msg.symbol == m.symbol {
			rows := make([]table.Row, len(msg.rows))
			for i, r := range msg.rows {
				rows[i] = r.Cells()
			}
			m.table.SetRows(rows)
		}
		return m, nil
	case descriptionMsg:
		m.description = string(msg)
		return m, nil
	case errorMsg:
		m.status = msg.err.Error()
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.input.Focused() {
			return m.inputKey(msg)
		}
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "tab", "esc":
			m.table.Blur()
			cmd := m.input.Focus()
			return m, cmd
		}
	}
	var cmd tea.Cmd
	if m.input.Focused() {
		m.input, cmd = m.input.Update(msg)
	} else {
		m.table, cmd = m.table.Update(msg)
	}
	return m, cmd
}

func (m screen) inputKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		symbol := strings.TrimSpace(m.input.Value())
		if symbol == "" {
			return m, nil
		}
		m.symbol, m.description, m.status = symbol, "", ""
		m.table.SetRows(nil)
		m.input.Blur()
		m.table.Focus()
		// Set the symbol outside Update: the model listener waits in program.Send until Update returns.
		setSymbol := m.setSymbol
		return m, func() tea.Msg {
			if err := setSymbol(symbol); err != nil {
				return errorMsg{err}
			}
			return nil
		}
	case "tab":
		m.input.Blur()
		m.table.Focus()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m screen) View() tea.View {
	hint := "Enter: show the symbol · Tab: to the table · Ctrl+C: quit"
	if m.table.Focused() {
		hint = "↑/↓: scroll · Tab or Esc: to the symbol · q: quit"
	}
	if m.status != "" {
		hint = m.status
	}
	v := tea.NewView(strings.Join([]string{m.input.View(), m.description, m.table.View(), faint.Render(hint)}, "\n"))
	v.AltScreen = true
	v.WindowTitle = "Time and sales"
	if m.symbol != "" {
		v.WindowTitle += ": " + m.symbol
	}
	return v
}
