* **\[MDAPI-640]\[GO]** Faster event receive
  * Listeners and event queues receive events with far fewer allocations: the events of a received batch share
    allocations of up to 64 events, and the symbols received again are reused (0.07 allocations per Trade instead
    of 3). An event kept by the application keeps the allocation it shares alive.
  * NetTest: the consumer no longer looks up the symbol of every event once all subscribed symbols are seen, which
    cut its own share of the Go time.
  * Tools: the environment variables `DXFEED_GO_TOOLS_CPUPROFILE` and `DXFEED_GO_TOOLS_ALLOCSPROFILE` make a tool write
    the CPU and allocation profiles of its run (see HOW_TO_DEVELOP.md).
