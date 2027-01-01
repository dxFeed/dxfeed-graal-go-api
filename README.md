<picture>
 <source media="(prefers-color-scheme: dark)" srcset="docs/images/logo_dark.svg">
 <img alt="light" src="docs/images/logo_light.svg">
</picture>

This package provides access to [dxFeed market data](https://dxfeed.com/market-data/).
The library is built as a language-specific wrapper over
the [dxFeed Graal Native](https://github.com/dxFeed/dxfeed-graal-native-sdk) library,
which was compiled with [GraalVM Native Image](https://www.graalvm.org/latest/reference-manual/native-image/)
and [dxFeed Java API](https://docs.dxfeed.com/dxfeed/api/overview-summary.html) (our flagman API).

![Build](https://github.com/dxFeed/dxfeed-graal-go-api/actions/workflows/build.yml/badge.svg)
![Graal Native SDK](https://img.shields.io/badge/Graal%20Native%20SDK-v4.0.0-yellow)
[![Go Reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white)](https://pkg.go.dev/github.com/dxfeed/dxfeed-graal-go-api/v2)
![Platform](https://img.shields.io/badge/platform-win--x64%20%7C%20linux--x64%20%7C%20linux--arm64%20%7C%20osx--arm64-lightgrey)
[![Go](https://img.shields.io/badge/go_version-1.21-blueviolet)](https://go.dev/dl/)
[![License](https://img.shields.io/badge/license-MPL--2.0-orange)](LICENSE)
[![Release](https://img.shields.io/github/v/release/dxFeed/dxfeed-graal-go-api)](https://github.com/dxFeed/dxfeed-graal-go-api/releases/latest)

## Table of Contents

- [Overview](#overview)
    * [Future Development](#future-development)
    * [Implementation Details](#implementation-details)
    * [The same subscription in Java and in Go](#the-same-subscription-in-java-and-in-go)
- [Documentation](#documentation)
- [Requirements](#requirements)
- [Installation](#installation)
- [Usage](#usage)
    * [How to connect to QD endpoint](#how-to-connect-to-qd-endpoint)
    * [How to connect to dxLink](#how-to-connect-to-dxlink)
    * [How to answer login requests](#how-to-answer-login-requests)
    * [How to shut down at the end of a program](#how-to-shut-down-at-the-end-of-a-program)
    * [How to get the order book of a symbol](#how-to-get-the-order-book-of-a-symbol)
    * [How to keep the last events of a symbol](#how-to-keep-the-last-events-of-a-symbol)
- [Tools](#tools)
- [Samples](#samples)
- [Current State](#current-state)
- [Contributing](#contributing)

## Overview

dxFeed Graal Go API allows developers to create efficient applications in Go language. This enables developers to
leverage all the benefits of native app development, resulting in maximum performance and usability for end users.

If you have a question about the API or found a bug, please open an
[issue](https://github.com/dxFeed/dxfeed-graal-go-api/issues). Questions about dxFeed data, subscriptions or accounts go
to your dxFeed support contact.

### Future Development

What is left:

* a prototype without cgo (purego), so that a build needs no C compiler

The plans and the open tasks are in the [issues](https://github.com/dxFeed/dxfeed-graal-go-api/issues).

---

### Implementation Details

We use [GraalVM Native Image](https://www.graalvm.org/latest/reference-manual/native-image/) technology and specially
written code that *wraps* Java methods into native ones
to get dynamically linked libraries for different platforms (Linux, macOS, and Windows) based on
the [latest Java API package](https://dxfeed.com/api/java-api/).

Then, the resulting dynamic link library (dxFeed Graal-native) is used through
C [ABI](https://en.wikipedia.org/wiki/Application_binary_interface) (application binary interface),
and we write programming interfaces that describe our business model (similar to Java API).

As a result, we get a full-featured, similar performance as with Java API.
Regardless of the language, writing the final application logic using API calls will be very similar (only the syntax
will be amended, *"best practices"*, specific language restrictions)

Below is a scheme of this process:

<picture>
 <source media="(prefers-color-scheme: dark)" srcset="docs/images/scheme_dark.svg">
 <img alt="light" src="docs/images/scheme_light.svg">
</picture>

### The same subscription in Java and in Go

The Go API follows the dxFeed Java API: the same endpoint, feed and subscription, with the syntax of Go.

**Java API:**

```java
DXEndpoint endpoint = DXEndpoint.newBuilder()
    .withProperty("dxfeed.address", "demo.dxfeed.com:7300")
    .build();
DXFeedSubscription<Quote> subscription = endpoint.getFeed().createSubscription(Quote.class);
subscription.addEventListener(events -> {
    for (Quote quote : events) {
        System.out.println(quote);
    }
});
subscription.addSymbols("AAPL", "IBM");
```

**Go API** ([cmd/samples/quick-start](cmd/samples/quick-start/main.go)):

```go
// Command quick-start prints quotes of AAPL and IBM until Ctrl+C, from the dxFeed demo feed or the -address.
// README.md shows this file without its license header; a test keeps the two identical.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
)

// listener turns a function into an event listener (common.EventListener).
type listener func(events []any)

func (l listener) Update(events []any) { l(events) }

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// For token-based authorization, use the address "demo.dxfeed.com:7300[login=entitle:token]".
	address := flag.String("address", "demo.dxfeed.com:7300", "the address to connect to")
	flag.Parse()
	// Ctrl+C from now on ends the sample through ctx, so that the deferred calls close the endpoint.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	endpoint, err := api.NewEndpoint(api.Feed)
	if err != nil {
		return err
	}
	defer func() { _ = endpoint.Close() }()

	if err := endpoint.Connect(*address); err != nil {
		return err
	}

	feed, err := endpoint.GetFeed()
	if err != nil {
		return err
	}
	subscription, err := feed.CreateSubscription(eventcodes.Quote)
	if err != nil {
		return err
	}
	defer func() { _ = subscription.Close() }()

	err = subscription.AddListener(listener(func(events []any) {
		for _, event := range events {
			if q, ok := event.(*quote.Quote); ok {
				fmt.Println(q)
			}
		}
	}))
	if err != nil {
		return err
	}
	if err := subscription.AddSymbols(osub.Strings("AAPL", "IBM")...); err != nil {
		return err
	}

	<-ctx.Done()
	return nil
}
```

## Documentation

- [Quick start](docs/quick-start.md): install the API and the SDK, run a first program.
- [Configuration](docs/configuration.md): addresses and tokens, endpoint and system properties, isolate arguments,
  logging.
- [Troubleshooting](docs/troubleshooting.md): build, start-up and connection problems.
- [Go API reference](https://pkg.go.dev/github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api) on pkg.go.dev, with the
  package overviews and examples.

Find more in our self-service dxFeed Knowledge Base:

- [dxFeed Knowledge Base](https://kb.dxfeed.com/index.html?lang=en)
    * [Getting Started](https://kb.dxfeed.com/en/getting-started.html)
    * [Troubleshooting](https://kb.dxfeed.com/en/troubleshooting-guidelines.html)
    * [Market Events](https://kb.dxfeed.com/en/data-model/dxfeed-api-market-events.html)
    * [Event Delivery contracts](https://kb.dxfeed.com/en/data-model/model-of-event-publishing.html#event-delivery-contracts)
    * [dxFeed API Event classes](https://kb.dxfeed.com/en/data-model/model-of-event-publishing.html#dxfeed-api-event-classes)
    * [Exchange Codes](https://kb.dxfeed.com/en/data-model/exchange-codes.html)
    * [Order Sources](https://kb.dxfeed.com/en/data-model/qd-model-of-market-events.html#order-x)
    * [Order Book reconstruction](https://kb.dxfeed.com/en/data-model/dxfeed-order-book/order-book-reconstruction.html)
    * [Symbology Guide](https://kb.dxfeed.com/en/data-model/symbology-guide.html)

## Requirements

### Windows

Only x64 versions are supported.

| OS                                    | Version        | Architectures |
|---------------------------------------|----------------|---------------|
| [Windows][Windows-client]             | 8, 8.1         | x64           |
| [Windows 10][Windows-client]          | Version 1607+  | x64           |
| [Windows 11][Windows-client]          | Version 22000+ | x64           |
| [Windows Server][Windows-Server]      | 2012+          | x64           |
| [Windows Server Core][Windows-Server] | 2012+          | x64           |
| [Nano Server][Nano-Server]            | Version 1809+  | x64           |

#### Requirements

* 64-bit [MinGW-w64][mingw] GCC (cgo does not work with MSVC), see [HOW_TO_DEVELOP.md](HOW_TO_DEVELOP.md#windows)
* the Visual C++ Redistributable (`VCRUNTIME140.dll`) that the SDK library needs

[Windows-client]: https://www.microsoft.com/windows/

[Windows-Server]: https://learn.microsoft.com/windows-server/

[Nano-Server]: https://learn.microsoft.com/windows-server/get-started/getting-started-with-nano-server

[mingw]: https://www.msys2.org/

### Linux

x64 and arm64 (aarch64) are supported.

#### Requirements

* [GCC][gcc]

[gcc]: https://gcc.gnu.org/

#### Libc compatibility

- [glibc][glibc]: 2.17+ (the requirement of the SDK; CI runs on Ubuntu 24.04)
- [musl][musl]: temporarily unsupported

[glibc]: https://www.gnu.org/software/libc/

[musl]: https://musl.libc.org/

### macOS

| OS             | Version | Architectures |
|----------------|---------|---------------|
| [macOS][macOS] | 14+     | Arm64         |

Intel Macs (x64) are not supported: SDK 4.0.0 has no library for them. The last release for them is v1.4.0.

[macOS]: https://support.apple.com/macos

#### Requirements

* [Clang][clang]

[clang]:https://opensource.apple.com/projects/llvm-clang/

## Installation

The API is a cgo package: it needs a C compiler (see [Requirements](#requirements)) and the dxFeed Graal Native SDK
library. In short:

```bash
go get github.com/dxfeed/dxfeed-graal-go-api/v2@latest
go run github.com/dxfeed/dxfeed-graal-go-api/v2/cmd/install-sdk
```

then set `CGO_LDFLAGS` (and `PATH` on Windows) as the installer prints. [docs/quick-start.md](docs/quick-start.md)
describes each step for Windows, Linux and macOS, and [docs/troubleshooting.md](docs/troubleshooting.md) the usual
errors.

Without cgo the build fails with `undefined: dxfeed_graal_go_api_requires_cgo_set_CGO_ENABLED_1_and_install_a_C_compiler`:
cgo is off when `CGO_ENABLED=0` is set or when Go finds no C compiler. For the same reason the examples on
pkg.go.dev do not run in the Go Playground; run them locally.

## Usage

### How to connect to QD endpoint

The Go program [above](#the-same-subscription-in-java-and-in-go) connects to the dxFeed demo QD endpoint and prints quotes of AAPL and IBM. It is
the [quick-start](cmd/samples/quick-start/main.go) sample; run it from a clone of this repository with
`go run ./cmd/samples/quick-start`.

<details>
<summary>Output</summary>
<br>

```
Quote{AAPL, eventTime=0, time=..., timeNanoPart=..., sequence=..., bidTime=..., bidExchange=P, bidPrice=..., bidSize=..., askTime=..., askExchange=P, askPrice=..., askSize=...}
```

</details>

### How to connect to dxLink

The same program connects to dxLink with two changes:

* before the endpoint is created, it enables the experimental dxLink support with
  `api.SetSystemProperty("dxfeed.experimental.dxlink.enable", "true")`
  and sets the dxLink scheme with `api.SetSystemProperty("scheme", "ext:opt:sysprops,resource:dxlink.xml")`;
* it connects to `dxlink:wss://demo.dxfeed.com/market-data/dxlink-ws`.

For token-based authorization, the address is `dxlink:wss://demo.dxfeed.com/market-data/dxlink-ws[login=dxlink:token]`.

The [print-quote-events](cmd/samples/print-quote-events/main.go) sample does this. More programs are in
[cmd/samples](cmd/samples).

<details>
<summary>Output</summary>
<br>

```
Quote{AAPL, eventTime=0, time=..., timeNanoPart=..., sequence=..., bidTime=..., bidExchange=P, bidPrice=..., bidSize=..., askTime=..., askExchange=P, askPrice=..., askSize=...}
```

</details>

To familiarize with the dxLink protocol, please click [here](https://demo.dxfeed.com/market-data/dxlink-ws/debug/#/protocol).

### How to answer login requests

A token in the address (`[login=entitle:token]`) stays the same until the next `Connect`. A login handler supplies
the token from Go code instead: it keeps a current token that `SetToken` renews without a reconnect, and its function
gets a request when the server asks for a token that the handler does not have or rejected the one it sent. The
function runs on a goroutine of its own, so it may fetch a token over the network; it answers with `Complete` or
`Fail`.

The program creates the handler with `api.NewLoginHandler(initialToken, fn)`, connects the endpoint to the address that
`handler.Address("host:port")` returns (`host:port[login=callback:<name>]`) and closes the handler after the endpoint.
The [login-handler](cmd/samples/login-handler/main.go) sample does this; it runs offline with a local publisher that
requires a login.

### How to shut down at the end of a program

`api.Shutdown()` stops the SDK before the program exits: no listener is called after it returns (a login handler
function that has already started on its goroutine may still finish), the polls of the
event queues report a closed queue, and all endpoints, the default ones included, are closed and terminated. It is
irreversible: afterwards the Go API returns `api.ErrShutdown` for new endpoints, listeners, event queues and login
handlers, while closing the existing objects works as before. `api.CloseAllAndAwaitTermination()` only closes all
endpoints and waits for them, the listeners stay active. Both block: call them from `main`, not from a listener, for
example as the first line of `main`: `defer func() { _ = api.Shutdown() }()`.

### How to get the order book of a symbol

`model.OrderBookModel` builds the order book of a symbol as the Java `OrderBookModel` does: it merges the composite,
regional, aggregate and individual orders by a filter (`model.OrderBookModelFilterAll` by default), hides an order
behind a more detailed one, multiplies the sizes of all orders but the individual ones by the lot size and sorts the
buy orders from the highest price, the sell orders from the lowest.

The program creates the model with `model.NewOrderBookModel()`, sets the symbol with `SetSymbol("AAPL")`, attaches it
with `Attach(feed)` and reads the snapshots that `GetBuyOrders` and `GetSellOrders` return, for example in
`ModelChanged` of a listener added with `AddListener`. The methods may be called from any goroutine and from a
listener: each model runs on a goroutine of its own, which also calls its listeners, so a listener must not block.
`Close` releases the model; `MarketDepthModel` remains the choice for a book of one order source with a depth limit.
The [order-book-model](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/order-book-model/main.go)
sample prints the book with a filter.

### How to keep the last events of a symbol

`model.IndexedEventModel[E]` and `model.TimeSeriesEventModel[E]` keep the list of the events of a symbol as the Java
models of the same names do: the indexed events, such as orders, ordered by source and index, and the time series
events, such as candles or time and sales, from a time and ordered by time. Removed events leave the list; with
`SetSizeLimit` the list keeps only its last events.

The program creates the model with the event type, for example `model.NewTimeSeriesEventModel[*candle.Candle]()`, sets
the symbol with `SetSymbol(candle.NewCandleSymbol("AAPL{=1d}"))` and, for time series, the time in milliseconds with
`SetFromTime`, attaches the model with `Attach(feed)` and reads the snapshot that `GetEvents` returns, for example in
`ModelChanged` of a listener added with `AddListener`. As in Java, the model keeps only the events whose event symbol
equals its symbol, so the symbol of candles is a candle symbol, not a string. As with `OrderBookModel`, the methods
may be called from any goroutine and from a listener, each model runs on a goroutine of its own, and `Close` releases
it.
The [indexed-event-model](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/indexed-event-model/main.go)
and [time-series-event-model](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/time-series-event-model/main.go)
samples print the orders and the candles of a symbol.

## Tools

[cmd/tools](cmd/tools) holds command-line tools that subscribe to market events of the specified symbols and measure
the feed. Each release has them built as archives on the
[releases page](https://github.com/dxFeed/dxfeed-graal-go-api/releases): `tools-win-x64-<version>.zip`,
`tools-linux-x64-<version>.zip`, `tools-linux-aarch64-<version>.zip` and `tools-osx-aarch64-<version>.zip`.

* [connect](cmd/tools/connect.go)
  connects to the address, subscribes to the events of the symbols and prints them
* [diagnose](cmd/tools/diagnose.go)
  checks the connection to the address step by step (DNS, TCP, the endpoint, the events of the symbols) and prints a
  report with secrets masked and a verdict, which is also the exit status; `--compare` diagnoses a second address
* [dump](cmd/tools/dump.go)
  prints the events received from the address, such as a tape file, and can write them to another tape file
* [perftest](cmd/tools/perftest.go)
  connects to the address and prints the rate of events, the rate of listener calls and the number of events in a call
* [latencytest](cmd/tools/latencytest.go)
  connects to the address and calculates the latency of the TimeAndSale events
* [nettest](cmd/tools/nettest.go)
  publishes (`p`) or receives (`c`) generated Trade, TimeAndSale or Quote events at a controlled rate and prints the
  rate and the lag, as the
  [NetTest specification](https://github.com/dxFeed/dxfeed-graal-native-sdk/blob/v4.0.0/docs/wrapper-guide/nettest.md)
  `nettest/1` of the SDK defines them, so that its output compares with the NetTest of the other APIs, such as
  `tools nettest p :7001 -S 1000 -r */100k -c stream` and `tools nettest c 127.0.0.1:7001 -S 1000 -c stream`;
  `c --delivery poll` takes the events from an event queue of each instance instead of a listener;
  `--summary <file>` writes a JSON summary of the run and `--metrics-port [<host>:]<port>` serves the metrics in the
  Prometheus text format. Differences from the specification:
  * the optional `-X<option>`, `-XX:<option>` and `--legacy` are not supported and exit with the status 2;
  * on Windows the event time is read from `GetSystemTimePreciseAsFileTime`, as in the C++ and Rust tools, not as
    the wall-clock time at the start plus the monotonic time since then, as the specification prescribes: that clock
    starts up to 1 ms behind the system time and drifts from it by tens of microseconds a second
* [qds](cmd/tools/qds.go)
  runs the QDS tools of the SDK with their command line in one argument, such as
  `tools qds "connect demo.dxfeed.com:7300 Quote AAPL -stat 5s"`; without arguments it lists them. Its tool `record`
  writes the data of a subscription to a tape without losses

Run a tool as `tools <tool> <address> <types> <symbols> [<options>]` (`nettest` and `qds` take the arguments shown
above), or from a clone of this repository as
`go run ./cmd/tools <tool> ...`; a tool without arguments or with `-h` prints its help, such as
`go run ./cmd/tools connect`, and `tools --version` prints the versions of the tools and of the SDK. The options follow
the tools of the dxFeed C++ API, such as `-p`/`--properties`, `-t`/`--tape`, `-q`/`--quiet` and `--force-stream`.
A wrong argument or an unknown option prints the error and the help with the exit status 2; an error of a run gives
the exit status 1.

To run tools on macOS, it may be necessary to unquarantine them:

```
sudo /usr/bin/xattr -r -d com.apple.quarantine <directory_with_tools>
```

## Samples

[cmd/samples/README.md](cmd/samples/README.md) lists the samples by topic and tells which of them need no network.
The C++ samples and their Go ports:

- [x] [ConvertTapeFile](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/convert-tape-file/main.go)
  demonstrates how to convert one tape file to another tape file with optional intermediate processing or filtering
- [x] [DxFeedFileParser](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/file-parser/main.go)
  is a simple demonstration of how events are read from a tape file
- [x] [DxFeedSample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/quote-and-trade/main.go)
  is a simple demonstration of how to create multiple event listeners and subscribe to `Quote` and `Trade` events
- [x] [QuickStart](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/quick-start/main.go)
  is the program shown in this README: it subscribes to `Quote` events of AAPL and IBM and prints them
- [x] [PrintQuoteEvents](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/print-quote-events/main.go)
  is a simple demonstration of how to subscribe to the `Quote` event over dxLink
- [x] [PrintIndexedEvents](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/print-indexed-events/main.go)
  is a simple demonstration of how to subscribe to `Order` events of one source with
  an `IndexedEventSubscriptionSymbol` and to track the connection state
- [x] [EndpointReconnect](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/endpoint-reconnect/main.go)
  is a simple demonstration of how to watch the connectors and the connection errors of an endpoint, to reconnect it and
  to stop and start one of its connectors
- [x] [Auth](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/auth/main.go)
  is a simple demonstration of how to connect with an authorization token and renew it periodically
- [x] [LoginHandler](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/login-handler/main.go)
  is a simple demonstration of how to answer the login requests of a server from Go code with a login handler
- [x] [PrintCandles](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/print-candles/main.go)
  is a simple demonstration of how to subscribe to the candles of a `CandleSymbol` from a time
- [x] [OnDemandReplay](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/ondemand-replay/main.go)
  is a simple demonstration of how to replay historical data with `OnDemandService`
- [x] [CandleDataDownload](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/candle-data-download/main.go)
  is a simple demonstration of how to download candles with `HistoryEndpoint`
- [x] [PriceLevelServiceClient](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/price-level-service-client/main.go)
  is a simple demonstration of how to request the price levels and the quotes from the ORCS price level service
- [x] [PrintLastEvents](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/print-last-events/main.go)
  is a simple demonstration of how to request the last events and a time series with promises and wait for them
- [x] [IncOrderSnapshot](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/inc-order-snapshot/main.go)
  is a simple demonstration of how to receive the snapshot and the incremental updates of the orders of a source
  with `IndexedTxModel`
- [x] [MarketDepthModel](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/market-depth-model/main.go)
  is a simple demonstration of how to print the order book of a symbol with `MarketDepthModel`
- [x] [SimpleOrderBook](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/simple-order-book/main.go)
  is a simple demonstration of how to build an order book from the transactions of `IndexedTxModel`
- [x] [OrderBookModel](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/order-book-model/main.go)
  is a simple demonstration of how to print the order book of a symbol with `OrderBookModel` and a filter
- [x] [IndexedEventModel](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/indexed-event-model/main.go)
  is a simple demonstration of how to keep the orders of a symbol with `IndexedEventModel`
- [x] [TimeSeriesEventModel](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/time-series-event-model/main.go)
  is a simple demonstration of how to keep the candles of a symbol from a time with `TimeSeriesEventModel`
- [x] [DXFeedCandleChart](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/ui/candle-chart/main.go)
  is a simple demonstration of how to draw the candles of a symbol in a window with `TimeSeriesEventModel`; the UI
  samples are a [module of their own](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/ui/README.md)
- [x] [DXFeedTimeAndSales](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/ui/time-and-sales/main.go)
  is a simple demonstration of how to show the last trades of a symbol in a table with IndexedEventModel, in a
  window or, with [time-and-sales-tui](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/ui/time-and-sales-tui/main.go),
  in a terminal
- [x] [WriteTapeFile](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/write-tape-file/main.go)
  is a simple demonstration of how to write events to a tape file
- [x] [DxFeedIpfConnect](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/feed-ipf-connect/main.go)
  is a simple demonstration of how to get Instrument Profiles and subscribe to their symbols
- [x] [DXFeedLiveIpfSample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/live-ipf/main.go)
  is a simple demonstration of how to get live updates for Instrument Profiles
- [x] [DXFeedOptionChain](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/option-chain/main.go)
  is a simple demonstration of how to build option chains and print their series and strikes
- [x] [DxFeedPublishProfiles](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/publish-profiles/main.go)
  is a simple demonstration of how to publish market events; [RequestProfile](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/request-profile/main.go)
  requests them
- [x] [ScheduleSample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/schedule/main.go)
  is a simple demonstration of how to get various scheduling information for instruments
- [x] [DXFeedconnect](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/connect/main.go)
  is a simple demonstration of how to subscribe to events of different types and symbols, optionally from a given time
- [x] [FetchDailyCandles](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/fetch-daily-candles/main.go)
  is a simple demonstration of how to fetch the daily candles of a period as a time series promise
- [x] [LastEventConsole](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/last-event-console/main.go)
  is a simple demonstration of how to keep the last events of many symbols in memory and look them up
- [x] [MultipleMarketDepth](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/multiple-market-depth/main.go)
  is a simple demonstration of how to keep the order books of several symbols
- [x] [PriceLevelBook](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/price-level-book/main.go)
  is a simple demonstration of how to aggregate orders into price levels

## Current State

### Endpoint Roles

- [x] [FEED](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Role.html#FEED)
  connects to the remote data feed provider and is optimized for real-time or delayed data processing,
  **this is a default role**

- [x] [STREAM_FEED](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Role.html#STREAM_FEED)
  is similar to `Feed` and also connects to the remote data feed provider but is designed for bulk data parsing from
  files

- [x] [PUBLISHER](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Role.html#PUBLISHER)
  connects to the remote publisher hub (also known as multiplexor) or creates a publisher on the local host

- [x] [STREAM_PUBLISHER](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Role.html#STREAM_PUBLISHER)
  is similar to `Publisher` and also connects to the remote publisher hub, but is designed for bulk data publishing


- [x] [LOCAL_HUB](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Role.html#LOCAL_HUB)
  is a local hub without the ability to establish network connections. Events published via `Publisher` are delivered to
  local `Feed` only

- [x] [ON_DEMAND_FEED](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Role.html#ON_DEMAND_FEED)
  is similar to `Feed`, but it is designed to be used
  with  [OnDemandService](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ondemand/OnDemandService.html) for historical
  data replay only

### Event Types

- [x] [Order](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/Order.html)
  is a snapshot of the full available market depth for a symbol

- [x] [SpreadOrder](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/SpreadOrder.html)
  is a snapshot of the full available market depth for all spreads

- [x] [AnalyticOrder](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/AnalyticOrder.html)
  is an `Order` extension that introduces analytic information, such as adding iceberg-related information to a given
  order

- [x] [OtcMarketsOrder](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/OtcMarketsOrder.html)
  is an order of the OTC Markets: a bid or an ask of an OTC Markets quote

- [x] [MarketMaker](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/MarketMaker.html)
  is the top bid and ask of one market participant on one exchange

- [x] [OrderImbalance](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/OrderImbalance.html)
  is the imbalance of the buy and sell orders of an auction

- [x] NuamOrder, NuamTimeAndSale and NuamTrade
  are the order, time and sale and trade events of the Nuam Exchange with its specific fields

- [x] [Trade](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/Trade.html)
  is a snapshot of the price and size of the last trade during regular trading hours and an overall day volume and day
  turnover

- [x] [TradeETH](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/TradeETH.html)
  is a snapshot of the price and size of the last trade during extended trading hours and the extended trading hours day
  volume and day turnover

- [x] [Candle](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/candle/Candle.html)
  event with open, high, low, and close prices and other information for a specific period

- [x] [Quote](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/Quote.html)
  is a snapshot of the best bid and ask prices and other fields that change with each quote

- [x] [Profile](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/Profile.html)
  is a snapshot that contains the security instrument description

- [X] [Summary](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/Summary.html)
  is a snapshot of the trading session, including session highs, lows, etc.

- [x] [TimeAndSale](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/TimeAndSale.html)
  represents a trade or other market event with price, such as the open/close price of a market, etc.

- [X] [Greeks](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/option/Greeks.html)
  is a snapshot of the option price, Black-Scholes volatility, and greeks

- [x] [Series](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/option/Series.html)
  is a snapshot of computed values available for all options series for a given underlying symbol based on options
  market prices

- [x] [TheoPrice](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/option/TheoPrice.html)
  is a snapshot of the theoretical option price computation that is periodically performed
  by [dxPrice](http://www.devexperts.com/en/products/price.html) model-free computation

- [X] [Underlying](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/option/Underlying.html)
  is a snapshot of computed values available for an option underlying symbol based on the market’s option prices

- [x] [OptionSale](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/market/OptionSale.html)
  represents a trade or another market event with the price (for example, market open/close price, etc.) for each option
  symbol listed under the specified `Underlying`

- [x] [Configuration](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/misc/Configuration.html)
  is an event with an application-specific attachment

- [x] [Message](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/misc/Message.html)
  is an event with an application-specific attachment

- [x] [TextMessage](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/misc/TextMessage.html)
  is an event with an application-specific text, a time and a sequence

- [x] [TextConfiguration](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/misc/TextConfiguration.html)
  is an event with an application-specific versioned text configuration

### Subscription Symbols

- [x] [osub.String](https://pkg.go.dev/github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub#String)
  is a string representation of the symbol; `osub.Strings` converts several strings at once

- [x] [TimeSeriesSubscriptionSymbol](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/osub/TimeSeriesSubscriptionSymbol.html)
  represents subscription to time-series events

- [x] [IndexedEventSubscriptionSymbol](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/osub/IndexedEventSubscriptionSymbol.html)
  represents subscription to a specific source of indexed events

- [x] [WildcardSymbol.ALL](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/osub/WildcardSymbol.html)
  represents a  *wildcard* subscription to all events of the specific event type

- [x] [CandleSymbol](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/candle/CandleSymbol.html)
  is a symbol used with [DXFeedSubscription](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeedSubscription.html)
  class to subscribe for [Candle](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/event/candle/Candle.html) events
  (subscribe with `osub.Candle(candle.NewCandleSymbol("AAPL{=5m}"))`)

### Subscriptions & Models

- [x] [DXFeedSubscription](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeedSubscription.html)
  is a subscription for a set of symbols and event types

- [x] [DXFeedTimeSeriesSubscription](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeedTimeSeriesSubscription.html)
  extends `DXFeedSubscription` to conveniently subscribe to time series events for a set of symbols and event types
  (create it with `DXFeed.CreateTimeSeriesSubscription`)

- [x] `EventQueue` and `SharedEventQueue` receive the events of subscriptions by polling on a goroutine of the
  application, without listeners; a shared queue serves several subscriptions with a tag each, and its executor runs
  the listeners of models in the polls (an extension of the Graal Native SDK, not in the Java API)

- [x] [ObservableSubscription](https://github.com/devexperts/QD/blob/master/dxfeed-api/src/main/java/com/dxfeed/api/osub/ObservableSubscription.java)
  is an observable set of subscription symbols for the specific event type
  (get it with `DXPublisher.Subscription`; [sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/publish-profiles/main.go))

- [x] [GetLastEvent](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getLastEvent-E-)
  returns the last event for the specified event instance
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/quote-and-trade/main.go))

- [x] [GetLastEvents](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getLastEvents-java.util.Collection-)
  returns the last events for the specified event instances list

- [x] [GetLastEventPromise](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getLastEventPromise-java.lang.Class-java.lang.Object-)
  requests the last event for the specified event type and symbol
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/last-event-console/main.go))

- [x] [GetLastEventsPromises](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getLastEventsPromises-java.lang.Class-java.util.Collection-)
  requests the last events for the specified event type and symbol collection
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/print-last-events/main.go))

- [x] [GetLastEventIfSubscribed](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getLastEventIfSubscribed-java.lang.Class-java.lang.Object-)
  returns the last event for the specified event type and symbol if there’s a subscription for it

- [x] [GetIndexedEventsPromise](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getIndexedEventsPromise-java.lang.Class-java.lang.Object-com.dxfeed.event.IndexedEventSource-)
  requests an indexed events list for the specified event type, symbol, and source

- [x] [GetIndexedEventsIfSubscribed](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getIndexedEventsIfSubscribed-java.lang.Class-java.lang.Object-com.dxfeed.event.IndexedEventSource-)
  returns a list of indexed events for the specified event type, symbol, and source, if there’s a subscription for it

- [x] [GetTimeSeriesPromise](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getTimeSeriesPromise-java.lang.Class-java.lang.Object-long-long-)
  requests time series events for the specified event type, symbol, and time range
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/fetch-daily-candles/main.go))

- [x] [GetTimeSeriesIfSubscribed](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html#getTimeSeriesIfSubscribed-java.lang.Class-java.lang.Object-long-long-)
  requests time series events for the specified event type, symbol, and time range if there’s a subscription for it

- [x] [TimeSeriesEventModel](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/TimeSeriesEventModel.html)
  keeps the list of the time series events of a symbol from a time, such as candles, ordered by time
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/time-series-event-model/main.go))

- [x] [IndexedEventModel](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/IndexedEventModel.html)
  keeps the list of the indexed events of a symbol, such as orders, ordered by source and index
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/indexed-event-model/main.go))

- [x] [IndexedTxModel](https://github.com/dxFeed/dxfeed-graal-cxx-api/blob/main/include/dxfeed_graal_cpp_api/model/IndexedTxModel.hpp)
  passes the complete transactions of the indexed events of a symbol, such as the orders of an order book, to its
  listener ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/inc-order-snapshot/main.go))

- [x] [TimeSeriesTxModel](https://github.com/dxFeed/dxfeed-graal-cxx-api/blob/main/include/dxfeed_graal_cpp_api/model/TimeSeriesTxModel.hpp)
  passes the complete transactions of the time series events of a symbol from a time, such as candles, to its
  listener

- [x] [MarketDepthModel](https://github.com/dxFeed/dxfeed-graal-cxx-api/blob/main/include/dxfeed_graal_cpp_api/model/MarketDepthModel.hpp)
  keeps the order book of a symbol on top of `IndexedTxModel` and passes its best orders, up to a depth limit, to its
  listener ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/market-depth-model/main.go))

- [x] [OrderBookModel](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/market/OrderBookModel.html)
  is the order book of a symbol with the composite, regional, aggregate and individual orders chosen by a filter and
  the lot size applied; its methods may be called from any goroutine
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/order-book-model/main.go))

### IPF & Schedule

- [x] [InstrumentProfile](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/InstrumentProfile.html)
  represents basic profile information about a market instrument
  ([Java API sample](https://github.com/devexperts/QD/blob/master/dxfeed-samples/src/main/java/com/dxfeed/sample/ipf/DXFeedIpfConnect.java))

- [x] [InstrumentProfileReader](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/InstrumentProfileReader.html) reads
  instrument profiles from the stream using Instrument Profile Format (IPF) from a file or a URL, with a user and a password
  or an authorization token, and with timeouts and cancellation by a context; fields are read and written by name in the
  IPF text form

- [x] [InstrumentProfileWriter](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/InstrumentProfileWriter.html) writes
  instrument profiles to a file in the IPF format

- [x] [InstrumentProfileCollector](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/live/InstrumentProfileCollector.html)
  collects instrument profile updates and provides the live instrument profiles list
  ([Java API sample](https://github.com/devexperts/QD/blob/master/dxfeed-samples/src/main/java/com/dxfeed/sample/ipf/DXFeedLiveIpfSample.java))

- [x] [InstrumentProfileConnection](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/live/InstrumentProfileConnection.html)
  connects to an instrument profile URL and reads instrument profiles with support of streaming live updates

- [x] [IPFSymbolFilter](https://pkg.go.dev/github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/ipf#IPFSymbolFilter)
  accepts the symbols of an instrument profile file or URL, also with attributes, and updates them from the source

- [x] [Schedule](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/Schedule.html)
  provides API to retrieve and explore various exchanges’ trading schedules and different financial instrument classes,
  and to check schedule definitions and default schedule data for problems (experimental)
  ([Java API sample](https://github.com/devexperts/QD/blob/master/dxfeed-samples/src/main/java/com/dxfeed/sample/schedule/ScheduleSample.java))

- [x] [Option Series](https://github.com/devexperts/QD/blob/master/dxfeed-api/src/main/java/com/dxfeed/ipf/option/OptionSeries.java)
  is a series of call and put options with different strike sharing the same attributes of expiration, last trading day,
  spc, multiplies,
  etc. ([Java API sample](https://github.com/devexperts/QD/blob/master/dxfeed-samples/src/main/java/com/dxfeed/sample/ipf/option/DXFeedOptionChain.java))

### Services

- [x] [OnDemandService](https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ondemand/OnDemandService.html)
  provides on-demand historical tick data replay controls
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/ondemand-replay/main.go))
- [x] [HistoryEndpoint](https://github.com/dxFeed/dxfeed-graal-cxx-api/blob/main/include/dxfeed_graal_cpp_api/candlewebservice/HistoryEndpoint.hpp)
  downloads candles and other time series events from the candle web service, with timeouts and cancellation by a context
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/candle-data-download/main.go))
- [x] [PriceLevelService](https://github.com/dxFeed/dxfeed-graal-cxx-api/blob/main/include/dxfeed_graal_cpp_api/orcs/PriceLevelService.hpp)
  requests the price levels (orders) and the quotes from the ORCS price level service, with timeouts of the requests, and
  checks them
  ([sample](https://github.com/dxFeed/dxfeed-graal-go-api/blob/main/cmd/samples/price-level-service-client/main.go))

## Contributing

Bug reports, questions and pull requests are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md), and
[HOW_TO_DEVELOP.md](HOW_TO_DEVELOP.md) for building the API and running the tests.
