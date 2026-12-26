// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdkv2

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	awsbase "github.com/hashicorp/aws-sdk-go-base/v2"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	tfunique "github.com/hashicorp/terraform-provider-aws/internal/unique"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// To run this benchmark:
// go test -bench=BenchmarkSDKProviderInitialization -benchmem -run=^$ -v ./internal/provider/sdkv2
func BenchmarkSDKProviderInitialization(b *testing.B) {
	ctx := b.Context()
	for b.Loop() {
		_, err := NewProvider(ctx)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func TestProviderInit(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	p, err := NewProvider(ctx)
	if err != nil {
		t.Fatalf("Initializing SDKv2 provider: %s", err)
	}

	err = validateResourceSchemas(ctx, slices.All(servicePackages(ctx)))
	if err != nil {
		t.Fatal(err)
	}

	p.TerraformVersion = "1.0.0"

	err = p.InternalValidate()
	if err != nil {
		t.Errorf("Validating resource schemas: %s", err)
	}
}

func TestExpandEndpoints(t *testing.T) { //nolint:paralleltest
	oldEnv := stashEnv()
	defer popEnv(oldEnv)

	var expectedDiags diag.Diagnostics

	ctx := t.Context()
	endpoints := make(map[string]any)
	for _, serviceKey := range names.Aliases() {
		endpoints[serviceKey] = ""
	}
	endpoints["sts"] = "https://sts.fake.test"

	results, diags := expandEndpoints(ctx, []any{endpoints})
	if diff := cmp.Diff(diags, expectedDiags, cmp.Comparer(sdkdiag.Comparer)); diff != "" {
		t.Errorf("unexpected diagnostics difference: %s", diff)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 endpoint, got %d", len(results))
	}

	if v := results["sts"]; v != "https://sts.fake.test" {
		t.Errorf("Expected endpoint %q, got %v", "https://sts.fake.test", results)
	}
}

func TestEndpointMultipleKeys(t *testing.T) { //nolint:paralleltest
	ctx := t.Context()
	testcases := []struct {
		endpoints        map[string]string
		expectedService  string
		expectedEndpoint string
		expectedDiags    diag.Diagnostics
	}{
		{
			endpoints: map[string]string{
				"transcribe": "https://transcribe.fake.test",
			},
			expectedService:  names.Transcribe,
			expectedEndpoint: "https://transcribe.fake.test",
		},
		{
			endpoints: map[string]string{
				"transcribeservice": "https://transcribe.fake.test",
			},
			expectedService:  names.Transcribe,
			expectedEndpoint: "https://transcribe.fake.test",
		},
		{
			endpoints: map[string]string{
				"transcribe":        "https://transcribe.fake.test",
				"transcribeservice": "https://transcribeservice.fake.test",
			},
			expectedService:  names.Transcribe,
			expectedEndpoint: "https://transcribe.fake.test",
			expectedDiags: diag.Diagnostics{ConflictingEndpointsWarningDiag(
				cty.GetAttrPath("endpoints").IndexInt(0),
				"transcribe",
				"transcribeservice",
			)},
		},
	}

	for _, testcase := range testcases {
		oldEnv := stashEnv()
		defer popEnv(oldEnv)

		endpoints := make(map[string]any)
		for _, serviceKey := range names.Aliases() {
			endpoints[serviceKey] = ""
		}
		for k, v := range testcase.endpoints {
			endpoints[k] = v
		}

		results, diags := expandEndpoints(ctx, []any{endpoints})
		if diff := cmp.Diff(diags, testcase.expectedDiags, cmp.Comparer(sdkdiag.Comparer)); diff != "" {
			t.Errorf("unexpected diagnostics difference: %s", diff)
		}

		if a, e := len(results), 1; a != e {
			t.Errorf("Expected 1 endpoint, got %d", len(results))
		}

		if v := results[testcase.expectedService]; v != testcase.expectedEndpoint {
			t.Errorf("Expected endpoint[%s] to be %q, got %v", testcase.expectedService, testcase.expectedEndpoint, results)
		}
	}
}

func TestEndpointEnvVarPrecedence(t *testing.T) { //nolint:paralleltest
	ctx := t.Context()
	testcases := map[string]struct {
		endpoints        map[string]string
		envvars          map[string]string
		expectedService  string
		expectedEndpoint string
		expectedDiags    diag.Diagnostics
	}{
		"AWS_ENDPOINT_URL_STS envvar": {
			endpoints: map[string]string{},
			envvars: map[string]string{
				"AWS_ENDPOINT_URL_STS": "https://sts.fake.test",
			},
			expectedService:  names.STS,
			expectedEndpoint: "https://sts.fake.test",
		},
		"TF_AWS_STS_ENDPOINT envvar": {
			endpoints: map[string]string{},
			envvars: map[string]string{
				"TF_AWS_STS_ENDPOINT": "https://sts.fake.test",
			},
			expectedService:  names.STS,
			expectedEndpoint: "https://sts.fake.test",
			expectedDiags: diag.Diagnostics{
				DeprecatedEnvVarDiag("TF_AWS_STS_ENDPOINT", "AWS_ENDPOINT_URL_STS"),
			},
		},
		"AWS_STS_ENDPOINT envvar": {
			endpoints: map[string]string{},
			envvars: map[string]string{
				"AWS_STS_ENDPOINT": "https://sts-deprecated.fake.test",
			},
			expectedService:  names.STS,
			expectedEndpoint: "https://sts-deprecated.fake.test",
			expectedDiags: diag.Diagnostics{
				DeprecatedEnvVarDiag("AWS_STS_ENDPOINT", "AWS_ENDPOINT_URL_STS"),
			},
		},
		"STS envvar precedence": {
			endpoints: map[string]string{},
			envvars: map[string]string{
				"TF_AWS_STS_ENDPOINT": "https://sts.fake.test",
				"AWS_STS_ENDPOINT":    "https://sts-deprecated.fake.test",
			},
			expectedService:  names.STS,
			expectedEndpoint: "https://sts.fake.test",
			expectedDiags: diag.Diagnostics{
				DeprecatedEnvVarDiag("TF_AWS_STS_ENDPOINT", "AWS_ENDPOINT_URL_STS"),
			},
		},
		"STS config precedence": {
			endpoints: map[string]string{
				"sts": "https://sts-config.fake.test",
			},
			envvars: map[string]string{
				"TF_AWS_STS_ENDPOINT": "https://sts-env.fake.test",
			},
			expectedService:  names.STS,
			expectedEndpoint: "https://sts-config.fake.test",
		},
	}

	for name, testcase := range testcases { //nolint:paralleltest
		t.Run(name, func(t *testing.T) {
			oldEnv := stashEnv()
			defer popEnv(oldEnv)

			for k, v := range testcase.envvars {
				os.Setenv(k, v) //nolint:usetesting // stashEnv & popEnv require os.Setenv
			}

			endpoints := make(map[string]any)
			for _, serviceKey := range names.Aliases() {
				endpoints[serviceKey] = ""
			}
			for k, v := range testcase.endpoints {
				endpoints[k] = v
			}

			results, diags := expandEndpoints(ctx, []any{endpoints})
			if diff := cmp.Diff(diags, testcase.expectedDiags, cmp.Comparer(sdkdiag.Comparer)); diff != "" {
				t.Errorf("unexpected diagnostics difference: %s", diff)
			}

			if a, e := len(results), 1; a != e {
				t.Errorf("Expected 1 endpoint, got %d", len(results))
			}

			if v := results[testcase.expectedService]; v != testcase.expectedEndpoint {
				t.Errorf("Expected endpoint[%s] to be %q, got %v", testcase.expectedService, testcase.expectedEndpoint, results)
			}
		})
	}
}

func TestExpandDefaultTags(t *testing.T) { //nolint:paralleltest
	ctx := t.Context()
	testcases := map[string]struct {
		tags                  map[string]any
		envvars               map[string]string
		expectedDefaultConfig *tftags.DefaultConfig
		expectError           bool
	}{
		"nil": {
			tags:                  nil,
			envvars:               map[string]string{},
			expectedDefaultConfig: nil,
		},
		"envvar": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVarPrefix + "Owner": "my-team",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Owner": "my-team",
				}),
			},
		},
		"config": {
			tags: map[string]any{
				"Owner": "my-team",
			},
			envvars: map[string]string{},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Owner": "my-team",
				}),
			},
		},
		"envvar and config": {
			tags: map[string]any{
				"Application": "foobar",
			},
			envvars: map[string]string{
				tftags.DefaultTagsEnvVarPrefix + "Application": "my-app",
				tftags.DefaultTagsEnvVarPrefix + "Owner":       "my-team",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Application": "foobar",
					"Owner":       "my-team",
				}),
			},
		},
		"comma-separated envvar": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar: "Owner=my-team,Access-Project=foobar",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Owner":          "my-team",
					"Access-Project": "foobar",
				}),
			},
		},
		"comma-separated envvar with whitespace and trailing comma": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar: " Owner=my-team , Access-Project=foobar ,",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Owner":          "my-team",
					"Access-Project": "foobar",
				}),
			},
		},
		"comma-separated envvar with empty value": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar: "Owner=",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Owner": "",
				}),
			},
		},
		"comma-separated envvar with value containing equals sign": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar: "Formula=a=b",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Formula": "a=b",
				}),
			},
		},
		"comma-separated envvar and prefixed envvar": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar:                       "Application=my-app,Owner=other-team",
				tftags.DefaultTagsEnvVarPrefix + "Application": "prefixed-app",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Application": "prefixed-app",
					"Owner":       "other-team",
				}),
			},
		},
		"comma-separated envvar and config": {
			tags: map[string]any{
				"Application": "foobar",
			},
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar: "Application=my-app,Owner=my-team",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Application": "foobar",
					"Owner":       "my-team",
				}),
			},
		},
		"comma-separated envvar, prefixed envvar, and config": {
			tags: map[string]any{
				"Application": "foobar",
			},
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar:                       "Application=my-app,Owner=other-team,CostCenter=1234",
				tftags.DefaultTagsEnvVarPrefix + "Application": "prefixed-app",
				tftags.DefaultTagsEnvVarPrefix + "Owner":       "my-team",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Application": "foobar",
					"Owner":       "my-team",
					"CostCenter":  "1234",
				}),
			},
		},
		"comma-separated envvar with entry missing equals sign": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar: "Owner=my-team,oops",
			},
			expectedDefaultConfig: &tftags.DefaultConfig{
				Tags: tftags.New(ctx, map[string]string{
					"Owner": "my-team",
				}),
			},
			expectError: true,
		},
		"comma-separated envvar with entry missing key": {
			tags: nil,
			envvars: map[string]string{
				tftags.DefaultTagsEnvVar: "=value",
			},
			expectedDefaultConfig: nil,
			expectError:           true,
		},
	}

	for name, testcase := range testcases { //nolint:paralleltest
		t.Run(name, func(t *testing.T) {
			oldEnv := stashEnv()
			defer popEnv(oldEnv)

			for k, v := range testcase.envvars {
				os.Setenv(k, v) //nolint:usetesting // stashEnv & popEnv require os.Setenv
			}

			results, diags := expandDefaultTags(ctx, map[string]any{
				"tags": testcase.tags,
			})

			if diags.HasError() != testcase.expectError {
				t.Errorf("Expected HasError %t, got %t: %v", testcase.expectError, diags.HasError(), diags)
			}

			if results == nil {
				if testcase.expectedDefaultConfig == nil {
					return
				} else {
					t.Errorf("Expected default tags config to be %v, got nil", testcase.expectedDefaultConfig)
				}
			} else if !testcase.expectedDefaultConfig.TagsEqual(results.Tags) {
				t.Errorf("Expected default tags config to be %v, got %v", testcase.expectedDefaultConfig, results)
			}
		})
	}
}

