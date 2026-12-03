// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief The QD tape writer: QD tapes written by native code without an isolate (see the group @ref V4_Tape).
 * Experimental.
 */

#ifndef DXFG_V4_TAPE_H
#define DXFG_V4_TAPE_H

#include "dxfg_v4_common.h"

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/** @defgroup V4_Tape Tape writer (v4, experimental)
 *  @brief QD tapes written by native code, without an isolate and without the QD pipeline.
 *
 *  The writer is C++ code inside the library: its functions take no `graal_isolatethread_t`, need no isolate and run
 *  no Java code, so a call costs a few nanoseconds. It writes the tapes of the default dxFeed scheme of the QD version
 *  of the library (dxfg_v4_tape_get_qd_version()), whose records and fields the scheme functions list
 *  (dxfg_v4_tape_get_record_count() and the next ones).
 *
 *  A writer is opened with the address of a tape (dxfg_v4_tape_writer_open()), closed
 *  (dxfg_v4_tape_writer_close()) and released (dxfg_v4_tape_writer_release()). It writes a record at a time:
 *  dxfg_v4_tape_writer_begin_record() opens a record, the `dxfg_v4_tape_writer_set_` functions set its fields (a field
 *  that is not set is 0, or null for a string), dxfg_v4_tape_writer_end_record() writes it, and
 *  dxfg_v4_tape_writer_end_batch() ends a batch of records. Or it writes a batch of records in one call:
 *  dxfg_v4_tape_writer_write_batch() takes an array of #dxfg_v4_tape_record_t filled in the memory of the caller. The
 *  bytes of a tape, binary or text, are those that QD writes for the same records and batches (the `FileWriterImpl` of
 *  QD with a `tape:` address and the same options), whichever way the records were written; the two ways can be mixed
 *  on a writer. The records and fields are found by name with dxfg_v4_tape_find_record() and
 *  dxfg_v4_tape_writer_find_field(), or dxfg_v4_tape_writer_find_fields() for several fields at once. A decimal field
 *  takes its raw value (dxfg_v4_tape_writer_set_wide_decimal()) or a double that the writer rounds as QD does
 *  (dxfg_v4_tape_writer_set_double()).
 *
 *  dxfg_v4_tape_is_available() tells whether the library has the writer, without an isolate; the feature
 *  #DXFG_V4_FEATURE_TAPE_WRITER of dxfg_v4_system_is_feature_supported() tells the same.
 *
 *  The order of the calls:
 *
 *  | Call                      | No record open   | A record open                       | After a file thread error | Closed |
 *  |---------------------------|------------------|-------------------------------------|---------------------------|--------|
 *  | begin record              | ok               | error; the record fails at its end  | error                     | error  |
 *  | set a field               | error            | ok, or error: the record fails      | error                     | error  |
 *  | end record                | error            | ok, or the error of the record      | error                     | error  |
 *  | end batch, write batch    | ok               | error; the record fails at its end  | error                     | error  |
 *  | close                     | ok               | #DXFG_V4_TAPE_RECORD_DISCARDED       | that error                | no-op  |
 *
 *  A record fails at its end when one of the calls inside it failed: dxfg_v4_tape_writer_end_record() then returns the
 *  first of those errors, the record is not written, and the writer goes on with the next record.
 *
 *  The writer writes the file on a thread of its own, through two buffers: the calls fill one while the thread writes
 *  the other, and a call waits only when both are full. The bytes reach the file when a buffer is full, at the end of
 *  a batch when some time has passed since the last write, and at the close. For a text tape that thread also formats
 *  the text: the calls pass the records to it as they were set. An error of the file thread is sticky: an error of the
 *  file (#DXFG_V4_TAPE_ERROR_IO) or, for a text tape, no memory to format it (#DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY). It
 *  comes at a later call, which returns it, as do every call after it and the close, and
 *  dxfg_v4_tape_writer_get_error() keeps it until the writer is released.
 *
 *  Each function returns #DXFG_EXECUTE_SUCCESSFULLY (0) on success, #DXFG_EXECUTE_FAIL (-1) on error, or a documented
 *  positive code for an outcome that is not an error. The error of a function of a writer is kept by the writer:
 *  dxfg_v4_tape_writer_get_error() returns its code (the `DXFG_V4_TAPE_ERROR_` macros) and its message. No C++
 *  exception leaves a function.
 *
 *  One thread at a time uses a writer; different writers are independent. The scheme functions can be called from any
 *  thread, and the strings they return stay valid while the library is loaded. Close every writer before the library
 *  is unloaded.
 *
 *  A wrapper in another language binds the writer as @ref wrapper_tape says: which way of writing suits its language,
 *  the memory of a batch, and what is not supported.
 *
 *  All the functions and types of the group are experimental (see @ref V4_Conventions).
 *  @{
 */

