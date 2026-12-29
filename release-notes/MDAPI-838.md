* **\[MDAPI-838]\[GO]** Timeouts and cancellation of requests that wait for a server.
  * `candlewebservice`: `HistoryEndpoint.GetTimeSeriesContext` takes a context: its end cancels the request and closes the
    connection. `WithConnectTimeout` and `WithReadTimeout` of the builder set the timeouts of the endpoint.
  * `ipf`: `InstrumentProfileRequest` reads profiles with a context, connect and read timeouts, and with a user and a
    password or a token. Unlike `InstrumentProfileReader`, it does not tell the last modification time or the
    completeness of the source.
  * `orcs`: `SetRequestSendingTimeout` and `SetRequestRunningTimeout` of `PriceLevelService` limit how long its requests
    wait to be sent (60 seconds by default) and for the result (no limit by default). Calls of `Close` at the same moment
    no longer block each other while a request runs.
  * A request that starts while `HistoryEndpoint.Close` waits for the running ones fails at once instead of waiting too.
