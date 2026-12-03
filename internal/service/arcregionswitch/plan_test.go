// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// lintignore:AWSAT003,AWSAT005,AT004
package arcregionswitch_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/arcregionswitch"
	awstypes "github.com/aws/aws-sdk-go-v2/service/arcregionswitch/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tfarcregionswitch "github.com/hashicorp/terraform-provider-aws/internal/service/arcregionswitch"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// StepModel and ParallelStepModel duplicate the ExecutionBlockConfiguration
// union switch, so a member added to one can be missed in the other.
// Acceptance coverage exercises direct steps only, leaving the parallel path to
// these tests.
func TestStepModelsExpandRDSSwitchoverReadReplicaConfig(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	config := tfarcregionswitch.RDSSwitchoverReadReplicaConfigModel{
		CrossAccountRole: types.StringValue("arn:aws:iam::123456789012:role/test"),
		DBInstanceARNMap: fwtypes.NewMapValueOfMust[types.String](ctx, map[string]attr.Value{
			"us-east-1": types.StringValue("arn:aws:rds:us-east-1:123456789012:db:primary"),
			"us-west-2": types.StringValue("arn:aws:rds:us-west-2:123456789012:db:secondary"),
		}),
		ExternalID:     types.StringValue("external-id"),
		TimeoutMinutes: types.Int32Value(30),
		Ungraceful: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tfarcregionswitch.RDSSwitchoverUngracefulModel{
			Ungraceful: fwtypes.StringEnumValue(awstypes.RdsUngracefulBehaviorPromoteReadReplica),
		}),
	}

	want := awstypes.RdsSwitchoverReadReplicaConfiguration{
		CrossAccountRole: aws.String("arn:aws:iam::123456789012:role/test"),
		DbInstanceArnMap: map[string]string{
			"us-east-1": "arn:aws:rds:us-east-1:123456789012:db:primary",
			"us-west-2": "arn:aws:rds:us-west-2:123456789012:db:secondary",
		},
		ExternalId:     aws.String("external-id"),
		TimeoutMinutes: aws.Int32(30),
		Ungraceful: &awstypes.RdsUngraceful{
			Ungraceful: awstypes.RdsUngracefulBehaviorPromoteReadReplica,
		},
	}

	configValue := fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &config)

	testCases := map[string]flex.Expander{
		"parallel step": tfarcregionswitch.ParallelStepModel{
			Name:                           types.StringValue("test"),
			ExecutionBlockType:             fwtypes.StringEnumValue(awstypes.ExecutionBlockTypeRdsSwitchoverReadReplica),
			RdsSwitchoverReadReplicaConfig: configValue,
		},
		"step": tfarcregionswitch.StepModel{
			Name:                           types.StringValue("test"),
			ExecutionBlockType:             fwtypes.StringEnumValue(awstypes.ExecutionBlockTypeRdsSwitchoverReadReplica),
			RdsSwitchoverReadReplicaConfig: configValue,
		},
	}

	for name, expander := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			output, diags := expander.Expand(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}

			step, ok := output.(*awstypes.Step)
			if !ok {
				t.Fatalf("Expand returned %T, want *awstypes.Step", output)
			}

			member, ok := step.ExecutionBlockConfiguration.(*awstypes.ExecutionBlockConfigurationMemberRdsSwitchoverReadReplicaConfig)
			if !ok {
				t.Fatalf("ExecutionBlockConfiguration is %T, want %T", step.ExecutionBlockConfiguration,
					&awstypes.ExecutionBlockConfigurationMemberRdsSwitchoverReadReplicaConfig{})
			}

			if diff := cmp.Diff(member.Value, want, cmpopts.IgnoreUnexported(
				awstypes.RdsSwitchoverReadReplicaConfiguration{},
				awstypes.RdsUngraceful{},
			)); diff != "" {
				t.Errorf("unexpected diff (-got, +want): %s", diff)
			}
		})
	}
}

func TestStepModelsFlattenRDSSwitchoverReadReplicaConfig(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	step := awstypes.Step{
		Name:               aws.String("test"),
		ExecutionBlockType: awstypes.ExecutionBlockTypeRdsSwitchoverReadReplica,
		ExecutionBlockConfiguration: &awstypes.ExecutionBlockConfigurationMemberRdsSwitchoverReadReplicaConfig{
			Value: awstypes.RdsSwitchoverReadReplicaConfiguration{
				DbInstanceArnMap: map[string]string{
					"us-east-1": "arn:aws:rds:us-east-1:123456789012:db:primary",
				},
				TimeoutMinutes: aws.Int32(30),
				Ungraceful: &awstypes.RdsUngraceful{
					Ungraceful: awstypes.RdsUngracefulBehaviorPromoteReadReplica,
				},
			},
		},
	}

	type flattenTarget struct {
		flattener flex.Flattener
		config    func() fwtypes.ListNestedObjectValueOf[tfarcregionswitch.RDSSwitchoverReadReplicaConfigModel]
	}

	testCases := map[string]func() flattenTarget{
		"parallel step": func() flattenTarget {
			var model tfarcregionswitch.ParallelStepModel
			return flattenTarget{
				flattener: &model,
				config: func() fwtypes.ListNestedObjectValueOf[tfarcregionswitch.RDSSwitchoverReadReplicaConfigModel] {
					return model.RdsSwitchoverReadReplicaConfig
				},
			}
		},
		"step": func() flattenTarget {
			var model tfarcregionswitch.StepModel
			return flattenTarget{
				flattener: &model,
				config: func() fwtypes.ListNestedObjectValueOf[tfarcregionswitch.RDSSwitchoverReadReplicaConfigModel] {
					return model.RdsSwitchoverReadReplicaConfig
				},
			}
		},
	}

	for name, newTarget := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			target := newTarget()

			if diags := target.flattener.Flatten(ctx, step); diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}

			config, diags := target.config().ToPtr(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}
			if config == nil {
				t.Fatal("rds_switchover_read_replica_config is null after Flatten")
			}

			if got, want := config.TimeoutMinutes, types.Int32Value(30); !got.Equal(want) {
				t.Errorf("timeout_minutes = %s, want %s", got, want)
			}
			if config.DBInstanceARNMap.IsNull() {
				t.Error("db_instance_arn_map is null after Flatten")
			}

			ungraceful, diags := config.Ungraceful.ToPtr(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}
			if ungraceful == nil {
				t.Fatal("ungraceful is null after Flatten")
			}
			if got, want := ungraceful.Ungraceful.ValueEnum(), awstypes.RdsUngracefulBehaviorPromoteReadReplica; got != want {
				t.Errorf("ungraceful.ungraceful = %q, want %q", got, want)
			}
		})
	}
}

func TestStepModelsExpandSSMSendCommandConfig(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	config := tfarcregionswitch.SSMSendCommandConfigModel{
		RegionDocuments: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfarcregionswitch.SSMRegionDocumentModel{
			{
				CrossAccountRole: types.StringValue("arn:aws:iam::123456789012:role/test"),
				DocumentARN:      types.StringValue("arn:aws:ssm:us-east-1:123456789012:document/runbook"),
				DocumentVersion:  types.StringValue("2"),
				ExternalID:       types.StringValue("external-id"),
				Parameters: fwtypes.NewMapValueOfMust[fwtypes.ListValueOf[types.String]](ctx, map[string]attr.Value{
					"commands": fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{types.StringValue("echo hello")}),
				}),
				Region: types.StringValue("us-east-1"),
				Targets: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfarcregionswitch.SSMTargetModel{
					{
						Key:    types.StringValue("InstanceIds"),
						Values: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{types.StringValue("i-1234567890abcdef0")}),
					},
				}),
			},
			{
				CrossAccountRole: types.StringNull(),
				DocumentARN:      types.StringValue("arn:aws:ssm:us-west-2:123456789012:document/runbook"),
				DocumentVersion:  types.StringNull(),
				ExternalID:       types.StringNull(),
				Parameters:       fwtypes.NewMapValueOfNull[fwtypes.ListValueOf[types.String]](ctx),
				Region:           types.StringValue("us-west-2"),
				Targets: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfarcregionswitch.SSMTargetModel{
					{
						Key:    types.StringValue("tag:Environment"),
						Values: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{types.StringValue("production")}),
					},
				}),
			},
		}),
		RetryIntervalMinutes: types.Float32Value(5),
		TimeoutMinutes:       types.Int32Value(30),
		Ungraceful: fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &tfarcregionswitch.SSMSendCommandUngracefulModel{
			Behavior: fwtypes.StringEnumValue(awstypes.SsmSendCommandUngracefulBehaviorSkip),
		}),
	}

	want := awstypes.SsmSendCommandConfiguration{
		RegionDocuments: map[string]awstypes.SsmDocumentConfig{
			"us-east-1": {
				CrossAccountRole: aws.String("arn:aws:iam::123456789012:role/test"),
				DocumentArn:      aws.String("arn:aws:ssm:us-east-1:123456789012:document/runbook"),
				DocumentVersion:  aws.String("2"),
				ExternalId:       aws.String("external-id"),
				Parameters: map[string][]string{
					"commands": {"echo hello"},
				},
				Targets: []awstypes.SsmTarget{
					{
						Key:    aws.String("InstanceIds"),
						Values: []string{"i-1234567890abcdef0"},
					},
				},
			},
			"us-west-2": {
				DocumentArn: aws.String("arn:aws:ssm:us-west-2:123456789012:document/runbook"),
				Targets: []awstypes.SsmTarget{
					{
						Key:    aws.String("tag:Environment"),
						Values: []string{"production"},
					},
				},
			},
		},
		RetryIntervalMinutes: aws.Float32(5),
		TimeoutMinutes:       aws.Int32(30),
		Ungraceful: &awstypes.SsmSendCommandUngraceful{
			Behavior: awstypes.SsmSendCommandUngracefulBehaviorSkip,
		},
	}

	configValue := fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &config)

	testCases := map[string]flex.Expander{
		"parallel step": tfarcregionswitch.ParallelStepModel{
			Name:                 types.StringValue("test"),
			ExecutionBlockType:   fwtypes.StringEnumValue(awstypes.ExecutionBlockTypeSsmSendCommand),
			SsmSendCommandConfig: configValue,
		},
		"step": tfarcregionswitch.StepModel{
			Name:                 types.StringValue("test"),
			ExecutionBlockType:   fwtypes.StringEnumValue(awstypes.ExecutionBlockTypeSsmSendCommand),
			SsmSendCommandConfig: configValue,
		},
	}

	for name, expander := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			output, diags := expander.Expand(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}

			step, ok := output.(*awstypes.Step)
			if !ok {
				t.Fatalf("Expand returned %T, want *awstypes.Step", output)
			}

			member, ok := step.ExecutionBlockConfiguration.(*awstypes.ExecutionBlockConfigurationMemberSsmSendCommandConfig)
			if !ok {
				t.Fatalf("ExecutionBlockConfiguration is %T, want %T", step.ExecutionBlockConfiguration,
					&awstypes.ExecutionBlockConfigurationMemberSsmSendCommandConfig{})
			}

			if diff := cmp.Diff(member.Value, want, cmpopts.IgnoreUnexported(
				awstypes.SsmSendCommandConfiguration{},
				awstypes.SsmDocumentConfig{},
				awstypes.SsmTarget{},
				awstypes.SsmSendCommandUngraceful{},
			)); diff != "" {
				t.Errorf("unexpected diff (-got, +want): %s", diff)
			}
		})
	}
}

