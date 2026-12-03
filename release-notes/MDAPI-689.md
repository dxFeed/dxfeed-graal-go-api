* **\[MDAPI-689]\[GO]** The API is built against the dxFeed Graal Native SDK 3.20.0; install the library with
  `go run github.com/dxfeed/dxfeed-graal-go-api/cmd/install-sdk`.
  * `tools nettest` follows the NetTest specification of SDK 3.20.0: at the end of a run `p` waits until its endpoints
    have processed what was published before it writes the summary and closes them, and a failed wait ends the run
    with exit code 1; `p` with the role `PUBLISHER` and a `tape:` address warns that such a tape drops its oldest
    records when it falls behind, which `--role STREAM_PUBLISHER` (or `-c stream`) avoids.
  * The help of `tools qds` notes that a tape of `connect` with the stream or history contract drops the oldest
    records when it falls behind the incoming data.
