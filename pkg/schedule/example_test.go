// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package schedule_test

import (
	"fmt"
	"log"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/schedule"
)

// A misspelled property does not prevent the creation of a schedule: it is ignored, and the verification reports it.
func ExampleVerifySchedule() {
	problems, err := schedule.VerifySchedule("(tz=GMT;0=09001700;holidays=US)")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(problems) > 0)
	// Output: true
}
