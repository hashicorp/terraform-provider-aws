// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccVPCEndpointServiceAllowedPrincipal_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	resourceName := "aws_vpc_endpoint_service_allowed_principal.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, names.AttrID, regexache.MustCompile(`^vpce-svc-perm-\w{17}$`)),
					resource.TestCheckResourceAttrPair(resourceName, "vpc_endpoint_service_id", "aws_vpc_endpoint_service.test", names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "principal_arn", "data.aws_iam_session_context.current", "issuer_arn"),
					resource.TestCheckResourceAttr(resourceName, "permission_type", string(awstypes.PermissionTypeVpcEndpoint)),
				),
			},
		},
	})
}

func TestAccVPCEndpointServiceAllowedPrincipal_permissionTypeTransitGatewayAttachment(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	resourceName := "aws_vpc_endpoint_service_allowed_principal.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckELBv2GatewayLoadBalancer(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_permissionTypeTransitGatewayAttachment(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, names.AttrID, regexache.MustCompile(`^vpce-svc-perm-\w{17}$`)),
					resource.TestCheckResourceAttrPair(resourceName, "vpc_endpoint_service_id", "aws_vpc_endpoint_service.test", names.AttrID),
					acctest.CheckResourceAttrGlobalARN(ctx, resourceName, "principal_arn", "iam", "root"),
					resource.TestCheckResourceAttr(resourceName, "permission_type", string(awstypes.PermissionTypeTransitGatewayAttachment)),
				),
			},
		},
	})
}

// A principal can hold both permission types. Each resource must find its own permission.
func TestAccVPCEndpointServiceAllowedPrincipal_bothPermissionTypes(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	vpcEndpointResourceName := "aws_vpc_endpoint_service_allowed_principal.vpc_endpoint"
	transitGatewayAttachmentResourceName := "aws_vpc_endpoint_service_allowed_principal.transit_gateway_attachment"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckELBv2GatewayLoadBalancer(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_bothPermissionTypes(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, vpcEndpointResourceName),
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, transitGatewayAttachmentResourceName),
					resource.TestCheckResourceAttr(vpcEndpointResourceName, "permission_type", string(awstypes.PermissionTypeVpcEndpoint)),
					resource.TestCheckResourceAttr(transitGatewayAttachmentResourceName, "permission_type", string(awstypes.PermissionTypeTransitGatewayAttachment)),
					resource.TestCheckResourceAttrPair(vpcEndpointResourceName, "principal_arn", transitGatewayAttachmentResourceName, "principal_arn"),
					func(s *terraform.State) error {
						vpcEndpointID := s.RootModule().Resources[vpcEndpointResourceName].Primary.ID
						transitGatewayAttachmentID := s.RootModule().Resources[transitGatewayAttachmentResourceName].Primary.ID
						if vpcEndpointID == transitGatewayAttachmentID {
							return fmt.Errorf("both permission types share ID %s", vpcEndpointID)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestAccVPCEndpointServiceAllowedPrincipal_multiple(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	resourceName := "aws_vpc_endpoint_service_allowed_principal.test"
	serviceResourceName := "aws_vpc_endpoint_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_Multiple(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, names.AttrID, regexache.MustCompile(`^vpce-svc-perm-\w{17}$`)),
					resource.TestCheckResourceAttrPair(resourceName, "vpc_endpoint_service_id", "aws_vpc_endpoint_service.test", names.AttrID),
					resource.TestCheckResourceAttr(serviceResourceName, "allowed_principals.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "principal_arn", "data.aws_iam_session_context.current", "issuer_arn"),
				),
			},
		},
	})
}

func TestAccVPCEndpointServiceAllowedPrincipal_tags(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	resourceName := "aws_vpc_endpoint_service_allowed_principal.test"
	tagResourceName := "aws_ec2_tag.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_tag(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(tagResourceName, names.AttrResourceID, resourceName, names.AttrID),
					resource.TestCheckResourceAttr(tagResourceName, names.AttrKey, "Name"),
					resource.TestCheckResourceAttr(tagResourceName, names.AttrValue, rName),
				),
			},
		},
	})
}

func TestAccVPCEndpointServiceAllowedPrincipal_migrateID(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	resourceName := "aws_vpc_endpoint_service_allowed_principal.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.EC2ServiceID),
		CheckDestroy: testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "4.63.0",
					},
				},
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, names.AttrID, regexache.MustCompile(`^vpce-svc-perm-\w{17}$`)),
				),
			},
		},
	})
}

