// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package chartwidget

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
)

func newCandle(open, close float64) *candle.Candle {
	c := candle.NewCandle("TEST{=d}")
	c.SetOpen(open)
	c.SetHigh(max(open, close) + 1)
	c.SetLow(min(open, close) - 1)
	c.SetClose(close)
	return c
}

// count returns the rectangles and lines of the renderer with the color.
func count(objects []fyne.CanvasObject) (rising, falling, wicks int) {
	for _, o := range objects {
		switch o := o.(type) {
		case *canvas.Rectangle:
			if o.FillColor == Rising {
				rising++
			} else if o.FillColor == Falling {
				falling++
			}
		case *canvas.Line:
			wicks++
		}
	}
	return
}

func TestChart(t *testing.T) {
	test.NewTempApp(t)
	c := New()
	c.Resize(fyne.NewSize(400, 200))
	r := test.WidgetRenderer(c)
	if rising, falling, wicks := count(r.Objects()); rising+falling+wicks != 0 {
		t.Fatalf("an empty chart has %d bodies and %d wicks", rising+falling, wicks)
	}

	c.SetCandles([]*candle.Candle{newCandle(10, 11), newCandle(11, 10), newCandle(10, 12)})
	if rising, falling, wicks := count(r.Objects()); rising != 2 || falling != 1 || wicks != 3 {
		t.Errorf("%d rising, %d falling bodies, %d wicks; want 2, 1, 3", rising, falling, wicks)
	}
	for _, o := range r.Objects() {
		if body, ok := o.(*canvas.Rectangle); ok && (body.Position().X < 0 || body.Position().X+body.Size().Width > 400) {
			t.Errorf("a body at %v of width %v is outside the chart", body.Position(), body.Size().Width)
		}
	}

	c.SetCandles([]*candle.Candle{newCandle(12, 11)})
	if rising, falling, wicks := count(r.Objects()); rising != 0 || falling != 1 || wicks != 1 {
		t.Errorf("after fewer candles: %d rising, %d falling bodies, %d wicks; want 0, 1, 1", rising, falling, wicks)
	}
}
