// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/devopsagent/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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

// @FrameworkResource("aws_devopsagent_association", name="Association")
// @IdentityAttribute("agent_space_id")
// @IdentityAttribute("association_id")
// @ImportIDHandler("associationImportID")
// @Testing(hasNoPreExistingResource=true, importStateIdFunc="testAccAssociationImportStateID", importStateIdAttribute="association_id")
// @Testing(identityRegionOverrideTest=false)
// @Testing(requireEnvVarValue="DEVOPSAGENT_CONSTELLATION_AGENT_SPACE_ID")
// @Testing(requireEnvVarValue="DEVOPSAGENT_CONSTELLATION_SERVICE_ID")
// @Testing(requireEnvVarValue="DEVOPSAGENT_CONSTELLATION_TARGET_AGENT_SPACE_ARN")
func newAssociationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &associationResource{}, nil
}

type associationResource struct {
	framework.ResourceWithModel[associationResourceModel]
	framework.WithImportByIdentity
	framework.WithNoUpdate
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
				Description:   "Identifier of an existing agentspace service registration for the constellation role.",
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
							Validators:  []validator.List{listvalidator.IsRequired(), listvalidator.SizeAtMost(1)},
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
					},
				},
			},
		},
	}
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
	if configuration, ok := input.Configuration.(*awstypes.ServiceConfigurationMemberAgentspace); ok {
		existing, err := findAssociationByTargetARN(ctx, conn, agentSpaceID, aws.ToString(configuration.Value.TargetAgentSpaceArn))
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
	}

	out, err := conn.AssociateService(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, agentSpaceID)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, plan.flatten(ctx, out.Association))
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

	smerr.AddEnrich(ctx, &resp.Diagnostics, state.flatten(ctx, out.Association))
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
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

func findAssociationByTargetARN(ctx context.Context, conn devopsagent.ListAssociationsAPIClient, agentSpaceID, targetARN string) (*awstypes.Association, error) {
	pages := devopsagent.NewListAssociationsPaginator(conn, &devopsagent.ListAssociationsInput{
		AgentSpaceId: aws.String(agentSpaceID),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, association := range page.Associations {
			configuration, ok := association.Configuration.(*awstypes.ServiceConfigurationMemberAgentspace)
			if ok && configuration != nil && aws.ToString(configuration.Value.TargetAgentSpaceArn) == targetARN {
				return &association, nil
			}
		}
	}
	return nil, nil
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
}

type associationAgentSpaceModel struct {
	RelationshipType    fwtypes.StringEnum[awstypes.AgentSpaceRelationshipType] `tfsdk:"relationship_type"`
	TargetAgentSpaceARN types.String                                            `tfsdk:"target_agent_space_arn"`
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
	default:
		smerr.AddError(ctx, &diags, fmt.Errorf("agentspace must be configured"))
		return nil, diags
	}
}

func (m *associationConfigurationModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics
	switch t := v.(type) {
	case awstypes.ServiceConfigurationMemberAgentspace:
		diags.Append(flex.Flatten(ctx, t.Value, &m.AgentSpace)...)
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

type associationImportID struct{}

func (associationImportID) Parse(id string) (string, map[string]any, error) {
	agentSpaceID, associationID, found := strings.Cut(id, ",")
	if !found || agentSpaceID == "" || associationID == "" || strings.Contains(associationID, ",") {
		return "", nil, fmt.Errorf("unexpected format for import ID %q, expected AGENT_SPACE_ID,ASSOCIATION_ID", id)
	}
	return id, map[string]any{"agent_space_id": agentSpaceID, "association_id": associationID}, nil
}
