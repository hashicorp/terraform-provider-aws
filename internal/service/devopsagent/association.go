// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/devopsagent/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const associationPropagationTimeout = 2 * time.Minute

// @FrameworkResource("aws_devopsagent_association", name="Association")
// @IdentityAttribute("agent_space_id")
// @IdentityAttribute("association_id")
// @ImportIDHandler("associationImportID")
// @Testing(hasNoPreExistingResource=true, importStateIdFunc="testAccAssociationImportStateID", importStateIdAttribute="association_id")
// @Testing(identityRegionOverrideTest=false)
// @Testing(generator=false)
// @Testing(requireEnvVarValue="DEVOPSAGENT_CONSTELLATION_AGENT_SPACE_ID")
// @Testing(requireEnvVarValue="DEVOPSAGENT_CONSTELLATION_SERVICE_ID")
// @Testing(requireEnvVarValue="DEVOPSAGENT_CONSTELLATION_TARGET_AGENT_SPACE_ARN")
func newAssociationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &associationResource{}, nil
}

type associationResource struct {
	framework.ResourceWithModel[associationResourceModel]
	framework.WithImportByIdentity
}

func (r *associationResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"agent_space_id": schema.StringAttribute{
				Description:   "Identifier of the local Agent Space.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"association_id": schema.StringAttribute{
				Description:   "Identifier of the association.",
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"service_id": schema.StringAttribute{
				Description:   "Identifier of the service. Use `aws` for AWS account associations, or the identifier of an existing service registration for other service types, such as the `agentspace` service registration of a constellation role.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"status": schema.StringAttribute{
				Description: "Validation status returned by AWS for this association.",
				Computed:    true,
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrConfiguration: schema.ListNestedBlock{
				Description: "Configuration of the associated service. Exactly one nested block is required.",
				CustomType:  fwtypes.NewListNestedObjectTypeOf[associationConfigurationModel](ctx),
				Validators:  []validator.List{listvalidator.IsRequired(), listvalidator.SizeAtMost(1)},
				NestedObject: schema.NestedBlockObject{
					Blocks: map[string]schema.Block{
						"agentspace": schema.ListNestedBlock{
							Description: "Constellation connection to another Agent Space.",
							CustomType:  fwtypes.NewListNestedObjectTypeOf[associationAgentSpaceModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
								listvalidator.ExactlyOneOf(
									path.MatchRelative().AtParent().AtName("aws"),
									path.MatchRelative().AtParent().AtName("source_aws"),
								),
							},
							PlanModifiers: []planmodifier.List{requiresReplaceOnBlockPresenceChange()},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"relationship_type": schema.StringAttribute{
										Description:   "Role of the local Agent Space in the relationship.",
										CustomType:    fwtypes.StringEnumType[awstypes.AgentSpaceRelationshipType](),
										Required:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
									"target_agent_space_arn": schema.StringAttribute{
										Description:   "ARN of the Agent Space on the other side of the connection.",
										Required:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
								},
							},
						},
						"aws": schema.ListNestedBlock{
							Description: "Association of the AWS account that hosts the Agent Space.",
							CustomType:  fwtypes.NewListNestedObjectTypeOf[associationAWSModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
								listvalidator.ExactlyOneOf(
									path.MatchRelative().AtParent().AtName("agentspace"),
									path.MatchRelative().AtParent().AtName("source_aws"),
								),
							},
							PlanModifiers: []planmodifier.List{requiresReplaceOnBlockPresenceChange()},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"account_id": schema.StringAttribute{
										Description:   "ID of the AWS account that hosts the Agent Space.",
										Required:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
									"account_type": schema.StringAttribute{
										Description:   "Type of the account. Valid value is `monitor`.",
										CustomType:    fwtypes.StringEnumType[awstypes.MonitorAccountType](),
										Required:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
									"agent_elevated_role_arn": schema.StringAttribute{
										Description: "ARN of the IAM role the agent assumes for elevated directed actions.",
										CustomType:  fwtypes.ARNType,
										Optional:    true,
									},
									"agent_elevated_role_arn_status": schema.StringAttribute{
										Description: "Validation status of `agent_elevated_role_arn`, updated asynchronously by the service. Valid values are `pending-confirmation`, `valid` and `invalid`.",
										CustomType:  fwtypes.StringEnumType[awstypes.ValidationStatus](),
										Computed:    true,
									},
									"assumable_role_arn": schema.StringAttribute{
										Description: "ARN of the IAM role the agent assumes to operate in the account.",
										CustomType:  fwtypes.ARNType,
										Required:    true,
									},
								},
							},
						},
						"source_aws": schema.ListNestedBlock{
							Description: "Association of a source AWS account.",
							CustomType:  fwtypes.NewListNestedObjectTypeOf[associationSourceAWSModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
								listvalidator.ExactlyOneOf(
									path.MatchRelative().AtParent().AtName("agentspace"),
									path.MatchRelative().AtParent().AtName("aws"),
								),
							},
							PlanModifiers: []planmodifier.List{requiresReplaceOnBlockPresenceChange()},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"account_id": schema.StringAttribute{
										Description:   "ID of the source AWS account.",
										Required:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
									"account_type": schema.StringAttribute{
										Description:   "Type of the account. Valid value is `source`.",
										CustomType:    fwtypes.StringEnumType[awstypes.SourceAccountType](),
										Required:      true,
										PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
									},
									"agent_elevated_role_arn": schema.StringAttribute{
										Description: "ARN of the IAM role the agent assumes for elevated directed actions in the source account.",
										CustomType:  fwtypes.ARNType,
										Optional:    true,
									},
									"agent_elevated_role_arn_status": schema.StringAttribute{
										Description: "Validation status of `agent_elevated_role_arn`, updated asynchronously by the service. Valid values are `pending-confirmation`, `valid` and `invalid`.",
										CustomType:  fwtypes.StringEnumType[awstypes.ValidationStatus](),
										Computed:    true,
									},
									"assumable_role_arn": schema.StringAttribute{
										Description: "ARN of the IAM role the agent assumes to operate in the source account.",
										CustomType:  fwtypes.ARNType,
										Required:    true,
									},
									"external_id": schema.StringAttribute{
										Description: "External ID the agent passes when assuming the roles in the source account, to prevent the confused deputy problem.",
										Optional:    true,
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

// requiresReplaceOnBlockPresenceChange forces replacement when the association moves
// from one service configuration type to another, but not when the attributes
// of a configuration that is present in both the state and the plan change.
func requiresReplaceOnBlockPresenceChange() planmodifier.List {
	return listplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.ListRequest, resp *listplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = req.StateValue.IsNull() != req.PlanValue.IsNull() ||
				(len(req.StateValue.Elements()) == 0) != (len(req.PlanValue.Elements()) == 0)
		},
		"Replace the association when the service configuration type changes.",
		"Replace the association when the service configuration type changes.",
	)
}

func (r *associationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan associationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	var input devopsagent.AssociateServiceInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().DevOpsAgentClient(ctx)
	agentSpaceID := plan.AgentSpaceID.ValueString()
	existing, err := findAssociationByConfiguration(ctx, conn, agentSpaceID, input.Configuration)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, agentSpaceID)
		return
	}
	if existing != nil {
		resp.Diagnostics.AddError(
			"DevOps Agent association already exists",
			fmt.Sprintf("Import the existing association with ID %q before managing it with Terraform.", agentSpaceID+","+aws.ToString(existing.AssociationId)),
		)
		return
	}

	// A newly created role is not immediately assumable by the service:
	//   ValidationException: Invalid STS role configuration for session
	//   monitorVerificationAssociationRoleSession. Verify the role's trust policy.
	out, err := tfresource.RetryWhenIsAErrorMessageContains[*devopsagent.AssociateServiceOutput, *awstypes.ValidationException](ctx, associationPropagationTimeout, func(ctx context.Context) (*devopsagent.AssociateServiceOutput, error) {
		return conn.AssociateService(ctx, &input)
	}, "Invalid STS role configuration")
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, agentSpaceID)
		return
	}

	prior := plan
	smerr.AddEnrich(ctx, &resp.Diagnostics, plan.flatten(ctx, out.Association))
	smerr.AddEnrich(ctx, &resp.Diagnostics, keepSourceExternalID(ctx, prior, &plan))
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *associationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state associationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.Meta().DevOpsAgentClient(ctx).GetAssociation(ctx, &devopsagent.GetAssociationInput{
		AgentSpaceId:  state.AgentSpaceID.ValueStringPointer(),
		AssociationId: state.AssociationID.ValueStringPointer(),
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, state.AssociationID.ValueString())
		return
	}

	prior := state
	smerr.AddEnrich(ctx, &resp.Diagnostics, state.flatten(ctx, out.Association))
	smerr.AddEnrich(ctx, &resp.Diagnostics, keepSourceExternalID(ctx, prior, &state))
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *associationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state associationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	var input devopsagent.UpdateAssociationInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}
	input.AssociationId = state.AssociationID.ValueStringPointer()

	conn := r.Meta().DevOpsAgentClient(ctx)
	out, err := tfresource.RetryWhenIsAErrorMessageContains[*devopsagent.UpdateAssociationOutput, *awstypes.ValidationException](ctx, associationPropagationTimeout, func(ctx context.Context) (*devopsagent.UpdateAssociationOutput, error) {
		return conn.UpdateAssociation(ctx, &input)
	}, "Invalid STS role configuration")
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, state.AssociationID.ValueString())
		return
	}

	prior := plan
	smerr.AddEnrich(ctx, &resp.Diagnostics, plan.flatten(ctx, out.Association))
	smerr.AddEnrich(ctx, &resp.Diagnostics, keepSourceExternalID(ctx, prior, &plan))
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *associationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state associationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.Meta().DevOpsAgentClient(ctx).DisassociateService(ctx, &devopsagent.DisassociateServiceInput{
		AgentSpaceId:  state.AgentSpaceID.ValueStringPointer(),
		AssociationId: state.AssociationID.ValueStringPointer(),
	})
	if err != nil && !errs.IsA[*awstypes.ResourceNotFoundException](err) {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, state.AssociationID.ValueString())
	}
}

