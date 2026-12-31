// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Endpoint types declarations
 */

#ifndef DXFG_ENDPOINT_H
#define DXFG_ENDPOINT_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"
#include "dxfg_javac.h"

/** @defgroup Endpoint Endpoint
 *  @brief The endpoint (Java `DXEndpoint`): a connection to a data feed or to a publisher, its role and state, and
 *  the access to its feed and publisher.
 *
 *  The functions are in dxfg_v4_endpoint.h. The ownership rules of the handles, the strings and the lists are
 *  described in the group @ref Javac.
 *
 *  A typical life cycle of an endpoint:
 *  1. Create it with dxfg_v4_DXEndpoint_Builder_build(), dxfg_v4_DXEndpoint_create() or
 *     dxfg_v4_DXEndpoint_createWithRole(). The default endpoint of the process is returned by
 *     dxfg_v4_DXEndpoint_getInstance().
 *  2. Optionally add a state change listener (dxfg_v4_PropertyChangeListener_new(),
 *     dxfg_v4_DXEndpoint_addStateChangeListener()) and set the credentials (dxfg_v4_DXEndpoint_user(),
 *     dxfg_v4_DXEndpoint_password()).
 *  3. Connect with dxfg_v4_DXEndpoint_connect() and take the feed (dxfg_v4_DXEndpoint_getFeed()) or the publisher
 *     (dxfg_v4_DXEndpoint_getPublisher()).
 *  4. Close it with dxfg_v4_DXEndpoint_close() or dxfg_v4_DXEndpoint_closeAndAwaitTermination() and release all the
 *     handles with dxfg_v4_JavaObjectHandler_release(). Releasing a handle does not close the endpoint. An endpoint
 *     that stays open keeps its threads running: close all of them with
 *     dxfg_v4_system_close_all_and_await_termination() before graal_tear_down_isolate().
 *  @{
 */

/**
 * @brief Forward declaration of the handle of a Java DXFeed object (see dxfg_feed.h): the result of
 * dxfg_v4_DXEndpoint_getFeed().
 */
typedef struct dxfg_feed_t dxfg_feed_t;

/** @brief Forward declaration of the handle of a Java DXPublisher object (see dxfg_publisher.h): the result of
 * dxfg_v4_DXEndpoint_getPublisher(). */
typedef struct dxfg_publisher_t dxfg_publisher_t;

/** @brief Forward declaration of the list of event classes (see dxfg_events.h): the result of
 * dxfg_v4_DXEndpoint_getEventTypes(). */
typedef struct dxfg_event_clazz_list_t dxfg_event_clazz_list_t;

/**
 * @brief A handle of a Java DXEndpoint object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_DXEndpoint_Builder_build(), dxfg_v4_DXEndpoint_create(), dxfg_v4_DXEndpoint_createWithRole()
 * or get the default one with dxfg_v4_DXEndpoint_getInstance(). Releasing the handle does not close the endpoint: call
 * dxfg_v4_DXEndpoint_close() or dxfg_v4_DXEndpoint_closeAndAwaitTermination().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.html">Javadoc</a>
 */
typedef struct dxfg_endpoint_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_endpoint_t;

/**
 * @brief A handle of a Java DXEndpoint.Builder object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_DXEndpoint_newBuilder(). The endpoints that the builder has built are independent of it:
 * releasing the builder's handle does not affect them.
 *
 * The builder is the recommended way to create an endpoint: it allows to set the role, the name, the executor and the
 * properties. Every dxfg_v4_DXEndpoint_Builder_build() call creates a new endpoint.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Builder.html">Javadoc</a>
 */
typedef struct dxfg_endpoint_builder_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_endpoint_builder_t;

/**
 * @brief A handle of a Java PropertyChangeListener object that reports the state changes of an endpoint; release it
 * with dxfg_v4_JavaObjectHandler_release().
 *
 * The listener calls a dxfg_endpoint_state_change_listener_func when the state of an endpoint to which it is added
 * changes. Create it with dxfg_v4_PropertyChangeListener_new() and add it with
 * dxfg_v4_DXEndpoint_addStateChangeListener(). The last handle of the listener that is released deactivates the
 * listener: its function is not called anymore.
 *
 * <a href="https://docs.oracle.com/javase/8/docs/api/java/beans/PropertyChangeListener.html">Javadoc</a>
 */
typedef struct dxfg_endpoint_state_change_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_endpoint_state_change_listener_t;

/**
 * @brief The role of an endpoint: it is specified when the endpoint is created and cannot be changed afterwards.
 *
 * The role defines what dxfg_v4_DXEndpoint_connect() connects to and which of dxfg_v4_DXEndpoint_getFeed() and
 * dxfg_v4_DXEndpoint_getPublisher() is meaningful. The default role is #DXFG_ENDPOINT_ROLE_FEED.
 *
 * Java: `DXEndpoint.Role`.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.Role.html">Javadoc</a>
 */
