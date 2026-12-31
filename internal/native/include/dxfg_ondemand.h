// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK OnDemand types declarations
 */

#ifndef DXFG_ONDEMAND_H
#define DXFG_ONDEMAND_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"
#include "dxfg_endpoint.h"
#include "dxfg_javac.h"

/** @defgroup OnDemand OnDemand
 *  @brief The control of the on-demand historical tick data replay of an endpoint: start, pause, change the speed and
 *  stop the replay, and query its state.
 *
 *  The service is used to switch a feed from the ordinary real-time or delayed data to the replay of the tick-by-tick
 *  history of the market data without any change in the code that consumes the events. The replay works only when
 *  the endpoint is connected to an on-demand data provider (an address with the "(ondemand:<address>)" component, see
 *  dxfg_v4_DXEndpoint_connect()) and the appropriate credentials are provided.
 *
 *  The functions are in dxfg_v4_ondemand.h. A handle that a function returns is owned by the caller: release it with
 *  dxfg_v4_JavaObjectHandler_release() (see the group Javac for the ownership rules).
 *  @{
 */

/**
 * @brief Forward declarations.
 */
typedef struct dxfg_java_object_handler dxfg_java_object_handler;

/**
 * @brief A handle of a Java OnDemandService object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * One service is associated with each endpoint that has the role #DXFG_ENDPOINT_ROLE_FEED or
 * #DXFG_ENDPOINT_ROLE_ON_DEMAND_FEED: get it with dxfg_v4_OnDemandService_getInstance() or
 * dxfg_v4_OnDemandService_getInstanceByEndpoint(). Releasing the handle does not stop the replay and does not close
 * the endpoint.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ondemand/OnDemandService.html">Javadoc</a>
 */
typedef struct dxfg_on_demand_service_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_on_demand_service_t;

/** @} */ // end of OnDemand

#ifdef __cplusplus
}
#endif

#endif // DXFG_ONDEMAND_H
