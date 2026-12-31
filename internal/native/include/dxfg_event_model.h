// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK EventModel types declarations; the functions are in dxfg_v4_event_model.h
 */

#ifndef DXFG_EVENT_MODEL_H
#define DXFG_EVENT_MODEL_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"
#include "dxfg_javac.h"
#include "dxfg_feed.h"

/** @defgroup EventModel EventModel
 *  @brief The models of the events of one or more symbols: the order book, indexed, time series and transaction
 *  models.
 *
 *  Threads: dxfg_order_book_model_t, dxfg_indexed_event_model_t and dxfg_time_series_event_model_t are not
 *  thread-safe. Only their attach, detach and close functions may be called from any thread. Call any other function
 *  of an attached model, and of its lists, only from inside a listener call or from the thread of the executor that
 *  calls the listeners, or synchronize the calls. The transaction models (dxfg_indexed_tx_model_t and
 *  dxfg_time_series_tx_model_t) are thread-safe.
 *  @{
 */

/**
 * @brief A handle of a Java OrderBookModel object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The model of an order book: it keeps the buy and the sell orders of its symbol in two lists, see
 * dxfg_v4_OrderBookModel_getBuyOrders() and dxfg_v4_OrderBookModel_getSellOrders().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/market/OrderBookModel.html">Javadoc</a>
 */
typedef struct dxfg_order_book_model_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_order_book_model_t;

/**
 * @brief A handle of a Java IndexedEventModel object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The model of a list of indexed events of its symbol, see dxfg_v4_IndexedEventModel_getEventsList().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/IndexedEventModel.html">Javadoc</a>
 */
typedef struct dxfg_indexed_event_model_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_indexed_event_model_t;

/**
 * @brief A handle of a Java TimeSeriesEventModel object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The model of a list of time-series events of its symbol, see dxfg_v4_TimeSeriesEventModel_getEventsList().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/TimeSeriesEventModel.html">Javadoc</a>
 */
typedef struct dxfg_time_series_event_model_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_time_series_event_model_t;

/**
 * @brief A handle of a Java ObservableListModel object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A live list of events that notifies its listeners about its changes. The handle refers to the same list that
 * the model keeps: the list changes as the model receives events.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/ObservableListModel.html">Javadoc</a>
 */
typedef struct dxfg_observable_list_model_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_observable_list_model_t;

/**
 * @brief A handle of a Java ObservableListModelListener object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_ObservableListModelListener_new(). The last handle of the listener that is released
 * deactivates the listener: its function is not called anymore.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/ObservableListModelListener.html">Javadoc</a>
 */
typedef struct dxfg_observable_list_model_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_observable_list_model_listener_t;

/**
 * @brief The function of a dxfg_observable_list_model_listener_t: called after a list of events has changed.
 *
 * The function is called by the executor of the model that owns the list (by default the executor of the feed the
 * model is attached to, see dxfg_v4_IndexedEventModel_setExecutor()), not by the thread that added the listener. Calls
 * of one model are never concurrent. It is safe to query the model and its lists from inside the call.
 *
 * The SDK frees the passed list right after the function returns: the callee must not release it and must copy
 * whatever it needs to keep.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] orders All the events of the changed list, not only the changed ones. The list belongs to the SDK and
 * is valid during the call only.
 * @param[in] user_data The pointer that was passed to dxfg_v4_ObservableListModelListener_new(); the SDK does not use
 * it.
 */
typedef void (*dxfg_observable_list_model_listener_function)(graal_isolatethread_t *thread, dxfg_event_type_list* orders, void *user_data);

/**
 * @brief A handle of a Java OrderBookModelListener object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_OrderBookModelListener_new(). The last handle of the listener that is released
 * deactivates the listener: its function is not called anymore.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/market/OrderBookModelListener.html">Javadoc</a>
 */
typedef struct dxfg_order_book_model_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_order_book_model_listener_t;

/**
 * @brief The function of a dxfg_order_book_model_listener_t: called after an order book model has changed.
 *
 * The function is called by the executor of the model (by default the executor of the feed the model is attached to,
 * see dxfg_v4_OrderBookModel_setExecutor()), not by the thread that added the listener. The calls of one model are
 * never concurrent. The notification says which model changed, not what changed: query the lists
 * dxfg_v4_OrderBookModel_getBuyOrders() and dxfg_v4_OrderBookModel_getSellOrders() to get the new orders.
 *
 * The handle of the model is created for the call and released by the SDK right after the function returns: the callee
 * must not release it. To keep the model, clone the handle with dxfg_v4_JavaObjectHandler_clone().
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] model The model that has changed. The handle is valid during the call only.
 * @param[in] user_data The pointer that was passed to dxfg_v4_OrderBookModelListener_new(); the SDK does not use it.
 */
typedef void (*dxfg_order_book_model_listener_function)(graal_isolatethread_t *thread, dxfg_order_book_model_t* model, void *user_data);