func TestStepModelsExpandSSMSendCommandConfigDuplicateRegion(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	regionDocument := func(documentARN string) tfarcregionswitch.SSMRegionDocumentModel {
		return tfarcregionswitch.SSMRegionDocumentModel{
			CrossAccountRole: types.StringNull(),
			DocumentARN:      types.StringValue(documentARN),
			DocumentVersion:  types.StringNull(),
			ExternalID:       types.StringNull(),
			Parameters:       fwtypes.NewMapValueOfNull[fwtypes.ListValueOf[types.String]](ctx),
			Region:           types.StringValue("us-east-1"),
			Targets: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfarcregionswitch.SSMTargetModel{
				{
					Key:    types.StringValue("InstanceIds"),
					Values: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{types.StringValue("i-1234567890abcdef0")}),
				},
			}),
		}
	}

	// Two region_document blocks for the same Region are distinct set elements because their documents differ.
	config := tfarcregionswitch.SSMSendCommandConfigModel{
		RegionDocuments: fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfarcregionswitch.SSMRegionDocumentModel{
			regionDocument("arn:aws:ssm:us-east-1:123456789012:document/first"),
			regionDocument("arn:aws:ssm:us-east-1:123456789012:document/second"),
		}),
		RetryIntervalMinutes: types.Float32Value(5),
		TimeoutMinutes:       types.Int32Null(),
		Ungraceful:           fwtypes.NewListNestedObjectValueOfNull[tfarcregionswitch.SSMSendCommandUngracefulModel](ctx),
	}

	_, diags := config.Expand(ctx)
	if !diags.HasError() {
		t.Fatal("expected an error for duplicate region_document Regions, got none")
	}

	if got, want := diags.Errors()[0].Summary(), "Duplicate Region"; got != want {
		t.Errorf("error summary = %q, want %q", got, want)
	}
}

func TestStepModelsFlattenSSMSendCommandConfig(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	step := awstypes.Step{
		Name:               aws.String("test"),
		ExecutionBlockType: awstypes.ExecutionBlockTypeSsmSendCommand,
		ExecutionBlockConfiguration: &awstypes.ExecutionBlockConfigurationMemberSsmSendCommandConfig{
			Value: awstypes.SsmSendCommandConfiguration{
				RegionDocuments: map[string]awstypes.SsmDocumentConfig{
					"us-east-1": {
						DocumentArn: aws.String("arn:aws:ssm:us-east-1:123456789012:document/runbook"),
						Parameters: map[string][]string{
							"commands": {"echo hello"},
						},
						Targets: []awstypes.SsmTarget{
							{
								Key:    aws.String("InstanceIds"),
								Values: []string{"i-1234567890abcdef0"},
							},
						},
					},
				},
				RetryIntervalMinutes: aws.Float32(5),
				TimeoutMinutes:       aws.Int32(30),
				Ungraceful: &awstypes.SsmSendCommandUngraceful{
					Behavior: awstypes.SsmSendCommandUngracefulBehaviorSkip,
				},
			},
		},
	}

	type flattenTarget struct {
		flattener flex.Flattener
		config    func() fwtypes.ListNestedObjectValueOf[tfarcregionswitch.SSMSendCommandConfigModel]
	}

	testCases := map[string]func() flattenTarget{
		"parallel step": func() flattenTarget {
			var model tfarcregionswitch.ParallelStepModel
			return flattenTarget{
				flattener: &model,
				config: func() fwtypes.ListNestedObjectValueOf[tfarcregionswitch.SSMSendCommandConfigModel] {
					return model.SsmSendCommandConfig
				},
			}
		},
		"step": func() flattenTarget {
			var model tfarcregionswitch.StepModel
			return flattenTarget{
				flattener: &model,
				config: func() fwtypes.ListNestedObjectValueOf[tfarcregionswitch.SSMSendCommandConfigModel] {
					return model.SsmSendCommandConfig
				},
			}
		},
	}

	for name, newTarget := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			target := newTarget()

			if diags := target.flattener.Flatten(ctx, step); diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}

			config, diags := target.config().ToPtr(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}
			if config == nil {
				t.Fatal("ssm_send_command_config is null after Flatten")
			}

			if got, want := config.RetryIntervalMinutes, types.Float32Value(5); !got.Equal(want) {
				t.Errorf("retry_interval_minutes = %s, want %s", got, want)
			}
			if got, want := config.TimeoutMinutes, types.Int32Value(30); !got.Equal(want) {
				t.Errorf("timeout_minutes = %s, want %s", got, want)
			}

			documents, diags := config.RegionDocuments.ToSlice(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}
			if got, want := len(documents), 1; got != want {
				t.Fatalf("region_document count = %d, want %d", got, want)
			}
			document := documents[0]
			if got, want := document.Region, types.StringValue("us-east-1"); !got.Equal(want) {
				t.Errorf("region_document.region = %s, want %s", got, want)
			}
			if got, want := document.DocumentARN, types.StringValue("arn:aws:ssm:us-east-1:123456789012:document/runbook"); !got.Equal(want) {
				t.Errorf("region_document.document_arn = %s, want %s", got, want)
			}
			if document.Parameters.IsNull() {
				t.Error("region_document.parameters is null after Flatten")
			}

			targets, diags := document.Targets.ToSlice(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}
			if got, want := len(targets), 1; got != want {
				t.Fatalf("region_document.target count = %d, want %d", got, want)
			}
			if got, want := targets[0].Key, types.StringValue("InstanceIds"); !got.Equal(want) {
				t.Errorf("region_document.target.key = %s, want %s", got, want)
			}

			ungraceful, diags := config.Ungraceful.ToPtr(ctx)
			if diags.HasError() {
				t.Fatalf("unexpected diagnostics: %s", diags)
			}
			if ungraceful == nil {
				t.Fatal("ungraceful is null after Flatten")
			}
			if got, want := ungraceful.Behavior.ValueEnum(), awstypes.SsmSendCommandUngracefulBehaviorSkip; got != want {
				t.Errorf("ungraceful.behavior = %q, want %q", got, want)
			}
		})
	}
}

// Two region_document blocks with the same region are distinct set elements,
// but would collapse into a single RegionDocuments map entry on Expand.
func TestSSMRegionDocumentUniqueRegionsValidatorDuplicateRegion(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	regionDocument := func(region, documentARN string) tfarcregionswitch.SSMRegionDocumentModel {
		return tfarcregionswitch.SSMRegionDocumentModel{
			CrossAccountRole: types.StringNull(),
			DocumentARN:      types.StringValue(documentARN),
			DocumentVersion:  types.StringNull(),
			ExternalID:       types.StringNull(),
			Parameters:       fwtypes.NewMapValueOfNull[fwtypes.ListValueOf[types.String]](ctx),
			Region:           types.StringValue(region),
			Targets: fwtypes.NewListNestedObjectValueOfValueSliceMust(ctx, []tfarcregionswitch.SSMTargetModel{
				{
					Key:    types.StringValue("InstanceIds"),
					Values: fwtypes.NewListValueOfMust[types.String](ctx, []attr.Value{types.StringValue("i-1234567890abcdef0")}),
				},
			}),
		}
	}

	documents := fwtypes.NewSetNestedObjectValueOfValueSliceMust(ctx, []tfarcregionswitch.SSMRegionDocumentModel{
		regionDocument("us-east-1", "arn:aws:ssm:us-east-1:123456789012:document/runbook-a"),
		regionDocument("us-east-1", "arn:aws:ssm:us-east-1:123456789012:document/runbook-b"),
	})

	request := validator.SetRequest{
		Path:        path.Root("region_document"),
		ConfigValue: documents.SetValue,
	}
	var response validator.SetResponse
	tfarcregionswitch.SSMRegionDocumentUniqueRegionsValidator{}.ValidateSet(ctx, request, &response)

	if got, want := response.Diagnostics.ErrorsCount(), 1; got != want {
		t.Fatalf("ErrorsCount = %d, want %d: %v", got, want, response.Diagnostics)
	}
	if got, want := response.Diagnostics.Errors()[0].Summary(), "Duplicate Region"; got != want {
		t.Errorf("Summary = %q, want %q", got, want)
	}
}

