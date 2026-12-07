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
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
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

func (r *associationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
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
			"target_agent_space_arn": schema.StringAttribute{
				Description:   "ARN of the Agent Space on the other side of the connection.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"relationship_type": schema.StringAttribute{
				Description:   "Role of the local Agent Space in the relationship.",
				Required:      true,
				Validators:    []validator.String{enum.FrameworkValidate[awstypes.AgentSpaceRelationshipType]()},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"status": schema.StringAttribute{
				Description: "Validation status returned by AWS for this association.",
				Computed:    true,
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

	conn := r.Meta().DevOpsAgentClient(ctx)
	agentSpaceID := plan.AgentSpaceID.ValueString()
	existing, err := findAssociationByTargetARN(ctx, conn, agentSpaceID, plan.TargetAgentSpaceARN.ValueString())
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

	out, err := conn.AssociateService(ctx, &devopsagent.AssociateServiceInput{
		AgentSpaceId:  plan.AgentSpaceID.ValueStringPointer(),
		ServiceId:     plan.ServiceID.ValueStringPointer(),
		Configuration: plan.configuration(),
	})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.AgentSpaceID.ValueString())
		return
	}

	if err := plan.loadAssociation(out.Association); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.AgentSpaceID.ValueString())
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

	if err := state.loadAssociation(out.Association); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, state.AssociationID.ValueString())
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
	AgentSpaceID        types.String `tfsdk:"agent_space_id"`
	AssociationID       types.String `tfsdk:"association_id"`
	ServiceID           types.String `tfsdk:"service_id"`
	TargetAgentSpaceARN types.String `tfsdk:"target_agent_space_arn"`
	RelationshipType    types.String `tfsdk:"relationship_type"`
	Status              types.String `tfsdk:"status"`
}

func (m associationResourceModel) configuration() *awstypes.ServiceConfigurationMemberAgentspace {
	return &awstypes.ServiceConfigurationMemberAgentspace{Value: awstypes.AgentSpaceConfiguration{
		TargetAgentSpaceArn: m.TargetAgentSpaceARN.ValueStringPointer(),
		RelationshipType:    awstypes.AgentSpaceRelationshipType(m.RelationshipType.ValueString()),
	}}
}

func (m *associationResourceModel) loadAssociation(association *awstypes.Association) error {
	if association == nil {
		return fmt.Errorf("empty association response")
	}
	configuration, ok := association.Configuration.(*awstypes.ServiceConfigurationMemberAgentspace)
	if !ok || configuration == nil {
		return fmt.Errorf("expected an agentspace association, received %T", association.Configuration)
	}

	m.AgentSpaceID = types.StringPointerValue(association.AgentSpaceId)
	m.AssociationID = types.StringPointerValue(association.AssociationId)
	m.ServiceID = types.StringPointerValue(association.ServiceId)
	m.TargetAgentSpaceARN = types.StringPointerValue(configuration.Value.TargetAgentSpaceArn)
	m.RelationshipType = types.StringValue(string(configuration.Value.RelationshipType))
	m.Status = types.StringValue(string(association.Status))
	return nil
}

type associationImportID struct{}

func (associationImportID) Parse(id string) (string, map[string]any, error) {
	agentSpaceID, associationID, found := strings.Cut(id, ",")
	if !found || agentSpaceID == "" || associationID == "" || strings.Contains(associationID, ",") {
		return "", nil, fmt.Errorf("unexpected format for import ID %q, expected AGENT_SPACE_ID,ASSOCIATION_ID", id)
	}
	return id, map[string]any{"agent_space_id": agentSpaceID, "association_id": associationID}, nil
}
