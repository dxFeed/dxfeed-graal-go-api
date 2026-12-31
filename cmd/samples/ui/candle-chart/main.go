// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Command candle-chart shows the candles of a symbol in a window, as the Java sample DXFeedCandleChart does: daily
// candles of the last year or 15-minute candles of the last 5 days from TimeSeriesEventModel, updated live, and the
// description of the instrument from its Profile. Type a symbol and press Enter to show another one.
//
// Without -address the sample generates the events in a local hub, so it runs offline:
//
//	go run ./candle-chart
//	go run ./candle-chart -address host:7500 -symbol IBM
package main

import (
	"flag"
	"log"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/chartwidget"
	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/source"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/model"
)

var (
	address = flag.String("address", "", "the address to connect to; empty generates the events in a local hub")
	symbol  = flag.String("symbol", "AAPL", "the symbol to show first")
)

// period is a choice of the period of candles and how far back the chart starts.
type period struct {
	name      string
	attribute string
	history   time.Duration
}

var periods = []period{
	{name: "1D", attribute: "{=d}", history: 365 * 24 * time.Hour},
	{name: "15m", attribute: "{=15m}", history: 5 * 24 * time.Hour},
}

type candlesModel = model.TimeSeriesEventModel[*candle.Candle]

// updater hands the candles of the model to the chart; it runs on the goroutine of the model.
type updater struct {
	chart  *chartwidget.Chart
	symbol *string // the candle symbol the chart shows; read and written on the UI goroutine
}

func (u updater) ModelChanged(m *candlesModel) {
	candles, err := m.GetEvents()
	if err != nil {
		log.Println(err)
		return
	}
	fyne.Do(func() {
		// Skip the candles of a symbol the user has switched from while they were on the way.
		if len(candles) == 0 || candles[0].EventSymbol().String() == *u.symbol {
			u.chart.SetCandles(candles)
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
	src, err := source.Open(*address)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	feed, err := src.Feed()
	if err != nil {
		return err
	}
	m, err := model.NewTimeSeriesEventModel[*candle.Candle]()
	if err != nil {
		return err
	}
	defer func() { _ = m.Close() }()

	a := app.New()
	window := a.NewWindow("Candle chart")
	chart := chartwidget.New()
	description := widget.NewLabel("")
	descriptions, err := src.NewDescription(func(text string) { fyne.Do(func() { description.SetText(text) }) })
	if err != nil {
		return err
	}
	defer func() { _ = descriptions.Close() }()
	var shown string
	if err := m.AddListener(updater{chart, &shown}); err != nil {
		return err
	}
	if err := m.Attach(feed); err != nil {
		return err
	}

	current, currentPeriod := strings.TrimSpace(*symbol), periods[0]
	show := func() {
		// The model keeps the candles whose event symbol equals its symbol: a candle symbol, not a string.
		candleSymbol := candle.NewCandleSymbol(current + currentPeriod.attribute)
		shown = candleSymbol.String()
		chart.SetCandles(nil)
		description.SetText("")
		window.SetTitle("Candle chart: " + current + " " + currentPeriod.name)
		if err := m.SetFromTime(time.Now().Add(-currentPeriod.history).UnixMilli()); err != nil {
			log.Println(err)
		}
		if err := m.SetSymbol(candleSymbol); err != nil {
			log.Println(err)
		}
		if err := descriptions.SetSymbol(current); err != nil {
			log.Println(err)
		}
	}

	entry := widget.NewEntry()
	entry.SetText(current)
	entry.OnSubmitted = func(text string) {
		if text = strings.TrimSpace(text); text != "" {
			current = text
			show()
		}
	}
	var names []string
	for _, p := range periods {
		names = append(names, p.name)
	}
	periodSelect := widget.NewSelect(names, func(name string) {
		for _, p := range periods {
			if p.name == name {
				currentPeriod = p
			}
		}
		show()
	})
	periodSelect.SetSelected(currentPeriod.name) // shows the first symbol

	controls := container.NewBorder(nil, nil, widget.NewLabel("Symbol"), periodSelect, entry)
	window.SetContent(container.NewBorder(container.NewVBox(controls, description), nil, nil, nil, chart))
	window.Resize(fyne.NewSize(900, 600))
	window.ShowAndRun()
	return nil
}
