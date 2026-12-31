// Copyright (c) 2025 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

/**
 * @file
 * @brief dxFeed Graal Native SDK Exceptions types declarations
 */

#ifndef DXFG_CATCH_EXCEPTION_H
#define DXFG_CATCH_EXCEPTION_H

#ifdef __cplusplus
extern "C" {
#    include <cstdint>
#else
#    include <stdint.h>
#endif

#include "dxfg_common.h"

#include "graal_isolate.h"

/**
 * @defgroup Exceptions Exceptions
 * @brief The exception that a failed function of the C API leaves for the calling thread.
 *
 * A function of the C API that fails returns #DXFG_EXECUTE_FAIL and stores the Java exception that caused the failure
 * for the thread that called it. dxfg_v4_get_and_clear_thread_exception() gives the stored exception as a
 * dxfg_exception_t, and dxfg_v4_Exception_release() releases it. The functions are in dxfg_v4_catch_exception.h.
 *
 * The texts of an exception (`message` and `print_stack_trace`, of the exception and of its causes) have the
 * credentials masked as `****` (since 3.21.0): the values of `user=`, `password=`, `login=`, `token=`, `authToken=` and
 * `auth=`, and the userinfo of `scheme://user:password@host` and of `scheme://user:password`. QD puts the address given
 * to a connect into the message of an exception about it, e.g. `Port number format error in "host:1[password=****`.
 * The masking is best effort: a secret under another key passes. The class names and the frames are not masked.
 * @{
 */

/**
 * @brief An element of the stack trace of an exception: one frame, the same data as a Java StackTraceElement.
 *
 * The structure and its strings belong to the dxfg_exception_t that contains it and are freed with it by
 * dxfg_v4_Exception_release(). A string that the Java side has no value for is NULL.
 *
 * <a href="https://docs.oracle.com/javase/8/docs/api/java/lang/StackTraceElement.html">Javadoc</a>
 */
typedef struct dxfg_stack_trace_element_t {
    /** The fully qualified name of the class that contains the execution point (a UTF-8 null-terminated string). */
    const char *class_name;
    /** The name of the class loader of that class, NULL if the class loader has no name. */
    const char *class_loader_name;
    /** The name of the source file of that class, NULL if the information is not available. */
    const char *file_name;
    /** The name of the method that contains the execution point (a UTF-8 null-terminated string). */
    const char *method_name;
    /** The line number in the source file, a negative number if the information is not available (-2 for a native
     * method). */
    int32_t line_number;
    /** 1 if the method is a native method, 0 otherwise. */
    int32_t is_native_method;
    /** The name of the module that contains the class, NULL if the class is not in a named module. */
    const char *module_name;
    /** The version of that module, NULL if the module has no version. */
    const char *module_version;
} dxfg_stack_trace_element_t;

/**
 * @brief The stack trace of an exception: a list of its frames, the innermost call first.
 *
 * The structure belongs to the dxfg_exception_t that contains it and is freed with it by dxfg_v4_Exception_release().
 */
typedef struct dxfg_stack_trace_element_list {
    /** The number of the frames; 0 for an empty stack trace. */
    int32_t size;
    /** The array of `size` pointers to the frames; NULL for an empty stack trace. */
    dxfg_stack_trace_element_t **elements;
} dxfg_stack_trace_element_list;

/**
 * @brief An exception that was thrown by the Java side: the class, the message, the stack trace and the cause.
 *
 * It is returned by dxfg_v4_get_and_clear_thread_exception() and owned by the caller: release it with
 * dxfg_v4_Exception_release(), which frees the structure, its strings, its stack trace and the whole chain of causes.
 * Every pointer inside the structure belongs to it; copy what has to outlive the structure.
 *
 * <a href="https://docs.oracle.com/javase/8/docs/api/java/lang/Exception.html">Javadoc</a>
 */
typedef struct dxfg_exception_t {
    /** The canonical name of the exception class (for example `java.lang.IllegalArgumentException`), a UTF-8
     * null-terminated string; NULL if the class has no canonical name (for example, an anonymous class). */
    const char *class_name;
    /** The detail message of the exception (a UTF-8 null-terminated string), the credentials masked; NULL if the
     * exception has no message. */
    const char *message;
    /**
     * The printed stack trace of the exception (a UTF-8 null-terminated string): the output of Java's
     * `printStackTrace()` without its first line (the class name and the message, see `class_name` and `message`).
     * The lines of the frames and the "Caused by" sections of the causes follow. The credentials are masked.
     */
    const char *print_stack_trace;
    /** The stack trace of this exception (not of its causes); never NULL, an empty list if the exception has no
     * stack trace. */
    dxfg_stack_trace_element_list *stack_trace;
    /** The exception that caused this one, NULL if there is no cause. The cause has its own cause, and so on. */
    struct dxfg_exception_t *cause;
} dxfg_exception_t;

/** @} */ // end of Exceptions

#ifdef __cplusplus
}
#endif

#endif // DXFG_CATCH_EXCEPTION_H
