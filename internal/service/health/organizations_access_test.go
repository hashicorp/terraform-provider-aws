// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package health_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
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
	tfhealth "github.com/hashicorp/terraform-provider-aws/internal/service/health"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccHealthOrganizationsAccess_serial(t *testing.T) {
	acctest.RunSerialTests1Level(t, map[string]func(*testing.T){
		acctest.CtBasic:      testAccOrganizationsAccess_basic,
		acctest.CtDisappears: testAccOrganizationsAccess_disappears,
		"Identity":           testAccHealthOrganizationsAccess_identitySerial,
	}, 0)
}

func testAccOrganizationsAccess_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_health_organizations_access.test"
	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckOrganizationsAccess(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.HealthServiceID),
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
			{
				ResourceName:  resourceName,
				ImportState:   true,
				ImportStateId: "000000000000",
				ExpectError:   regexache.MustCompile("Invalid import ID"),
			},
		},
	})
}

func testAccOrganizationsAccess_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_health_organizations_access.test"
	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckOrganizationsAccess(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.HealthServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckOrganizationsAccessDestroy(ctx, t),
		Steps: []resource.TestStep{{
			ConfigDirectory: config.StaticDirectory("testdata/OrganizationsAccess/basic/"),
			Check: resource.ComposeAggregateTestCheckFunc(
				testAccCheckOrganizationsAccessExists(ctx, t, resourceName),
				acctest.CheckFrameworkResourceDisappears(ctx, t, tfhealth.ResourceOrganizationsAccess, resourceName),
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
	acctest.PreCheckPartitionNot(t, endpoints.AwsCnPartitionID)
	acctest.PreCheckOrganizationManagementAccount(ctx, t)

	_, err := tfhealth.FindOrganizationsAccess(ctx, acctest.ProviderMeta(ctx, t).HealthClient(ctx))
	if err == nil {
		acctest.Skip(t, "AWS Health organizational view is already enabled in this organization")
	}
	if acctest.PreCheckSkipError(err) || tfawserr.ErrCodeEquals(err, "SubscriptionRequiredException") {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if !retry.NotFound(err) {
		t.Fatalf("checking Health Organizations access: %s", err)
	}
}

func testAccCheckOrganizationsAccessExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, ok := s.RootModule().Resources[n]; !ok {
			return fmt.Errorf("resource not found in state: %s", n)
		}
		_, err := tfhealth.FindOrganizationsAccess(ctx, acctest.ProviderMeta(ctx, t).HealthClient(ctx))
		return err
	}
}

func testAccCheckOrganizationsAccessDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_health_organizations_access" {
				continue
			}
			_, err := tfhealth.FindOrganizationsAccess(ctx, acctest.ProviderMeta(ctx, t).HealthClient(ctx))
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}
			return errors.New("AWS Health organizational view is still enabled")
		}
		return nil
	}
}
