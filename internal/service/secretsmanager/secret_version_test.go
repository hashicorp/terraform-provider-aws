// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package secretsmanager_test

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/aws-sdk-go-base/v2/servicemocks"
	"github.com/hashicorp/go-cty/cty"
	tfcversion "github.com/hashicorp/go-version"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/provider/sdkv2"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfsecretsmanager "github.com/hashicorp/terraform-provider-aws/internal/service/secretsmanager"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type mockRawDiffer struct {
	state    cty.Value
	config   cty.Value
	plan     cty.Value
	forceNew []string
}

func (d *mockRawDiffer) GetRawState() cty.Value { // nosemgrep:ci.aws-in-func-name
	return d.state
}

func (d *mockRawDiffer) GetRawConfig() cty.Value {
	return d.config
}

func (d *mockRawDiffer) GetRawPlan() cty.Value {
	if d.plan.IsNull() && d.plan.Type() == cty.NilType {
		return cty.NullVal(cty.DynamicPseudoType)
	}
	return d.plan
}

func (d *mockRawDiffer) ForceNew(key string) error {
	d.forceNew = append(d.forceNew, key)
	return nil
}

// HasChange returns true unless the value in state is known, non-null, and
// equal to the value in config (mirroring schema.ResourceDiff.HasChange
// closely enough for these tests).
func (d *mockRawDiffer) HasChange(key string) bool {
	if d.state.IsNull() || !d.state.Type().HasAttribute(key) {
		return true
	}
	if d.config.IsNull() || !d.config.Type().HasAttribute(key) {
		return true
	}
	stateVal := d.state.GetAttr(key)
	configVal := d.config.GetAttr(key)
	if !stateVal.IsKnown() || !configVal.IsKnown() {
		return true
	}
	if stateVal.IsNull() != configVal.IsNull() {
		return true
	}
	if stateVal.IsNull() && configVal.IsNull() {
		return false
	}
	return !stateVal.Equals(configVal).True()
}

// The following methods round out the sdkv2.ResourceDiffer interface but are
// not exercised by secretVersionForceNewCustomDiffInner; they return zero
// values to satisfy the interface contract.
func (d *mockRawDiffer) Get(string) any              { return nil }
func (d *mockRawDiffer) GetChange(string) (any, any) { return nil, nil }
func (d *mockRawDiffer) GetOk(string) (any, bool)    { return nil, false }
func (d *mockRawDiffer) HasChanges(keys ...string) bool {
	return slices.ContainsFunc(keys, d.HasChange)
}
func (d *mockRawDiffer) Id() string { return "" }

func secretVersionValuesObjectState(values map[string]cty.Value) cty.Value {
	allValues := map[string]cty.Value{
		names.AttrID:               cty.StringVal("arn:aws:secretsmanager:us-east-1:123456789012:secret:test|version-id"), //lintignore:AWSAT003,AWSAT005
		"secret_binary":            cty.StringVal(""),
		"secret_string":            cty.StringVal(""),
		"secret_string_wo":         cty.NullVal(cty.String),
		"secret_string_wo_version": cty.NullVal(cty.Number),
	}

	maps.Copy(allValues, values)

	return cty.ObjectVal(allValues)
}

func secretVersionValuesObjectConfig(values map[string]cty.Value) cty.Value {
	allValues := map[string]cty.Value{
		names.AttrID:               cty.NullVal(cty.String),
		"secret_binary":            cty.NullVal(cty.String),
		"secret_string":            cty.NullVal(cty.String),
		"secret_string_wo":         cty.NullVal(cty.String),
		"secret_string_wo_version": cty.NullVal(cty.Number),
	}

	maps.Copy(allValues, values)

	return cty.ObjectVal(allValues)
}

// secretVersionValuesObjectPlan builds a value approximating Terraform's
// proposed plan state. At apply expansion, computed attributes that the plan
// already decided would change (e.g., when the resource is being recreated)
// are reported as unknown via this value.
func secretVersionValuesObjectPlan(values map[string]cty.Value) cty.Value {
	allValues := map[string]cty.Value{
		names.AttrID:               cty.UnknownVal(cty.String),
		"secret_binary":            cty.NullVal(cty.String),
		"secret_string":            cty.NullVal(cty.String),
		"secret_string_wo":         cty.NullVal(cty.String),
		"secret_string_wo_version": cty.NullVal(cty.Number),
	}

	maps.Copy(allValues, values)

	return cty.ObjectVal(allValues)
}

