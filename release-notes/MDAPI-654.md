* **\[MDAPI-654]\[GO]** Events can be received by polling an event queue instead of listeners
  * `api.EventQueue` (`api.NewEventQueue`) receives the events of one subscription on the goroutine that calls
    `Poll`, which waits up to a timeout and returns the events; `WakeUp` ends a poll early, `Close` ends the polls with
    `api.ErrEventQueueClosed`, and `DroppedEvents` counts the lost events.
  * `api.SharedEventQueue` (`api.NewSharedEventQueue`) serves several subscriptions attached with a tag each and
    returns each event with its tag; its executor (`Executor`) runs the listeners of models, endpoints and
    subscriptions in the polls.
  * `tools nettest` takes `--event Quote` and, on `c`, `--delivery poll`, which receives the events by polling an
    event queue per instance instead of a listener (the optional features `quote` and `delivery` of the NetTest
    specification).
