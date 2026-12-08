// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package ui_test checks the licenses of the modules linked into the UI samples.
package ui_test

import (
	"os"
	"os/exec"
	"sort"
	"strings"
	"testing"
)

// targets are the platforms whose linked modules the test collects; some modules are linked on one platform only.
var targets = []string{"windows/amd64", "linux/amd64", "linux/arm64", "darwin/arm64"}

// own are the modules of this repository, under its own license.
var own = map[string]bool{
	"github.com/dxfeed/dxfeed-graal-go-api":                true,
	"github.com/dxfeed/dxfeed-graal-go-api/cmd/samples/ui": true,
}

// permissive are the licenses a linked module may have.
var permissive = map[string]bool{
	"Apache-2.0": true, "BSD-2-Clause": true, "BSD-3-Clause": true, "ISC": true, "MIT": true,
	"Unlicense OR BSD-3-Clause": true,
}

// reviewed are the linked modules and their licenses, as their LICENSE files state. A new module, after an update or
// a new import, fails the test until its license is reviewed and added here.
var reviewed = map[string]string{
	"charm.land/bubbles/v2":                 "MIT",
	"charm.land/bubbletea/v2":               "MIT",
	"charm.land/lipgloss/v2":                "MIT",
	"fyne.io/fyne/v2":                       "BSD-3-Clause",
	"fyne.io/systray":                       "Apache-2.0",
	"github.com/BurntSushi/toml":            "MIT",
	"github.com/anthonynsimon/bild":         "MIT",
	"github.com/atotto/clipboard":           "BSD-3-Clause",
	"github.com/charmbracelet/colorprofile": "MIT",
	"github.com/charmbracelet/ultraviolet":  "MIT",
	"github.com/charmbracelet/x/ansi":       "MIT",
	"github.com/charmbracelet/x/term":       "MIT",
	"github.com/charmbracelet/x/termios":    "MIT",
	"github.com/charmbracelet/x/windows":    "MIT",
	"github.com/clipperhouse/displaywidth":  "MIT",
	"github.com/clipperhouse/uax29/v2":      "MIT",
	"github.com/fsnotify/fsnotify":          "BSD-3-Clause",
	"github.com/fyne-io/image":              "BSD-3-Clause",
	"github.com/fyne-io/oksvg":              "BSD-3-Clause",
	"github.com/go-gl/gl":                   "MIT",
	"github.com/go-gl/glfw/v3.4/glfw":       "BSD-3-Clause",
	"github.com/go-text/render":             "Unlicense OR BSD-3-Clause",
	"github.com/go-text/typesetting":        "Unlicense OR BSD-3-Clause",
	"github.com/godbus/dbus/v5":             "BSD-2-Clause",
	"github.com/jeandeaual/go-locale":       "MIT",
	"github.com/jsummers/gobmp":             "MIT",
	"github.com/lucasb-eyer/go-colorful":    "MIT",
	"github.com/mattn/go-runewidth":         "MIT",
	"github.com/nfnt/resize":                "ISC",
	"github.com/muesli/cancelreader":        "MIT",
	"github.com/nicksnyder/go-i18n/v2":      "MIT",
	"github.com/rivo/uniseg":                "MIT",
	"github.com/rymdport/portal":            "Apache-2.0",
	"github.com/srwiley/oksvg":              "BSD-3-Clause",
	"github.com/srwiley/rasterx":            "BSD-3-Clause",
	"github.com/xo/terminfo":                "MIT",
	"github.com/yuin/goldmark":              "MIT",
	"golang.org/x/image":                    "BSD-3-Clause",
	"golang.org/x/net":                      "BSD-3-Clause",
	"golang.org/x/sync":                     "BSD-3-Clause",
	"golang.org/x/sys":                      "BSD-3-Clause",
	"golang.org/x/text":                     "BSD-3-Clause",
}

// linked returns the modules linked into the packages of this module on the platform.
func linked(t *testing.T, target string) []string {
	t.Helper()
	goos, goarch, _ := strings.Cut(target, "/")
	cmd := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "./...")
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=1")
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("go list for %s: %v\n%s", target, err, exit.Stderr)
		}
		t.Fatalf("go list for %s: %v", target, err)
	}
	return strings.Fields(string(out))
}

func TestLicenses(t *testing.T) {
	all := map[string]bool{}
	for _, target := range targets {
		for _, module := range linked(t, target) {
			if own[module] || all[module] {
				continue
			}
			all[module] = true
			if license, ok := reviewed[module]; !ok {
				t.Errorf("%s, linked on %s, is not reviewed: add it with its license", module, target)
			} else if !permissive[license] {
				t.Errorf("%s has license %s, which is not permissive", module, license)
			}
		}
	}
	var stale []string
	for module := range reviewed {
		if !all[module] {
			stale = append(stale, module)
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		t.Errorf("reviewed modules no longer linked, remove them: %v", stale)
	}
}
