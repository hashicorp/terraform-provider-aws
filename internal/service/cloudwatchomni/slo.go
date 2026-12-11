// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudwatchomni

import (
	"context"
	"fmt"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchomni"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchomni/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tfobjectvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/objectvalidator"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_cloudwatchomni_slo", name="SLO")
// @Tags(identifierAttribute="arn")
// @IdentityAttribute("space_id")
// @IdentityAttribute("slo_id")
// @ImportIDHandler("sloImportID")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/cloudwatchomni/types;awstypes;awstypes.OmniSlo")
// @Testing(preCheck="testAccPreCheck")
// @Testing(hasNoPreExistingResource=true)
// @Testing(serialize=true)
// @Testing(importStateIdAttributes="space_id;slo_id", importStateIdAttributesSep="flex.ResourceIdSeparator")
func newSLOResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &sloResource{}, nil
}

type sloResource struct {
	framework.ResourceWithModel[sloResourceModel]
	framework.WithImportByIdentity
}

func (r *sloResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	queryBlock := func(required bool) schema.ListNestedBlock {
		validators := []validator.List{
			listvalidator.SizeAtMost(1),
		}
		if required {
			validators = append(validators, listvalidator.IsRequired())
		}

		return schema.ListNestedBlock{
			CustomType: fwtypes.NewListNestedObjectTypeOf[alertRuleQueryModel](ctx),
			Validators: validators,
			NestedObject: schema.NestedBlockObject{
				Attributes: map[string]schema.Attribute{
					names.AttrExpression: schema.StringAttribute{
						Required: true,
						Validators: []validator.String{
							stringvalidator.LengthAtLeast(1),
						},
					},
					"language": schema.StringAttribute{
						CustomType: fwtypes.StringEnumType[awstypes.QueryLanguage](),
						Required:   true,
					},
				},
			},
		}
	}

	periodConditionBlock := func() schema.ListNestedBlock {
		return schema.ListNestedBlock{
			CustomType: fwtypes.NewListNestedObjectTypeOf[sloPeriodConditionModel](ctx),
			Validators: []validator.List{
				listvalidator.SizeAtMost(1),
			},
			NestedObject: schema.NestedBlockObject{
				Attributes: map[string]schema.Attribute{
					"comparator": schema.StringAttribute{
						CustomType: fwtypes.StringEnumType[awstypes.Comparator](),
						Required:   true,
					},
					"threshold": schema.Float64Attribute{
						Required: true,
					},
				},
			},
		}
	}

	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					// UpdateOmniSlo leaves an omitted description unchanged, so removing the description requires replacement.
					stringplanmodifier.RequiresReplaceIf(func(ctx context.Context, request planmodifier.StringRequest, response *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						response.RequiresReplace = request.PlanValue.IsNull() && !request.StateValue.IsNull()
					}, "Removing the description requires replacement.", "Removing the description requires replacement."),
				},
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"slo_id": framework.IDAttribute(),
			"space_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					lazystringvalidator.RegexMatches(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`, "must be a space ID"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
		Blocks: map[string]schema.Block{
			"objective": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[sloObjectiveModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						names.AttrTarget: schema.Float64Attribute{
							Required: true,
							Validators: []validator.Float64{
								float64validator.Between(0, 100),
							},
						},
						"warning_budget_consumed_ratio": schema.Float64Attribute{
							Optional: true,
							Validators: []validator.Float64{
								float64validator.Between(0, 1),
							},
						},
					},
					Blocks: map[string]schema.Block{
						"time_window": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[sloTimeWindowModel](ctx),
							Validators: []validator.List{
								listvalidator.IsRequired(),
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Validators: []validator.Object{
									tfobjectvalidator.ExactlyOneOfChildren(
										path.MatchRelative().AtName("calendar"),
										path.MatchRelative().AtName("rolling"),
									),
								},
								Blocks: map[string]schema.Block{
									"calendar": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[sloCalendarWindowModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"time_zone": schema.StringAttribute{
													Optional: true,
													Computed: true,
													PlanModifiers: []planmodifier.String{
														stringplanmodifier.UseStateForUnknown(),
													},
												},
												names.AttrUnit: schema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.SloCalendarUnit](),
													Required:   true,
												},
												"week_start_day": schema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.SloWeekDay](),
													Optional:   true,
													Computed:   true,
													PlanModifiers: []planmodifier.String{
														stringplanmodifier.UseStateForUnknown(),
													},
												},
											},
										},
									},
									"rolling": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[sloRollingWindowModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"days": schema.Int32Attribute{
													Required: true,
													Validators: []validator.Int32{
														int32validator.OneOf(1, 7, 28, 30),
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
			"service_attributes": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[sloServiceAttributesModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"cloud_account_id": schema.StringAttribute{
							Optional: true,
						},
						"cloud_provider": schema.StringAttribute{
							Optional: true,
						},
						"cloud_region": schema.StringAttribute{
							Optional: true,
						},
						"deployment_environment_name": schema.StringAttribute{
							Optional: true,
						},
						names.AttrServiceName: schema.StringAttribute{
							Required: true,
						},
						"service_namespace": schema.StringAttribute{
							Optional: true,
						},
					},
				},
			},
			"sli": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[sliModel](ctx),
				Validators: []validator.List{
					listvalidator.IsRequired(),
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Validators: []validator.Object{
						tfobjectvalidator.ExactlyOneOfChildren(
							path.MatchRelative().AtName("events"),
							path.MatchRelative().AtName("periods"),
						),
					},
					Blocks: map[string]schema.Block{
						"events": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[sliEventsModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									"bad":   queryBlock(false),
									"good":  queryBlock(false),
									"total": queryBlock(true),
								},
							},
						},
						"periods": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[sliPeriodsModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"period_minutes": schema.Int32Attribute{
										Optional: true,
										Computed: true,
										PlanModifiers: []planmodifier.Int32{
											int32planmodifier.UseStateForUnknown(),
										},
										Validators: []validator.Int32{
											int32validator.OneOf(1, 5),
										},
									},
								},
								Blocks: map[string]schema.Block{
									"bad":   periodConditionBlock(),
									"good":  periodConditionBlock(),
									"query": queryBlock(true),
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *sloResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan sloResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().CloudWatchOmniClient(ctx)

	name := fwflex.StringValueFromFramework(ctx, plan.Name)
	var input cloudwatchomni.CreateOmniSloInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	// Additional fields.
	input.ClientToken = aws.String(create.UniqueId(ctx))

	// CreateOmniSlo takes a tag map, but the tag operations live in the cloudwatch package and use a slice.
	if tags := keyValueTags(ctx, getTagsIn(ctx)).Map(); len(tags) > 0 {
		input.Tags = tags
	}

	out, err := conn.CreateOmniSlo(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.Name, name)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out.Slo, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *sloResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sloResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().CloudWatchOmniClient(ctx)

	spaceID, sloID := fwflex.StringValueFromFramework(ctx, state.SpaceID), fwflex.StringValueFromFramework(ctx, state.SLOID)
	out, err := findSLOByTwoPartKey(ctx, conn, spaceID, sloID)
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, sloID)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *sloResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state sloResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().CloudWatchOmniClient(ctx)

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		spaceID, sloID := fwflex.StringValueFromFramework(ctx, plan.SpaceID), fwflex.StringValueFromFramework(ctx, plan.SLOID)
		input := cloudwatchomni.UpdateOmniSloInput{
			SloId:   aws.String(sloID),
			SpaceId: aws.String(spaceID),
		}

		if !plan.Description.Equal(state.Description) {
			input.Description = fwflex.StringFromFramework(ctx, plan.Description)
		}

		if !plan.Name.Equal(state.Name) {
			input.Name = fwflex.StringFromFramework(ctx, plan.Name)
		}

		// Objective, service attributes and SLI are each replaced whole, so send the full block.
		if !plan.Objective.Equal(state.Objective) {
			var objective awstypes.SloObjective
			smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan.Objective, &objective))
			if resp.Diagnostics.HasError() {
				return
			}
			input.Objective = &objective
		}

		if !plan.ServiceAttributes.Equal(state.ServiceAttributes) {
			var serviceAttributes awstypes.SloServiceAttributes
			smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan.ServiceAttributes, &serviceAttributes))
			if resp.Diagnostics.HasError() {
				return
			}
			input.ServiceAttributes = &serviceAttributes
		}

		if !plan.SLI.Equal(state.SLI) {
			var sli awstypes.Sli
			smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan.SLI, &sli))
			if resp.Diagnostics.HasError() {
				return
			}
			input.Sli = sli
		}

		if _, err := conn.UpdateOmniSlo(ctx, &input); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, sloID)
			return
		}

		// UpdateOmniSlo returns no output; read back to resolve service defaults such as the calendar time zone.
		out, err := findSLOByTwoPartKey(ctx, conn, spaceID, sloID)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, sloID)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *sloResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sloResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().CloudWatchOmniClient(ctx)

	spaceID, sloID := fwflex.StringValueFromFramework(ctx, state.SpaceID), fwflex.StringValueFromFramework(ctx, state.SLOID)
	input := cloudwatchomni.DeleteOmniSloInput{
		SloId:   aws.String(sloID),
		SpaceId: aws.String(spaceID),
	}
	_, err := conn.DeleteOmniSlo(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		// A missing space is reported as AccessDeniedException.
		if errs.IsA[*awstypes.AccessDeniedException](err) {
			_, findErr := findSLOByTwoPartKey(ctx, conn, spaceID, sloID)
			if retry.NotFound(findErr) {
				return
			}
			if findErr != nil {
				smerr.AddError(ctx, &resp.Diagnostics, findErr, smerr.ID, sloID)
				return
			}
		}

		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, sloID)
		return
	}
}

