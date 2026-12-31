// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package tns

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
)

func trade(at int64, price float64) *timeandsale.TimeAndSale {
	t := timeandsale.NewTimeAndSale("TEST")
	t.SetTime(at)
	t.SetPrice(price)
	return t
}

func TestRowsNewestFirst(t *testing.T) {
	rows := Rows([]*timeandsale.TimeAndSale{trade(1000, 1), trade(3000, 3), trade(2000, 2)})
	var prices []string
	for _, r := range rows {
		prices = append(prices, r.Price)
	}
	if !slices.Equal(prices, []string{"3", "2", "1"}) {
		t.Errorf("prices %v; want newest first: 3, 2, 1", prices)
	}
}

func TestRowsSameMillisecond(t *testing.T) {
	later := trade(1000, 2)
	if err := later.SetSequence(1); err != nil {
		t.Fatal(err)
	}
	rows := Rows([]*timeandsale.TimeAndSale{trade(1000, 1), later})
	if rows[0].Price != "2" {
		t.Errorf("prices %s, %s; want the trade with the higher sequence first", rows[0].Price, rows[1].Price)
	}
}

func TestRowCells(t *testing.T) {
	at := time.Date(2026, 12, 8, 10, 11, 12, 345e6, time.Local).UnixMilli()
	full := trade(at, 101.25)
	full.SetExchangeCode('Q')
	full.SetSize(300)
	full.SetBidPrice(101.24)
	full.SetAskPrice(101.26)
	conditions := "@"
	full.SetExchangeSaleConditions(&conditions)
	empty := trade(at-1, 100)
	empty.SetBidPrice(math.NaN())
	empty.SetAskPrice(math.NaN())

	rows := Rows([]*timeandsale.TimeAndSale{empty, full})
	if got, want := rows[0].Cells(), []string{"10:11:12.345", "Q", "101.25", "300", "101.24", "101.26", "@"}; !slices.Equal(got, want) {
		t.Errorf("cells %q; want %q", got, want)
	}
	if r := rows[1]; r.Exchange != "" || r.Bid != "" || r.Ask != "" || r.Conditions != "" {
		t.Errorf("a trade without exchange, bid, ask and conditions has cells %q", r.Cells())
	}
	if len(rows[0].Cells()) != len(Columns) {
		t.Errorf("%d cells for %d columns", len(rows[0].Cells()), len(Columns))
	}
}

func TestRowsEmpty(t *testing.T) {
	if rows := Rows(nil); len(rows) != 0 {
		t.Errorf("%d rows without trades", len(rows))
	}
}
