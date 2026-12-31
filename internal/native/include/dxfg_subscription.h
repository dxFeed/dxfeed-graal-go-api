// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Subscription types declarations
 */

#ifndef DXFG_SUBSCRIPTION_H
#define DXFG_SUBSCRIPTION_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"
#include "dxfg_events.h"
#include "dxfg_javac.h"

/** @defgroup Subscription Subscription
 *  @brief Subscriptions to the events of a feed: the event types and the symbols, the listeners of events and of
 *  the changes of the subscription, the executor, the aggregation period and the batch limit.
 *
 *  A subscription (dxfg_subscription_t) is interested in the events whose type is in its set of event types and whose
 *  symbol is in its set of symbols. The event types are set when the subscription is created, the symbols can be
 *  changed at any time. A subscription created by dxfg_v4_DXFeedSubscription_new() or
 *  dxfg_v4_DXFeedSubscription_newWithEventTypes() is detached: it is not attached to any feed and receives no events.
 *  Attach it with dxfg_v4_DXFeedSubscription_attach(). A subscription created by a feed (e.g.
 *  dxfg_v4_DXFeed_createSubscription()) is attached to that feed. A time series subscription
 *  (dxfg_time_series_subscription_t) is a subscription for the time series events that is created by a feed with
 *  dxfg_v4_DXFeed_createTimeSeriesSubscription().
 *
 *  The events are passed to the event listeners (see dxfg_v4_DXFeedEventListener_new()) by the executor of the
 *  subscription, one batch after another. Add the event listeners before the symbols: the listeners receive the
 *  last events of the symbols that were added. The changes of the subscription are passed to the change listeners
 *  (see dxfg_v4_ObservableSubscriptionChangeListener_new()).
 *
 *  A subscription is closed only by dxfg_v4_DXFeedSubscription_close(): releasing its handle does not close it. A
 *  subscription that stays attached to a feed keeps receiving events and is not freed, so close it when it is not
 *  needed any more.
 *
 *  The functions are in dxfg_v4_subscription.h. The ownership rules (handles, strings, lists) are the ones of the group
 *  @ref Javac. A symbol or a list that is passed to a function is only read by the SDK: the caller keeps its ownership.
 *  A list that a function returns is released by the caller with the function given in the description of the function.
 *  @{
 */

/// @cond
// Forward declarations: the types are described in dxfg_feed.h and dxfg_subscription_controller.h.
typedef struct dxfg_feed_t dxfg_feed_t;
typedef struct dxfg_subscription_controller_t dxfg_subscription_controller_t;
/// @endcond

/**
 * @brief A handle of a Java DXFeedSubscription object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_DXFeedSubscription_new(), dxfg_v4_DXFeedSubscription_newWithEventTypes() or with a feed (e.g.
 * dxfg_v4_DXFeed_createSubscription()). Releasing the handle does not close the subscription: call
 * dxfg_v4_DXFeedSubscription_close().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeedSubscription.html">Javadoc</a>
 */
typedef struct dxfg_subscription_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_subscription_t;

/**
 * @brief A handle of a Java DXFeedTimeSeriesSubscription object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A time series subscription is a subscription (dxfg_subscription_t) for the events that are time series: pass
 * `&sub->sub` to the functions that take a dxfg_subscription_t. The symbols that are set are wrapped, for the listeners
 * of the changes, with the time from which the events are subscribed (see
 * dxfg_v4_DXFeedTimeSeriesSubscription_setFromTime()). Create it with dxfg_v4_DXFeed_createTimeSeriesSubscription() or
 * dxfg_v4_DXFeed_createTimeSeriesSubscriptionWithEventTypes().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeedTimeSeriesSubscription.html">Javadoc</a>
 */
typedef struct dxfg_time_series_subscription_t {
    /** The base structure: the fields of dxfg_subscription_t. */
    dxfg_subscription_t sub;
} dxfg_time_series_subscription_t;

/**
 * @brief A handle of a Java DXFeedEventListener object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The listener calls a dxfg_feed_event_listener_function with the received events. Create it with
 * dxfg_v4_DXFeedEventListener_new(). The last handle of the listener that is released deactivates the listener: its
 * function is not called anymore.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXFeedEventListener.html">Javadoc</a>
 */
typedef struct dxfg_feed_event_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_feed_event_listener_t;

/**
 * @brief The function of a dxfg_feed_event_listener_t: called when events are received.
 *
 * The function is called by a thread of the executor of the subscription (the default executor of the feed's
 * endpoint, or the executor set by dxfg_v4_DXFeedSubscription_setExecutor()), not by the thread that added the
 * listener. The calls for one subscription do not overlap: the next batch of events is passed after the function
 * returns for the previous one. The number of events in a batch is limited by the events batch limit (see
 * dxfg_v4_DXFeedSubscription_setEventsBatchLimit()).
 *
 * The list and the events belong to the SDK: it frees them (with their strings) after the function returns. Do not
 * release them, copy what you need to keep.
 *
 * Java: `DXFeedEventListener.eventsReceived(List)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] events The received events.
 * @param[in] user_data The pointer that was passed to dxfg_v4_DXFeedEventListener_new(); the SDK does not use it.
 */
typedef void (*dxfg_feed_event_listener_function)(graal_isolatethread_t *thread, dxfg_event_type_list *events, void *user_data);

/** @} */ // end of Subscription

#ifdef __cplusplus
}
#endif

#endif // DXFG_SUBSCRIPTION_H