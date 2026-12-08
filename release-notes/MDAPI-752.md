* **\[MDAPI-752]\[GO]** New samples with a user interface, as the Java `DXFeedCandleChart` and `DXFeedTimeAndSales`
  samples: they run offline by default and connect to a feed with `-address`.
  * `candle-chart` shows the candles of a symbol in a window: daily candles of the last year or 15-minute candles of
    the last 5 days from `TimeSeriesEventModel`, updated live, with the description of the instrument.
  * `time-and-sales` shows the last trades of a symbol in a table from `IndexedEventModel`, newest first, with the
    description of the instrument; `time-and-sales-tui` shows the same table in a terminal.
  * The samples with a user interface are a Go module of their own, `cmd/samples/ui`, with Fyne (BSD-3-Clause) and
    Bubble Tea (MIT); the API module gets none of their dependencies.
