// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK IPF types declarations
 */

#ifndef DXFG_IPF_H
#define DXFG_IPF_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"
#include "dxfg_javac.h"

/** @defgroup InstrumentProfile InstrumentProfile
 *  @brief Instrument profiles: reading of instrument profile files, live connections to an instrument profile
 *  source, the collector of the profiles, and the custom fields. The functions are in dxfg_v4_ipf.h.
 *  @{
 */

/**
 * @brief A handle of a Java InstrumentProfileConnection object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_InstrumentProfileConnection_createConnection(). Releasing the handle does not close the
 * connection: call dxfg_v4_InstrumentProfileConnection_close().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/live/InstrumentProfileConnection.html">Javadoc</a>
 */
typedef struct dxfg_ipf_connection_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_ipf_connection_t;

/**
 * @brief A handle of a Java InstrumentProfileReader object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_InstrumentProfileReader_new().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/InstrumentProfileReader.html">Javadoc</a>
 */
typedef struct dxfg_instrument_profile_reader_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_instrument_profile_reader_t;

/**
 * @brief A handle of a Java PropertyChangeListener object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The listener calls a dxfg_ipf_connection_state_change_listener_func when the state of an instrument profile
 * connection changes. Create it with dxfg_v4_IpfPropertyChangeListener_new(). The last handle of the listener that is
 * released deactivates the listener: its function is not called anymore.
 *
 * <a href="https://docs.oracle.com/javase/8/docs/api/java/beans/PropertyChangeListener.html">Javadoc</a>
 */
typedef struct dxfg_ipf_connection_state_change_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_ipf_connection_state_change_listener_t;

/**
 * @brief The state of an instrument profile connection.
 *
 * Java: `InstrumentProfileConnection.State`. The state changes from NOT_CONNECTED to CONNECTING, CONNECTED and
 * COMPLETED; CLOSED can follow any state.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/live/InstrumentProfileConnection.State.html">Javadoc</a>
 */
typedef enum dxfg_ipf_connection_state_t {
    /** The connection is not started yet: dxfg_v4_InstrumentProfileConnection_start() was not called. */
    DXFG_IPF_CONNECTION_STATE_NOT_CONNECTED = 0,
    /** The connection is being established. */
    DXFG_IPF_CONNECTION_STATE_CONNECTING,
    /** The connection was established. */
    DXFG_IPF_CONNECTION_STATE_CONNECTED,
    /** The initial snapshot of the instrument profiles was fully read (this state is set only once). */
    DXFG_IPF_CONNECTION_STATE_COMPLETED,
    /** The connection was closed by dxfg_v4_InstrumentProfileConnection_close(). */
    DXFG_IPF_CONNECTION_STATE_CLOSED,
} dxfg_ipf_connection_state_t;

/**
 * @brief The function of a dxfg_ipf_connection_state_change_listener_t: called when the state of the connection
 * changes.
 *
 * The function is called by the Java thread that changes the state, not by the thread that added the listener:
 * CONNECTING and CLOSED by the thread that called dxfg_v4_InstrumentProfileConnection_start() and
 * dxfg_v4_InstrumentProfileConnection_close() respectively, CONNECTED and COMPLETED by the background thread of the
 * connection. The states are passed by value, there is nothing to release.
 *
 * Java: `PropertyChangeListener.propertyChange(PropertyChangeEvent)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] old_state The previous state of the connection.
 * @param[in] new_state The new state of the connection.
 * @param[in] user_data The pointer that was passed to dxfg_v4_IpfPropertyChangeListener_new(); the SDK does not use it.
 */
typedef void (*dxfg_ipf_connection_state_change_listener_func)(graal_isolatethread_t *thread, dxfg_ipf_connection_state_t old_state, dxfg_ipf_connection_state_t new_state, void *user_data);

/**
 * @brief A handle of a Java InstrumentProfileCollector object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * Create it with dxfg_v4_InstrumentProfileCollector_new().
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/live/InstrumentProfileCollector.html">Javadoc</a>
 */
typedef struct dxfg_ipf_collector_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_ipf_collector_t;

/**
 * @brief A handle of a Java InstrumentProfile object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * dxfg_v4_InstrumentProfile_release() releases the handle as well. Create a profile with
 * dxfg_v4_InstrumentProfile_new(). A profile that is stored in a collector is the object itself, not a copy: do not
 * modify it.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/InstrumentProfile.html">Javadoc</a>
 */
typedef struct dxfg_instrument_profile_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_instrument_profile_t;

/**
 * @brief A list of instrument profile handles.
 *
 * Release the list and all the profile handles in it with dxfg_v4_instrument_profile_list_release(), or only the list
 * with dxfg_v4_instrument_profile_list_wrapper_release().
 */
typedef struct dxfg_instrument_profile_list {
    /** The number of the elements. */
    int32_t size;
    /** The array of size pointers to the instrument profile handles; NULL if the list is empty. */
    dxfg_instrument_profile_t **elements;
} dxfg_instrument_profile_list;

