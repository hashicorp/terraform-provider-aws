// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package injectr

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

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
	skipWithoutRealData(b, realServiceDataDir)

	for b.Loop() {
		if _, err := LoadServiceRefs(realServiceDataDir); err != nil {
			b.Fatal(err)
		}
	}
}

// useServer starts an HTTPS test server serving responses, keyed by path, and
// points httpClient at it for the rest of the test. "HOST" in a response body
// is replaced with the server's host. It also returns the sorted paths
// requested so far. Tests using it must not run in parallel.
func useServer(t *testing.T, timeout time.Duration, responses map[string]response) (*httptest.Server, func() []string) {
	t.Helper()

	var (
		mu        sync.Mutex
		requested []string
	)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requested = append(requested, r.URL.Path)
		mu.Unlock()

		resp, ok := responses[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(resp.status)
		if _, err := fmt.Fprint(w, strings.ReplaceAll(resp.body, "HOST", r.Host)); err != nil {
			t.Errorf("writing response: %s", err)
		}
	}))
	t.Cleanup(srv.Close)
	useClient(t, srv.Client(), timeout)

	return srv, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Sorted(slices.Values(requested))
	}
}

// useClient points httpClient at client, with timeout, for the rest of the test.
func useClient(t *testing.T, client *http.Client, timeout time.Duration) {
	t.Helper()

	client.Timeout = timeout
	old := httpClient
	httpClient = client
	t.Cleanup(func() { httpClient = old })
}

type response struct {
	status int
	body   string
}

func ok(body string) response { return response{http.StatusOK, body} }

func TestValidateServiceURL(t *testing.T) {
	t.Parallel()

	const httpsURL = "https://servicereference.us-east-1.amazonaws.com/v1/s3/s3.json"

	testCases := map[string]struct {
		su      ServiceURL
		wantErr bool
	}{
		"valid":                {su: ServiceURL{Service: "s3", URL: httpsURL}},
		"valid with dash":      {su: ServiceURL{Service: "s3-object-lambda", URL: httpsURL}},
		"empty name":           {su: ServiceURL{URL: httpsURL}, wantErr: true},
		"dot":                  {su: ServiceURL{Service: ".", URL: httpsURL}, wantErr: true},
		"dot dot":              {su: ServiceURL{Service: "..", URL: httpsURL}, wantErr: true},
		"traversal":            {su: ServiceURL{Service: "../../../sdkmap", URL: httpsURL}, wantErr: true},
		"slash":                {su: ServiceURL{Service: "a/b", URL: httpsURL}, wantErr: true},
		"backslash":            {su: ServiceURL{Service: `a\b`, URL: httpsURL}, wantErr: true},
		"hidden file":          {su: ServiceURL{Service: ".s3", URL: httpsURL}, wantErr: true},
		"http URL":             {su: ServiceURL{Service: "s3", URL: "http://servicereference.us-east-1.amazonaws.com/"}, wantErr: true},
		"missing URL":          {su: ServiceURL{Service: "s3"}, wantErr: true},
		"unparseable URL":      {su: ServiceURL{Service: "s3", URL: "https://%zz"}, wantErr: true},
		"name with dot inside": {su: ServiceURL{Service: "a.b", URL: httpsURL}},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := validateServiceURL(tc.su); (err != nil) != tc.wantErr {
				t.Errorf("err = %v, wantErr %t", err, tc.wantErr)
			}
		})
	}
}

// TestGetServiceRefTraversal checks GetServiceRef's own name validation, which
// SyncServiceRefs can't reach.
func TestGetServiceRefTraversal(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	dir := filepath.Join(root, "service-data")

	if err := GetServiceRef(ServiceURL{Service: "../escape", URL: "https://example.com/escape.json"}, dir, testLogger); err == nil {
		t.Fatal("expected error")
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Errorf("wrote %d entries, want none", len(entries))
	}
}

func TestFetchTimeout(t *testing.T) { //nolint:paralleltest // useClient replaces the package-level httpClient
	stall := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Send the headers and part of the body, then stall until the test ends.
		// Returning on r.Context() races: the client's TLS close_notify cancels
		// it, and the body could then end cleanly before the client closes.
		w.WriteHeader(http.StatusOK)
		if _, err := fmt.Fprint(w, "["); err != nil {
			t.Errorf("writing response: %s", err)
		}
		w.(http.Flusher).Flush()
		<-stall
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(stall) })
	useClient(t, srv.Client(), 100*time.Millisecond)

	start := time.Now()
	if _, err := fetch(srv.URL); err == nil {
		t.Fatal("expected timeout error")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("fetch took %s, want it to time out", elapsed)
	}
}

