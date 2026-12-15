// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package s3_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	tfs3 "github.com/hashicorp/terraform-provider-aws/internal/service/s3"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	testBucketCORSConfigurationBucket = "example-bucket"
	testBucketCORSConfigurationXML    = `<?xml version="1.0" encoding="UTF-8"?>
<CORSConfiguration xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <CORSRule>
    <AllowedHeader>*</AllowedHeader>
    <AllowedMethod>GET</AllowedMethod>
    <AllowedOrigin>https://example.com</AllowedOrigin>
    <ExposeHeader>ETag</ExposeHeader>
    <ID>example</ID>
    <MaxAgeSeconds>5</MaxAgeSeconds>
  </CORSRule>
</CORSConfiguration>`
	testBucketCORSConfigurationNotFoundXML = `<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>NoSuchCORSConfiguration</Code>
  <Message>The CORS configuration does not exist</Message>
</Error>`
)

func TestBucketCORSConfigurationCreateRetriesRead(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		getStatuses  []int
		wantGetCalls int32
	}{
		"not found then found": {
			getStatuses:  []int{http.StatusNotFound, http.StatusOK},
			wantGetCalls: 2,
		},
		"stale response after successful read": {
			getStatuses:  []int{http.StatusOK, http.StatusNotFound, http.StatusOK},
			wantGetCalls: 1,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			meta, putCalls, getCalls := testBucketCORSConfigurationMeta(t, testCase.getStatuses)
			resourceData := testBucketCORSConfigurationResourceData(t)
			resourceData.MarkNewResource()

			diags := tfs3.ResourceBucketCorsConfiguration().CreateWithoutTimeout(ctx, resourceData, meta)
			if diags.HasError() {
				t.Fatalf("creating resource: %v", diags)
			}

			if got := putCalls.Load(); got != 1 {
				t.Errorf("PutBucketCors calls = %d, want 1", got)
			}
			if got := getCalls.Load(); got != testCase.wantGetCalls {
				t.Errorf("GetBucketCors calls = %d, want %d", got, testCase.wantGetCalls)
			}
			if got := resourceData.Id(); got != testBucketCORSConfigurationBucket {
				t.Errorf("resource ID = %q, want %q", got, testBucketCORSConfigurationBucket)
			}

			rules, ok := resourceData.Get("cors_rule").(*schema.Set)
			if !ok || rules.Len() != 1 {
				t.Fatalf("cors_rule = %#v, want one rule", resourceData.Get("cors_rule"))
			}
			rule := rules.List()[0].(map[string]any)
			origins := rule["allowed_origins"].(*schema.Set)
			if !origins.Contains("https://example.com") {
				t.Errorf("allowed_origins = %#v, want https://example.com", origins.List())
			}
		})
	}
}

func TestBucketCORSConfigurationReadExistingResourceNotFound(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	meta, _, getCalls := testBucketCORSConfigurationMeta(t, []int{http.StatusNotFound})
	resourceData := testBucketCORSConfigurationResourceData(t)
	resourceData.SetId(testBucketCORSConfigurationBucket)

	diags := tfs3.ResourceBucketCorsConfiguration().ReadWithoutTimeout(ctx, resourceData, meta)
	if diags.HasError() {
		t.Fatalf("reading resource: %v", diags)
	}

	if got := getCalls.Load(); got != 1 {
		t.Errorf("GetBucketCors calls = %d, want 1", got)
	}
	if got := resourceData.Id(); got != "" {
		t.Errorf("resource ID = %q, want empty", got)
	}
}

func testBucketCORSConfigurationMeta(t *testing.T, getStatuses []int) (*conns.AWSClient, *atomic.Int32, *atomic.Int32) {
	t.Helper()

	var putCalls, getCalls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.URL.Query()["cors"]; !ok {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodPut:
			putCalls.Add(1)
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			n := getCalls.Add(1)
			status := getStatuses[min(int(n)-1, len(getStatuses)-1)]
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(status)
			body := testBucketCORSConfigurationXML
			if status == http.StatusNotFound {
				body = testBucketCORSConfigurationNotFoundXML
			}
			if _, err := w.Write([]byte(body)); err != nil {
				t.Errorf("writing response: %v", err)
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	ctx := t.Context()
	client := new(conns.AWSClient)
	client.SetHTTPClient(ctx, server.Client())
	client.SetServicePackages(ctx, map[string]conns.ServicePackage{names.S3: tfs3.ServicePackage(ctx)})
	client, diags := (&conns.Config{
		AccessKey:               "StaticAccessKey",
		Endpoints:               map[string]string{names.S3: server.URL},
		MaxRetries:              0,
		Region:                  endpoints.UsEast1RegionID,
		S3UsePathStyle:          true,
		SecretKey:               "StaticSecretKey",
		SharedConfigFiles:       []string{},
		SharedCredentialsFiles:  []string{},
		SkipCredsValidation:     true,
		SkipRegionValidation:    true,
		SkipRequestingAccountId: true,
	}).ConfigureProvider(ctx, client)
	if diags.HasError() {
		t.Fatalf("configuring AWS client: %v", diags)
	}

	return client, &putCalls, &getCalls
}

func testBucketCORSConfigurationResourceData(t *testing.T) *schema.ResourceData {
	t.Helper()

	return schema.TestResourceDataRaw(t, tfs3.ResourceBucketCorsConfiguration().SchemaFunc(), map[string]any{
		names.AttrBucket: testBucketCORSConfigurationBucket,
		"cors_rule": []any{
			map[string]any{
				"allowed_headers": []any{"*"},
				"allowed_methods": []any{"GET"},
				"allowed_origins": []any{"https://example.com"},
				"expose_headers":  []any{"ETag"},
				"id":              "example",
				"max_age_seconds": 5,
			},
		},
	})
}