/**
 * @brief A handle of a Java InstrumentProfileUpdateListener object; release it with
 * dxfg_v4_JavaObjectHandler_release().
 *
 * The listener calls a dxfg_ipf_update_listener_function when the set of the instrument profiles of a collector
 * changes. Create it with dxfg_v4_InstrumentProfileUpdateListener_new(). The last handle of the listener that is
 * released deactivates the listener: its function is not called anymore.
 *
 * <a href="https://docs.dxfeed.com/dxfeed/api/com/dxfeed/ipf/live/InstrumentProfileUpdateListener.html">Javadoc</a>
 */
typedef struct dxfg_ipf_update_listener_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_ipf_update_listener_t;

/**
 * @brief A handle of a Java Iterator object over instrument profiles; release it with
 * dxfg_v4_JavaObjectHandler_release().
 *
 * It is returned by dxfg_v4_InstrumentProfileCollector_view() and passed to a dxfg_ipf_update_listener_function. Read
 * it with dxfg_v4_Iterable_InstrumentProfile_hasNext() and dxfg_v4_Iterable_InstrumentProfile_nextHandle() or
 * dxfg_v4_Iterable_InstrumentProfile_next().
 */
typedef struct dxfg_iterable_ip_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_iterable_ip_t;

/**
 * @brief The function of a dxfg_ipf_update_listener_t: called when the set of the instrument profiles of the collector
 * changes.
 *
 * The function is called by the executor of the collector (a single-threaded executor by default, see
 * dxfg_v4_InstrumentProfileCollector_setExecutor()), not by the thread that added the listener. A listener that is
 * added to a collector that is not empty is called for the existing profiles as well. A removed instrument profile is
 * passed as a profile whose type is `REMOVED`.
 *
 * The SDK releases the passed iterator right after the function returns: the callee must not release it and must not
 * use it after the return. The profiles that the callee gets from it with
 * dxfg_v4_Iterable_InstrumentProfile_nextHandle() belong to the callee and are released with
 * dxfg_v4_JavaObjectHandler_release(); the structures that dxfg_v4_Iterable_InstrumentProfile_next() returns belong
 * to the callee too and are released with dxfg_v4_instrument_profile_data_release().
 *
 * Java: `InstrumentProfileUpdateListener.instrumentProfilesUpdated(Iterator)`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] profiles The iterator over the changed instrument profiles. It belongs to the SDK and is valid during the
 * call only.
 * @param[in] user_data The pointer that was passed to dxfg_v4_InstrumentProfileUpdateListener_new(); the SDK does not
 * use it.
 */
typedef void (*dxfg_ipf_update_listener_function)(graal_isolatethread_t *thread, dxfg_iterable_ip_t *profiles, void *user_data);

/**
 * @brief A handle of a Java InstrumentProfileCustomFields object; release it with dxfg_v4_JavaObjectHandler_release().
 *
 * The custom fields are the fields of an instrument profile that are not standard fields, as the name-value pairs of
 * the text values. InstrumentProfileCustomFields is a class of the SDK, it does not belong to the dxFeed API. Use
 * dxfg_v4_JavaObjectHandler_clone() to extend the life of the handle (to clone the object reference).
 */
typedef struct dxfg_instrument_profile_custom_fields_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_instrument_profile_custom_fields_t;

/**
 * @brief The fields of an instrument profile in a plain C structure, with the handle of its custom fields.
 *
 * The strings are UTF-8 null-terminated strings that belong to the structure (an empty string if the field is not set).
 * A structure that the SDK fills is released with dxfg_v4_instrument_profile_data_release() (a single profile, see
 * dxfg_v4_Iterable_InstrumentProfile_next()) or dxfg_v4_instrument_profile_data_list_release() (a list): that frees
 * the strings and releases the custom fields handle.
 *
 * A structure that is passed to the SDK, e.g. to dxfg_v4_InstrumentProfileCollector_updateInstrumentProfile(), is only
 * read: the SDK copies the strings, does not keep or free the pointers, treats a NULL string as an empty one and
 * ignores instrument_profile_custom_fields_hash.
 *
 * The custom fields are not copied: the Java instrument profile and the custom fields handle of the structure start
 * with the same storage of the fields, both in a structure that the SDK fills and in a structure passed to the SDK
 * (the profile gets the storage the handle has at the call). The sharing lasts only while the storage has room: a
 * change made with dxfg_v4_InstrumentProfileCustomFields_setField() and the like through that handle may change the
 * profile (e.g. the profile in a collector), but a change that adds a field may move the fields of the handle to a
 * new, larger storage, and from then on the profile no longer sees the changes of the handle, nor the handle those of
 * the profile. So do not rely on the sharing in either direction: to change the custom fields of a profile, pass the
 * structure to the SDK again, and to change them independently, make a copy with
 * dxfg_v4_InstrumentProfileCustomFields_newCopy() first.
 *
 * Every field is described with the corresponding dxfg_v4_InstrumentProfile_get*() function.
 */
