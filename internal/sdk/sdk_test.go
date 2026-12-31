// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// version returns the text of a version.
func version(major, minor, patch int) string {
	return fmt.Sprintf("%d.%d.%d", major, minor, patch)
}

func TestCheckVersion(t *testing.T) {
	v, err := parseVersion(Version)
	if err != nil {
		t.Fatal(err)
	}
	major, minor := v[0], v[1]
	tests := []struct {
		version string
		ok      bool
	}{
		{Version, true},
		{Version + "-SNAPSHOT", true},
		{version(major, minor, 99), true},
		{version(major-1, minor, v[2]), false},
		{version(major-1, 99, 99), false},
		{version(major+1, minor, v[2]), false},
		{version(major, minor+1, 0), false},
		{version(major, minor+10, 0), false},
		{"", false},
		{"3.16", false},
		{"3.17.0", false}, // no I/O statistics of message connectors
		{"3.17.9", false},
		{"3.18.0", false}, // no build information of the library
		{"3.18.9", false},
		{"a.b.c", false},
		{"3.-16.0", false},
		{fmt.Sprintf("+%d.+%d.+%d", major, minor, v[2]), false},
	}
	for _, tt := range tests {
		err := CheckVersion(tt.version)
		if (err == nil) != tt.ok {
			t.Errorf("CheckVersion(%q) = %v, want ok=%v", tt.version, err, tt.ok)
		}
		if err != nil && !strings.Contains(err.Error(), Version) {
			t.Errorf("CheckVersion(%q) error %q does not name the pinned version", tt.version, err)
		}
	}
}

// TestCheckVersionOlder checks that an older minor and an older patch version are refused, when the pinned version has
// them.
func TestCheckVersionOlder(t *testing.T) {
	v, err := parseVersion(Version)
	if err != nil {
		t.Fatal(err)
	}
	if v[1] == 0 && v[2] == 0 {
		t.Skip("the pinned version is the first one of its major version")
	}
	if older := version(v[0], v[1]-1, 99); v[1] > 0 && CheckVersion(older) == nil {
		t.Errorf("CheckVersion(%q) accepted an older minor version", older)
	}
	if older := version(v[0], v[1], v[2]-1); v[2] > 0 && CheckVersion(older) == nil {
		t.Errorf("CheckVersion(%q) accepted an older patch version", older)
	}
}

func TestArchivesMatchVersion(t *testing.T) {
	for platform, a := range Archives {
		if !strings.Contains(a.Name, "-"+Version+"-") {
			t.Errorf("%s: archive %s is not of SDK %s", platform, a.Name, Version)
		}
		if len(a.SHA256) != 64 || strings.ToLower(a.SHA256) != a.SHA256 {
			t.Errorf("%s: checksum %q is not 64 lower-case hex digits", platform, a.SHA256)
		}
	}
}

// TestReadmeBadge checks that the badge of the SDK version in the README names the pinned release.
func TestReadmeBadge(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	badge := "https://img.shields.io/badge/Graal%20Native%20SDK-v" + Version + "-yellow"
	if !strings.Contains(string(readme), badge) {
		t.Errorf("README.md has no badge %s", badge)
	}
}
