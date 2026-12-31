// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief The v4 functions of the QDS Tools (see the group @ref V4_Qds).
 */

#ifndef DXFG_V4_QDS_H
#define DXFG_V4_QDS_H

#include "dxfg_common.h"
#include "dxfg_javac.h"
#include "dxfg_v4_common.h"
#include "dxfg_v4_javac.h"

#ifdef __cplusplus
extern "C" {
#endif

/** @defgroup V4_Qds Qds (v4)
 *  @brief The functions of the QDS Tools of the Java library: the parser of symbol lists and the command line of the
 *  tools. Every function returns #DXFG_EXECUTE_SUCCESSFULLY or #DXFG_EXECUTE_FAIL and writes its result to a #DXFG_OUT
 *  parameter, see @ref V4_Conventions.
 *  @{
 */

/**
 * @brief Parses a list of symbols (a symbol set filter specification) into the symbols that it contains.
 *
 * The specification is parsed as a QD symbol set filter of the default data scheme (see the QDS documentation for the
 * syntax of the filters); a pattern that contains the ".ipf" substring is recognized as the URL of an IPF file that
 * gives the set of symbols. The symbols of the set are decoded to strings and returned in the order in which the set
 * gives them, which is not specified. The call fails if the specification is invalid.
 *
 * Java: `Tools.parseSymbols(String, DataScheme)`, with the default scheme (`QDFactory.getDefaultScheme()`).
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] symbolList The specification of the symbol list: a UTF-8 null-terminated string; the caller keeps its
 * ownership.
 * @param[out] symbols The pointer to the variable that receives the list of the symbols (release it with
 * dxfg_v4_string_list_release()); must not be NULL.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) on successful function execution or #DXFG_EXECUTE_FAIL (-1) on error. Use
 * dxfg_v4_get_and_clear_thread_exception() to determine if an exception was thrown.
 */
int32_t dxfg_v4_Tools_parseSymbols(graal_isolatethread_t *thread, const char* symbolList,
                                   DXFG_OUT dxfg_v4_string_list **symbols);

/**
 * @brief Runs the QDS tools with the command line arguments.
 *
 * The first argument is the name of the tool, the others are its arguments; several tools can be run together,
 * separated by the argument "+". The function blocks the calling thread until the tools finish. With no arguments
 * (an empty list or NULL) it prints the usage to the standard error stream and returns #DXFG_EXECUTE_SUCCESSFULLY.
 *
 * Warning: with at least one argument the Java `Tools.main()` ends with `System.exit()`: the whole process, not only
 * the isolate, is terminated with the exit code 0 if the tools succeeded and 1 if they failed, so the function does
 * not return to the caller. Use it only from a process that is a launcher of a tool.
 *
 * Tapes without losses. The `connect` tool with a tape (`-t <file>`) writes the tape from the buffer of the agent of
 * its endpoint. With the stream or history contract (`-c stream`, `-c history`) that buffer holds up to 1000000
 * records by default; when the tape falls behind and the buffer is full, `connect` drops the oldest records and goes
 * on. The drops show up only in the log, as "Stream buffer overflow - N records skipped" and as a non-zero `Dropped:`
 * in the statistics of `-s`; the tool does not fail. The system property
 * `com.devexperts.qd.impl.matrix.Agent.MaxBufferSize` sets the size of the buffer: a `-D` argument before the name of
 * the tool (`-Dcom.devexperts.qd.impl.matrix.Agent.MaxBufferSize=5000000 connect ...`) or
 * dxfg_v4_system_set_property() before the call. Each buffered record takes about 250 to 350 bytes of memory (a full
 * buffer of 1000000 records added about 320 MB to the process in a measurement), and a larger buffer only rides out
 * bursts: a tape slower than the feed fills any buffer. The default ticker contract has no such buffer: it keeps the
 * latest value of each record by design. A text tape (`[format=text]`) is formatted several times slower in the library
 * than on the JVM, so it falls behind at a much lower feed rate than the Java QDS tools.
 *
 * Two tools record without losses: they write on the reading thread of the connection, so a tape that falls behind
 * holds the reading instead of dropping records.
 * - `dump -t <file>` records what a source sends: a file or a tape, or the data that a publisher pushes to the
 *   address. It has all the tape options of QDS (`.gz`, `.zip`, split files).
 * - `record <address> <records> <symbols> -t <file>`, a tool of the SDK (`Qds help record`), records the data of a
 *   subscription, with `-c ticker`, `-c stream` or `-c history` as `connect` has; use `-c stream` to record every
 *   event of a stream. It writes with the tape writer of the SDK (see @ref V4_Qtp): binary, text, csv or blob, the
 *   options `time` and `saveAs`, `.gz`, `.zip` and split files, and the records of the default scheme that the writer
 *   has. A record pattern leaves out the records that the writer does not have (Message, Configuration)
 *   with a warning; an explicit one is an error. The run ends when the sources end (a `file:` source), after
 *   `--stop-after <period>`, on Ctrl+C or SIGTERM (Ctrl+Break too on Windows), or with the exit code 1 when the tape
 *   fails; except on a tape failure the tape is drained and closed, and the exit code is 0. A second Ctrl+C or SIGTERM
 *   while it stops ends the process at once. The clone form `record <address> <subscription-address> -t <file>`
 *   takes the subscription from the peers that connect to the subscription address, as `connect` does: it records
 *   the union of their subscription, of the collectors of `-c`, follows its changes, and sends the peers no data. A
 *   library whose tape writer is not available refuses the tool at start.
 *
 *   While `record` runs, the library has its own handler of SIGINT, SIGTERM and, on Windows, SIGBREAK, for the whole
 *   process: it takes these signals over from the handlers of the application (of a Go or .NET host too) and gives
 *   them back when the run ends. A signal that the process ignores stays ignored.
 *
 * The source must not drop either, or the loss only moves to it: record from a `STREAM_PUBLISHER` endpoint, a tape or
 * a file, or a feed server that has room for a slow client. A slow tape makes the source wait.
 *
 * Java: `Tools.main(String[])`.
 *
 * @param[in] thread The current GraalVM Isolate's thread.
 * @param[in] args The list of the arguments; the caller keeps its ownership.
 * @return #DXFG_EXECUTE_SUCCESSFULLY (0) if no arguments are passed (the process is terminated otherwise, see above),
 * or #DXFG_EXECUTE_FAIL (-1) on error. Use dxfg_v4_get_and_clear_thread_exception() to determine if an exception was
 * thrown.
 */
int32_t dxfg_v4_Tools_main(graal_isolatethread_t *thread, dxfg_v4_string_list* args);

/** @} */ // end of V4_Qds

#ifdef __cplusplus
}
#endif

#endif // DXFG_V4_QDS_H
