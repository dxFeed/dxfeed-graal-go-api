// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package chartwidget is a Fyne widget that draws candles: green rising and red falling bodies with their wicks, and
// the prices at the top and the bottom of the scale.
package chartwidget

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/chart"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
)

var (
	// Rising is the color of a candle whose close is not below its open.
	Rising = color.NRGBA{R: 0x26, G: 0xa6, B: 0x4a, A: 0xff}
	// Falling is the color of a candle whose close is below its open.
	Falling = color.NRGBA{R: 0xd9, G: 0x3a, B: 0x3a, A: 0xff}
)

// Chart draws candles. Call its methods on the Fyne thread.
type Chart struct {
	widget.BaseWidget
	candles []*candle.Candle
}

// New returns an empty chart.
func New() *Chart {
	c := &Chart{}
	c.ExtendBaseWidget(c)
	return c
}

// SetCandles replaces the candles, ordered by time, and redraws the chart.
func (c *Chart) SetCandles(candles []*candle.Candle) {
	c.candles = candles
	c.Refresh()
}

// CreateRenderer implements fyne.Widget.
func (c *Chart) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{chart: c, high: newLabel(), low: newLabel()}
	r.layout(c.Size())
	return r
}

type renderer struct {
	chart     *Chart
	bodies    []*canvas.Rectangle
	wicks     []*canvas.Line
	high, low *canvas.Text
	objects   []fyne.CanvasObject
}

func newLabel() *canvas.Text {
	text := canvas.NewText("", theme.Color(theme.ColorNameForeground))
	text.TextSize = theme.CaptionTextSize()
	return text
}

func (r *renderer) Layout(size fyne.Size) {
	r.layout(size)
}

func (r *renderer) MinSize() fyne.Size {
	return fyne.NewSize(200, 120)
}

func (r *renderer) Refresh() {
	r.layout(r.chart.Size())
	canvas.Refresh(r.chart)
}

func (r *renderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *renderer) Destroy() {}

// layout places a body and a wick per candle, reusing the objects of the previous layout.
func (r *renderer) layout(size fyne.Size) {
	layout := chart.Build(r.chart.candles, size.Width, size.Height)
	for len(r.bodies) < len(layout.Items) {
		r.bodies = append(r.bodies, canvas.NewRectangle(Rising))
		r.wicks = append(r.wicks, canvas.NewLine(Rising))
	}
	r.objects = r.objects[:0]
	for i, item := range layout.Items {
		fill := Falling
		if item.Rising {
			fill = Rising
		}
		wick := r.wicks[i]
		wick.StrokeColor = fill
		wick.Position1 = fyne.NewPos(item.WickX, item.WickTop)
		wick.Position2 = fyne.NewPos(item.WickX, item.WickBottom)
		body := r.bodies[i]
		body.FillColor = fill
		body.Move(fyne.NewPos(item.Body.X, item.Body.Y))
		body.Resize(fyne.NewSize(item.Body.W, item.Body.H))
		r.objects = append(r.objects, wick, body)
	}
	r.bodies, r.wicks = r.bodies[:len(layout.Items)], r.wicks[:len(layout.Items)]

	r.high.Text, r.low.Text = "", ""
	if len(layout.Items) > 0 {
		r.high.Text = strconv.FormatFloat(layout.High, 'f', 2, 64)
		r.low.Text = strconv.FormatFloat(layout.Low, 'f', 2, 64)
	}
	r.high.Move(fyne.NewPos(2, 0))
	r.low.Move(fyne.NewPos(2, size.Height-r.low.MinSize().Height))
	r.objects = append(r.objects, r.high, r.low)
}
