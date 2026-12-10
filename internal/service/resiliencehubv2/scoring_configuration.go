// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resiliencehubv2

import (
	"context"
	"fmt"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/service/resiliencehubv2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/resiliencehubv2/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	fwschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_resiliencehubv2_scoring_configuration", name="Scoring Configuration")
// @SingletonIdentity
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/resiliencehubv2/types;awstypes;awstypes.ScoringConfiguration")
// @Testing(hasNoPreExistingResource=true)
// @Testing(serialize=true)
// @Testing(generator=false)
// Identity Tests are hand-written in scoring_configuration_identity_test.go.
// @Testing(identityTest=false)
func newScoringConfigurationResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &scoringConfigurationResource{}, nil
}

// The scoring configuration is a per-account, per-Region singleton. It always exists: GetScoringConfiguration returns
// a disabled default when nothing has been saved, and there is no Delete API.
type scoringConfigurationResource struct {
	framework.ResourceWithModel[scoringConfigurationResourceModel]
	framework.WithImportByIdentity
}

func (r *scoringConfigurationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = fwschema.Schema{
		Attributes: map[string]fwschema.Attribute{
			names.AttrScope: fwschema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ScoringConfigurationScope](),
				Required:   true,
			},
			names.AttrSource: fwschema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ScoringConfigurationSource](),
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrStatus: fwschema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.EnablementStatus](),
				Required:   true,
			},
			"updated_at": fwschema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
		},
		Blocks: map[string]fwschema.Block{
			"score_thresholds": fwschema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[scoreThresholdsModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: fwschema.NestedBlockObject{
					Attributes: map[string]fwschema.Attribute{
						"fair": fwschema.Int32Attribute{
							Required: true,
							Validators: []validator.Int32{
								int32validator.Between(0, 100),
							},
						},
						"good": fwschema.Int32Attribute{
							Required: true,
							Validators: []validator.Int32{
								int32validator.Between(0, 100),
							},
						},
					},
				},
			},
			"signals": fwschema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[scoringSignalsModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: fwschema.NestedBlockObject{
					Blocks: map[string]fwschema.Block{
						"failure_mode_assessment": fwschema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[failureModeAssessmentSignalsModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: fwschema.NestedBlockObject{
								Blocks: map[string]fwschema.Block{
									"failure_mode_assessment_recency": fwschema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[failureModeAssessmentRecencySignalModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: fwschema.NestedBlockObject{
											Attributes: map[string]fwschema.Attribute{
												"staleness_threshold_days": fwschema.Int32Attribute{
													Optional: true,
													Validators: []validator.Int32{
														int32validator.Between(1, 90),
													},
												},
												names.AttrStatus: fwschema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.EnablementStatus](),
													Optional:   true,
												},
												names.AttrWeight: fwschema.Int32Attribute{
													Optional: true,
													Validators: []validator.Int32{
														int32validator.Between(0, 100),
													},
												},
											},
										},
									},
									"failure_mode_finding_resolution_rate": fwschema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[failureModeFindingResolutionRateSignalModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: fwschema.NestedBlockObject{
											Attributes: map[string]fwschema.Attribute{
												"resolution_target_days": fwschema.Int32Attribute{
													Optional: true,
													Validators: []validator.Int32{
														int32validator.Between(1, 90),
													},
												},
												names.AttrStatus: fwschema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.EnablementStatus](),
													Optional:   true,
												},
												names.AttrWeight: fwschema.Int32Attribute{
													Optional: true,
													Validators: []validator.Int32{
														int32validator.Between(0, 100),
													},
												},
											},
										},
									},
									"failure_mode_finding_severity": fwschema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[scoringSignalModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: fwschema.NestedBlockObject{
											Attributes: map[string]fwschema.Attribute{
												names.AttrStatus: fwschema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.EnablementStatus](),
													Optional:   true,
												},
												names.AttrWeight: fwschema.Int32Attribute{
													Optional: true,
													Validators: []validator.Int32{
														int32validator.Between(0, 100),
													},
												},
											},
										},
									},
									"policy_achievability": fwschema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[scoringSignalModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: fwschema.NestedBlockObject{
											Attributes: map[string]fwschema.Attribute{
												names.AttrStatus: fwschema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.EnablementStatus](),
													Optional:   true,
												},
												names.AttrWeight: fwschema.Int32Attribute{
													Optional: true,
													Validators: []validator.Int32{
														int32validator.Between(0, 100),
													},
												},
											},
										},
									},
								},
							},
						},
						"resilience_testing": fwschema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[resilienceTestingSignalsModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: fwschema.NestedBlockObject{
								Blocks: map[string]fwschema.Block{
									"test_run_success_rate": fwschema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[scoringSignalModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: fwschema.NestedBlockObject{
											Attributes: map[string]fwschema.Attribute{
												names.AttrStatus: fwschema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.EnablementStatus](),
													Optional:   true,
												},
												names.AttrWeight: fwschema.Int32Attribute{
													Optional: true,
													Validators: []validator.Int32{
														int32validator.Between(0, 100),
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *scoringConfigurationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scoringConfigurationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ResilienceHubV2Client(ctx)

	// Create does not overwrite an enabled configuration, the account's own or an organization standard. It must be
	// imported to be managed by Terraform.
	existing, err := findScoringConfiguration(ctx, conn)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if existing.Status == awstypes.EnablementStatusEnabled {
		smerr.AddError(ctx, &resp.Diagnostics, smarterr.NewError(fmt.Errorf("scoring configuration already exists (status %s, source %s); import it to manage it with Terraform", existing.Status, existing.Source)))
		return
	}

	var input resiliencehubv2.PutScoringConfigurationInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	output, err := conn.PutScoringConfiguration(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	// Set values for unknowns.
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output.ScoringConfiguration, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *scoringConfigurationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scoringConfigurationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ResilienceHubV2Client(ctx)

	scoringConfiguration, err := findScoringConfiguration(ctx, conn)
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, scoringConfiguration, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, state))
}

func (r *scoringConfigurationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scoringConfigurationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ResilienceHubV2Client(ctx)

	// PutScoringConfiguration replaces the whole configuration: an omitted block is cleared, so the full plan is sent.
	var input resiliencehubv2.PutScoringConfigurationInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	output, err := conn.PutScoringConfiguration(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	// Set values for unknowns.
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output.ScoringConfiguration, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *scoringConfigurationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().ResilienceHubV2Client(ctx)

	// There is no Delete API. Disable scoring for the account, which clears its services' resilience scores.
	input := resiliencehubv2.PutScoringConfigurationInput{
		Scope:  awstypes.ScoringConfigurationScopeAccount,
		Status: awstypes.EnablementStatusDisabled,
	}
	_, err := conn.PutScoringConfiguration(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
	}
}

func findScoringConfiguration(ctx context.Context, conn *resiliencehubv2.Client) (*awstypes.ScoringConfiguration, error) {
	var input resiliencehubv2.GetScoringConfigurationInput
	output, err := conn.GetScoringConfiguration(ctx, &input)

	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if output == nil || output.ScoringConfiguration == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return output.ScoringConfiguration, nil
}

type scoringConfigurationResourceModel struct {
	framework.WithRegionModel
	Scope           fwtypes.StringEnum[awstypes.ScoringConfigurationScope]  `tfsdk:"scope"`
	ScoreThresholds fwtypes.ListNestedObjectValueOf[scoreThresholdsModel]   `tfsdk:"score_thresholds"`
	Signals         fwtypes.ListNestedObjectValueOf[scoringSignalsModel]    `tfsdk:"signals"`
	Source          fwtypes.StringEnum[awstypes.ScoringConfigurationSource] `tfsdk:"source"`
	Status          fwtypes.StringEnum[awstypes.EnablementStatus]           `tfsdk:"status"`
	UpdatedAt       timetypes.RFC3339                                       `tfsdk:"updated_at"`
}

type scoreThresholdsModel struct {
	Fair types.Int32 `tfsdk:"fair"`
	Good types.Int32 `tfsdk:"good"`
}

type scoringSignalsModel struct {
	FailureModeAssessment fwtypes.ListNestedObjectValueOf[failureModeAssessmentSignalsModel] `tfsdk:"failure_mode_assessment"`
	ResilienceTesting     fwtypes.ListNestedObjectValueOf[resilienceTestingSignalsModel]     `tfsdk:"resilience_testing"`
}

type failureModeAssessmentSignalsModel struct {
	FailureModeAssessmentRecency     fwtypes.ListNestedObjectValueOf[failureModeAssessmentRecencySignalModel]     `tfsdk:"failure_mode_assessment_recency"`
	FailureModeFindingResolutionRate fwtypes.ListNestedObjectValueOf[failureModeFindingResolutionRateSignalModel] `tfsdk:"failure_mode_finding_resolution_rate"`
	FailureModeFindingSeverity       fwtypes.ListNestedObjectValueOf[scoringSignalModel]                          `tfsdk:"failure_mode_finding_severity"`
	PolicyAchievability              fwtypes.ListNestedObjectValueOf[scoringSignalModel]                          `tfsdk:"policy_achievability"`
}

type resilienceTestingSignalsModel struct {
	TestRunSuccessRate fwtypes.ListNestedObjectValueOf[scoringSignalModel] `tfsdk:"test_run_success_rate"`
}

type failureModeAssessmentRecencySignalModel struct {
	StalenessThresholdDays types.Int32                                   `tfsdk:"staleness_threshold_days"`
	Status                 fwtypes.StringEnum[awstypes.EnablementStatus] `tfsdk:"status"`
	Weight                 types.Int32                                   `tfsdk:"weight"`
}

type failureModeFindingResolutionRateSignalModel struct {
	ResolutionTargetDays types.Int32                                   `tfsdk:"resolution_target_days"`
	Status               fwtypes.StringEnum[awstypes.EnablementStatus] `tfsdk:"status"`
	Weight               types.Int32                                   `tfsdk:"weight"`
}

// scoringSignalModel holds the settings shared by every signal: the failure mode finding severity, policy
// achievability, and test run success rate signals have no others.
type scoringSignalModel struct {
	Status fwtypes.StringEnum[awstypes.EnablementStatus] `tfsdk:"status"`
	Weight types.Int32                                   `tfsdk:"weight"`
}
