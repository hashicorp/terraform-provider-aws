// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securityagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/securityagent/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_securityagent_agent_space", name="Agent Space")
// @IdentityAttribute("agent_space_id")
// @Tags(identifierAttribute="arn")
// @Testing(hasNoPreExistingResource=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(importStateIdAttribute="agent_space_id")
// @Testing(serialize=true)
func newAgentSpaceResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &agentSpaceResource{}, nil
}

type agentSpaceResource struct {
	framework.ResourceWithModel[agentSpaceResourceModel]
	framework.WithImportByIdentity
}

func (r *agentSpaceResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"agent_space_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
			},
			// Computed because the application's default key is used when this is not set.
			names.AttrKMSKeyID: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			"target_domain_ids": schema.SetAttribute{
				CustomType:  fwtypes.SetOfStringType,
				ElementType: types.StringType,
				Optional:    true,
				PlanModifiers: []planmodifier.Set{
					// The API ignores an empty list, so removing every target domain needs a new agent space.
					setplanmodifier.RequiresReplaceIf(func(ctx context.Context, request planmodifier.SetRequest, response *setplanmodifier.RequiresReplaceIfFuncResponse) {
						response.RequiresReplace = allTargetDomainsRemoved(request.StateValue, request.PlanValue)
					}, "Removing every target domain requires replacement.", "Removing every target domain requires replacement."),
				},
			},
			"updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
		},
		Blocks: map[string]schema.Block{
			"aws_resources": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[awsResourcesModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"iam_roles": schema.SetAttribute{
							CustomType:  fwtypes.SetOfARNType,
							ElementType: fwtypes.ARNType,
							Optional:    true,
						},
						"lambda_function_arns": schema.SetAttribute{
							CustomType:  fwtypes.SetOfARNType,
							ElementType: fwtypes.ARNType,
							Optional:    true,
						},
						"log_groups": schema.SetAttribute{
							CustomType:  fwtypes.SetOfARNType,
							ElementType: fwtypes.ARNType,
							Optional:    true,
						},
						"s3_buckets": schema.SetAttribute{
							CustomType:  fwtypes.SetOfARNType,
							ElementType: fwtypes.ARNType,
							Optional:    true,
						},
						"secret_arns": schema.SetAttribute{
							CustomType:  fwtypes.SetOfARNType,
							ElementType: fwtypes.ARNType,
							Optional:    true,
						},
					},
					Blocks: map[string]schema.Block{
						"vpcs": schema.SetNestedBlock{
							CustomType: fwtypes.NewSetNestedObjectTypeOf[vpcConfigModel](ctx),
							NestedObject: schema.NestedBlockObject{
								CustomType: fwtypes.NewObjectTypeOf[vpcConfigModel](ctx),
								Attributes: map[string]schema.Attribute{
									"security_group_arns": schema.SetAttribute{
										CustomType:  fwtypes.SetOfARNType,
										ElementType: fwtypes.ARNType,
										Optional:    true,
									},
									"subnet_arns": schema.SetAttribute{
										CustomType:  fwtypes.SetOfARNType,
										ElementType: fwtypes.ARNType,
										Optional:    true,
									},
									"vpc_arn": schema.StringAttribute{
										CustomType: fwtypes.ARNType,
										Required:   true,
									},
								},
							},
						},
					},
				},
			},
			"code_review_settings": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[codeReviewSettingsModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"controls_scanning": schema.BoolAttribute{
							Required: true,
						},
						"general_purpose_scanning": schema.BoolAttribute{
							Required: true,
						},
					},
				},
			},
		},
	}
}

