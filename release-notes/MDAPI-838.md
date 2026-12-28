* **\[MDAPI-838]\[GO]** Timeouts and cancellation of requests that wait for a server.
  * `candlewebservice`: `HistoryEndpoint.GetTimeSeriesContext` takes a context: its end cancels the request and closes the
    connection. `WithConnectTimeout` and `WithReadTimeout` of the builder set the timeouts of the endpoint.
  * A request that starts while `HistoryEndpoint.Close` waits for the running ones fails at once instead of waiting too.
