// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Publisher types declarations
 */

#ifndef DXFG_PUBLISHER_H
#define DXFG_PUBLISHER_H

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

/** @defgroup Publisher Publisher
 *  @brief Publishing of events to the local and remote feeds, and the observable subscriptions that tell which
 *  symbols the feeds are subscribed to.
 *
 *  The publisher (dxfg_publisher_t) publishes events to the feeds that are connected to it locally or over
 *  the network. The observable subscription of the publisher (dxfg_observable_subscription_t) is the set of symbols
 *  that the feeds are subscribed to for one event type: add a change listener
 *  (dxfg_v4_ObservableSubscriptionChangeListener_new()) to know when to publish the events.
 *
 *  The functions are in dxfg_v4_publisher.h. The ownership rules (handles, lists) are the ones of the group @ref Javac.
 *  A list that is passed to a function is only read by the SDK: the caller keeps its ownership. A list that a function
 *  returns is released by the caller with the function given in the description of the function.
 *  @{
 */

/// @cond
// Forward declaration: the type is described in dxfg_javac.h.
typedef struct dxfg_java_object_handler dxfg_java_object_handler;
/// @endcond

/**
 * @brief A handle of a Java DXPublisher object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Get it with dxfg_v4_DXPublisher_getInstance() or dxfg_v4_DXEndpoint_getPublisher(). Releasing the handle does not
 * close the endpoint of the publisher.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXPublisher.html">Javadoc</a>
 */
typedef struct dxfg_publisher_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_publisher_t;

/**
 * @brief A handle of a Java ObservableSubscription object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * It is the observable set of the symbols that the feeds are subscribed to, for one event type. Get it with
 * dxfg_v4_DXPublisher_getSubscription(). The subscription is closed when the endpoint of the publisher is closed.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/osub/ObservableSubscription.html">Javadoc</a>
 */
typedef struct dxfg_observable_subscription_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_observable_subscription_t;

/** @} */ // end of Publisher

#ifdef __cplusplus
}
#endif

#endif // DXFG_PUBLISHER_H