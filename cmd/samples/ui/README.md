# Samples with a user interface

The samples in this directory show the data of the API in windows, as the Java samples with the same names do. They
are a Go module of their own, so that the API module gets none of their dependencies; the module takes the API from
this repository (the `replace` directive in [go.mod](go.mod)).

| Sample                                 | Shows                                                                          |
|----------------------------------------|--------------------------------------------------------------------------------|
| [candle-chart](candle-chart/main.go)   | the candles of a symbol, daily or 15-minute, with `TimeSeriesEventModel`       |

By default a sample generates the events of the symbols it shows in a local hub, so it runs offline; `-address`
connects it to a feed, for example `-address demo.dxfeed.com:7300`. Type a symbol and press Enter to show another one.

## Running

Run the samples from this directory:

```shell
go run ./candle-chart
go run ./candle-chart -address demo.dxfeed.com:7300 -symbol IBM
```

The module needs a Go version that [go.mod](go.mod) names, the Graal Native SDK, as the
[README of the API](../../../README.md#installation) describes, and what [Fyne](https://docs.fyne.io/started/) needs to
build a window with cgo and OpenGL:

- Windows: a 64-bit gcc, such as MinGW-w64 of MSYS2, the same that cgo needs for the API;
- Linux: gcc and the headers of OpenGL, X11 and Wayland, on Debian and Ubuntu
  `sudo apt-get install gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev`;
- macOS: the Xcode command line tools (`xcode-select --install`).

The tests need no window or display: `go test ./...` in this directory.

## Licenses

The modules linked into the samples have permissive licenses: BSD-2-Clause, BSD-3-Clause, MIT, ISC, Apache-2.0, or
Unlicense OR BSD-3-Clause. [licenses_test.go](licenses_test.go) lists them for Windows, Linux and macOS and fails when
a new module comes in, so that its license is reviewed first. Fyne embeds fonts with their own licenses: Noto Sans
and Inter Symbols (SIL Open Font License 1.1), DejaVu Sans Mono (Bitstream Vera license, DejaVu changes in the public
domain) and EmojiOne Color (MIT); the samples do not change them.