func TestSecretVersionForceNewXXX(t *testing.T) {
	t.Parallel()

	testcases := map[string]struct {
		state            cty.Value
		config           cty.Value
		plan             cty.Value
		expectedForceNew []string
	}{
		"new resource": {},

		"secret_string no change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal(names.AttrValue),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string": cty.StringVal(names.AttrValue),
			}),
		},
		"secret_string with change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal("old"),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string": cty.StringVal("new"),
			}),
			expectedForceNew: []string{"secret_string"},
		},
		// Issue #47907: previously unknown config silently skipped ForceNew at
		// plan time, causing the planned action to flip from Update to
		// DeleteThenCreate at apply expansion. The fix forces replacement
		// proactively at plan time when config is unknown.
		"secret_string unknown": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal("old"),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string": cty.UnknownVal(cty.String),
			}),
			expectedForceNew: []string{"secret_string"},
		},
		// Apply-expansion of the regression: rawPlan reports the planned `id`
		// as unknown (i.e., plan required recreation), but the resolved config
		// happens to match state. The fix preserves the plan's recreate
		// decision via the plannedRecreation flag.
		"secret_string apply expand recreation planned same value": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal("same"),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string": cty.StringVal("same"),
			}),
			plan: secretVersionValuesObjectPlan(map[string]cty.Value{
				"secret_string": cty.StringVal("same"),
				names.AttrID:    cty.UnknownVal(cty.String),
			}),
			// HasChange is false (state and config match), so ForceNew is a
			// no-op via the forceNewIfChanged helper. The SDK preserves the
			// planned RequiresReplace through the apply path when Terraform
			// Core sees the plan already required recreation.
		},

		"secret_string_wo_version no change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
		},
		"secret_string_wo_version with change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo_version": cty.NumberIntVal(2),
			}),
			expectedForceNew: []string{"secret_string_wo_version"},
		},
		// Issue #47907 (also reported with `secret_string_wo_version` unknown
		// at plan time, e.g., during rotation).
		"secret_string_wo_version unknown": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo_version": cty.UnknownVal(cty.Number),
			}),
			expectedForceNew: []string{"secret_string_wo_version"},
		},

		"secret_string to secret_string_wo no change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal(names.AttrValue),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo":         cty.StringVal(names.AttrValue),
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
		},
		"secret_string to secret_string_wo no change version unknown": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal(names.AttrValue),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo":         cty.StringVal(names.AttrValue),
				"secret_string_wo_version": cty.UnknownVal(cty.Number),
			}),
		},
		"secret_string to secret_string_wo with change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal("old"),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo":         cty.StringVal("new"),
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			expectedForceNew: []string{"secret_string", "secret_string_wo"},
		},
		"secret_string to secret_string_wo with change version unknown": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal("old"),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo":         cty.StringVal("old"),
				"secret_string_wo_version": cty.UnknownVal(cty.Number),
			}),
		},
		// New: switching from `secret_string` to `secret_string_wo` where the
		// `secret_string_wo` value is unknown at plan time. Force replacement
		// of both attributes for consistency.
		"secret_string to secret_string_wo unknown wo value": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string": cty.StringVal("old"),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string_wo":         cty.UnknownVal(cty.String),
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			expectedForceNew: []string{"secret_string", "secret_string_wo"},
		},

		"secret_string_wo to secret_string no change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string_wo":         cty.StringVal(names.AttrValue),
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string": cty.StringVal(names.AttrValue),
			}),
			expectedForceNew: []string{"secret_string"},
		},
		"secret_string_wo to secret_string with change": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string_wo":         cty.StringVal("old"),
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string": cty.StringVal("new"),
			}),
			expectedForceNew: []string{"secret_string"},
		},
		// Switching from `secret_string_wo` to `secret_string` always requires
		// recreation. Previously this code path silently returned without
		// calling ForceNew when the new value was unknown.
		"secret_string_wo to secret_string unknown": {
			state: secretVersionValuesObjectState(map[string]cty.Value{
				"secret_string_wo":         cty.StringVal(names.AttrValue),
				"secret_string_wo_version": cty.NumberIntVal(1),
			}),
			config: secretVersionValuesObjectConfig(map[string]cty.Value{
				"secret_string": cty.UnknownVal(cty.String),
			}),
			expectedForceNew: []string{"secret_string"},
		},
	}

	for name, testcase := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			plan := testcase.plan
			if plan == cty.NilVal {
				plan = cty.NullVal(cty.DynamicPseudoType)
			}
			diff := mockRawDiffer{
				state:  testcase.state,
				config: testcase.config,
				plan:   plan,
			}

			err := tfsecretsmanager.SecretVersionForceNewCustomDiffInner(t.Context(), &diff, nil)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(testcase.expectedForceNew, diff.forceNew); diff != "" {
				t.Errorf("unexpected differences: %s", diff)
			}
		})
	}
}