/**
 * @brief No error.
 * @experimental
 * @since 3.20.0
 */
#define DXFG_V4_TAPE_ERROR_NONE 0

/**
 * @brief An argument of the function is wrong: a NULL pointer, an index out of range, a malformed address or an
 * option or a value that the writer does not support.
 * @experimental
 * @since 3.20.0
 */
#define DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT 1

/**
 * @brief The function cannot be called in the current state of the writer, e.g. after dxfg_v4_tape_writer_close().
 * @experimental
 * @since 3.20.0
 */
#define DXFG_V4_TAPE_ERROR_INVALID_STATE 2

/**
 * @brief The file of the tape cannot be created or written; the message has the error of the system.
 * @experimental
 * @since 3.20.0
 */
#define DXFG_V4_TAPE_ERROR_IO 3

/**
 * @brief The memory of the writer cannot be allocated. When the file thread of a text tape cannot allocate the memory
 * to format it, the error is sticky, as an error of the file.
 * @experimental
 * @since 3.20.0
 */
#define DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY 4

/**
 * @brief The result of dxfg_v4_tape_writer_close() when a record was open: the record is not written, the rest of the
 * tape is.
 * @experimental
 * @since 3.20.0
 */
#define DXFG_V4_TAPE_RECORD_DISCARDED 1

/**
 * @brief The handle of a tape writer (dxfg_v4_tape_writer_open()), released with dxfg_v4_tape_writer_release().
 * @experimental
 * @since 3.20.0
 */
typedef struct dxfg_v4_tape_writer_t dxfg_v4_tape_writer_t;

