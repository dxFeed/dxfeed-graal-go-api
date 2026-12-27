* **\[MDAPI-839]\[GO]** Control of one message connector of an endpoint, such as the connection to one of several
  addresses: `DXEndpoint.MessageConnectors` returns the connectors as `api.MessageConnector` objects with `Start`,
  `Stop`, `StopAndWait`, `Restart`, `Reconnect`, `ReconnectDelay`, `SetReconnectDelay` and `Info`. Close each object.
  * A stopped connector starts again only through its object: `DXEndpoint.Reconnect` and a `Connect` to the same
    address leave it stopped.
  * The `endpoint-reconnect` sample stops and starts the connectors one by one with `-pause`.
  * `DXFeedSubscription.TotalDroppedEvents` is no longer described as experimental: it is stable in the SDK.
