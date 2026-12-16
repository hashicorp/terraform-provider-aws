// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securityagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/securityagent/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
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

// @FrameworkResource("aws_securityagent_application", name="Application")
// @IdentityAttribute("application_id")
// @Tags(identifierAttribute="arn")
// @Testing(hasNoPreExistingResource=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(importStateIdAttribute="application_id")
// @Testing(serialize=true)
func newApplicationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &applicationResource{}, nil
}

type applicationResource struct {
	framework.ResourceWithModel[applicationResourceModel]
	framework.WithImportByIdentity
}

func (r *applicationResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrApplicationID: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			// The API returns the key ARN even when given a key ID or alias, so only ARNs are accepted.
			"default_kms_key_id": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Optional:   true,
			},
			names.AttrDomain: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrName: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrRoleARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
		Blocks: map[string]schema.Block{
			"idc_configuration": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[idcConfigurationModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				PlanModifiers: []planmodifier.List{
					// Only adding, removing or changing the Identity Center instance needs a new application.
					// Comparing the whole block would also count the computed idc_application_arn.
					listplanmodifier.RequiresReplaceIf(func(ctx context.Context, request planmodifier.ListRequest, response *listplanmodifier.RequiresReplaceIfFuncResponse) {
						var plan, state []idcConfigurationModel
						response.Diagnostics.Append(request.PlanValue.ElementsAs(ctx, &plan, false)...)
						response.Diagnostics.Append(request.StateValue.ElementsAs(ctx, &state, false)...)
						if response.Diagnostics.HasError() {
							return
						}
						response.RequiresReplace = len(plan) != len(state) || (len(plan) == 1 && !plan[0].IDCInstanceARN.Equal(state[0].IDCInstanceARN))
					}, "Changing the IAM Identity Center instance requires replacement.", "Changing the IAM Identity Center instance requires replacement."),
				},
				NestedObject: schema.NestedBlockObject{
					CustomType: fwtypes.NewObjectTypeOf[idcConfigurationModel](ctx),
					Attributes: map[string]schema.Attribute{
						"idc_application_arn": schema.StringAttribute{
							CustomType: fwtypes.ARNType,
							Computed:   true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
						},
						"idc_instance_arn": schema.StringAttribute{
							CustomType: fwtypes.ARNType,
							Required:   true,
						},
					},
				},
			},
		},
	}
}

func (r *applicationResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data applicationResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	var input securityagent.CreateApplicationInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, data, &input))
	if response.Diagnostics.HasError() {
		return
	}
	input.Tags = getTagsIn(ctx)

	// The instance ARN is flattened in the API's create input, so it isn't mapped by AutoFlex.
	idc, d := data.IDCConfiguration.ToPtr(ctx)
	smerr.AddEnrich(ctx, &response.Diagnostics, d)
	if response.Diagnostics.HasError() {
		return
	}
	if idc != nil {
		input.IdcInstanceArn = idc.IDCInstanceARN.ValueStringPointer()
	}

	output, err := conn.CreateApplication(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err)
		return
	}
	if output == nil || output.ApplicationId == nil {
		smerr.AddError(ctx, &response.Diagnostics, tfresource.NewEmptyResultError())
		return
	}

	id := aws.ToString(output.ApplicationId)
	data.ApplicationID = types.StringValue(id)

	got, err := findApplicationByID(ctx, conn, id)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, got, &data))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *applicationResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data applicationResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	output, err := findApplicationByID(ctx, conn, data.ApplicationID.ValueString())
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &response.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.ApplicationID.ValueString())
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, output, &data))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *applicationResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var old, new applicationResourceModel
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
		var input securityagent.UpdateApplicationInput
		smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, new, &input, diff.IgnoredFieldNamesOpts()...))
		if response.Diagnostics.HasError() {
			return
		}
		input.ApplicationId = old.ApplicationID.ValueStringPointer()
		// An omitted key leaves the current key in place; an empty string removes it.
		if new.DefaultKMSKeyID.IsNull() && !old.DefaultKMSKeyID.IsNull() {
			input.DefaultKmsKeyId = aws.String("")
		}

		if _, err := conn.UpdateApplication(ctx, &input); err != nil {
			smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, old.ApplicationID.ValueString())
			return
		}
	}

	// UpdateApplication returns only the ID, and every computed attribute keeps its prior value, so the plan is the new state.
	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &new))
}

func (r *applicationResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data applicationResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "deleting Security Agent Application", map[string]any{
		names.AttrApplicationID: data.ApplicationID.ValueString(),
	})

	input := securityagent.DeleteApplicationInput{
		ApplicationId: data.ApplicationID.ValueStringPointer(),
	}
	_, err := conn.DeleteApplication(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.ApplicationID.ValueString())
	}
}

func findApplicationByID(ctx context.Context, conn *securityagent.Client, id string) (*securityagent.GetApplicationOutput, error) {
	input := securityagent.GetApplicationInput{
		ApplicationId: aws.String(id),
	}

	output, err := conn.GetApplication(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{LastError: err})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if output == nil || output.ApplicationId == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return output, nil
}

type applicationResourceModel struct {
	framework.WithRegionModel
	ApplicationID    types.String                                           `tfsdk:"application_id"`
	ARN              types.String                                           `tfsdk:"arn"`
	DefaultKMSKeyID  fwtypes.ARN                                            `tfsdk:"default_kms_key_id"`
	Domain           types.String                                           `tfsdk:"domain"`
	IDCConfiguration fwtypes.ListNestedObjectValueOf[idcConfigurationModel] `tfsdk:"idc_configuration"`
	Name             types.String                                           `tfsdk:"name"`
	RoleARN          fwtypes.ARN                                            `tfsdk:"role_arn"`
	Tags             tftags.Map                                             `tfsdk:"tags"`
	TagsAll          tftags.Map                                             `tfsdk:"tags_all"`
}

type idcConfigurationModel struct {
	IDCApplicationARN fwtypes.ARN `tfsdk:"idc_application_arn"`
	IDCInstanceARN    fwtypes.ARN `tfsdk:"idc_instance_arn"`
}

func (r *applicationResource) flatten(ctx context.Context, output *securityagent.GetApplicationOutput, data *applicationResourceModel) diag.Diagnostics {
	diags := fwflex.Flatten(ctx, output, data)
	if diags.HasError() {
		return diags
	}
	// The API returns the name as ApplicationName, and does not return an ARN.
	data.Name = fwflex.StringToFramework(ctx, output.ApplicationName)
	data.DefaultKMSKeyID = fwtypes.ARNNull()
	if v := aws.ToString(output.DefaultKmsKeyId); v != "" {
		data.DefaultKMSKeyID = fwtypes.ARNValue(v)
	}
	// ARN format from the Service Authorization Reference: arn:${Partition}:securityagent:${Region}:${Account}:application/${ApplicationId}.
	data.ARN = types.StringValue(r.Meta().RegionalARN(ctx, names.SecurityAgent, "application/"+data.ApplicationID.ValueString()))

	return diags
}