/**
 * @brief Tells whether the library has the tape writer: the functions of this group, both formats and both ways of
 * writing records.
 *
 * It needs no isolate. dxfg_v4_system_is_feature_supported() with #DXFG_V4_FEATURE_TAPE_WRITER gives the same answer.
 *
 * @param[out] available 1 when the library has the writer, else 0. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `available` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_is_available(DXFG_OUT int32_t *available);

/**
 * @brief Returns the version of QD whose default dxFeed scheme the writer writes, as QD writes it into the header of
 * a tape, e.g. `QDS-3.358`.
 *
 * @param[out] version The version, a NUL-terminated string of the library: it is not released and stays valid while
 * the library is loaded. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `version` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_get_qd_version(DXFG_OUT const char **version);

/**
 * @brief Returns the number of the records that the writer writes: the records of the default dxFeed scheme, except
 * those with a field of a serial type that the writer does not support (`Message` and `Configuration`, whose fields
 * are serialized Java objects).
 *
 * The records are numbered from 0 to the number minus 1, in the order of the scheme.
 *
 * @param[out] count The number of the records. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `count` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_get_record_count(DXFG_OUT int32_t *count);

/**
 * @brief Returns the name of a record, e.g. `Quote`, `Quote&Q` or `Trade.1min`.
 *
 * @param[in] record The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1.
 * @param[out] name The name, a NUL-terminated string of the library: it is not released and stays valid while the
 * library is loaded. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `record` is out of range or `name`
 * is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_get_record_name(int32_t record, DXFG_OUT const char **name);

/**
 * @brief Returns the number of the fields of a record that a tape carries: the fields of the scheme in their order,
 * without the second halves of the 64-bit fields (the `VOID` fields of QD).
 *
 * @param[in] record The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1.
 * @param[out] count The number of the fields. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `record` is out of range or
 * `count` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_get_field_count(int32_t record, DXFG_OUT int32_t *count);

/**
 * @brief Returns the name of a field of a record, the one of the header of a text tape, e.g. `BidPrice`.
 *
 * @param[in] record The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1.
 * @param[in] field The number of the field, from 0 to dxfg_v4_tape_get_field_count() minus 1.
 * @param[out] name The name, a NUL-terminated string of the library: it is not released and stays valid while the
 * library is loaded. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `record` or `field` is out of
 * range or `name` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_get_field_name(int32_t record, int32_t field, DXFG_OUT const char **name);

/**
 * @brief Returns the serial type of a field of a record: the identifier of the QD serial type
 * (`SerialFieldType.getId()`), e.g. 120 for `WIDE_DECIMAL` or 56 for `TIME_SECONDS`.
 *
 * @param[in] record The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1.
 * @param[in] field The number of the field, from 0 to dxfg_v4_tape_get_field_count() minus 1.
 * @param[out] serialType The identifier of the serial type. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `record` or `field` is out of
 * range or `serialType` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_get_field_serial_type(int32_t record, int32_t field, DXFG_OUT int32_t *serialType);

/**
 * @brief Finds a record by its name.
 *
 * @param[in] name The name of the record, e.g. `Quote` or `Trade.1min`, a NUL-terminated string; must not be NULL.
 * @param[out] record The number of the record. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when the writer has no such record or
 * `name` or `record` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_find_record(const char *name, DXFG_OUT int32_t *record);

/**
 * @brief Opens a writer of a tape: creates or truncates its file.
 *
 * The address is the one of a QD tape: an optional `tape:` prefix, the name of the file (UTF-8) and its options in
 * square brackets, separated by commas or in several brackets, e.g. `tape:quotes.qds[format=text,time=none]`:
 *  - `format`: `binary` (the default) or `text` (a line per record, its times in the local time zone and its lines
 *    ended as on the platform: CR LF on Windows, LF elsewhere, as QD writes them). A symbol or a string value that
 *    ends in a backslash (`\`) is written as QD writes it, but the text reader of QD then fails on its line, so such
 *    values need the binary format to be read back;
 *  - `time`: how the times of the records go into the tape: `message` (heartbeat messages, the default of the binary
 *    format), `none`, or `field` (the fields `EventTime` and `EventSequence` in front of the fields of each record,
 *    the default of the text format);
 *  - `saveAs`: `raw_data`;
 *  - `opt`: the options of the protocol, `hs` (the default: the event flags are written) or empty (they are not).
 *
 * Another option or another value is an error, and so is a file name that QD treats in its own way: a compressed one
 * (`.gz`, `.zip`) and one with the `~` marker of split tapes. The file is created now, so a wrong path fails here; no
 * byte is written before the first record.
 *
 * @param[in] address The address of the tape, a NUL-terminated UTF-8 string; must not be NULL.
 * @param[out] error The buffer for the message of an error of this call, or NULL. On error it gets the message,
 * truncated to the buffer and NUL-terminated; it is not changed on success.
 * @param[in] errorSize The size of the buffer `error` in bytes; 0 or less when `error` is NULL.
 * @param[out] writer The writer; release it with dxfg_v4_tape_writer_release(). It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error: a NULL `address` or
 * `writer`, a malformed address, an unsupported option or value, a file that cannot be created or no memory.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_open(const char *address, char *error, int32_t errorSize,
                                 DXFG_OUT dxfg_v4_tape_writer_t **writer);

/**
 * @brief Closes a writer: ends the batch, writes what it has not written yet and the end of the tape, waits for its
 * thread and closes the file.
 *
 * A record that is open is not written. A closed writer can only be asked for its error and released. A second call
 * does nothing and returns the result of the first one.
 *
 * @param[in] writer The writer; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success, #DXFG_V4_TAPE_RECORD_DISCARDED (1) when a record was open, or
 * #DXFG_EXECUTE_FAIL (-1) on error: a NULL `writer` or an error of the file thread, now or before
 * (dxfg_v4_tape_writer_get_error() tells which).
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_close(dxfg_v4_tape_writer_t *writer);

/**
 * @brief Releases a writer, closing it first when it is open (an error of that close is lost: call
 * dxfg_v4_tape_writer_close() before to get it). The handle is invalid after the call.
 *
 * @param[in] writer The writer, or NULL (then the function does nothing).
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0).
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_release(dxfg_v4_tape_writer_t *writer);

/**
 * @brief Returns the error of the last failed function of a writer: its code and its message. A function that
 * succeeds does not clear it; an error of the file thread stays until the writer is released.
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[out] message The buffer for the message, or NULL: it gets the message (an empty string without an error),
 * truncated to the buffer and NUL-terminated.
 * @param[in] messageSize The size of the buffer `message` in bytes; 0 or less when `message` is NULL.
 * @param[out] code The code of the error, one of the `DXFG_V4_TAPE_ERROR_` macros (#DXFG_V4_TAPE_ERROR_NONE without
 * an error). It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) when `writer` or `code` is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_get_error(dxfg_v4_tape_writer_t *writer, char *message, int32_t messageSize,
                                      DXFG_OUT int32_t *code);

/**
 * @brief Finds a field of a record by its name, as the setters of this writer number it.
 *
 * The fields of a writer are those of dxfg_v4_tape_get_field_name() in their order, except with `time=field`: then
 * `EventTime` (0, `TIME_SECONDS`) and `EventSequence` (1, `SEQUENCE`) come first and the other fields follow from 2.
 * They carry the time of the event; dxfg_v4_tape_writer_begin_record() sets them from its time.
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] record The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1.
 * @param[in] name The name of the field, e.g. `BidPrice`, a NUL-terminated string; must not be NULL.
 * @param[out] field The number of the field for this writer. It is written on success only.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error
 * (#DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT): a NULL argument, a record out of range or no such field.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_find_field(dxfg_v4_tape_writer_t *writer, int32_t record, const char *name,
                                       DXFG_OUT int32_t *field);

/**
 * @brief Finds several fields of a record by their names in one call, as dxfg_v4_tape_writer_find_field() finds each
 * of them.
 *
 * Every name is looked up, also after a name that is not found: `fields` gets the number of each field found and -1
 * for each name that is not a field (or is NULL). The call succeeds only when every name is found; the message of the
 * error then names the first name that is not found and its index. It changes nothing in the writer but the last error
 * (dxfg_v4_tape_writer_get_error()), so it can be called with a record open, which it leaves as it is, or after
 * dxfg_v4_tape_writer_close().
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] record The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1.
 * @param[in] names The names of the fields, `count` NUL-terminated strings; may be NULL when `count` is 0.
 * @param[in] count The number of the names, 0 or more. With 0 the call succeeds and writes nothing.
 * @param[out] fields The numbers of the fields for this writer, `count` of them, -1 for a name that is not found; may
 * be NULL when `count` is 0. Written when the arguments are valid, also when a name is not found.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error
 * (#DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT): a NULL `writer`, a record out of range, a negative `count`, a NULL `names`
 * or `fields` with a `count`, or a name that is not a field of the record or is NULL.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_find_fields(dxfg_v4_tape_writer_t *writer, int32_t record, const char *const *names,
                                        int32_t count, DXFG_OUT int32_t *fields);

/**
 * @brief Opens a record: its fields start as 0 (null for the strings) until they are set.
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] record The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1.
 * @param[in] symbol The symbol, UTF-8 of `symbolLength` bytes (no NUL needed); NULL with the length 0 is the empty
 * symbol. The bytes are copied.
 * @param[in] symbolLength The length of the symbol in bytes, 0 or more.
 * @param[in] eventFlags The event flags of QD (`EventFlag`, e.g. 0x02 for `REMOVE_EVENT`). As in QD, the flags that
 * the tape does not carry are dropped silently: all of them with an empty `opt`, all but 0x01, 0x02, 0x04, 0x08, 0x10
 * and 0x40 with `opt=hs`. A record with `REMOVE_EVENT` keeps only its time in the tape (and `EventTime` and
 * `EventSequence` with `time=field`), as in QD.
 * @param[in] timeMillis The time of the event in milliseconds since the epoch, 0 for none. With `time=message` the
 * heartbeats carry it, as QD writes them; until a record has a time, they carry the wall clock. With `time=field` it
 * sets the fields `EventTime` and `EventSequence`; when both stay 0, they get a time by QD's rule (the time of an
 * earlier record, or the wall clock).
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error: a NULL `writer`, a record out
 * of range, a negative length, a NULL symbol with a length, a symbol that is not valid UTF-8
 * (#DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT), a record already open (#DXFG_V4_TAPE_ERROR_INVALID_STATE: that record then
 * fails at its end), a closed writer (#DXFG_V4_TAPE_ERROR_INVALID_STATE), an error of the file thread
 * (#DXFG_V4_TAPE_ERROR_IO or #DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY) or no memory (#DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY).
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_begin_record(dxfg_v4_tape_writer_t *writer, int32_t record, const char *symbol,
                                         int32_t symbolLength, int32_t eventFlags, int64_t timeMillis);

/**
 * @brief Sets a field of the open record from an int: a field of the serial types `COMPACT_INT`, `DECIMAL`,
 * `TIME_SECONDS`, `SEQUENCE`, `DATE` and `SHORT_STRING` (its code, as `ShortString.encode` of QD makes it), or a
 * `UTF_CHAR` field (a code point from 0 to 0x10FFFF).
 *
 * The value is written as it is: the writer does not convert between the serial types.
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] field The number of the field for this writer (dxfg_v4_tape_writer_find_field()).
 * @param[in] value The value.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error: a NULL `writer`, no record
 * open or a closed writer (#DXFG_V4_TAPE_ERROR_INVALID_STATE), a field out of range, a field of another serial type or
 * a value out of range (#DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT: the record then fails at its end), or an error of the
 * file thread (#DXFG_V4_TAPE_ERROR_IO or #DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY).
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_set_int(dxfg_v4_tape_writer_t *writer, int32_t field, int32_t value);

/**
 * @brief Sets a field of the open record from a long: a field of the serial types `LONG`, `TIME_MILLIS` and
 * `WIDE_DECIMAL` (its raw value, as dxfg_v4_tape_writer_set_wide_decimal()).
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] field The number of the field for this writer (dxfg_v4_tape_writer_find_field()).
 * @param[in] value The value.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error, as
 * dxfg_v4_tape_writer_set_int().
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_set_long(dxfg_v4_tape_writer_t *writer, int32_t field, int64_t value);

/**
 * @brief Sets a `WIDE_DECIMAL` field of the open record (e.g. `BidPrice`) from its raw value, the `long` of the
 * `WideDecimal` class of QD.
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] field The number of the field for this writer (dxfg_v4_tape_writer_find_field()).
 * @param[in] raw The raw value of the WideDecimal.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error, as
 * dxfg_v4_tape_writer_set_int().
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_set_wide_decimal(dxfg_v4_tape_writer_t *writer, int32_t field, int64_t raw);

/**
 * @brief Sets a decimal field of the open record from a double, rounded as QD rounds it: a `WIDE_DECIMAL` field
 * (e.g. `BidPrice`) gets `WideDecimal.composeWide(double)` of QD, a `DECIMAL` field gets `Decimal.compose(double)`.
 *
 * The raw value is the one that QD writes for the same double, bit for bit, also for NaN and the infinities. It is
 * what dxfg_v4_tape_writer_set_wide_decimal() and dxfg_v4_tape_writer_set_int() take, so the bytes of the tape are
 * the same as with the raw value set by them.
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] field The number of the field for this writer (dxfg_v4_tape_writer_find_field()).
 * @param[in] value The value.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error, as
 * dxfg_v4_tape_writer_set_int(): a field of another serial type is #DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT and the record
 * then fails at its end.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_set_double(dxfg_v4_tape_writer_t *writer, int32_t field, double value);

/**
 * @brief Sets a field of the open record from a UTF-8 string: a `UTF_CHAR_ARRAY` field (any string), a `UTF_CHAR`
 * field (one char, or the empty string for 0) or a `SHORT_STRING` field (up to 4 chars from U+0000 to U+00FF; the
 * U+0000 chars are skipped, as `ShortString.encode` of QD does).
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] field The number of the field for this writer (dxfg_v4_tape_writer_find_field()).
 * @param[in] value The string, UTF-8 of `length` bytes (no NUL needed), copied by the call. NULL with the length 0 is
 * the null string of QD for a `UTF_CHAR_ARRAY` field (its value when it is not set) and the empty string for the
 * others; a non-NULL `value` with the length 0 is the empty string.
 * @param[in] length The length of the string in bytes, 0 or more.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error, as
 * dxfg_v4_tape_writer_set_int(), and also a negative length, a NULL `value` with a length or a string that is not
 * valid UTF-8 (#DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT) and no memory (#DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY).
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_set_string(dxfg_v4_tape_writer_t *writer, int32_t field, const char *value,
                                       int32_t length);

/**
 * @brief Ends the open record and writes it into the tape, or, when a call inside it failed, drops it and returns the
 * first of those errors. Either way no record is open after the call.
 *
 * @param[in] writer The writer; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error: a NULL `writer`, no record
 * open or a closed writer (#DXFG_V4_TAPE_ERROR_INVALID_STATE), the error of a call inside the record, an error of the
 * file thread (#DXFG_V4_TAPE_ERROR_IO or #DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY) or no memory
 * (#DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY).
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_end_record(dxfg_v4_tape_writer_t *writer);

/**
 * @brief Ends a batch of records: the end of one `visitData` of QD. QD's heartbeats and messages follow the batches,
 * so the same records in the same batches make the same tape.
 *
 * A batch also ends by itself before a record once a message of the tape has 8000 bytes, as in QD. A batch without
 * records writes nothing.
 *
 * @param[in] writer The writer; must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on success or #DXFG_EXECUTE_FAIL (-1) on error: a NULL `writer`, a record
 * open (#DXFG_V4_TAPE_ERROR_INVALID_STATE: that record then fails at its end), a closed writer
 * (#DXFG_V4_TAPE_ERROR_INVALID_STATE) or an error of the file thread (#DXFG_V4_TAPE_ERROR_IO or
 * #DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY).
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_end_batch(dxfg_v4_tape_writer_t *writer);

/**
 * @brief The value of a field in a record of dxfg_v4_tape_writer_write_batch(): a number or a string. The pointer
 * `string` tells which: NULL is a number, any other pointer is a string.
 *
 * - A number: `string` is NULL and `value` is the number. A field of the serial types `LONG`, `TIME_MILLIS` and
 *   `WIDE_DECIMAL` takes it as dxfg_v4_tape_writer_set_long() does. The other fields that take an int
 *   (dxfg_v4_tape_writer_set_int()) take it as an int, so it must be from `INT32_MIN` to `INT32_MAX`.
 * - A string: `string` points to its UTF-8 bytes and `value` is their number (from 0 to `INT32_MAX`, no NUL needed).
 *   The field takes it as dxfg_v4_tape_writer_set_string() does: a `UTF_CHAR_ARRAY`, `UTF_CHAR` or `SHORT_STRING`
 *   field.
 *
 * A `UTF_CHAR_ARRAY` field has two values without characters:
 * - the empty string: a non-NULL `string` (any valid pointer, e.g. `""`) and `value` 0;
 * - the null string of QD (the value of a field that is not set): `string` NULL and `value` 0. Any other number is an
 *   error for this field.
 *
 * So an empty string must not have a NULL pointer: a wrapper that passes the data pointer of an empty buffer, which
 * may be NULL, writes the null string instead. A zeroed slot is the value of a field that is not set: 0, or the null
 * string.
 * @experimental
 * @since 3.20.0
 */
