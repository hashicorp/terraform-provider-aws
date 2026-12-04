// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

import (
	"context"
	"errors"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securityagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/securityagent/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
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
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_securityagent_target_domain", name="Target Domain")
// @IdentityAttribute("target_domain_id")
// @Tags(identifierAttribute="arn")
// @Testing(hasNoPreExistingResource=true)
// @Testing(importStateIdAttribute="target_domain_id")
// @Testing(generator="github.com/hashicorp/terraform-provider-aws/internal/acctest;acctest.RandomDomainName(t)")
func newTargetDomainResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &targetDomainResource{}, nil
}

type targetDomainResource struct {
	framework.ResourceWithModel[targetDomainResourceModel]
	framework.WithImportByIdentity
}

func (r *targetDomainResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrDomainName: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			"target_domain_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"verification_details": schema.ListNestedAttribute{
				CustomType: fwtypes.NewListNestedObjectTypeOf[verificationDetailsModel](ctx),
				Computed:   true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"dns_txt": schema.ListNestedAttribute{
							CustomType: fwtypes.NewListNestedObjectTypeOf[dnsTXTVerificationModel](ctx),
							Computed:   true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"dns_record_name": schema.StringAttribute{Computed: true},
									"dns_record_type": schema.StringAttribute{Computed: true},
									"token":           schema.StringAttribute{Computed: true},
								},
							},
						},
						"http_route": schema.ListNestedAttribute{
							CustomType: fwtypes.NewListNestedObjectTypeOf[httpRouteVerificationModel](ctx),
							Computed:   true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"route_path": schema.StringAttribute{Computed: true},
									"token":      schema.StringAttribute{Computed: true},
								},
							},
						},
					},
				},
			},
			"verification_method": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DomainVerificationMethod](),
				Required:   true,
			},
			"verification_status": schema.StringAttribute{
				Computed: true,
			},
			"verification_status_reason": schema.StringAttribute{
				Computed: true,
			},
			"verified_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
		},
	}
}

func (r *targetDomainResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data targetDomainResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	var input securityagent.CreateTargetDomainInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, data, &input))
	if response.Diagnostics.HasError() {
		return
	}
	input.TargetDomainName = data.DomainName.ValueStringPointer()
	input.Tags = getTagsIn(ctx)

	output, err := conn.CreateTargetDomain(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.DomainName.ValueString())
		return
	}
	if output == nil || output.TargetDomainId == nil {
		smerr.AddError(ctx, &response.Diagnostics, errors.New("empty output"))
		return
	}

	id := aws.ToString(output.TargetDomainId)
	data.TargetDomainID = types.StringValue(id)

	// The domain is created in a PENDING state; ownership verification is a separate, user-driven step.
	got, err := findTargetDomainByID(ctx, conn, id)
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

func (r *targetDomainResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data targetDomainResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	output, err := findTargetDomainByID(ctx, conn, data.TargetDomainID.ValueString())
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &response.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.TargetDomainID.ValueString())
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, output, &data))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data))
}

func (r *targetDomainResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var old, new targetDomainResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &old))
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &new))
	if response.Diagnostics.HasError() {
		return
	}

	if !new.VerificationMethod.Equal(old.VerificationMethod) {
		input := securityagent.UpdateTargetDomainInput{
			TargetDomainId:     old.TargetDomainID.ValueStringPointer(),
			VerificationMethod: new.VerificationMethod.ValueEnum(),
		}

		if _, err := conn.UpdateTargetDomain(ctx, &input); err != nil {
			smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, old.TargetDomainID.ValueString())
			return
		}
	}

	got, err := findTargetDomainByID(ctx, conn, old.TargetDomainID.ValueString())
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, old.TargetDomainID.ValueString())
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, r.flatten(ctx, got, &new))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &new))
}

func (r *targetDomainResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	conn := r.Meta().SecurityAgentClient(ctx)

	var data targetDomainResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "deleting Security Agent Target Domain", map[string]any{
		"target_domain_id": data.TargetDomainID.ValueString(),
	})

	input := securityagent.DeleteTargetDomainInput{
		TargetDomainId: data.TargetDomainID.ValueStringPointer(),
	}
	_, err := conn.DeleteTargetDomain(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, data.TargetDomainID.ValueString())
	}
}

func findTargetDomainByID(ctx context.Context, conn *securityagent.Client, id string) (*awstypes.TargetDomain, error) {
	input := securityagent.BatchGetTargetDomainsInput{
		TargetDomainIds: []string{id},
	}

	output, err := conn.BatchGetTargetDomains(ctx, &input)
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if output == nil {
		return nil, smarterr.NewError(errors.New("empty output"))
	}

	// Missing identifiers are reported in NotFound rather than as an error.
	for _, v := range output.TargetDomains {
		if aws.ToString(v.TargetDomainId) == id {
			return &v, nil
		}
	}

	return nil, smarterr.NewError(&retry.NotFoundError{Message: "target domain " + id + " not found"})
}

type targetDomainResourceModel struct {
	framework.WithRegionModel
	ARN                      types.String                                              `tfsdk:"arn"`
	CreatedAt                timetypes.RFC3339                                         `tfsdk:"created_at"`
	DomainName               types.String                                              `tfsdk:"domain_name"`
	Tags                     tftags.Map                                                `tfsdk:"tags"`
	TagsAll                  tftags.Map                                                `tfsdk:"tags_all"`
	TargetDomainID           types.String                                              `tfsdk:"target_domain_id"`
	VerificationDetails      fwtypes.ListNestedObjectValueOf[verificationDetailsModel] `tfsdk:"verification_details"`
	VerificationMethod       fwtypes.StringEnum[awstypes.DomainVerificationMethod]     `tfsdk:"verification_method"`
	VerificationStatus       types.String                                              `tfsdk:"verification_status"`
	VerificationStatusReason types.String                                              `tfsdk:"verification_status_reason"`
	VerifiedAt               timetypes.RFC3339                                         `tfsdk:"verified_at"`
}

type verificationDetailsModel struct {
	DNSTXT    fwtypes.ListNestedObjectValueOf[dnsTXTVerificationModel]    `tfsdk:"dns_txt"`
	HTTPRoute fwtypes.ListNestedObjectValueOf[httpRouteVerificationModel] `tfsdk:"http_route"`
}

type dnsTXTVerificationModel struct {
	DNSRecordName types.String `tfsdk:"dns_record_name"`
	DNSRecordType types.String `tfsdk:"dns_record_type"`
	Token         types.String `tfsdk:"token"`
}

type httpRouteVerificationModel struct {
	RoutePath types.String `tfsdk:"route_path"`
	Token     types.String `tfsdk:"token"`
}

func (r *targetDomainResource) flatten(ctx context.Context, output *awstypes.TargetDomain, data *targetDomainResourceModel) diag.Diagnostics {
	diags := fwflex.Flatten(ctx, output, data)
	if diags.HasError() {
		return diags
	}
	// The API does not return an ARN, and returns the verification method only within the verification details.
	data.ARN = types.StringValue(r.Meta().RegionalARN(ctx, "securityagent", "target-domain/"+data.TargetDomainID.ValueString()))
	if output.VerificationDetails != nil {
		data.VerificationMethod = fwtypes.StringEnumValue(output.VerificationDetails.Method)
	}

	return diags
}
