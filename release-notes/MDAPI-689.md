* **\[MDAPI-689]\[GO]** The API is built against the dxFeed Graal Native SDK 3.20.0; install the library with
  `go run github.com/dxfeed/dxfeed-graal-go-api/cmd/install-sdk`.
  * QDS 3.359 and its default trading schedules: US equities trade 23/5 from Sunday 2026-12-06 21:00 ET, which opens
    the trade date 2026-12-07. The trading day of `NewYorkETH`, `XNAS`, `EquityUS`, `ARCX` and the other US equity
    venues, and the day of `OPRA` and `OPRA15`, end at 20:15 ET instead of midnight; the pre-market session of
    `NewYorkETH`, `XNAS`, `EquityUS` and `ARCX` starts at 21:00 ET of the previous day. The default schedules apply to
    every date, so with this version a trading day before 2026-12-07 ends at 20:15 ET too, and the days and sessions
    of a replay or a past date differ from those of an older version. New schedules: `XMOD`, `NEON`, `XCNQ`,
    `Gettex`, `Gettex_CERT`, `OPRA_GTH_EQ`, `OPRA15_GTH_IDX` and `OPRA15_GTH_ETF`; `XTSE` is in the time zone
    `Canada/Eastern` and has an after-market session from 16:15 to 17:00.
  * `tools nettest` follows the NetTest specification of SDK 3.20.0: at the end of a run `p` waits until its endpoints
    have processed what was published before it writes the summary and closes them, and a failed wait ends the run
    with exit code 1; `p` with the role `PUBLISHER` and a `tape:` address warns that such a tape drops its oldest
    records when it falls behind, which `--role STREAM_PUBLISHER` (or `-c stream`) avoids.
  * The help of `tools qds` notes that a tape of `connect` with the stream or history contract drops the oldest
    records when it falls behind the incoming data.
