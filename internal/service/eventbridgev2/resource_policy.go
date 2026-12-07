// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventbridgev2

import (
	"context"
	"fmt"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridgev2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/eventbridgev2/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	// The resource policy API can take up to a minute to return a new event bus or policy.
	resourcePolicyPropagationTimeout = 1 * time.Minute

	// The revision ID that only matches when the event bus has no policy.
	revisionIDNoPolicy = "NO_POLICY"
)

// @FrameworkResource("aws_eventbridgev2_resource_policy", name="Resource Policy")
// @ArnIdentity("resource_arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/eventbridgev2;eventbridgev2.GetResourcePolicyOutput")
// @Testing(preCheck="testAccEventBusPreCheck")
// @Testing(hasNoPreExistingResource=true)
// @Testing(importIgnore="policy")
func newResourcePolicyResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &resourcePolicyResource{}, nil
}

type resourcePolicyResource struct {
	framework.ResourceWithModel[resourcePolicyResourceModel]
	framework.WithImportByIdentity
}

func (r *resourcePolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrPolicy: schema.StringAttribute{
				CustomType: fwtypes.IAMPolicyType,
				Required:   true,
			},
			names.AttrResourceARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"revision_id": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (r *resourcePolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var plan resourcePolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, plan.ResourceARN)
	input := eventbridgev2.PutResourcePolicyInput{
		// Fail instead of overwriting a policy that is already attached to the event bus.
		ExpectedRevisionId: aws.String(revisionIDNoPolicy),
		PolicyDocument:     fwflex.StringFromFramework(ctx, plan.Policy),
		ResourceArn:        aws.String(arn),
	}

	_, err := tfresource.RetryWhenIsA[*eventbridgev2.PutResourcePolicyOutput, *awstypes.ResourceNotFoundException](ctx, resourcePolicyPropagationTimeout, func(ctx context.Context) (*eventbridgev2.PutResourcePolicyOutput, error) {
		return conn.PutResourcePolicy(ctx, &input)
	})
	if err != nil && !errs.IsA[*awstypes.ConflictException](err) {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	// A new policy can take time to be returned. Reading it back also resolves a conflict, which a retry of this
	// request's own earlier attempt can cause, from a conflict with a policy that was already attached.
	out, findErr := tfresource.RetryWhenNotFound(ctx, resourcePolicyPropagationTimeout, func(ctx context.Context) (*eventbridgev2.GetResourcePolicyOutput, error) {
		return findResourcePolicyByARN(ctx, conn, arn)
	})
	if err != nil && (findErr != nil || !verify.PolicyStringsEquivalent(aws.ToString(out.PolicyDocument), aws.ToString(input.PolicyDocument))) {
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("event bus already has a resource policy, import it to manage it with Terraform: %w", err), smerr.ID, arn)
		return
	}
	if findErr != nil {
		smerr.AddError(ctx, &resp.Diagnostics, findErr, smerr.ID, arn)
		return
	}

	plan.RevisionID = fwflex.StringToFramework(ctx, out.RevisionId)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *resourcePolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var state resourcePolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, state.ResourceARN)
	out, err := findResourcePolicyByARN(ctx, conn, arn)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	r.flatten(out, &state)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *resourcePolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var plan, state resourcePolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, plan.ResourceARN)
	input := eventbridgev2.PutResourcePolicyInput{
		// Fail instead of overwriting a policy that was changed outside Terraform since it was last read.
		ExpectedRevisionId: fwflex.StringFromFramework(ctx, state.RevisionID),
		PolicyDocument:     fwflex.StringFromFramework(ctx, plan.Policy),
		ResourceArn:        aws.String(arn),
	}

	out, err := tfresource.RetryWhenIsA[*eventbridgev2.PutResourcePolicyOutput, *awstypes.ResourceNotFoundException](ctx, resourcePolicyPropagationTimeout, func(ctx context.Context) (*eventbridgev2.PutResourcePolicyOutput, error) {
		return conn.PutResourcePolicy(ctx, &input)
	})
	if errs.IsA[*awstypes.ConflictException](err) {
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("resource policy was changed outside Terraform, refresh and apply again: %w", err), smerr.ID, arn)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}

	plan.RevisionID = fwflex.StringToFramework(ctx, out.RevisionId)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *resourcePolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().EventBridgeV2Client(ctx)

	var state resourcePolicyResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	arn := fwflex.StringValueFromFramework(ctx, state.ResourceARN)
	input := eventbridgev2.DeleteResourcePolicyInput{
		ResourceArn: aws.String(arn),
	}

	_, err := conn.DeleteResourcePolicy(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, arn)
		return
	}
}

func (r *resourcePolicyResource) flatten(out *eventbridgev2.GetResourcePolicyOutput, data *resourcePolicyResourceModel) {
	data.Policy = fwtypes.IAMPolicyValue(aws.ToString(out.PolicyDocument))
	data.ResourceARN = fwtypes.ARNValue(aws.ToString(out.ResourceArn))
	data.RevisionID = types.StringPointerValue(out.RevisionId)
}

// findResourcePolicyByARN returns the customer-managed ("default") policy attached to the specified event bus.
// The "AWS_RAM" policy is managed exclusively by AWS Resource Access Manager.
func findResourcePolicyByARN(ctx context.Context, conn *eventbridgev2.Client, arn string) (*eventbridgev2.GetResourcePolicyOutput, error) {
	input := eventbridgev2.GetResourcePolicyInput{
		ResourceArn: aws.String(arn),
	}

	out, err := conn.GetResourcePolicy(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.PolicyDocument == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out, nil
}

type resourcePolicyResourceModel struct {
	framework.WithRegionModel
	Policy      fwtypes.IAMPolicy `tfsdk:"policy"`
	ResourceARN fwtypes.ARN       `tfsdk:"resource_arn"`
	RevisionID  types.String      `tfsdk:"revision_id"`
}
