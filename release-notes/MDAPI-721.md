* **\[MDAPI-721]\[GO]** `model.IndexedEventModel[E]` and `model.TimeSeriesEventModel[E]` keep the list of the events
  of a symbol as the Java models of the same names: the indexed events ordered by source and index, the time series
  events from a time ordered by time, with a size limit (`GetSizeLimit`, `SetSizeLimit`), the from time of time series
  (`GetFromTime`, `SetFromTime`), a snapshot of the list (`GetEvents`), a listener of changes, `Attach`, `Detach`,
  `Clear` and `Close`. Their methods may be called from any goroutine. The symbol of candles is a candle symbol.
  * The new `indexed-event-model` and `time-series-event-model` samples print the orders and the candles of a symbol;
    they run offline.
