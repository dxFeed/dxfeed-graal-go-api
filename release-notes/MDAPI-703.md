* **\[MDAPI-703]\[GO]** `api.Shutdown()` stops the SDK at the end of a program: it deactivates all listeners and event
  queues, then closes all endpoints and waits for them; `api.CloseAllAndAwaitTermination()` closes all endpoints and
  waits without stopping the listeners. After `Shutdown`, new endpoints, listeners, event queues and login handlers
  return `api.ErrShutdown`.
