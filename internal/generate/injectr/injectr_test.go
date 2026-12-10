// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package injectr

import (
	"flag"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

var (
	update     = flag.Bool("update", false, "update the golden files under testdata")
	testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))
)

// The real data, written by running injectr from the repository root.
const (
	realServiceDataDir     = "../../../tools/injectr/service-data"
	realPermissionsMapFile = "../../../permissions_map.json"
)

// skipWithoutRealData skips tb unless paths, the real data it needs, exist.
func skipWithoutRealData(tb testing.TB, paths ...string) {
	tb.Helper()

	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			tb.Skipf("%s not found; run injectr first", path)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
