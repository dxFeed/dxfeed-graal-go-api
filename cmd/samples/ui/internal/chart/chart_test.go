// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package chart

import (
	"math"
	"testing"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
)

func newCandle(open, high, low, close float64) *candle.Candle {
	c := candle.NewCandle("TEST{=d}")
	c.SetOpen(open)
	c.SetHigh(high)
	c.SetLow(low)
	c.SetClose(close)
	return c
}

func near(a, b float32) bool {
	return math.Abs(float64(a-b)) < 0.001
}

func TestBuild(t *testing.T) {
	layout := Build([]*candle.Candle{
		newCandle(100, 110, 95, 105),  // rising
		newCandle(105, 120, 100, 102), // falling, the highest high
		newCandle(102, 104, 90, 103),  // rising, the lowest low
	}, 300, 130)
	if len(layout.Items) != 3 {
		t.Fatalf("%d items", len(layout.Items))
	}
	if layout.Low != 90-30*Margin || layout.High != 120+30*Margin {
		t.Errorf("scale %v..%v", layout.Low, layout.High)
	}
	for i, want := range []bool{true, false, true} {
		if layout.Items[i].Rising != want {
			t.Errorf("item %d rising %v", i, layout.Items[i].Rising)
		}
	}
	for i := 1; i < 3; i++ {
		if layout.Items[i].WickX <= layout.Items[i-1].WickX {
			t.Errorf("item %d is not right of the previous one", i)
		}
	}
	// 130 pixels for 33 price units: the margin of 1.5 is 130*1.5/33.
	margin := float32(130 * 1.5 / 33)
	if !near(layout.Items[1].WickTop, margin) {
		t.Errorf("the highest high at %v, want %v", layout.Items[1].WickTop, margin)
	}
	if !near(layout.Items[2].WickBottom, 130-margin) {
		t.Errorf("the lowest low at %v, want %v", layout.Items[2].WickBottom, 130-margin)
	}
	body := layout.Items[0].Body
	if !near(body.Y, 130*(121.5-105)/33) || !near(body.Y+body.H, 130*(121.5-100)/33) {
		t.Errorf("body of the first candle %+v", body)
	}
	if !near(body.W, 70) || !near(body.X, 15) {
		t.Errorf("body of the first candle %+v, want x 15 and width 70", body)
	}
}

func TestBuildEmpty(t *testing.T) {
	if layout := Build(nil, 100, 100); len(layout.Items) != 0 {
		t.Errorf("%d items without candles", len(layout.Items))
	}
	if layout := Build([]*candle.Candle{newCandle(1, 1, 1, 1)}, 0, 0); len(layout.Items) != 0 {
		t.Errorf("%d items in an empty rectangle", len(layout.Items))
	}
}

func TestBuildFlat(t *testing.T) {
	layout := Build([]*candle.Candle{newCandle(50, 50, 50, 50)}, 10, 100)
	if len(layout.Items) != 1 || !(layout.High > layout.Low) {
		t.Fatalf("layout %+v", layout)
	}
	item := layout.Items[0]
	if item.Body.H != 1 || !near(item.Body.Y, 50) {
		t.Errorf("body %+v, want a line in the middle", item.Body)
	}
}

func TestBuildSkipsCandlesWithoutPrices(t *testing.T) {
	empty := candle.NewCandle("TEST{=d}") // NaN prices
	layout := Build([]*candle.Candle{empty, newCandle(10, 12, 9, 11)}, 100, 100)
	if len(layout.Items) != 1 || layout.Low != 9-3*Margin {
		t.Errorf("layout %+v", layout)
	}
}
