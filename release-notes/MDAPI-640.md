* **\[MDAPI-640]\[GO]** Faster event receive
  * NetTest: the consumer no longer looks up the symbol of every event once all subscribed symbols are seen, which
    cut its own share of the Go time.
  * Tools: the environment variables `DXFEED_GO_TOOLS_CPUPROFILE` and `DXFEED_GO_TOOLS_ALLOCSPROFILE` make a tool write
    the CPU and allocation profiles of its run (see HOW_TO_DEVELOP.md).
