// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package injectr

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// sdkmapGoldenDirs holds the golden files of each MapSDKCalls fixture root.
var sdkmapGoldenDirs = []string{
	filepath.Join(mocksRoot, "golden"),
	filepath.Join(invariantsRoot, "golden"),
}

// permissionsMapFiles returns the MapSDKCalls golden test outputs and the
// permissions test fixtures, plus the real permissions_map.json if it exists.
func permissionsMapFiles(t *testing.T) []string {
	t.Helper()

	var paths []string
	for _, dir := range sdkmapGoldenDirs {
		golden, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		if len(golden) == 0 {
			t.Fatalf("no MapSDKCalls golden files in %s", dir)
		}
		paths = append(paths, golden...)
	}
	paths = append(paths, testSDKMapFile, testPermissionsMapFile)
	if _, err := os.Stat(realPermissionsMapFile); err == nil {
		paths = append(paths, realPermissionsMapFile)
	}

	return paths
}

// TestPermissionsMapRoundTrip checks that a file read and written back without changes
// is identical.
func TestPermissionsMapRoundTrip(t *testing.T) {
	t.Parallel()

	for _, path := range permissionsMapFiles(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()

			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			m, err := LoadPermissionsMap(path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := m.Encode()
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(got, want) {
				t.Error("re-encoded map differs from the original")
			}
		})
	}
}
