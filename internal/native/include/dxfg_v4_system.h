// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief The v4 functions of the system properties, the shutdown and the version (see the group @ref V4_System).
 */

#ifndef DXFG_V4_SYSTEM_H
#define DXFG_V4_SYSTEM_H

#include "dxfg_common.h"
#include "dxfg_v4_common.h"

#ifdef __cplusplus
extern "C" {
#endif

/** @defgroup V4_System System (v4)
 *  @brief The Java system properties of the isolate, the shutdown of what the SDK created in it, and the version, the
 *  features and the statistics of the library. Every function returns #DXFG_EXECUTE_SUCCESSFULLY or
 *  #DXFG_EXECUTE_FAIL and writes its result to a #DXFG_OUT parameter, see @ref V4_Conventions.
 *  @{
 */

/**
 * @brief Sets the Java system property indicated by the specified key.
 *
 * The property is a property of the Java system of the isolate (`System.setProperty`): the QD library and the SDK
 * read their settings from it, e.g. the properties of the endpoints (`dxfeed.address`, `dxfeed.threadPoolSize`, ...)
 * and of the logging (`log.className`, `log.level`, see the group @ref Logging). The properties that configure
 * endpoints must be set before the first endpoint is created. For example:
 * - `com.dxfeed.sdk.TimeSyncTracker.enable` = `true` enables the QD `TimeSyncTracker`, which sends UDP multicast
 *   packets (239.192.51.45:5145 by default, see `com.devexperts.qd.tools.TimeSyncTracker.addr` and `.port`)
 *   to compare the clocks of the hosts. The SDK disables it by default.
 *
 * Java: `System.setProperty(String, String)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] key The name of the property, a NUL-terminated UTF-8 string; the SDK copies it. It must not be NULL or
 * empty.
 * @param[in] value The value of the property, a NUL-terminated UTF-8 string; the SDK copies it. It must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 */
int32_t dxfg_v4_system_set_property(graal_isolatethread_t *thread, const char *key, const char *value);

/**
 * @brief Gets the Java system property indicated by the specified key.
 *
 * Java: `System.getProperty(String)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] key The name of the property, a NUL-terminated UTF-8 string. It must not be NULL or empty.
 * @param[out] value The pointer to the variable that receives the value of the property as a NUL-terminated UTF-8
 * string allocated by the SDK (release it with dxfg_v4_system_release_property()), or NULL if the property is not set;
 * must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 */
int32_t dxfg_v4_system_get_property(graal_isolatethread_t *thread, const char *key, DXFG_OUT const char **value);

/**
 * @brief Releases a property value that dxfg_v4_system_get_property() returned.
 *
 * The string is freed: do not use it after that. Passing NULL does nothing.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] value The value returned by dxfg_v4_system_get_property().
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 */
int32_t dxfg_v4_system_release_property(graal_isolatethread_t *thread, const char *value);

/**
 * @brief Closes all the endpoints and instrument profile connections created through the SDK in this isolate
 * and waits for the termination of the endpoints.
 *
 * It includes the default endpoints of dxfg_v4_DXEndpoint_getInstance(), dxfg_v4_DXFeed_getInstance(),
 * dxfg_v4_DXPublisher_getInstance() and dxfg_v4_OnDemandService_getInstance(). The handles of the objects stay valid
 * and must be released as usual. Since 3.21.0 the function first cancels the history requests
 * (dxfg_v4_HistoryEndpoint_getTimeSeriesPromise()) and the reads of instrument profiles
 * (dxfg_v4_InstrumentProfileReader_readFromFilePromise() and its variants) in flight, which closes their connections,
 * and stops the threads of the default pools of these requests; a later request starts its pool again.
 *
 * Call it before graal_tear_down_isolate() (or before the process exits): the threads of an open endpoint
 * ("DXEndpoint-DXExecutorThread-N", etc.) do not stop on `Thread.interrupt()`, so graal_tear_down_isolate()
 * waits for them forever while any endpoint is open. The function does not stop the calls of the native listeners:
 * dxfg_v4_system_shutdown() stops them first and then calls this function. To find the threads that block
 * the tear-down, pass the `-XX:TearDownWarningSeconds=<seconds>` option in `graal_create_isolate_params_t.argv`.
 *
 * The function blocks the calling thread until the endpoints are terminated: do not call it from a listener of an
 * endpoint, it would wait for the notification that is calling it. The endpoints and connections created after the
 * call are not closed by it. The function is a function of the SDK: there is no QD method that it calls. For an
 * endpoint with the executor of dxfg_v4_ExecutorBaseOnConcurrentLinkedQueue_new(), it runs the tasks of that executor
 * on the calling thread while it waits, as dxfg_v4_DXEndpoint_closeAndAwaitTermination() does.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error (also if
 * the waiting thread is interrupted). Use dxfg_v4_get_and_clear_thread_exception() to determine if an exception was
 * thrown.
 */
int32_t dxfg_v4_system_close_all_and_await_termination(graal_isolatethread_t *thread);

/**
 * @brief Stops the calls of all the native listeners of this isolate, then closes all the endpoints and instrument
 * profile connections and waits for the termination of the endpoints.
 *
 * The function calls dxfg_v4_NativeListener_deactivateAll(), which also closes the event queues, and then
 * dxfg_v4_system_close_all_and_await_termination(), so that no listener is called and no poll waits while the
 * endpoints are closed. Both steps wait without a limit; like them, the function is irreversible: the listeners
 * created afterwards are never called, the event queues created afterwards are closed from the start, the endpoints
 * created afterwards are not closed by it.
 *
 * A second call is allowed: the listeners stay deactivated, and the call closes the event queues, the endpoints and
 * the instrument profile connections created since the previous one and waits for those endpoints; with nothing to
 * close, it returns #DXFG_EXECUTE_SUCCESSFULLY at once.
 *
 * Only the listeners of the `dxfg_v4_*Listener_new` functions and dxfg_v4_PromiseHandler_new() are stopped, including
 * the stoppable promise handlers, finalizers and filters of dxfg_v4_PromiseHandler_new(), dxfg_v4_FinalizeListener_new(),
 * dxfg_v4_DayFilterListener_new() and dxfg_v4_SessionFilterListener_new(). These callbacks are not listeners and are
 * still called after the function returns: the handlers of dxfg_v4_Promise_whenDone() and
 * dxfg_v4_Promise_whenDoneAsync() when a promise completes, the functions of dxfg_v4_Object_finalize() when an object
 * is collected, and the filters of dxfg_v4_DayFilter_new(), dxfg_v4_DayFilter_newWithUserData(),
 * dxfg_v4_SessionFilter_new() and dxfg_v4_SessionFilter_newWithUserData() when a search uses them. Keep their user
 * data until they cannot be called anymore: a promise handler or a finalizer until it has run (it runs once) or the
 * isolate is torn down, a filter until its last handle is released.
 *
 * The function acts on the isolate of `thread` only. Another isolate of the process keeps its listeners and endpoints,
 * and a new isolate created afterwards works from the start, also after graal_tear_down_isolate() of this one. The
 * `oracle-g1` build variant allows one isolate per process, so there the process cannot create another one: after the
 * shutdown its isolate serves only the calls that need no listener and no event queue, until the process exits.
 *
 * The function waits for the listeners' calls in progress and for the endpoints without a limit. To bound the wait, a
 * wrapper calls it on a thread of its own, attached to the isolate, and waits for that thread with a timeout. When the
 * timeout expires, the function is still running, so the wrapper must not free the user data of the listeners (a call
 * may still be in progress), call graal_tear_down_isolate() (it waits for that thread to detach) or
 * graal_detach_all_threads_and_tear_down_isolate() (that thread is in an SDK function). It may keep waiting, or report
 * the hang and end the process with the isolate as it is: the threads of the isolate end with the process.
 *
 * Recommended shutdown sequence:
 * 1. dxfg_v4_system_shutdown(). After it returns, no listener's function is called and none of its calls is in
 *    progress, so the user data of the listeners can be freed (not that of the promise handlers, the finalizers and
 *    the filters, see above); every poll of an event queue returns #DXFG_EVENT_QUEUE_CLOSED, so the polling threads
 *    can leave the SDK.
 * 2. Release the remaining handles (dxfg_v4_JavaObjectHandler_release()), the listeners among them.
 * 3. graal_tear_down_isolate(), if the isolate is torn down at all; the process may also just exit.
 *
 * Call it in a normal context of the application: not while holding the locks that the listeners' functions may take
 * (it may deadlock), not from a listener of an endpoint (it would wait for the notification that is calling it), and
 * not from an exit handler of a DLL (`DLL_PROCESS_DETACH`, a destructor of a static object of a DLL): there the
 * loader lock is held, and a listener's call that waits for it never finishes.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error (also if
 * the waiting thread is interrupted while waiting for the endpoints). Use dxfg_v4_get_and_clear_thread_exception() to
 * determine if an exception was thrown.
 */
int32_t dxfg_v4_system_shutdown(graal_isolatethread_t *thread);

/**
 * @brief The advanced revision of these headers: the revision of the experimental functions that a wrapper is built
 * for.
 *
 * The revision is incremented when an experimental function changes incompatibly (see @ref V4_Conventions). A wrapper
 * compares it with dxfg_v4_system_get_advanced_revision() at start-up: it binds the stable functions always, and the
 * experimental ones only when the revisions are equal.
 * @since 3.13.0
 */
#define DXFG_V4_ADVANCED_REVISION ((int32_t)2)

/**
 * @brief The name of the feature "event queue" (dxfg_v4_event_queue.h: dxfg_v4_EventQueue_new(),
 * dxfg_v4_EventQueue_poll()) for dxfg_v4_system_is_feature_supported().
 * @since 3.13.0
 */
#define DXFG_V4_FEATURE_EVENT_QUEUE "event_queue"

/**
 * @brief The name of the feature "shared event queue" (dxfg_v4_EventQueue_create(), dxfg_v4_EventQueue_attach(),
 * dxfg_v4_EventQueue_pollTagged(), dxfg_v4_EventQueue_getExecutor()) for dxfg_v4_system_is_feature_supported().
 * @since 3.13.0
 */
#define DXFG_V4_FEATURE_SHARED_EVENT_QUEUE "shared_event_queue"

/**
 * @brief The name of the feature "event queue ready signal" (dxfg_v4_EventQueue_setReadySignal()) for
 * dxfg_v4_system_is_feature_supported().
 * @experimental
 * @since 3.13.0
 */
#define DXFG_V4_FEATURE_EVENT_QUEUE_READY_SIGNAL "event_queue_ready_signal"

/**
 * @brief The name of the feature "feed filter" (dxfg_v4_feed_filter.h: dxfg_v4_DXFeedFilter_newBuilder(),
 * dxfg_v4_DXFeedFilter_Builder_build(), dxfg_v4_DXFeedFilterTracker_addListener() and the other functions of the group
 * @ref V4_FeedFilter) for dxfg_v4_system_is_feature_supported().
 * @experimental
 * @since 3.13.0
 */
#define DXFG_V4_FEATURE_FEED_FILTER "feed_filter"

/**
 * @brief The name of the feature "time series model event peek"
 * (dxfg_v4_TimeSeriesTxModel_Builder_withEventPeekFunction()) for dxfg_v4_system_is_feature_supported().
 * @experimental
 * @since 3.13.0
 */
#define DXFG_V4_FEATURE_TIME_SERIES_TX_MODEL_EVENT_PEEK "time_series_tx_model_event_peek"

/**
 * @brief The name of the feature "message connectors" (dxfg_v4_message_connector.h: dxfg_v4_DXEndpoint_getConnectors(),
 * dxfg_v4_MessageConnector_getState(), dxfg_v4_MessageConnector_getStatistics() and the other functions of the group
 * @ref V4_MessageConnector) for dxfg_v4_system_is_feature_supported().
 *
 * The getters are stable; the listener functions (dxfg_v4_MessageConnectorListener_new(),
 * dxfg_v4_DXEndpoint_addMessageConnectorListener(), dxfg_v4_DXEndpoint_removeMessageConnectorListener()) are
 * experimental.
 * @since 3.14.0
 */
#define DXFG_V4_FEATURE_MESSAGE_CONNECTORS "message_connectors"

/**
 * @brief The name of the feature "connection errors" (dxfg_v4_message_connector.h:
 * dxfg_v4_MessageConnector_getLastError(), dxfg_v4_DXEndpoint_getLastConnectionError(),
 * dxfg_v4_ConnectionError_release()) for dxfg_v4_system_is_feature_supported().
 * @experimental
 * @since 3.14.0
 */
#define DXFG_V4_FEATURE_CONNECTION_ERRORS "connection_errors"

/**
 * @brief The name of the feature "runtime statistics" (dxfg_v4_system_get_runtime_statistics(),
 * dxfg_v4_runtime_stats_t) for dxfg_v4_system_is_feature_supported().
 * @since 3.17.0
 */
#define DXFG_V4_FEATURE_RUNTIME_STATISTICS "runtime_statistics"

/**
 * @brief The name of the feature "message connector I/O statistics" (dxfg_v4_message_connector.h:
 * dxfg_v4_MessageConnector_getIoStatistics(), dxfg_v4_message_connector_io_stats_t) for
 * dxfg_v4_system_is_feature_supported().
 * @since 3.18.0
 */
#define DXFG_V4_FEATURE_MESSAGE_CONNECTOR_IO_STATISTICS "message_connector_io_statistics"

/**
 * @brief The name of the feature "build info" (dxfg_v4_system_get_build_info()) for
 * dxfg_v4_system_is_feature_supported().
 * @since 3.19.0
 */
#define DXFG_V4_FEATURE_BUILD_INFO "build_info"

/**
 * @brief The name of the feature "tape writer" (dxfg_v4_qtp_writer.h: dxfg_v4_qtp_writer_open(),
 * dxfg_v4_qtp_writer_write_batch() and the other functions of the group @ref V4_Qtp) for
 * dxfg_v4_system_is_feature_supported().
 *
 * The writer needs no isolate: dxfg_v4_qtp_is_available() gives the same answer without one. Every build of the
 * library has the writer, the iOS ones included.
 * @experimental
 * @since 3.20.0
 */
#define DXFG_V4_FEATURE_TAPE_WRITER "tape_writer"

/**
 * @brief The name of the feature "message connector control" (dxfg_v4_message_connector.h:
 * dxfg_v4_MessageConnector_start(), dxfg_v4_MessageConnector_stop(), dxfg_v4_MessageConnector_stopAndWait(),
 * dxfg_v4_MessageConnector_restart(), dxfg_v4_MessageConnector_reconnect(),
 * dxfg_v4_MessageConnector_getReconnectDelay(), dxfg_v4_MessageConnector_setReconnectDelay()) for
 * dxfg_v4_system_is_feature_supported().
 * @since 3.21.0
 */
#define DXFG_V4_FEATURE_MESSAGE_CONNECTOR_CONTROL "message_connector_control"

/**
 * @brief The name of the feature "ORCS request timeouts" (dxfg_v4_orcs.h:
 * dxfg_v4_PriceLevelService_setRequestSendingTimeout(), dxfg_v4_PriceLevelService_setRequestRunningTimeout()) for
 * dxfg_v4_system_is_feature_supported().
 *
 * With it dxfg_v4_PriceLevelService_close() also cancels the requests in progress.
 * @since 3.21.0
 */
#define DXFG_V4_FEATURE_ORCS_REQUEST_TIMEOUTS "orcs_request_timeouts"

/**
 * @brief The name of the feature "IPF symbol filter" (dxfg_v4_ipf.h: dxfg_v4_IPFSymbolFilter_create() and the other
 * functions of #dxfg_v4_ipf_symbol_filter_t) for dxfg_v4_system_is_feature_supported().
 * @since 3.21.0
 */
#define DXFG_V4_FEATURE_IPF_SYMBOL_FILTER "ipf_symbol_filter"

/**
 * @brief The name of the feature "IPF read promise" (dxfg_v4_ipf.h:
 * dxfg_v4_InstrumentProfileReader_readFromFilePromise(),
 * dxfg_v4_InstrumentProfileReader_readFromFileWithUserAndPasswordPromise(),
 * dxfg_v4_InstrumentProfileReader_readFromFileWithTokenPromise(),
 * dxfg_v4_Promise_List_InstrumentProfile_getResult()) for dxfg_v4_system_is_feature_supported().
 * @since 3.21.0
 */
#define DXFG_V4_FEATURE_IPF_READ_PROMISE "ipf_read_promise"

/**
 * @brief The name of the feature "schedule verification" (dxfg_v4_schedule.h: dxfg_v4_Schedule_verifySchedule(),
 * dxfg_v4_Schedule_verifyDefaults()) for dxfg_v4_system_is_feature_supported().
 * @experimental
 * @since 4.0.0
 */
#define DXFG_V4_FEATURE_SCHEDULE_VERIFICATION "schedule_verification"

/**
 * @brief The key of dxfg_v4_system_get_build_info() for the version of QDS that the library is built with, e.g.
 * `3.358`.
 * @since 3.19.0
 */
#define DXFG_V4_BUILD_INFO_QD_VERSION "qd_version"

/**
 * @brief The key of dxfg_v4_system_get_build_info() for the vendor and the version of the runtime that the library is
 * built with, e.g. `GraalVM CE 25.0.1+8.1` (Java: the system property `java.vendor.version`, else `java.vm.vendor`).
 * @since 3.19.0
 */
#define DXFG_V4_BUILD_INFO_VENDOR "vendor"

/**
 * @brief The key of dxfg_v4_system_get_build_info() for the target machine of the build (`-march` of native-image),
 * e.g. `compatibility` (the baseline CPU of the architecture) or `x86-64-v3`. The iOS libraries have no value.
 * @since 3.19.0
 */
#define DXFG_V4_BUILD_INFO_MARCH "march"

/**
 * @brief The key of dxfg_v4_system_get_build_info() for the garbage collectors of the runtime, separated by `, `
 * (Java: the names of `ManagementFactory.getGarbageCollectorMXBeans()`). When the runtime names none, as the G1 GC of
 * the `oracle-g1` build variant, the value is the garbage collector of the build variant, e.g. `G1 GC` (the
 * `native-image.garbage-collector` value of the build-info file).
 * @since 3.19.0
 */
#define DXFG_V4_BUILD_INFO_GC "gc"

/**
 * @brief The runtime statistics of the isolate and its process (dxfg_v4_system_get_runtime_statistics()).
 *
 * Every field is -1 when the platform or the garbage collector does not give the value, otherwise it is 0 or more.
 * Each value is read on its own, so the struct is not one atomic snapshot: a heap value and a GC count may come from
 * moments around one collection. The layout of the struct does not change: new values will come with a new function.
 *
 * The heap pool and GC fields follow the Serial GC, the GC of the SDK builds. A build with another GC (G1) has no such
 * pools and collectors, and these fields are -1 there. `allocated_bytes` is -1 on every platform with GraalVM 25.5.
 * The values were checked on Linux x64, macOS arm64 and Windows x64.
 * @since 3.17.0
 */
typedef struct dxfg_v4_runtime_stats_t {
    /** The bytes of the heap of the isolate in use, garbage not yet collected included. */
    int64_t heap_used_bytes;
    /** The bytes of the heap of the isolate taken from the system, `heap_used_bytes` or more. */
    int64_t heap_committed_bytes;
    /** The bytes the heap of the isolate may grow to (`-Xmx`, by default a part of the physical memory). */
    int64_t heap_max_bytes;
    /** The incremental (young generation) collections of the isolate since it started; -1 on G1. */
    int64_t young_gc_count;
    /** The total time of the incremental collections, in milliseconds; -1 on G1. */
    int64_t young_gc_time_ms;
    /** The collections of the whole heap of the isolate since it started; -1 on G1. */
    int64_t full_gc_count;
    /** The total time of the collections of the whole heap, in milliseconds; -1 on G1. */
    int64_t full_gc_time_ms;
    /** The live Java threads of the isolate: its own threads and the attached native threads. */
    int64_t thread_count;
    /** The peak of `thread_count` since the isolate started. */
    int64_t peak_thread_count;
    /**
     * The CPU time of the whole process, user plus system, in nanoseconds: every isolate of the process reports the
     * same value. The step is the one of the system (on Windows 15.625 ms).
     */
    int64_t process_cpu_time_ns;
    /** The time since the isolate started, in milliseconds. */
    int64_t uptime_ms;
    /** The bytes allocated by all threads of the isolate since it started; -1 with GraalVM 25.5. */
    int64_t allocated_bytes;
    /** The bytes in use in the eden space of the young generation; -1 on G1. */
    int64_t eden_used_bytes;
    /** The bytes in use in the survivor space of the young generation; -1 on G1. */
    int64_t survivor_used_bytes;
    /** The bytes in use in the old generation: its growth across collections shows objects that stay alive; -1 on G1. */
    int64_t old_used_bytes;
    /** The live daemon threads of the isolate; the attached native threads count as daemon threads. */
    int64_t daemon_thread_count;
    /** The Java threads started or attached in the isolate since it started. */
    int64_t total_started_thread_count;
    /** The processors available to the process, container limits considered: divide a CPU load by it per core. */
    int64_t available_processors;
} dxfg_v4_runtime_stats_t;

/**
 * @brief Returns the version of the SDK release that the library belongs to, e.g. `3.13.0`.
 *
 * A wrapper that binds the functions by name checks the release before it binds the others. When the function
 * itself is missing, the library is older than 3.13.0.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[out] version The version, a NUL-terminated string allocated by the SDK; release it with
 * dxfg_v4_String_release(). It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error (also
 * when `version` is NULL). Use dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.13.0
 */
int32_t dxfg_v4_system_get_version(graal_isolatethread_t *thread, DXFG_OUT const char **version);

/**
 * @brief Returns the advanced revision of the library: the revision of its experimental functions.
 *
 * A wrapper built with #DXFG_V4_ADVANCED_REVISION binds the experimental functions (`DXFG_EXPERIMENTAL`, see
 * @ref V4_Conventions) only when the library returns the same revision.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[out] revision The revision. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error (also
 * when `revision` is NULL). Use dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.13.0
 */
int32_t dxfg_v4_system_get_advanced_revision(graal_isolatethread_t *thread, DXFG_OUT int32_t *revision);

/**
 * @brief Tells whether the library supports a feature, e.g. #DXFG_V4_FEATURE_EVENT_QUEUE.
 *
 * A feature names a group of functions or a behaviour added after the release that a wrapper requires. An unknown
 * name, also an empty one, is not an error: the feature is not supported.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] name The name of the feature (the `DXFG_V4_FEATURE_` macros), a NUL-terminated UTF-8 string. It must not
 * be NULL.
 * @param[out] supported 1 if the feature is supported, 0 otherwise. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error (also
 * when `name` or `supported` is NULL). Use dxfg_v4_get_and_clear_thread_exception() to determine if an exception was
 * thrown.
 * @since 3.13.0
 */
int32_t dxfg_v4_system_is_feature_supported(graal_isolatethread_t *thread, const char *name,
                                            DXFG_OUT int32_t *supported);

/**
 * @brief Reads the runtime statistics of the isolate and its process: heap, garbage collections, threads, process CPU
 * time and uptime (see dxfg_v4_runtime_stats_t).
 *
 * A value that the platform or the GC does not give is -1, and the call still succeeds. Reading changes nothing:
 * the counters are cumulative since the isolate started, and the caller computes the change between two calls. The
 * first call initializes the sources and may take some milliseconds: call it once at start-up to take the cost out of
 * a measurement. The function works after dxfg_v4_system_close_all_and_await_termination() too.
 *
 * Java: `ManagementFactory` (`MemoryMXBean`, `GarbageCollectorMXBean`, `MemoryPoolMXBean`, `ThreadMXBean`,
 * `RuntimeMXBean`), `ProcessHandle.current().info().totalCpuDuration()` and `Runtime.availableProcessors()`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[out] stats The pointer to the structure that receives the statistics; must not be NULL. It is written on
 * success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error (also
 * when `stats` is NULL). Use dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.17.0
 */
int32_t dxfg_v4_system_get_runtime_statistics(graal_isolatethread_t *thread, DXFG_OUT dxfg_v4_runtime_stats_t *stats);

/**
 * @brief Returns a value that tells how the library was built and what runs it: the version of QDS, the vendor of the
 * runtime, the target machine and the garbage collectors (the `DXFG_V4_BUILD_INFO_` macros).
 *
 * A tool records them next to its measurements, as the NetTest summary does (`tool.qd_version` and `tool.build`). An
 * unknown key, also an empty one, is not an error: the value is NULL, as it is for a value that the library does not
 * know (#DXFG_V4_BUILD_INFO_MARCH of an iOS library). The values are for display and records: their text may change
 * with the runtime or the build, so a program must not parse them. New keys may be added in any release.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] key The key (the `DXFG_V4_BUILD_INFO_` macros), a NUL-terminated UTF-8 string. It must not be NULL.
 * @param[out] value The pointer to the variable that receives the value, a NUL-terminated UTF-8 string allocated by the
 * SDK (release it with dxfg_v4_String_release()), or NULL; must not be NULL. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error (also
 * when `key` or `value` is NULL). Use dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 * @since 3.19.0
 */
int32_t dxfg_v4_system_get_build_info(graal_isolatethread_t *thread, const char *key, DXFG_OUT const char **value);

/** @} */ // end of V4_System

#ifdef __cplusplus
}
#endif

#endif // DXFG_V4_SYSTEM_H