typedef struct dxfg_v4_tape_value_t {
    /** The number, or the length of `string` in bytes. */
    int64_t value;
    /** The bytes of the string (UTF-8, no NUL needed), or NULL for a number. They are read during the call only. */
    const char *string;
} dxfg_v4_tape_value_t;

/**
 * @brief A record of dxfg_v4_tape_writer_write_batch(): the arguments of dxfg_v4_tape_writer_begin_record() and the
 * values of the fields.
 *
 * Zero the struct before filling it, so that the reserved members are 0, and set `struct_size` to
 * `sizeof(dxfg_v4_tape_record_t)`. The members after `struct_size` may grow in a later release: a library reads only
 * the members that `struct_size` covers and takes the others as 0, and it accepts a longer struct when the bytes that
 * it does not know are 0. The members have fixed widths and fixed offsets, which the header asserts (the struct takes
 * 56 bytes on the 64-bit platforms of the library).
 * @experimental
 * @since 3.20.0
 */
typedef struct dxfg_v4_tape_record_t {
    /**
     * The size of the struct in bytes, `sizeof(dxfg_v4_tape_record_t)` of the caller: a multiple of 8, at least 8,
     * the same in every record of a call (it is the stride of the array).
     */
    int32_t struct_size;
    /** The number of the record, from 0 to dxfg_v4_tape_get_record_count() minus 1. */
    int32_t record;
    /** The symbol, UTF-8 of `symbol_length` bytes (no NUL needed); NULL with the length 0 is the empty symbol. */
    const char *symbol;
    /** The length of the symbol in bytes, 0 or more. */
    int32_t symbol_length;
    /** The event flags of QD, as dxfg_v4_tape_writer_begin_record() takes them. */
    int32_t event_flags;
    /** The time of the event in milliseconds since the epoch, 0 for none (see dxfg_v4_tape_writer_begin_record()). */
    int64_t time_millis;
    /** Reserved for a later release: must be 0. */
    int64_t instrument_id;
    /** Reserved for a later release: must be 0. */
    int32_t flags;
    /** The number of the values at `values`: from 0 to the number of the fields of the record for this writer. */
    int32_t value_count;
    /**
     * The values of the fields 0 to `value_count` minus 1, numbered as dxfg_v4_tape_writer_find_field() numbers them
     * for this writer; the fields after them are not set. It may be NULL when `value_count` is 0.
     */
    const dxfg_v4_tape_value_t *values;
} dxfg_v4_tape_record_t;