func TestExpandIgnoreTags(t *testing.T) { //nolint:paralleltest
	ctx := t.Context()
	testcases := map[string]struct {
		keys                 []any
		keyPrefixes          []any
		envvars              map[string]string
		expectedIgnoreConfig *tftags.IgnoreConfig
	}{
		"nil": {
			keys:                 nil,
			keyPrefixes:          nil,
			envvars:              map[string]string{},
			expectedIgnoreConfig: nil,
		},
		"envvar single": {
			envvars: map[string]string{
				tftags.IgnoreTagsKeysEnvVar:        "env1",
				tftags.IgnoreTagsKeyPrefixesEnvVar: "env2",
			},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				Keys:        tftags.New(ctx, []any{"env1"}),
				KeyPrefixes: tftags.New(ctx, []any{"env2"}),
			},
		},
		"envvar multiple": {
			envvars: map[string]string{
				tftags.IgnoreTagsKeysEnvVar:        "env1,env2",
				tftags.IgnoreTagsKeyPrefixesEnvVar: "env3,env4",
			},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				Keys:        tftags.New(ctx, []any{"env1", "env2"}),
				KeyPrefixes: tftags.New(ctx, []any{"env3", "env4"}),
			},
		},
		"envvar keys": {
			envvars: map[string]string{
				tftags.IgnoreTagsKeysEnvVar: "env1,env1",
			},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				Keys: tftags.New(ctx, []any{"env1"}),
			},
		},
		"envvar key_prefixes": {
			envvars: map[string]string{
				tftags.IgnoreTagsKeyPrefixesEnvVar: "env1,env1",
			},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				KeyPrefixes: tftags.New(ctx, []any{"env1"}),
			},
		},
		"config": {
			keys:        []any{"config1", "config2"},
			keyPrefixes: []any{"config3", "config4"},
			envvars:     map[string]string{},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				Keys:        tftags.New(ctx, []any{"config1", "config2"}),
				KeyPrefixes: tftags.New(ctx, []any{"config3", "config4"}),
			},
		},
		"envvar and config": {
			keys:        []any{"config1", "config2"},
			keyPrefixes: []any{"config3", "config4"},
			envvars: map[string]string{
				tftags.IgnoreTagsKeysEnvVar:        "env1,env2",
				tftags.IgnoreTagsKeyPrefixesEnvVar: "env3,env4",
			},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				Keys:        tftags.New(ctx, []any{"env1", "env2", "config1", "config2"}),
				KeyPrefixes: tftags.New(ctx, []any{"env3", "env4", "config3", "config4"}),
			},
		},
		"envvar and config keys duplicates": {
			keys: []any{"example1", "example2"},
			envvars: map[string]string{
				tftags.IgnoreTagsKeysEnvVar: "example1,example3",
			},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				Keys: tftags.New(ctx, []any{"example1", "example2", "example3"}),
			},
		},
		"envvar and config key_prefixes duplicates": {
			keyPrefixes: []any{"example1", "example2"},
			envvars: map[string]string{
				tftags.IgnoreTagsKeyPrefixesEnvVar: "example1,example3",
			},
			expectedIgnoreConfig: &tftags.IgnoreConfig{
				KeyPrefixes: tftags.New(ctx, []any{"example1", "example2", "example3"}),
			},
		},
	}

	for name, testcase := range testcases { //nolint:paralleltest
		t.Run(name, func(t *testing.T) {
			oldEnv := stashEnv()
			defer popEnv(oldEnv)

			for k, v := range testcase.envvars {
				os.Setenv(k, v) //nolint:usetesting // stashEnv & popEnv require os.Setenv
			}

			results := expandIgnoreTags(ctx, map[string]any{
				"keys":         schema.NewSet(schema.HashString, testcase.keys),
				"key_prefixes": schema.NewSet(schema.HashString, testcase.keyPrefixes),
			})

			if results == nil && testcase.expectedIgnoreConfig != nil {
				t.Errorf("Expected ignore tags config to be %v, got nil", testcase.expectedIgnoreConfig)
			}

			if diff := cmp.Diff(testcase.expectedIgnoreConfig, results); diff != "" {
				t.Errorf("Unexpected ignore_tags diff: %s", diff)
			}
		})
	}
}

