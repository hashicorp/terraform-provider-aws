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
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_route53globalresolver_access_token", name="Access Token")
// @IdentityAttribute("id")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/route53globalresolver;route53globalresolver.GetAccessTokenOutput")
// @Testing(hasNoPreExistingResource=true)
// @Testing(altRegionTfVars=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(serialize=true)
// @Testing(skipEmptyTags=true)
func newAccessTokenResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &accessTokenResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

// The API reports UPDATING while a name change is applied, but the SDK's TokenStatus enum does not include it.
const tokenStatusUpdating = "UPDATING"

type accessTokenResource struct {
	framework.ResourceWithModel[accessTokenResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *accessTokenResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"dns_view_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"expires_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"global_resolver_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrID: framework.IDAttribute(),
			names.AttrName: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 32),
					lazystringvalidator.RegexMatches(`^[a-zA-Z0-9_/' -]+$`, "must contain only alphanumeric characters, hyphens, underscores, forward slashes, apostrophes, and spaces"),
					lazystringvalidator.RegexMatches(`[^0-9]`, "must not consist only of digits"),
				},
				PlanModifiers: []planmodifier.String{
					// The API cannot clear a name.
					stringplanmodifier.RequiresReplaceIf(func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !req.StateValue.IsNull() && req.PlanValue.IsNull()
					}, "Removing the name requires replacement.", "Removing the name requires replacement."),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			names.AttrValue: schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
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

func (r *accessTokenResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config accessTokenResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	if config.ExpiresAt.IsNull() || config.ExpiresAt.IsUnknown() {
		return
	}

	expiresAt, diags := config.ExpiresAt.ValueRFC3339Time()
	if diags.HasError() {
		// The custom type reports malformed timestamps.
		return
	}

	// Expiry is limited to one year from creation. A time in the past is rejected by the API.
	if expiresAt.After(time.Now().AddDate(1, 0, 0)) {
		resp.Diagnostics.AddAttributeError(
			path.Root("expires_at"),
			"Invalid Attribute Value",
			"expires_at must be no more than 1 year in the future",
		)
	}
}

func (r *accessTokenResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessTokenResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	dnsViewID := fwflex.StringValueFromFramework(ctx, plan.DNSViewID)
	var input route53globalresolver.CreateAccessTokenInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreateAccessToken(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, dnsViewID)
		return
	}

	id := aws.ToString(out.Id)
	output, err := waitAccessTokenCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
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

func (r *accessTokenResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessTokenResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findAccessTokenByID(ctx, conn, id)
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

func (r *accessTokenResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state accessTokenResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)

	// The name is the only argument that can be updated.
	if !plan.Name.Equal(state.Name) {
		input := route53globalresolver.UpdateAccessTokenInput{
			AccessTokenId: aws.String(id),
			Name:          fwflex.StringFromFramework(ctx, plan.Name),
		}

		updateTimeout := r.UpdateTimeout(ctx, plan.Timeouts)
		// Modification is rejected with ConflictException while the token is changing state.
		_, err := tfresource.RetryWhenIsA[*route53globalresolver.UpdateAccessTokenOutput, *awstypes.ConflictException](ctx, updateTimeout, func(ctx context.Context) (*route53globalresolver.UpdateAccessTokenOutput, error) {
			return conn.UpdateAccessToken(ctx, &input)
		})
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		output, err := waitAccessTokenUpdated(ctx, conn, id, updateTimeout)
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

func (r *accessTokenResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessTokenResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().Route53GlobalResolverClient(ctx)

	id := fwflex.StringValueFromFramework(ctx, state.ID)
	input := route53globalresolver.DeleteAccessTokenInput{
		AccessTokenId: aws.String(id),
	}

	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	// Deletion is rejected with ConflictException while the token is changing state.
	_, err := tfresource.RetryWhenIsA[*route53globalresolver.DeleteAccessTokenOutput, *awstypes.ConflictException](ctx, deleteTimeout, func(ctx context.Context) (*route53globalresolver.DeleteAccessTokenOutput, error) {
		return conn.DeleteAccessToken(ctx, &input)
	})
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitAccessTokenDeleted(ctx, conn, id, deleteTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func findAccessTokenByID(ctx context.Context, conn *route53globalresolver.Client, id string) (*route53globalresolver.GetAccessTokenOutput, error) {
	input := route53globalresolver.GetAccessTokenInput{
		AccessTokenId: aws.String(id),
	}

	output, err := conn.GetAccessToken(ctx, &input)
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

func statusAccessToken(conn *route53globalresolver.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findAccessTokenByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return output, string(output.Status), nil
	}
}

func waitAccessToken(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration, pending, target []string) (*route53globalresolver.GetAccessTokenOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: pending,
		Target:  target,
		Refresh: statusAccessToken(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*route53globalresolver.GetAccessTokenOutput); ok {
		return output, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitAccessTokenCreated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetAccessTokenOutput, error) {
	return waitAccessToken(ctx, conn, id, timeout, enum.Slice(awstypes.TokenStatusCreating), enum.Slice(awstypes.TokenStatusOperational))
}

func waitAccessTokenUpdated(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetAccessTokenOutput, error) {
	return waitAccessToken(ctx, conn, id, timeout, []string{tokenStatusUpdating}, enum.Slice(awstypes.TokenStatusOperational))
}

func waitAccessTokenDeleted(ctx context.Context, conn *route53globalresolver.Client, id string, timeout time.Duration) (*route53globalresolver.GetAccessTokenOutput, error) {
	return waitAccessToken(ctx, conn, id, timeout, enum.Slice(awstypes.TokenStatusDeleting, awstypes.TokenStatusOperational), []string{})
}

type accessTokenResourceModel struct {
	ARN              types.String      `tfsdk:"arn"`
	CreatedAt        timetypes.RFC3339 `tfsdk:"created_at"`
	DNSViewID        types.String      `tfsdk:"dns_view_id"`
	ExpiresAt        timetypes.RFC3339 `tfsdk:"expires_at"`
	GlobalResolverID types.String      `tfsdk:"global_resolver_id"`
	ID               types.String      `tfsdk:"id"`
	Name             types.String      `tfsdk:"name"`
	Tags             tftags.Map        `tfsdk:"tags"`
	TagsAll          tftags.Map        `tfsdk:"tags_all"`
	Timeouts         timeouts.Value    `tfsdk:"timeouts"`
	Value            types.String      `tfsdk:"value"`
}
