// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

//go:build cgo

package native

import (
	"runtime/debug"
	"sync"
)

// recoverCallback is deferred by every function the SDK calls back. A panic that unwinds into the SDK ends the
// process, so a panic of a user listener is reported with its stack and the callback returns normally.
func recoverCallback(name string) {
	if r := recover(); r != nil {
		logGo(LogLevelError, "%s panicked: %v\n%s", name, r, debug.Stack())
	}
}

// LogPanic reports a recovered panic of user code that runs on a goroutine of the Go API, with its stack.
func LogPanic(name string, r any) {
	logGo(LogLevelError, "%s panicked: %v\n%s", name, r, debug.Stack())
}

// reportedClazzes holds the event classes without a Go mapper that were already reported.
var reportedClazzes sync.Map

// reportUnmappedClazz reports once per event class that its events have no Go mapper and are skipped.
func reportUnmappedClazz(clazz int32) {
	if _, reported := reportedClazzes.LoadOrStore(clazz, true); reported {
		return
	}
	name := "unknown"
	for n, value := range sdkEventClazzes() {
		if value == clazz {
			name = n
			break
		}
	}
	logGo(LogLevelWarn, "events of class %s (%d) are not supported by the Go API yet and are skipped", name, clazz)
}