func TestAccARCRegionSwitchPlan_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckNoResourceAttr(resourceName, names.AttrDescription),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "primary_region", acctest.Region()),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.execution_block_type", "ManualApproval"),
					resource.TestCheckResourceAttr(resourceName, "workflow.1.step.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "workflow.1.step.0.execution_block_type", "ManualApproval"),
					acctest.MatchResourceAttrGlobalARN(ctx, resourceName, names.AttrARN, "arc-region-switch", regexache.MustCompile(`plan/.+$`)),
					resource.TestCheckResourceAttrPair(resourceName, "execution_role", "aws_iam_role.test", names.AttrARN),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfarcregionswitch.ResourcePlan, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_update(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_update(rName, "Initial description", 30),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Initial description"),
					resource.TestCheckResourceAttr(resourceName, "recovery_time_objective_minutes", "30"),
					resource.TestCheckResourceAttr(resourceName, "associated_alarms.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "triggers.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "triggers.0.action", "activate"),
					resource.TestCheckResourceAttr(resourceName, "triggers.0.conditions.#", "1"),
				),
			},
			{
				Config: testAccPlanConfig_update(rName, "Updated description", 60),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Updated description"),
					resource.TestCheckResourceAttr(resourceName, "recovery_time_objective_minutes", "60"),
					resource.TestCheckResourceAttr(resourceName, "associated_alarms.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "triggers.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "triggers.*", map[string]string{
						names.AttrAction: "activate",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "triggers.*", map[string]string{
						names.AttrAction: "deactivate",
					}),
				),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_serviceQuotaChecksEnabled(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_serviceQuotaChecksEnabled(rName, "Initial description", "null"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Initial description"),
					resource.TestCheckResourceAttr(resourceName, "service_quota_checks_enabled", acctest.CtTrue),
				),
			},
			{
				Config: testAccPlanConfig_serviceQuotaChecksEnabled(rName, "Initial description", acctest.CtFalse),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, "service_quota_checks_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
			{
				// Omitting the argument during an unrelated update must preserve the existing value.
				Config: testAccPlanConfig_serviceQuotaChecksEnabled(rName, "Updated description", "null"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Updated description"),
					resource.TestCheckResourceAttr(resourceName, "service_quota_checks_enabled", acctest.CtFalse),
				),
			},
			{
				Config: testAccPlanConfig_serviceQuotaChecksEnabled(rName, "Updated description", acctest.CtTrue),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, "service_quota_checks_enabled", acctest.CtTrue),
				),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_minimalRegions(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_minimalRegions(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "primary_region", acctest.AlternateRegion()),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "2"),
				),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_multipleWorkflowsSameAction(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_multipleWorkflowsSameAction(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*", map[string]string{
						"workflow_target_action": "activate",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*", map[string]string{
						"workflow_target_action": "deactivate",
					}),
				),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_route53HealthCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping test requiring VPC creation and Route53 health check setup")
	}

	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"
	dataSourceName := "data.aws_arcregionswitch_route53_health_checks.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_route53HealthCheck(rName, zoneName, acctest.AlternateRegion(), acctest.Region()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activeActive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "2"),

					// Verify Route53 health checks are populated via data source
					resource.TestCheckResourceAttr(dataSourceName, "health_checks.#", "4"),
					resource.TestCheckResourceAttrSet(dataSourceName, "health_checks.0.health_check_id"),
					resource.TestCheckResourceAttrSet(dataSourceName, "health_checks.1.health_check_id"),

					// Verify Route53 records reference health check IDs
					resource.TestCheckResourceAttrSet("aws_route53_record.primary", "health_check_id"),
					resource.TestCheckResourceAttrSet("aws_route53_record.secondary", "health_check_id"),

					// Verify private hosted zone
					resource.TestCheckResourceAttr("aws_route53_zone.private", "vpc.#", "2"),
				),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_complex(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping complex test with multiple workflow steps")
	}

	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	zoneName := acctest.RandomDomain(t)
	recordName := zoneName.RandomSubdomain(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_complex(rName, acctest.AlternateRegion(), acctest.Region(), zoneName.String(), recordName.String()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activeActive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "service_quota_checks_enabled", acctest.CtTrue),

					// Check that we have both activate and deactivate workflows
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*", map[string]string{
						"workflow_target_action": "activate",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*", map[string]string{
						"workflow_target_action": "deactivate",
					}),

					// Verify basic attributes
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Complex test plan with multiple execution block types"),
					resource.TestCheckResourceAttr(resourceName, "recovery_time_objective_minutes", "60"),
					resource.TestCheckResourceAttr(resourceName, "associated_alarms.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "report_configuration.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "report_configuration.*.report_output.*.s3_configuration.*", map[string]string{
						"bucket_path":  "s3://region-switch-reports",
						"bucket_owner": acctest.Ct12Digit,
					}),
					acctest.MatchResourceAttrGlobalARN(ctx, resourceName, names.AttrARN, "arc-region-switch", regexache.MustCompile(`plan/.+$`)),

					// Verify CustomActionLambda execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "CustomActionLambda",
						names.AttrName:         "custom-lambda-step",
					}),

					// Verify ManualApproval execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "ManualApproval",
						names.AttrName:         "manual-approval-step",
					}),

					// Verify AuroraGlobalDatabase execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "AuroraGlobalDatabase",
						names.AttrName:         "aurora-global-step",
					}),

					// Verify EC2AutoScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "EC2AutoScaling",
						names.AttrName:         "ec2-asg-step",
					}),

					// Verify ECSServiceScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "ECSServiceScaling",
						names.AttrName:         "ecs-scaling-step",
					}),

					// Verify EKSResourceScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "EKSResourceScaling",
						names.AttrName:         "eks-scaling-step",
					}),

					// Verify Route53HealthCheck execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "Route53HealthCheck",
						names.AttrName:         "route53-health-check-step-activate",
					}),

					// Verify Parallel execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "Parallel",
						names.AttrName:         "parallel-step",
					}),

					// Verify ARCRoutingControl execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "ARCRoutingControl",
						names.AttrName:         "arc-routing-control-step",
					}),

					// Verify specific configuration values are stored correctly
					// CustomActionLambda config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.custom_action_lambda_config.*", map[string]string{
						"region_to_run":          "activatingRegion",
						"timeout_minutes":        "30",
						"retry_interval_minutes": "5",
					}),

					// CustomActionLambda payload
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.custom_action_lambda_config.*.lambda.*", map[string]string{
						"payload": "{\"action\":\"activate\"}",
					}),

					// ManualApproval config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.execution_approval_config.*", map[string]string{
						"timeout_minutes": "30",
					}),

					// AuroraGlobalDatabase config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.global_aurora_config.*", map[string]string{
						"behavior":                  "switchoverOnly",
						"global_cluster_identifier": "test-global-cluster",
						"timeout_minutes":           "45",
					}),

					// EC2AutoScaling config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ec2_asg_capacity_increase_config.*", map[string]string{
						"capacity_monitoring_approach":  "sampledMaxInLast24Hours",
						"target_percent":                "150",
						"timeout_minutes":               "20",
						"wait_elb_target_group_healthy": names.AttrEnabled,
					}),

					// ECSServiceScaling config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ecs_capacity_increase_config.*", map[string]string{
						"capacity_monitoring_approach":  "containerInsightsMaxInLast24Hours",
						"target_percent":                "200",
						"timeout_minutes":               "25",
						"wait_elb_target_group_healthy": "disabled",
					}),

					// EKSResourceScaling config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.eks_resource_scaling_config.*", map[string]string{
						"capacity_monitoring_approach": "sampledMaxInLast24Hours",
						"target_percent":               "175",
						"timeout_minutes":              "35",
					}),

					// Route53HealthCheck config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.route53_health_check_config.*", map[string]string{
						// names.AttrHostedZoneID:,
						"timeout_minutes": "10",
						"record_name":     recordName.String(),
					}),

					// ARCRoutingControl config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.arc_routing_control_config.*", map[string]string{
						"cross_account_role": "arn:aws:iam::123456789012:role/RoutingControlRole",
						names.AttrExternalID: "routing-external-id",
						"timeout_minutes":    "15",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_complex_active_passive(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping complex test with multiple workflow steps")
	}

	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	zoneName := acctest.RandomDomain(t)
	recordName := zoneName.RandomSubdomain(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_complex_active_passive(rName, acctest.AlternateRegion(), acctest.Region(), zoneName.String(), recordName.String()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "2"),

					// Check that we have both activate and postRecovery workflows
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*", map[string]string{
						"workflow_target_action": "activate",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*", map[string]string{
						"workflow_target_action": "postRecovery",
					}),

					// Verify basic attributes
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Complex test plan with multiple execution block types"),
					resource.TestCheckResourceAttr(resourceName, "recovery_time_objective_minutes", "60"),
					resource.TestCheckResourceAttr(resourceName, "service_quota_checks_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "associated_alarms.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "report_configuration.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "report_configuration.*.report_output.*.s3_configuration.*", map[string]string{
						"bucket_path":  "s3://region-switch-reports",
						"bucket_owner": acctest.Ct12Digit,
					}),
					acctest.MatchResourceAttrGlobalARN(ctx, resourceName, names.AttrARN, "arc-region-switch", regexache.MustCompile(`plan/.+$`)),

					// Verify CustomActionLambda execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "CustomActionLambda",
						names.AttrName:         "custom-lambda-step",
					}),

					// Verify ManualApproval execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "ManualApproval",
						names.AttrName:         "manual-approval-step",
					}),

					// Verify AuroraGlobalDatabase execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "AuroraGlobalDatabase",
						names.AttrName:         "aurora-global-step",
					}),

					// Verify EC2AutoScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "EC2AutoScaling",
						names.AttrName:         "ec2-asg-step",
					}),

					// Verify ECSServiceScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "ECSServiceScaling",
						names.AttrName:         "ecs-scaling-step",
					}),

					// Verify EKSResourceScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "EKSResourceScaling",
						names.AttrName:         "eks-scaling-step",
					}),

					// Verify Route53HealthCheck execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "Route53HealthCheck",
						names.AttrName:         "route53-health-check-step-activate",
					}),

					// Verify Parallel execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "Parallel",
						names.AttrName:         "parallel-step",
					}),

					// Verify RdsCreateCrossRegionReplica execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "RdsCreateCrossRegionReplica",
						names.AttrName:         "rds-create-replica-step",
					}),

					// Verify RdsPromoteReadReplica execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "RdsPromoteReadReplica",
						names.AttrName:         "rds-promote-replica-step",
					}),

					// Verify ARCRoutingControl execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "ARCRoutingControl",
						names.AttrName:         "arc-routing-control-step",
					}),

					// Verify specific configuration values are stored correctly
					// CustomActionLambda config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.custom_action_lambda_config.*", map[string]string{
						"region_to_run":          "activatingRegion",
						"timeout_minutes":        "30",
						"retry_interval_minutes": "5",
					}),

					// CustomActionLambda payload
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.custom_action_lambda_config.*.lambda.*", map[string]string{
						"payload": "{\"action\":\"activate\"}",
					}),

					// ManualApproval config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.execution_approval_config.*", map[string]string{
						"timeout_minutes": "30",
					}),

					// AuroraGlobalDatabase config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.global_aurora_config.*", map[string]string{
						"behavior":                  "switchoverOnly",
						"global_cluster_identifier": "test-global-cluster",
						"timeout_minutes":           "45",
					}),

					// EC2AutoScaling config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ec2_asg_capacity_increase_config.*", map[string]string{
						"capacity_monitoring_approach":  "sampledMaxInLast24Hours",
						"target_percent":                "150",
						"timeout_minutes":               "20",
						"wait_elb_target_group_healthy": names.AttrEnabled,
					}),

					// ECSServiceScaling config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ecs_capacity_increase_config.*", map[string]string{
						"capacity_monitoring_approach":  "containerInsightsMaxInLast24Hours",
						"target_percent":                "200",
						"timeout_minutes":               "25",
						"wait_elb_target_group_healthy": "disabled",
					}),

					// EKSResourceScaling config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.eks_resource_scaling_config.*", map[string]string{
						"capacity_monitoring_approach": "sampledMaxInLast24Hours",
						"target_percent":               "175",
						"timeout_minutes":              "35",
					}),

					// Route53HealthCheck config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.route53_health_check_config.*", map[string]string{
						// names.AttrHostedZoneID:,
						"timeout_minutes": "10",
						"record_name":     recordName.String(),
					}),

					// ARCRoutingControl config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.arc_routing_control_config.*", map[string]string{
						"cross_account_role": "arn:aws:iam::123456789012:role/RoutingControlRole",
						names.AttrExternalID: "routing-external-id",
						"timeout_minutes":    "15",
					}),

					// RdsCreateCrossRegionReplica config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.rds_create_cross_region_read_replica_config.*", map[string]string{
						"cross_account_role": "arn:aws:iam::123456789012:role/RdsReplicaRole",
						names.AttrExternalID: "rds-replica-external-id",
						"timeout_minutes":    "30",
					}),

					// RdsPromoteReadReplica config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.rds_promote_read_replica_config.*", map[string]string{
						"cross_account_role": "arn:aws:iam::123456789012:role/RdsPromoteReplicaRole",
						names.AttrExternalID: "rds-promote-replica-external-id",
						"timeout_minutes":    "45",
					}),

					// RdsSwitchoverReadReplica execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "RdsSwitchoverReadReplica",
						names.AttrName:         "rds-switchover-read-replica-step",
					}),

					// RdsSwitchoverReadReplica config
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.rds_switchover_read_replica_config.*", map[string]string{
						"cross_account_role": "arn:aws:iam::123456789012:role/RdsSwitchoverRole",
						names.AttrExternalID: "rds-switchover-external-id",
						"timeout_minutes":    "30",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_validation(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccPlanConfig_invalidRecoveryApproach(rName),
				ExpectError: regexache.MustCompile(`The provided value does not match any valid values`),
			},
			{
				Config:      testAccPlanConfig_invalidExecutionRole(rName),
				ExpectError: regexache.MustCompile(`value must be a valid ARN`),
			},
			{
				Config:      testAccPlanConfig_singleRegion(rName),
				ExpectError: regexache.MustCompile(`must contain at least 2 elements`),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_regionOverride(t *testing.T) {
	ctx := acctest.Context(t)

	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_regionOverride(rName, acctest.AlternateRegion()),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.AlternateRegion())),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrRegion, acctest.AlternateRegion()),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.CrossRegionAttrImportStateIdFunc(resourceName, names.AttrARN),
			},
			{
				// This test step succeeds because `aws_arcregionswitch_plan` is global
				// Import assigns the default region when not set
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIgnore:              []string{names.AttrRegion},
			},
			{
				Config: testAccPlanConfig_regionOverride(rName, acctest.Region()),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrRegion, acctest.Region()),
				),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_rdsCreateCrossRegionReadReplica(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_rdsCreateCrossRegionReadReplica(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify RdsCreateCrossRegionReplica execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "RdsCreateCrossRegionReplica",
						names.AttrName:         "rds-create-replica-step",
					}),

					// Verify config values
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.rds_create_cross_region_read_replica_config.*", map[string]string{
						"cross_account_role": "arn:aws:iam::123456789012:role/RdsReplicaRole",
						names.AttrExternalID: "rds-replica-external-id",
						"timeout_minutes":    "30",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_rdsPromoteReadReplica(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_rdsPromoteReadReplica(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify RdsPromoteReadReplica execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "RdsPromoteReadReplica",
						names.AttrName:         "rds-promote-replica-step",
					}),

					// Verify config values
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.rds_promote_read_replica_config.*", map[string]string{
						"timeout_minutes": "45",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_rdsSwitchoverReadReplica(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_rdsSwitchoverReadReplica(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify RdsSwitchoverReadReplica execution block
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.execution_block_type", "RdsSwitchoverReadReplica"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.name", "rds-switchover-read-replica-step"),

					// Verify config values
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.rds_switchover_read_replica_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.rds_switchover_read_replica_config.0.timeout_minutes", "30"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.rds_switchover_read_replica_config.0.db_instance_arn_map.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.rds_switchover_read_replica_config.0.db_instance_arn_map."+acctest.Region(), "arn:aws:rds:"+acctest.Region()+":123456789012:db:test-db-secondary"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.rds_switchover_read_replica_config.0.ungraceful.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.rds_switchover_read_replica_config.0.ungraceful.0.ungraceful", "promoteReadReplica"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_auroraProvisionedScaling(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_auroraProvisionedScaling(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify AuroraProvisionedScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "AuroraProvisionedScaling",
						names.AttrName:         "aurora-provisioned-scaling-step",
					}),

					// Verify config values
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.aurora_provisioned_scaling_config.*", map[string]string{
						"global_cluster_identifier": "test-global-cluster",
						"timeout_minutes":           "60",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_auroraServerlessScaling(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_auroraServerlessScaling(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify AuroraServerlessScaling execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "AuroraServerlessScaling",
						names.AttrName:         "aurora-serverless-scaling-step",
					}),

					// Verify config values
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.aurora_serverless_scaling_config.*", map[string]string{
						"global_cluster_identifier": "test-serverless-global",
						"timeout_minutes":           "30",
						"target_percent":            "100",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_neptuneGlobalDatabase(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_neptuneGlobalDatabase(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify NeptuneGlobalDatabase execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "NeptuneGlobalDatabase",
						names.AttrName:         "neptune-global-database-step",
					}),

					// Verify config values
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.neptune_global_database_config.*", map[string]string{
						"behavior":                  "switchoverOnly",
						"global_cluster_identifier": "test-neptune-global",
						"timeout_minutes":           "30",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_lambdaEventSourceMapping(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_lambdaEventSourceMapping(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify LambdaEventSourceMapping execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "LambdaEventSourceMapping",
						names.AttrName:         "lambda-esm-step",
					}),

					// Verify config values (custom Expand/Flatten)
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.lambda_event_source_mapping_config.*", map[string]string{
						names.AttrAction:  "enable",
						"timeout_minutes": "10",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.lambda_event_source_mapping_config.*.region_event_source_mapping.*", map[string]string{
						names.AttrRegion: acctest.Region(),
						names.AttrARN:    fmt.Sprintf("arn:aws:lambda:%s:123456789012:event-source-mapping:aaaaaaaa-1111-2222-3333-444444444444", acctest.Region()),
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.lambda_event_source_mapping_config.*.region_event_source_mapping.*", map[string]string{
						names.AttrRegion: acctest.AlternateRegion(),
						names.AttrARN:    fmt.Sprintf("arn:aws:lambda:%s:123456789012:event-source-mapping:bbbbbbbb-5555-6666-7777-888888888888", acctest.AlternateRegion()),
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.lambda_event_source_mapping_config.*.ungraceful.*", map[string]string{
						"behavior": "skip",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_ssmSendCommand(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// Only the required arguments: Region switch sets timeout_minutes when it is omitted.
				Config: testAccPlanConfig_ssmSendCommandMinimal(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.execution_block_type", "SSMSendCommand"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.ssm_send_command_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.ssm_send_command_config.0.retry_interval_minutes", "5"),
					resource.TestCheckResourceAttrSet(resourceName, "workflow.0.step.0.ssm_send_command_config.0.timeout_minutes"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.ssm_send_command_config.0.region_document.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.0.step.0.ssm_send_command_config.0.ungraceful.#", "0"),
				),
			},
			{
				Config: testAccPlanConfig_ssmSendCommand(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "recovery_approach", "activePassive"),
					resource.TestCheckResourceAttr(resourceName, "regions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "workflow.#", "1"),

					// Verify SSMSendCommand execution block
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*", map[string]string{
						"execution_block_type": "SSMSendCommand",
						names.AttrName:         "ssm-send-command-step",
					}),

					// Verify config values (custom Expand/Flatten)
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ssm_send_command_config.*", map[string]string{
						"retry_interval_minutes": "5",
						"timeout_minutes":        "30",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ssm_send_command_config.*.region_document.*", map[string]string{
						names.AttrRegion:        acctest.Region(),
						"document_arn":          fmt.Sprintf("arn:aws:ssm:%s:123456789012:document/MyRunbook", acctest.Region()),
						"parameters.commands.0": "echo hello",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ssm_send_command_config.*.region_document.*", map[string]string{
						names.AttrRegion: acctest.AlternateRegion(),
						"document_arn":   fmt.Sprintf("arn:aws:ssm:%s:123456789012:document/MyRunbook", acctest.AlternateRegion()),
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "workflow.*.step.*.ssm_send_command_config.*.ungraceful.*", map[string]string{
						"behavior": "skip",
					}),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
		},
	})
}

