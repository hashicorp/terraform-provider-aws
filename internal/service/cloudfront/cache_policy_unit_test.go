// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront

import (
	"strings"
	"testing"
)

type mockCachePolicyDiffer struct {
	values  map[string]any
	unknown map[string]bool
}

func (m *mockCachePolicyDiffer) Get(key string) any {
	v, ok := m.values[key]
	if !ok {
		return 0
	}
	return v
}

func (m *mockCachePolicyDiffer) GetOk(key string) (any, bool) {
	v, ok := m.values[key]
	return v, ok
}

func (m *mockCachePolicyDiffer) NewValueKnown(key string) bool {
	return !m.unknown[key]
}

func makeCachePolicyParams(brotli, gzip bool, cookieBehavior, headerBehavior, queryStringBehavior string) []any {
	return []any{
		map[string]any{
			"enable_accept_encoding_brotli": brotli,
			"enable_accept_encoding_gzip":   gzip,
			"cookies_config": []any{
				map[string]any{
					"cookie_behavior": cookieBehavior,
				},
			},
			"headers_config": []any{
				map[string]any{
					"header_behavior": headerBehavior,
				},
			},
			"query_strings_config": []any{
				map[string]any{
					"query_string_behavior": queryStringBehavior,
				},
			},
		},
	}
}

func TestValidateCachePolicyZeroTTLs(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		diff        *mockCachePolicyDiffer
		wantErrSubs []string
	}{
		"all TTLs zero with none behaviors and compression disabled": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(false, false, "none", "none", "none"),
				},
			},
		},
		"non-zero min_ttl allows compression and cache key settings": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     1,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(true, true, "all", "whitelist", "all"),
				},
			},
		},
		"non-zero default_ttl allows compression and cache key settings": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 1,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(true, true, "all", "whitelist", "all"),
				},
			},
		},
		"non-zero max_ttl allows compression and cache key settings": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     1,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(true, true, "all", "whitelist", "all"),
				},
			},
		},
		"default TTLs allow compression and cache key settings": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 86400,
					"max_ttl":     31536000,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(true, true, "whitelist", "whitelist", "allExcept"),
				},
			},
		},
		"all TTLs zero with gzip enabled": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(false, true, "none", "none", "none"),
				},
			},
			wantErrSubs: []string{"enable_accept_encoding_gzip"},
		},
		"all TTLs zero with brotli enabled": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(true, false, "none", "none", "none"),
				},
			},
			wantErrSubs: []string{"enable_accept_encoding_brotli"},
		},
		"all TTLs zero with non-none cookie_behavior": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(false, false, "allExcept", "none", "none"),
				},
			},
			wantErrSubs: []string{"cookie_behavior"},
		},
		"all TTLs zero with non-none header_behavior": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(false, false, "none", "whitelist", "none"),
				},
			},
			wantErrSubs: []string{"header_behavior"},
		},
		"all TTLs zero with non-none query_string_behavior": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(false, false, "none", "none", "all"),
				},
			},
			wantErrSubs: []string{"query_string_behavior"},
		},
		"all TTLs zero with all five settings invalid reports all errors": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(true, true, "whitelist", "whitelist", "whitelist"),
				},
			},
			wantErrSubs: []string{
				"enable_accept_encoding_brotli",
				"enable_accept_encoding_gzip",
				"cookie_behavior",
				"header_behavior",
				"query_string_behavior",
			},
		},
		"unknown max_ttl skips validation": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(true, true, "all", "whitelist", "all"),
				},
				unknown: map[string]bool{
					"max_ttl": true,
				},
			},
		},
		"unknown nested settings skip only unknown fields": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(false, true, "whitelist", "none", "none"),
				},
				unknown: map[string]bool{
					"parameters_in_cache_key_and_forwarded_to_origin.0.enable_accept_encoding_gzip":      true,
					"parameters_in_cache_key_and_forwarded_to_origin.0.cookies_config.0.cookie_behavior": true,
				},
			},
		},
		"empty optional header_behavior is not rejected": {
			diff: &mockCachePolicyDiffer{
				values: map[string]any{
					"min_ttl":     0,
					"default_ttl": 0,
					"max_ttl":     0,
					"parameters_in_cache_key_and_forwarded_to_origin": makeCachePolicyParams(false, false, "none", "", "none"),
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := validateCachePolicyZeroTTLs(tc.diff)
			if len(tc.wantErrSubs) == 0 {
				if err != nil {
					t.Fatalf("expected no error, got: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error containing %v, got nil", tc.wantErrSubs)
			}

			got := err.Error()
			for _, sub := range tc.wantErrSubs {
				if !strings.Contains(got, sub) {
					t.Errorf("expected error %q to contain %q", got, sub)
				}
			}
		})
	}
}
