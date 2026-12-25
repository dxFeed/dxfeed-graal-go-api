// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief The message connectors of an endpoint: their state, addresses, statistics and control (see the group
 * @ref V4_MessageConnector).
 */

#ifndef DXFG_V4_MESSAGE_CONNECTOR_H
#define DXFG_V4_MESSAGE_CONNECTOR_H

#include "dxfg_v4_common.h"
#include "dxfg_v4_endpoint.h"
#include "dxfg_v4_javac.h"

#ifdef __cplusplus
extern "C" {
#endif

/** @defgroup V4_MessageConnector Message connectors (v4)
 *  @brief The message connectors of an endpoint: their state, addresses, statistics and control.
 *
 *  An endpoint connected with dxfg_v4_DXEndpoint_connect() has one message connector per address of the address
 *  string (e.g. two for `(host1:7300)(host2:7300)`): a client socket connector for `host:port`, a server socket
 *  connector for `:port`, or another kind (a file, a non-blocking or a custom connector).
 *  dxfg_v4_DXEndpoint_getConnectors() returns the current connectors of the endpoint; each call reads them anew. A
 *  connect to another address replaces the connectors: the new list has new connectors, and a replaced one still
 *  answers, as #DXFG_V4_MESSAGE_CONNECTOR_STATE_DISCONNECTED. A connect to the same address and
 *  dxfg_v4_DXEndpoint_reconnect() keep the connectors.
 *
 *  A connector stopped by such a replace, by dxfg_v4_DXEndpoint_disconnect() or by the close of its endpoint stays
 *  readable through its handle: its state is #DXFG_V4_MESSAGE_CONNECTOR_STATE_DISCONNECTED, it is not active, it has no
 *  open connections and no current addresses, and it keeps its name, kind, address, last connection error, and the
 *  bytes and connection counts of its statistics. The counters of QD's statistics read 0 then, since QD closes them
 *  and adds them to those of the endpoint: the data records of dxfg_v4_message_connector_stats_t and the ten I/O
 *  counters of dxfg_v4_message_connector_io_stats_t.
 *
 *  Each value of a connector is current when it is read; the values are not read together as one consistent set.
 *  Reading them changes nothing: the statistics are not reset, and other readers (QD's JMX beans) see the same values.
 *
 *  A connector handle is released with dxfg_v4_JavaObjectHandler_release() and a list of them with
 *  dxfg_v4_message_connector_list_release(); dxfg_v4_JavaObjectHandler_clone() keeps a connector of a list after the
 *  list is released. The handles and the lists can be released in any order, also after the endpoint is closed.
 *
 *  The control functions (since 3.21.0) start, stop, restart and reconnect one connector through its handle and read
 *  and set its reconnect delay: dxfg_v4_MessageConnector_start(), dxfg_v4_MessageConnector_stop(),
 *  dxfg_v4_MessageConnector_stopAndWait(), dxfg_v4_MessageConnector_restart(), dxfg_v4_MessageConnector_reconnect(),
 *  dxfg_v4_MessageConnector_getReconnectDelay() and dxfg_v4_MessageConnector_setReconnectDelay(). They act on the
 *  connector only. The endpoint keeps a stopped connector in its list with its address, and the state of the endpoint
 *  follows its connectors: with all its connectors stopped it is #DXFG_ENDPOINT_STATE_NOT_CONNECTED, with one connected
 *  again #DXFG_ENDPOINT_STATE_CONNECTED. A stopped connector starts again only through its handle, with
 *  dxfg_v4_MessageConnector_start(), dxfg_v4_MessageConnector_restart() or dxfg_v4_MessageConnector_reconnect(). The
 *  functions of the endpoint leave it stopped: dxfg_v4_DXEndpoint_reconnect() reconnects the started connectors only,
 *  and dxfg_v4_DXEndpoint_connect() to the same address does nothing, even with all the connectors stopped. A
 *  connector closed by its endpoint (a connect to another address, dxfg_v4_DXEndpoint_disconnect(),
 *  dxfg_v4_DXEndpoint_close()) cannot be started again: the control functions succeed on it and change nothing but
 *  the reconnect delay. #DXFG_V4_FEATURE_MESSAGE_CONNECTOR_CONTROL reports these functions.
 *
 *  A listener (dxfg_v4_MessageConnectorListener_new(), experimental) added to an endpoint with
 *  dxfg_v4_DXEndpoint_addMessageConnectorListener() is called after the state changes of its connectors, also of the
 *  connectors that a later connect creates.
 *
 *  The last connection error of a connector (dxfg_v4_MessageConnector_getLastError(), experimental) and of an endpoint
 *  (dxfg_v4_DXEndpoint_getLastConnectionError()) tells why a connect failed or a connection dropped: the time, the
 *  address, a category (#DXFG_V4_CONNECTION_ERROR_CONNECT_FAILED and others), the exception and its message. The SDK
 *  captures the errors from the log records of QD's default logging (`java.util.logging`), whether or not a logging
 *  listener is set and at any `log.level`. With another `log.className` nothing is captured, and a level the user sets
 *  on QD's loggers `com.devexperts.qd.qtp.MessageConnector`, `com.devexperts.qd.qtp.MessageAdapterConnection` or
 *  `com.devexperts.connector.codec.ssl` themselves wins and may stop the capture.
 *
 *  #DXFG_V4_FEATURE_MESSAGE_CONNECTORS reports the functions of the group except the connection errors, which
 *  #DXFG_V4_FEATURE_CONNECTION_ERRORS reports, and the I/O statistics (dxfg_v4_MessageConnector_getIoStatistics(),
 *  since 3.18.0), which #DXFG_V4_FEATURE_MESSAGE_CONNECTOR_IO_STATISTICS reports, and the control functions (since
 *  3.21.0), which #DXFG_V4_FEATURE_MESSAGE_CONNECTOR_CONTROL reports.
 *
 *  Java: `com.devexperts.qd.qtp.MessageConnector` of `com.dxfeed.api.impl.DXEndpointImpl.getQDEndpoint()`.
 *  @{
 */

/**
 * @brief The kind of a message connector: a client socket connector (an address `host:port`).
 * @since 3.14.0
 */
#define DXFG_V4_MESSAGE_CONNECTOR_KIND_CLIENT_SOCKET ((int32_t)0)

/**
 * @brief The kind of a message connector: a server socket connector (an address `:port`).
 * @since 3.14.0
 */
#define DXFG_V4_MESSAGE_CONNECTOR_KIND_SERVER_SOCKET ((int32_t)1)

/**
 * @brief The kind of a message connector: any other connector (a file, a non-blocking or a custom connector).
 *
 * New kinds may be added; an application treats an unknown value as this one.
 * @since 3.14.0
 */
#define DXFG_V4_MESSAGE_CONNECTOR_KIND_OTHER ((int32_t)2)

/**
 * @brief The state of a message connector: started, not connected yet, or reconnecting after a failure or a drop.
 *
 * Java: `MessageConnectorState.CONNECTING`.
 * @since 3.14.0
 */
#define DXFG_V4_MESSAGE_CONNECTOR_STATE_CONNECTING ((int32_t)0)

/**
 * @brief The state of a message connector: at least one of its connections is established (a server socket connector:
 * it accepts connections).
 *
 * Java: `MessageConnectorState.CONNECTED`.
 * @since 3.14.0
 */
#define DXFG_V4_MESSAGE_CONNECTOR_STATE_CONNECTED ((int32_t)1)

/**
 * @brief The state of a message connector: stopped, e.g. replaced by a connect to another address, or its endpoint
 * disconnected or closed.
 *
 * Java: `MessageConnectorState.DISCONNECTED`.
 * @since 3.14.0
 */
#define DXFG_V4_MESSAGE_CONNECTOR_STATE_DISCONNECTED ((int32_t)2)

/**
 * @brief The handle of a message connector (dxfg_v4_DXEndpoint_getConnectors()).
 * @since 3.14.0
 */
typedef struct dxfg_v4_message_connector_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_v4_message_connector_t;

/**
 * @brief A list of message connectors (dxfg_v4_DXEndpoint_getConnectors()).
 *
 * The SDK allocates it with its array of elements and the elements: release it with
 * dxfg_v4_message_connector_list_release().
 * @since 3.14.0
 */
typedef struct dxfg_v4_message_connector_list {
    /** The number of connectors; 0 for an empty list. */
    int32_t size;
    /** The array of `size` pointers to the connector handles; NULL for an empty list. */
    dxfg_v4_message_connector_t **elements;
} dxfg_v4_message_connector_list;

/**
 * @brief The statistics of a message connector (dxfg_v4_MessageConnector_getStatistics()).
 *
 * The counters cover all the connections of the connector since it was created, the closed ones included. The layout
 * of the struct does not change: new counters will come with a new function.
 *
 * A stopped connector (replaced by a connect to another address, disconnected, or of a closed endpoint) reads 0 for
 * `read_data_records` and `written_data_records`: QD closes its statistics. The bytes and connection counts stay.
 *
 * On iOS and the iOS Simulator, `read_data_records` and `written_data_records` stay 0: the SDK of these platforms has
 * no QD monitoring (`qds-monitoring`), which keeps the statistics they come from. The other counters work there too.
 * @since 3.14.0
 */
typedef struct dxfg_v4_message_connector_stats_t {
    /** The bytes read, heartbeats included: they grow on an idle connection too. */
    int64_t read_bytes;
    /** The bytes written, heartbeats included. */
    int64_t written_bytes;
    /** The data records read: they grow only when data arrives. */
    int64_t read_data_records;
    /** The data records written. */
    int64_t written_data_records;
    /** The open connections. */
    int64_t active_connection_count;
    /** The connections closed since the connector was created. */
    int64_t closed_connection_count;
} dxfg_v4_message_connector_stats_t;

/**
 * @brief The I/O statistics of a message connector (dxfg_v4_MessageConnector_getIoStatistics()): the ten cumulative
 * I/O counters of QD's statistics and the open and closed connections.
 *
 * The counters cover all the connections of the connector since it was created, the closed ones included, and are
 * never reset: a reader takes the differences between two calls. Units: records, bytes, and microseconds for the lags
 * and the round-trip times. The layout of the struct does not change: new counters will come with a new function.
 *
 * The lags and the round-trip times are sums over the records, not samples: for each record QD adds the current value
 * of its connection. Divide a sum by the matching record count for an average per record:
 * - `read_data_lag_sum_us / read_data_records` is the average lag of the data received: the lag that the peer reported
 *   in its last heartbeat (how long the data waited in the peer and upstream of it) plus the round-trip time of the
 *   connection. It means something on the side that receives data (a feed); on a publisher it stays 0.
 * - `written_data_lag_sum_us / written_data_records` is the average time a record spent in this process: from its
 *   arrival on another connection to the end of the composing of its message. The records that the application
 *   publishes itself have no arrival time and count the composing time only, so on a publisher the value is close to 0
 *   and does not measure a delivery delay.
 * - `read_rtt_sum_us / (read_data_records + read_sub_records)` and
 *   `written_rtt_sum_us / (written_data_records + written_sub_records)` are the round-trip time of the connections,
 *   weighted by their records.
 *
 * An interval without records has no average: check that the record difference is not 0 before dividing.
 *
 * QD measures the round-trip time with its heartbeats: it is 0 until the first heartbeats have gone both ways (about a
 * second after the connect, the first heartbeat is sent after 0.5 s), so the records of the first moments add 0 to the
 * round-trip sums and to the read lag sum. The time marks are microseconds of a 30-bit clock that wraps every 2^30 us
 * (about 17.9 minutes), and each lag or round-trip time is a signed difference of two marks: a value of more than about
 * 537 s comes out wrong, and a sum may then even decrease.
 *
 * On iOS and the iOS Simulator the ten I/O counters stay 0: the SDK of these platforms has no QD monitoring
 * (`qds-monitoring`), which keeps the statistics they come from. The connection counts work there too.
 *
 * A connector stopped by a connect to another address, by dxfg_v4_DXEndpoint_disconnect() or by the close of its
 * endpoint reads 0 for the ten I/O counters: QD closes its statistics and adds them to those of the endpoint. The
 * connection counts stay. Read the statistics before such a stop to keep the last values; dxfg_v4_DXEndpoint_reconnect()
 * and the drops of the connections do not stop the connector and keep the counters.
 *
 * The bytes are those of the QTP messages as QD's statistics count them, heartbeats included; they may differ from the
 * socket bytes of dxfg_v4_message_connector_stats_t (`read_bytes`, `written_bytes`), e.g. with TLS.
 * @since 3.18.0
 */
typedef struct dxfg_v4_message_connector_io_stats_t {
    /** The data records read (`IO_DATA_READ_RECORDS`): they grow only when data arrives. */
    int64_t read_data_records;
    /** The data records written (`IO_DATA_WRITE_RECORDS`). */
    int64_t written_data_records;
    /** The subscription records read (`IO_SUB_READ_RECORDS`): those a publisher receives. */
    int64_t read_sub_records;
    /** The subscription records written (`IO_SUB_WRITE_RECORDS`): those a feed sends. */
    int64_t written_sub_records;
    /** The bytes of the QTP messages read, heartbeats included (`IO_READ_BYTES`). */
    int64_t read_bytes;
    /** The bytes of the QTP messages written, heartbeats included (`IO_WRITE_BYTES`). */
    int64_t written_bytes;
    /** The sum over the data records read of their lag, in microseconds (`IO_DATA_READ_LAGS`). */
    int64_t read_data_lag_sum_us;
    /** The sum over the data records written of their lag, in microseconds (`IO_DATA_WRITE_LAGS`). */
    int64_t written_data_lag_sum_us;
    /** The sum over the records read of the round-trip time of the connection, in microseconds (`IO_READ_RTTS`). */
    int64_t read_rtt_sum_us;
    /** The sum over the records written of the round-trip time of the connection, in microseconds (`IO_WRITE_RTTS`). */
    int64_t written_rtt_sum_us;
    /** The open connections. */
    int64_t active_connection_count;
    /** The connections closed since the connector was created. */
    int64_t closed_connection_count;
} dxfg_v4_message_connector_io_stats_t;

/**
 * @brief The handle of a listener of the state changes of the message connectors of an endpoint
 * (dxfg_v4_MessageConnectorListener_new()).
 * @experimental
 * @since 3.14.0
 */
typedef struct dxfg_v4_message_connector_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_v4_message_connector_listener_t;

/**
 * @brief The function of a listener of the state changes of the message connectors of an endpoint
 * (dxfg_v4_MessageConnectorListener_new()).
 *
 * It is called after the state of a connector of an endpoint to which the listener is added has changed: it connected,
 * lost its connection, started to reconnect, or was replaced or closed. The function reads the current values of the
 * connector (dxfg_v4_MessageConnector_getState() and the other getters); fast changes of one connector may come as one
 * call. It is called on one thread of the SDK for all the listeners of the isolate (named
 * `dxfg-MessageConnectorListener`), never on a QD thread and never within the call that changes the state (e.g.
 * dxfg_v4_DXEndpoint_connect()), one call at a time. The function may call any function of the SDK on that thread,
 * including dxfg_v4_DXEndpoint_connect() of its endpoint, the getters of the connector and the release of its own
 * listener; it should return quickly, since the next call waits for it. When the change is a connection error, the
 * error is recorded before the call: dxfg_v4_MessageConnector_getLastError() returns it in the call already.
 *
 * A call reads the state the connector has at the call, not the one that caused it: the first call for a connector
 * that a connect creates may read #DXFG_V4_MESSAGE_CONNECTOR_STATE_DISCONNECTED, before a later call reads
 * #DXFG_V4_MESSAGE_CONNECTOR_STATE_CONNECTING.
 *
 * @param[in] thread The current GraalVM Isolate's thread (the thread of the SDK that calls the function).
 * @param[in] connector The connector whose state changed. The handle is valid during the call only and is released by
 * the SDK; dxfg_v4_JavaObjectHandler_clone() keeps the connector after the call.
 * @param[in] user_data The user data given to dxfg_v4_MessageConnectorListener_new().
 * @experimental
 * @since 3.14.0
 */
typedef void (*dxfg_v4_message_connector_listener_func)(graal_isolatethread_t *thread,
                                                        dxfg_v4_message_connector_t *connector, void *user_data);

/**
 * @brief Returns the current message connectors of an endpoint.
 *
 * Each call reads the connectors anew, so the connectors replaced by a connect to another address are never returned.
 * The list is empty for an endpoint that is not connected (also after dxfg_v4_DXEndpoint_disconnect()), that has the
 * role `LOCAL_HUB`, or that is closed.
 *
 * Java: `QDEndpoint.getConnectors()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] endpoint The endpoint; must not be NULL.
 * @param[out] connectors The pointer to the variable that receives the list (release it with
 * dxfg_v4_message_connector_list_release()); must not be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_DXEndpoint_getConnectors(graal_isolatethread_t *thread, dxfg_v4_endpoint_t *endpoint,
                                         DXFG_OUT dxfg_v4_message_connector_list **connectors);

/**
 * @brief Releases a list of message connectors: every connector handle of the list, its array of elements and the
 * list itself.
 *
 * The connectors cloned from the list with dxfg_v4_JavaObjectHandler_clone() stay valid.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connectors The list (dxfg_v4_DXEndpoint_getConnectors()); NULL is a no-op.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_message_connector_list_release(graal_isolatethread_t *thread,
                                               dxfg_v4_message_connector_list *connectors);

/**
 * @brief Returns the name of a message connector, as in QD's log and JMX (e.g. `ClientSocket-Distributor`).
 *
 * The connectors of different endpoints may have the same name.
 *
 * Java: `MessageConnector.getName()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] name The pointer to the variable that receives the name (release it with dxfg_v4_String_release());
 * must not be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getName(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                         DXFG_OUT const char **name);

/**
 * @brief Returns the kind of a message connector.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] kind The pointer to the variable that receives the kind: #DXFG_V4_MESSAGE_CONNECTOR_KIND_CLIENT_SOCKET,
 * #DXFG_V4_MESSAGE_CONNECTOR_KIND_SERVER_SOCKET or #DXFG_V4_MESSAGE_CONNECTOR_KIND_OTHER; must not be NULL. It is
 * written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getKind(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                         DXFG_OUT int32_t *kind);

/**
 * @brief Returns the address a message connector was configured with (e.g. `127.0.0.1:7300`), the credentials masked
 * as in the texts of an exception (see dxfg_exception_t). Before 3.21.0 only the user and the password were masked, as
 * in QD's log.
 *
 * A server socket connector of the address `:7400` returns `*:7400`.
 *
 * Java: `MessageConnector.getAddress()`, `LogUtil.hideCredentials(Object)` and the masking of the SDK.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] address The pointer to the variable that receives the address (release it with
 * dxfg_v4_String_release()); must not be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getAddress(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                            DXFG_OUT const char **address);

/**
 * @brief Returns the `host:port` addresses a client socket connector is connected to now, one per connected
 * connection (a striped connector has several).
 *
 * The list is empty when the connector is not connected, and always empty for the other kinds of connectors.
 *
 * Java: `ClientSocketConnector.getCurrentAddresses()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] addresses The pointer to the variable that receives the list of the addresses (release it with
 * dxfg_v4_string_list_release()); must not be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getCurrentAddresses(graal_isolatethread_t *thread,
                                                     dxfg_v4_message_connector_t *connector,
                                                     DXFG_OUT dxfg_v4_string_list **addresses);

/**
 * @brief Returns the state of a message connector.
 *
 * Java: `MessageConnector.getState()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] state The pointer to the variable that receives the state:
 * #DXFG_V4_MESSAGE_CONNECTOR_STATE_CONNECTING, #DXFG_V4_MESSAGE_CONNECTOR_STATE_CONNECTED or
 * #DXFG_V4_MESSAGE_CONNECTOR_STATE_DISCONNECTED; must not be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getState(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                          DXFG_OUT int32_t *state);

/**
 * @brief Checks whether a message connector is started (it connects or reconnects), as opposed to stopped.
 *
 * Java: `MessageConnector.isActive()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] active The pointer to the variable that receives 1 if the connector is started, 0 otherwise; must not
 * be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_isActive(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                          DXFG_OUT int32_t *active);

/**
 * @brief Starts a stopped message connector: it connects (a client) or listens (a server) again, with the address
 * and the settings it had.
 *
 * A started connector does not change. A connector that its endpoint closed (see the group @ref V4_MessageConnector)
 * stays stopped, and the call succeeds.
 *
 * Java: `MessageConnector.start()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.21.0
 */
int32_t dxfg_v4_MessageConnector_start(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector);

/**
 * @brief Stops a message connector: it closes its connections (a server also stops listening) and does not reconnect
 * until it is started again. The call does not wait for the threads of the connector to end; to wait for them, call
 * dxfg_v4_MessageConnector_stopAndWait() instead of this function, not after it.
 *
 * The endpoint keeps the stopped connector in its list; dxfg_v4_DXEndpoint_reconnect() and a
 * dxfg_v4_DXEndpoint_connect() to the same address leave it stopped. A stopped connector does not change.
 *
 * Java: `MessageConnector.stop()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.21.0
 */
int32_t dxfg_v4_MessageConnector_stop(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector);

/**
 * @brief Stops a message connector as dxfg_v4_MessageConnector_stop() does and waits until the threads of the
 * connector that read and write its connections end.
 *
 * It waits only when the call itself stops a started connector. On a connector that is stopped already (by
 * dxfg_v4_MessageConnector_stop(), by a call on another thread or by its endpoint) it returns at once, while the
 * threads of the connector may still be ending.
 *
 * It may be called from the function of a connector listener (dxfg_v4_message_connector_listener_func): it returns
 * there too, but the later listener calls of the isolate and dxfg_v4_system_shutdown() wait until it returns. It must
 * not be called from a function that runs on a thread of the connector or that such a thread waits for, e.g. the
 * function of a login handler (dxfg_v4_login_handler_func): the call would never return.
 *
 * If the waiting thread is interrupted (a Java interrupt), the call fails with `java.lang.InterruptedException`; the
 * connector is stopped then, and the thread keeps its interrupt status.
 *
 * Java: `MessageConnector.stopAndWait()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.21.0
 */
int32_t dxfg_v4_MessageConnector_stopAndWait(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector);

/**
 * @brief Restarts a message connector: stops it and starts it again, so its connections are closed and opened anew. A
 * stopped connector is started.
 *
 * Java: `MessageConnector.restart()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.21.0
 */
int32_t dxfg_v4_MessageConnector_restart(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector);

/**
 * @brief Reconnects a message connector: closes its connections and connects again. A stopped connector is started.
 *
 * Unlike dxfg_v4_DXEndpoint_reconnect(), which reconnects the started connectors of the endpoint only, it acts on the
 * one connector, also a stopped one.
 *
 * Java: `MessageConnector.reconnect()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.21.0
 */
int32_t dxfg_v4_MessageConnector_reconnect(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector);

/**
 * @brief Returns the reconnect delay of a message connector: the minimum time, in milliseconds, between the starts of
 * two connects, after a failed connect or a dropped connection.
 *
 * QD waits for the rest of the delay, extended randomly up to twice, so that clients do not reconnect all at once. A
 * connection that lasted longer than the delay is connected again without a pause.
 *
 * Java: `MessageConnector.getReconnectDelay()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] delay The pointer to the variable that receives the delay in milliseconds; must not be NULL. It is
 * written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.21.0
 */
int32_t dxfg_v4_MessageConnector_getReconnectDelay(graal_isolatethread_t *thread,
                                                   dxfg_v4_message_connector_t *connector, DXFG_OUT int64_t *delay);

/**
 * @brief Sets the reconnect delay of a message connector (see dxfg_v4_MessageConnector_getReconnectDelay()).
 *
 * A new delay restarts a started connector, as QD does on a change of its settings, so its connections are closed and
 * opened anew; the same delay changes nothing. A negative delay fails with `java.lang.IllegalArgumentException` and
 * changes nothing.
 *
 * Java: `MessageConnector.setReconnectDelay(long)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[in] delay The delay in milliseconds; must not be negative.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.21.0
 */
int32_t dxfg_v4_MessageConnector_setReconnectDelay(graal_isolatethread_t *thread,
                                                   dxfg_v4_message_connector_t *connector, int64_t delay);

/**
 * @brief Returns the number of the open connections of a message connector: those of a client socket connector
 * (more than one for a striped connector) or those that a server socket connector accepted.
 *
 * Java: `MessageConnector.getConnectionCount()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] count The pointer to the variable that receives the number; must not be NULL. It is written on success
 * only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getConnectionCount(graal_isolatethread_t *thread,
                                                    dxfg_v4_message_connector_t *connector, DXFG_OUT int32_t *count);

/**
 * @brief Returns the number of the connections of a message connector closed since it was created: it grows on each
 * drop and on each reconnect.
 *
 * Java: `MessageConnector.getClosedConnectionCount()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] count The pointer to the variable that receives the number; must not be NULL. It is written on success
 * only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getClosedConnectionCount(graal_isolatethread_t *thread,
                                                          dxfg_v4_message_connector_t *connector,
                                                          DXFG_OUT int64_t *count);

/**
 * @brief Reads the statistics of a message connector: the bytes and data records read and written, the open and the
 * closed connections.
 *
 * Nothing is reset: other readers of QD's statistics see the same values. Data arrives when `read_data_records` grows
 * between two calls; `read_bytes` grows on heartbeats too. On iOS and the iOS Simulator the data record counters stay
 * 0 (see dxfg_v4_message_connector_stats_t).
 *
 * The open connections of the statistics count a new connection a moment after
 * dxfg_v4_MessageConnector_getConnectionCount() does, so right after a connect the two may differ.
 *
 * Java: `MessageConnector.retrieveCompleteEndpointStats()`, and `QDStats.getValue(SValue)` of
 * `MessageConnector.getStats()` with `IO_DATA_READ_RECORDS` and `IO_DATA_WRITE_RECORDS`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] stats The pointer to the structure that receives the statistics; must not be NULL. It is written on
 * success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.14.0
 */
int32_t dxfg_v4_MessageConnector_getStatistics(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                               DXFG_OUT dxfg_v4_message_connector_stats_t *stats);

/**
 * @brief Reads the I/O statistics of a message connector: the data and subscription records, the bytes, the lags and
 * the round-trip times read and written, the open and the closed connections.
 *
 * The counters are cumulative since the connector was created; dxfg_v4_message_connector_io_stats_t describes their
 * units and how to read the sums. Nothing is reset: other readers of QD's statistics see the same values. The values
 * are read one by one, not as one consistent set. On iOS and the iOS Simulator, and for a stopped connector, the I/O
 * counters are 0.
 *
 * A wrapper that loads the library at run time checks #DXFG_V4_FEATURE_MESSAGE_CONNECTOR_IO_STATISTICS with
 * dxfg_v4_system_is_feature_supported() first. dxfg_v4_MessageConnector_getStatistics() and its struct stay as they
 * are.
 *
 * Java: `QDStats.getValue(SValue)` of `MessageConnector.getStats()` with the ten `QDStats.SValue.IO_*` values, and
 * `MessageConnector.retrieveCompleteEndpointStats()` for the connections.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] stats The pointer to the structure that receives the statistics; must not be NULL. It is written on
 * success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.18.0
 */
int32_t dxfg_v4_MessageConnector_getIoStatistics(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                                 DXFG_OUT dxfg_v4_message_connector_io_stats_t *stats);

/**
 * @brief Creates a new listener of the state changes of the message connectors of an endpoint.
 *
 * The listener does nothing until it is added to an endpoint with dxfg_v4_DXEndpoint_addMessageConnectorListener().
 * The function is called as described at dxfg_v4_message_connector_listener_func.
 *
 * Releasing the last handle of the listener with dxfg_v4_JavaObjectHandler_release() (or
 * dxfg_v4_NativeListener_deactivate(), or dxfg_v4_NativeListener_deactivateAll()) stops the calls of the function:
 * after the release returns the function is not running (except on the releasing thread itself, when the function
 * releases its own listener) and is not called anymore, so the user data can be freed. A released listener that is
 * still added removes itself from the endpoint at the next state change of a connector.
 *
 * Java: `com.devexperts.qd.qtp.MessageConnectorListener.stateChanged(MessageConnector)`, called on a thread of the SDK.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] user_func The function to call after the state changes; must not be NULL.
 * @param[in] user_data The user data to pass to the function; the SDK does not use it. It must stay valid until the
 * listener is deactivated.
 * @param[out] listener The pointer to the variable that receives the listener (release its handle with
 * dxfg_v4_JavaObjectHandler_release()); must not be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @experimental
 * @since 3.14.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_MessageConnectorListener_new(graal_isolatethread_t *thread,
                                             dxfg_v4_message_connector_listener_func user_func, void *user_data,
                                             DXFG_OUT dxfg_v4_message_connector_listener_t **listener);

/**
 * @brief Adds a listener of the state changes of the message connectors to an endpoint.
 *
 * The listener gets the changes of the current connectors of the endpoint and of the connectors that a later
 * dxfg_v4_DXEndpoint_connect() creates; it does not get the current states at the add, so read them with
 * dxfg_v4_DXEndpoint_getConnectors() after it. Adding a listener that is added already changes nothing. One listener
 * may be added to several endpoints. Adding a listener to a closed endpoint succeeds, and the listener is never called
 * for it.
 *
 * Java: `QDEndpoint.addMessageConnectionListener(MessageConnectorListener)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] endpoint The endpoint; must not be NULL.
 * @param[in] listener The listener; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @experimental
 * @since 3.14.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_DXEndpoint_addMessageConnectorListener(graal_isolatethread_t *thread, dxfg_v4_endpoint_t *endpoint,
                                                       dxfg_v4_message_connector_listener_t *listener);

/**
 * @brief Removes a listener of the state changes of the message connectors from an endpoint.
 *
 * Removing a listener that is not added is no error. The function does not wait: a call of the listener that is already
 * running finishes, and a state change whose delivery to the listeners of the endpoint is in progress may still reach
 * it after the function returns. To wait until no call runs and none comes, release the listener.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] endpoint The endpoint; must not be NULL.
 * @param[in] listener The listener; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @experimental
 * @since 3.14.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_DXEndpoint_removeMessageConnectorListener(graal_isolatethread_t *thread, dxfg_v4_endpoint_t *endpoint,
                                                          dxfg_v4_message_connector_listener_t *listener);


/**
 * @brief The category of a connection error: none of the others (e.g. an error of the protocol or of the
 * authentication).
 *
 * New categories may come in later versions: treat an unknown value as this one.
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_OTHER ((int32_t)0)

/**
 * @brief The category of a connection error: the host name of the address is not resolved (Java:
 * `java.net.UnknownHostException`).
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_DNS ((int32_t)1)

/**
 * @brief The category of a connection error: the connect failed, refused or timed out; QD reports both with one
 * exception type (Java: `java.net.ConnectException`, `NoRouteToHostException`, `PortUnreachableException`).
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_CONNECT_FAILED ((int32_t)2)

/**
 * @brief The category of a connection error: a read of an established connection timed out (Java:
 * `java.net.SocketTimeoutException`).
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_READ_TIMEOUT ((int32_t)3)

/**
 * @brief The category of a connection error: the remote side sent no data and no heartbeat within the heartbeat
 * timeout (the address option `[heartbeatTimeout=...]`), so QD closed the connection; the error has no exception.
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_HEARTBEAT_TIMEOUT ((int32_t)4)

/**
 * @brief The category of a connection error: the remote side closed the connection (Java: `java.io.EOFException`).
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_CLOSED_BY_REMOTE ((int32_t)5)

/**
 * @brief The category of a connection error: the TLS handshake or a TLS record failed, e.g. a `tls+` address of a
 * port without TLS or a certificate that is not trusted (Java: `javax.net.ssl.SSLException`).
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_TLS ((int32_t)6)

/**
 * @brief The category of a connection error: another I/O error, e.g. a connection reset (Java:
 * `java.io.IOException`).
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_CONNECTION_ERROR_IO ((int32_t)7)

/**
 * @brief A connection error of a message connector (dxfg_v4_MessageConnector_getLastError(),
 * dxfg_v4_DXEndpoint_getLastConnectionError()).
 *
 * A copy: it does not change when the connector records a newer error. The SDK allocates it with its strings: release
 * it with dxfg_v4_ConnectionError_release().
 * @experimental
 * @since 3.14.0
 */
typedef struct dxfg_v4_connection_error_t {
    /** The time of the error, in milliseconds since the epoch (UTC). */
    int64_t time;
    /**
     * The address the connector was configured with (UTF-8), credentials masked: for a multi-host address the whole
     * list, not the host that failed.
     */
    const char *address;
    /** The category: one of the `DXFG_V4_CONNECTION_ERROR_*` values; treat an unknown value as other. */
    int32_t category;
    /** 1 if an established connection was dropped, 0 if a connect attempt failed. */
    int32_t dropped;
    /** The class name of the Java exception (UTF-8), e.g. `java.net.ConnectException`; NULL when there is none. */
    const char *exception_class_name;
    /**
     * The message of the exception, or of QD's log record when there is no exception (UTF-8), credentials masked, at
     * most 256 characters; NULL when there is none.
     */
    const char *message;
    /** The number of errors of the connector up to this one, since the SDK started to watch it. */
    int64_t count;
} dxfg_v4_connection_error_t;

/**
 * @brief Returns the last connection error of a message connector: the newest failed connect or dropped connection.
 *
 * A successful connection clears nothing: the time tells how old the error is. Neither does a replace of the
 * connector, a disconnect or the close of its endpoint: the connector keeps its last error. The SDK watches the
 * connectors of the endpoints it creates from their creation; a connector of another endpoint has no errors.
 *
 * Java: no counterpart; the SDK captures the errors from QD's log records.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] connector The connector; must not be NULL.
 * @param[out] error The pointer to the variable that receives the error (release it with
 * dxfg_v4_ConnectionError_release()), or NULL when the connector has had no error; must not be NULL. It is written on
 * success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @experimental
 * @since 3.14.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_MessageConnector_getLastError(graal_isolatethread_t *thread, dxfg_v4_message_connector_t *connector,
                                              DXFG_OUT dxfg_v4_connection_error_t **error);

/**
 * @brief Returns the last connection error of an endpoint: the newest error of all its connectors.
 *
 * The error stays after a connect to another address replaced the connector that recorded it, and after the endpoint
 * is closed; a successful connection clears nothing.
 *
 * Read the error in the connector listener (dxfg_v4_DXEndpoint_addMessageConnectorListener()), which is called after
 * the error is recorded. The state change listener of the endpoint (dxfg_v4_DXEndpoint_addStateChangeListener()) gives
 * no such order: QD computes the endpoint state on another thread, so the listener may be called before the error of
 * that change is recorded; compare the time or the count of the error with those seen before. Failed connect attempts
 * do not change the endpoint state at all: the endpoint stays connecting between them.
 *
 * Java: no counterpart; the SDK captures the errors from QD's log records.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] endpoint The endpoint; must not be NULL.
 * @param[out] error The pointer to the variable that receives the error (release it with
 * dxfg_v4_ConnectionError_release()), or NULL when the endpoint has had no error; must not be NULL. It is written on
 * success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @experimental
 * @since 3.14.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_DXEndpoint_getLastConnectionError(graal_isolatethread_t *thread, dxfg_v4_endpoint_t *endpoint,
                                                  DXFG_OUT dxfg_v4_connection_error_t **error);

/**
 * @brief Releases a connection error and its strings.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] error The error (dxfg_v4_MessageConnector_getLastError(), dxfg_v4_DXEndpoint_getLastConnectionError());
 * NULL is a no-op.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @experimental
 * @since 3.14.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_ConnectionError_release(graal_isolatethread_t *thread, dxfg_v4_connection_error_t *error);

/** @} */

#ifdef __cplusplus
}
#endif

#endif // DXFG_V4_MESSAGE_CONNECTOR_H
