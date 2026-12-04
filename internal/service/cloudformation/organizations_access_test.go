// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudformation_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudformation"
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

func TestFindOrganizationsAccess(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		status       string
		wantError    bool
		wantNotFound bool
	}{
		{status: "ENABLED"},
		{status: "DISABLED", wantError: true, wantNotFound: true},
		{status: "DISABLED_PERMANENTLY", wantError: true, wantNotFound: true},
		{status: "UNKNOWN", wantError: true},
		{status: "", wantError: true},
	} {
		t.Run(tc.status, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, err := fmt.Fprintf(w, "<DescribeOrganizationsAccessResponse><DescribeOrganizationsAccessResult><Status>%s</Status></DescribeOrganizationsAccessResult></DescribeOrganizationsAccessResponse>", tc.status)
				if err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			conn := cloudformation.New(cloudformation.Options{
				BaseEndpoint: aws.String(server.URL),
				Region:       acctest.Region(),
				Credentials:  aws.AnonymousCredentials{},
			})
			_, err := tfcloudformation.FindOrganizationsAccess(t.Context(), conn)
			if (err != nil) != tc.wantError || retry.NotFound(err) != tc.wantNotFound {
				t.Errorf("status %q: got error %v, want error=%t and not found=%t", tc.status, err, tc.wantError, tc.wantNotFound)
			}
		})
	}
}