func findAssociationByConfiguration(ctx context.Context, conn devopsagent.ListAssociationsAPIClient, agentSpaceID string, want awstypes.ServiceConfiguration) (*awstypes.Association, error) {
	pages := devopsagent.NewListAssociationsPaginator(conn, &devopsagent.ListAssociationsInput{
		AgentSpaceId: aws.String(agentSpaceID),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, association := range page.Associations {
			if associationConfigurationMatches(association.Configuration, want) {
				return &association, nil
			}
		}
	}
	return nil, nil
}

// associationConfigurationMatches reports whether two service configurations
// identify the same connection: the same target Agent Space for a constellation,
// the same account for an AWS account association.
func associationConfigurationMatches(got, want awstypes.ServiceConfiguration) bool {
	switch want := want.(type) {
	case *awstypes.ServiceConfigurationMemberAgentspace:
		got, ok := got.(*awstypes.ServiceConfigurationMemberAgentspace)
		return ok && aws.ToString(got.Value.TargetAgentSpaceArn) == aws.ToString(want.Value.TargetAgentSpaceArn)
	case *awstypes.ServiceConfigurationMemberAws:
		got, ok := got.(*awstypes.ServiceConfigurationMemberAws)
		return ok && aws.ToString(got.Value.AccountId) == aws.ToString(want.Value.AccountId)
	case *awstypes.ServiceConfigurationMemberSourceAws:
		got, ok := got.(*awstypes.ServiceConfigurationMemberSourceAws)
		return ok && aws.ToString(got.Value.AccountId) == aws.ToString(want.Value.AccountId)
	}
	return false
}

type associationResourceModel struct {
	framework.WithRegionModel
	AgentSpaceID  types.String                                                   `tfsdk:"agent_space_id"`
	AssociationID types.String                                                   `tfsdk:"association_id"`
	Configuration fwtypes.ListNestedObjectValueOf[associationConfigurationModel] `tfsdk:"configuration"`
	ServiceID     types.String                                                   `tfsdk:"service_id"`
	Status        types.String                                                   `tfsdk:"status"`
}

type associationConfigurationModel struct {
	AgentSpace fwtypes.ListNestedObjectValueOf[associationAgentSpaceModel] `tfsdk:"agentspace"`
	AWS        fwtypes.ListNestedObjectValueOf[associationAWSModel]        `tfsdk:"aws"`
	SourceAWS  fwtypes.ListNestedObjectValueOf[associationSourceAWSModel]  `tfsdk:"source_aws"`
}

type associationAgentSpaceModel struct {
	RelationshipType    fwtypes.StringEnum[awstypes.AgentSpaceRelationshipType] `tfsdk:"relationship_type"`
	TargetAgentSpaceARN types.String                                            `tfsdk:"target_agent_space_arn"`
}

type associationAWSModel struct {
	AccountID                  types.String                                    `tfsdk:"account_id"`
	AccountType                fwtypes.StringEnum[awstypes.MonitorAccountType] `tfsdk:"account_type"`
	AgentElevatedRoleARN       fwtypes.ARN                                     `tfsdk:"agent_elevated_role_arn"`
	AgentElevatedRoleARNStatus fwtypes.StringEnum[awstypes.ValidationStatus]   `tfsdk:"agent_elevated_role_arn_status"`
	AssumableRoleARN           fwtypes.ARN                                     `tfsdk:"assumable_role_arn"`
}

type associationSourceAWSModel struct {
	AccountID                  types.String                                   `tfsdk:"account_id"`
	AccountType                fwtypes.StringEnum[awstypes.SourceAccountType] `tfsdk:"account_type"`
	AgentElevatedRoleARN       fwtypes.ARN                                    `tfsdk:"agent_elevated_role_arn"`
	AgentElevatedRoleARNStatus fwtypes.StringEnum[awstypes.ValidationStatus]  `tfsdk:"agent_elevated_role_arn_status"`
	AssumableRoleARN           fwtypes.ARN                                    `tfsdk:"assumable_role_arn"`
	ExternalID                 types.String                                   `tfsdk:"external_id"`
}

var (
	_ flex.Expander  = associationConfigurationModel{}
	_ flex.Flattener = &associationConfigurationModel{}
)

func (m associationConfigurationModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics
	switch {
	case !m.AgentSpace.IsNull():
		var configuration awstypes.AgentSpaceConfiguration
		diags.Append(flex.Expand(ctx, m.AgentSpace, &configuration)...)
		return &awstypes.ServiceConfigurationMemberAgentspace{Value: configuration}, diags
	case !m.AWS.IsNull():
		var configuration awstypes.AWSConfiguration
		diags.Append(flex.Expand(ctx, m.AWS, &configuration)...)
		return &awstypes.ServiceConfigurationMemberAws{Value: configuration}, diags
	case !m.SourceAWS.IsNull():
		var configuration awstypes.SourceAwsConfiguration
		diags.Append(flex.Expand(ctx, m.SourceAWS, &configuration)...)
		return &awstypes.ServiceConfigurationMemberSourceAws{Value: configuration}, diags
	default:
		smerr.AddError(ctx, &diags, fmt.Errorf("one of agentspace, aws or source_aws must be configured"))
		return nil, diags
	}
}

func (m *associationConfigurationModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	m.AgentSpace = fwtypes.NewListNestedObjectValueOfNull[associationAgentSpaceModel](ctx)
	m.AWS = fwtypes.NewListNestedObjectValueOfNull[associationAWSModel](ctx)
	m.SourceAWS = fwtypes.NewListNestedObjectValueOfNull[associationSourceAWSModel](ctx)

	switch t := v.(type) {
	case awstypes.ServiceConfigurationMemberAgentspace:
		diags.Append(flex.Flatten(ctx, t.Value, &m.AgentSpace)...)
	case *awstypes.ServiceConfigurationMemberAgentspace:
		diags.Append(flex.Flatten(ctx, t.Value, &m.AgentSpace)...)
	case awstypes.ServiceConfigurationMemberAws:
		diags.Append(flex.Flatten(ctx, t.Value, &m.AWS)...)
	case *awstypes.ServiceConfigurationMemberAws:
		diags.Append(flex.Flatten(ctx, t.Value, &m.AWS)...)
	case awstypes.ServiceConfigurationMemberSourceAws:
		diags.Append(flex.Flatten(ctx, t.Value, &m.SourceAWS)...)
	case *awstypes.ServiceConfigurationMemberSourceAws:
		diags.Append(flex.Flatten(ctx, t.Value, &m.SourceAWS)...)
	default:
		smerr.AddError(ctx, &diags, fmt.Errorf("unsupported association configuration type %T", v))
	}
	return diags
}

func (m *associationResourceModel) flatten(ctx context.Context, association *awstypes.Association) diag.Diagnostics {
	var diags diag.Diagnostics
	if association == nil {
		smerr.AddError(ctx, &diags, tfresource.NewEmptyResultError(), smerr.ID, m.AssociationID.ValueString())
		return diags
	}
	diags.Append(flex.Flatten(ctx, association, m)...)
	return diags
}

// keepSourceExternalID copies the configured external ID into the flattened
// model when the service does not return one, so the value from the plan or
// prior state does not drift to null.
func keepSourceExternalID(ctx context.Context, prior associationResourceModel, got *associationResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	priorExternalID := sourceExternalID(ctx, prior, &diags)
	if diags.HasError() || priorExternalID.IsNull() || priorExternalID.IsUnknown() {
		return diags
	}

	configuration, d := got.Configuration.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || configuration == nil {
		return diags
	}
	sourceAWS, d := configuration.SourceAWS.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || sourceAWS == nil || !sourceAWS.ExternalID.IsNull() {
		return diags
	}

	sourceAWS.ExternalID = priorExternalID
	configuration.SourceAWS = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, sourceAWS)
	got.Configuration = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, configuration)
	return diags
}

func sourceExternalID(ctx context.Context, model associationResourceModel, diags *diag.Diagnostics) types.String {
	configuration, d := model.Configuration.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || configuration == nil {
		return types.StringNull()
	}
	sourceAWS, d := configuration.SourceAWS.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || sourceAWS == nil {
		return types.StringNull()
	}
	return sourceAWS.ExternalID
}

type associationImportID struct{}

func (associationImportID) Parse(id string) (string, map[string]any, error) {
	agentSpaceID, associationID, found := strings.Cut(id, ",")
	if !found || agentSpaceID == "" || associationID == "" || strings.Contains(associationID, ",") {
		return "", nil, fmt.Errorf("unexpected format for import ID %q, expected AGENT_SPACE_ID,ASSOCIATION_ID", id)
	}
	return id, map[string]any{"agent_space_id": agentSpaceID, "association_id": associationID}, nil
}