func TestSecretVersionBinaryWriteOnlyRequiresReplace(t *testing.T) {
	t.Parallel()

	binaryWO := func(version int) map[string]any {
		return map[string]any{"secret_binary_wo": "dGVzdA==", "secret_binary_wo_version": version}
	}
	stringWO := func(version int) map[string]any {
		return map[string]any{"secret_string_wo": "test", "secret_string_wo_version": version}
	}
	binary := map[string]any{"secret_binary": "dGVzdA=="}
	str := map[string]any{"secret_string": "test"}

	testcases := map[string]struct {
		from, to map[string]any
		expected bool
	}{
		"same version":                     {from: binaryWO(1), to: binaryWO(1), expected: false},
		"new version":                      {from: binaryWO(1), to: binaryWO(2), expected: true},
		"secret_binary to binary_wo":       {from: binary, to: binaryWO(1), expected: true},
		"binary_wo to secret_binary":       {from: binaryWO(1), to: binary, expected: true},
		"secret_string to binary_wo":       {from: str, to: binaryWO(1), expected: true},
		"binary_wo to secret_string":       {from: binaryWO(1), to: str, expected: true},
		"string_wo to binary_wo":           {from: stringWO(1), to: binaryWO(1), expected: true},
		"string_wo version 0 to binary_wo": {from: stringWO(0), to: binaryWO(1), expected: true},
		"binary_wo to string_wo":           {from: binaryWO(1), to: stringWO(1), expected: true},
		"binary_wo to string_wo version 0": {from: binaryWO(1), to: stringWO(0), expected: true},
	}

	for name, testcase := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r := tfsecretsmanager.ResourceSecretVersion()
			ty := r.CoreConfigSchema().ImpliedType()
			toValue := func(attrs map[string]any) cty.Value {
				values := map[string]cty.Value{}
				for name, attrType := range ty.AttributeTypes() {
					values[name] = cty.NullVal(attrType)
				}
				values["secret_id"] = cty.StringVal("test")
				for name, v := range attrs {
					switch v := v.(type) {
					case int:
						values[name] = cty.NumberIntVal(int64(v))
					case string:
						values[name] = cty.StringVal(v)
					}
				}
				return cty.ObjectVal(values)
			}

			from := maps.Clone(testcase.from)
			delete(from, "secret_binary_wo")
			delete(from, "secret_string_wo")
			from[names.AttrID] = "test|version-id"
			rawState, rawConfig := toValue(from), toValue(testcase.to)

			state := sdkterraform.NewInstanceStateShimmedFromValue(rawState, 0)
			state.RawState = rawState
			state.RawConfig = rawConfig
			state.RawPlan = cty.NullVal(ty)

			diff, err := r.SimpleDiff(t.Context(), state, sdkterraform.NewResourceConfigShimmed(rawConfig, schema.InternalMap(r.SchemaMap()).CoreConfigSchema()), nil)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if got := diff.RequiresNew(); got != testcase.expected {
				t.Errorf("RequiresNew() = %t, want %t", got, testcase.expected)
			}
		})
	}
}

func TestSecretVersionWriteOnlyPartialCreate(t *testing.T) { //nolint:paralleltest // uses t.Setenv
	servicemocks.InitSessionTestEnv(t)

	for attr, value := range map[string]string{ //nolint:paralleltest // uses t.Setenv
		"secret_binary_wo": "dGVzdA==",
		"secret_string_wo": "test",
	} {
		t.Run(attr, func(t *testing.T) {
			var operations []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				operation := strings.TrimPrefix(r.Header.Get("X-Amz-Target"), "secretsmanager.")
				operations = append(operations, operation)
				w.Header().Set("Content-Type", "application/x-amz-json-1.1")
				var body string
				switch {
				case operation == "PutSecretValue":
					body = `{"VersionId":"version-id"}`
				case operation == "ListSecretVersionIds" && len(operations) > 2:
					body = `{"Versions":[{"VersionId":"version-id","VersionStages":["AWSCURRENT"]}]}`
				default:
					w.WriteHeader(http.StatusBadRequest)
					body = `{"__type":"AccessDeniedException","message":"denied"}`
				}
				if _, err := fmt.Fprint(w, body); err != nil {
					t.Errorf("writing response: %v", err)
				}
			}))
			t.Cleanup(server.Close)

			ctx := t.Context()
			p, err := sdkv2.NewProvider(ctx)
			if err != nil {
				t.Fatal(err)
			}
			diags := p.Configure(ctx, sdkterraform.NewResourceConfigRaw(map[string]any{
				names.AttrAccessKey:                 servicemocks.MockStaticAccessKey,
				names.AttrSecretKey:                 servicemocks.MockStaticSecretKey,
				names.AttrRegion:                    "us-west-2", //lintignore:AWSAT003
				names.AttrSkipCredentialsValidation: true,
				names.AttrSkipRequestingAccountID:   true,
				names.AttrEndpoints:                 []any{map[string]any{"secretsmanager": server.URL}},
			}))
			if diags.HasError() {
				t.Fatalf("configuring provider: %v", diags)
			}

			r := tfsecretsmanager.ResourceSecretVersion()
			config := map[string]cty.Value{}
			for name, attrType := range r.CoreConfigSchema().ImpliedType().AttributeTypes() {
				config[name] = cty.NullVal(attrType)
			}
			config["secret_id"] = cty.StringVal("test")
			config[attr] = cty.StringVal(value)
			config[attr+"_version"] = cty.NumberIntVal(1)

			state, diags := r.Apply(ctx, nil, &sdkterraform.InstanceDiff{
				Attributes: map[string]*sdkterraform.ResourceAttrDiff{
					"secret_id":       {New: "test"},
					attr + "_version": {New: "1"},
				},
				RawConfig: cty.ObjectVal(config),
			}, p.Meta())
			if !diags.HasError() {
				t.Fatal("expected an error")
			}
			if state == nil || state.ID != "test|version-id" {
				t.Fatalf("unexpected state: %v", state)
			}

			state, diags = r.RefreshWithoutUpgrade(ctx, state, p.Meta())
			if diags.HasError() {
				t.Fatalf("refreshing: %v", diags)
			}
			if got := state.Attributes["has_"+attr]; got != acctest.CtTrue {
				t.Errorf("has_%s = %q, want %q", attr, got, acctest.CtTrue)
			}
			want := []string{"PutSecretValue", "ListSecretVersionIds", "ListSecretVersionIds"}
			if diff := cmp.Diff(want, operations); diff != "" {
				t.Errorf("unexpected API calls: %s", diff)
			}
		})
	}
}

