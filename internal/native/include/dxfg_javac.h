// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Java types declarations
 */

#ifndef DXFG_JAVAC_H
#define DXFG_JAVAC_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"

/** @defgroup Javac Javac
 *  @brief Java helper types that every other header uses: object handles, lists, strings, executors, time zones, time
 *  periods and formats, authorization tokens.
 *
 *  The functions are in dxfg_v4_javac.h.
 *
 *  This group is the reference for the ownership rules of the C API:
 *  - A Java object that a function returns is returned as a handle (dxfg_java_object_handler, or a typed handle
 *    structure that contains it, e.g. dxfg_executor_t). The handle is allocated by the SDK and owned by the caller:
 *    release it with dxfg_v4_JavaObjectHandler_release(). A handle keeps its Java object alive.
 *  - A string (`const char *`) that a function returns is allocated by the SDK and owned by the caller: release it
 *    with dxfg_v4_String_release(). A string that is a field of a structure belongs to that structure and is freed
 *    with it.
 *  - A list that a function returns is allocated by the SDK together with its array of elements and the elements:
 *    release it with dxfg_v4_string_list_release() (dxfg_string_list) or dxfg_v4_java_object_handler_list_release()
 *    (dxfg_java_object_handler_list).
 *  - Nothing is returned by a function that fails: there is nothing to release after #DXFG_EXECUTE_FAIL except the
 *    exception, see @ref V4_Conventions and @ref Exceptions.
 *  @{
 */

/**
 * @brief The handle of a Java object: the reference by which the C code refers to an object that lives in Java.
 *
 * The handle is allocated by the SDK and owned by the caller: release it with dxfg_v4_JavaObjectHandler_release(),
 * which frees the structure and drops the reference to the Java object. As long as any handle of an object
 * exists, the object is not garbage collected. Use dxfg_v4_JavaObjectHandler_clone() to get another handle of the same
 * object.
 *
 * The typed handle structures (e.g. dxfg_executor_t, dxfg_time_zone_t) consist of this structure only (the field
 * `handler`), so a pointer to a typed handle is passed to the functions that take a dxfg_java_object_handler * as
 * `&typed->handler` (or by a cast).
 *
 * Use dxfg_v4_Object_toString() to get the string representation of the object, dxfg_v4_Object_equals() to compare
 * objects and dxfg_v4_Object_hashCode() to get the hash code.
 */
typedef struct dxfg_java_object_handler {
    /** The reference to the Java object (an opaque value of the SDK): do not interpret or change it. */
    void *java_object_handle;
} dxfg_java_object_handler;

/**
 * @brief A handle of a Java object with the same layout as dxfg_java_object_handler.
 *
 * No function of this API takes it: the functions use dxfg_java_object_handler.
 */
typedef struct dxfg_java_object_t {
    /** The reference to the Java object (an opaque value of the SDK): do not interpret or change it. */
    void *java_object_handle;
} dxfg_java_object_t;

/**
 * @brief The common layout of the lists of the SDK: the number of elements and the array of pointers to them.
 *
 * The concrete list types (dxfg_string_list, dxfg_java_object_handler_list, ...) have their own element types and
 * their own release functions; there is no function that frees a dxfg_list as such.
 */
typedef struct dxfg_list {
    /** The number of elements; 0 for an empty list. */
    int32_t size;
    /** The array of `size` pointers to the elements; NULL for an empty list that the SDK created. */
    void **elements;
} dxfg_list;

/**
 * @brief A list of handles of Java objects.
 *
 * A list that a function returns is allocated by the SDK: release it with dxfg_v4_java_object_handler_list_release(),
 * which releases every handle of the list, frees the array of the elements and the list itself. A list that is
 * passed to a function is only read by the SDK: the caller keeps its ownership.
 */
typedef struct dxfg_java_object_handler_list {
    /** The number of handles; 0 for an empty list. */
    int32_t size;
    /** The array of `size` pointers to the handles; NULL for an empty list that the SDK created. */
    dxfg_java_object_handler **elements;
} dxfg_java_object_handler_list;