func (r *agentSpaceResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data agentSpaceResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	var input securityagent.CreateAgentSpaceInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, data, &input))
	if response.Diagnostics.HasError() {
		return
	}
	input.Tags = getTagsIn(ctx)

	output, err := conn.CreateAgentSpace(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.Name.ValueString())
		return
	}
	if output == nil || output.AgentSpaceId == nil {
		smerr.AddError(ctx, &response.Diagnostics, tfresource.NewEmptyResultError())
		return
	}

	id := aws.ToString(output.AgentSpaceId)
	data.AgentSpaceID = types.StringValue(id)

	smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, &awstypes.AgentSpace{
		AgentSpaceId:       output.AgentSpaceId,
		Name:               output.Name,
		AwsResources:       output.AwsResources,
		CodeReviewSettings: output.CodeReviewSettings,
		CreatedAt:          output.CreatedAt,
		Description:        output.Description,
		KmsKeyId:           output.KmsKeyId,
		TargetDomainIds:    output.TargetDomainIds,
		UpdatedAt:          output.UpdatedAt,
	}, &data))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *agentSpaceResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data agentSpaceResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	output, err := findAgentSpaceByID(ctx, conn, data.AgentSpaceID.ValueString())
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &response.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.AgentSpaceID.ValueString())
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, output, &data))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *agentSpaceResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var old, new agentSpaceResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &old))
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &new))
	if response.Diagnostics.HasError() {
		return
	}

	diff, d := fwflex.Diff(ctx, new, old)
	smerr.AddEnrich(ctx, &response.Diagnostics, d)
	if response.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		var input securityagent.UpdateAgentSpaceInput
		smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, new, &input, diff.IgnoredFieldNamesOpts()...))
		if response.Diagnostics.HasError() {
			return
		}
		input.AgentSpaceId = old.AgentSpaceID.ValueStringPointer()
		// The API requires the name on every update.
		input.Name = new.Name.ValueStringPointer()

		// An omitted member leaves the current value in place, so removed values are sent as empty.
		if new.Description.IsNull() && !old.Description.IsNull() {
			input.Description = aws.String("")
		}
		if new.AWSResources.IsNull() && !old.AWSResources.IsNull() {
			input.AwsResources = &awstypes.AWSResources{}
		}
		if input.AwsResources != nil {
			fillEmptyAWSResources(input.AwsResources)
		}
		if new.CodeReviewSettings.IsNull() && !old.CodeReviewSettings.IsNull() {
			input.CodeReviewSettings = &awstypes.CodeReviewSettings{
				ControlsScanning:       aws.Bool(false),
				GeneralPurposeScanning: aws.Bool(false),
			}
		}

		output, err := conn.UpdateAgentSpace(ctx, &input)
		if err != nil {
			smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, old.AgentSpaceID.ValueString())
			return
		}
		if output == nil {
			smerr.AddError(ctx, &response.Diagnostics, tfresource.NewEmptyResultError(), smerr.ID, old.AgentSpaceID.ValueString())
			return
		}

		// The update output has no KmsKeyId; the key forces replacement, so the value in state is current.
		smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, &awstypes.AgentSpace{
			AgentSpaceId:       output.AgentSpaceId,
			Name:               output.Name,
			AwsResources:       output.AwsResources,
			CodeReviewSettings: output.CodeReviewSettings,
			CreatedAt:          output.CreatedAt,
			Description:        output.Description,
			KmsKeyId:           old.KMSKeyID.ValueStringPointer(),
			TargetDomainIds:    output.TargetDomainIds,
			UpdatedAt:          output.UpdatedAt,
		}, &new))
		if response.Diagnostics.HasError() {
			return
		}
	} else {
		// A tags-only update does not change updated_at.
		new.UpdatedAt = old.UpdatedAt
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &new))
}

func (r *agentSpaceResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data agentSpaceResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "deleting Security Agent Agent Space", map[string]any{
		"agent_space_id": data.AgentSpaceID.ValueString(),
	})

	input := securityagent.DeleteAgentSpaceInput{
		AgentSpaceId: data.AgentSpaceID.ValueStringPointer(),
	}
	_, err := conn.DeleteAgentSpace(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.AgentSpaceID.ValueString())
	}
}

func findAgentSpaceByID(ctx context.Context, conn *securityagent.Client, id string) (*awstypes.AgentSpace, error) {
	input := securityagent.BatchGetAgentSpacesInput{
		AgentSpaceIds: []string{id},
	}

	output, err := conn.BatchGetAgentSpaces(ctx, &input)
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if output == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	// A missing agent space is reported in NotFound rather than as an error.
	for _, v := range output.AgentSpaces {
		if aws.ToString(v.AgentSpaceId) == id {
			return &v, nil
		}
	}

	return nil, smarterr.NewError(&retry.NotFoundError{
		Message: "agent space " + id + " not found",
	})
}

// fillEmptyAWSResources replaces nil members with empty ones so that omitted values are cleared on update.
func fillEmptyAWSResources(v *awstypes.AWSResources) {
	if v.IamRoles == nil {
		v.IamRoles = []string{}
	}
	if v.LambdaFunctionArns == nil {
		v.LambdaFunctionArns = []string{}
	}
	if v.LogGroups == nil {
		v.LogGroups = []string{}
	}
	if v.S3Buckets == nil {
		v.S3Buckets = []string{}
	}
	if v.SecretArns == nil {
		v.SecretArns = []string{}
	}
	if v.Vpcs == nil {
		v.Vpcs = []awstypes.VpcConfig{}
	}
}