func TestIsKMSKeyUnavailable(t *testing.T) {
	t.Parallel()

	const prefix = "Secrets Manager can't decrypt the secret value: arn:aws:kms:us-west-2:123456789012:key/00000000-0000-0000-0000-000000000000" //lintignore:AWSAT003,AWSAT005

	testCases := map[string]struct {
		err      error
		expected bool
	}{
		"nil": {},
		"pending deletion": {
			err:      &types.DecryptionFailure{Message: aws.String(prefix + " is pending deletion.(Service: AWSKMS; Status Code: 400; Error Code: KMSInvalidStateException)")},
			expected: true,
		},
		"disabled": {
			err:      &types.DecryptionFailure{Message: aws.String(prefix + " is disabled. (Service: AWSKMS; Status Code: 400; Error Code: DisabledException)")},
			expected: true,
		},
		"deleted": {
			err:      &types.DecryptionFailure{Message: aws.String(prefix + " does not exist. (Service: AWSKMS; Status Code: 400; Error Code: NotFoundException)")},
			expected: true,
		},
		"creating": {
			err: &types.DecryptionFailure{Message: aws.String(prefix + " is creating. (Service: AWSKMS; Status Code: 400; Error Code: KMSInvalidStateException)")},
		},
		"access denied": {
			err: &types.DecryptionFailure{Message: aws.String("Secrets Manager can't decrypt the secret value: Access to KMS is not allowed (Service: AWSKMS; Status Code: 400; Error Code: AccessDeniedException)")},
		},
		"other error type": {
			err: &types.InvalidRequestException{Message: aws.String("Error Code: KMSInvalidStateException")},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := tfsecretsmanager.IsKMSKeyUnavailable(tc.err); got != tc.expected {
				t.Errorf("expected %t, got %t", tc.expected, got)
			}
		})
	}
}

func TestIsSecretVersionSuperseded(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		stages   []string
		expected bool
	}{
		"no stages":   {expected: true},
		"previous":    {stages: []string{"AWSPREVIOUS"}, expected: true},
		"custom":      {stages: []string{"one"}, expected: true},
		"current":     {stages: []string{"AWSCURRENT"}},
		"pending":     {stages: []string{"AWSPENDING"}},
		"current+one": {stages: []string{"one", "AWSCURRENT"}},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := tfsecretsmanager.IsSecretVersionSuperseded(tc.stages); got != tc.expected {
				t.Errorf("expected %t, got %t", tc.expected, got)
			}
		})
	}
}

func TestAccSecretsManagerSecretVersion_basicString(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_string(rName, "test-string"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, resourceName, "secret_arn"),
					resource.TestCheckNoResourceAttr(resourceName, "has_secret_string_wo"),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttrPair(resourceName, "secret_id", secretResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "secret_binary", ""),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo_version"),
					resource.TestCheckResourceAttrSet(resourceName, "version_id"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"has_secret_binary_wo", "has_secret_string_wo"},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_base64Binary(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_binary(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, resourceName, "secret_arn"),
					resource.TestCheckNoResourceAttr(resourceName, "has_secret_string_wo"),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttrPair(resourceName, "secret_id", secretResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "secret_binary", inttypes.Base64EncodeOnce([]byte("test-binary"))),
					resource.TestCheckResourceAttr(resourceName, "secret_string", ""),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo_version"),
					resource.TestCheckResourceAttrSet(resourceName, "version_id"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"has_secret_binary_wo", "has_secret_string_wo"},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_versionStages(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_stagesSingle(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "one"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccSecretVersionConfig_stagesSingleUpdated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "two"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: testAccSecretVersionConfig_stagesMultiple(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "one"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "two"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"has_secret_binary_wo", "has_secret_string_wo"},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_versionStagesExternalUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_stagesSingle(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "one"),
				),
			},
			{
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).SecretsManagerClient(ctx)

					_, err := conn.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
						SecretId:     version.ARN,
						SecretString: aws.String("external_update"),
					})

					if err != nil {
						t.Fatalf("externally updating Secrets Manager Secret Version: %s", err)
					}
				},
				Config: testAccSecretVersionConfig_stagesSingle(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "one"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// The customer scenario: another writer (rotation, another workspace) supersedes the managed version,
// the secret moves to a new KMS key, and the old key is scheduled for deletion.
func TestAccSecretsManagerSecretVersion_kmsKeyRotatedSupersededVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_kmsKeyRotation(rName, "old", true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
				),
			},
			{
				// Two out-of-band versions move AWSCURRENT, then AWSPREVIOUS, off the managed version.
				PreConfig: func() {
					conn := acctest.ProviderMeta(ctx, t).SecretsManagerClient(ctx)

					for _, v := range []string{"rotated-1", "rotated-2"} {
						input := secretsmanager.PutSecretValueInput{
							SecretId:     version.ARN,
							SecretString: aws.String(v),
						}
						if _, err := conn.PutSecretValue(ctx, &input); err != nil {
							t.Fatalf("putting Secrets Manager Secret value: %s", err)
						}
					}
				},
				Config: testAccSecretVersionConfig_kmsKeyRotation(rName, "old", true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "0"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				// Secrets Manager re-encrypts AWSCURRENT and AWSPREVIOUS with the new key, not the managed version.
				Config: testAccSecretVersionConfig_kmsKeyRotation(rName, "new", true, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "0"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				// Removing the old key schedules its deletion. The managed version can no longer be decrypted.
				Config: testAccSecretVersionConfig_kmsKeyRotation(rName, "new", false, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "0"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				// Moving AWSCURRENT back onto the undecryptable version is refused.
				Config:      testAccSecretVersionConfig_kmsKeyRotation(rName, "new", false, `version_stages = ["AWSCURRENT"]`),
				ExpectError: regexache.MustCompile(`version cannot be decrypted because its KMS key is unavailable`),
			},
			{
				// Without a value in state, there's nothing to fall back to.
				Config:            testAccSecretVersionConfig_kmsKeyRotation(rName, "new", false, ""),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateIdFunc: testAccSecretVersionImportStateIdFunc(resourceName),
				ExpectError:       regexache.MustCompile(`DecryptionFailure`),
			},
		},
	})
}

