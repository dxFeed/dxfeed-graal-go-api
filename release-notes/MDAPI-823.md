* **\[MDAPI-823]\[GO]** The API is built against the dxFeed Graal Native SDK 3.21.0 with QDS 3.360; install the library
  with `go run github.com/dxfeed/dxfeed-graal-go-api/cmd/install-sdk`.
  * The endpoints of the roles `StreamFeed`, `StreamPublisher` and `LocalHub` take the defaults of their properties from
    the system properties, as the endpoints of the other roles do; before, they ignored them. A program that sets a
    system property such as `dxfeed.wildcard.enable` or `dxfeed.aggregationPeriod` and must keep these endpoints without
    it sets the opposite value with `WithProperty`: a property of the builder wins.
  * New order sources `order.TsxL3()`, `order.TsxL2()`, `order.TsxvL3()` and `order.TsxvL2()` (TSX, tsx, TSXV and tsxv)
    of the Toronto Stock Exchange and the TSX Venture Exchange.
  * `PriceLevelService.Close` cancels the running requests, which return an error; before, it waited until they ended.
  * `HistoryEndpoint.GetTimeSeries` sends a symbol with `&`, `+`, `#`, `%` or a space correctly.
  * The errors and the logs of the SDK show `****` in place of the passwords and tokens of an address. This is best
    effort: a secret under an unusual key stays, and `InstrumentProfileConnection.Address` returns the address as it is.
  * `tools qds` has the tool `record`, which writes the data of a subscription to a tape without losses.
  * The library for Linux, Windows and macOS arm64 is faster and larger: about 94 MB instead of 55 MB.
  * macOS x64 is deprecated in the SDK: SDK 3.22.0 will not support it.