/**
 * @brief A list of strings.
 *
 * A list that a function returns is allocated by the SDK: release it with dxfg_v4_string_list_release(), which frees
 * every string, the array of the strings and the list itself. A list that is passed to a function is only read by
 * the SDK: the caller keeps its ownership.
 */
typedef struct dxfg_string_list {
    /** The number of strings; 0 for an empty list. */
    int32_t size;
    /** The array of `size` pointers to the NUL-terminated UTF-8 strings; NULL for an empty list that the SDK
     * created. */
    const char **elements;
} dxfg_string_list;

/**
 * @brief A handle of a Java Executor object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * An executor runs the tasks that the SDK gives it, e.g. the calls of the listeners of a subscription or a model.
 * Create it with dxfg_v4_Executors_newFixedThreadPool(), dxfg_v4_Executors_newScheduledThreadPool() or
 * dxfg_v4_ExecutorBaseOnConcurrentLinkedQueue_new().
 *
 * https://docs.oracle.com/en/java/javase/22/docs/api/java.base/java/util/concurrent/Executor.html
 */
typedef struct dxfg_executor_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_executor_t;

/**
 * @brief A handle of a Java InputStream object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A stream of bytes that the SDK reads, e.g. the instrument profile readers. Create it with
 * dxfg_v4_ByteArrayInputStream_new().
 *
 * https://docs.oracle.com/en/java/javase/22/docs/api/java.base/java/io/InputStream.html
 */
typedef struct dxfg_input_stream_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_input_stream_t;

/**
 * @brief A handle of a Java TimePeriod object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A period of time with a precision of milliseconds that is never negative. Create it with
 * dxfg_v4_TimePeriod_ZERO(), dxfg_v4_TimePeriod_UNLIMITED() or dxfg_v4_TimePeriod_valueOf().
 */
typedef struct dxfg_time_period_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_time_period_t;

/**
 * @brief A handle of a Java TimeFormat object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A parser and a formatter of dates and times in an ISO-compatible format for a time zone. Create it with
 * dxfg_v4_TimeFormat_DEFAULT(), dxfg_v4_TimeFormat_GMT() or dxfg_v4_TimeFormat_getInstance().
 */
typedef struct dxfg_time_format_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_time_format_t;

/**
 * @brief A handle of a Java TimeZone object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_TimeZone_getTimeZone(), dxfg_v4_TimeZone_getDefault() or dxfg_v4_TimeFormat_getTimeZone().
 *
 * https://docs.oracle.com/en/java/javase/22/docs/api/java.base/java/util/TimeZone.html
 */
typedef struct dxfg_time_zone_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_time_zone_t;

/**
 * @brief A handle of a Java AuthToken object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * An authorization token: an authorization scheme (e.g. "Basic" or "Bearer") and its value. Create it with
 * dxfg_v4_AuthToken_valueOf() or one of the dxfg_v4_AuthToken_create*() functions.
 */
typedef struct dxfg_auth_token_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_auth_token_t;

/**
 * @brief The rounding behavior of numerical operations that can discard precision (java.math.RoundingMode), e.g.
 * of dxfg_v4_PriceIncrements_roundPriceWithRoundingMode().
 *
 * Specifies a <i>rounding behavior</i> for numerical operations capable of discarding precision. Each rounding mode
 * indicates how the least significant returned digit of a rounded result is to be calculated. If fewer digits are
 * returned than the digits needed to represent the exact numerical result, the discarded digits will be referred to
 * as the <i>discarded fraction</i> regardless the digits' contribution to the value of the number. In other words,
 * considered as a numerical value, the discarded fraction could have an absolute value greater than one.
 *
 * https://docs.oracle.com/en/java/javase/22/docs/api/java.base/java/math/RoundingMode.html
 */