func TestExpandAssumeRoleWithWebIdentity(t *testing.T) { //nolint:paralleltest
	ctx := t.Context()
	testcases := map[string]struct {
		tfMap          map[string]any
		envvars        map[string]string
		expectedConfig *awsbase.AssumeRoleWithWebIdentity
		expectErr      bool
	}{
		"nil": {
			tfMap:          nil,
			envvars:        map[string]string{},
			expectedConfig: nil,
		},
		"token config": {
			tfMap: map[string]any{
				"duration":           "1h",
				"policy":             "my-policy",
				"session_name":       "my-session",
				"web_identity_token": "my-token",
			},
			envvars: map[string]string{},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:         1 * time.Hour,
				Policy:           "my-policy",
				SessionName:      "my-session",
				WebIdentityToken: "my-token",
			},
		},
		"token envvar": {
			tfMap: map[string]any{
				"duration":     "1h",
				"policy":       "my-policy",
				"session_name": "my-session",
			},
			envvars: map[string]string{
				tfWebIdentityTokenEnvVar: "my-token",
			},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:         1 * time.Hour,
				Policy:           "my-policy",
				SessionName:      "my-session",
				WebIdentityToken: "my-token",
			},
		},
		"token envvar and config": {
			tfMap: map[string]any{
				"duration":           "1h",
				"policy":             "my-policy",
				"session_name":       "my-session",
				"web_identity_token": "token2",
			},
			envvars: map[string]string{
				tfWebIdentityTokenEnvVar: "token1",
			},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:         1 * time.Hour,
				Policy:           "my-policy",
				SessionName:      "my-session",
				WebIdentityToken: "token2",
			},
		},
		"token_file config": {
			tfMap: map[string]any{
				"duration":                "1h",
				"policy":                  "my-policy",
				"session_name":            "my-session",
				"web_identity_token_file": "my-token-file",
			},
			envvars: map[string]string{},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:             1 * time.Hour,
				Policy:               "my-policy",
				SessionName:          "my-session",
				WebIdentityTokenFile: "my-token-file",
			},
		},
		"token_file envvar": {
			tfMap: map[string]any{
				"duration":     "1h",
				"policy":       "my-policy",
				"session_name": "my-session",
			},
			envvars: map[string]string{
				awsWebIdentityTokenFileEnvVar: "my-token-file",
			},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:             1 * time.Hour,
				Policy:               "my-policy",
				SessionName:          "my-session",
				WebIdentityTokenFile: "my-token-file",
			},
		},
		"token_file envvar and config": {
			tfMap: map[string]any{
				"duration":                "1h",
				"policy":                  "my-policy",
				"session_name":            "my-session",
				"web_identity_token_file": "token-file2",
			},
			envvars: map[string]string{
				awsWebIdentityTokenFileEnvVar: "token-file1",
			},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:             1 * time.Hour,
				Policy:               "my-policy",
				SessionName:          "my-session",
				WebIdentityTokenFile: "token-file2",
			},
		},
		"no token or token_file": {
			tfMap: map[string]any{
				"duration":     "1h",
				"policy":       "my-policy",
				"session_name": "my-session",
			},
			envvars:   map[string]string{},
			expectErr: true,
		},
		"token config token_file config": {
			tfMap: map[string]any{
				"duration":                "1h",
				"policy":                  "my-policy",
				"session_name":            "my-session",
				"web_identity_token":      "my-token",
				"web_identity_token_file": "my-token-file",
			},
			envvars:   map[string]string{},
			expectErr: true,
		},
		"token_file config supersedes token envvar": {
			tfMap: map[string]any{
				"duration":                "1h",
				"policy":                  "my-policy",
				"session_name":            "my-session",
				"web_identity_token_file": "my-token-file",
			},
			envvars: map[string]string{
				tfWebIdentityTokenEnvVar: "my-token",
			},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:             1 * time.Hour,
				Policy:               "my-policy",
				SessionName:          "my-session",
				WebIdentityTokenFile: "my-token-file",
			},
		},
		"token config supersedes token_file envvar": {
			tfMap: map[string]any{
				"duration":           "1h",
				"policy":             "my-policy",
				"session_name":       "my-session",
				"web_identity_token": "my-token",
			},
			envvars: map[string]string{
				awsWebIdentityTokenFileEnvVar: "my-token-file",
			},
			expectedConfig: &awsbase.AssumeRoleWithWebIdentity{
				Duration:         1 * time.Hour,
				Policy:           "my-policy",
				SessionName:      "my-session",
				WebIdentityToken: "my-token",
			},
		},
		"token envvar token_file envvar": {
			tfMap: map[string]any{
				"duration":     "1h",
				"policy":       "my-policy",
				"session_name": "my-session",
			},
			envvars: map[string]string{
				tfWebIdentityTokenEnvVar:      "my-token",
				awsWebIdentityTokenFileEnvVar: "my-token-file",
			},
			expectErr: true,
		},
	}

	for name, testcase := range testcases { //nolint:paralleltest
		t.Run(name, func(t *testing.T) {
			oldEnv := stashEnv()
			defer popEnv(oldEnv)

			for k, v := range testcase.envvars {
				os.Setenv(k, v) //nolint:usetesting // stashEnv & popEnv require os.Setenv
			}

			results, err := expandAssumeRoleWithWebIdentity(ctx, testcase.tfMap)

			if got, want := err != nil, testcase.expectErr; !cmp.Equal(got, want) {
				t.Errorf("expandAssumeRoleWithWebIdentity() err %t, want %t", got, want)
			}
			if err == nil {
				if results == nil && testcase.expectedConfig != nil {
					t.Errorf("Expected assume_role_with_web_identity config to be %v, got nil", testcase.expectedConfig)
				}

				if diff := cmp.Diff(testcase.expectedConfig, results); diff != "" {
					t.Errorf("Unexpected assume_role_with_web_identity diff: %s", diff)
				}
			}
		})
	}
}

