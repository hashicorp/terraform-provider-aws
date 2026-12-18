// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	tfsync "github.com/hashicorp/terraform-provider-aws/internal/experimental/sync"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccTransitGatewayNetworkFunctionAttachmentAccepter_basic(t *testing.T, semaphore tfsync.Semaphore) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var v []awstypes.VpcEndpointConnection
	resourceName := "aws_ec2_transit_gateway_network_function_attachment_accepter.test"
	attachmentResourceName := "aws_ec2_transit_gateway_network_function_attachment.test"
	serviceResourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckTransitGatewaySynchronize(t, semaphore)
			acctest.PreCheck(ctx, t)
			testAccPreCheckTransitGateway(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccTransitGatewayNetworkFunctionAttachmentAccepterConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrState), knownvalue.StringExact("available")),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrTransitGatewayAttachmentID), attachmentResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("transit_gateway_attachment_owner"), tfknownvalue.AccountID()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("vpc_endpoint_service_id"), serviceResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccTransitGatewayNetworkFunctionAttachmentAccepterImportStateIDFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrTransitGatewayAttachmentID,
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
		},
	})
}

// The accepter cannot disappear through its own Delete: rejecting an accepted connection is a
// no-op. Deleting the network function attachment removes the connection instead, so the
// accepter must be planned for recreation.
func testAccTransitGatewayNetworkFunctionAttachmentAccepter_disappearsAttachment(t *testing.T, semaphore tfsync.Semaphore) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var v []awstypes.VpcEndpointConnection
	resourceName := "aws_ec2_transit_gateway_network_function_attachment_accepter.test"
	attachmentResourceName := "aws_ec2_transit_gateway_network_function_attachment.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckTransitGatewaySynchronize(t, semaphore)
			acctest.PreCheck(ctx, t)
			testAccPreCheckTransitGateway(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccTransitGatewayNetworkFunctionAttachmentAccepterConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceTransitGatewayNetworkFunctionAttachment, attachmentResourceName),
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

// The endpoint service and the accepter live in the default account; the Transit Gateway and
// the network function attachment live in the alternate account.
func testAccTransitGatewayNetworkFunctionAttachmentAccepter_crossAccount(t *testing.T, semaphore tfsync.Semaphore) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var v []awstypes.VpcEndpointConnection
	resourceName := "aws_ec2_transit_gateway_network_function_attachment_accepter.test"
	attachmentResourceName := "aws_ec2_transit_gateway_network_function_attachment.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheckTransitGatewaySynchronize(t, semaphore)
			acctest.PreCheck(ctx, t)
			acctest.PreCheckAlternateAccount(t)
			testAccPreCheckTransitGateway(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesAlternate(ctx, t),
		CheckDestroy:             testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccTransitGatewayNetworkFunctionAttachmentAccepterConfig_crossAccount(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "transit_gateway_attachment_owner", "data.aws_caller_identity.alternate", names.AttrAccountID),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrState), knownvalue.StringExact("available")),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrTransitGatewayAttachmentID), attachmentResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				Config:                               testAccTransitGatewayNetworkFunctionAttachmentAccepterConfig_crossAccount(rName),
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccTransitGatewayNetworkFunctionAttachmentAccepterImportStateIDFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrTransitGatewayAttachmentID,
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
		},
	})
}

func testAccTransitGatewayNetworkFunctionAttachmentAccepter_identity(t *testing.T, _ tfsync.Semaphore) {
	testAccTransitGatewayTransitGatewayNetworkFunctionAttachmentAccepter_identitySerial(t)
}

func testAccTransitGatewayNetworkFunctionAttachmentAccepterImportStateIDFunc(resourceName string) resource.ImportStateIdFunc {
	return acctest.AttrsImportStateIdFunc(resourceName, ",", "vpc_endpoint_service_id", names.AttrTransitGatewayAttachmentID)
}

func testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ec2_transit_gateway_network_function_attachment_accepter" {
				continue
			}

			_, err := tfec2.FindVPCEndpointConnectionsByServiceIDAndTransitGatewayAttachmentID(ctx, conn, rs.Primary.Attributes["vpc_endpoint_service_id"], rs.Primary.Attributes[names.AttrTransitGatewayAttachmentID])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Transit Gateway Network Function Attachment Accepter %s,%s still exists", rs.Primary.Attributes["vpc_endpoint_service_id"], rs.Primary.Attributes[names.AttrTransitGatewayAttachmentID])
		}

		return nil
	}
}

func testAccCheckTransitGatewayNetworkFunctionAttachmentAccepterExists(ctx context.Context, t *testing.T, n string, v *[]awstypes.VpcEndpointConnection) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindVPCEndpointConnectionsByServiceIDAndTransitGatewayAttachmentID(ctx, conn, rs.Primary.Attributes["vpc_endpoint_service_id"], rs.Primary.Attributes[names.AttrTransitGatewayAttachmentID])

		if err != nil {
			return err
		}

		*v = output

		return nil
	}
}

// A Gateway Load Balancer endpoint service in two Availability Zones that requires acceptance,
// attached to a Transit Gateway in the same account across both zones.
func testAccTransitGatewayNetworkFunctionAttachmentAccepterConfig_basic(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

resource "aws_lb" "test" {
  load_balancer_type = "gateway"
  name               = %[1]q
  subnets            = aws_subnet.test[*].id
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required                           = true
  allowed_transit_gateway_attachment_principals = ["arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"]
  gateway_load_balancer_arns                    = [aws_lb.test.arn]

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_transit_gateway" "test" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_transit_gateway_network_function_attachment" "test" {
  availability_zone_ids = aws_subnet.test[*].availability_zone_id
  service_name          = aws_vpc_endpoint_service.test.service_name
  transit_gateway_id    = aws_ec2_transit_gateway.test.id
}

resource "aws_ec2_transit_gateway_network_function_attachment_accepter" "test" {
  transit_gateway_attachment_id = aws_ec2_transit_gateway_network_function_attachment.test.id
  vpc_endpoint_service_id       = aws_vpc_endpoint_service.test.id
}
`, rName))
}

func testAccTransitGatewayNetworkFunctionAttachmentAccepterConfig_crossAccount(rName string) string {
	return acctest.ConfigCompose(
		acctest.ConfigAlternateAccountProvider(),
		acctest.ConfigVPCWithSubnets(rName, 2),
		fmt.Sprintf(`
data "aws_caller_identity" "alternate" {
  provider = "awsalternate"
}

data "aws_partition" "current" {}

resource "aws_lb" "test" {
  load_balancer_type = "gateway"
  name               = %[1]q
  subnets            = aws_subnet.test[*].id
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required                           = true
  allowed_transit_gateway_attachment_principals = ["arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.alternate.account_id}:root"]
  gateway_load_balancer_arns                    = [aws_lb.test.arn]

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_transit_gateway" "test" {
  provider = "awsalternate"

  tags = {
    Name = %[1]q
  }
}

# Availability Zone IDs are the same in every account, unlike Availability Zone names.
resource "aws_ec2_transit_gateway_network_function_attachment" "test" {
  provider = "awsalternate"

  availability_zone_ids = aws_subnet.test[*].availability_zone_id
  service_name          = aws_vpc_endpoint_service.test.service_name
  transit_gateway_id    = aws_ec2_transit_gateway.test.id
}

resource "aws_ec2_transit_gateway_network_function_attachment_accepter" "test" {
  transit_gateway_attachment_id = aws_ec2_transit_gateway_network_function_attachment.test.id
  vpc_endpoint_service_id       = aws_vpc_endpoint_service.test.id
}
`, rName))
}