/**
 * @brief The filter of an order book model: which scopes of the order events are shown in the book.
 *
 * If more than one scope is allowed, the events of a more detailed scope hide the events of a less detailed one: an
 * aggregate order of an exchange and a market maker hides the regional order of that exchange, which in turn hides the
 * composite order.
 *
 * Java: `OrderBookModelFilter`.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/model/market/OrderBookModelFilter.html">Javadoc</a>
 */
typedef enum dxfg_order_book_model_filter_t {
    /** Only the composite orders (the best bid or offer of the market) are shown. */
    COMPOSITE,
    /** Only the regional orders (the best bid or offer of an exchange) are shown. */
    REGIONAL,
    /** Only the aggregate orders (a price level or a market maker's best) are shown. */
    AGGREGATE,
    /** Only the individual orders are shown. */
    ORDER,
    /** The composite and the regional orders are shown. */
    COMPOSITE_REGIONAL,
    /** All the orders except the individual ones are shown. */
    COMPOSITE_REGIONAL_AGGREGATE,
    /** The orders of all scopes are shown. */
    ALL,
} dxfg_order_book_model_filter_t;

/**
 * @brief The order in which the events of a snapshot are delivered by a time-series transactional model.
 *
 * Java: `TimeSeriesTxModel.SortOrder`.
 */
typedef enum dxfg_TimeSeriesTxModelSortOrder_t {
    /// Indicates that no sorting should be applied. Events are passed in the order they were received.
    NONE,
    /// Indicates that sorting should be in ascending order by index.
    ASCENDING,
    /// Indicates that sorting should be in descending order by index.
    DESCENDING,
} dxfg_TimeSeriesTxModelSortOrder_t;

/**
 * @name Transactional models
 * IndexedTxModel and TimeSeriesTxModel deliver the complete transactions of indexed events to a listener.
 * Every builder function returns a new handle of the same builder: release every handle the functions return.
 * @{
 */

/**
 * @brief A handle of a Java IndexedTxModel object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The model is an incremental model of indexed events: it delivers the complete transactions of the events of its
 * symbol and sources to its listener. Close the model with dxfg_v4_IndexedTxModel_close() before releasing the handle:
 * an attached model stays attached to the feed.
 */
typedef struct dxfg_indexed_tx_model_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_indexed_tx_model_t;

/**
 * @brief A handle of a Java IndexedTxModel.Builder object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The builder of dxfg_indexed_tx_model_t, see dxfg_v4_IndexedTxModel_newBuilder().
 */
typedef struct dxfg_indexed_tx_model_builder_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_indexed_tx_model_builder_t;

/**
 * @brief A handle of a Java TimeSeriesTxModel object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The model is an incremental model of time-series events: it delivers the complete transactions of the events of
 * its symbol from its time to its listener. Close the model with dxfg_v4_TimeSeriesTxModel_close() before releasing the
 * handle: an attached model stays attached to the feed.
 */
typedef struct dxfg_time_series_tx_model_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_time_series_tx_model_t;

/**
 * @brief A handle of a Java TimeSeriesTxModel.Builder object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The builder of dxfg_time_series_tx_model_t, see dxfg_v4_TimeSeriesTxModel_newBuilder().
 */
typedef struct dxfg_time_series_tx_model_builder_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_time_series_tx_model_builder_t;

/**
 * @brief A handle of a Java TxModelListener object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The listener of the transactional models, create it with dxfg_v4_TxModelListener_new().
 */
typedef struct dxfg_tx_model_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_tx_model_listener_t;

/**
 * @brief The function of a dxfg_tx_model_listener_t: called when one or more complete transactions are received.
 *
 * The function is called by the executor of the model (set with dxfg_v4_IndexedTxModel_Builder_withExecutor() or
 * dxfg_v4_TimeSeriesTxModel_Builder_withExecutor(); by default the executor of the feed), not by the thread that built
 * the model. The calls of one model are never concurrent. The events of one call have the same source and symbol.
 *
 * The SDK creates the source and the list of events for the call and frees them right after the function returns:
 * the callee must not release them and must copy whatever it needs to keep.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] source The source of the events. It is valid during the call only.
 * @param[in] events The events of one or more transactions. They belong to the SDK and are valid during the call
 * only. The list can be empty if an empty snapshot was received and the snapshot processing is on.
 * @param[in] isSnapshot 1 if the events are a snapshot (the state kept for the source has to be cleared), 0 otherwise.
 * @param[in] user_data The pointer that was passed to dxfg_v4_TxModelListener_new(); the SDK does not use it.
 */
typedef void (*dxfg_TxModelListener_function_eventsReceived)(graal_isolatethread_t* thread, dxfg_indexed_event_source_t* source, dxfg_event_type_list* events, int32_t isSnapshot, void* user_data);

/** @} */

/** @} */ // end of EventModel

#ifdef __cplusplus
}
#endif

#endif // DXFG_EVENT_MODEL_H
