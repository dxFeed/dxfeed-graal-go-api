// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Feed types declarations
 */

#ifndef DXFG_FEED_H
#define DXFG_FEED_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "dxfg_events.h"
#include "dxfg_catch_exception.h"
#include "dxfg_javac.h"
#include "graal_isolate.h"

/**
 *  @defgroup Feed Feed
 *  @brief The feed (Java `DXFeed`), its subscriptions, the requests of events, and the promises that the requests
 *  return.
 *
 *  The functions are in dxfg_v4_feed.h. The ownership rules of the handles, the strings and the lists are described
 *  in the group @ref Javac. The events that a function returns are released with dxfg_v4_EventType_release(), the lists
 *  of events with dxfg_v4_event_type_list_release().
 *
 *  A promise is the result of a request that completes later. The functions that start a request return a handle of the
 *  promise: wait for it (dxfg_v4_Promise_awaitWithTimeout()) or add a handler (dxfg_v4_Promise_whenDone()), then read
 *  the result (dxfg_v4_Promise_EventType_getResult(), dxfg_v4_Promise_List_EventType_getResult()) and release the
 *  handle.
 *  @{
 */

/// @cond
// Forward declarations: the types are described in dxfg_subscription.h and dxfg_javac.h.
typedef struct dxfg_subscription_t dxfg_subscription_t;
typedef struct dxfg_time_series_subscription_t dxfg_time_series_subscription_t;
typedef struct dxfg_executor_t dxfg_executor_t;
/// @endcond

/**
 * @brief A handle of a Java DXFeed object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Get the feed of the default endpoint with dxfg_v4_DXFeed_getInstance() or the feed of an endpoint with
 * dxfg_v4_DXEndpoint_getFeed(). Releasing the handle does not close the endpoint of the feed.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeed.html">Javadoc</a>
 */
typedef struct dxfg_feed_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_feed_t;

/**
 * @brief A handle of a Java Promise object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A promise is the result of a computation that completes later, normally or exceptionally. The functions of the feed
 * return the more specific dxfg_promise_event_t and dxfg_promise_events_t, which contain this structure.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/promise/Promise.html">Javadoc</a>
 */
typedef struct dxfg_promise_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_promise_t;

/**
 * @brief A list of promise handles.
 *
 * A list that a function returns is allocated by the SDK: release it with dxfg_v4_promise_list_release(), or with
 * dxfg_v4_java_object_handler_list_release() passing the field `list`. That releases every promise handle, the array of
 * the handles and the list itself.
 */
typedef struct dxfg_promise_list {
    /** The list of the promise handles: the number of the handles and the array of the pointers to them. */
    dxfg_java_object_handler_list list;
} dxfg_promise_list;

/**
 * @brief A handle of a Java Promise object whose result is a list of events; release it with
 * dxfg_v4_JavaObjectHandler_release().
 *
 * It is returned by dxfg_v4_DXFeed_getIndexedEventsPromise() and dxfg_v4_DXFeed_getTimeSeriesPromise(). Read the result
 * with dxfg_v4_Promise_List_EventType_getResult().
 */
typedef struct dxfg_promise_events_t {
    /** The base structure: the promise. Pass `&promise->base` to the functions that take a dxfg_promise_t. */
    dxfg_promise_t base;
} dxfg_promise_events_t;

/**
 * @brief A handle of a Java Promise object whose result is an event; release it with
 * dxfg_v4_JavaObjectHandler_release().
 *
 * It is returned by dxfg_v4_DXFeed_getLastEventPromise(). Read the result with dxfg_v4_Promise_EventType_getResult().
 */
typedef struct dxfg_promise_event_t {
    /** The promise (the field is named `handler`, sic): pass `&promise->handler` to the functions that take
     * a dxfg_promise_t. */
    dxfg_promise_t handler;
} dxfg_promise_event_t;

/**
 * @brief The function that is called when a promise is done.
 *
 * It is added by dxfg_v4_Promise_whenDone() or dxfg_v4_Promise_whenDoneAsync() and called exactly once, when the
 * promise completes normally, completes exceptionally or is cancelled. The thread that calls it is described in
 * dxfg_v4_Promise_whenDone() and dxfg_v4_Promise_whenDoneAsync(). The function can call the SDK functions with the
 * given `thread`, e.g. read the result with dxfg_v4_Promise_EventType_getResult().
 *
 * `promise` is the pointer that was passed to dxfg_v4_Promise_whenDone() or dxfg_v4_Promise_whenDoneAsync(): the caller
 * owns it, the SDK does not release it and does not copy it, so the caller must keep it valid until the function has
 * been called.
 *
 * Java: `PromiseHandler.promiseDone(Promise)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] promise The promise that is done: the pointer given when the function was added.
 * @param[in] user_data The pointer that was passed with the function as is; the SDK does not use it.
 */
typedef void (*dxfg_promise_handler_function)(graal_isolatethread_t *thread, dxfg_promise_t *promise, void *user_data);

/**
 * @brief The result of dxfg_v4_Promise_awaitWithoutException() when the wait timed out (the promise is cancelled then).
 *
 * The value is 1. It differs from #DXFG_EXECUTE_SUCCESSFULLY (0), the result for a promise that has completed normally,
 * and from #DXFG_EXECUTE_FAIL (-1).
 */
#define DXFG_PROMISE_AWAIT_TIMED_OUT ((int32_t)1)

/** @} */ // end of Feed

#ifdef __cplusplus
}
#endif

#endif // DXFG_FEED_H
