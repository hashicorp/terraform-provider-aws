// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package s3

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	awstypes "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
)

// TestFlattenBucketLifecycleConfigurationResource_wholeBucketFilter checks that a
// whole-bucket rule returned by an S3-compatible backend as the deprecated
// rule-level Prefix (e.g. Ceph RADOS Gateway) flattens to the same state as the
// rule returned by AWS, when the planned or prior rule has a whole-bucket filter.
func TestFlattenBucketLifecycleConfigurationResource_wholeBucketFilter(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	output := func(rules ...awstypes.LifecycleRule) *s3.GetBucketLifecycleConfigurationOutput {
		return &s3.GetBucketLifecycleConfigurationOutput{Rules: rules}
	}
	rule := func(id string, filter *awstypes.LifecycleRuleFilter, prefix *string) awstypes.LifecycleRule {
		return awstypes.LifecycleRule{
			ID:         aws.String(id),
			Status:     awstypes.ExpirationStatusEnabled,
			Expiration: &awstypes.LifecycleExpiration{Days: aws.Int32(90)},
			Filter:     filter,
			Prefix:     prefix,
		}
	}
	emptyPrefixFilter := func() *awstypes.LifecycleRuleFilter {
		return &awstypes.LifecycleRuleFilter{Prefix: aws.String("")}
	}

	// flatten returns the model flattened from output, starting from prior.
	flatten := func(t *testing.T, output *s3.GetBucketLifecycleConfigurationOutput, prior *bucketLifecycleConfigurationResourceModel) *bucketLifecycleConfigurationResourceModel {
		t.Helper()

		var data bucketLifecycleConfigurationResourceModel
		if prior != nil {
			data = *prior
		}
		if diags := flattenBucketLifecycleConfigurationResource(ctx, output, &data); diags.HasError() {
			t.Fatalf("flattening: %v", diags)
		}

		return &data
	}

	// The state AWS produces: filter {} (or filter { prefix = "" }) on rule-1,
	// and no filter on rule-2.
	awsOutput := output(
		rule("rule-1", emptyPrefixFilter(), nil),
		rule("rule-2", &awstypes.LifecycleRuleFilter{}, nil),
	)
	awsState := flatten(t, awsOutput, nil)

	// The same rules as Ceph RADOS Gateway returns them.
	rgwOutput := func() *s3.GetBucketLifecycleConfigurationOutput {
		return output(
			rule("rule-1", nil, aws.String("")),
			rule("rule-2", nil, aws.String("")),
		)
	}

	t.Run("prior whole-bucket filter is restored", func(t *testing.T) {
		t.Parallel()

		got := flatten(t, rgwOutput(), awsState)
		if diff := cmp.Diff(awsState.Rules, got.Rules); diff != "" {
			t.Errorf("unexpected rules (-want +got):\n%s", diff)
		}
	})

	t.Run("prior whole-bucket filter is restored from an empty filter", func(t *testing.T) {
		t.Parallel()

		// A backend that returns the rule as an empty <Filter></Filter>.
		got := flatten(t, output(
			rule("rule-1", &awstypes.LifecycleRuleFilter{}, nil),
			rule("rule-2", &awstypes.LifecycleRuleFilter{}, nil),
		), awsState)
		if diff := cmp.Diff(awsState.Rules, got.Rules); diff != "" {
			t.Errorf("unexpected rules (-want +got):\n%s", diff)
		}
	})

	t.Run("output is not modified", func(t *testing.T) {
		t.Parallel()

		out := rgwOutput()
		flatten(t, out, awsState)
		if out.Rules[0].Filter != nil {
			t.Errorf("output rule-1 Filter = %v, want nil", out.Rules[0].Filter)
		}
	})

	t.Run("no prior state", func(t *testing.T) {
		t.Parallel()

		// On import there is nothing to restore from, so both rules flatten
		// with no filter, as before.
		want := flatten(t, output(
			rule("rule-1", &awstypes.LifecycleRuleFilter{}, nil),
			rule("rule-2", &awstypes.LifecycleRuleFilter{}, nil),
		), nil)
		got := flatten(t, rgwOutput(), nil)
		if diff := cmp.Diff(want.Rules, got.Rules); diff != "" {
			t.Errorf("unexpected rules (-want +got):\n%s", diff)
		}
	})

	t.Run("prior non-empty filter is not restored", func(t *testing.T) {
		t.Parallel()

		// A rule whose filter selected some objects is now returned as
		// applying to the whole bucket: that is drift and must show as such.
		prior := flatten(t, output(
			rule("rule-1", &awstypes.LifecycleRuleFilter{Prefix: aws.String("logs/")}, nil),
		), nil)
		got := flatten(t, output(rule("rule-1", nil, aws.String(""))), prior)

		rules, diags := got.Rules.ToSlice(ctx)
		if diags.HasError() {
			t.Fatalf("reading rules: %v", diags)
		}
		if !rules[0].Filter.IsNull() {
			t.Errorf("rule-1 filter = %v, want null", rules[0].Filter)
		}
	})

	t.Run("prior whole-bucket filter is restored after prefix normalization", func(t *testing.T) {
		t.Parallel()

		// The shape findBucketLifecycleConfiguration passes on: the empty
		// rule-level Prefix already normalized to nil.
		got := flatten(t, output(
			rule("rule-1", nil, nil),
			rule("rule-2", nil, nil),
		), awsState)
		if diff := cmp.Diff(awsState.Rules, got.Rules); diff != "" {
			t.Errorf("unexpected rules (-want +got):\n%s", diff)
		}
	})

	// A rule whose prior filter selected the whole bucket is now returned with a
	// narrower filter, e.g. after an out-of-band change. That is drift: the rule
	// must flatten as returned, not be restored to a whole-bucket filter.
	for name, narrowed := range map[string]awstypes.LifecycleRule{
		"prior whole-bucket filter, returned with a filter prefix": rule("rule-1", &awstypes.LifecycleRuleFilter{Prefix: aws.String("logs/")}, nil),
		"prior whole-bucket filter, returned with a rule prefix":   rule("rule-1", nil, aws.String("logs/")),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			out := output(narrowed, rule("rule-2", nil, aws.String("")))
			want := flatten(t, out, nil)
			got := flatten(t, out, awsState)
			if diff := cmp.Diff(want.Rules, got.Rules); diff != "" {
				t.Errorf("unexpected rules (-want +got):\n%s", diff)
			}
		})
	}

	t.Run("AWS output is unchanged", func(t *testing.T) {
		t.Parallel()

		var want bucketLifecycleConfigurationResourceModel
		if diags := fwflex.Flatten(ctx, awsOutput, &want); diags.HasError() {
			t.Fatalf("flattening: %v", diags)
		}
		got := flatten(t, awsOutput, awsState)
		if diff := cmp.Diff(want.Rules, got.Rules); diff != "" {
			t.Errorf("unexpected rules (-want +got):\n%s", diff)
		}
	})
}

