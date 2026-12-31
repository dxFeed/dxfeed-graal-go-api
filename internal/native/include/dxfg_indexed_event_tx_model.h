// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK IndexedEventTxModel types declarations; the functions are in
 * dxfg_v4_indexed_event_tx_model.h
 */

#ifndef DXFG_INDEXED_EVENT_TX_MODEL_H
#define DXFG_INDEXED_EVENT_TX_MODEL_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "dxfg_catch_exception.h"
#include "dxfg_events.h"
#include "dxfg_javac.h"
#include "graal_isolate.h"

/** @defgroup IndexedEventTxModel IndexedEventTxModel
 *  @{
 */

/// @cond
// Forward declarations: the types are described in dxfg_feed.h and dxfg_subscription_controller.h.
typedef struct dxfg_feed_t dxfg_feed_t;
typedef struct dxfg_subscription_controller_t dxfg_subscription_controller_t;
/// @endcond

/**
 * The IndexedEventTxModel instance's handle.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/IndexedEventTxModel.html">Javadoc</a>
 */
typedef struct dxfg_indexed_event_tx_model_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_indexed_event_tx_model_t;

/**
 * The IndexedEventTxModel.Builder instance's handle.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/IndexedEventTxModel.Builder.html">Javadoc</a>
 */
typedef struct dxfg_indexed_event_tx_model_builder_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_indexed_event_tx_model_builder_t;

/**
 * The IndexedEventTxModel.Listener instance's handle.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/IndexedEventTxModel.Listener.html">Javadoc</a>
 */
typedef struct dxfg_indexed_event_tx_model_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_indexed_event_tx_model_listener_t;

/**
 * Invoked when a complete transaction (one or more) is received.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] events The list of received events representing one or more completed transactions.
 * @param[in] isSnapshot `true` (1) if the events form a snapshot; `false` (0) otherwise.
 * @param[in] userData Passed to the created listener user data.
 */
typedef void (*dxfg_IndexedEventTxModel_Listener_eventsReceived_f)(graal_isolatethread_t *thread,
                                                                   dxfg_event_type_list *events, int32_t isSnapshot,
                                                                   void *userData);

/** @} */ // end of Feed

#ifdef __cplusplus
}
#endif

#endif // DXFG_INDEXED_EVENT_TX_MODEL_H
