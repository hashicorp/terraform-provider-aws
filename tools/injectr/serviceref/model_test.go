// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package serviceref

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const realServiceDataDir = "../service-data"

func TestLoadServiceRefsErrors(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	files := map[string]string{
		"good.json":   `{"Name": "good"}`,
		"bad.json":    `{`,
		"noname.json": `{}`,
		"ignored.txt": `not json`,
		"dupe-a.json": `{"Name": "dupe"}`,
		"dupe-b.json": `{"Name": "dupe"}`,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	refs, err := LoadServiceRefs(dir)
	if err == nil {
		t.Fatal("expected error")
	}
	// Valid files still load alongside the errors.
	if got, want := slices.Sorted(maps.Keys(refs)), []string{"dupe", "good"}; !slices.Equal(got, want) {
		t.Errorf("services = %v, want %v", got, want)
	}

	if _, err := LoadServiceRefs(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected error for missing dir")
	}
}

func BenchmarkLoadServiceRefs(b *testing.B) {
	skipWithoutRealData(b)

	for b.Loop() {
		if _, err := LoadServiceRefs(realServiceDataDir); err != nil {
			b.Fatal(err)
		}
	}
}

// skipWithoutRealData skips tb unless the tool has been run, so that the real
// service-data exists.
func skipWithoutRealData(tb testing.TB) {
	tb.Helper()

	if _, err := os.Stat(realServiceDataDir); err != nil {
		tb.Skipf("%s not found; run the tool first", realServiceDataDir)
	}
}
