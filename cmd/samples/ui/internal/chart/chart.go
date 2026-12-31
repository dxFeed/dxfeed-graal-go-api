// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package chart lays out candles in a rectangle: a body and a wick per candle on a price scale from the lowest low to
// the highest high.
package chart

import (
	"math"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
)

// Margin is the share of the price range left free above the highest high and below the lowest low.
const Margin = 0.05

// Rect is a rectangle with its top left corner at X, Y.
type Rect struct {
	X, Y, W, H float32
}

// Item is the drawing of one candle.
type Item struct {
	Body Rect
	// WickX is the x of the wick, from WickTop (the high) to WickBottom (the low).
	WickX, WickTop, WickBottom float32
	// Rising reports whether the close is not below the open.
	Rising bool
}

// Layout is the drawing of the candles and the price scale.
type Layout struct {
	Items []Item
	// Low and High are the prices at the bottom and the top of the rectangle.
	Low, High float64
}

// Build lays out the candles in a rectangle of the size, in the order of the slice, one slot of equal width each.
// Candles without prices are left out.
func Build(candles []*candle.Candle, width, height float32) Layout {
	var valid []*candle.Candle
	low, high := math.Inf(1), math.Inf(-1)
	for _, c := range candles {
		if math.IsNaN(c.Open()) || math.IsNaN(c.High()) || math.IsNaN(c.Low()) || math.IsNaN(c.Close()) {
			continue
		}
		valid = append(valid, c)
		low, high = math.Min(low, c.Low()), math.Max(high, c.High())
	}
	if len(valid) == 0 || width <= 0 || height <= 0 {
		return Layout{}
	}
	span := high - low
	if span <= 0 {
		span = math.Max(math.Abs(high)/100, 0.01)
	}
	layout := Layout{Low: low - span*Margin, High: high + span*Margin, Items: make([]Item, 0, len(valid))}
	y := func(price float64) float32 {
		return float32(float64(height) * (layout.High - price) / (layout.High - layout.Low))
	}
	slot := width / float32(len(valid))
	bodyWidth := max(1, slot*0.7)
	for i, c := range valid {
		center := slot*float32(i) + slot/2
		top, bottom := y(math.Max(c.Open(), c.Close())), y(math.Min(c.Open(), c.Close()))
		layout.Items = append(layout.Items, Item{
			Body:       Rect{X: center - bodyWidth/2, Y: top, W: bodyWidth, H: max(1, bottom-top)},
			WickX:      center,
			WickTop:    y(c.High()),
			WickBottom: y(c.Low()),
			Rising:     c.Close() >= c.Open(),
		})
	}
	return layout
}
