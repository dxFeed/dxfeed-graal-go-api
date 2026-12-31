// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// The time-and-sales sample shows the last trades of a symbol in a table, as the Java DXFeedTimeAndSales sample does:
// an IndexedEventModel of TimeAndSale events with a size limit, newest trades first, with the description of the
// instrument.
//
// Without -address it generates the trades in a local hub, so it runs offline.
package main

import (
	"errors"
	"flag"
	"log"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/source"
	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/tns"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

var (
	address   = flag.String("address", "", "the address to connect to; empty generates the events in a local hub")
	symbol    = flag.String("symbol", "AAPL", "the symbol to show first")
	sizeLimit = flag.Int("size-limit", 100, "how many last trades the table shows")
)

// widths are the widths of the columns of tns.Columns.
var widths = []float32{110, 40, 90, 70, 90, 90, 50}

type tradesModel = model.IndexedEventModel[*timeandsale.TimeAndSale]

// trades is the table and its rows; it is used on the UI goroutine.
type trades struct {
	table  *widget.Table
	rows   []tns.Row
	symbol string // the symbol the table shows
}

func newTrades() *trades {
	t := &trades{}
	t.table = widget.NewTableWithHeaders(
		func() (int, int) { return len(t.rows), len(tns.Columns) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(t.rows[id.Row].Cells()[id.Col])
		})
	t.table.ShowHeaderColumn = false
	t.table.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) {
		o.(*widget.Label).SetText(tns.Columns[id.Col])
	}
	for i, w := range widths {
		t.table.SetColumnWidth(i, w)
	}
	return t
}

func (t *trades) setRows(rows []tns.Row) {
	t.rows = rows
	t.table.Refresh()
}

// updater hands the trades of the model to the table; it runs on the goroutine of the model.
type updater struct {
	trades *trades
}

func (u updater) ModelChanged(m *tradesModel) {
	events, err := m.GetEvents()
	if err != nil {
		log.Println(err)
		return
	}
	rows := tns.Rows(events)
	fyne.Do(func() {
		// Skip the trades of a symbol the user has switched from while they were on the way.
		if len(events) == 0 || events[0].EventSymbol() != nil && *events[0].EventSymbol() == u.trades.symbol {
			u.trades.setRows(rows)
		}
	})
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

	a := app.New()
	window := a.NewWindow("Time and sales")
	table := newTrades()
	description := widget.NewLabel("")
	descriptions, err := src.NewDescription(func(text string) { fyne.Do(func() { description.SetText(text) }) })
	if err != nil {
		return err
	}
	defer func() { _ = descriptions.Close() }()
	if err := m.AddListener(updater{table}); err != nil {
		return err
	}
	if err := m.Attach(feed); err != nil {
		return err
	}

	show := func(symbol string) {
		table.symbol = symbol
		table.setRows(nil)
		description.SetText("")
		window.SetTitle("Time and sales: " + symbol)
		if err := m.SetSymbol(symbol); err != nil {
			log.Println(err)
		}
		if err := descriptions.SetSymbol(symbol); err != nil {
			log.Println(err)
		}
	}

	entry := widget.NewEntry()
	entry.SetText(strings.TrimSpace(*symbol))
	entry.OnSubmitted = func(text string) {
		if text = strings.TrimSpace(text); text != "" {
			show(text)
		}
	}
	show(entry.Text)

	controls := container.NewBorder(nil, nil, widget.NewLabel("Symbol"), nil, entry)
	window.SetContent(container.NewBorder(container.NewVBox(controls, description), nil, nil, nil, table.table))
	window.Resize(fyne.NewSize(620, 600))
	window.ShowAndRun()
	return nil
}
