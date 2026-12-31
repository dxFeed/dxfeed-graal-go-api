// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Glossary types declarations
 */

#ifndef DXFG_GLOSSARY_H
#define DXFG_GLOSSARY_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "dxfg_javac.h"
#include "graal_isolate.h"

/**
 * @defgroup Glossary Glossary
 * The types of the glossary. The functions are in dxfg_v4_glossary.h.
 */

/**
 * @defgroup AdditionalUnderlyings AdditionalUnderlyings
 * @ingroup Glossary
 * @{
 */

/**
 * https://docs.dxfeed.com/dxfeed/api/com/dxfeed/glossary/AdditionalUnderlyings.html
 *
 * Use dxfg_v4_Object_toString() to retrieve a string representation.
 *
 * Use dxfg_v4_Object_equals() to compare for equality.
 *
 * Use dxfg_v4_Object_hashCode() to get the hash code.
 *
 * @see Javac
 */
typedef struct dxfg_additional_underlyings_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_additional_underlyings_t;

/// @} end of AdditionalUnderlyings

/**
 * @defgroup CFI CFI
 * @ingroup Glossary
 * @{
 */

/**
 * A handle of a wrapper class for Classification of Financial Instruments code as defined in ISO 10962 standard.
 * Main purpose is to provide code validity checks and to construct textual explanation of CFI code as defined in the
 * standard via API. This handle does not provide API-accessible constants for specific instrument attributes and
 * values.
 *
 * https://en.wikipedia.org/wiki/ISO_10962
 * https://docs.dxfeed.com/dxfeed/api/com/dxfeed/glossary/CFI.html
 */
typedef struct dxfg_cfi_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_cfi_t;

/**
 * @defgroup CFIAttribute CFI.Attribute
 * @{
 */

/**
 * Describes single attribute with all values as defined in the ISO 10962 standard.
 *
 * https://en.wikipedia.org/wiki/ISO_10962
 * https://docs.dxfeed.com/dxfeed/api/com/dxfeed/glossary/CFI.Attribute.html
 */
typedef struct dxfg_cfi_attribute_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_cfi_attribute_t;

/// @} end of CFIAttribute

/**
 * @defgroup CFIValue CFI.Value
 * @{
 */

/**
 * Describes single value of single character of CFI code as defined in the ISO 10962 standard.
 *
 * https://en.wikipedia.org/wiki/ISO_10962
 * https://docs.dxfeed.com/dxfeed/api/com/dxfeed/glossary/CFI.Value.html
 */
typedef struct dxfg_cfi_value_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_cfi_value_t;

/// @} end of CFIValue

/// @} end of CFI

/**
 * @defgroup PriceIncrements PriceIncrements
 * @ingroup Glossary
 * @{
 */

/**
 * Represents rules for valid price quantization for a given instrument on a certain exchange.
 * These rules are defined as a set of price ranges with associated price increments.
 * Each price increment defines what price values are valid for corresponding price range -
 * valid prices shall be divisible by corresponding price increment.
 * <p>
 * All price ranges shall be mutually exclusive and they shall cover entire space from 0 to infinity.
 * Therefore all ranges can be represented as a sequence of numbers where increments are interleaved
 * with range limits, with extreme limits (0 and infinity) omitted for short.
 * Negative space (from negative infinity to 0) uses symmetrical price ranges.
 * <p>
 * There is a special value @ref dxfg_v4_PriceIncrements_EMPTY() "EMPTY" which is used to represent unknown or undefined
 * rules. This value has empty textual representation and is considered to have sole increment with value 0. <p> See
 * dxfg_v4_PriceIncrements_getText() and dxfg_v4_PriceIncrements_getPriceIncrements() for details about used formats and
 * representations.
 *
 * <p><b>NOTE:</b>This class produces precise results for decimal numbers with at most 14
 * significant digits and at most 14 digits after decimal point.
 *
 * https://docs.dxfeed.com/dxfeed/api/com/dxfeed/glossary/PriceIncrements.html
 */
typedef struct dxfg_price_increments_t {
    /** The handle of the Java object. */
    dxfg_java_object_handler handler;
} dxfg_price_increments_t;

/// @} end of PriceIncrements

#ifdef __cplusplus
}
#endif

#endif // DXFG_GLOSSARY_H