typedef enum dxfg_endpoint_role_t {
    /** Connects to a remote data feed provider; optimized for real-time or delayed data. The default role. The
     * events are conflated when the event processing cannot keep up. */
    DXFG_ENDPOINT_ROLE_FEED = 0,
    /** Similar to #DXFG_ENDPOINT_ROLE_FEED, but only for the replay of historical data with the on-demand service:
     * it is not connected to the data provider until the replay is started. It cannot be connected to an
     * ordinary data feed. */
    DXFG_ENDPOINT_ROLE_ON_DEMAND_FEED,
    /** Similar to #DXFG_ENDPOINT_ROLE_FEED, but designed for bulk parsing of data from files: the events are not
     * conflated and not skipped and are processed as fast as possible. The last event requests do not work in this
     * role. */
    DXFG_ENDPOINT_ROLE_STREAM_FEED,
    /** Connects to a remote publisher hub or creates a publisher on the local host; the publisher of the endpoint
     * publishes the events to all the connected feeds. The last event requests and the time series subscription do
     * not work in this role. */
    DXFG_ENDPOINT_ROLE_PUBLISHER,
    /** Similar to #DXFG_ENDPOINT_ROLE_PUBLISHER, but designed for bulk publishing: the events are not conflated and
     * not skipped and are processed as fast as possible. */
    DXFG_ENDPOINT_ROLE_STREAM_PUBLISHER,
    /** A local hub without the network connections: the events published with the publisher of the endpoint are
     * delivered to the feed of the same endpoint only. */
    DXFG_ENDPOINT_ROLE_LOCAL_HUB,
} dxfg_endpoint_role_t;

/**
 * @brief The state of an endpoint, see dxfg_v4_DXEndpoint_getState().
 *
 * An endpoint is created #DXFG_ENDPOINT_STATE_NOT_CONNECTED, unless it connects on creation (see
 * dxfg_v4_DXEndpoint_Builder_build()). dxfg_v4_DXEndpoint_connect() makes it #DXFG_ENDPOINT_STATE_CONNECTING, the
 * established connection makes it #DXFG_ENDPOINT_STATE_CONNECTED, a lost network connection returns it to
 * #DXFG_ENDPOINT_STATE_CONNECTING. #DXFG_ENDPOINT_STATE_CLOSED is the final state.
 *
 * Java: `DXEndpoint.State`.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/api/DXEndpoint.State.html">Javadoc</a>
 */
typedef enum dxfg_endpoint_state_t {
    /** The endpoint is not connected to a remote endpoint: it is just created, or was disconnected, or a file that
     * it read is finished. */
    DXFG_ENDPOINT_STATE_NOT_CONNECTED = 0,
    /** dxfg_v4_DXEndpoint_connect() was called, but the connection is not established yet or was lost. */
    DXFG_ENDPOINT_STATE_CONNECTING,
    /** The connection to a remote endpoint is established. */
    DXFG_ENDPOINT_STATE_CONNECTED,
    /** The endpoint was closed by dxfg_v4_DXEndpoint_close(); no connection can be made anymore. */
    DXFG_ENDPOINT_STATE_CLOSED,
} dxfg_endpoint_state_t;

/**
 * @brief The function of a dxfg_endpoint_state_change_listener_t: called when the state of the endpoint changes.
 *
 * The function is called by a thread of the executor of the endpoint (the default thread pool or the executor that
 * was set with dxfg_v4_DXEndpoint_Builder_withExecutor()), not by the thread that added the listener or changed the
 * state. A change is reported from the last reported state to the current one, so the fast changes are coalesced
 * (see dxfg_v4_DXEndpoint_addStateChangeListener()). The states are passed by value, there is nothing to release.
 * Do not call dxfg_v4_DXEndpoint_closeAndAwaitTermination() of the same endpoint from the function.
 *
 * Java: `PropertyChangeListener.propertyChange(PropertyChangeEvent)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] old_state The previous state of the endpoint.
 * @param[in] new_state The new state of the endpoint.
 * @param[in] user_data The pointer that was passed to dxfg_v4_PropertyChangeListener_new(); the SDK does not use it.
 */
typedef void (*dxfg_endpoint_state_change_listener_func)(graal_isolatethread_t *thread, dxfg_endpoint_state_t old_state,
                                                         dxfg_endpoint_state_t new_state, void *user_data);

/** @} */ // end of Endpoint

#ifdef __cplusplus
}
#endif

#endif // DXFG_ENDPOINT_H
