// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateOrganizationsAccessAccount(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		stored     string
		configured string
		wantError  bool
	}{
		{"same account", "111111111111", "111111111111", false},
		{"different account", "111111111111", "222222222222", true},
		{"missing stored account", "", "111111111111", true},
		{"missing configured account", "111111111111", "", true},
		{"both accounts missing", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			var schemaResp resource.SchemaResponse
			r := &organizationsAccessResource{}
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(ctx, &organizationsAccessResourceModel{AccountID: types.StringValue(tc.stored)}); diags.HasError() {
				t.Fatal(diags)
			}
			diags := validateOrganizationsAccessAccount(ctx, state, tc.configured)
			if diags.HasError() != tc.wantError {
				t.Errorf("got diagnostics %v, want error = %t", diags, tc.wantError)
			}
		})
	}
}

func TestOrganizationsAccessStatus(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, access, deployment, want string
		wantError                      bool
	}{
		{"role deployment succeeded", "ENABLED", "SUCCEEDED", accessEnabled, false},
		{"enabled without deployment status", "ENABLED", "", accessEnabled, false},
		{"roles deploying", "ENABLED", "IN_PROGRESS", accessDeploying, false},
		{"disabled", "DISABLED", "", accessDisabled, false},
		{"missing access status", "", "", "", true},
		{"unexpected access status", "UNKNOWN", "", "", true},
		{"unexpected deployment status", "ENABLED", "FAILED", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			org := &awstypes.OrganizationStatus{
				OrganizationAwsServiceAccessStatus: aws.String(tc.access),
				SLRDeploymentStatus:                aws.String(tc.deployment),
			}
			status, err := organizationsAccessStatus(org, true)
			if status != tc.want || (err != nil) != tc.wantError {
				t.Errorf("got status %q and error %v, want status %q and error = %t", status, err, tc.want, tc.wantError)
			}
		})
	}
}

func TestOrganizationsAccessStatusDuringMemberAccountDeployment(t *testing.T) {
	t.Parallel()
	org := &awstypes.OrganizationStatus{OrganizationAwsServiceAccessStatus: aws.String("ENABLED"), SLRDeploymentStatus: aws.String("IN_PROGRESS")}
	status, err := organizationsAccessStatus(org, false)
	if status != accessEnabled || err != nil {
		t.Fatalf("got status %q and error %v, want enabled access", status, err)
	}
}

func TestOrganizationsAccessStatusWithoutAggregateDeploymentStatus(t *testing.T) {
	t.Parallel()
	org := &awstypes.OrganizationStatus{
		OrganizationAwsServiceAccessStatus: aws.String(accessEnabled),
		AccountStatusList: []awstypes.AccountStatus{
			{SLRDeploymentStatus: aws.String("SUCCEEDED")},
			{SLRDeploymentStatus: aws.String(accessDeploying)},
		},
	}
	status, err := organizationsAccessStatus(org, true)
	if status != accessDeploying || err != nil {
		t.Fatalf("got status %q and error %v, want an in-progress deployment", status, err)
	}
}
