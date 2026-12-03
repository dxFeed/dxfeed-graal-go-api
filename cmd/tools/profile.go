// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/pprof"
)

// The environment variables that make a tool write Go profiles, for the developers of the tools (HOW_TO_DEVELOP.md).
// They are not options of the tools, whose command lines follow the tools of the other APIs.
const (
	cpuProfileEnv    = "DXFEED_GO_TOOLS_CPUPROFILE"    // the CPU profile of the whole run
	allocsProfileEnv = "DXFEED_GO_TOOLS_ALLOCSPROFILE" // the allocations of the whole run, written at the end
)

// startProfiles starts the profiles named by the environment and returns the function that writes them; it reports a
// profile that cannot be written to stderr and runs the tool anyway.
func startProfiles(stderr io.Writer) func() {
	var stops []func()
	if path := os.Getenv(cpuProfileEnv); path != "" {
		if file, err := os.Create(path); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", cpuProfileEnv, err)
		} else if err := pprof.StartCPUProfile(file); err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", cpuProfileEnv, err)
			_ = file.Close()
		} else {
			stops = append(stops, func() {
				pprof.StopCPUProfile()
				_ = file.Close()
			})
		}
	}
	if path := os.Getenv(allocsProfileEnv); path != "" {
		stops = append(stops, func() {
			runtime.GC()
			file, err := os.Create(path)
			if err == nil {
				err = pprof.Lookup("allocs").WriteTo(file, 0)
				if closeErr := file.Close(); err == nil {
					err = closeErr
				}
			}
			if err != nil {
				fmt.Fprintf(stderr, "%s: %v\n", allocsProfileEnv, err)
			}
		})
	}
	return func() {
		for _, stop := range stops {
			stop()
		}
	}
}
