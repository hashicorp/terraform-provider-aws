// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package injectr

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

const (
	testServiceDataDir     = "testdata/serviceref/service-data"
	testSDKMapFile         = "testdata/permissions/sdkmap_input.json"
	testPermissionsMapFile = "testdata/permissions/permissions_map.json"
)

// TestGeneratePermissionsMap compares the output for the test fixtures to
// testdata/permissions/permissions_map.json. Run with -update to regenerate
// it, then review the diff. It runs twice, to check a rerun doesn't accumulate
// unresolved calls.
func TestGeneratePermissionsMap(t *testing.T) { //nolint:paralleltest // -update rewrites testPermissionsMapFile, which parallel tests read
	m, err := LoadPermissionsMap(testSDKMapFile)
	if err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(t.TempDir(), "permissions_map.json")
	for run := range 2 {
		if err := GeneratePermissionsMap(testServiceDataDir, m, out, testLogger); err != nil {
			t.Fatal(err)
		}

		got, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}

		if *update {
			if err := os.WriteFile(testPermissionsMapFile, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}

		want, err := os.ReadFile(testPermissionsMapFile)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("run %d: output differs from %s; run with -update and review the diff\n%s", run+1, testPermissionsMapFile, got)
		}
	}
}

func TestAddPermissionsStats(t *testing.T) {
	t.Parallel()

	refs, err := LoadServiceRefs(testServiceDataDir)
	if err != nil {
		t.Fatal(err)
	}
	m, err := LoadPermissionsMap(testSDKMapFile)
	if err != nil {
		t.Fatal(err)
	}

	stats := AddPermissions(m, NewOperationIndex(refs))

	if got, want := stats.FuncRefs, 26; got != want {
		t.Errorf("FuncRefs = %d, want %d", got, want)
	}
	if got, want := stats.SDKCalls, 37; got != want {
		t.Errorf("SDKCalls = %d, want %d", got, want)
	}
	if got, want := stats.Resolved, 32; got != want {
		t.Errorf("Resolved = %d, want %d", got, want)
	}
	wantUnresolved := map[string]map[UnresolvedReason]int{
		"s3":        {reasonNoIAMActions: 1, reasonOperationNotFound: 1, reasonServiceHasNoOperations: 0},
		"evidently": {reasonNoIAMActions: 0, reasonOperationNotFound: 0, reasonServiceHasNoOperations: 1},
		"qldb":      {reasonNoIAMActions: 0, reasonOperationNotFound: 0, reasonServiceHasNoOperations: 1},
		"nonboto3":  {reasonNoIAMActions: 0, reasonOperationNotFound: 0, reasonServiceHasNoOperations: 1},
	}
	if len(stats.UnresolvedByPackage) != len(wantUnresolved) {
		t.Errorf("UnresolvedByPackage = %v, want %v", stats.UnresolvedByPackage, wantUnresolved)
	}
	for pkg, want := range wantUnresolved {
		if got := stats.UnresolvedByPackage[pkg]; !maps.Equal(got, want) {
			t.Errorf("UnresolvedByPackage[%s] = %v, want %v", pkg, got, want)
		}
	}
}

func BenchmarkAddPermissions(b *testing.B) {
	skipWithoutRealData(b, realServiceDataDir, realPermissionsMapFile)

	refs, err := LoadServiceRefs(realServiceDataDir)
	if err != nil {
		b.Fatal(err)
	}
	index := NewOperationIndex(refs)
	m, err := LoadPermissionsMap(realPermissionsMapFile)
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		AddPermissions(m, index)
	}
}

// BenchmarkGeneratePermissionsMap measures a full run on the real data,
// excluding the network sync.
func BenchmarkGeneratePermissionsMap(b *testing.B) {
	skipWithoutRealData(b, realServiceDataDir, realPermissionsMapFile)

	m, err := LoadPermissionsMap(realPermissionsMapFile)
	if err != nil {
		b.Fatal(err)
	}

	out := filepath.Join(b.TempDir(), "permissions_map.json")
	for b.Loop() {
		err := GeneratePermissionsMap(realServiceDataDir, m, out, testLogger)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// TestBoto3ClientAliasesExist catches aliases made stale by service reference
// data changes.
func TestBoto3ClientAliasesExist(t *testing.T) {
	t.Parallel()
	skipWithoutRealData(t, realServiceDataDir, realPermissionsMapFile)

	refs, err := LoadServiceRefs(realServiceDataDir)
	if err != nil {
		t.Fatal(err)
	}
	idx := NewOperationIndex(refs)

	for goSDKPackage, alias := range boto3ClientAliases {
		if _, ok := idx.clients[normalizeClient(alias)]; !ok {
			t.Errorf("alias %s -> %s: no operations for client %q", goSDKPackage, alias, alias)
		}
	}
}

func BenchmarkNewOperationIndex(b *testing.B) {
	skipWithoutRealData(b, realServiceDataDir, realPermissionsMapFile)

	refs, err := LoadServiceRefs(realServiceDataDir)
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		NewOperationIndex(refs)
	}
}