func TestAccARCRegionSwitchPlan_reportConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	var plan awstypes.Plan
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_arcregionswitch_plan.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ARCRegionSwitch),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckPlanDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccPlanConfig_reportConfiguration(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, "report_configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "report_configuration.0.report_output.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "report_configuration.0.report_output.0.s3_configuration.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "report_configuration.0.report_output.0.s3_configuration.0.bucket_path"),
					resource.TestCheckResourceAttrSet(resourceName, "report_configuration.0.report_output.0.s3_configuration.0.bucket_owner"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
			},
			{
				// Removing report_configuration should clear it on update.
				Config: testAccPlanConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckPlanExists(ctx, t, resourceName, &plan),
					resource.TestCheckResourceAttr(resourceName, "report_configuration.#", "0"),
				),
			},
		},
	})
}

func testAccCheckPlanDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ARCRegionSwitchClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_arcregionswitch_plan" {
				continue
			}

			_, err := tfarcregionswitch.FindPlanByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])

			if err == nil {
				return fmt.Errorf("ARC Region Switch Plan %s still exists", rs.Primary.Attributes[names.AttrARN])
			}
		}

		return nil
	}
}

func testAccCheckPlanExists(ctx context.Context, t *testing.T, n string, v *awstypes.Plan) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Plan not found: %s", n)
		}

		if rs.Primary.Attributes[names.AttrARN] == "" {
			return fmt.Errorf("No ARC Region Switch Plan ARN is set")
		}

		conn := acctest.ProviderMeta(ctx, t).ARCRegionSwitchClient(ctx)

		output, err := tfarcregionswitch.FindPlanByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).ARCRegionSwitchClient(ctx)

	input := arcregionswitch.ListPlansInput{}
	_, err := conn.ListPlans(ctx, &input)

	if err != nil {
		t.Skipf("skipping acceptance testing: %s", err)
	}
}