/// @cond INTERNAL
// The layout of the batch structs, for the 64-bit platforms of the library.
#if defined(UINTPTR_MAX) && defined(UINT64_MAX) && UINTPTR_MAX == UINT64_MAX
#    if defined(__cplusplus)
static_assert(sizeof(dxfg_v4_tape_value_t) == 16, "the layout of dxfg_v4_tape_value_t");
static_assert(offsetof(dxfg_v4_tape_value_t, string) == 8, "the layout of dxfg_v4_tape_value_t");
static_assert(sizeof(dxfg_v4_tape_record_t) == 56, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, record) == 4, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, symbol) == 8, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, symbol_length) == 16, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, event_flags) == 20, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, time_millis) == 24, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, instrument_id) == 32, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, flags) == 40, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, value_count) == 44, "the layout of dxfg_v4_tape_record_t");
static_assert(offsetof(dxfg_v4_tape_record_t, values) == 48, "the layout of dxfg_v4_tape_record_t");
#    elif defined(__STDC_VERSION__) && __STDC_VERSION__ >= 201112L
_Static_assert(sizeof(dxfg_v4_tape_value_t) == 16, "the layout of dxfg_v4_tape_value_t");
_Static_assert(offsetof(dxfg_v4_tape_value_t, string) == 8, "the layout of dxfg_v4_tape_value_t");
_Static_assert(sizeof(dxfg_v4_tape_record_t) == 56, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, record) == 4, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, symbol) == 8, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, symbol_length) == 16, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, event_flags) == 20, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, time_millis) == 24, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, instrument_id) == 32, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, flags) == 40, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, value_count) == 44, "the layout of dxfg_v4_tape_record_t");
_Static_assert(offsetof(dxfg_v4_tape_record_t, values) == 48, "the layout of dxfg_v4_tape_record_t");
#    endif
#endif
/// @endcond

