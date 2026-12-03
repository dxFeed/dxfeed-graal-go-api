// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package sdk pins the dxFeed Graal Native SDK release that the API is built against.
//
// The package does not use cgo, so the installer command can use it before the native library is installed.
// Updating the SDK means changing Version and Archives here and replacing the headers in internal/native/include.
package sdk

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is the release of the dxFeed Graal Native SDK whose headers are in internal/native/include.
const Version = "3.20.0"

// LibraryName is the name of the native library without the platform prefix and extension,
// as passed to the linker with -l.
const LibraryName = "DxFeedGraalNativeSdk"

// Archive is a release archive of the SDK for one platform.
type Archive struct {
	// Name is the file name of the archive in the SDK release.
	Name string
	// SHA256 is the checksum of the archive, in lower-case hex.
	SHA256 string
}

// Archives maps a Go platform (GOOS/GOARCH) to the SDK archive for it.
var Archives = map[string]Archive{
	"windows/amd64": {"graal-native-sdk-3.20.0-amd64-windows.zip",
		"3b91aaa3f4067c4aabb3f7f2fe8123ded43bf67c10d6364226acbcd7b713fba9"},
	"linux/amd64": {"graal-native-sdk-3.20.0-amd64-linux.zip",
		"e25b24a8255efbbb9d5b46c7dc6fba1d53a177b353301682ad705b46ecae153a"},
	"linux/arm64": {"graal-native-sdk-3.20.0-aarch64-linux.zip",
		"0238ccd3755509d049e5536f3e185fb98926684eab97d64e587f4dd9db40daf2"},
	"darwin/arm64": {"graal-native-sdk-3.20.0-aarch64-osx.zip",
		"6fbf39da2eec26fe78a0e64bd048909da2137873c50ae853494e09725c4be6d2"},
	"darwin/amd64": {"graal-native-sdk-3.20.0-x86_64-osx.zip",
		"0550a81d9d49696bb8c982b7416143a2dd26763fe823cf93606fb9d4776f7deb"},
}

// DownloadURL returns the address of an archive of the pinned SDK release.
func DownloadURL(archive Archive) string {
	return "https://github.com/dxFeed/dxfeed-graal-native-sdk/releases/download/v" + Version + "/" + archive.Name
}

// CheckVersion reports whether a library of the given SDK release can be used with the pinned headers:
// the major and minor versions must be equal, and the patch version must not be older than the pinned one.
func CheckVersion(libraryVersion string) error {
	want, err := parseVersion(Version)
	if err != nil {
		return fmt.Errorf("pinned SDK version %q: %w", Version, err)
	}
	got, err := parseVersion(libraryVersion)
	if err != nil || got[0] != want[0] || got[1] != want[1] || got[2] < want[2] {
		return fmt.Errorf("dxFeed Graal Native SDK %q is loaded, but this API needs %d.%d.x not older than %s; "+
			"install it with: go run github.com/dxfeed/dxfeed-graal-go-api/cmd/install-sdk",
			libraryVersion, want[0], want[1], Version)
	}
	return nil
}

// parseVersion parses "major.minor.patch"; a suffix after the patch number ("3.19.0-SNAPSHOT") is ignored.
func parseVersion(s string) ([3]int, error) {
	var v [3]int
	parts := strings.SplitN(s, ".", 3)
	if len(parts) != 3 {
		return v, fmt.Errorf("not a major.minor.patch version")
	}
	if i := strings.IndexAny(parts[2], "-+"); i >= 0 {
		parts[2] = parts[2][:i]
	}
	for i, p := range parts {
		if p == "" || strings.Trim(p, "0123456789") != "" {
			return v, fmt.Errorf("not a major.minor.patch version")
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return v, fmt.Errorf("not a major.minor.patch version")
		}
		v[i] = n
	}
	return v, nil
}
