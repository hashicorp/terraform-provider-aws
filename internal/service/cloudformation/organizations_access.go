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
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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
	conn := r.Meta().CloudFormationClient(ctx)
	_, err := conn.ActivateOrganizationsAccess(ctx, &cloudformation.ActivateOrganizationsAccessInput{})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	_, err = tfresource.RetryWhenNotFound(ctx, propagationTimeout, func(ctx context.Context) (*cloudformation.DescribeOrganizationsAccessOutput, error) {
		return findOrganizationsAccess(ctx, conn)
	})
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	data := organizationsAccessResourceModel{AccountID: types.StringValue(r.Meta().AccountID(ctx))}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

func (r *organizationsAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	_, err := findOrganizationsAccess(ctx, r.Meta().CloudFormationClient(ctx))
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	data := organizationsAccessResourceModel{AccountID: types.StringValue(r.Meta().AccountID(ctx))}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

func (r *organizationsAccessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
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

	switch out.Status {
	case awstypes.OrganizationStatusEnabled:
		return out, nil
	case awstypes.OrganizationStatusDisabled, awstypes.OrganizationStatusDisabledPermanently:
		return nil, smarterr.NewError(&retry.NotFoundError{Message: string(out.Status)})
	default:
		return nil, smarterr.NewError(fmt.Errorf("unexpected CloudFormation Organizations access status %q", out.Status))
	}
}