func TestIsFilterModelWholeBucket(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// filter returns a filter model as the plan modifiers leave filter {}:
	// prefix "", sizes null, no and or tag blocks.
	filter := func() lifecycleRuleFilterModel {
		return lifecycleRuleFilterModel{
			And:                   fwtypes.NewListNestedObjectValueOfNull[lifecycleRuleAndOperatorModel](ctx),
			ObjectSizeGreaterThan: types.Int64Null(),
			ObjectSizeLessThan:    types.Int64Null(),
			Prefix:                types.StringValue(""),
			Tag:                   fwtypes.NewListNestedObjectValueOfNull[tagModel](ctx),
		}
	}

	testCases := map[string]struct {
		modify func(*lifecycleRuleFilterModel)
		want   bool
	}{
		"empty filter": {
			modify: func(*lifecycleRuleFilterModel) {},
			want:   true,
		},
		"null prefix": {
			modify: func(v *lifecycleRuleFilterModel) { v.Prefix = types.StringNull() },
			want:   true,
		},
		// A configured size that is not known until apply.
		"unknown size": {
			modify: func(v *lifecycleRuleFilterModel) { v.ObjectSizeGreaterThan = types.Int64Unknown() },
			want:   false,
		},
		"non-empty prefix": {
			modify: func(v *lifecycleRuleFilterModel) { v.Prefix = types.StringValue("logs/") },
			want:   false,
		},
		"unknown prefix": {
			modify: func(v *lifecycleRuleFilterModel) { v.Prefix = types.StringUnknown() },
			want:   false,
		},
		"object size greater than zero": {
			modify: func(v *lifecycleRuleFilterModel) {
				v.Prefix = types.StringNull()
				v.ObjectSizeGreaterThan = types.Int64Value(0)
			},
			want: false,
		},
		"object size less than": {
			modify: func(v *lifecycleRuleFilterModel) { v.ObjectSizeLessThan = types.Int64Value(1024) },
			want:   false,
		},
		"and": {
			modify: func(v *lifecycleRuleFilterModel) {
				v.And = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lifecycleRuleAndOperatorModel{
					ObjectSizeGreaterThan: types.Int64Value(0),
					ObjectSizeLessThan:    types.Int64Null(),
					Prefix:                types.StringValue("logs/"),
					Tags:                  tftags.Null,
				})
			},
			want: false,
		},
		"tag": {
			modify: func(v *lifecycleRuleFilterModel) {
				v.Tag = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tagModel{
					Key:   types.StringValue("k"),
					Value: types.StringValue("v"),
				})
			},
			want: false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			v := filter()
			tc.modify(&v)
			if got := isFilterModelWholeBucket(&v); got != tc.want {
				t.Errorf("isFilterModelWholeBucket() = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestNormalizeLifecycleRulePrefixes(t *testing.T) {
	t.Parallel()

	rules := []awstypes.LifecycleRule{
		{ID: aws.String("nil"), Prefix: nil},
		{ID: aws.String("empty"), Prefix: aws.String("")},
		{ID: aws.String("non-empty"), Prefix: aws.String("logs/")},
	}
	normalizeLifecycleRulePrefixes(rules)

	want := map[string]*string{
		"nil":       nil,
		"empty":     nil,
		"non-empty": aws.String("logs/"),
	}
	for _, rule := range rules {
		id := aws.ToString(rule.ID)
		if diff := cmp.Diff(want[id], rule.Prefix); diff != "" {
			t.Errorf("rule %s: unexpected Prefix (-want +got):\n%s", id, diff)
		}
	}
}

func TestEmptyFilterPlanModifier(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	object := func(t *testing.T, v lifecycleRuleFilterModel) types.Object {
		t.Helper()

		o, diags := fwtypes.NewObjectValueOf(ctx, &v)
		if diags.HasError() {
			t.Fatalf("building object: %v", diags)
		}
		return o.ObjectValue
	}

	// filter {} in the configuration.
	config := lifecycleRuleFilterModel{
		And:                   fwtypes.NewListNestedObjectValueOfNull[lifecycleRuleAndOperatorModel](ctx),
		ObjectSizeGreaterThan: types.Int64Null(),
		ObjectSizeLessThan:    types.Int64Null(),
		Prefix:                types.StringNull(),
		Tag:                   fwtypes.NewListNestedObjectValueOfNull[tagModel](ctx),
	}
	// The prior state of filter { object_size_greater_than = 0 }.
	state := config
	state.ObjectSizeGreaterThan = types.Int64Value(0)
	// The plan before modification: the Computed attributes are unknown.
	plan := config
	plan.ObjectSizeGreaterThan = types.Int64Unknown()
	plan.ObjectSizeLessThan = types.Int64Unknown()
	plan.Prefix = types.StringUnknown()

	request := planmodifier.ObjectRequest{
		ConfigValue: object(t, config),
		PlanValue:   object(t, plan),
		StateValue:  object(t, state),
	}
	response := planmodifier.ObjectResponse{
		PlanValue: request.PlanValue,
	}
	emptyFilterPlanModifier().PlanModifyObject(ctx, request, &response)
	if response.Diagnostics.HasError() {
		t.Fatalf("modifying plan: %v", response.Diagnostics)
	}

	var got lifecycleRuleFilterModel
	if diags := response.PlanValue.As(ctx, &got, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("reading plan: %v", diags)
	}
	want := config
	want.Prefix = types.StringValue("")
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("unexpected plan (-want +got):\n%s", diff)
	}
}
