// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// The time-and-sales-tui sample shows the last trades of a symbol in a terminal table, as the time-and-sales sample
// does in a window: an IndexedEventModel of TimeAndSale events with a size limit, newest trades first, with the
// description of the instrument.
//
// Without -address it generates the trades in a local hub, so it runs offline. The log of the SDK goes to a file, so
// that it does not mix with the table.
package main

import (
	"errors"
	"flag"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/source"
	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/tns"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

var (
	address   = flag.String("address", "", "the address to connect to; empty generates the events in a local hub")
	symbol    = flag.String("symbol", "AAPL", "the symbol to show first")
	sizeLimit = flag.Int("size-limit", 100, "how many last trades the table shows")
	logFile   = flag.String("log", filepath.Join(os.TempDir(), "time-and-sales-tui.log"), "the file of the SDK log")
)

type tradesModel = model.IndexedEventModel[*timeandsale.TimeAndSale]

// sender sends the trades of the model to the program; it runs on the goroutine of the model.
type sender struct {
	program *tea.Program
}

func (s sender) ModelChanged(m *tradesModel) {
	events, err := m.GetEvents()
	if err != nil {
		s.program.Send(errorMsg{err})
		return
	}
	msg := rowsMsg{rows: tns.Rows(events)}
	if len(events) > 0 && events[0].EventSymbol() != nil {
		msg.symbol = *events[0].EventSymbol()
	}
	s.program.Send(msg)
}

func main() {
	flag.Parse()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if *sizeLimit < 1 || *sizeLimit > math.MaxInt32 {
		return errors.New("-size-limit is out of range")
	}
	if err := api.SetSystemProperty("log.file", *logFile); err != nil {
		return err
	}
	src, err := source.Open(*address)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	feed, err := src.Feed()
	if err != nil {
		return err
	}
	m, err := model.NewIndexedEventModel[*timeandsale.TimeAndSale]()
	if err != nil {
		return err
	}
	defer func() { _ = m.Close() }()
	if err := m.SetSizeLimit(int32(*sizeLimit)); err != nil {
		return err
	}

	var program *tea.Program
	descriptions, err := src.NewDescription(func(text string) { program.Send(descriptionMsg(text)) })
	if err != nil {
		return err
	}
	defer func() { _ = descriptions.Close() }()
	setSymbol := func(symbol string) error {
		return errors.Join(m.SetSymbol(symbol), descriptions.SetSymbol(symbol))
	}

	first := newScreen(setSymbol)
	first.symbol = strings.TrimSpace(*symbol)
	first.input.SetValue(first.symbol)
	program = tea.NewProgram(first)
	if err := m.AddListener(sender{program}); err != nil {
		return err
	}
	if err := m.Attach(feed); err != nil {
		return err
	}
	if err := setSymbol(first.symbol); err != nil {
		return err
	}
	_, err = program.Run()
	return err
}
