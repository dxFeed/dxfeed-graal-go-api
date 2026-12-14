// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui/internal/tns"
)

func TestTable(t *testing.T) {
	test.NewTempApp(t)
	trades := newTrades()
	if rows, cols := trades.table.Length(); rows != 0 || cols != len(tns.Columns) {
		t.Fatalf("an empty table is %d by %d", rows, cols)
	}
	trades.setRows([]tns.Row{{Price: "2"}, {Price: "1"}})
	if rows, _ := trades.table.Length(); rows != 2 {
		t.Errorf("%d rows after 2 trades", rows)
	}
	trades.setRows(nil)
	if rows, _ := trades.table.Length(); rows != 0 {
		t.Errorf("%d rows after a symbol change", rows)
	}
}