// Verify that the resource returns an ID usable for creating an `aws_ec2_tag`
func TestAccVPCEndpointServiceAllowedPrincipal_migrateAndTag(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	resourceName := "aws_vpc_endpoint_service_allowed_principal.test"
	tagResourceName := "aws_ec2_tag.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.EC2ServiceID),
		CheckDestroy: testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "4.63.0",
					},
				},
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccVPCEndpointServiceAllowedPrincipalConfig_tag(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
					resource.TestMatchResourceAttr(resourceName, names.AttrID, regexache.MustCompile(`^vpce-svc-perm-\w{17}$`)),
					resource.TestCheckResourceAttrPair(tagResourceName, names.AttrResourceID, resourceName, names.AttrID),
					resource.TestCheckResourceAttr(tagResourceName, names.AttrKey, "Name"),
					resource.TestCheckResourceAttr(tagResourceName, names.AttrValue, rName),
				),
			},
		},
	})
}

func TestAccVPCEndpointServiceAllowedPrincipal_upgradeFromV6_75_0(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, "tfacctest")

	resourceName := "aws_vpc_endpoint_service_allowed_principal.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.EC2ServiceID),
		CheckDestroy: testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "6.75.0",
					},
				},
				Config: testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "permission_type", string(awstypes.PermissionTypeVpcEndpoint)),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

func testAccCheckVPCEndpointServiceAllowedPrincipalDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_vpc_endpoint_service_allowed_principal" {
				continue
			}

			_, err := tfec2.FindVPCEndpointServicePermission(ctx, conn, rs.Primary.Attributes["vpc_endpoint_service_id"], rs.Primary.Attributes["principal_arn"], testAccVPCEndpointServiceAllowedPrincipalPermissionType(rs))

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 VPC Endpoint Service Allowed Principal %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckVPCEndpointServiceAllowedPrincipalExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No EC2 VPC Endpoint Service Allowed Principal ID is set")
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		_, err := tfec2.FindVPCEndpointServicePermission(ctx, conn, rs.Primary.Attributes["vpc_endpoint_service_id"], rs.Primary.Attributes["principal_arn"], testAccVPCEndpointServiceAllowedPrincipalPermissionType(rs))

		return err
	}
}

// State written by provider versions without permission_type has none, which means vpc-endpoint.
func testAccVPCEndpointServiceAllowedPrincipalPermissionType(rs *terraform.ResourceState) awstypes.PermissionType {
	if v := rs.Primary.Attributes["permission_type"]; v != "" {
		return awstypes.PermissionType(v)
	}

	return awstypes.PermissionTypeVpcEndpoint
}

func testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_iam_session_context" "current" {
  arn = data.aws_caller_identity.current.arn
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpc_endpoint_service_allowed_principal" "test" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.test.id

  principal_arn = data.aws_iam_session_context.current.issuer_arn
}
`, rName))
}

func testAccVPCEndpointServiceAllowedPrincipalConfig_Multiple(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), fmt.Sprintf(`
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

data "aws_iam_session_context" "current" {
  arn = data.aws_caller_identity.current.arn
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn
  allowed_principals         = ["arn:${data.aws_partition.current.partition}:iam::123456789012:root"]

  tags = {
    Name = %[1]q
  }

  lifecycle {
    ignore_changes = [
      allowed_principals
    ]
  }
}

resource "aws_vpc_endpoint_service_allowed_principal" "test" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.test.id

  principal_arn = data.aws_iam_session_context.current.issuer_arn
}
`, rName))
}

func testAccVPCEndpointServiceAllowedPrincipalConfig_tag(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceAllowedPrincipalConfig_basic(rName), fmt.Sprintf(`
resource "aws_ec2_tag" "test" {
  resource_id = aws_vpc_endpoint_service_allowed_principal.test.id

  key   = "Name"
  value = %[1]q
}
`, rName))
}

func testAccVPCEndpointServiceAllowedPrincipalConfig_baseGatewayLoadBalancer(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 1), fmt.Sprintf(`
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

resource "aws_lb" "test" {
  load_balancer_type = "gateway"
  name               = %[1]q

  subnet_mapping {
    subnet_id = aws_subnet.test[0].id
  }
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = true
  gateway_load_balancer_arns = [aws_lb.test.arn]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccVPCEndpointServiceAllowedPrincipalConfig_permissionTypeTransitGatewayAttachment(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceAllowedPrincipalConfig_baseGatewayLoadBalancer(rName), `
resource "aws_vpc_endpoint_service_allowed_principal" "test" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.test.id
  principal_arn           = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"
  permission_type         = "transit-gateway-attachment"
}
`)
}

func testAccVPCEndpointServiceAllowedPrincipalConfig_bothPermissionTypes(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceAllowedPrincipalConfig_baseGatewayLoadBalancer(rName), `
resource "aws_vpc_endpoint_service_allowed_principal" "vpc_endpoint" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.test.id
  principal_arn           = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"
}

resource "aws_vpc_endpoint_service_allowed_principal" "transit_gateway_attachment" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.test.id
  principal_arn           = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"
  permission_type         = "transit-gateway-attachment"
}
`)
}
