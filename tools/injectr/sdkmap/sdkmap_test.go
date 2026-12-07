// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdkmap

import (
	"flag"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-provider-aws/tools/injectr/model"
)

// Fixture roots shaped like the provider repository. See their README files.
const (
	testdataRoot   = "testdata"
	invariantsRoot = "testdata/invariants"
)

var update = flag.Bool("update", false, "update the golden files in each fixture root's golden directory")
var testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestLoadInvalidRoot(t *testing.T) {
	t.Parallel()

	root := filepath.Join(testdataRoot, "nonexistent")

	if _, err := load(root, testLogger); err == nil {
		t.Errorf("load(%q) succeeded, want error", root)
	}
}

// TestMapPackages compares each fixture service package's output with <root>/golden/<pkg>.json.
func TestMapPackages(t *testing.T) {
	t.Parallel()

	t.Run("mocks", func(t *testing.T) {
		t.Parallel()

		testMapPackages(t, testdataRoot, map[string]string{
			"build constraints":          "mockbuildconstraints",
			"package exporting a finder": "mockcrossservice",
			"CRUD":                       "mockcrud",
			"CustomizeDiff":              "mockcustomizediff",
			"data sources":               "mockdatasource",
			"Framework resources":        "mockframework",
			"Framework data sources":     "mockframeworkdatasource",
			"function references":        "mockfuncrefs",
			"importers":                  "mockimport",
			"interface dispatch":         "mockinterface",
			"struct fields":              "mockstructfield",
			"shared tag handlers branch on resource type": "mocktags",
			"generated tags":                        "mocktagsgen",
			"generated UpdateTags only":             "mocktagsupdateonly",
			"tagged without ListTags or UpdateTags": "mocktagsnohandlers",
			"unanalyzed functions":                  "mockunanalyzed",
		})
	})

	t.Run("invariants", func(t *testing.T) {
		t.Parallel()

		testMapPackages(t, invariantsRoot, map[string]string{
			"annotation formats":                       "annotations",
			"CustomizeDiff combinators":                "customizediff",
			"methods promoted through embedded fields": "embedding",
			"factory return values and importers":      "factories",
			"@Tags annotations":                        "tagsannotations",
			"tag handler switches resolved":            "tagsswitch",
			"tag handler switches not resolved":        "tagsswitchunresolved",
		})
	})
}

// testMapPackages runs TestMapPackages for root. testCases maps test names to service packages, and
// must cover every service package and golden file.
func testMapPackages(t *testing.T, root string, testCases map[string]string) {
	t.Helper()

	a, err := load(root, testLogger)
	if err != nil {
		t.Fatalf("load(%q): %s", root, err)
	}
	goldenDir := filepath.Join(root, "golden")

	tested := make(map[string]bool)
	for _, pkg := range testCases {
		tested[pkg] = true
	}
	for _, pkg := range a.servicePackages() {
		if !tested[pkg.name] {
			t.Errorf("no test case for service package %s", pkg.name)
		}
	}
	goldenFiles, err := filepath.Glob(filepath.Join(goldenDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, goldenFile := range goldenFiles {
		if !tested[strings.TrimSuffix(filepath.Base(goldenFile), ".json")] {
			t.Errorf("no test case for golden file %s", goldenFile)
		}
	}

	for name, pkgName := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			a, err := load(root, testLogger)
			if err != nil {
				t.Fatalf("load(%q): %s", root, err)
			}
			pkg, ok := a.services[servicePathPrefix+pkgName]
			if !ok {
				t.Fatalf("service package %s not loaded", pkgName)
			}

			m := a.mapPackages([]*servicePackage{pkg})
			if a.locationErr != nil {
				t.Fatal(a.locationErr)
			}

			// Order isn't asserted.
			slices.SortFunc(m.Resources, func(x, y model.Resource) int {
				return strings.Compare(x.ResourceType, y.ResourceType)
			})
			slices.SortFunc(m.DataSources, func(x, y model.DataSource) int {
				return strings.Compare(x.DataSourceType, y.DataSourceType)
			})
			got, err := m.Encode()
			if err != nil {
				t.Fatal(err)
			}

			goldenFile := filepath.Join(goldenDir, pkgName+".json")
			if *update {
				if err := os.WriteFile(goldenFile, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			want, err := os.ReadFile(goldenFile)
			if err != nil {
				t.Fatalf("reading golden file: %s; to create it, run go test -run TestMapPackages -update", err)
			}
			if line, gotLine, wantLine, ok := firstDifference(got, want); ok {
				t.Errorf("mapPackages(%s) differs from %s at line %d:\n got: %s\nwant: %s\nIf the change is intended, run go test -run TestMapPackages -update", pkgName, goldenFile, line, gotLine, wantLine)
			}
		})
	}
}

// firstDifference returns the first line, numbered from 1, at which got and want differ, and that
// line of each. ok is false if they are equal.
func firstDifference(got, want []byte) (line int, gotLine, wantLine string, ok bool) {
	gotLines, wantLines := strings.Split(string(got), "\n"), strings.Split(string(want), "\n")
	lineAt := func(lines []string, i int) string {
		if i < len(lines) {
			return lines[i]
		}
		return "(end of file)"
	}

	for i := range max(len(gotLines), len(wantLines)) {
		if g, w := lineAt(gotLines, i), lineAt(wantLines, i); g != w {
			return i + 1, g, w, true
		}
	}
	return 0, "", "", false
}