/**
 * @brief Writes a batch of records and ends the batch: the same as dxfg_v4_tape_writer_begin_record(), a set of each
 * value and dxfg_v4_tape_writer_end_record() for each record, then dxfg_v4_tape_writer_end_batch().
 *
 * Each record is opened with its `record`, `symbol`, `symbol_length`, `event_flags` and `time_millis`, the field `i` of
 * the writer is set from `values[i]` for each `i` below `value_count` (see #dxfg_v4_tape_value_t), and the record is
 * ended. With `time=field` the first two values are those of `EventTime` and `EventSequence`; when both are 0 (or not
 * given), they are not set, so they take the time of `time_millis` as dxfg_v4_tape_writer_begin_record() sets it. The
 * same records in the same batches make the same tape whichever way they are written; records written with
 * dxfg_v4_tape_writer_end_record() before the call are in its batch.
 *
 * A record that fails is not written, and the writer goes on with the next one, as with the calls of a record: a wrong
 * argument of dxfg_v4_tape_writer_begin_record() (a NULL symbol with a length is one, NULL with the length 0 is the empty
 * symbol), a value of the wrong kind or out of range for its field, a `struct_size` that differs from the one of the
 * first record, a reserved member or an unknown byte after the struct that is not 0, a `value_count` out of range, or
 * `values` NULL with a `value_count`. The batch is ended after the records, those that failed or not.
 *
 * The call fails as a whole, writes no record and does not end the batch, when `records` is NULL with a `count`, the
 * `count` is negative, the `struct_size` of the first record is less than 8 or not a multiple of 8, a record is open
 * (#DXFG_V4_TAPE_ERROR_INVALID_STATE: that record then fails at its end, as with dxfg_v4_tape_writer_end_batch()), the
 * writer is closed, or an error of the file thread came before; then every record counts as failed, with the code of
 * that error. An error of the file thread during the call fails the records from there on and the call, with its own
 * code (#DXFG_V4_TAPE_ERROR_IO or #DXFG_V4_TAPE_ERROR_OUT_OF_MEMORY). That thread works apart from the calls, so its
 * error may come only when the batch is ended after the last record: then every code in `errors` is
 * #DXFG_V4_TAPE_ERROR_NONE and `failedCount` is 0, but the call fails with that error. Check the result of the call,
 * not only the codes of the records.
 *
 * @param[in] writer The writer; must not be NULL.
 * @param[in] records The records, an array of `count` structs of `struct_size` bytes each; it is read during the call
 * only. It may be NULL when `count` is 0: then the call only ends the batch.
 * @param[in] count The number of the records, 0 or more.
 * @param[out] errors An array of `count` codes, or NULL: the code of each record, #DXFG_V4_TAPE_ERROR_NONE when it was
 * written, else one of the `DXFG_V4_TAPE_ERROR_` macros. It is always written (when `records` is NULL with a `count`
 * too).
 * @param[out] failedCount The number of the records that were not written, or NULL. It is always written.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) when every record is written and the batch is ended, or #DXFG_EXECUTE_FAIL (-1)
 * otherwise: a NULL `writer` (#DXFG_V4_TAPE_ERROR_INVALID_ARGUMENT for each record), a failed record, an error of the
 * call as a whole or an error of the file thread. dxfg_v4_tape_writer_get_error() then returns the error of the first
 * record that failed, with its index in the message, the error of the call, or the error of the file thread, which
 * stays.
 * @experimental
 * @since 3.20.0
 */
DXFG_EXPERIMENTAL
int32_t dxfg_v4_tape_writer_write_batch(dxfg_v4_tape_writer_t *writer, const dxfg_v4_tape_record_t *records,
                                        int32_t count, DXFG_OUT int32_t *errors, DXFG_OUT int32_t *failedCount);

/** @} */

#ifdef __cplusplus
}
#endif

#endif // DXFG_V4_TAPE_H