func TestSyncServiceRefs(t *testing.T) { //nolint:paralleltest // useServer replaces the package-level httpClient
	const (
		s3Old = `{"Name": "s3", "Version": "old"}`
		s3New = `{"Name": "s3", "Version": "new"}`
		sqs   = `{"Name": "sqs"}`

		// cachedIndex lists s3 and sqs, both modified at 1.
		cachedIndex = `{"s3": {"service": "s3", "url": "https://HOST/s3.json", "modified": 1}, "sqs": {"service": "sqs", "url": "https://HOST/sqs.json", "modified": 1}}`
		s3Cached    = `{"s3": {"service": "s3", "url": "https://HOST/s3.json", "modified": 1}}`
	)
	entry := func(service string, modified int) ServiceURL {
		return ServiceURL{Service: service, URL: "https://HOST/" + service + ".json", Modified: modified}
	}
	remoteIndex := func(entries ...ServiceURL) string {
		var b strings.Builder
		b.WriteString("[")
		for i, su := range entries {
			if i > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, `{"service": %q, "url": %q, "modified": %d}`, su.Service, su.URL, su.Modified)
		}
		b.WriteString("]")
		return b.String()
	}

	type testCase struct {
		// Before the sync. An empty index means no index file.
		files map[string]string
		index string
		// Responses for /index and /<service>.json.
		remote map[string]response

		wantErr   bool
		wantFiles map[string]string
		// nil means the index file is unchanged, or still absent.
		wantIndex []ServiceURL
		// Service files requested, sorted.
		wantRequests []string
	}

	testCases := map[string]testCase{
		"first download": {
			remote: map[string]response{
				"/index":    ok(remoteIndex(entry("s3", 1), entry("sqs", 1))),
				"/s3.json":  ok(s3New),
				"/sqs.json": ok(sqs),
			},
			wantFiles:    map[string]string{"s3.json": s3New, "sqs.json": sqs},
			wantIndex:    []ServiceURL{entry("s3", 1), entry("sqs", 1)},
			wantRequests: []string{"/s3.json", "/sqs.json"},
		},
		"cached and unchanged": {
			files:     map[string]string{"s3.json": s3Old},
			index:     s3Cached,
			remote:    map[string]response{"/index": ok(remoteIndex(entry("s3", 1)))},
			wantFiles: map[string]string{"s3.json": s3Old},
			wantIndex: []ServiceURL{entry("s3", 1)},
		},
		"remote newer": {
			files: map[string]string{"s3.json": s3Old},
			index: s3Cached,
			remote: map[string]response{
				"/index":   ok(remoteIndex(entry("s3", 2))),
				"/s3.json": ok(s3New),
			},
			wantFiles:    map[string]string{"s3.json": s3New},
			wantIndex:    []ServiceURL{entry("s3", 2)},
			wantRequests: []string{"/s3.json"},
		},
		"cached file missing": {
			files: map[string]string{"sqs.json": sqs},
			index: cachedIndex,
			remote: map[string]response{
				"/index":   ok(remoteIndex(entry("s3", 1), entry("sqs", 1))),
				"/s3.json": ok(s3New),
			},
			wantFiles:    map[string]string{"s3.json": s3New, "sqs.json": sqs},
			wantIndex:    []ServiceURL{entry("s3", 1), entry("sqs", 1)},
			wantRequests: []string{"/s3.json"},
		},
		"unreadable index": {
			files: map[string]string{"s3.json": s3Old},
			index: "not json",
			remote: map[string]response{
				"/index":   ok(remoteIndex(entry("s3", 1))),
				"/s3.json": ok(s3New),
			},
			wantFiles:    map[string]string{"s3.json": s3New},
			wantIndex:    []ServiceURL{entry("s3", 1)},
			wantRequests: []string{"/s3.json"},
		},
		"failed refresh keeps file and entry": {
			files: map[string]string{"s3.json": s3Old},
			index: s3Cached,
			remote: map[string]response{
				"/index":   ok(remoteIndex(entry("s3", 2))),
				"/s3.json": {http.StatusInternalServerError, s3New},
			},
			wantErr:      true,
			wantFiles:    map[string]string{"s3.json": s3Old},
			wantIndex:    []ServiceURL{entry("s3", 1)},
			wantRequests: []string{"/s3.json"},
		},
		"invalid service reference keeps file and entry": {
			files: map[string]string{"s3.json": s3Old, "sqs.json": sqs},
			index: cachedIndex,
			remote: map[string]response{
				"/index":    ok(remoteIndex(entry("s3", 2), entry("sqs", 2))),
				"/s3.json":  ok(`{`),
				"/sqs.json": ok(`{}`),
			},
			wantErr:      true,
			wantFiles:    map[string]string{"s3.json": s3Old, "sqs.json": sqs},
			wantIndex:    []ServiceURL{entry("s3", 1), entry("sqs", 1)},
			wantRequests: []string{"/s3.json", "/sqs.json"},
		},
		"failed first download": {
			remote: map[string]response{
				"/index":   ok(remoteIndex(entry("s3", 1))),
				"/s3.json": {http.StatusInternalServerError, ""},
			},
			wantErr:      true,
			wantFiles:    map[string]string{},
			wantIndex:    []ServiceURL{},
			wantRequests: []string{"/s3.json"},
		},
		"service removed": {
			files:     map[string]string{"s3.json": s3Old, "sqs.json": sqs, "notes.txt": "kept"},
			index:     cachedIndex,
			remote:    map[string]response{"/index": ok(remoteIndex(entry("s3", 1)))},
			wantFiles: map[string]string{"s3.json": s3Old, "notes.txt": "kept"},
			wantIndex: []ServiceURL{entry("s3", 1)},
		},
	}

	// A bad index must not prune the cached files or replace the index.
	for name, body := range map[string]string{
		"error":     "",
		"empty":     `[]`,
		"null":      `null`,
		"malformed": `[`,
		"traversal": `[{"service": "../../../sdkmap", "url": "https://HOST/x.json", "modified": 1}]`,
		"HTTP URL":  `[{"service": "s3", "url": "http://HOST/s3.json", "modified": 1}]`,
	} {
		index := ok(body)
		if name == "error" {
			index = response{http.StatusInternalServerError, `[]`}
		}
		testCases["bad index keeps cache: "+name] = testCase{
			files:     map[string]string{"s3.json": s3Old},
			index:     s3Cached,
			remote:    map[string]response{"/index": index},
			wantErr:   true,
			wantFiles: map[string]string{"s3.json": s3Old},
		}
	}

	for name, tc := range testCases { //nolint:paralleltest // useServer replaces the package-level httpClient
		t.Run(name, func(t *testing.T) {
			srv, requested := useServer(t, 5*time.Second, tc.remote)
			host := strings.TrimPrefix(srv.URL, "https://")

			dir := filepath.Join(t.TempDir(), "service-data")
			indexDir := t.TempDir()
			indexPath := filepath.Join(indexDir, "service-urls-cache.json")
			for name, content := range tc.files {
				writeFile(t, filepath.Join(dir, name), content)
			}
			if tc.index != "" {
				writeFile(t, indexPath, strings.ReplaceAll(tc.index, "HOST", host))
			}

			err := syncServiceRefs(srv.URL+"/index", dir, indexPath, testLogger)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %t", err, tc.wantErr)
			}

			// Also checks no temporary file is left behind.
			if got := readDir(t, dir); !maps.Equal(got, tc.wantFiles) {
				t.Errorf("service-data = %v, want %v", got, tc.wantFiles)
			}

			if tc.wantIndex == nil {
				var want map[string]string
				if tc.index != "" {
					want = map[string]string{"service-urls-cache.json": strings.ReplaceAll(tc.index, "HOST", host)}
				}
				if got := readDir(t, indexDir); !maps.Equal(got, want) {
					t.Errorf("index directory = %v, want unchanged %v", got, want)
				}
			} else {
				index, err := LoadServiceIndex(indexPath)
				if err != nil {
					t.Fatal(err)
				}
				want := make(map[string]ServiceURL)
				for _, su := range tc.wantIndex {
					su.URL = strings.ReplaceAll(su.URL, "HOST", host)
					want[su.Service] = su
				}
				if !maps.Equal(index, want) {
					t.Errorf("index = %v, want %v", index, want)
				}
				if entries, _ := os.ReadDir(indexDir); len(entries) != 1 {
					t.Errorf("index directory has %d entries, want 1 (temporary file left behind?)", len(entries))
				}
			}

			var gotRequests []string
			for _, path := range requested() {
				if path != "/index" {
					gotRequests = append(gotRequests, path)
				}
			}
			if !slices.Equal(gotRequests, tc.wantRequests) {
				t.Errorf("requested %v, want %v", gotRequests, tc.wantRequests)
			}
		})
	}
}

// readDir returns each file's contents in dir, which may be missing, by name.
func readDir(t *testing.T, dir string) map[string]string {
	t.Helper()

	files := make(map[string]string)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return files
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = string(b)
	}
	return files
}