var (
	_ inttypes.ImportIDParser = sloImportID{}
)

type sloImportID struct{}

func (sloImportID) Parse(id string) (string, map[string]any, error) {
	const (
		importIDPartCount = 2
	)
	parts, err := intflex.ExpandResourceId(id, importIDPartCount, false)
	if err != nil {
		return "", nil, fmt.Errorf("unexpected format for ID (%[1]s), expected space_id%[2]sslo_id: %w", id, intflex.ResourceIdSeparator, err)
	}

	result := map[string]any{
		"slo_id":   parts[1],
		"space_id": parts[0],
	}

	return id, result, nil
}

// findSLOByTwoPartKey returns the SLO, or a NotFoundError if the SLO or its space doesn't exist.
func findSLOByTwoPartKey(ctx context.Context, conn *cloudwatchomni.Client, spaceID, sloID string) (*awstypes.OmniSlo, error) {
	input := cloudwatchomni.GetOmniSloInput{
		SloId:   aws.String(sloID),
		SpaceId: aws.String(spaceID),
	}

	out, err := conn.GetOmniSlo(ctx, &input)
	switch {
	case errs.IsA[*awstypes.ResourceNotFoundException](err):
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	case errs.IsA[*awstypes.AccessDeniedException](err):
		// The service returns AccessDeniedException instead of ResourceNotFoundException for a missing space,
		// so only treat the error as not found once the space's absence is confirmed.
		_, spaceErr := findSpaceByID(ctx, conn, spaceID)
		if retry.NotFound(spaceErr) {
			return nil, smarterr.NewError(&retry.NotFoundError{
				LastError: err,
			})
		}
		if spaceErr != nil {
			return nil, smarterr.NewError(spaceErr)
		}

		return nil, smarterr.NewError(err)
	case err != nil:
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.Slo == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out.Slo, nil
}

type sloResourceModel struct {
	framework.WithRegionModel
	Description       types.String                                               `tfsdk:"description"`
	Name              types.String                                               `tfsdk:"name"`
	Objective         fwtypes.ListNestedObjectValueOf[sloObjectiveModel]         `tfsdk:"objective"`
	ServiceAttributes fwtypes.ListNestedObjectValueOf[sloServiceAttributesModel] `tfsdk:"service_attributes"`
	SLI               fwtypes.ListNestedObjectValueOf[sliModel]                  `tfsdk:"sli"`
	SLOARN            types.String                                               `tfsdk:"arn"`
	SLOID             types.String                                               `tfsdk:"slo_id"`
	SpaceID           types.String                                               `tfsdk:"space_id"`
	Tags              tftags.Map                                                 `tfsdk:"tags"`
	TagsAll           tftags.Map                                                 `tfsdk:"tags_all"`
}

type sloObjectiveModel struct {
	Target                     types.Float64                                       `tfsdk:"target"`
	TimeWindow                 fwtypes.ListNestedObjectValueOf[sloTimeWindowModel] `tfsdk:"time_window"`
	WarningBudgetConsumedRatio types.Float64                                       `tfsdk:"warning_budget_consumed_ratio"`
}

type sloTimeWindowModel struct {
	Calendar fwtypes.ListNestedObjectValueOf[sloCalendarWindowModel] `tfsdk:"calendar"`
	Rolling  fwtypes.ListNestedObjectValueOf[sloRollingWindowModel]  `tfsdk:"rolling"`
}

var (
	_ fwflex.Expander  = sloTimeWindowModel{}
	_ fwflex.Flattener = &sloTimeWindowModel{}
)

func (m *sloTimeWindowModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	m.Calendar = fwtypes.NewListNestedObjectValueOfNull[sloCalendarWindowModel](ctx)
	m.Rolling = fwtypes.NewListNestedObjectValueOfNull[sloRollingWindowModel](ctx)

	switch t := v.(type) {
	case awstypes.SloTimeWindowMemberCalendar:
		var model sloCalendarWindowModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}

		var d diag.Diagnostics
		m.Calendar, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)
	case awstypes.SloTimeWindowMemberRolling:
		var model sloRollingWindowModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}

		var d diag.Diagnostics
		m.Rolling, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)
	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("sloTimeWindowModel.Flatten: %T", v),
		)
	}

	return diags
}

