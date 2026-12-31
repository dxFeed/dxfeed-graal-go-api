* **\[MDAPI-860]\[GO]\[BREAKING]** The API is built against the dxFeed Graal Native SDK 4.0.0; install the library with
  `go run github.com/dxfeed/dxfeed-graal-go-api/cmd/install-sdk`. A library of SDK 3.21 is refused at start-up. The
  exported Go API is unchanged.
  * **\[BREAKING]** Intel Macs (`darwin/amd64`) are no longer supported: the SDK has no library for them, and
    `install-sdk` reports that. A program for Intel Macs stays on v1.4.0.