func stashEnv() []string {
	env := os.Environ()
	os.Clearenv()
	return env
}

func popEnv(env []string) {
	os.Clearenv()

	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		os.Setenv(k, v)
	}
}

// validateResourceSchemas is called from `New` to validate Terraform Plugin SDK v2-style resource schemas.
func validateResourceSchemas(ctx context.Context, servicePackages iter.Seq2[int, conns.ServicePackage]) error {
	var errs []error

	for _, sp := range servicePackages {
		for _, v := range sp.SDKDataSources(ctx) {
			typeName := v.TypeName
			r := v.Factory()

			// Ensure that the correct CRUD handler variants are used.
			if r.Read != nil || r.ReadContext != nil {
				errs = append(errs, fmt.Errorf("incorrect Read handler variant: %s data source", typeName))
				continue
			}

			s := r.SchemaMap()

			if v := v.Region; !tfunique.IsHandleNil(v) && v.Value().IsOverrideEnabled {
				if _, ok := s[names.AttrRegion]; ok {
					errs = append(errs, fmt.Errorf("`%s` attribute is defined: %s data source", names.AttrRegion, typeName))
					continue
				}
			}

			if v.Tags.Enabled() {
				// The data source has opted in to transparent tagging.
				// Ensure that the schema look OK.
				if v, ok := s[names.AttrTags]; ok {
					if !v.Computed {
						errs = append(errs, fmt.Errorf("`%s` attribute must be Computed: %s data source", names.AttrTags, typeName))
						continue
					}
				} else {
					errs = append(errs, fmt.Errorf("no `%s` attribute defined in schema: %s data source", names.AttrTags, typeName))
					continue
				}
			}
		}

		for _, resource := range sp.SDKResources(ctx) {
			typeName := resource.TypeName
			r := resource.Factory()

			// Ensure that the correct CRUD handler variants are used.
			if r.Create != nil || r.CreateContext != nil {
				errs = append(errs, fmt.Errorf("incorrect Create handler variant: %s resource", typeName))
				continue
			}
			if r.Read != nil || r.ReadContext != nil {
				errs = append(errs, fmt.Errorf("incorrect Read handler variant: %s resource", typeName))
				continue
			}
			if r.Update != nil || r.UpdateContext != nil {
				errs = append(errs, fmt.Errorf("incorrect Update handler variant: %s resource", typeName))
				continue
			}
			if r.Delete != nil || r.DeleteContext != nil {
				errs = append(errs, fmt.Errorf("incorrect Delete handler variant: %s resource", typeName))
				continue
			}
			s := r.SchemaMap()

			if v := resource.Region; !tfunique.IsHandleNil(v) && v.Value().IsOverrideEnabled {
				if _, ok := s[names.AttrRegion]; ok {
					errs = append(errs, fmt.Errorf("`%s` attribute is defined: %s resource", names.AttrRegion, typeName))
					continue
				}
			}

			if resource.Tags.Enabled() {
				// The resource has opted in to transparent tagging.
				// Ensure that the schema look OK.
				if v, ok := s[names.AttrTags]; ok {
					if v.Computed {
						errs = append(errs, fmt.Errorf("`%s` attribute cannot be Computed: %s resource", names.AttrTags, typeName))
						continue
					}
				} else {
					errs = append(errs, fmt.Errorf("no `%s` attribute defined in schema: %s resource", names.AttrTags, typeName))
					continue
				}
				if v, ok := s[names.AttrTagsAll]; ok {
					if !v.Computed {
						errs = append(errs, fmt.Errorf("`%s` attribute must be Computed: %s resource", names.AttrTags, typeName))
						continue
					}
				} else {
					errs = append(errs, fmt.Errorf("no `%s` attribute defined in schema: %s resource", names.AttrTagsAll, typeName))
					continue
				}
			}

			if resource.Identity.IsCustomInherentRegion {
				if resource.Identity.IsGlobalResource {
					errs = append(errs, fmt.Errorf("`IsCustomInherentRegion` is not supported for Global resources: %s resource", typeName))
					continue
				}
			}
		}
	}

	return errors.Join(errs...)
}

