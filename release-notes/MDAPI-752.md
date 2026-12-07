* **\[MDAPI-752]\[GO]** The new `candle-chart` sample shows the candles of a symbol in a window, as the Java
  `DXFeedCandleChart` sample does: daily candles of the last year or 15-minute candles of the last 5 days from
  `TimeSeriesEventModel`, updated live, with the description of the instrument. It runs offline by default and
  connects to a feed with `-address`.
  * The samples with a user interface are a Go module of their own, `cmd/samples/ui`, with Fyne (BSD-3-Clause); the
    API module gets none of their dependencies.
