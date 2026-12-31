// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package tns turns trades into the rows of a time and sales table.
package tns

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
)

// Columns are the headers of the table, in the order of Row.Cells.
var Columns = []string{"Time", "EX", "Price", "Size", "Bid", "Ask", "SC"}

// Row is one trade as text.
type Row struct {
	Time       string // local time, HH:MM:SS.mmm
	Exchange   string
	Price      string
	Size       string
	Bid        string
	Ask        string
	Conditions string
}

// Cells returns the text of the row in the order of Columns.
func (r Row) Cells() []string {
	return []string{r.Time, r.Exchange, r.Price, r.Size, r.Bid, r.Ask, r.Conditions}
}

// Rows returns the rows of the trades, newest first.
func Rows(trades []*timeandsale.TimeAndSale) []Row {
	sorted := slices.Clone(trades)
	slices.SortStableFunc(sorted, func(a, b *timeandsale.TimeAndSale) int {
		if a.Time() != b.Time() {
			return cmp.Compare(b.Time(), a.Time())
		}
		return cmp.Compare(b.Index(), a.Index())
	})
	rows := make([]Row, 0, len(sorted))
	for _, t := range sorted {
		row := Row{
			Time:  time.UnixMilli(t.Time()).Format("15:04:05.000"),
			Price: number(t.Price()),
			Size:  number(t.Size()),
			Bid:   number(t.BidPrice()),
			Ask:   number(t.AskPrice()),
		}
		if code := t.ExchangeCode(); code != 0 {
			row.Exchange = string(rune(code))
		}
		if c := t.ExchangeSaleConditions(); c != nil {
			row.Conditions = *c
		}
		rows = append(rows, row)
	}
	return rows
}

// number returns the shortest text of the number, or nothing for NaN.
func number(f float64) string {
	if math.IsNaN(f) {
		return ""
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