typedef enum dxfg_rounding_mode_t {
    /**
     * Rounding mode to round away from zero. Always increments the digit prior to a non-zero discarded fraction.
     * Note that this rounding mode never decreases the magnitude of the calculated value.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode UP Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_UP` rounding</th>
     *<tr align=right><td>5.5</td>  <td>6</td>
     *<tr align=right><td>2.5</td>  <td>3</td>
     *<tr align=right><td>1.6</td>  <td>2</td>
     *<tr align=right><td>1.1</td>  <td>2</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>-2</td>
     *<tr align=right><td>-1.6</td> <td>-2</td>
     *<tr align=right><td>-2.5</td> <td>-3</td>
     *<tr align=right><td>-5.5</td> <td>-6</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_UP = 0,

    /**
     * Rounding mode to round towards zero. Never increments the digit prior to a discarded fraction (i.e., truncates).
     * Note that this rounding mode never increases the magnitude of the calculated value.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode DOWN Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_DOWN` rounding</th>
     *<tr align=right><td>5.5</td>  <td>5</td>
     *<tr align=right><td>2.5</td>  <td>2</td>
     *<tr align=right><td>1.6</td>  <td>1</td>
     *<tr align=right><td>1.1</td>  <td>1</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>-1</td>
     *<tr align=right><td>-1.6</td> <td>-1</td>
     *<tr align=right><td>-2.5</td> <td>-2</td>
     *<tr align=right><td>-5.5</td> <td>-5</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_DOWN,

    /**
     * Rounding mode to round towards positive infinity. If the result is positive, behaves as for
     * #DXFG_ROUNDING_MODE_UP; if negative, behaves as for #DXFG_ROUNDING_MODE_DOWN. Note that this rounding mode never
     * decreases the calculated value.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode CEILING Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_CEILING` rounding</th>
     *<tr align=right><td>5.5</td>  <td>6</td>
     *<tr align=right><td>2.5</td>  <td>3</td>
     *<tr align=right><td>1.6</td>  <td>2</td>
     *<tr align=right><td>1.1</td>  <td>2</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>-1</td>
     *<tr align=right><td>-1.6</td> <td>-1</td>
     *<tr align=right><td>-2.5</td> <td>-2</td>
     *<tr align=right><td>-5.5</td> <td>-5</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_CEILING,

    /**
     * Rounding mode to round towards negative infinity. If the result is positive, behave as for
     * #DXFG_ROUNDING_MODE_DOWN; if negative, behave as for #DXFG_ROUNDING_MODE_UP. Note that this rounding mode never
     * increases the calculated value.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode FLOOR Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_FLOOR` rounding</th>
     *<tr align=right><td>5.5</td>  <td>5</td>
     *<tr align=right><td>2.5</td>  <td>2</td>
     *<tr align=right><td>1.6</td>  <td>1</td>
     *<tr align=right><td>1.1</td>  <td>1</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>-2</td>
     *<tr align=right><td>-1.6</td> <td>-2</td>
     *<tr align=right><td>-2.5</td> <td>-3</td>
     *<tr align=right><td>-5.5</td> <td>-6</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_FLOOR,

    /**
     * Rounding mode to round towards "nearest neighbor" unless both neighbors are equidistant, in which case round up.
     * Behaves as for #DXFG_ROUNDING_MODE_UP if the discarded fraction is <= 0.5; otherwise, behaves as for
     * #DXFG_ROUNDING_MODE_DOWN. Note that this is the rounding mode commonly taught at school.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode HALF_UP Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_HALF_UP` rounding</th>
     *<tr align=right><td>5.5</td>  <td>6</td>
     *<tr align=right><td>2.5</td>  <td>3</td>
     *<tr align=right><td>1.6</td>  <td>2</td>
     *<tr align=right><td>1.1</td>  <td>1</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>-1</td>
     *<tr align=right><td>-1.6</td> <td>-2</td>
     *<tr align=right><td>-2.5</td> <td>-3</td>
     *<tr align=right><td>-5.5</td> <td>-6</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_HALF_UP,

    /**
     * Rounding mode to round towards "nearest neighbor" unless both neighbors are equidistant, in which case round
     * down. Behaves as for #DXFG_ROUNDING_MODE_UP if the discarded fraction is > 0.5; otherwise, behaves as for
     * #DXFG_ROUNDING_MODE_DOWN.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode HALF_DOWN Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_HALF_DOWN` rounding</th>
     *<tr align=right><td>5.5</td>  <td>5</td>
     *<tr align=right><td>2.5</td>  <td>2</td>
     *<tr align=right><td>1.6</td>  <td>2</td>
     *<tr align=right><td>1.1</td>  <td>1</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>-1</td>
     *<tr align=right><td>-1.6</td> <td>-2</td>
     *<tr align=right><td>-2.5</td> <td>-2</td>
     *<tr align=right><td>-5.5</td> <td>-5</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_HALF_DOWN,

    /**
     * Rounding mode to round towards the "nearest neighbor" unless both neighbors are equidistant, in which case, round
     * towards the even neighbor. Behaves as for #DXFG_ROUNDING_MODE_HALF_UP if the digit to the left of the
     * discarded fraction is odd; behaves as for #DXFG_ROUNDING_MODE_HALF_DOWN if it's even. Note that this is the
     * rounding mode that statistically minimizes cumulative error when applied repeatedly over a sequence of
     * calculations. It is sometimes known as "Banker's rounding" and is chiefly used in the USA. This rounding mode is
     * analogous to the rounding policy used for `float` and `double` arithmetic in Java.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode HALF_EVEN Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_HALF_EVEN` rounding</th>
     *<tr align=right><td>5.5</td>  <td>6</td>
     *<tr align=right><td>2.5</td>  <td>2</td>
     *<tr align=right><td>1.6</td>  <td>2</td>
     *<tr align=right><td>1.1</td>  <td>1</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>-1</td>
     *<tr align=right><td>-1.6</td> <td>-2</td>
     *<tr align=right><td>-2.5</td> <td>-2</td>
     *<tr align=right><td>-5.5</td> <td>-6</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_HALF_EVEN,

    /**
     * Rounding mode to assert that the requested operation has an exact result, hence no rounding is necessary. If
     * this rounding mode is specified on an operation that yields an inexact result, a Java `ArithmeticException` is
     * thrown.
     *
     *<p>Example:
     *<table border>
     * <caption><b>Rounding mode UNNECESSARY Examples</b></caption>
     *<tr valign=top><th>Input Number</th>
     *    <th>Input rounded to one digit<br> with `DXFG_ROUNDING_MODE_UNNECESSARY` rounding</th>
     *<tr align=right><td>5.5</td>  <td>throw `ArithmeticException`</td>
     *<tr align=right><td>2.5</td>  <td>throw `ArithmeticException`</td>
     *<tr align=right><td>1.6</td>  <td>throw `ArithmeticException`</td>
     *<tr align=right><td>1.1</td>  <td>throw `ArithmeticException`</td>
     *<tr align=right><td>1.0</td>  <td>1</td>
     *<tr align=right><td>-1.0</td> <td>-1</td>
     *<tr align=right><td>-1.1</td> <td>throw `ArithmeticException`</td>
     *<tr align=right><td>-1.6</td> <td>throw `ArithmeticException`</td>
     *<tr align=right><td>-2.5</td> <td>throw `ArithmeticException`</td>
     *<tr align=right><td>-5.5</td> <td>throw `ArithmeticException`</td>
     *</table>
     */
    DXFG_ROUNDING_MODE_UNNECESSARY,
} dxfg_rounding_mode_t;

/**
 * @brief The function registered by dxfg_v4_Object_finalize(): called after the Java object has been garbage collected.
 *
 * It is called by a daemon Java thread of the SDK, not by the thread that registered it. The calls are made one after
 * another on that thread, so a function that blocks delays the other ones. A registration is called once. The SDK
 * does not use the user data and does not free it.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] user_data The pointer that was passed to dxfg_v4_Object_finalize().
 */
typedef void (*dxfg_finalize_function)(graal_isolatethread_t *thread, void *user_data);

/** @} */ // end of Javac

#ifdef __cplusplus
}
#endif

#endif // DXFG_JAVAC_H