typedef struct dxfg_instrument_profile2_t {
  /** The type of the instrument, see dxfg_v4_InstrumentProfile_getType(). */
  char* type;
  /** The identifier of the instrument, see dxfg_v4_InstrumentProfile_getSymbol(). */
  char* symbol;
  /** The description of the instrument, see dxfg_v4_InstrumentProfile_getDescription(). */
  char* description;
  /** The identifier of the instrument in the national language, see dxfg_v4_InstrumentProfile_getLocalSymbol(). */
  char* local_symbol;
  /** The description in the national language, see dxfg_v4_InstrumentProfile_getLocalDescription(). */
  char* local_description;
  /** The country of origin (ISO 3166-1 code), see dxfg_v4_InstrumentProfile_getCountry(). */
  char* country;
  /** The official Place Of Listing (MIC), see dxfg_v4_InstrumentProfile_getOPOL(). */
  char* opol;
  /** The exchange-specific data, see dxfg_v4_InstrumentProfile_getExchangeData(). */
  char* exchange_data;
  /** The list of the exchanges where the instrument is traded, see dxfg_v4_InstrumentProfile_getExchanges(). */
  char* exchanges;
  /** The currency of quotation, pricing and trading (ISO 4217 code), see dxfg_v4_InstrumentProfile_getCurrency(). */
  char* currency;
  /** The base currency of a currency pair, see dxfg_v4_InstrumentProfile_getBaseCurrency(). */
  char* base_currency;
  /** The Classification of Financial Instruments code, see dxfg_v4_InstrumentProfile_getCFI(). */
  char* cfi;
  /** The International Securities Identifying Number, see dxfg_v4_InstrumentProfile_getISIN(). */
  char* isin;
  /** The Stock Exchange Daily Official List code, see dxfg_v4_InstrumentProfile_getSEDOL(). */
  char* sedol;
  /** The CUSIP code, see dxfg_v4_InstrumentProfile_getCUSIP(). */
  char* cusip;
  /** The Industry Classification Benchmark number, see dxfg_v4_InstrumentProfile_getICB(). */
  int32_t icb;
  /** The Standard Industrial Classification number, see dxfg_v4_InstrumentProfile_getSIC(). */
  int32_t sic;
  /** The market value multiplier, see dxfg_v4_InstrumentProfile_getMultiplier(). */
  double multiplier;
  /** The product for futures and options on futures, see dxfg_v4_InstrumentProfile_getProduct(). */
  char* product;
  /** The primary underlying symbol for options, see dxfg_v4_InstrumentProfile_getUnderlying(). */
  char* underlying;
  /** The shares per contract for options, see dxfg_v4_InstrumentProfile_getSPC(). */
  double spc;
  /** The additional underlyings for options, see dxfg_v4_InstrumentProfile_getAdditionalUnderlyings(). */
  char* additional_underlyings;
  /** The maturity month-year, see dxfg_v4_InstrumentProfile_getMMY(). */
  char* mmy;
  /** The day id of the expiration (days since January 1, 1970, 00:00:00 GMT; 0 if not set). */
  int32_t expiration;
  /** The day id of the last trading day (days since January 1, 1970, 00:00:00 GMT; 0 if not set). */
  int32_t last_trade;
  /** The strike price for options, see dxfg_v4_InstrumentProfile_getStrike(). */
  double strike;
  /** The type of the option, see dxfg_v4_InstrumentProfile_getOptionType(). */
  char* option_type;
  /** The expiration cycle style, see dxfg_v4_InstrumentProfile_getExpirationStyle(). */
  char* expiration_style;
  /** The settlement price determination style, see dxfg_v4_InstrumentProfile_getSettlementStyle(). */
  char* settlement_style;
  /** The minimum allowed price increments, see dxfg_v4_InstrumentProfile_getPriceIncrements(). */
  char* price_increments;
  /** The trading hours specification, see dxfg_v4_InstrumentProfile_getTradingHours(). */
  char* trading_hours;
  /**
   * The handle of the custom fields (the fields that are not standard fields), or NULL if there are none. It
   * belongs to the structure and is released with it: clone it with dxfg_v4_JavaObjectHandler_clone() to keep it.
   * If the structure is passed to the SDK, the custom fields of the handle are assigned to the profile.
   */
  dxfg_instrument_profile_custom_fields_t* instrument_profile_custom_fields;
  /**
   * The hash code of the custom fields, 0 if they are empty (the handle is then NULL). Equal custom fields give
   * equal hash codes.
   */
  int32_t instrument_profile_custom_fields_hash;
} dxfg_instrument_profile2_t;

/**
 * @brief A list of dxfg_instrument_profile2_t structures.
 *
 * Release the list and the structures in it with dxfg_v4_instrument_profile_data_list_release().
 */
typedef struct dxfg_instrument_profile2_list_t {
    /** The number of the elements. */
    int32_t size;
    /** The array of size pointers to the instrument profile structures; NULL if the list is empty. */
    dxfg_instrument_profile2_t **elements;
} dxfg_instrument_profile2_list_t;

/** @} */ // end of InstrumentProfile

#ifdef __cplusplus
}
#endif

#endif // DXFG_IPF_H
