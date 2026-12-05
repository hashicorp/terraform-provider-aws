// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_networkmanager_organizations_access", name="Organizations Access")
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
		resp.Diagnostics.AddError("Missing management account ID", "The provider must identify the management account before activating Network Manager trusted access.")
		return
	}
	conn := r.Meta().NetworkManagerClient(ctx)
	err := startOrganizationsAccessUpdate(ctx, conn, "ENABLE")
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

	err = waitOrganizationsAccess(ctx, conn, accessDisabled, accessEnabled)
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
		diags.AddError("Management account mismatch", fmt.Sprintf("Network Manager trusted access belongs to account %q in Terraform state, but the provider is configured for account %q. Configure the provider with credentials for the management account in state.", owner.ValueString(), accountID))
	}
	return diags
}

func (r *organizationsAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	accountID := r.Meta().AccountID(ctx)
	resp.Diagnostics.Append(validateOrganizationsAccessAccount(ctx, req.State, accountID)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := findOrganizationsAccess(ctx, r.Meta().NetworkManagerClient(ctx))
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
	conn := r.Meta().NetworkManagerClient(ctx)
	err := startOrganizationsAccessUpdate(ctx, conn, "DISABLE")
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
	err = waitOrganizationsAccess(ctx, conn, accessEnabled, accessDisabled)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, accountID)
	}
}

func (r *organizationsAccessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	accountID := r.Meta().AccountID(ctx)
	if accountID == "" {
		resp.Diagnostics.AddError("Missing management account ID", "The provider must identify the management account before importing Network Manager trusted access.")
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
	accessDeploying            = "IN_PROGRESS"
	organizationsAccessTimeout = 30 * time.Minute
)

func startOrganizationsAccessUpdate(ctx context.Context, conn *networkmanager.Client, action string) error {
	_, err := tfresource.RetryWhenIsA[*networkmanager.StartOrganizationServiceAccessUpdateOutput, *awstypes.ConflictException](ctx, organizationsAccessTimeout, func(ctx context.Context) (*networkmanager.StartOrganizationServiceAccessUpdateOutput, error) {
		return conn.StartOrganizationServiceAccessUpdate(ctx, &networkmanager.StartOrganizationServiceAccessUpdateInput{Action: aws.String(action)})
	})
	return err
}

func findOrganizationsAccess(ctx context.Context, conn *networkmanager.Client) (string, error) {
	status, err := readOrganizationsAccessStatus(ctx, conn, false)
	if err != nil {
		return "", err
	}
	if status == accessDisabled {
		return "", &retry.NotFoundError{Message: status}
	}
	return status, nil
}

func waitOrganizationsAccess(ctx context.Context, conn *networkmanager.Client, previous, target string) error {
	stateConf := &retry.StateChangeConfOf[string, string]{
		Pending: []string{previous, accessDeploying},
		Target:  []string{target},
		Timeout: organizationsAccessTimeout,
		Refresh: func(ctx context.Context) (string, string, error) {
			status, err := readOrganizationsAccessStatus(ctx, conn, target == accessEnabled)
			return status, status, err
		},
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func readOrganizationsAccessStatus(ctx context.Context, conn *networkmanager.Client, waitForDeployment bool) (string, error) {
	input := &networkmanager.ListOrganizationServiceAccessStatusInput{}
	for {
		out, err := conn.ListOrganizationServiceAccessStatus(ctx, input)
		if errs.IsA[*awstypes.ResourceNotFoundException](err) {
			return accessDisabled, nil
		}
		if err != nil {
			return "", err
		}
		if out == nil {
			return "", errors.New("empty Network Manager organization service access response")
		}
		status, err := organizationsAccessStatus(out.OrganizationStatus, waitForDeployment)
		if err != nil || status != accessEnabled || !waitForDeployment {
			return status, err
		}
		// When the aggregate deployment status is absent, inspect the remaining member accounts.
		if aws.ToString(out.OrganizationStatus.SLRDeploymentStatus) != "" || aws.ToString(out.NextToken) == "" {
			return status, nil
		}
		input.NextToken = out.NextToken
	}
}

func organizationsAccessStatus(org *awstypes.OrganizationStatus, waitForDeployment bool) (string, error) {
	if org == nil {
		return "", errors.New("missing Network Manager organization status")
	}
	switch access := aws.ToString(org.OrganizationAwsServiceAccessStatus); access {
	case accessDisabled:
		return accessDisabled, nil
	case accessEnabled:
		if !waitForDeployment {
			return accessEnabled, nil
		}
		switch deployment := aws.ToString(org.SLRDeploymentStatus); deployment {
		case "":
			for _, account := range org.AccountStatusList {
				switch status := aws.ToString(account.SLRDeploymentStatus); status {
				case "", "SUCCEEDED":
				case accessDeploying:
					return accessDeploying, nil
				default:
					return "", fmt.Errorf("unexpected Network Manager service-linked role deployment status %q for account %s", status, aws.ToString(account.AccountId))
				}
			}
			return accessEnabled, nil
		case "SUCCEEDED":
			return accessEnabled, nil
		case accessDeploying:
			return accessDeploying, nil
		default:
			return "", fmt.Errorf("unexpected Network Manager service-linked role deployment status %q", deployment)
		}
	default:
		return "", fmt.Errorf("unexpected Network Manager organization service access status %q", access)
	}
}
