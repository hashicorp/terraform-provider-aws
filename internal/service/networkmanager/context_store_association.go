// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"context"
	"errors"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_networkmanager_context_store_association", name="Context Store Association")
// @IdentityAttribute("context_store_id")
// @IdentityAttribute("transit_gateway_arn")
// @ImportIDHandler("contextStoreAssociationImportID")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/networkmanager/types;awstypes;awstypes.ContextStoreAssociation")
// @Testing(hasNoPreExistingResource=true)
// @Testing(serialize=true)
// @Testing(importStateIdFunc=testAccContextStoreAssociationImportStateIdFunc)
// @Testing(importStateIdAttribute="transit_gateway_arn")
func newContextStoreAssociationResource(context.Context) (resource.ResourceWithConfigure, error) {
	r := &contextStoreAssociationResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type contextStoreAssociationResource struct {
	framework.ResourceWithModel[contextStoreAssociationResourceModel]
	framework.WithTimeouts
	framework.WithNoUpdate
	framework.WithImportByIdentity
}

func (r *contextStoreAssociationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"context_store_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"transit_gateway_arn": schema.StringAttribute{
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
				Delete: true,
			}),
		},
	}
}

func (r *contextStoreAssociationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan contextStoreAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().NetworkManagerClient(ctx)

	var input networkmanager.AssociateContextStoreInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	contextStoreID, transitGatewayARN := plan.ContextStoreID.ValueString(), plan.TransitGatewayARN.ValueString()
	id, _ := intflex.FlattenResourceId([]string{contextStoreID, transitGatewayARN}, contextStoreAssociationIDParts, true)

	_, err := conn.AssociateContextStore(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	// On FAILED the resource is tainted; the next apply's Delete disassociates, which is the only way to clear FAILED.
	out, err := waitContextStoreAssociationCreated(ctx, conn, contextStoreID, transitGatewayARN, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.SetAttribute(ctx, path.Root("context_store_id"), contextStoreID))
		smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.SetAttribute(ctx, path.Root("transit_gateway_arn"), transitGatewayARN))
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *contextStoreAssociationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state contextStoreAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().NetworkManagerClient(ctx)

	contextStoreID, transitGatewayARN := state.ContextStoreID.ValueString(), state.TransitGatewayARN.ValueString()
	id, _ := intflex.FlattenResourceId([]string{contextStoreID, transitGatewayARN}, contextStoreAssociationIDParts, true)
	out, err := findContextStoreAssociationByTwoPartKey(ctx, conn, contextStoreID, transitGatewayARN)
	if err == nil && out.State == awstypes.ContextStoreAssociationStateDisassociating {
		err = smarterr.NewError(&retry.NotFoundError{
			Message: string(out.State),
		})
	}
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *contextStoreAssociationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state contextStoreAssociationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().NetworkManagerClient(ctx)

	contextStoreID, transitGatewayARN := state.ContextStoreID.ValueString(), state.TransitGatewayARN.ValueString()
	id, _ := intflex.FlattenResourceId([]string{contextStoreID, transitGatewayARN}, contextStoreAssociationIDParts, true)
	input := networkmanager.DisassociateContextStoreInput{
		ContextStoreId:    aws.String(contextStoreID),
		TransitGatewayArn: aws.String(transitGatewayARN),
	}
	_, err := conn.DisassociateContextStore(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	if _, err := waitContextStoreAssociationDeleted(ctx, conn, contextStoreID, transitGatewayARN, r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

var (
	_ inttypes.ImportIDParser = contextStoreAssociationImportID{}
)

type contextStoreAssociationImportID struct{}

const (
	contextStoreAssociationIDParts = 2
)

func (contextStoreAssociationImportID) Parse(id string) (string, map[string]any, error) {
	parts, err := intflex.ExpandResourceId(id, contextStoreAssociationIDParts, true)
	if err != nil {
		return "", nil, err
	}

	result := map[string]any{
		"context_store_id":    parts[0],
		"transit_gateway_arn": parts[1],
	}

	return id, result, nil
}

func findContextStoreAssociationByTwoPartKey(ctx context.Context, conn *networkmanager.Client, contextStoreID, transitGatewayARN string) (*awstypes.ContextStoreAssociation, error) {
	input := networkmanager.GetContextStoreAssociationInput{
		ContextStoreId:    aws.String(contextStoreID),
		TransitGatewayArn: aws.String(transitGatewayARN),
	}

	out, err := conn.GetContextStoreAssociation(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, smarterr.NewError(&retry.NotFoundError{
			LastError: err,
		})
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.ContextStoreAssociation == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out.ContextStoreAssociation, nil
}

func statusContextStoreAssociation(conn *networkmanager.Client, contextStoreID, transitGatewayARN string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findContextStoreAssociationByTwoPartKey(ctx, conn, contextStoreID, transitGatewayARN)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", err
		}

		return out, string(out.State), nil
	}
}

func waitContextStoreAssociationCreated(ctx context.Context, conn *networkmanager.Client, contextStoreID, transitGatewayARN string, timeout time.Duration) (*awstypes.ContextStoreAssociation, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ContextStoreAssociationStateAssociating),
		Target:  enum.Slice(awstypes.ContextStoreAssociationStateAssociated),
		Refresh: statusContextStoreAssociation(conn, contextStoreID, transitGatewayARN),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*awstypes.ContextStoreAssociation); ok {
		if out.State == awstypes.ContextStoreAssociationStateFailed {
			retry.SetLastError(err, errors.New("association FAILED; disassociate the transit gateway to clear it"))
		}

		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

// There is no DISASSOCIATED state: GetContextStoreAssociation returns ResourceNotFoundException once the association is gone.
// ASSOCIATING and FAILED are pending too, so a tainted association left by a failed or timed-out create can be destroyed.
func waitContextStoreAssociationDeleted(ctx context.Context, conn *networkmanager.Client, contextStoreID, transitGatewayARN string, timeout time.Duration) (*awstypes.ContextStoreAssociation, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(
			awstypes.ContextStoreAssociationStateAssociating,
			awstypes.ContextStoreAssociationStateAssociated,
			awstypes.ContextStoreAssociationStateDisassociating,
			awstypes.ContextStoreAssociationStateFailed,
		),
		Target:  []string{},
		Refresh: statusContextStoreAssociation(conn, contextStoreID, transitGatewayARN),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*awstypes.ContextStoreAssociation); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

type contextStoreAssociationResourceModel struct {
	ContextStoreID    types.String      `tfsdk:"context_store_id"`
	CreatedAt         timetypes.RFC3339 `tfsdk:"created_at"`
	Timeouts          timeouts.Value    `tfsdk:"timeouts"`
	TransitGatewayARN fwtypes.ARN       `tfsdk:"transit_gateway_arn"`
}