func (m sloTimeWindowModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics

	switch {
	case !m.Calendar.IsNull():
		model, d := m.Calendar.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.SloTimeWindowMemberCalendar
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, model, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	case !m.Rolling.IsNull():
		model, d := m.Rolling.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.SloTimeWindowMemberRolling
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, model, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

type sloCalendarWindowModel struct {
	TimeZone     types.String                                 `tfsdk:"time_zone"`
	Unit         fwtypes.StringEnum[awstypes.SloCalendarUnit] `tfsdk:"unit"`
	WeekStartDay fwtypes.StringEnum[awstypes.SloWeekDay]      `tfsdk:"week_start_day"`
}

type sloRollingWindowModel struct {
	Days types.Int32 `tfsdk:"days"`
}

type sloServiceAttributesModel struct {
	CloudAccountID            types.String `tfsdk:"cloud_account_id"`
	CloudProvider             types.String `tfsdk:"cloud_provider"`
	CloudRegion               types.String `tfsdk:"cloud_region"`
	DeploymentEnvironmentName types.String `tfsdk:"deployment_environment_name"`
	ServiceName               types.String `tfsdk:"service_name"`
	ServiceNamespace          types.String `tfsdk:"service_namespace"`
}

type sliModel struct {
	Events  fwtypes.ListNestedObjectValueOf[sliEventsModel]  `tfsdk:"events"`
	Periods fwtypes.ListNestedObjectValueOf[sliPeriodsModel] `tfsdk:"periods"`
}

var (
	_ fwflex.Expander  = sliModel{}
	_ fwflex.Flattener = &sliModel{}
)

func (m *sliModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	m.Events = fwtypes.NewListNestedObjectValueOfNull[sliEventsModel](ctx)
	m.Periods = fwtypes.NewListNestedObjectValueOfNull[sliPeriodsModel](ctx)

	switch t := v.(type) {
	case awstypes.SliMemberEvents:
		var model sliEventsModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}

		var d diag.Diagnostics
		m.Events, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)
	case awstypes.SliMemberPeriods:
		var model sliPeriodsModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}

		var d diag.Diagnostics
		m.Periods, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)
	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("sliModel.Flatten: %T", v),
		)
	}

	return diags
}

