// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package model

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const (
	permissionsTestdata    = "../permissions/testdata"
	realPermissionsMapFile = "../../../permissions_map.json"
)

// sdkmapGoldenDirs holds the golden files of each sdkmap fixture root.
var sdkmapGoldenDirs = []string{
	"../sdkmap/testdata/golden",
	"../sdkmap/testdata/invariants/golden",
}

// mapFiles returns sdkmap's golden test outputs and the permissions test
// fixtures, plus the real permissions_map.json if it exists.
func mapFiles(t *testing.T) []string {
	t.Helper()

	var paths []string
	for _, dir := range sdkmapGoldenDirs {
		golden, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		if len(golden) == 0 {
			t.Fatalf("no sdkmap golden files in %s", dir)
		}
		paths = append(paths, golden...)
	}
	paths = append(paths,
		filepath.Join(permissionsTestdata, "sdkmap_input.json"),
		filepath.Join(permissionsTestdata, "permissions_map.json"),
	)
	if _, err := os.Stat(realPermissionsMapFile); err == nil {
		paths = append(paths, realPermissionsMapFile)
	}

	return paths
}

// TestMapRoundTrip checks that a file read and written back without changes
// is identical.
func TestMapRoundTrip(t *testing.T) {
	t.Parallel()

	for _, path := range mapFiles(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()

			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			m, err := Load(path)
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