func testAccPlanConfig_invalidRecoveryApproach(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "invalidApproach"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "basic-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_invalidExecutionRole(rName string) string {
	return fmt.Sprintf(`
resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = "invalid-arn"
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "basic-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = "arn:aws:iam::123456789012:role/test"
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_singleRegion(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[2]q

    step {
      name                 = "single-region-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.Region())
}

func testAccPlanConfig_complex(rName, primaryRegion, alternateRegion, zoneName, recordName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name                            = %[1]q
  execution_role                  = aws_iam_role.test.arn
  recovery_approach               = "activeActive"
  regions                         = [%[2]q, %[3]q]
  primary_region                  = %[2]q
  description                     = "Complex test plan with multiple execution block types"
  recovery_time_objective_minutes = 60
  service_quota_checks_enabled    = true

  report_configuration {
    report_output {
      s3_configuration {
        bucket_path  = "s3://region-switch-reports"
        bucket_owner = "123456789012"
      }
    }
  }

  associated_alarms {
    map_block_key       = "test-alarm-1"
    alarm_type          = "applicationHealth"
    resource_identifier = "arn:aws:cloudwatch:%[2]s:123456789012:alarm:test-alarm-1"
  }

  # Activate workflow with multiple execution block types
  workflow {
    workflow_target_action = "activate"
    workflow_description   = "Activation workflow with multiple execution block types"

    # ARCRoutingControl step
    step {
      name                 = "arc-routing-control-step"
      execution_block_type = "ARCRoutingControl"
      description          = "ARC Routing Control step"

      arc_routing_control_config {
        region_and_routing_controls {
          region = %[3]q
          routing_control {
            routing_control_arn = "arn:aws:route53-recovery-control::123456789012:controlpanel/12345678901234567890123456789012/routingcontrol/1234567890123456"
            state               = "On"
          }
        }
        region_and_routing_controls {
          region = %[2]q
          routing_control {
            routing_control_arn = "arn:aws:route53-recovery-control::123456789012:controlpanel/12345678901234567890123456789013/routingcontrol/1234567890123457"
            state               = "Off"
          }
        }
        cross_account_role = "arn:aws:iam::123456789012:role/RoutingControlRole"
        external_id        = "routing-external-id"
        timeout_minutes    = 15
      }
    }

    # CustomActionLambda step
    step {
      name                 = "custom-lambda-step"
      execution_block_type = "CustomActionLambda"
      description          = "Custom Lambda execution step"

      custom_action_lambda_config {
        region_to_run          = "activatingRegion"
        retry_interval_minutes = 5.0
        timeout_minutes        = 30

        lambda {
          arn     = "arn:aws:lambda:%[3]s:123456789012:function:test-function"
          payload = "{\"action\":\"activate\"}"
        }
        lambda {
          arn = "arn:aws:lambda:%[2]s:123456789012:function:test-function-primary"
        }

        ungraceful {
          behavior = "skip"
        }
      }
    }

    # DocumentDB step
    step {
      name                 = "documentdb-step"
      execution_block_type = "DocumentDb"
      description          = "DocumentDB global cluster step"

      document_db_config {
        behavior                  = "failover"
        global_cluster_identifier = "test-docdb-global-cluster"
        database_cluster_arns = [
          "arn:aws:rds:%[2]s:123456789012:cluster:test-docdb-cluster-1",
          "arn:aws:rds:%[3]s:123456789012:cluster:test-docdb-cluster-2"
        ]
        cross_account_role = "arn:aws:iam::123456789012:role/DocumentDBRole"
        external_id        = "docdb-external-id"
        timeout_minutes    = 60

        ungraceful {
          ungraceful = "failover"
        }
      }
    }

    # SSMSendCommand step
    step {
      name                 = "ssm-send-command-step"
      execution_block_type = "SSMSendCommand"
      description          = "SSM Send Command step"

      ssm_send_command_config {
        retry_interval_minutes = 5
        timeout_minutes        = 30

        region_document {
          region       = %[2]q
          document_arn = "arn:aws:ssm:%[2]s:123456789012:document/MyRunbook"

          target {
            key    = "InstanceIds"
            values = ["i-1234567890abcdef0"]
          }

          parameters = {
            commands = ["echo hello"]
          }
        }

        region_document {
          region       = %[3]q
          document_arn = "arn:aws:ssm:%[3]s:123456789012:document/MyRunbook"

          target {
            key    = "InstanceIds"
            values = ["i-0987654321fedcba0"]
          }
        }

        ungraceful {
          behavior = "skip"
        }
      }
    }

    # EC2AutoScaling step
    step {
      name                 = "ec2-asg-step"
      execution_block_type = "EC2AutoScaling"
      description          = "EC2 Auto Scaling step"

      ec2_asg_capacity_increase_config {
        asg {
          arn                = "arn:aws:autoscaling:%[3]s:123456789012:autoScalingGroup:12345678-1234-1234-1234-123456789012:autoScalingGroupName/test-asg-1"
          cross_account_role = "arn:aws:iam::123456789012:role/ASGRole"
          external_id        = "asg-external-id"
        }
        asg {
          arn = "arn:aws:autoscaling:%[2]s:123456789012:autoScalingGroup:11111111-1111-1111-1111-111111111111:autoScalingGroupName/test-asg-primary"
        }
        capacity_monitoring_approach = "sampledMaxInLast24Hours"
        target_percent               = 150
        timeout_minutes              = 20

        wait_elb_target_group_healthy = "enabled"

        ungraceful {
          minimum_success_percentage = 80
        }
      }
    }

    # ECSServiceScaling step
    step {
      name                 = "ecs-scaling-step"
      execution_block_type = "ECSServiceScaling"
      description          = "ECS Service Scaling step"

      ecs_capacity_increase_config {
        service {
          cluster_arn        = "arn:aws:ecs:%[3]s:123456789012:cluster/test-cluster"
          service_arn        = "arn:aws:ecs:%[3]s:123456789012:service/test-cluster/test-service"
          cross_account_role = "arn:aws:iam::123456789012:role/ECSRole"
          external_id        = "ecs-external-id"
        }
        service {
          cluster_arn = "arn:aws:ecs:%[2]s:123456789012:cluster/test-cluster-primary"
          service_arn = "arn:aws:ecs:%[2]s:123456789012:service/test-cluster-primary/test-service-primary"
        }
        capacity_monitoring_approach = "containerInsightsMaxInLast24Hours"
        target_percent               = 200
        timeout_minutes              = 25

        wait_elb_target_group_healthy = "disabled"

        ungraceful {
          minimum_success_percentage = 90
        }
      }
    }

    # EKSResourceScaling step
    step {
      name                 = "eks-scaling-step"
      execution_block_type = "EKSResourceScaling"
      description          = "EKS Resource Scaling step"

      eks_resource_scaling_config {
        kubernetes_resource_type {
          api_version = "apps/v1"
          kind        = "Deployment"
        }

        eks_clusters {
          cluster_arn        = "arn:aws:eks:%[3]s:123456789012:cluster/test-cluster"
          cross_account_role = "arn:aws:iam::123456789012:role/EKSRole"
          external_id        = "eks-external-id"
        }
        eks_clusters {
          cluster_arn = "arn:aws:eks:%[2]s:123456789012:cluster/test-cluster-primary"
        }

        scaling_resources {
          namespace = "default"
          resources {
            resource_name = %[2]q
            name          = "test-deployment-secondary"
            namespace     = "default"
            hpa_name      = "test-hpa-secondary"
          }
          resources {
            resource_name = %[3]q
            name          = "test-deployment-primary"
            namespace     = "default"
            hpa_name      = "test-hpa-primary"
          }
        }

        capacity_monitoring_approach = "sampledMaxInLast24Hours"
        target_percent               = 175
        timeout_minutes              = 35

        ungraceful {
          minimum_success_percentage = 85
        }
      }
    }

    # Execution approval config
    step {
      name                 = "manual-approval-step"
      execution_block_type = "ManualApproval"
      description          = "Manual approval step"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 30
      }
    }

    # Global aurora config
    step {
      name                 = "aurora-global-step"
      execution_block_type = "AuroraGlobalDatabase"
      description          = "Aurora Global Database step"

      global_aurora_config {
        behavior                  = "switchoverOnly"
        global_cluster_identifier = "test-global-cluster"
        database_cluster_arns = [
          "arn:aws:rds:%[2]s:123456789012:cluster:test-cluster-1",
          "arn:aws:rds:%[3]s:123456789012:cluster:test-cluster-2"
        ]
        timeout_minutes = 45

        ungraceful {
          ungraceful = "failover"
        }
      }
    }

    # Parallel step with nested steps
    step {
      name                 = "parallel-step"
      execution_block_type = "Parallel"
      description          = "Parallel execution step"

      parallel_config {
        step {
          name                 = "parallel-lambda-1"
          execution_block_type = "CustomActionLambda"
          description          = "First parallel lambda"

          custom_action_lambda_config {
            region_to_run          = "activatingRegion"
            retry_interval_minutes = 2.0
            timeout_minutes        = 15

            lambda {
              arn = "arn:aws:lambda:%[3]s:123456789012:function:parallel-function-1"
            }
            lambda {
              arn = "arn:aws:lambda:%[2]s:123456789012:function:parallel-function-1-primary"
            }
          }
        }

        step {
          name                 = "parallel-lambda-2"
          execution_block_type = "CustomActionLambda"
          description          = "Second parallel lambda"

          custom_action_lambda_config {
            region_to_run          = "deactivatingRegion"
            retry_interval_minutes = 3.0
            timeout_minutes        = 20

            lambda {
              arn = "arn:aws:lambda:%[2]s:123456789012:function:parallel-function-2"
            }
            lambda {
              arn = "arn:aws:lambda:%[3]s:123456789012:function:parallel-function-2-secondary"
            }
          }
        }
      }
    }

    # Route53HealthCheck step
    step {
      name                 = "route53-health-check-step-activate"
      execution_block_type = "Route53HealthCheck"
      description          = "Route53 Health Check step for activate"

      route53_health_check_config {
        hosted_zone_id  = aws_route53_zone.test.zone_id
        record_name     = %[5]q
        timeout_minutes = 10

        record_set {
          record_set_identifier = "primary"
          region                = %[2]q
        }
        record_set {
          record_set_identifier = "secondary"
          region                = %[3]q
        }
      }
    }
  }

  # Deactivate workflow
  workflow {
    workflow_target_action = "deactivate"
    workflow_description   = "Deactivation workflow"

    # Route53HealthCheck step
    step {
      name                 = "route53-health-check-step"
      execution_block_type = "Route53HealthCheck"
      description          = "Route53 Health Check step"

      route53_health_check_config {
        hosted_zone_id  = aws_route53_zone.test.zone_id
        record_name     = %[5]q
        timeout_minutes = 10

        record_set {
          record_set_identifier = "primary"
          region                = %[2]q
        }
        record_set {
          record_set_identifier = "secondary"
          region                = %[3]q
        }
      }
    }
  }
}

resource "aws_route53_record" "test" {
  zone_id = aws_route53_zone.test.zone_id
  name    = %[5]q
  type    = "A"
  ttl     = "30"
  records = ["127.0.0.1", "127.0.0.27"]
}

resource "aws_route53_zone" "test" {
  name = %[4]q
}
`, rName, primaryRegion, alternateRegion, zoneName, recordName)
}

