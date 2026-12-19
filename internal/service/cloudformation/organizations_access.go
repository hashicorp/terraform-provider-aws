// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudformation

import (
	"context"
	"errors"
	"fmt"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_cloudformation_organizations_access", name="Organizations Access")
// @Region(global=true)
// @SingletonIdentity
// @Testing(hasNoPreExistingResource=true)
// @Testing(serialize=true)
// @Testing(preCheck="testAccPreCheckOrganizationsAccess")
// @Testing(importStateIdAttribute="account_id")
// @Testing(generator=false)
func newOrganizationsAccessResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &organizationsAccessResource{}, nil
}

type organizationsAccessResource struct {
	framework.ResourceWithModel[organizationsAccessResourceModel]
	framework.WithImportByIdentity
	framework.WithNoUpdate
}

type organizationsAccessResourceModel struct {
	AccountID types.String `tfsdk:"account_id"`
}

func (r *organizationsAccessResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrAccountID: schema.StringAttribute{Computed: true},
		},
	}
}

func (r *organizationsAccessResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	accountID := r.Meta().AccountID(ctx)
	if accountID == "" {
		resp.Diagnostics.AddError("Missing management account ID", "The provider must identify the management account before activating StackSets trusted access.")
		return
	}
	conn := r.Meta().CloudFormationClient(ctx)
	_, err := conn.ActivateOrganizationsAccess(ctx, &cloudformation.ActivateOrganizationsAccessInput{})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	// Activation changes organization-wide access even if subsequent verification fails.
	data := organizationsAccessResourceModel{AccountID: types.StringValue(accountID)}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	_, err = tfresource.RetryWhenNotFound(ctx, propagationTimeout, func(ctx context.Context) (*cloudformation.DescribeOrganizationsAccessOutput, error) {
		return findOrganizationsAccess(ctx, conn)
	})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
	}
}

func validateOrganizationsAccessAccount(ctx context.Context, state tfsdk.State, accountID string) diag.Diagnostics {
	var owner types.String
	diags := state.GetAttribute(ctx, path.Root(names.AttrAccountID), &owner)
	if diags.HasError() {
		return diags
	}
	if accountID == "" || owner.ValueString() != accountID {
		diags.AddError("Management account mismatch", fmt.Sprintf("StackSets trusted access belongs to account %q in Terraform state, but the provider is configured for account %q. Configure the provider with credentials for the management account in state.", owner.ValueString(), accountID))
	}
	return diags
}

func (r *organizationsAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	resp.Diagnostics.Append(validateOrganizationsAccessAccount(ctx, req.State, r.Meta().AccountID(ctx))...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := findOrganizationsAccess(ctx, r.Meta().CloudFormationClient(ctx))
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
	}
}

func (r *organizationsAccessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.Append(validateOrganizationsAccessAccount(ctx, req.State, r.Meta().AccountID(ctx))...)
	if resp.Diagnostics.HasError() {
		return
	}
	conn := r.Meta().CloudFormationClient(ctx)
	_, err := conn.DeactivateOrganizationsAccess(ctx, &cloudformation.DeactivateOrganizationsAccessInput{})
	if err != nil {
		_, readErr := findOrganizationsAccess(ctx, conn)
		if retry.NotFound(readErr) {
			return
		}
		if readErr != nil {
			err = errors.Join(err, readErr)
		}
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	_, err = tfresource.RetryUntilNotFound(ctx, propagationTimeout, func(ctx context.Context) (any, error) {
		return findOrganizationsAccess(ctx, conn)
	})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
	}
}

func (r *organizationsAccessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	accountID := r.Meta().AccountID(ctx)
	if accountID == "" {
		resp.Diagnostics.AddError("Missing management account ID", "The provider must identify the management account before importing StackSets trusted access.")
		return
	}
	if req.ID != "" && req.ID != accountID {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected management account ID %q, got %q.", accountID, req.ID))
		return
	}
	r.WithImportByIdentity.ImportState(ctx, req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.SetAttribute(ctx, path.Root(names.AttrAccountID), accountID))
}

func findOrganizationsAccess(ctx context.Context, conn *cloudformation.Client) (*cloudformation.DescribeOrganizationsAccessOutput, error) {
	out, err := conn.DescribeOrganizationsAccess(ctx, &cloudformation.DescribeOrganizationsAccessInput{})
	if err != nil {
		return nil, smarterr.NewError(err)
	}
	if out == nil {
		return nil, smarterr.NewError(errors.New("empty DescribeOrganizationsAccess response"))
	}

	if err := checkOrganizationsAccessStatus(out.Status); err != nil {
		return nil, smarterr.NewError(err)
	}
	return out, nil
}

func checkOrganizationsAccessStatus(status awstypes.OrganizationStatus) error {
	switch status {
	case awstypes.OrganizationStatusEnabled:
		return nil
	case awstypes.OrganizationStatusDisabled, awstypes.OrganizationStatusDisabledPermanently:
		return &retry.NotFoundError{Message: string(status)}
	default:
		return fmt.Errorf("unexpected CloudFormation Organizations access status %q", status)
	}
}
