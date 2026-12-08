// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver

import (
	"context"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_route53globalresolver_hosted_zone_association", name="Hosted Zone Association")
// @IdentityAttribute("id")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/route53globalresolver;route53globalresolver.GetHostedZoneAssociationOutput")
// @Testing(hasNoPreExistingResource=true)
// @Testing(altRegionTfVars=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(serialize=true)
func newHostedZoneAssociationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &hostedZoneAssociationResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type hostedZoneAssociationResource struct {
	framework.ResourceWithModel[hostedZoneAssociationResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *hostedZoneAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrHostedZoneID: schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 32),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"hosted_zone_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			names.AttrName: schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
					lazystringvalidator.RegexMatches(`^[a-zA-Z0-9_/' -]+$`, "must contain only alphanumeric characters, hyphens, underscores, forward slashes, apostrophes, and spaces"),
					lazystringvalidator.RegexMatches(`[^0-9]`, "must not consist only of digits"),
				},
			},
			names.AttrResourceARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *hostedZoneAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan hostedZoneAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	hostedZoneID := fwflex.StringValueFromFramework(ctx, plan.HostedZoneID)
	var input route53globalresolver.AssociateHostedZoneInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := conn.AssociateHostedZone(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, hostedZoneID)
		return
	}

	id := aws.ToString(out.Id)
	output, err := waitHostedZoneAssociationCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		// Taint the resource.
		resp.State.SetAttribute(ctx, path.Root(names.AttrID), id)
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *hostedZoneAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state hostedZoneAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findHostedZoneAssociationByID(ctx, conn, id)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *hostedZoneAssociationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state hostedZoneAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)

	// The name is the only argument that can be updated.
	if !plan.Name.Equal(state.Name) {
		input := route53globalresolver.UpdateHostedZoneAssociationInput{
			HostedZoneAssociationId: aws.String(id),
			Name:                    fwflex.StringFromFramework(ctx, plan.Name),
		}

		updateTimeout := r.UpdateTimeout(ctx, plan.Timeouts)
		// Modification is rejected with ConflictException while the association is changing state.
		_, err := tfresource.RetryWhenIsA[*route53globalresolver.UpdateHostedZoneAssociationOutput, *awstypes.ConflictException](ctx, updateTimeout, func(ctx context.Context) (*route53globalresolver.UpdateHostedZoneAssociationOutput, error) {
			return conn.UpdateHostedZoneAssociation(ctx, &input)
		})
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		output, err := waitHostedZoneAssociationUpdated(ctx, conn, id, updateTimeout)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, output, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *hostedZoneAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state hostedZoneAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	// The API identifies the association to delete by hosted zone and resource, not by ID.
	input := route53globalresolver.DisassociateHostedZoneInput{
		HostedZoneId: fwflex.StringFromFramework(ctx, state.HostedZoneID),
		ResourceArn:  fwflex.StringFromFramework(ctx, state.ResourceARN),
	}

	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	// Deletion is rejected with ConflictException while the association is changing state.
	_, err := tfresource.RetryWhenIsA[*route53globalresolver.DisassociateHostedZoneOutput, *awstypes.ConflictException](ctx, deleteTimeout, func(ctx context.Context) (*route53globalresolver.DisassociateHostedZoneOutput, error) {
		return conn.DisassociateHostedZone(ctx, &input)
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitHostedZoneAssociationDeleted(ctx, conn, id, deleteTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func findHostedZoneAssociationByID(ctx context.Context, conn *route53globalresolver.Client, id string) (*route53globalresolver.GetHostedZoneAssociationOutput, error) {
	input := route53globalresolver.GetHostedZoneAssociationInput{
		HostedZoneAssociationId: aws.String(id),
	}

	output, err := conn.GetHostedZoneAssociation(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if output == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return output, nil
}

func statusHostedZoneAssociation(conn *route53globalresolver.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findHostedZoneAssociationByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return output, string(output.Status), nil
	}
}

func waitHostedZoneAssociation(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration, pending, target []string) (*route53globalresolver.GetHostedZoneAssociationOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: pending,
		Target:  target,
		Refresh: statusHostedZoneAssociation(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetHostedZoneAssociationOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitHostedZoneAssociationCreated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetHostedZoneAssociationOutput, error) {
	return waitHostedZoneAssociation(ctx, conn, id, timeout, enum.Slice(awstypes.HostedZoneAssociationStatusCreating), enum.Slice(awstypes.HostedZoneAssociationStatusOperational))
}

// HostedZoneAssociationStatus has no UPDATING value. A name change completes at once and the association stays OPERATIONAL.
func waitHostedZoneAssociationUpdated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetHostedZoneAssociationOutput, error) {
	return waitHostedZoneAssociation(ctx, conn, id, timeout, enum.Slice(awstypes.HostedZoneAssociationStatusCreating), enum.Slice(awstypes.HostedZoneAssociationStatusOperational))
}

func waitHostedZoneAssociationDeleted(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetHostedZoneAssociationOutput, error) {
	return waitHostedZoneAssociation(ctx, conn, id, timeout, enum.Slice(awstypes.HostedZoneAssociationStatusDeleting, awstypes.HostedZoneAssociationStatusOperational), []string{})
}

type hostedZoneAssociationResourceModel struct {
	HostedZoneID   types.String   `tfsdk:"hosted_zone_id"`
	HostedZoneName types.String   `tfsdk:"hosted_zone_name"`
	ID             types.String   `tfsdk:"id"`
	Name           types.String   `tfsdk:"name"`
	ResourceARN    fwtypes.ARN    `tfsdk:"resource_arn"`
	Timeouts       timeouts.Value `tfsdk:"timeouts"`
}
