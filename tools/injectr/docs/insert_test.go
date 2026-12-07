// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package docs

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-provider-aws/tools/injectr/model"
)

var update = flag.Bool("update", false, "update the golden directories in "+goldenDir)
var testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

const (
	testPermissionsMapFile = "../permissions/testdata/permissions_map.json"

	// A repository root per test case, before and after insertion.
	inputDir  = "testdata/input"
	goldenDir = "testdata/golden"

	resourceBucket   = "website/docs/r/test_bucket.html.markdown"
	dataSourceBucket = "website/docs/d/test_bucket.html.markdown"
	partition        = "website/docs/d/test_partition.html.markdown"
)

// TestInsertIAMPermissions inserts into a copy of testdata/input/<case> and
// compares it with testdata/golden/<case>. A missing directory is empty.
func TestInsertIAMPermissions(t *testing.T) {
	t.Parallel()

	// Test case names are directory names.
	testCases := map[string]InsertOptions{
		"all":                          {All: true},
		"dry-run":                      {All: true, DryRun: true},
		"file":                         {Files: []string{"./" + dataSourceBucket}},
		"service":                      {Services: []string{"s3"}},
		"file-and-service":             {Files: []string{resourceBucket}, Services: []string{"s3"}},
		"no-trailing-newline":          {Files: []string{resourceBucket}},
		"trailing-blank-lines":         {Files: []string{resourceBucket}},
		"stale-section-before-another": {Files: []string{resourceBucket}},
		"duplicate-sections":           {Files: []string{resourceBucket}},
		"heading-in-code-block":        {Files: []string{resourceBucket}},
		"section-removed":              {Files: []string{partition}},
		"no-permissions":               {Files: []string{partition}},
		"missing-doc":                  {Files: []string{resourceBucket}},
	}

	// Every input and golden directory must have a test case.
	for _, dir := range []string{inputDir, goldenDir} {
		entries, err := os.ReadDir(dir)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		for _, e := range entries {
			if _, ok := testCases[e.Name()]; !ok {
				t.Errorf("no test case for %s", filepath.Join(dir, e.Name()))
			}
		}
	}

	for name, opts := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opts.Root = copyRoot(t, filepath.Join(inputDir, name))
			if err := InsertIAMPermissions(loadTestPermissionsMap(t), opts, testLogger, io.Discard); err != nil {
				t.Fatal(err)
			}
			got := readTree(t, opts.Root)

			golden := filepath.Join(goldenDir, name)
			if *update {
				if err := os.RemoveAll(golden); err != nil {
					t.Fatal(err)
				}
				for path, content := range got {
					writeFile(t, filepath.Join(golden, path), content)
				}
				return
			}

			want := readTree(t, golden)
			for _, path := range slices.Sorted(maps.Keys(got)) {
				if w, ok := want[path]; !ok {
					t.Errorf("%s: unexpected file", path)
				} else if got[path] != w {
					t.Errorf("%s:\n%s\nwant:\n%s", path, got[path], w)
				}
			}
			for path := range want {
				if _, ok := got[path]; !ok {
					t.Errorf("%s: missing file", path)
				}
			}
			if t.Failed() {
				t.Logf("if the change is intended, run go test -run TestInsertIAMPermissions -update and review the diff of %s", golden)
			}
		})
	}
}

