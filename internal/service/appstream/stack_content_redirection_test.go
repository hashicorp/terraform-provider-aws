// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package appstream

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/appstream"
	awstypes "github.com/aws/aws-sdk-go-v2/service/appstream/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestStackContentRedirection(t *testing.T) {
	t.Parallel()

	d := resourceStack().Data(nil)
	if expandContentRedirection(nil) != nil || flattenContentRedirection(nil) != nil {
		t.Fatal("absent redirection must remain absent")
	}
	host := &awstypes.UrlRedirectionConfig{
		Enabled:     aws.Bool(false),
		AllowedUrls: []string{"https://*.example.com/*", "https://example.org/*"},
		DeniedUrls:  []string{"https://private.example.com/*"},
	}
	config := &awstypes.ContentRedirection{HostToClient: host}
	if err := d.Set("content_redirection", flattenContentRedirection(config)); err != nil {
		t.Fatal(err)
	}
	old := d.Get("content_redirection").([]any)
	got := expandContentRedirection(old).HostToClient
	if got == nil || got.Enabled == nil || *got.Enabled || len(got.AllowedUrls) != 2 || !slices.Contains(got.AllowedUrls, host.AllowedUrls[0]) || !slices.Contains(got.AllowedUrls, host.AllowedUrls[1]) || !slices.Equal(got.DeniedUrls, host.DeniedUrls) {
		t.Fatalf("unexpected round trip: %#v", got)
	}

	host.Enabled = aws.Bool(true)
	if err := d.Set("content_redirection", flattenContentRedirection(config)); err != nil {
		t.Fatal(err)
	}
	old = d.Get("content_redirection").([]any)
	config.HostToClient = &awstypes.UrlRedirectionConfig{Enabled: aws.Bool(true), DeniedUrls: host.DeniedUrls}
	if err := d.Set("content_redirection", flattenContentRedirection(config)); err != nil {
		t.Fatal(err)
	}
	var input appstream.UpdateStackInput
	updateContentRedirection(&input, old, d.Get("content_redirection").([]any))
	got = input.ContentRedirection.HostToClient
	if !aws.ToBool(got.Enabled) || got.AllowedUrls == nil || len(got.AllowedUrls) != 0 || !slices.Equal(got.DeniedUrls, host.DeniedUrls) {
		t.Fatalf("expected only allowed URLs to be cleared: %#v", got)
	}

	config.HostToClient = &awstypes.UrlRedirectionConfig{Enabled: aws.Bool(true)}
	if err := d.Set("content_redirection", flattenContentRedirection(config)); err != nil {
		t.Fatal(err)
	}
	current := d.Get("content_redirection").([]any)
	if got := expandContentRedirection(current).HostToClient; got.AllowedUrls != nil || got.DeniedUrls != nil {
		t.Fatal("expected omitted patterns")
	}

	updateContentRedirection(&input, old, current)
	got = input.ContentRedirection.HostToClient
	if !aws.ToBool(got.Enabled) || got.AllowedUrls == nil || len(got.AllowedUrls) != 0 || got.DeniedUrls == nil || len(got.DeniedUrls) != 0 || len(input.AttributesToDelete) != 0 {
		t.Fatalf("expected explicit empty lists: %#v", got)
	}

	updateContentRedirection(&input, current, nil)
	if input.ContentRedirection != nil || !slices.Equal(input.AttributesToDelete, []awstypes.StackAttribute{awstypes.StackAttributeContentRedirection}) {
		t.Fatalf("unexpected removal: %#v", input)
	}
}

func TestStackContentRedirectionValidation(t *testing.T) {
	t.Parallel()

	r := resourceStack()
	valid := func(block map[string]any) bool {
		return !r.Validate(terraform.NewResourceConfigRaw(map[string]any{
			"name":                "test",
			"content_redirection": []any{block},
		})).HasError()
	}
	if valid(map[string]any{}) {
		t.Error("expected host_to_client to be required")
	}
	maxURL := "https://" + strings.Repeat("é", 2048-len("https://"))
	urls := make([]any, 101)
	for i := range urls {
		urls[i] = fmt.Sprintf("https://example.com/%d", i)
	}
	for _, key := range []string{"allowed_urls", "denied_urls"} {
		check := func(patterns []any, want bool) {
			t.Helper()
			if valid(map[string]any{"host_to_client": []any{map[string]any{"enabled": true, key: patterns}}}) != want {
				t.Errorf("%s: expected valid=%t for %v", key, want, patterns)
			}
		}
		check([]any{}, true)
		check(urls[:100], true)
		check(urls, false)
		check([]any{"http://a", "https://*.example.com/*", "ftp://a/*", "sftp://a/*", "mailto:a@example.com", maxURL}, true)
		for _, pattern := range []string{"", "a", "https://", "file://a", maxURL + "a"} {
			check([]any{pattern}, false)
		}
		for _, c := range " \t\n\r,;<>" {
			check([]any{"https://a" + string(c) + "b"}, false)
		}
	}
}