func TestTagsSchemas(t *testing.T) {
	t.Parallel()

	p, err := NewProvider(t.Context())
	if err != nil {
		t.Fatalf("Initializing SDKv2 provider: %s", err)
	}

	t.Run("nested tags users can't configure are Computed only", func(t *testing.T) {
		t.Parallel()

		// TagsSchemaOptionalComputedWarnShouldBeComputedOnly stays Optional only so that existing
		// configurations keep working. Under a block users can't configure, nobody can set it, so
		// it must be TagsSchemaComputedOnly. Optional+Computed there also changes the set hash
		// (https://github.com/hashicorp/terraform-provider-aws/issues/40314).
		warn := tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly()
		var walk func(name, path string, settable bool, m map[string]*schema.Schema)
		walk = func(name, path string, settable bool, m map[string]*schema.Schema) {
			for k, s := range m {
				if s == warn && !settable {
					t.Errorf("%s: %s%s uses tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly; use tftags.TagsSchemaComputedOnly", name, path, k)
				}
				if r, ok := s.Elem.(*schema.Resource); ok {
					walk(name, path+k+".", settable && (s.Optional || s.Required), r.SchemaMap())
				}
			}
		}
		for name, r := range p.DataSourcesMap {
			walk(name, "", true, r.SchemaMap())
		}
		for name, r := range p.ResourcesMap {
			walk(name, "", true, r.SchemaMap())
		}
	})

	testCases := map[string]struct {
		typeName     string
		dataSource   bool
		config       map[string]any
		wantWarnings int
		wantErrors   int
	}{
		"resource tags": {
			typeName: "aws_sns_topic",
			config:   map[string]any{names.AttrTags: map[string]any{"k": "v"}},
		},
		"resource tags_all": {
			typeName:     "aws_sns_topic",
			config:       map[string]any{names.AttrTagsAll: map[string]any{"k": "v"}},
			wantWarnings: 1,
		},
		"resource empty tags_all": {
			typeName:     "aws_sns_topic",
			config:       map[string]any{names.AttrTagsAll: map[string]any{}},
			wantWarnings: 1,
		},
		"data source attribute tags": {
			typeName:     "aws_sns_topic",
			dataSource:   true,
			config:       map[string]any{names.AttrName: "n", names.AttrTags: map[string]any{"k": "v"}},
			wantWarnings: 1,
		},
		"data source filter tags": {
			typeName:   "aws_vpc",
			dataSource: true,
			config:     map[string]any{names.AttrTags: map[string]any{"k": "v"}},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := p.ResourcesMap[tc.typeName]
			if tc.dataSource {
				r = p.DataSourcesMap[tc.typeName]
			}

			var warnings, errs int
			for _, d := range r.Validate(terraform.NewResourceConfigRaw(tc.config)) {
				if d.Severity == diag.Warning {
					warnings++
				} else {
					errs++
				}
			}
			if warnings != tc.wantWarnings || errs != tc.wantErrors {
				t.Errorf("got %d warnings and %d errors, want %d and %d", warnings, errs, tc.wantWarnings, tc.wantErrors)
			}
		})
	}
}