// TestInsertIAMPermissionsOutput checks the dry-run summary and diagnostic logs.
func TestInsertIAMPermissionsOutput(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		root       string // copied, and the copy set as opts.Root
		opts       InsertOptions
		wantLog    string
		wantOutput string
	}{
		"inserted, no permissions, and no doc file": {
			root: filepath.Join(inputDir, "all"),
			opts: InsertOptions{All: true},
			wantLog: `level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_bucket.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_lb.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_queue.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_permission_set.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/d/test_bucket.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/d/test_queue.html.markdown
level=DEBUG msg="Docs: inserted: 6, no doc file: 1, no permissions: 1"
`,
		},
		"dry run": {
			root: filepath.Join(inputDir, "all"),
			opts: InsertOptions{All: true, DryRun: true},
			wantLog: `level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_bucket.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_lb.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_queue.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_permission_set.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/d/test_bucket.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/d/test_queue.html.markdown
`,
			wantOutput: "Docs (dry run): inserted: 6, no doc file: 1, no permissions: 1\n",
		},
		"dry run without selection": {
			root:       filepath.Join(inputDir, "all"),
			opts:       InsertOptions{DryRun: true},
			wantOutput: "Docs (dry run): no documentation selected\n",
		},
		// Already up to date.
		"unchanged": {
			root: filepath.Join(goldenDir, "all"),
			opts: InsertOptions{All: true},
			wantLog: `level=DEBUG msg="Docs: no doc file: 1, no permissions: 1, unchanged: 6"
`,
		},
		"updated": {
			root: filepath.Join(inputDir, "stale-section-before-another"),
			opts: InsertOptions{Files: []string{resourceBucket}},
			wantLog: `level=DEBUG msg="Documentation change" result=updated path=website/docs/r/test_bucket.html.markdown
level=DEBUG msg="Docs: updated: 1"
`,
		},
		"removed": {
			root: filepath.Join(inputDir, "section-removed"),
			opts: InsertOptions{Files: []string{partition}},
			wantLog: `level=DEBUG msg="Documentation change" result=removed path=website/docs/d/test_partition.html.markdown
level=DEBUG msg="Docs: removed: 1"
`,
		},
		"doc selected by file and service once": {
			root: filepath.Join(inputDir, "file-and-service"),
			opts: InsertOptions{Files: []string{resourceBucket}, Services: []string{"s3"}},
			wantLog: `level=DEBUG msg="Documentation change" result=inserted path=website/docs/r/test_bucket.html.markdown
level=DEBUG msg="Documentation change" result=inserted path=website/docs/d/test_bucket.html.markdown
level=DEBUG msg="Docs: inserted: 2"
`,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opts := tc.opts
			opts.Root = copyRoot(t, tc.root)
			m := loadTestPermissionsMap(t)
			var logs, output bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{
				Level: slog.LevelDebug,
				ReplaceAttr: func(_ []string, attr slog.Attr) slog.Attr {
					if attr.Key == slog.TimeKey {
						return slog.Attr{}
					}
					return attr
				},
			}))
			if err := InsertIAMPermissions(m, opts, logger, &output); err != nil {
				t.Fatal(err)
			}
			if got := output.String(); got != tc.wantOutput {
				t.Errorf("summary = %q, want %q", got, tc.wantOutput)
			}
			if got := logs.String(); got != tc.wantLog {
				t.Errorf("logs = %q, want %q", got, tc.wantLog)
			}
		})
	}
}

// TestInsertIAMPermissionsRerun checks that inserting again changes nothing.
func TestInsertIAMPermissionsRerun(t *testing.T) {
	t.Parallel()

	m := loadTestPermissionsMap(t)
	opts := InsertOptions{Root: copyRoot(t, filepath.Join(inputDir, "all")), All: true}

	if err := InsertIAMPermissions(m, opts, testLogger, io.Discard); err != nil {
		t.Fatal(err)
	}
	first := readTree(t, opts.Root)
	if err := InsertIAMPermissions(m, opts, testLogger, io.Discard); err != nil {
		t.Fatal(err)
	}

	if second := readTree(t, opts.Root); !maps.Equal(second, first) {
		t.Error("second run changed the docs")
	}
}

func TestInsertIAMPermissionsErrors(t *testing.T) {
	t.Parallel()

	testCases := map[string]InsertOptions{
		"unknown file":    {Files: []string{"website/docs/r/nope.html.markdown"}},
		"unknown service": {Services: []string{"nope"}},
	}

	for name, opts := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			opts.Root = t.TempDir()
			if err := InsertIAMPermissions(loadTestPermissionsMap(t), opts, testLogger, io.Discard); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestInsertIAMPermissionsSummaryWriteError(t *testing.T) {
	t.Parallel()

	want := errors.New("write failed")
	opts := InsertOptions{Root: t.TempDir(), DryRun: true}
	err := InsertIAMPermissions(loadTestPermissionsMap(t), opts, testLogger, errorWriter{err: want})
	if !errors.Is(err, want) {
		t.Errorf("error = %v, want %v", err, want)
	}
}

type errorWriter struct{ err error }

func (w errorWriter) Write([]byte) (int, error) { return 0, w.err }

func loadTestPermissionsMap(t *testing.T) *model.Map {
	t.Helper()

	m, err := model.Load(testPermissionsMapFile)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// copyRoot copies dir, which may be missing, to a temporary directory.
func copyRoot(t *testing.T, dir string) string {
	t.Helper()

	root := t.TempDir()
	for path, content := range readTree(t, dir) {
		writeFile(t, filepath.Join(root, path), content)
	}
	return root
}

// readTree returns each file's contents under dir, which may be missing, by
// slash-separated relative path.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()

	files := make(map[string]string)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return files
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
