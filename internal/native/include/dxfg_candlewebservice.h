// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK CandleWebService, HistoryEndpoint types declarations
 */

#ifndef DXFG_CANDLEWEBSERVICE_H
#define DXFG_CANDLEWEBSERVICE_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "dxfg_javac.h"
#include "graal_isolate.h"

#include "dxfg_events.h"

/** @defgroup CandleWebService CandleWebService
 *  @brief The client of the history (candle web) service: a request of the time series events of a symbol within a
 *  time range over HTTP, configured with a builder.
 *
 *  dxfg_v4_HistoryEndpoint_newBuilder() creates a builder, the functions dxfg_v4_HistoryEndpoint_Builder_withAddress(),
 *  dxfg_v4_HistoryEndpoint_Builder_withUserName() and the other `dxfg_v4_HistoryEndpoint_Builder_with*` functions set
 *  its parameters and dxfg_v4_HistoryEndpoint_Builder_build() creates the endpoint, which
 *  dxfg_v4_HistoryEndpoint_getTimeSeries() uses to request the events.
 *
 *  The functions are in dxfg_v4_candlewebservice.h. A handle that a function returns is owned by the caller: release
 *  it with dxfg_v4_JavaObjectHandler_release() (see the group Javac for the ownership rules).
 *  @{
 */

/**
 * @brief A handle of a history endpoint, the client of the history service; release it with
 * dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_HistoryEndpoint_Builder_build(). The endpoint holds only the settings of the requests: it does
 * not keep a connection open, there is nothing to close. Releasing the handle drops the reference to the settings.
 */
typedef struct dxfg_history_endpoint_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_history_endpoint_t;

/**
 * @brief A handle of a builder of history endpoints (Java `HistoryEndpoint.Builder`); release it with
 * dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_HistoryEndpoint_newBuilder(), set the parameters with the
 * dxfg_v4_HistoryEndpoint_Builder_with*() functions (they change this builder) and create an endpoint with
 * dxfg_v4_HistoryEndpoint_Builder_build(). The builder stays valid after that: it can be changed and used to build
 * more endpoints.
 */
typedef struct dxfg_history_endpoint_builder_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_history_endpoint_builder_t;

/**
 * @brief The compression of the data that the history service sends.
 *
 * Java: `HistoryEndpoint.Compression`. The compression is requested from the service and the response is
 * decompressed accordingly.
 */
typedef enum dxfg_history_endpoint_compression_t {
    /** The data is not compressed. */
    DXFG_HISTORY_ENDPOINT_COMPRESSION_NONE = 0,
    /** The data is compressed with ZIP. */
    DXFG_HISTORY_ENDPOINT_COMPRESSION_ZIP,
    /** The data is compressed with GZIP. */
    DXFG_HISTORY_ENDPOINT_COMPRESSION_GZIP,
} dxfg_history_endpoint_compression_t;

/**
 * @brief The format of the data that the history service sends.
 *
 * Java: `HistoryEndpoint.Format`. The format is requested from the service and the response is parsed accordingly.
 */
typedef enum dxfg_history_endpoint_format_t {
    /** The data is plain text. */
    DXFG_HISTORY_ENDPOINT_FORMAT_TEXT = 0,
    /** The data is comma-separated values. */
    DXFG_HISTORY_ENDPOINT_FORMAT_CSV,
    /** The data is in the binary format. */
    DXFG_HISTORY_ENDPOINT_FORMAT_BINARY,
} dxfg_history_endpoint_format_t;

/** @} */ // end of CandleWebService

#ifdef __cplusplus
}
#endif

#endif // DXFG_CANDLEWEBSERVICE_H
