// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Common declarations
 */

#ifndef DXFG_COMMON_H
#define DXFG_COMMON_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "graal_isolate.h"

/** @defgroup Common Common
 *  @brief The macros and the types that every header of the C API uses: the marker of an output parameter, the
 *  markers of the deprecated and the experimental functions, the status results and the entry of a map.
 *
 *  The functions are in dxfg_v4_common.h.
 *  The ownership rules of the handles, the strings and the lists are described in the group @ref Javac.
 *  @{
 */

/**
 * Marks an output parameter of a function: a pointer to a variable that the function writes the result to, e.g.
 * `DXFG_OUT dxfg_endpoint_t **endpoint`. The caller passes the address of its own variable, and the variable is
 * written only if the function succeeds (returns #DXFG_EXECUTE_SUCCESSFULLY). The macro expands to nothing: it only
 * documents the direction of the parameter in the declaration (the `[out]` of the documentation).
 */
#ifndef DXFG_OUT
#    ifndef DOXYGEN_SHOULD_SKIP_THIS
#        define DXFG_OUT
#    endif // DOXYGEN_SHOULD_SKIP_THIS
#endif     /* DXFG_OUT */

/**
 * Marks a deprecated function: the compilers warn where it is used. The function still works, see its description for
 * the replacement.
 */
#ifndef DXFG_DEPRECATED
#    if defined(__cplusplus) && __cplusplus >= 201402L
#        define DXFG_DEPRECATED(message) [[deprecated(message)]]
#    elif defined(__GNUC__) || defined(__clang__)
#        define DXFG_DEPRECATED(message) __attribute__((deprecated(message)))
#    elif defined(_MSC_VER)
#        define DXFG_DEPRECATED(message) __declspec(deprecated(message))
#    else
#        define DXFG_DEPRECATED(message)
#    endif
#endif /* DXFG_DEPRECATED */

/**
 * Marks an experimental function: it may change or be removed in a minor release (see the tiers in
 * @ref V4_Conventions), and its description says so. The macro expands to nothing, unless the application defines it
 * before the headers are included, e.g. `#define DXFG_EXPERIMENTAL [[deprecated("experimental")]]` in C++ or
 * `-D'DXFG_EXPERIMENTAL=__attribute__((deprecated("experimental")))'` with GCC and Clang, so that the compilers warn
 * where the experimental functions are used.
 */
#ifndef DXFG_EXPERIMENTAL
#    define DXFG_EXPERIMENTAL
#endif /* DXFG_EXPERIMENTAL */

/**
 * The status of a successful call of a dxFeed Graal Native SDK function: #DXFG_EXECUTE_SUCCESSFULLY (0) means that the
 * function was executed without an exception.
 */
#define DXFG_EXECUTE_SUCCESSFULLY ((int32_t)0)

/**
 * The status of a failed call of a dxFeed Graal Native SDK function: #DXFG_EXECUTE_FAIL (-1) means that the function
 * was terminated by an exception. For information about the thrown exception, see the
 * dxfg_v4_get_and_clear_thread_exception() function.
 */
#define DXFG_EXECUTE_FAIL ((int32_t)-1)

/**
 * @brief A map entry that consists of a string and a double: an element of an array that represents a map from
 * strings to doubles.
 *
 * An array in a list that a function returns (e.g. dxfg_v4_AdditionalUnderlyings_getMap()) is allocated by the SDK
 * together with the strings of the keys: release the list with dxfg_v4_string_to_double_map_entry_list_release(). A
 * list that is passed to a function (e.g. dxfg_v4_AdditionalUnderlyings_valueOfMap()) is only read by the SDK: the
 * caller keeps its ownership.
 */
typedef struct dxfg_string_to_double_map_entry_t {
    /** The key: a NUL-terminated UTF-8 string. It belongs to the entry and is freed with the array. */
    const char *key;
    /** The value that corresponds to the key. */
    double value;
} dxfg_string_to_double_map_entry_t;

/** @} */ // end of Common