func testAccPlanConfig_complex_active_passive(rName, primaryRegion, alternateRegion, zoneName, recordName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name                            = %[1]q
  execution_role                  = aws_iam_role.test.arn
  recovery_approach               = "activePassive"
  regions                         = [%[2]q, %[3]q]
  primary_region                  = %[2]q
  description                     = "Complex test plan with multiple execution block types"
  recovery_time_objective_minutes = 60
  service_quota_checks_enabled    = false

  associated_alarms {
    map_block_key       = "test-alarm-1"
    alarm_type          = "applicationHealth"
    resource_identifier = "arn:aws:cloudwatch:%[2]s:123456789012:alarm:test-alarm-1"
  }

  report_configuration {
    report_output {
      s3_configuration {
        bucket_path  = "s3://region-switch-reports"
        bucket_owner = "123456789012"
      }
    }
  }

  # Activate workflow with multiple execution block types
  workflow {
    workflow_target_action = "activate"
    workflow_description   = "Activation workflow with multiple execution block types"

    # ARCRoutingControl step
    step {
      name                 = "arc-routing-control-step"
      execution_block_type = "ARCRoutingControl"
      description          = "ARC Routing Control step"

      arc_routing_control_config {
        region_and_routing_controls {
          region = %[3]q
          routing_control {
            routing_control_arn = "arn:aws:route53-recovery-control::123456789012:controlpanel/12345678901234567890123456789012/routingcontrol/1234567890123456"
            state               = "On"
          }
        }
        region_and_routing_controls {
          region = %[2]q
          routing_control {
            routing_control_arn = "arn:aws:route53-recovery-control::123456789012:controlpanel/12345678901234567890123456789013/routingcontrol/1234567890123457"
            state               = "Off"
          }
        }
        cross_account_role = "arn:aws:iam::123456789012:role/RoutingControlRole"
        external_id        = "routing-external-id"
        timeout_minutes    = 15
      }
    }

    # CustomActionLambda step
    step {
      name                 = "custom-lambda-step"
      execution_block_type = "CustomActionLambda"
      description          = "Custom Lambda execution step"

      custom_action_lambda_config {
        region_to_run          = "activatingRegion"
        retry_interval_minutes = 5.0
        timeout_minutes        = 30

        lambda {
          arn     = "arn:aws:lambda:%[3]s:123456789012:function:test-function"
          payload = "{\"action\":\"activate\"}"
        }
        lambda {
          arn = "arn:aws:lambda:%[2]s:123456789012:function:test-function-primary"
        }

        ungraceful {
          behavior = "skip"
        }
      }
    }

    # DocumentDB step
    step {
      name                 = "documentdb-step"
      execution_block_type = "DocumentDb"
      description          = "DocumentDB global cluster step"

      document_db_config {
        behavior                  = "failover"
        global_cluster_identifier = "test-docdb-global-cluster"
        database_cluster_arns = [
          "arn:aws:rds:%[2]s:123456789012:cluster:test-docdb-cluster-1",
          "arn:aws:rds:%[3]s:123456789012:cluster:test-docdb-cluster-2"
        ]
        cross_account_role = "arn:aws:iam::123456789012:role/DocumentDBRole"
        external_id        = "docdb-external-id"
        timeout_minutes    = 60

        ungraceful {
          ungraceful = "failover"
        }
      }
    }

    # EC2AutoScaling step
    step {
      name                 = "ec2-asg-step"
      execution_block_type = "EC2AutoScaling"
      description          = "EC2 Auto Scaling step"

      ec2_asg_capacity_increase_config {
        asg {
          arn                = "arn:aws:autoscaling:%[3]s:123456789012:autoScalingGroup:12345678-1234-1234-1234-123456789012:autoScalingGroupName/test-asg-1"
          cross_account_role = "arn:aws:iam::123456789012:role/ASGRole"
          external_id        = "asg-external-id"
        }
        asg {
          arn = "arn:aws:autoscaling:%[2]s:123456789012:autoScalingGroup:11111111-1111-1111-1111-111111111111:autoScalingGroupName/test-asg-primary"
        }
        capacity_monitoring_approach = "sampledMaxInLast24Hours"
        target_percent               = 150
        timeout_minutes              = 20

        wait_elb_target_group_healthy = "enabled"

        ungraceful {
          minimum_success_percentage = 80
        }
      }
    }

    # ECSServiceScaling step
    step {
      name                 = "ecs-scaling-step"
      execution_block_type = "ECSServiceScaling"
      description          = "ECS Service Scaling step"

      ecs_capacity_increase_config {
        service {
          cluster_arn        = "arn:aws:ecs:%[3]s:123456789012:cluster/test-cluster"
          service_arn        = "arn:aws:ecs:%[3]s:123456789012:service/test-cluster/test-service"
          cross_account_role = "arn:aws:iam::123456789012:role/ECSRole"
          external_id        = "ecs-external-id"
        }
        service {
          cluster_arn = "arn:aws:ecs:%[2]s:123456789012:cluster/test-cluster-primary"
          service_arn = "arn:aws:ecs:%[2]s:123456789012:service/test-cluster-primary/test-service-primary"
        }
        capacity_monitoring_approach = "containerInsightsMaxInLast24Hours"
        target_percent               = 200
        timeout_minutes              = 25

        wait_elb_target_group_healthy = "disabled"

        ungraceful {
          minimum_success_percentage = 90
        }
      }
    }

    # EKSResourceScaling step
    step {
      name                 = "eks-scaling-step"
      execution_block_type = "EKSResourceScaling"
      description          = "EKS Resource Scaling step"

      eks_resource_scaling_config {
        kubernetes_resource_type {
          api_version = "apps/v1"
          kind        = "Deployment"
        }

        eks_clusters {
          cluster_arn        = "arn:aws:eks:%[3]s:123456789012:cluster/test-cluster"
          cross_account_role = "arn:aws:iam::123456789012:role/EKSRole"
          external_id        = "eks-external-id"
        }
        eks_clusters {
          cluster_arn = "arn:aws:eks:%[2]s:123456789012:cluster/test-cluster-primary"
        }

        scaling_resources {
          namespace = "default"
          resources {
            resource_name = %[2]q
            name          = "test-deployment-secondary"
            namespace     = "default"
            hpa_name      = "test-hpa-secondary"
          }
          resources {
            resource_name = %[3]q
            name          = "test-deployment-primary"
            namespace     = "default"
            hpa_name      = "test-hpa-primary"
          }
        }

        capacity_monitoring_approach = "sampledMaxInLast24Hours"
        target_percent               = 175
        timeout_minutes              = 35

        ungraceful {
          minimum_success_percentage = 85
        }
      }
    }

    # Execution approval config
    step {
      name                 = "manual-approval-step"
      execution_block_type = "ManualApproval"
      description          = "Manual approval step"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 30
      }
    }

    # Global aurora config
    step {
      name                 = "aurora-global-step"
      execution_block_type = "AuroraGlobalDatabase"
      description          = "Aurora Global Database step"

      global_aurora_config {
        behavior                  = "switchoverOnly"
        global_cluster_identifier = "test-global-cluster"
        database_cluster_arns = [
          "arn:aws:rds:%[2]s:123456789012:cluster:test-cluster-1",
          "arn:aws:rds:%[3]s:123456789012:cluster:test-cluster-2"
        ]
        timeout_minutes = 45

        ungraceful {
          ungraceful = "failover"
        }
      }
    }

    # Parallel step with nested steps
    step {
      name                 = "parallel-step"
      execution_block_type = "Parallel"
      description          = "Parallel execution step"

      parallel_config {
        step {
          name                 = "parallel-lambda-1"
          execution_block_type = "CustomActionLambda"
          description          = "First parallel lambda"

          custom_action_lambda_config {
            region_to_run          = "activatingRegion"
            retry_interval_minutes = 2.0
            timeout_minutes        = 15

            lambda {
              arn = "arn:aws:lambda:%[3]s:123456789012:function:parallel-function-1"
            }
            lambda {
              arn = "arn:aws:lambda:%[2]s:123456789012:function:parallel-function-1-primary"
            }
          }
        }

        step {
          name                 = "parallel-lambda-2"
          execution_block_type = "CustomActionLambda"
          description          = "Second parallel lambda"

          custom_action_lambda_config {
            region_to_run          = "deactivatingRegion"
            retry_interval_minutes = 3.0
            timeout_minutes        = 20

            lambda {
              arn = "arn:aws:lambda:%[2]s:123456789012:function:parallel-function-2"
            }
            lambda {
              arn = "arn:aws:lambda:%[3]s:123456789012:function:parallel-function-2-secondary"
            }
          }
        }
      }
    }

    # RDS Promote Read Replica step
    step {
      name                 = "rds-promote-replica-step"
      execution_block_type = "RdsPromoteReadReplica"
      description          = "RDS Promote Read Replica step"

      rds_promote_read_replica_config {
        db_instance_arn_map = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:db:test-db-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:db:test-db-secondary"
        }
        timeout_minutes    = 45
        cross_account_role = "arn:aws:iam::123456789012:role/RdsPromoteReplicaRole"
        external_id        = "rds-promote-replica-external-id"
      }
    }

    # RDS Switchover Read Replica step
    step {
      name                 = "rds-switchover-read-replica-step"
      execution_block_type = "RdsSwitchoverReadReplica"
      description          = "RDS Switchover Read Replica step"

      rds_switchover_read_replica_config {
        db_instance_arn_map = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:db:test-switchover-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:db:test-switchover-secondary"
        }
        timeout_minutes    = 30
        cross_account_role = "arn:aws:iam::123456789012:role/RdsSwitchoverRole"
        external_id        = "rds-switchover-external-id"

        ungraceful {
          ungraceful = "promoteReadReplica"
        }
      }
    }

    # Route53HealthCheck step
    step {
      name                 = "route53-health-check-step-activate"
      execution_block_type = "Route53HealthCheck"
      description          = "Route53 Health Check step for activate"

      route53_health_check_config {
        hosted_zone_id  = aws_route53_zone.test.zone_id
        record_name     = %[5]q
        timeout_minutes = 10

        record_set {
          record_set_identifier = "primary"
          region                = %[2]q
        }
        record_set {
          record_set_identifier = "secondary"
          region                = %[3]q
        }
      }
    }
  }

  # PostRecovery workflow
  workflow {
    workflow_target_action = "postRecovery"
    workflow_description   = "PostRecovery workflow"

    # RDS Create Cross Region Replica step
    step {
      name                 = "rds-create-replica-step"
      execution_block_type = "RdsCreateCrossRegionReplica"
      description          = "RDS Create Cross Region Replica step"

      rds_create_cross_region_read_replica_config {
        db_instance_arn_map = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:db:test-db-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:db:test-db-secondary"
        }
        cross_account_role = "arn:aws:iam::123456789012:role/RdsReplicaRole"
        external_id        = "rds-replica-external-id"
        timeout_minutes    = 30
      }
    }
  }
}