func (m sliModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics

	switch {
	case !m.Events.IsNull():
		model, d := m.Events.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.SliMemberEvents
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, model, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	case !m.Periods.IsNull():
		model, d := m.Periods.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.SliMemberPeriods
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, model, &r.Value))
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

type sliEventsModel struct {
	Bad   fwtypes.ListNestedObjectValueOf[alertRuleQueryModel] `tfsdk:"bad"`
	Good  fwtypes.ListNestedObjectValueOf[alertRuleQueryModel] `tfsdk:"good"`
	Total fwtypes.ListNestedObjectValueOf[alertRuleQueryModel] `tfsdk:"total"`
}

type sliPeriodsModel struct {
	Bad           fwtypes.ListNestedObjectValueOf[sloPeriodConditionModel] `tfsdk:"bad"`
	Good          fwtypes.ListNestedObjectValueOf[sloPeriodConditionModel] `tfsdk:"good"`
	PeriodMinutes types.Int32                                              `tfsdk:"period_minutes"`
	Query         fwtypes.ListNestedObjectValueOf[alertRuleQueryModel]     `tfsdk:"query"`
}

type sloPeriodConditionModel struct {
	Comparator fwtypes.StringEnum[awstypes.Comparator] `tfsdk:"comparator"`
	Threshold  types.Float64                           `tfsdk:"threshold"`
}
