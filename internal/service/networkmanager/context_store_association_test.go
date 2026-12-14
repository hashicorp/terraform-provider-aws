// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager_test

import (
	"context"
	"fmt"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfnetworkmanager "github.com/hashicorp/terraform-provider-aws/internal/service/networkmanager"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccNetworkManagerContextStoreAssociation_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:      testAccContextStoreAssociation_basic,
		acctest.CtDisappears: testAccContextStoreAssociation_disappears,
		"crossRegion":        testAccContextStoreAssociation_crossRegion,
		"identity":           testAccNetworkManagerContextStoreAssociation_identitySerial,
		"list":               testAccContextStoreAssociation_listSerial,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccContextStoreAssociation_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ContextStoreAssociation
	resourceName := "aws_networkmanager_context_store_association.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckContextStoreAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccContextStoreAssociationConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckContextStoreAssociationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "context_store_id", "aws_networkmanager_context_store.test", names.AttrID),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrCreatedAt),
					resource.TestCheckResourceAttrPair(resourceName, "transit_gateway_arn", "aws_ec2_transit_gateway.test", names.AttrARN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccContextStoreAssociationImportStateIdFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "transit_gateway_arn",
			},
		},
	})
}

func testAccContextStoreAssociation_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ContextStoreAssociation
	resourceName := "aws_networkmanager_context_store_association.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckContextStoreAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccContextStoreAssociationConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckContextStoreAssociationExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfnetworkmanager.ResourceContextStoreAssociation, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func testAccContextStoreAssociation_crossRegion(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ContextStoreAssociation
	resourceName := "aws_networkmanager_context_store_association.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckMultipleRegion(t, 2) },
		ErrorCheck:               acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesAlternate(ctx, t),
		CheckDestroy:             testAccCheckContextStoreAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccContextStoreAssociationConfig_crossRegion(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckContextStoreAssociationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "transit_gateway_arn", "aws_ec2_transit_gateway.test", names.AttrARN),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccContextStoreAssociationImportStateIdFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "transit_gateway_arn",
			},
		},
	})
}

func testAccCheckContextStoreAssociationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).NetworkManagerClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_networkmanager_context_store_association" {
				continue
			}

			_, err := tfnetworkmanager.FindContextStoreAssociationByTwoPartKey(ctx, conn, rs.Primary.Attributes["context_store_id"], rs.Primary.Attributes["transit_gateway_arn"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Network Manager Context Store Association %s still exists", rs.Primary.Attributes["transit_gateway_arn"])
		}

		return nil
	}
}

func testAccCheckContextStoreAssociationExists(ctx context.Context, t *testing.T, n string, v *awstypes.ContextStoreAssociation) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).NetworkManagerClient(ctx)

		output, err := tfnetworkmanager.FindContextStoreAssociationByTwoPartKey(ctx, conn, rs.Primary.Attributes["context_store_id"], rs.Primary.Attributes["transit_gateway_arn"])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccContextStoreAssociationImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return acctest.AttrsImportStateIdFunc(resourceName, ",", "context_store_id", "transit_gateway_arn")
}

func testAccContextStoreAssociationConfig_basic() string {
	return `
resource "aws_networkmanager_global_network" "test" {}

resource "aws_ec2_transit_gateway" "test" {}

resource "aws_networkmanager_transit_gateway_registration" "test" {
  global_network_id   = aws_networkmanager_global_network.test.id
  transit_gateway_arn = aws_ec2_transit_gateway.test.arn
}

resource "aws_networkmanager_context_store" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

resource "aws_networkmanager_context_store_association" "test" {
  context_store_id    = aws_networkmanager_context_store.test.id
  transit_gateway_arn = aws_networkmanager_transit_gateway_registration.test.transit_gateway_arn
}
`
}

func testAccContextStoreAssociationConfig_crossRegion() string {
	return acctest.ConfigCompose(acctest.ConfigAlternateRegionProvider(), `
resource "aws_networkmanager_global_network" "test" {}

resource "aws_ec2_transit_gateway" "test" {
  provider = awsalternate
}

resource "aws_networkmanager_transit_gateway_registration" "test" {
  global_network_id   = aws_networkmanager_global_network.test.id
  transit_gateway_arn = aws_ec2_transit_gateway.test.arn
}

resource "aws_networkmanager_context_store" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

resource "aws_networkmanager_context_store_association" "test" {
  context_store_id    = aws_networkmanager_context_store.test.id
  transit_gateway_arn = aws_networkmanager_transit_gateway_registration.test.transit_gateway_arn
}
`)
}