resource "aws_route53_record" "test" {
  zone_id = aws_route53_zone.test.zone_id
  name    = %[5]q
  type    = "A"
  ttl     = "30"
  records = ["127.0.0.1", "127.0.0.27"]
}

resource "aws_route53_zone" "test" {
  name = %[4]q
}
`, rName, primaryRegion, alternateRegion, zoneName, recordName)
}

func testAccPlanConfig_route53HealthCheck(rName, zoneName, primaryRegion, alternateRegion string) string {
	return fmt.Sprintf(`
# Provider configuration for secondary region
provider "aws" {
  alias  = "secondary"
  region = %[4]q
}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

# VPCs for private hosted zone
resource "aws_vpc" "primary" {
  cidr_block           = "10.1.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Name = "%[1]s-primary"
  }
}

resource "aws_vpc" "secondary" {
  provider             = aws.secondary
  cidr_block           = "10.2.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Name = "%[1]s-secondary"
  }
}

# Private hosted zone
resource "aws_route53_zone" "private" {
  name = "%[2]s"

  vpc {
    vpc_id = aws_vpc.primary.id
  }

  vpc {
    vpc_id     = aws_vpc.secondary.id
    vpc_region = %[4]q
  }
}

# ARC Region Switch Plan with Route53 health checks
resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activeActive"
  regions           = [%[3]q, %[4]q]
  primary_region    = %[3]q
  description       = "Route53 health check integration test"

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "route53-health-check-primary"
      execution_block_type = "Route53HealthCheck"

      route53_health_check_config {
        hosted_zone_id  = aws_route53_zone.private.zone_id
        record_name     = "api-primary.%[2]s"
        timeout_minutes = 60
      }
    }

    step {
      name                 = "route53-health-check-secondary"
      execution_block_type = "Route53HealthCheck"

      route53_health_check_config {
        hosted_zone_id  = aws_route53_zone.private.zone_id
        record_name     = "api-secondary.%[2]s"
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "deactivate"

    step {
      name                 = "route53-health-check-primary"
      execution_block_type = "Route53HealthCheck"

      route53_health_check_config {
        hosted_zone_id  = aws_route53_zone.private.zone_id
        record_name     = "api-primary.%[2]s"
        timeout_minutes = 60
      }
    }

    step {
      name                 = "route53-health-check-secondary"
      execution_block_type = "Route53HealthCheck"

      route53_health_check_config {
        hosted_zone_id  = aws_route53_zone.private.zone_id
        record_name     = "api-secondary.%[2]s"
        timeout_minutes = 60
      }
    }
  }

  lifecycle {
    # WORKAROUND: Ignore workflow order changes for test stability
    # The ARC service returns workflows in non-deterministic order, causing
    # Terraform to detect configuration drift even when nothing changed.
    # In real usage, users wouldn't need this ignore_changes.
    ignore_changes = [workflow]
  }
}

# Data source to get health check IDs
data "aws_arcregionswitch_route53_health_checks" "test" {
  plan_arn = aws_arcregionswitch_plan.test.arn
}

# Filter health checks by region
locals {
  primary_health_check = [
    for hc in data.aws_arcregionswitch_route53_health_checks.test.health_checks :
    hc if hc.region == %[3]q
  ][0]

  secondary_health_check = [
    for hc in data.aws_arcregionswitch_route53_health_checks.test.health_checks :
    hc if hc.region == %[4]q
  ][0]
}

# Route53 records using health check IDs with weighted routing
resource "aws_route53_record" "primary" {
  zone_id         = aws_route53_zone.private.zone_id
  name            = "api"
  type            = "A"
  ttl             = 300
  records         = ["10.1.1.100"]
  health_check_id = local.primary_health_check.health_check_id
  set_identifier  = "primary"

  weighted_routing_policy {
    weight = 100
  }

  lifecycle {
    # WORKAROUND: Ignore health_check_id changes for test stability
    # Health check IDs are generated asynchronously by the ARC service and
    # can change between plan/apply cycles during testing. In real usage,
    # these IDs would be stable once created.
    ignore_changes = [health_check_id]
  }
}

