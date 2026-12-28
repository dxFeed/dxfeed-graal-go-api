// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

import (
	"fmt"
	"time"
)

// TimeoutMillis converts a timeout to the milliseconds that the SDK takes, at most max. 0 means no limit there, so a
// part of a millisecond is rounded up. A negative timeout and one above max are errors.
func TimeoutMillis(timeout time.Duration, max int64) (int64, error) {
	if timeout < 0 {
		return 0, fmt.Errorf("the timeout %v is negative", timeout)
	}
	millis := timeout.Milliseconds()
	if timeout%time.Millisecond != 0 {
		millis++
	}
	if millis > max {
		return 0, fmt.Errorf("the timeout %v is longer than %d ms", timeout, max)
	}
	return millis, nil
}
