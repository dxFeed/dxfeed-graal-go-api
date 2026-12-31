// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK ORCS API types declarations
 */

#ifndef DXFG_ORCS_H
#define DXFG_ORCS_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "dxfg_events.h"
#include "dxfg_javac.h"
#include "graal_isolate.h"

/**
 * @defgroup OrcsApi ORCS API
 * @brief The client of the ORCS (order and quote history) service: price levels and quotes of a candle symbol within a
 * time range, the order sources and symbols that are available to the client, and the checker of an order list.
 *
 * The functions are in dxfg_v4_orcs.h. A handle that a function returns is owned by the caller: release it with
 * dxfg_v4_JavaObjectHandler_release() (see the group Javac for the ownership rules). A list of events is released with
 * dxfg_v4_event_type_list_release(), the other lists have their own `_release` functions.
 */

/**
 * @defgroup PriceLevelService PriceLevelService
 * @brief The handle of the client of the price level service.
 * @ingroup OrcsApi
 * @{
 */

/**
 * @brief A handle of a client of the price level service; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_PriceLevelService_new(), which connects it to an RMI endpoint. Releasing the handle does not
 * close the connection: call dxfg_v4_PriceLevelService_close().
 *
 * https://docs.dxfeed.com/orcs/com/dxfeed/orcs/api/PriceLevelService.html
 */
typedef struct dxfg_price_level_service_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_price_level_service_t;

/// @} end of PriceLevelService

/**
 * @defgroup AuthOrderSource AuthOrderSource
 * @brief The order sources and symbols that are available to the client, and the structures that describe them.
 * @ingroup OrcsApi
 * @{
 */

/**
 * @brief A handle of Java AuthOrderSource: the information about the symbols that are available to the client for the
 * entitled collection of order sources; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Get it with dxfg_v4_PriceLevelService_getAuthOrderSource(); read it with dxfg_v4_AuthOrderSource_getByIds() or
 * dxfg_v4_AuthOrderSource_getByOrderSources().
 *
 * https://docs.dxfeed.com/orcs/com/dxfeed/orcs/api/AuthOrderSource.html
 */
typedef struct dxfg_auth_order_source_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_auth_order_source_t;

/**
 * @brief An entry of the symbols by the identifier of an order source (Java `Map.Entry<Integer, Set<String>>`).
 *
 * The structure belongs to the list dxfg_symbols_by_order_source_id_map_entry_list_t that contains it.
 */
typedef struct dxfg_symbols_by_order_source_id_map_entry_t {
    /** The identifier of the order source (the `id` of a dxfg_indexed_event_source_t of the type ORDER_SOURCE). */
    int32_t order_source_id;
    /** The symbols that are available to the client for the order source (UTF-8 null-terminated strings, in an
     * unspecified order); the list belongs to the entry and is freed with it. */
    dxfg_string_list *symbols;
} dxfg_symbols_by_order_source_id_map_entry_t;

/**
 * @brief A list of the entries of the symbols by the identifier of an order source (Java
 * `Collection<? extends Map.Entry<Integer, Set<String>>>`).
 *
 * Returned by dxfg_v4_AuthOrderSource_getByIds(); release it with
 * dxfg_v4_symbols_by_order_source_id_map_entry_list_release().
 */
typedef struct dxfg_symbols_by_order_source_id_map_entry_list_t {
    /** The number of the entries; 0 for an empty list. */
    int32_t size;
    /** The array of `size` pointers to the entries; NULL for an empty list. */
    dxfg_symbols_by_order_source_id_map_entry_t **elements;
} dxfg_symbols_by_order_source_id_map_entry_list_t;

/**
 * @brief An entry of the symbols by an order source (Java `Map.Entry<? extends IndexedEventSource, Set<String>>`).
 *
 * The structure belongs to the list dxfg_symbols_by_order_source_map_entry_list_t that contains it.
 */
typedef struct dxfg_symbols_by_order_source_map_entry_t {
    /** The order source, a dxfg_indexed_event_source_t of the type ORDER_SOURCE; it belongs to the entry and is freed
     * with it. */
    dxfg_indexed_event_source_t *order_source;
    /** The symbols that are available to the client for the order source (UTF-8 null-terminated strings, in an
     * unspecified order); the list belongs to the entry and is freed with it. */
    dxfg_string_list *symbols;
} dxfg_symbols_by_order_source_map_entry_t;

/**
 * @brief A list of the entries of the symbols by an order source (Java
 * `Collection<? extends Map.Entry<? extends IndexedEventSource, Set<String>>>`).
 *
 * Returned by dxfg_v4_AuthOrderSource_getByOrderSources(); release it with
 * dxfg_v4_symbols_by_order_source_map_entry_list_release().
 */
typedef struct dxfg_symbols_by_order_source_map_entry_list_t {
    /** The number of the entries; 0 for an empty list. */
    int32_t size;
    /** The array of `size` pointers to the entries; NULL for an empty list. */
    dxfg_symbols_by_order_source_map_entry_t **elements;
} dxfg_symbols_by_order_source_map_entry_list_t;

/// @} end of AuthOrderSource

#ifdef __cplusplus
}
#endif

#endif // DXFG_ORCS_H