resource "aws_route53_record" "secondary" {
  zone_id         = aws_route53_zone.private.zone_id
  name            = "api"
  type            = "A"
  ttl             = 300
  records         = ["10.2.1.100"]
  health_check_id = local.secondary_health_check.health_check_id
  set_identifier  = "secondary"

  weighted_routing_policy {
    weight = 100
  }

  lifecycle {
    # WORKAROUND: Ignore health_check_id changes for test stability
    # Health check IDs are generated asynchronously by the ARC service and
    # can change between plan/apply cycles during testing. In real usage,
    # these IDs would be stable once created.
    ignore_changes = [health_check_id]
  }
}
`, rName, zoneName, primaryRegion, alternateRegion)
}

func testAccPlanConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[3]q, %[2]q]
  primary_region    = %[3]q

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[2]q

    step {
      name                 = "basic-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "basic-step-primary"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region())
}

func testAccPlanConfig_update(rName, description string, rto int) string {
	alarms := fmt.Sprintf(`
  associated_alarms {
    map_block_key       = "test-alarm-1"
    alarm_type          = "trigger"
    resource_identifier = "arn:aws:cloudwatch:%s:123456789012:alarm:test-alarm-1"
  }`, acctest.Region())

	if rto == 60 {
		alarms += fmt.Sprintf(`
  associated_alarms {
    map_block_key       = "test-alarm-2"
    alarm_type          = "trigger"
    resource_identifier = "arn:aws:cloudwatch:%s:123456789012:alarm:test-alarm-2"
  }`, acctest.Region())
	}

	// Add triggers - simple for rto=30, more complex for rto=60
	triggers := fmt.Sprintf(`
  triggers {
    action                              = "activate"
    target_region                       = %q
    min_delay_minutes_between_executions = 30
    description                         = "Test trigger for activation"

    conditions {
      associated_alarm_name = "test-alarm-1"
      condition            = "red"
    }
  }`, acctest.AlternateRegion())

	if rto == 60 {
		triggers += fmt.Sprintf(`
  triggers {
    action                              = "deactivate"
    target_region                       = %q
    min_delay_minutes_between_executions = 60
    description                         = "Test trigger for deactivation"

    conditions {
      associated_alarm_name = "test-alarm-2"
      condition            = "green"
    }
  }`, acctest.Region())
	}

	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name                            = %[1]q
  execution_role                  = aws_iam_role.test.arn
  recovery_approach               = "activePassive"
  regions                         = [%[2]q, %[3]q]
  primary_region                  = %[3]q
  description                     = %[4]q
  recovery_time_objective_minutes = %[5]d
%[6]s
%[7]s
  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[2]q

    step {
      name                 = "basic-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "basic-step-primary"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region(), description, rto, alarms, triggers)
}

// serviceQuotaChecksEnabled is an HCL expression; "null" omits the argument.
func testAccPlanConfig_serviceQuotaChecksEnabled(rName, description, serviceQuotaChecksEnabled string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name                         = %[1]q
  execution_role               = aws_iam_role.test.arn
  recovery_approach            = "activePassive"
  regions                      = [%[3]q, %[2]q]
  primary_region               = %[3]q
  description                  = %[4]q
  service_quota_checks_enabled = %[5]s

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[2]q

    step {
      name                 = "basic-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "basic-step-primary"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region(), description, serviceQuotaChecksEnabled)
}

func testAccPlanConfig_minimalRegions(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[2]q

    step {
      name                 = "minimal-step-secondary"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "minimal-step-primary"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region())
}

func testAccPlanConfig_multipleWorkflowsSameAction(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activeActive"
  regions           = [%[3]q, %[2]q]
  primary_region    = %[3]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "activate-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "deactivate"

    step {
      name                 = "deactivate-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region())
}

func testAccPlanConfig_regionOverride(rName, regionOverride string) string {
	return fmt.Sprintf(`
resource "aws_arcregionswitch_plan" "test" {
  region = %[4]q

  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[3]q, %[2]q]
  primary_region    = %[3]q

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[2]q

    step {
      name                 = "basic-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "basic-step-primary"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}
`, rName, acctest.AlternateRegion(), acctest.Region(), regionOverride)
}

func testAccPlanConfig_rdsCreateCrossRegionReadReplica(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "postRecovery"

    step {
      name                 = "rds-create-replica-step"
      execution_block_type = "RdsCreateCrossRegionReplica"
      description          = "RDS Create Cross Region Replica step"

      rds_create_cross_region_read_replica_config {
        db_instance_arn_map = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:db:test-db-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:db:test-db-secondary"
        }
        cross_account_role = "arn:aws:iam::123456789012:role/RdsReplicaRole"
        external_id        = "rds-replica-external-id"
        timeout_minutes    = 30
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region())
}

func testAccPlanConfig_rdsPromoteReadReplica(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "rds-promote-replica-step"
      execution_block_type = "RdsPromoteReadReplica"
      description          = "RDS Promote Read Replica step"

      rds_promote_read_replica_config {
        db_instance_arn_map = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:db:test-db-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:db:test-db-secondary"
        }
        timeout_minutes = 45
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region())
}

func testAccPlanConfig_rdsSwitchoverReadReplica(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "rds-switchover-read-replica-step"
      execution_block_type = "RdsSwitchoverReadReplica"
      description          = "RDS Switchover Read Replica step"

      rds_switchover_read_replica_config {
        db_instance_arn_map = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:db:test-db-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:db:test-db-secondary"
        }
        timeout_minutes = 30

        ungraceful {
          ungraceful = "promoteReadReplica"
        }
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region())
}

func testAccPlanConfig_auroraProvisionedScaling(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "aurora-provisioned-scaling-step"
      execution_block_type = "AuroraProvisionedScaling"
      description          = "Aurora Provisioned Scaling step"

      aurora_provisioned_scaling_config {
        global_cluster_identifier = "test-global-cluster"
        timeout_minutes           = 60

        region_database_cluster_arns = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:cluster:test-cluster-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:cluster:test-cluster-secondary"
        }

        instance_arns = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:db:test-instance-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:db:test-instance-secondary"
        }
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_auroraServerlessScaling(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "aurora-serverless-scaling-step"
      execution_block_type = "AuroraServerlessScaling"
      description          = "Aurora Serverless Scaling step"

      aurora_serverless_scaling_config {
        global_cluster_identifier = "test-serverless-global"
        timeout_minutes           = 30
        target_percent            = 100

        region_database_cluster_arns = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:cluster:serverless-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:cluster:serverless-secondary"
        }
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_neptuneGlobalDatabase(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "neptune-global-database-step"
      execution_block_type = "NeptuneGlobalDatabase"
      description          = "Neptune Global Database step"

      neptune_global_database_config {
        behavior                  = "switchoverOnly"
        global_cluster_identifier = "test-neptune-global"
        timeout_minutes           = 30

        region_database_cluster_arns = {
          %[2]q = "arn:aws:rds:%[2]s:123456789012:cluster:neptune-primary"
          %[3]q = "arn:aws:rds:%[3]s:123456789012:cluster:neptune-secondary"
        }

        ungraceful {
          ungraceful = "failover"
        }
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_lambdaEventSourceMapping(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "lambda-esm-step"
      execution_block_type = "LambdaEventSourceMapping"
      description          = "Lambda Event Source Mapping step"

      lambda_event_source_mapping_config {
        action          = "enable"
        timeout_minutes = 10

        region_event_source_mapping {
          region = %[2]q
          arn    = "arn:aws:lambda:%[2]s:123456789012:event-source-mapping:aaaaaaaa-1111-2222-3333-444444444444"
        }

        region_event_source_mapping {
          region = %[3]q
          arn    = "arn:aws:lambda:%[3]s:123456789012:event-source-mapping:bbbbbbbb-5555-6666-7777-888888888888"
        }

        ungraceful {
          behavior = "skip"
        }
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_ssmSendCommandMinimal(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "ssm-send-command-step"
      execution_block_type = "SSMSendCommand"
      description          = "SSM Send Command step"

      ssm_send_command_config {
        retry_interval_minutes = 5

        region_document {
          region       = %[2]q
          document_arn = "arn:aws:ssm:%[2]s::document/AWS-RunShellScript"

          target {
            key    = "tag:Environment"
            values = ["production"]
          }
        }

        region_document {
          region       = %[3]q
          document_arn = "arn:aws:ssm:%[3]s::document/AWS-RunShellScript"

          target {
            key    = "tag:Environment"
            values = ["production"]
          }
        }
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_ssmSendCommand(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[2]q, %[3]q]
  primary_region    = %[2]q

  workflow {
    workflow_target_action = "activate"

    step {
      name                 = "ssm-send-command-step"
      execution_block_type = "SSMSendCommand"
      description          = "SSM Send Command step"

      ssm_send_command_config {
        retry_interval_minutes = 5
        timeout_minutes        = 30

        region_document {
          region       = %[2]q
          document_arn = "arn:aws:ssm:%[2]s:123456789012:document/MyRunbook"

          target {
            key    = "InstanceIds"
            values = ["i-1234567890abcdef0"]
          }

          parameters = {
            commands = ["echo hello"]
          }
        }

        region_document {
          region       = %[3]q
          document_arn = "arn:aws:ssm:%[3]s:123456789012:document/MyRunbook"

          target {
            key    = "InstanceIds"
            values = ["i-0987654321fedcba0"]
          }
        }

        ungraceful {
          behavior = "skip"
        }
      }
    }
  }
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccPlanConfig_reportConfiguration(rName string) string {
	return fmt.Sprintf(`
resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "arc-region-switch.amazonaws.com"
        }
      },
    ]
  })
}

resource "aws_s3_bucket" "test" {
  bucket        = %[1]q
  force_destroy = true
}

data "aws_caller_identity" "current" {}

resource "aws_arcregionswitch_plan" "test" {
  name              = %[1]q
  execution_role    = aws_iam_role.test.arn
  recovery_approach = "activePassive"
  regions           = [%[3]q, %[2]q]
  primary_region    = %[3]q

  report_configuration {
    report_output {
      s3_configuration {
        bucket_path  = aws_s3_bucket.test.bucket
        bucket_owner = data.aws_caller_identity.current.account_id
      }
    }
  }

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[2]q

    step {
      name                 = "basic-step"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }

  workflow {
    workflow_target_action = "activate"
    workflow_target_region = %[3]q

    step {
      name                 = "basic-step-primary"
      execution_block_type = "ManualApproval"

      execution_approval_config {
        approval_role   = aws_iam_role.test.arn
        timeout_minutes = 60
      }
    }
  }
}
`, rName, acctest.AlternateRegion(), acctest.Region())
}
