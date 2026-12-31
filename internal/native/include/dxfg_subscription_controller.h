// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK SubscriptionController types declarations
 */

#ifndef DXFG_SUBSCRIPTION_CONTROLLER_H
#define DXFG_SUBSCRIPTION_CONTROLLER_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "dxfg_javac.h"
#include "graal_isolate.h"

/** @defgroup SubscriptionController SubscriptionController
 *  @brief The controller of the underlying subscription of a subscription or of a model: attaching it to feeds,
 *  the events batch limit, the aggregation period and the executor.
 *
 *  A subscription controller is returned by dxfg_v4_DXFeedSubscription_getSubscriptionController() and by the models
 *  (e.g. dxfg_v4_IndexedEventTxModel_getSubscriptionController()). It manages the underlying subscription of that
 *  subscription or model. It is marked as experimental in the Java API.
 *
 *  The functions are in dxfg_v4_subscription_controller.h. The ownership rules (handles) are the ones of the group
 *  @ref Javac. A handle that a function returns is owned by the caller and is released with
 *  dxfg_v4_JavaObjectHandler_release(). A handle that is passed to a function is only read by the SDK: the caller
 *  keeps its ownership.
 *  @{
 */

/// @cond
// Forward declaration: the type is described in dxfg_feed.h.
typedef struct dxfg_feed_t dxfg_feed_t;
/// @endcond

/**
 * @brief A handle of a Java SubscriptionController object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Get it with dxfg_v4_DXFeedSubscription_getSubscriptionController() or from a model. Releasing the handle does not
 * affect the subscription.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/SubscriptionController.html">Javadoc</a>
 */
typedef struct dxfg_subscription_controller_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_subscription_controller_t;

/** @} */ // end of SubscriptionController

#ifdef __cplusplus
}
#endif

#endif // DXFG_SUBSCRIPTION_CONTROLLER_H