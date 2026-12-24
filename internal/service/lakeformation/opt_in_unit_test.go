// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package lakeformation

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/lakeformation/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func newNullOptInResourceData(ctx context.Context) *resourceData {
	return &resourceData{
		Catalog:          fwtypes.NewListNestedObjectValueOfNull[catalogOptIn](ctx),
		DataCellsFilter:  fwtypes.NewListNestedObjectValueOfNull[dataCellsFilterOptIn](ctx),
		DataLocation:     fwtypes.NewListNestedObjectValueOfNull[dataLocationOptIn](ctx),
		Database:         fwtypes.NewListNestedObjectValueOfNull[databaseOptIn](ctx),
		LFTag:            fwtypes.NewListNestedObjectValueOfNull[lfTagOptIn](ctx),
		LFTagExpression:  fwtypes.NewListNestedObjectValueOfNull[lfTagExpressionOptIn](ctx),
		LFTagPolicy:      fwtypes.NewListNestedObjectValueOfNull[lfTagPolicyOptIn](ctx),
		Table:            fwtypes.NewListNestedObjectValueOfNull[tableOptIn](ctx),
		TableWithColumns: fwtypes.NewListNestedObjectValueOfNull[tableWithColumnsOptIn](ctx),
	}
}

func TestSetDefaultOptInCatalogID(t *testing.T) {
	t.Parallel()

	const (
		defaultAccountID  = "111122223333"
		explicitAccountID = "999999999999"
	)

	testCases := []struct {
		name     string
		build    func(context.Context) *resourceData
		extract  func(context.Context, *resourceData) types.String
		expected string
	}{
		{
			name: "database null",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.Database = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &databaseOptIn{
					CatalogID: types.StringNull(),
					Name:      types.StringValue("test_db"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.Database.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "database unknown",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.Database = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &databaseOptIn{
					CatalogID: types.StringUnknown(),
					Name:      types.StringValue("test_db"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.Database.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "database explicit",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.Database = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &databaseOptIn{
					CatalogID: types.StringValue(explicitAccountID),
					Name:      types.StringValue("test_db"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.Database.ToPtr(ctx)
				return v.CatalogID
			},
			expected: explicitAccountID,
		},
		{
			name: "table null",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.Table = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tableOptIn{
					CatalogID:    types.StringNull(),
					DatabaseName: types.StringValue("test_db"),
					Name:         types.StringValue("test_table"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.Table.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "table unknown",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.Table = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tableOptIn{
					CatalogID:    types.StringUnknown(),
					DatabaseName: types.StringValue("test_db"),
					Name:         types.StringValue("test_table"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.Table.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "table explicit",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.Table = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tableOptIn{
					CatalogID:    types.StringValue(explicitAccountID),
					DatabaseName: types.StringValue("test_db"),
					Name:         types.StringValue("test_table"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.Table.ToPtr(ctx)
				return v.CatalogID
			},
			expected: explicitAccountID,
		},
		{
			name: "table_with_columns null",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.TableWithColumns = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tableWithColumnsOptIn{
					CatalogID:      types.StringNull(),
					ColumnNames:    fwtypes.NewSetValueOfNull[types.String](ctx),
					ColumnWildcard: fwtypes.NewListNestedObjectValueOfNull[columnWildcardDataOptIn](ctx),
					DatabaseName:   types.StringValue("test_db"),
					Name:           types.StringValue("test_table"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.TableWithColumns.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "table_with_columns unknown",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.TableWithColumns = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tableWithColumnsOptIn{
					CatalogID:      types.StringUnknown(),
					ColumnNames:    fwtypes.NewSetValueOfNull[types.String](ctx),
					ColumnWildcard: fwtypes.NewListNestedObjectValueOfNull[columnWildcardDataOptIn](ctx),
					DatabaseName:   types.StringValue("test_db"),
					Name:           types.StringValue("test_table"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.TableWithColumns.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "table_with_columns explicit",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.TableWithColumns = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tableWithColumnsOptIn{
					CatalogID:      types.StringValue(explicitAccountID),
					ColumnNames:    fwtypes.NewSetValueOfNull[types.String](ctx),
					ColumnWildcard: fwtypes.NewListNestedObjectValueOfNull[columnWildcardDataOptIn](ctx),
					DatabaseName:   types.StringValue("test_db"),
					Name:           types.StringValue("test_table"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.TableWithColumns.ToPtr(ctx)
				return v.CatalogID
			},
			expected: explicitAccountID,
		},
		{
			name: "lf_tag_expression null",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.LFTagExpression = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lfTagExpressionOptIn{
					CatalogID: types.StringNull(),
					Name:      types.StringValue("test_expr"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.LFTagExpression.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "lf_tag_expression unknown",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.LFTagExpression = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lfTagExpressionOptIn{
					CatalogID: types.StringUnknown(),
					Name:      types.StringValue("test_expr"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.LFTagExpression.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "lf_tag_expression explicit",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.LFTagExpression = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lfTagExpressionOptIn{
					CatalogID: types.StringValue(explicitAccountID),
					Name:      types.StringValue("test_expr"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.LFTagExpression.ToPtr(ctx)
				return v.CatalogID
			},
			expected: explicitAccountID,
		},
		{
			name: "lf_tag unknown",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.LFTag = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lfTagOptIn{
					CatalogID: types.StringUnknown(),
					TagKey:    types.StringValue("env"),
					TagValues: fwtypes.NewSetValueOfNull[types.String](ctx),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.LFTag.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "lf_tag explicit",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.LFTag = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lfTagOptIn{
					CatalogID: types.StringValue(explicitAccountID),
					TagKey:    types.StringValue("env"),
					TagValues: fwtypes.NewSetValueOfNull[types.String](ctx),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.LFTag.ToPtr(ctx)
				return v.CatalogID
			},
			expected: explicitAccountID,
		},
		{
			name: "lf_tag_policy unknown",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.LFTagPolicy = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lfTagPolicyOptIn{
					CatalogID:    types.StringUnknown(),
					ResourceType: fwtypes.StringEnumValue(awstypes.ResourceTypeDatabase),
					Expression:   fwtypes.NewListValueOfNull[types.String](ctx),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.LFTagPolicy.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "lf_tag_policy explicit",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.LFTagPolicy = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &lfTagPolicyOptIn{
					CatalogID:    types.StringValue(explicitAccountID),
					ResourceType: fwtypes.StringEnumValue(awstypes.ResourceTypeDatabase),
					Expression:   fwtypes.NewListValueOfNull[types.String](ctx),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.LFTagPolicy.ToPtr(ctx)
				return v.CatalogID
			},
			expected: explicitAccountID,
		},
		{
			name: "data_location unknown",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.DataLocation = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &dataLocationOptIn{
					CatalogID:   types.StringUnknown(),
					ResourceArn: types.StringValue("arn:test:s3:::example-bucket"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.DataLocation.ToPtr(ctx)
				return v.CatalogID
			},
			expected: defaultAccountID,
		},
		{
			name: "data_location explicit",
			build: func(ctx context.Context) *resourceData {
				rd := newNullOptInResourceData(ctx)
				rd.DataLocation = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &dataLocationOptIn{
					CatalogID:   types.StringValue(explicitAccountID),
					ResourceArn: types.StringValue("arn:test:s3:::example-bucket"),
				})
				return rd
			},
			extract: func(ctx context.Context, rd *resourceData) types.String {
				v, _ := rd.DataLocation.ToPtr(ctx)
				return v.CatalogID
			},
			expected: explicitAccountID,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			plan := optInResourceModel{
				Resource: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, tc.build(ctx)),
			}

			diags := setDefaultOptInCatalogID(ctx, &plan, defaultAccountID)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}

			rd, d := plan.Resource.ToPtr(ctx)
			if d.HasError() || rd == nil {
				t.Fatalf("failed to read plan.Resource: %v", d)
			}

			got := tc.extract(ctx, rd)
			want := types.StringValue(tc.expected)
			if !got.Equal(want) {
				t.Errorf("CatalogID = %s, want %s", got, want)
			}
		})
	}
}

func TestTableOptInExpand(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name              string
		input             tableOptIn
		expectedCatalogID *string
	}{
		{
			name: "unknown catalog_id expands to nil",
			input: tableOptIn{
				CatalogID:    types.StringUnknown(),
				DatabaseName: types.StringValue("test_db"),
				Name:         types.StringValue("test_table"),
			},
			expectedCatalogID: nil,
		},
		{
			name: "null catalog_id expands to nil",
			input: tableOptIn{
				CatalogID:    types.StringNull(),
				DatabaseName: types.StringValue("test_db"),
				Name:         types.StringValue("test_table"),
			},
			expectedCatalogID: nil,
		},
		{
			name: "known catalog_id expands to pointer",
			input: tableOptIn{
				CatalogID:    types.StringValue("111122223333"),
				DatabaseName: types.StringValue("test_db"),
				Name:         types.StringValue("test_table"),
			},
			expectedCatalogID: aws.String("111122223333"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			expanded, diags := tc.input.Expand(t.Context())
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %v", diags)
			}

			res, ok := expanded.(*awstypes.TableResource)
			if !ok {
				t.Fatalf("expected *awstypes.TableResource, got %T", expanded)
			}

			if tc.expectedCatalogID == nil {
				if res.CatalogId != nil {
					t.Errorf("CatalogId = %q, want nil", *res.CatalogId)
				}
			} else {
				if res.CatalogId == nil || *res.CatalogId != *tc.expectedCatalogID {
					t.Errorf("CatalogId = %v, want %q", res.CatalogId, *tc.expectedCatalogID)
				}
			}

			if aws.ToString(res.DatabaseName) != "test_db" {
				t.Errorf("DatabaseName = %q, want %q", aws.ToString(res.DatabaseName), "test_db")
			}
			if aws.ToString(res.Name) != "test_table" {
				t.Errorf("Name = %q, want %q", aws.ToString(res.Name), "test_table")
			}
		})
	}
}

func TestCatalogIDSchemaOptionalComputedPlanModifiers(t *testing.T) {
	t.Parallel()

	attr := catalogIDSchemaOptionalComputed()

	if !attr.Optional || !attr.Computed {
		t.Fatalf("expected Optional=true and Computed=true, got Optional=%v Computed=%v", attr.Optional, attr.Computed)
	}

	nonNullRaw := tftypes.NewValue(tftypes.Object{}, map[string]tftypes.Value{})

	testCases := []struct {
		name            string
		configValue     types.String
		stateValue      types.String
		planValue       types.String
		expectedPlan    types.String
		expectedReplace bool
	}{
		{
			name:            "omitted config preserves state without replace",
			configValue:     types.StringNull(),
			stateValue:      types.StringValue("111122223333"),
			planValue:       types.StringUnknown(),
			expectedPlan:    types.StringValue("111122223333"),
			expectedReplace: false,
		},
		{
			name:            "configured value change requires replace",
			configValue:     types.StringValue("999999999999"),
			stateValue:      types.StringValue("111122223333"),
			planValue:       types.StringValue("999999999999"),
			expectedPlan:    types.StringValue("999999999999"),
			expectedReplace: true,
		},
		{
			name:            "configured unchanged value does not require replace",
			configValue:     types.StringValue("111122223333"),
			stateValue:      types.StringValue("111122223333"),
			planValue:       types.StringValue("111122223333"),
			expectedPlan:    types.StringValue("111122223333"),
			expectedReplace: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			planVal := tc.planValue
			requiresReplace := false

			for _, mod := range attr.PlanModifiers {
				req := planmodifier.StringRequest{
					ConfigValue: tc.configValue,
					StateValue:  tc.stateValue,
					PlanValue:   planVal,
					State:       tfsdk.State{Raw: nonNullRaw},
					Plan:        tfsdk.Plan{Raw: nonNullRaw},
				}
				resp := &planmodifier.StringResponse{
					PlanValue: planVal,
				}
				mod.PlanModifyString(ctx, req, resp)
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
				}
				planVal = resp.PlanValue
				requiresReplace = requiresReplace || resp.RequiresReplace
			}

			if !planVal.Equal(tc.expectedPlan) {
				t.Errorf("PlanValue = %s, want %s", planVal, tc.expectedPlan)
			}
			if requiresReplace != tc.expectedReplace {
				t.Errorf("RequiresReplace = %v, want %v", requiresReplace, tc.expectedReplace)
			}
		})
	}
}

func TestOptInSchemaCatalogID(t *testing.T) {
	t.Parallel()

	var resp resource.SchemaResponse
	(&optInResource{}).Schema(t.Context(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}

	resourceDataBlock, ok := resp.Schema.Blocks["resource_data"].(schema.ListNestedBlock)
	if !ok {
		t.Fatalf("expected resource_data to be schema.ListNestedBlock, got %T", resp.Schema.Blocks["resource_data"])
	}

	testCases := []struct {
		blockName             string
		expectedPlanModifiers int
	}{
		{
			blockName:             names.AttrDatabase,
			expectedPlanModifiers: 2,
		},
		{
			blockName:             "table",
			expectedPlanModifiers: 2,
		},
		{
			blockName:             "table_with_columns",
			expectedPlanModifiers: 2,
		},
		{
			blockName:             "lf_tag_expression",
			expectedPlanModifiers: 2,
		},
		{
			blockName:             "lf_tag",
			expectedPlanModifiers: 2,
		},
		{
			blockName:             "lf_tag_policy",
			expectedPlanModifiers: 2,
		},
		{
			blockName:             "data_location",
			expectedPlanModifiers: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.blockName, func(t *testing.T) {
			t.Parallel()

			block, ok := resourceDataBlock.NestedObject.Blocks[tc.blockName].(schema.ListNestedBlock)
			if !ok {
				t.Fatalf("expected %s to be schema.ListNestedBlock, got %T", tc.blockName, resourceDataBlock.NestedObject.Blocks[tc.blockName])
			}

			attr, ok := block.NestedObject.Attributes[names.AttrCatalogID].(schema.StringAttribute)
			if !ok {
				t.Fatalf("expected %s.catalog_id to be schema.StringAttribute, got %T", tc.blockName, block.NestedObject.Attributes[names.AttrCatalogID])
			}

			if !attr.Optional || !attr.Computed {
				t.Errorf("%s.catalog_id: Optional=%v Computed=%v, want Optional=true Computed=true", tc.blockName, attr.Optional, attr.Computed)
			}

			if got := len(attr.PlanModifiers); got != tc.expectedPlanModifiers {
				t.Errorf("%s.catalog_id: len(PlanModifiers)=%d, want %d", tc.blockName, got, tc.expectedPlanModifiers)
			}
		})
	}
}
