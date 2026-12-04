// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudformation_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudformation/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfcloudformation "github.com/hashicorp/terraform-provider-aws/internal/service/cloudformation"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccCloudFormationOrganizationsAccess_serial(t *testing.T) {
	acctest.RunSerialTests1Level(t, map[string]func(*testing.T){
		acctest.CtBasic:      testAccOrganizationsAccess_basic,
		acctest.CtDisappears: testAccOrganizationsAccess_disappears,
		"Identity":           testAccCloudFormationOrganizationsAccess_identitySerial,
	}, 0)
}

func testAccOrganizationsAccess_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_cloudformation_organizations_access.test"
	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckOrganizationsAccess(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFormationServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckOrganizationsAccessDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/OrganizationsAccess/basic/"),
				Check:           testAccCheckOrganizationsAccessExists(ctx, t, resourceName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrAccountID), tfknownvalue.AccountID()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrAccountID),
				ImportStateVerifyIdentifierAttribute: names.AttrAccountID,
			},
		},
	})
}

func testAccOrganizationsAccess_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_cloudformation_organizations_access.test"
	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckOrganizationsAccess(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFormationServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckOrganizationsAccessDestroy(ctx, t),
		Steps: []resource.TestStep{{
			ConfigDirectory: config.StaticDirectory("testdata/OrganizationsAccess/basic/"),
			Check: resource.ComposeAggregateTestCheckFunc(
				testAccCheckOrganizationsAccessExists(ctx, t, resourceName),
				acctest.CheckFrameworkResourceDisappears(ctx, t, tfcloudformation.ResourceOrganizationsAccess, resourceName),
			),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate)},
			},
			ExpectNonEmptyPlan: true,
		}},
	})
}

func testAccPreCheckOrganizationsAccess(ctx context.Context, t *testing.T) {
	t.Helper()
	acctest.PreCheckOrganizationManagementAccount(ctx, t)

	_, err := tfcloudformation.FindOrganizationsAccess(ctx, acctest.ProviderMeta(ctx, t).CloudFormationClient(ctx))
	if err == nil {
		acctest.Skip(t, "StackSets trusted access is already enabled in this organization")
	}
	if acctest.PreCheckSkipError(err) || tfawserr.ErrMessageContains(err, "ValidationError", "AWS CloudFormation StackSets is not supported") {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if !retry.NotFound(err) {
		t.Fatalf("checking CloudFormation Organizations access: %s", err)
	}
}

func testAccCheckOrganizationsAccessExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, ok := s.RootModule().Resources[n]; !ok {
			return fmt.Errorf("resource not found in state: %s", n)
		}
		_, err := tfcloudformation.FindOrganizationsAccess(ctx, acctest.ProviderMeta(ctx, t).CloudFormationClient(ctx))
		return err
	}
}

func testAccCheckOrganizationsAccessDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_cloudformation_organizations_access" {
				continue
			}
			_, err := tfcloudformation.FindOrganizationsAccess(ctx, acctest.ProviderMeta(ctx, t).CloudFormationClient(ctx))
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}
			return errors.New("StackSets trusted access is still enabled")
		}
		return nil
	}
}

func TestCheckOrganizationsAccessStatus(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		status       awstypes.OrganizationStatus
		wantError    bool
		wantNotFound bool
	}{
		{status: awstypes.OrganizationStatusEnabled},
		{status: awstypes.OrganizationStatusDisabled, wantError: true, wantNotFound: true},
		{status: awstypes.OrganizationStatusDisabledPermanently, wantError: true, wantNotFound: true},
		{status: "UNKNOWN", wantError: true},
		{status: "", wantError: true},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			t.Parallel()

			err := tfcloudformation.CheckOrganizationsAccessStatus(tc.status)
			if (err != nil) != tc.wantError || retry.NotFound(err) != tc.wantNotFound {
				t.Errorf("status %q: got error %v, want error=%t and not found=%t", tc.status, err, tc.wantError, tc.wantNotFound)
			}
		})
	}
}