func TestWarnShouldBeComputedOnly(t *testing.T) {
	t.Parallel()

	p, err := NewProvider(t.Context())
	if err != nil {
		t.Fatalf("Initializing SDKv2 provider: %s", err)
	}

	testCases := map[string]struct {
		typeName   string
		dataSource bool
		config     map[string]any
	}{
		"aws_kinesis_firehose_delivery_stream arn": {
			typeName: "aws_kinesis_firehose_delivery_stream",
			config:   map[string]any{names.AttrName: "n", names.AttrDestination: "extended_s3", names.AttrARN: "a"},
		},
		"aws_kinesis_stream arn": {
			typeName: "aws_kinesis_stream",
			config:   map[string]any{names.AttrName: "n", names.AttrARN: "a"},
		},
		"aws_location_geofence_collection kms_key_id": {
			typeName:   "aws_location_geofence_collection",
			dataSource: true,
			config:     map[string]any{"collection_name": "n", names.AttrKMSKeyID: "k"},
		},
		"aws_lb_target_group load_balancing_anomaly_mitigation": {
			typeName:   "aws_lb_target_group",
			dataSource: true,
			config:     map[string]any{names.AttrName: "n", "load_balancing_anomaly_mitigation": "on"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := p.ResourcesMap[tc.typeName]
			if tc.dataSource {
				r = p.DataSourcesMap[tc.typeName]
			}
			var warnings int
			for _, d := range r.Validate(terraform.NewResourceConfigRaw(tc.config)) {
				if d.Severity == diag.Warning && d.Summary == "Argument is computed" {
					warnings++
				}
			}
			if warnings != 1 {
				t.Errorf("got %d computed-argument warnings, want 1", warnings)
			}
		})
	}

	t.Run("aws_rds_cluster cluster_members", func(t *testing.T) {
		t.Parallel()

		r := p.ResourcesMap["aws_rds_cluster"]
		vals := make(map[string]cty.Value)
		for k, ty := range r.CoreConfigSchema().ImpliedType().AttributeTypes() {
			vals[k] = cty.NullVal(ty)
		}
		for _, members := range []cty.Value{cty.NullVal(cty.Set(cty.String)), cty.SetVal([]cty.Value{cty.StringVal("m")})} {
			vals["cluster_members"] = members
			var resp schema.ValidateResourceConfigFuncResponse
			for _, f := range r.ValidateRawResourceConfigFuncs {
				f(t.Context(), schema.ValidateResourceConfigFuncRequest{RawConfig: cty.ObjectVal(vals)}, &resp)
			}
			want := 0
			if !members.IsNull() {
				want = 1
			}
			if got := len(resp.Diagnostics); got != want {
				t.Errorf("cluster_members %#v: got %d diagnostics, want %d", members, got, want)
			}
		}
	})
}