/** @defgroup V4_Conventions The v4 functions
 *  @brief The rules of the functions of the C API, which are the same for all of them.
 *
 *  The functions are declared in the `dxfg_v4_<area>.h` headers, which include the `dxfg_<area>.h` headers with the
 *  types; dxfg_v4_api.h and dxfg_api.h include all of them. A function:
 *  - Returns `int32_t`: #DXFG_EXECUTE_SUCCESSFULLY (0) on success, #DXFG_EXECUTE_FAIL (-1) on error. The status is
 *    the only error signal: after -1, dxfg_v4_get_and_clear_thread_exception() gives the exception. A successful call
 *    does not clear an exception left by an earlier failed call that was not taken, so take it right after the error.
 *    A function that waits may also return documented positive codes for outcomes that are not errors (e.g.
 *    #DXFG_PROMISE_AWAIT_TIMED_OUT, #DXFG_EVENT_QUEUE_NO_EVENTS).
 *  - Writes its result to the last parameter, marked #DXFG_OUT: the caller passes the address of its own variable.
 *    The variable is written only if the function succeeds (dxfg_v4_DXFeed_getLastEvent() and
 *    dxfg_v4_DXFeed_getLastEvents() write NULL on error); after an error its value must not be used. A NULL out
 *    pointer is an error (`IllegalArgumentException`), unless the parameter is documented as optional.
 *  - Writes a NULL handle, string or list to the out variable for "no value" (e.g. no session is found): it is never
 *    an error. A number is written as it is: -1 or 0 are ordinary values, not error markers.
 *  - Returns a collection as a list `dxfg_v4_<element>_list` (`size` and `elements`; `elements` of an empty list may
 *    be NULL), which is released with its `dxfg_v4_<element>_list_release()` function. A list that the caller builds
 *    and passes to a function stays the caller's: it is never passed to a release function.
 *  - Has a name with no digit suffix: an overload is named by what it takes (e.g.
 *    dxfg_v4_TimePeriod_valueOfString()).
 *  - Takes the types by their `dxfg_v4_` names: typedefs of the types of the `dxfg_<area>.h` headers, so the two names
 *    of a type can be used for each other. The constants of the enumerations have one name, `DXFG_`.
 *
 *  The `dxfg_v4_` prefix names a generation of the C API, not a release of the SDK: the rules above hold for every
 *  function and type with this prefix, and later releases, major ones included, add functions with the same prefix.
 *  A new generation appears only when these rules change. It is named after the major release in which it becomes the
 *  only one: the v4 functions are the only ones since 4.0.0. The functions of 3.x without the prefix are removed in
 *  it, and @ref wrapper_migration_4 names the replacement of each of them.
 *
 *  The functions have two tiers:
 *  - A stable function keeps its name, parameters and behaviour. It changes only by deprecation (a new function
 *    replaces it, and the old one is marked `DXFG_DEPRECATED`), and it is removed only in a major release.
 *  - An experimental function is marked with `DXFG_EXPERIMENTAL` and listed on the page @ref experimental. It may
 *    change or be removed in any minor release, also between the release candidates of one release. An incompatible
 *    change gives it a new name (named by what it takes, with no digit suffix) and increments the advanced revision
 *    (dxfg_v4_system_get_advanced_revision(), #DXFG_V4_ADVANCED_REVISION), so a wrapper bound by name misses the old
 *    symbol instead of calling it with a changed signature. A compatible addition adds a feature
 *    (dxfg_v4_system_is_feature_supported()) and keeps the revision. A function promoted to stable keeps its name.
 *
 *  The experimental functions are the ones whose shape is not settled yet (the feed filters, the ready signal of an
 *  event queue, the event peek of the time series model, the listener of the message connectors, the last connection
 *  errors and the verification of schedule definitions and defaults), and the functions of the advanced headers: the
 *  `dxfg_v4_*.h` headers that dxfg_v4_api.h does not include, each one included on its own. An advanced header may
 *  include the basic headers, never the other way round. Every declaration added after 3.12.0 names the release that
 *  added it (`@since`).
 *
 *  A stable function may call a Java member that is `@Experimental` in QD (`IndexedEventTxModel`,
 *  `SubscriptionController`, `DXFeedSubscription.getSubscriptionController()` and `getTotalDroppedEvents()`, the Nuam
 *  and `OrderImbalance` events). A change of the Java member does not reach the C function. If the member is removed
 *  without a replacement, the function stays: its body is replaced by one that fails with
 *  `UnsupportedOperationException`, and the function is deprecated and removed only in a major release. The layout of
 *  a stable event structure does not change. These functions and the ones of the transaction models
 *  (`IndexedTxModel`, `TimeSeriesTxModel`, part of the SDK) were experimental from 3.13.0 to 3.18.0 and are stable
 *  now.
 *
 *  A wrapper for another language builds on these rules: @ref wrapper_guide states what it may rely on and must do
 *  (threads, ownership, outcomes, versioning, delivery), and the conformance kit that checks it.
 */

#ifdef __cplusplus
}
#endif

#endif // DXFG_COMMON_H
