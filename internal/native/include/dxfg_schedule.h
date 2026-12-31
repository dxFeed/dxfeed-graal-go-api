// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Schedule types declarations
 */

#ifndef DXFG_SCHEDULE_H
#define DXFG_SCHEDULE_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"
#include "dxfg_ipf.h"

/** @defgroup Schedule Schedule
 *  Trading schedules of exchanges and instruments: schedules, days, sessions and the filters to search them.
 *
 *  All times are UTC milliseconds since the Unix epoch (1970-01-01T00:00:00Z). The supported date range is
 *  from 0001-01-02 to 9999-12-30.
 *
 *  The functions are in dxfg_v4_schedule.h.
 *
 *  Every function that returns a handle (a schedule, a day, a session or a filter) creates a new handle that the caller
 *  owns, even if the same Java object has been returned before: release it with the function named in its description.
 *  @{
 */

/**
 * @brief A handle of a Java Schedule object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A schedule describes the trading schedule of some class of instruments, for example NYSE stocks or CME corn
 * futures. It splits the whole time scale into consecutive days.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/Schedule.html">Javadoc</a>
 */
typedef struct dxfg_schedule_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_schedule_t;

/**
 * The type of a trading session: what kind of trading activity is allowed in it, if any.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/SessionType.html">Javadoc</a>
 */
typedef enum dxfg_session_type_t {
  /** A non-trading session: a period of time during which trading is not allowed. */
  DXFG_SESSION_TYPE_NO_TRADING = 0,
  /** A pre-market session: extended trading before the regular trading hours. */
  DXFG_SESSION_TYPE_PRE_MARKET,
  /** A regular session: the regular trading hours. */
  DXFG_SESSION_TYPE_REGULAR,
  /** An after-market session: extended trading after the regular trading hours. */
  DXFG_SESSION_TYPE_AFTER_MARKET
} dxfg_session_type_t;

/**
 * @brief A handle of a Java Session object; release it with dxfg_v4_Session_release().
 *
 * A session is a continuous period of time with the same rules for trading activity. It is either trading or
 * non-trading and lies inside one day. Sessions do not overlap: they form a chain of adjacent periods, and the point
 * on the border belongs to the session that starts there. A session may have zero duration (an empty session).
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/Session.html">Javadoc</a>
 */
typedef struct dxfg_session_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_session_t;

/**
 * A list of session handles, returned by dxfg_v4_Day_getSessions().
 *
 * Release the sessions with dxfg_v4_Session_release() one by one and then the list itself with
 * dxfg_v4_session_list_wrapper_release(), or release the list together with its sessions with
 * dxfg_v4_session_list_release().
 */
typedef struct dxfg_session_list {
    /** The number of elements; 0 for an empty list. */
    int32_t size;
    /** The array of `size` session handles; NULL for an empty list. Each element is owned by the caller. */
    dxfg_session_t **elements;
} dxfg_session_list;

/**
 * @brief A handle of a Java Day object; release it with dxfg_v4_Day_release().
 *
 * A day is a continuous period of time about 24 hours long, aligned to the business hours of the schedule, so days
 * start and end at various local times. Days do not overlap: they form a chain of adjacent periods, and the point on
 * the border belongs to the day that starts there. A day consists of sessions and is a trading day if at least one
 * of them is a trading session.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/Day.html">Javadoc</a>
 */
typedef struct dxfg_day_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_day_t;

/**
 * A custom session filter function: tests whether a session is an acceptable result of a search.
 *
 * The function is called by the search function that uses the filter (for example dxfg_v4_Day_findFirstSession()),
 * on the thread that called that search function, possibly several times during the call.
 *
 * The session handle is created for this call and the SDK does not release it afterwards: release it with
 * dxfg_v4_Session_release() unless it is needed later.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] session The session to test.
 * @return 1 if the session is accepted; any other value rejects it.
 */
typedef int32_t (*dxfg_session_filter_function)(graal_isolatethread_t *thread, dxfg_session_t *session);

