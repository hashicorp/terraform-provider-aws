// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"context"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_networkmanager_context_store", name="Context Store")
// @IdentityAttribute("id")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/networkmanager/types;awstypes;awstypes.ContextStore")
// @Testing(hasNoPreExistingResource=true)
// @Testing(serialize=true)
// @Testing(skipEmptyTags=true, skipNullTags=true)
func newContextStoreResource(context.Context) (resource.ResourceWithConfigure, error) {
	r := &contextStoreResource{}

	r.SetDefaultCreateTimeout(5 * time.Minute)
	r.SetDefaultUpdateTimeout(5 * time.Minute)
	r.SetDefaultDeleteTimeout(5 * time.Minute)

	return r, nil
}

type contextStoreResource struct {
	framework.ResourceWithModel[contextStoreResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *contextStoreResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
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
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 256),
				},
			},
			"global_network_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrID:      framework.IDAttribute(),
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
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

func (r *contextStoreResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan contextStoreResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().NetworkManagerClient(ctx)

	var input networkmanager.CreateContextStoreInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.Tags = getTagsIn(ctx)

	out, err := conn.CreateContextStore(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.GlobalNetworkID.ValueString())
		return
	}

	if out == nil || out.ContextStore == nil {
		smerr.AddError(ctx, &resp.Diagnostics, tfresource.NewEmptyResultError(), smerr.ID, plan.GlobalNetworkID.ValueString())
		return
	}

	id := aws.ToString(out.ContextStore.ContextStoreId)
	contextStore, err := waitContextStoreCreated(ctx, conn, id, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.SetAttribute(ctx, path.Root(names.AttrID), id))
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, contextStore, &plan, fwflex.WithFieldNamePrefix("ContextStore")))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *contextStoreResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state contextStoreResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().NetworkManagerClient(ctx)

	id := state.ID.ValueString()
	out, err := findContextStoreByID(ctx, conn, id)
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	setTagsOut(ctx, out.Tags)

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *contextStoreResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state contextStoreResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().NetworkManagerClient(ctx)

	id := state.ID.ValueString()
	if !plan.Description.Equal(state.Description) {
		// An empty string clears the description; a nil Description leaves it unchanged.
		input := networkmanager.UpdateContextStoreInput{
			ContextStoreId: aws.String(id),
			Description:    aws.String(fwflex.StringValueFromFramework(ctx, plan.Description)),
		}

		_, err := conn.UpdateContextStore(ctx, &input)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}

		if _, err := waitContextStoreUpdated(ctx, conn, id, r.UpdateTimeout(ctx, plan.Timeouts)); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *contextStoreResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state contextStoreResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().NetworkManagerClient(ctx)

	id := state.ID.ValueString()
	input := networkmanager.DeleteContextStoreInput{
		ContextStoreId: aws.String(id),
	}
	_, err := conn.DeleteContextStore(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	// Deleting a store that is already DELETED returns a ValidationException, not ResourceNotFoundException.
	if errs.IsAErrorMessageContains[*awstypes.ValidationException](err, "invalid state") {
		_, findErr := findContextStoreByID(ctx, conn, id)
		if retry.NotFound(findErr) {
			return
		}
		if findErr != nil {
			smerr.AddError(ctx, &resp.Diagnostics, findErr, smerr.ID, id)
			return
		}
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitContextStoreDeleted(ctx, conn, id, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func (r *contextStoreResource) flatten(ctx context.Context, contextStore *awstypes.ContextStore, data *contextStoreResourceModel) diag.Diagnostics {
	return fwflex.Flatten(ctx, contextStore, data, fwflex.WithFieldNamePrefix("ContextStore"))
}

// findContextStoreByID treats a store in the DELETED state as not found:
// GetContextStore keeps returning deleted stores for several minutes.
func findContextStoreByID(ctx context.Context, conn *networkmanager.Client, id string) (*awstypes.ContextStore, error) {
	input := networkmanager.GetContextStoreInput{
		ContextStoreId: aws.String(id),
	}

	out, err := conn.GetContextStore(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.ContextStore == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	if state := out.ContextStore.State; state == awstypes.ContextStoreStateDeleted {
		return nil, smarterr.NewError(&retry.NotFoundError{
			Message: string(state),
		})
	}

	return out.ContextStore, nil
}

func statusContextStore(conn *networkmanager.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findContextStoreByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", err
		}

		return out, string(out.State), nil
	}
}

func waitContextStoreCreated(ctx context.Context, conn *networkmanager.Client, id string, timeout time.Duration) (*awstypes.ContextStore, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ContextStoreStatePending),
		Target:  enum.Slice(awstypes.ContextStoreStateAvailable),
		Refresh: statusContextStore(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*awstypes.ContextStore); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitContextStoreUpdated(ctx context.Context, conn *networkmanager.Client, id string, timeout time.Duration) (*awstypes.ContextStore, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ContextStoreStateUpdating),
		Target:  enum.Slice(awstypes.ContextStoreStateAvailable),
		Refresh: statusContextStore(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*awstypes.ContextStore); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitContextStoreDeleted(ctx context.Context, conn *networkmanager.Client, id string, timeout time.Duration) (*awstypes.ContextStore, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ContextStoreStateAvailable, awstypes.ContextStoreStateDeleting),
		Target:  []string{},
		Refresh: statusContextStore(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*awstypes.ContextStore); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

type contextStoreResourceModel struct {
	ARN             types.String      `tfsdk:"arn"`
	CreatedAt       timetypes.RFC3339 `tfsdk:"created_at"`
	Description     types.String      `tfsdk:"description" autoflex:",omitempty"`
	GlobalNetworkID types.String      `tfsdk:"global_network_id"`
	ID              types.String      `tfsdk:"id"`
	Tags            tftags.Map        `tfsdk:"tags"`
	TagsAll         tftags.Map        `tfsdk:"tags_all"`
	Timeouts        timeouts.Value    `tfsdk:"timeouts"`
}
