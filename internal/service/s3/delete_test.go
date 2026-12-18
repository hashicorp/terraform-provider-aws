// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package s3_test

import (
	"cmp"
	"encoding/xml"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfs3 "github.com/hashicorp/terraform-provider-aws/internal/service/s3"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// AWS_REGION=us-west-2 go test -v ./internal/service/s3 -run=TestEmptyBucket -b ewbankkit-test-empty-bucket-001 -f

var bucket = flag.String("b", "", names.AttrBucket)
var force = flag.Bool("f", false, "force")

func TestEmptyBucket(t *testing.T) {
	t.Parallel()

	ctx := acctest.Context(t)

	if *bucket == "" {
		t.Skip("bucket not specified")
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		t.Fatalf("error loading default SDK config: %s", err)
	}

	client := s3.NewFromConfig(cfg)
	n, err := tfs3.EmptyBucket(ctx, client, *bucket, *force)

	if err != nil {
		t.Fatalf("error emptying S3 bucket (%s): %s", *bucket, err)
	}

	t.Logf("%d S3 objects deleted", n)
}

func TestDeleteAllObjectVersions(t *testing.T) {
	t.Parallel()

	ctx := acctest.Context(t)

	if *bucket == "" {
		t.Skip("bucket not specified")
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		t.Fatalf("error loading default SDK config: %s", err)
	}

	client := s3.NewFromConfig(cfg)
	n, err := tfs3.DeleteAllObjectVersions(ctx, client, *bucket, "", *force, false)

	if err != nil {
		t.Fatalf("error emptying S3 bucket (%s): %s", *bucket, err)
	}

	t.Logf("%d S3 objects deleted", n)
}

func TestEmptyBucket_urlEncodedKeyMarker(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		keyFormat string
	}{
		"unencoded": {
			keyFormat: "part-1/k%02d.txt",
		},
		// The encoded marker sorts before the key: the same page is listed again.
		"equals sign": {
			keyFormat: "part=1/k%02d.txt",
		},
		// The encoded marker sorts after the key: the remaining keys are skipped.
		"space": {
			keyFormat: "part 1/k%02d.txt",
		},
		"percent sign": {
			keyFormat: "part%%3D1/k%02d.txt",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := acctest.Context(t)

			// Each key has one object version and one delete marker.
			var versions []bucketVersion
			for i := range 10 {
				key := fmt.Sprintf(testCase.keyFormat, i)
				versions = append(versions,
					bucketVersion{key: key, versionID: "1", deleteMarker: true},
					bucketVersion{key: key, versionID: "2"},
				)
			}
			server := &versionedBucketServer{pageSize: 3, versions: versions}
			ts := httptest.NewServer(server)
			defer ts.Close()

			client := s3.New(s3.Options{
				BaseEndpoint:     aws.String(ts.URL),
				Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
				Region:           "us-west-2", //lintignore:AWSAT003
				RetryMaxAttempts: 1,
				UsePathStyle:     true,
			})

			n, err := tfs3.EmptyBucket(ctx, client, "test-bucket", false)
			if err != nil {
				t.Fatalf("emptying S3 bucket: %s", err)
			}

			if got, want := n, int64(len(versions)); got != want {
				t.Errorf("deleted = %d, want %d", got, want)
			}
			if got := server.remaining(); got != 0 {
				t.Errorf("remaining = %d, want 0", got)
			}
		})
	}
}

type bucketVersion struct {
	key          string
	versionID    string
	deleteMarker bool
}

// versionedBucketServer implements enough of the S3 API to list and delete the object versions in a single bucket.
// As S3 does, it URL-encodes keys and key markers in responses, and treats the key marker in a request as a literal key.
type versionedBucketServer struct {
	pageSize int

	mu       sync.Mutex
	nList    int
	versions []bucketVersion // Ordered by key, then version ID.
}

func (s *versionedBucketServer) remaining() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.versions)
}

func (s *versionedBucketServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	query := r.URL.Query()
	switch {
	case r.Method == http.MethodGet && query.Has("versions"):
		s.listObjectVersions(w, query)
	case r.Method == http.MethodPost && query.Has("delete"):
		s.deleteObjects(w, r)
	default:
		http.Error(w, "unexpected request", http.StatusNotImplemented)
	}
}

func (s *versionedBucketServer) listObjectVersions(w http.ResponseWriter, query url.Values) {
	// Fail, rather than hang, if the caller doesn't advance through the pages.
	if s.nList++; s.nList > 100 {
		http.Error(w, "too many ListObjectVersions requests", http.StatusBadRequest)
		return
	}

	type entry struct {
		Key       string
		VersionId string
	}
	var output struct {
		XMLName             xml.Name `xml:"ListVersionsResult"`
		EncodingType        string
		IsTruncated         bool
		NextKeyMarker       string  `xml:",omitempty"`
		NextVersionIdMarker string  `xml:",omitempty"`
		Version             []entry `xml:"Version"`
		DeleteMarker        []entry `xml:"DeleteMarker"`
	}
	output.EncodingType = query.Get("encoding-type")

	encode := func(key string) string {
		if output.EncodingType != "url" {
			return key
		}
		return strings.ReplaceAll(url.QueryEscape(key), "%2F", "/")
	}

	keyMarker, versionIDMarker := query.Get("key-marker"), query.Get("version-id-marker")
	var n int
	for _, v := range s.versions {
		if cmp.Or(strings.Compare(v.key, keyMarker), strings.Compare(v.versionID, versionIDMarker)) <= 0 {
			continue
		}
		if n == s.pageSize {
			output.IsTruncated = true
			break
		}
		n++

		e := entry{Key: encode(v.key), VersionId: v.versionID}
		if v.deleteMarker {
			output.DeleteMarker = append(output.DeleteMarker, e)
		} else {
			output.Version = append(output.Version, e)
		}
		output.NextKeyMarker, output.NextVersionIdMarker = e.Key, e.VersionId
	}
	if !output.IsTruncated {
		output.NextKeyMarker, output.NextVersionIdMarker = "", ""
	}

	writeXML(w, output)
}

func (s *versionedBucketServer) deleteObjects(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Object []struct {
			Key       string
			VersionId string
		}
	}
	if err := xml.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for _, v := range input.Object {
		s.versions = slices.DeleteFunc(s.versions, func(e bucketVersion) bool {
			return e.key == v.Key && e.versionID == v.VersionId
		})
	}

	writeXML(w, struct {
		XMLName xml.Name `xml:"DeleteResult"`
	}{})
}

func writeXML(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/xml")
	if err := xml.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
