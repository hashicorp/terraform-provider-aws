// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_ec2_secondary_network_acl_entry", name="Secondary Network ACL Entry")
func newSecondaryNetworkAclEntryResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &secondaryNetworkAclEntryResource{}, nil
}

type secondaryNetworkAclEntryResource struct {
	framework.ResourceWithModel[secondaryNetworkAclEntryResourceModel]
	framework.WithNoUpdate
}

func (r *secondaryNetworkAclEntryResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrAction: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.SecondaryNetworkAclEntryAction](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"direction": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.SecondaryNetworkAclEntryDirection](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ipv4_cidr_block": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ipv6_cidr_block": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrProtocol: schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"rule_number": schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"secondary_network_acl_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"icmp_type_code": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[secondaryNetworkAclEntryIcmpTypeCodeModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"code": schema.Int64Attribute{
							Required: true,
						},
						names.AttrType: schema.Int64Attribute{
							Required: true,
						},
					},
				},
			},
			"port_range": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[secondaryNetworkAclEntryPortRangeModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.RequiresReplace(),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"from": schema.Int64Attribute{
							Required: true,
						},
						"to": schema.Int64Attribute{
							Required: true,
						},
					},
				},
			},
		},
	}
}

func (r *secondaryNetworkAclEntryResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data secondaryNetworkAclEntryResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)

	var entry awstypes.SecondaryNetworkAclEntryRequest
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &entry)...)
	if response.Diagnostics.HasError() {
		return
	}

	aclID := fwflex.StringValueFromFramework(ctx, data.SecondaryNetworkACLID)
	input := ec2.CreateSecondaryNetworkAclEntriesInput{
		Entries:               []awstypes.SecondaryNetworkAclEntryRequest{entry},
		SecondaryNetworkAclId: aws.String(aclID),
	}

	_, err := conn.CreateSecondaryNetworkAclEntries(ctx, &input)
	// The request is not idempotent. If a retried request finds the entry created by the first attempt,
	// accept it when it is exactly the entry that was asked for.
	if tfawserr.ErrCodeEquals(err, errCodeSecondaryNetworkAclEntryAlreadyExists) {
		existing, findErr := findSecondaryNetworkAclEntryByThreePartKey(ctx, conn, aclID, entry.Direction, aws.ToInt32(entry.RuleNumber))
		if findErr == nil && secondaryNetworkAclEntryMatchesRequest(existing, entry) {
			err = nil
		}
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("creating EC2 Secondary Network ACL (%s) Entry", aclID), err.Error())
		return
	}

	direction, ruleNumber := data.Direction.ValueEnum(), int32(data.RuleNumber.ValueInt64())
	if _, err := tfresource.RetryWhenNotFound(ctx, ec2PropagationTimeout, func(ctx context.Context) (*awstypes.SecondaryNetworkAclEntry, error) {
		return findSecondaryNetworkAclEntryByThreePartKey(ctx, conn, aclID, direction, ruleNumber)
	}); err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("waiting for EC2 Secondary Network ACL (%s) Entry create", aclID), err.Error())
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, data)...)
}

func (r *secondaryNetworkAclEntryResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data secondaryNetworkAclEntryResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	aclID := fwflex.StringValueFromFramework(ctx, data.SecondaryNetworkACLID)

	output, err := findSecondaryNetworkAclEntryByThreePartKey(ctx, conn, aclID, data.Direction.ValueEnum(), int32(data.RuleNumber.ValueInt64()))
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading EC2 Secondary Network ACL (%s) Entry", aclID), err.Error())
		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &data)...)
}

func (r *secondaryNetworkAclEntryResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data secondaryNetworkAclEntryResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().EC2Client(ctx)
	aclID := fwflex.StringValueFromFramework(ctx, data.SecondaryNetworkACLID)

	input := ec2.DeleteSecondaryNetworkAclEntriesInput{
		Entries: []awstypes.SecondaryNetworkAclEntryKeyRequest{{
			Direction:  data.Direction.ValueEnum(),
			RuleNumber: aws.Int32(int32(data.RuleNumber.ValueInt64())),
		}},
		SecondaryNetworkAclId: aws.String(aclID),
	}

	_, err := conn.DeleteSecondaryNetworkAclEntries(ctx, &input)
	if tfawserr.ErrCodeEquals(err, errCodeInvalidSecondaryNetworkAclIdNotFound, errCodeInvalidNetworkACLEntryNotFound) || tfawserr.ErrMessageContains(err, errCodeInvalidParameterValue, "No entry with rule number") {
		return
	}
	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("deleting EC2 Secondary Network ACL (%s) Entry", aclID), err.Error())
		return
	}
}

func (r *secondaryNetworkAclEntryResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	const secondaryNetworkAclEntryIDParts = 3
	parts, err := intflex.ExpandResourceId(request.ID, secondaryNetworkAclEntryIDParts, false)
	if err != nil {
		response.Diagnostics.Append(fwdiag.NewParsingResourceIDErrorDiagnostic(err))
		return
	}

	ruleNumber, err := strconv.ParseInt(parts[2], 10, 32)
	if err != nil {
		response.Diagnostics.Append(fwdiag.NewParsingResourceIDErrorDiagnostic(err))
		return
	}

	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("secondary_network_acl_id"), parts[0])...)
	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("direction"), parts[1])...)
	response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root("rule_number"), ruleNumber)...)
}

type secondaryNetworkAclEntryResourceModel struct {
	framework.WithRegionModel
	Action                fwtypes.StringEnum[awstypes.SecondaryNetworkAclEntryAction]                `tfsdk:"action"`
	Direction             fwtypes.StringEnum[awstypes.SecondaryNetworkAclEntryDirection]             `tfsdk:"direction"`
	ICMPTypeCode          fwtypes.ListNestedObjectValueOf[secondaryNetworkAclEntryIcmpTypeCodeModel] `tfsdk:"icmp_type_code"`
	IPv4CIDRBlock         types.String                                                               `tfsdk:"ipv4_cidr_block"`
	IPv6CIDRBlock         types.String                                                               `tfsdk:"ipv6_cidr_block"`
	PortRange             fwtypes.ListNestedObjectValueOf[secondaryNetworkAclEntryPortRangeModel]    `tfsdk:"port_range"`
	Protocol              types.Int64                                                                `tfsdk:"protocol"`
	RuleNumber            types.Int64                                                                `tfsdk:"rule_number"`
	SecondaryNetworkACLID types.String                                                               `tfsdk:"secondary_network_acl_id"`
}

type secondaryNetworkAclEntryIcmpTypeCodeModel struct {
	Code types.Int64 `tfsdk:"code"`
	Type types.Int64 `tfsdk:"type"`
}

type secondaryNetworkAclEntryPortRangeModel struct {
	From types.Int64 `tfsdk:"from"`
	To   types.Int64 `tfsdk:"to"`
}

func secondaryNetworkAclEntryMatchesRequest(v *awstypes.SecondaryNetworkAclEntry, request awstypes.SecondaryNetworkAclEntryRequest) bool {
	if v.Action != request.Action || aws.ToInt32(v.Protocol) != aws.ToInt32(request.Protocol) ||
		aws.ToString(v.Ipv4CidrBlock) != aws.ToString(request.Ipv4CidrBlock) || aws.ToString(v.Ipv6CidrBlock) != aws.ToString(request.Ipv6CidrBlock) {
		return false
	}
	if (v.IcmpTypeCode == nil) != (request.IcmpTypeCode == nil) {
		return false
	}
	if v.IcmpTypeCode != nil && (aws.ToInt32(v.IcmpTypeCode.Type) != aws.ToInt32(request.IcmpTypeCode.Type) || aws.ToInt32(v.IcmpTypeCode.Code) != aws.ToInt32(request.IcmpTypeCode.Code)) {
		return false
	}
	if (v.PortRange == nil) != (request.PortRange == nil) {
		return false
	}
	return v.PortRange == nil || (aws.ToInt32(v.PortRange.From) == aws.ToInt32(request.PortRange.From) && aws.ToInt32(v.PortRange.To) == aws.ToInt32(request.PortRange.To))
}