// An undecryptable AWSCURRENT version breaks the secret for every consumer and remains an error.
func TestAccSecretsManagerSecretVersion_kmsKeyUnavailableCurrentVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	var keyID string
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_kmsKey(rName, "test-string", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					func(s *terraform.State) error {
						keyID = s.RootModule().Resources["aws_kms_key.test"].Primary.ID
						return nil
					},
				),
			},
			{
				Config:      testAccSecretVersionConfig_kmsKey(rName, "test-string", false),
				ExpectError: regexache.MustCompile(`DecryptionFailure`),
			},
			{
				// Re-enable the key outside Terraform; refresh would fail otherwise.
				PreConfig: func() {
					input := kms.EnableKeyInput{
						KeyId: aws.String(keyID),
					}
					if _, err := acctest.ProviderMeta(ctx, t).KMSClient(ctx).EnableKey(ctx, &input); err != nil {
						t.Fatalf("enabling KMS Key (%s): %s", keyID, err)
					}

					conn := acctest.ProviderMeta(ctx, t).SecretsManagerClient(ctx)
					_, err := tfresource.RetryWhenIsA[*secretsmanager.GetSecretValueOutput, *types.DecryptionFailure](ctx, 2*time.Minute, func(ctx context.Context) (*secretsmanager.GetSecretValueOutput, error) {
						return tfsecretsmanager.FindSecretVersionByTwoPartKey(ctx, conn, aws.ToString(version.ARN), aws.ToString(version.VersionId))
					})
					if err != nil {
						t.Fatalf("waiting for KMS Key (%s) enable: %s", keyID, err)
					}
				},
				Config: testAccSecretVersionConfig_kmsKey(rName, "test-string", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
				),
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_string(rName, "test-string"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					acctest.CheckSDKResourceDisappears(ctx, t, tfsecretsmanager.ResourceSecretVersion(), resourceName), // nosemgrep:ci.semgrep.acctest.disappears-expect-resource-action
				),
				// Unlike most resources, the Delete function for
				// aws_secretsmanager_secret_version does not actually delete
				// the underlying AWS resource: AWS does not permit removing
				// the AWSCURRENT staging label, so when no other staging
				// labels are set the version remains in place. As a result,
				// post-refresh the resource is still present and consistent
				// with config, so the planned action is NoOp rather than
				// Create.
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("aws_secretsmanager_secret_version.test", plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("aws_secretsmanager_secret_version.test", plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_Disappears_secret(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_string(rName, "test-string"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					acctest.CheckSDKResourceDisappears(ctx, t, tfsecretsmanager.ResourceSecret(), secretResourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("aws_secretsmanager_secret_version.test", plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("aws_secretsmanager_secret_version.test", plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_UpdateForcesReplacement_string(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_string(rName, "test-string"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
				),
			},
			{
				Config: testAccSecretVersionConfig_string(rName, "test-string-updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string-updated"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

// TestAccSecretsManagerSecretVersion_unknownSecretString reproduces issue
// https://github.com/hashicorp/terraform-provider-aws/issues/47907
func TestAccSecretsManagerSecretVersion_unknownSecretString(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: create with a known `secret_string`.
			{
				Config: testAccSecretVersionConfig_string(rName, "initial-value"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "initial-value"),
				),
			},
			// Step 2: introduce an upstream resource (`aws_secretsmanager_secret.upstream`)
			// that is being created in this same apply and whose ARN is consumed
			// by `secret_string`. The ARN is unknown at plan time, mirroring
			// the regression scenario in the issue. With the fix, the plan
			// shows "Replace" upfront and the apply succeeds.
			{
				Config: testAccSecretVersionConfig_unknownSecretString(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttrSet(resourceName, "secret_string"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

// TestAccSecretsManagerSecretVersion_unknownSecretStringWriteOnlyVersion
// reproduces the rotation scenario reported in the comments on issue
// https://github.com/hashicorp/terraform-provider-aws/issues/47907
func TestAccSecretsManagerSecretVersion_unknownSecretStringWriteOnlyVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: create with a known `secret_string_wo` and version.
			{
				Config: testAccSecretVersionConfig_stringWriteOnly(rName, "initial-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string_wo_version", "1"),
				),
			},
			// Step 2: derive `secret_string_wo_version` from an upstream
			// resource being created in the same apply, making it unknown at
			// plan time.
			{
				Config: testAccSecretVersionConfig_unknownSecretStringWriteOnlyVersion(rName, "rotated-secret"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttrSet(resourceName, "secret_string_wo_version"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_multipleVersions(t *testing.T) {
	ctx := acctest.Context(t)
	var version1, version2, version3 secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resource1Name := "aws_secretsmanager_secret_version.test1"
	resource2Name := "aws_secretsmanager_secret_version.test2"
	resource3Name := "aws_secretsmanager_secret_version.test3"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_multipleVersions(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resource1Name, &version1),
					resource.TestCheckResourceAttr(resource1Name, "version_stages.#", "1"),
					resource.TestCheckTypeSetElemAttr(resource1Name, "version_stages.*", "one"),
					testAccCheckSecretVersionExists(ctx, t, resource2Name, &version2),
					resource.TestCheckResourceAttr(resource2Name, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resource2Name, "version_stages.*", "two"),
					resource.TestCheckTypeSetElemAttr(resource2Name, "version_stages.*", "2"),
					testAccCheckSecretVersionExists(ctx, t, resource3Name, &version3),
					resource.TestCheckResourceAttr(resource3Name, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resource3Name, "version_stages.*", "three"),
					resource.TestCheckTypeSetElemAttr(resource3Name, "version_stages.*", "AWSCURRENT"),
				),
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_StringWriteOnly_changeWOVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			// This is the `basic` test for `secret_string_wo`
			{
				Config: testAccSecretVersionConfig_stringWriteOnly(rName, "test-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, "test-secret"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "has_secret_string_wo", acctest.CtTrue),
					resource.TestCheckResourceAttrPair(resourceName, "secret_id", secretResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "secret_binary", ""),
					resource.TestCheckResourceAttr(resourceName, "secret_string", ""),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckResourceAttr(resourceName, "secret_string_wo_version", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "version_id"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
				),
			},
			{
				Config: testAccSecretVersionConfig_stringWriteOnly(rName, "test-secret2", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, "test-secret2"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, secretResourceName, names.AttrARN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_StringWriteOnly_sameWOVersion(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_stringWriteOnly(rName, "test-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, "test-secret"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, resourceName, "secret_arn"),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
				),
			},
			{
				Config: testAccSecretVersionConfig_stringWriteOnly(rName, "test-secret2", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, "test-secret"),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_stringWriteOnlyLimitedPermissions(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
			acctest.PreCheckAssumeRoleARN(t)
		},
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_stringWriteOnlyLimitedPermissions(rName, "test-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, "test-secret"),
					resource.TestCheckResourceAttr(resourceName, "has_secret_string_wo", acctest.CtTrue),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
				),
			},
			{
				Config: testAccSecretVersionConfig_string(rName, "test-string"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
				),
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_stringWriteOnly_stages(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_stringWriteOnly_stagesSingle(rName, "test-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "one"),
				),
			},
			{
				Config: testAccSecretVersionConfig_stringWriteOnly_stagesSingleUpdated(rName, "test-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "two"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: testAccSecretVersionConfig_stringWriteOnly_stagesMultiple(rName, "test-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "two"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "one"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_binaryWriteOnly(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_binaryWriteOnly(rName, "test-binary", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionBinaryValueEqual(&version, "test-binary"),
					resource.TestCheckResourceAttr(resourceName, "has_secret_binary_wo", acctest.CtTrue),
					resource.TestCheckNoResourceAttr(resourceName, "has_secret_string_wo"),
					resource.TestCheckResourceAttrPair(resourceName, "secret_arn", secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "secret_binary", ""),
					resource.TestCheckNoResourceAttr(resourceName, "secret_binary_wo"),
					resource.TestCheckResourceAttr(resourceName, "secret_binary_wo_version", "1"),
					resource.TestCheckResourceAttr(resourceName, "secret_string", ""),
					resource.TestCheckResourceAttrSet(resourceName, "version_id"),
					resource.TestCheckResourceAttr(resourceName, "version_stages.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "version_stages.*", "AWSCURRENT"),
				),
			},
			{
				Config: testAccSecretVersionConfig_binaryWriteOnly(rName, "test-binary2", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionBinaryValueEqual(&version, "test-binary"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config: testAccSecretVersionConfig_binaryWriteOnly(rName, "test-binary2", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionBinaryValueEqual(&version, "test-binary2"),
					resource.TestCheckResourceAttr(resourceName, "secret_binary_wo_version", "2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_binaryWriteOnly_convert(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSecretVersionConfig_stringWriteOnly(rName, "test-secret", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, "test-secret"),
					resource.TestCheckResourceAttr(resourceName, "has_secret_string_wo", acctest.CtTrue),
					resource.TestCheckNoResourceAttr(resourceName, "secret_binary_wo_version"),
				),
			},
			{
				Config: testAccSecretVersionConfig_binaryWriteOnly(rName, "test-binary", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionBinaryValueEqual(&version, "test-binary"),
					resource.TestCheckResourceAttr(resourceName, "has_secret_binary_wo", acctest.CtTrue),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo_version"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
			{
				Config: testAccSecretVersionConfig_string(rName, "test-string"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", "test-string"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_binary_wo_version"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_ConvertStringToStringWriteOnly_noChange(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"
	secretValue := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Create with `secret_string`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_string(rName, secretValue),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", secretValue),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo_version"),
				),
			},
			// Step 2: Convert to `secret_string_wo`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_stringWriteOnly(rName, secretValue, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, secretValue),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "secret_string", ""),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckResourceAttr(resourceName, "secret_string_wo_version", "1"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_ConvertStringToStringWriteOnly_withChange(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"
	secretValue := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	secretValueUpdated := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Create with `secret_string`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_string(rName, secretValue),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", secretValue),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo_version"),
				),
			},
			// Step 2: Convert to `secret_string_wo`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_stringWriteOnly(rName, secretValueUpdated, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, secretValueUpdated),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "secret_string", ""),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckResourceAttr(resourceName, "secret_string_wo_version", "1"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_ConvertStringWriteOnlyToString_noChange(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"
	secretValue := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Create with `secret_string_wo`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_stringWriteOnly(rName, secretValue, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, secretValue),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "secret_string", ""),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckResourceAttr(resourceName, "secret_string_wo_version", "1"),
				),
			},
			// Step 2: Convert to `secret_string`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_string(rName, secretValue),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", secretValue),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo_version"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func TestAccSecretsManagerSecretVersion_ConvertStringWriteOnlyToString_withChange(t *testing.T) {
	ctx := acctest.Context(t)
	var version secretsmanager.GetSecretValueOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_secretsmanager_secret_version.test"
	secretResourceName := "aws_secretsmanager_secret.test"
	secretValue := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	secretValueUpdated := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:   func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck: acctest.ErrorCheck(t, names.SecretsManagerServiceID),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfcversion.Must(tfcversion.NewVersion("1.11.0"))),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecretVersionDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Create with `secret_string_wo`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_stringWriteOnly(rName, secretValue, 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					testAccCheckSecretVersionWriteOnlyValueEqual(t, &version, secretValue),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, secretResourceName, names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "secret_string", ""),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckResourceAttr(resourceName, "secret_string_wo_version", "0"),
				),
			},
			// Step 2: Convert to `secret_string`
			{
				Config: testAccSecretVersionConfig_convertStringToStringWriteOnly_string(rName, secretValueUpdated),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSecretVersionExists(ctx, t, resourceName, &version),
					resource.TestCheckResourceAttr(resourceName, "secret_string", secretValueUpdated),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo"),
					resource.TestCheckNoResourceAttr(resourceName, "secret_string_wo_version"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func testAccCheckSecretVersionDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).SecretsManagerClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_secretsmanager_secret_version" {
				continue
			}

			output, err := tfsecretsmanager.FindSecretVersionByTwoPartKey(ctx, conn, rs.Primary.Attributes["secret_id"], rs.Primary.Attributes["version_id"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			if len(output.VersionStages) == 0 || (len(output.VersionStages) == 1 && (output.VersionStages[0] == "AWSCURRENT" || output.VersionStages[0] == "AWSPREVIOUS")) {
				continue
			}

			return fmt.Errorf("Secrets Manager Secret Version %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckSecretVersionExists(ctx context.Context, t *testing.T, n string, v *secretsmanager.GetSecretValueOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).SecretsManagerClient(ctx)

		output, err := tfsecretsmanager.FindSecretVersionByTwoPartKey(ctx, conn, rs.Primary.Attributes["secret_id"], rs.Primary.Attributes["version_id"])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccSecretVersionImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return fmt.Sprintf("%s|%s", rs.Primary.Attributes["secret_id"], rs.Primary.Attributes["version_id"]), nil
	}
}

func testAccCheckSecretVersionWriteOnlyValueEqual(t *testing.T, param *secretsmanager.GetSecretValueOutput, writeOnlyValue string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if aws.ToString(param.SecretString) != writeOnlyValue {
			t.Fatalf("Expected SecretsManger SecretString to be %v, but got %v", writeOnlyValue, aws.ToString(param.SecretString))
		}
		return nil
	}
}

func testAccCheckSecretVersionBinaryValueEqual(v *secretsmanager.GetSecretValueOutput, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := string(v.SecretBinary); got != want {
			return fmt.Errorf("SecretBinary = %q, want %q", got, want)
		}
		return nil
	}
}

func testAccSecretVersionConfig_string(rName, secret string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = %[2]q
}
`, rName, secret)
}

func testAccSecretVersionConfig_stringWriteOnly(rName, secret string, version int) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_string_wo         = %[2]q
  secret_string_wo_version = %[3]d
}
`, rName, secret, version)
}

func testAccSecretVersionConfig_stringWriteOnlyLimitedPermissions(rName, secret string, version int) string {
	policy := `{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "secretsmanager:CreateSecret",
        "secretsmanager:DeleteSecret",
        "secretsmanager:DescribeSecret",
        "secretsmanager:GetResourcePolicy",
        "secretsmanager:ListSecretVersionIds",
        "secretsmanager:PutSecretValue"
      ],
      "Resource": "*"
    }
  ]
}`

	return acctest.ConfigCompose(
		acctest.ConfigAssumeRolePolicy(policy),
		fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_string_wo         = %[2]q
  secret_string_wo_version = %[3]d
}
`, rName, secret, version),
	)
}

func testAccSecretVersionConfig_binary(rName string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_binary = base64encode("test-binary")
}
`, rName)
}

func testAccSecretVersionConfig_binaryWriteOnly(rName, secret string, version int) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_binary_wo         = base64encode(%[2]q)
  secret_binary_wo_version = %[3]d
}
`, rName, secret, version)
}

func testAccSecretVersionConfig_kmsKey(rName, secret string, enabled bool) string {
	return fmt.Sprintf(`
resource "aws_kms_key" "test" {
  description             = %[1]q
  deletion_window_in_days = 7
  is_enabled              = %[3]t
}

resource "aws_secretsmanager_secret" "test" {
  name       = %[1]q
  kms_key_id = aws_kms_key.test.key_id
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = %[2]q
}
`, rName, secret, enabled)
}

func testAccSecretVersionConfig_kmsKeyRotation(rName, secretKey string, oldKeyExists bool, versionStages string) string {
	var oldKey string
	if oldKeyExists {
		oldKey = fmt.Sprintf(`
resource "aws_kms_key" "old" {
  description             = "%[1]s-old"
  deletion_window_in_days = 7
}
`, rName)
	}

	return oldKey + fmt.Sprintf(`
resource "aws_kms_key" "new" {
  description             = "%[1]s-new"
  deletion_window_in_days = 7
}

resource "aws_secretsmanager_secret" "test" {
  name                    = %[1]q
  kms_key_id              = aws_kms_key.%[2]s.key_id
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "test-string"
  %[3]s
}
`, rName, secretKey, versionStages)
}

func testAccSecretVersionConfig_stagesSingle(rName string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "test-string"

  version_stages = ["one", "AWSCURRENT"]
}
`, rName)
}

func testAccSecretVersionConfig_stagesSingleUpdated(rName string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "test-string"

  version_stages = ["two", "AWSCURRENT"]
}
`, rName)
}

func testAccSecretVersionConfig_stagesMultiple(rName string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "test-string"

  version_stages = ["one", "two", "AWSCURRENT"]
}
`, rName)
}

func testAccSecretVersionConfig_multipleVersions(rName string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test1" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "test1"

  version_stages = ["one"]

  lifecycle {
    ignore_changes = [version_stages] # "AWSPREVIOUS"
  }
}

resource "aws_secretsmanager_secret_version" "test2" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "test2"

  version_stages = ["two", "2"]

  depends_on = [aws_secretsmanager_secret_version.test1]

  lifecycle {
    ignore_changes = [version_stages] # "AWSPREVIOUS"
  }
}

resource "aws_secretsmanager_secret_version" "test3" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "test3"

  version_stages = ["three", "AWSCURRENT"]

  depends_on = [aws_secretsmanager_secret_version.test2]
}
`, rName)
}

func testAccSecretVersionConfig_stringWriteOnly_stagesSingle(rName, secret string, version int) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_string_wo         = %[2]q
  secret_string_wo_version = %[3]d

  version_stages = ["one", "AWSCURRENT"]
}
`, rName, secret, version)
}

func testAccSecretVersionConfig_stringWriteOnly_stagesSingleUpdated(rName, secret string, version int) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_string_wo         = %[2]q
  secret_string_wo_version = %[3]d

  version_stages = ["two", "AWSCURRENT"]
}
`, rName, secret, version)
}

func testAccSecretVersionConfig_stringWriteOnly_stagesMultiple(rName, secret string, version int) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_string_wo         = %[2]q
  secret_string_wo_version = %[3]d

  version_stages = ["one", "two", "AWSCURRENT"]
}
`, rName, secret, version)
}

func testAccSecretVersionConfig_convertStringToStringWriteOnly_string(rName, secret string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = %[2]q
}

resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}
`, rName, secret)
}

func testAccSecretVersionConfig_convertStringToStringWriteOnly_stringWriteOnly(rName, secret string, version int) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_string_wo         = %[2]q
  secret_string_wo_version = %[3]d
}

resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}
`, rName, secret, version)
}

// testAccSecretVersionConfig_unknownSecretString returns a configuration in
// which `secret_string` references a resource being created in the same plan
// (`aws_secretsmanager_secret.upstream`). Its ARN is unknown at plan time,
// reproducing the conditions under which issue #47907 fires.
func testAccSecretVersionConfig_unknownSecretString(rName string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret" "upstream" {
  name = "%[1]s-upstream"
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = aws_secretsmanager_secret.upstream.arn
}
`, rName)
}

// testAccSecretVersionConfig_unknownSecretStringWriteOnlyVersion returns a
// configuration in which `secret_string_wo_version` is derived from a string
// length of an upstream resource's ARN (computed, unknown at plan time).
func testAccSecretVersionConfig_unknownSecretStringWriteOnlyVersion(rName, secret string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name = %[1]q
}

resource "aws_secretsmanager_secret" "upstream" {
  name = "%[1]s-upstream"
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id                = aws_secretsmanager_secret.test.id
  secret_string_wo         = %[2]q
  secret_string_wo_version = length(aws_secretsmanager_secret.upstream.arn)
}
`, rName, secret)
}