/**
 * @brief A handle of a Java SessionFilter object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A filter for sessions used by the search functions.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/SessionFilter.html">Javadoc</a>
 */
typedef struct dxfg_session_filter_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_session_filter_t;

/**
 * The predefined session filters, see dxfg_v4_SessionFilter_getInstance().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/SessionFilter.html">Javadoc</a>
 */
typedef enum dxfg_session_filter_prepare_t {
    /** Accepts any session. */
    DXFG_SESSION_FILTER_ANY = 0,
    /** Accepts trading sessions only. */
    DXFG_SESSION_FILTER_TRADING,
    /** Accepts non-trading sessions only. */
    DXFG_SESSION_FILTER_NON_TRADING,
    /** Accepts the sessions of type #DXFG_SESSION_TYPE_NO_TRADING. */
    DXFG_SESSION_FILTER_NO_TRADING,
    /** Accepts the sessions of type #DXFG_SESSION_TYPE_PRE_MARKET. */
    DXFG_SESSION_FILTER_PRE_MARKET,
    /** Accepts the sessions of type #DXFG_SESSION_TYPE_REGULAR. */
    DXFG_SESSION_FILTER_REGULAR,
    /** Accepts the sessions of type #DXFG_SESSION_TYPE_AFTER_MARKET. */
    DXFG_SESSION_FILTER_AFTER_MARKET
} dxfg_session_filter_prepare_t;

/**
 * A custom day filter function: tests whether a day is an acceptable result of a search.
 *
 * The function is called by the search function that uses the filter (for example dxfg_v4_Day_findNextDay()),
 * on the thread that called that search function, possibly several times during the call.
 *
 * The day handle is created for this call and the SDK does not release it afterwards: release it with
 * dxfg_v4_Day_release() unless it is needed later.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] day The day to test.
 * @return 1 if the day is accepted; any other value rejects it.
 */
typedef int32_t (*dxfg_day_filter_function)(graal_isolatethread_t *thread, dxfg_day_t *day);

/**
 * @brief A handle of a Java DayFilter object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * A filter for days used by the search functions.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/DayFilter.html">Javadoc</a>
 */
typedef struct dxfg_day_filter_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_day_filter_t;

/**
 * The predefined day filters, see dxfg_v4_DayFilter_getInstance().
 *
 * The days of the week are numbered from 1 (Monday) to 7 (Sunday).
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/schedule/DayFilter.html">Javadoc</a>
 */
typedef enum dxfg_day_filter_prepare_t {
    /** Accepts any day. */
    DXFG_DAY_FILTER_ANY = 0,
    /** Accepts trading days only. */
    DXFG_DAY_FILTER_TRADING,
    /** Accepts non-trading days only. */
    DXFG_DAY_FILTER_NON_TRADING,
    /** Accepts holidays only. */
    DXFG_DAY_FILTER_HOLIDAY,
    /** Accepts short days only. */
    DXFG_DAY_FILTER_SHORT_DAY,
    /** Accepts Mondays only. */
    DXFG_DAY_FILTER_MONDAY,
    /** Accepts Tuesdays only. */
    DXFG_DAY_FILTER_TUESDAY,
    /** Accepts Wednesdays only. */
    DXFG_DAY_FILTER_WEDNESDAY,
    /** Accepts Thursdays only. */
    DXFG_DAY_FILTER_THURSDAY,
    /** Accepts Fridays only. */
    DXFG_DAY_FILTER_FRIDAY,
    /** Accepts Saturdays only. */
    DXFG_DAY_FILTER_SATURDAY,
    /** Accepts Sundays only. */
    DXFG_DAY_FILTER_SUNDAY,
    /** Accepts week days only: Monday to Friday. */
    DXFG_DAY_FILTER_WEEK_DAY,
    /** Accepts weekends only: Saturday and Sunday. */
    DXFG_DAY_FILTER_WEEK_END
} dxfg_day_filter_prepare_t;

/** @} */ // end of Schedule

#ifdef __cplusplus
}
#endif

#endif // DXFG_SCHEDULE_H

