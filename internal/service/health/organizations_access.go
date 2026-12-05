// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package health

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/health"
	awstypes "github.com/aws/aws-sdk-go-v2/service/health/types"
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

// @FrameworkResource("aws_health_organizations_access", name="Organizations Access")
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
		resp.Diagnostics.AddError("Missing management account ID", "The provider must identify the management account before activating AWS Health organizational view.")
		return
	}
	conn := r.Meta().HealthClient(ctx)
	_, err := tfresource.RetryWhenIsA[*health.EnableHealthServiceAccessForOrganizationOutput, *awstypes.ConcurrentModificationException](ctx, organizationsAccessTimeout, func(ctx context.Context) (*health.EnableHealthServiceAccessForOrganizationOutput, error) {
		return conn.EnableHealthServiceAccessForOrganization(ctx, &health.EnableHealthServiceAccessForOrganizationInput{})
	})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, accountID)
		return
	}
	// Activation changes organization-wide access even if subsequent verification fails.
	data := organizationsAccessResourceModel{AccountID: types.StringValue(accountID)}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	_, err = waitOrganizationsAccess(ctx, conn, []string{accessPending, accessDisabled}, []string{accessEnabled})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, accountID)
	}
}

func validateOrganizationsAccessAccount(ctx context.Context, state tfsdk.State, accountID string) diag.Diagnostics {
	var owner types.String
	diags := state.GetAttribute(ctx, path.Root(names.AttrAccountID), &owner)
	if diags.HasError() {
		return diags
	}
	if accountID == "" || owner.ValueString() != accountID {
		diags.AddError("Management account mismatch", fmt.Sprintf("AWS Health organizational view belongs to account %q in Terraform state, but the provider is configured for account %q. Configure the provider with credentials for the management account in state.", owner.ValueString(), accountID))
	}
	return diags
}

func (r *organizationsAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	accountID := r.Meta().AccountID(ctx)
	resp.Diagnostics.Append(validateOrganizationsAccessAccount(ctx, req.State, accountID)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := findOrganizationsAccess(ctx, r.Meta().HealthClient(ctx))
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, accountID)
	}
}

func (r *organizationsAccessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	accountID := r.Meta().AccountID(ctx)
	resp.Diagnostics.Append(validateOrganizationsAccessAccount(ctx, req.State, accountID)...)
	if resp.Diagnostics.HasError() {
		return
	}
	conn := r.Meta().HealthClient(ctx)
	_, err := tfresource.RetryWhenIsA[*health.DisableHealthServiceAccessForOrganizationOutput, *awstypes.ConcurrentModificationException](ctx, organizationsAccessTimeout, func(ctx context.Context) (*health.DisableHealthServiceAccessForOrganizationOutput, error) {
		return conn.DisableHealthServiceAccessForOrganization(ctx, &health.DisableHealthServiceAccessForOrganizationInput{})
	})
	if err != nil {
		_, readErr := findOrganizationsAccess(ctx, conn)
		if retry.NotFound(readErr) {
			return
		}
		if readErr != nil {
			err = errors.Join(err, readErr)
		}
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, accountID)
		return
	}
	_, err = waitOrganizationsAccess(ctx, conn, []string{accessPending, accessEnabled}, []string{accessDisabled})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, accountID)
	}
}

func (r *organizationsAccessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	accountID := r.Meta().AccountID(ctx)
	if accountID == "" {
		resp.Diagnostics.AddError("Missing management account ID", "The provider must identify the management account before importing AWS Health organizational view.")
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

const (
	accessEnabled              = "ENABLED"
	accessDisabled             = "DISABLED"
	accessPending              = "PENDING"
	organizationsAccessTimeout = 10 * time.Minute
)

// Health reports PENDING for both enabling and disabling organizational view.
func findOrganizationsAccess(ctx context.Context, conn *health.Client) (string, error) {
	status, err := waitOrganizationsAccess(ctx, conn, []string{accessPending}, []string{accessEnabled, accessDisabled})
	if err != nil {
		return "", err
	}
	if status == accessDisabled {
		return "", &retry.NotFoundError{Message: status}
	}
	return status, nil
}

func waitOrganizationsAccess(ctx context.Context, conn *health.Client, pending, target []string) (string, error) {
	stateConf := &retry.StateChangeConfOf[string, string]{
		Pending: pending,
		Target:  target,
		Timeout: organizationsAccessTimeout,
		Refresh: func(ctx context.Context) (string, string, error) {
			out, err := conn.DescribeHealthServiceStatusForOrganization(ctx, &health.DescribeHealthServiceStatusForOrganizationInput{})
			if err != nil {
				return "", "", err
			}
			if out == nil || aws.ToString(out.HealthServiceAccessStatusForOrganization) == "" {
				return "", "", errors.New("empty AWS Health organizational view status")
			}
			status := aws.ToString(out.HealthServiceAccessStatusForOrganization)
			return status, status, nil
		},
	}
	return stateConf.WaitForStateContext(ctx)
}