type agentSpaceResourceModel struct {
	framework.WithRegionModel
	AgentSpaceID       types.String                                             `tfsdk:"agent_space_id"`
	ARN                types.String                                             `tfsdk:"arn"`
	AWSResources       fwtypes.ListNestedObjectValueOf[awsResourcesModel]       `tfsdk:"aws_resources"`
	CodeReviewSettings fwtypes.ListNestedObjectValueOf[codeReviewSettingsModel] `tfsdk:"code_review_settings"`
	CreatedAt          timetypes.RFC3339                                        `tfsdk:"created_at"`
	Description        types.String                                             `tfsdk:"description" autoflex:",omitempty"`
	KMSKeyID           fwtypes.ARN                                              `tfsdk:"kms_key_id"`
	Name               types.String                                             `tfsdk:"name"`
	Tags               tftags.Map                                               `tfsdk:"tags"`
	TagsAll            tftags.Map                                               `tfsdk:"tags_all"`
	TargetDomainIDs    fwtypes.SetOfString                                      `tfsdk:"target_domain_ids" autoflex:",omitempty"`
	UpdatedAt          timetypes.RFC3339                                        `tfsdk:"updated_at"`
}

type awsResourcesModel struct {
	IAMRoles           fwtypes.SetOfARN                               `tfsdk:"iam_roles" autoflex:",omitempty"`
	LambdaFunctionARNs fwtypes.SetOfARN                               `tfsdk:"lambda_function_arns" autoflex:",omitempty"`
	LogGroups          fwtypes.SetOfARN                               `tfsdk:"log_groups" autoflex:",omitempty"`
	S3Buckets          fwtypes.SetOfARN                               `tfsdk:"s3_buckets" autoflex:",omitempty"`
	SecretARNs         fwtypes.SetOfARN                               `tfsdk:"secret_arns" autoflex:",omitempty"`
	VPCs               fwtypes.SetNestedObjectValueOf[vpcConfigModel] `tfsdk:"vpcs" autoflex:",omitempty"`
}

type vpcConfigModel struct {
	SecurityGroupARNs fwtypes.SetOfARN `tfsdk:"security_group_arns" autoflex:",omitempty"`
	SubnetARNs        fwtypes.SetOfARN `tfsdk:"subnet_arns" autoflex:",omitempty"`
	VPCARN            fwtypes.ARN      `tfsdk:"vpc_arn"`
}

type codeReviewSettingsModel struct {
	ControlsScanning       types.Bool `tfsdk:"controls_scanning"`
	GeneralPurposeScanning types.Bool `tfsdk:"general_purpose_scanning"`
}

func (r *agentSpaceResource) flatten(ctx context.Context, space *awstypes.AgentSpace, data *agentSpaceResourceModel) diag.Diagnostics {
	v := *space
	// Treat empty blocks returned by the API as unset when they are not configured.
	// A configured block is always kept, so an explicit false/false code_review_settings is preserved.
	if res := v.AwsResources; res != nil && data.AWSResources.IsNull() &&
		len(res.IamRoles) == 0 && len(res.LambdaFunctionArns) == 0 && len(res.LogGroups) == 0 &&
		len(res.S3Buckets) == 0 && len(res.SecretArns) == 0 && len(res.Vpcs) == 0 {
		v.AwsResources = nil
	}
	if c := v.CodeReviewSettings; c != nil && data.CodeReviewSettings.IsNull() &&
		!aws.ToBool(c.ControlsScanning) && !aws.ToBool(c.GeneralPurposeScanning) {
		v.CodeReviewSettings = nil
	}

	diags := fwflex.Flatten(ctx, &v, data)
	if diags.HasError() {
		return diags
	}
	// The API does not return an ARN.
	// ARN format from the Service Authorization Reference: arn:${Partition}:securityagent:${Region}:${Account}:agent-space/${AgentId}.
	data.ARN = types.StringValue(r.Meta().RegionalARN(ctx, names.SecurityAgent, "agent-space/"+data.AgentSpaceID.ValueString()))

	return diags
}

// allTargetDomainsRemoved reports whether a plan removes every target domain.
// The API ignores an empty list, so that change needs a new agent space.
// An unknown plan value is not a removal; it is decided at apply time.
func allTargetDomainsRemoved(state, plan types.Set) bool {
	if plan.IsUnknown() || state.IsUnknown() {
		return false
	}
	return plan.Length(fwtypes.CollectionLengthUnhandledAsZero) == 0 && state.Length(fwtypes.CollectionLengthUnhandledAsZero) > 0
}
