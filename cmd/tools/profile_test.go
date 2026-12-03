// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStartProfiles writes both profiles named by the environment.
func TestStartProfiles(t *testing.T) {
	dir := t.TempDir()
	cpu, allocs := filepath.Join(dir, "cpu.pprof"), filepath.Join(dir, "allocs.pprof")
	t.Setenv(cpuProfileEnv, cpu)
	t.Setenv(allocsProfileEnv, allocs)
	var stderr strings.Builder
	stop := startProfiles(&stderr)
	sink := make([][]byte, 0, 100)
	for i := 0; i < 100; i++ {
		sink = append(sink, make([]byte, 1024))
	}
	_ = sink
	stop()
	if stderr.Len() != 0 {
		t.Errorf("stderr: %s", stderr.String())
	}
	for _, path := range []string{cpu, allocs} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			t.Errorf("%s: %v, %v", path, info, err)
		}
	}
}

// TestStartProfilesErrors reports profiles that cannot be written and writes nothing without the environment.
func TestStartProfilesErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing", "profile.pprof")
	t.Setenv(cpuProfileEnv, missing)
	t.Setenv(allocsProfileEnv, missing)
	var stderr strings.Builder
	startProfiles(&stderr)()
	if !strings.Contains(stderr.String(), cpuProfileEnv) || !strings.Contains(stderr.String(), allocsProfileEnv) {
		t.Errorf("stderr: %q", stderr.String())
	}

	t.Setenv(cpuProfileEnv, "")
	t.Setenv(allocsProfileEnv, "")
	stderr.Reset()
	startProfiles(&stderr)()
	if stderr.Len() != 0 {
		t.Errorf("stderr without profiles: %q", stderr.String())
	}
}
