// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccVPCEndpointService_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "acceptance_required", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "0"),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "ec2", regexache.MustCompile(`vpc-endpoint-service/vpce-svc-.+`)),
					acctest.CheckResourceAttrGreaterThanValue(resourceName, "availability_zones.#", 0),
					acctest.CheckResourceAttrGreaterThanValue(resourceName, "base_endpoint_dns_names.#", 0),
					resource.TestCheckResourceAttr(resourceName, "gateway_load_balancer_arns.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "manages_vpc_endpoints", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "network_load_balancer_arns.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name", ""),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_configuration.#", "0"),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrServiceName),
					resource.TestCheckResourceAttr(resourceName, "service_type", "Interface"),
					resource.TestCheckResourceAttr(resourceName, "supported_ip_address_types.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_ip_address_types.*", "ipv4"),
					resource.TestCheckResourceAttr(resourceName, "supported_regions.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_regions.*", acctest.Region()),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccVPCEndpointService_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					acctest.CheckSDKResourceDisappears(ctx, t, tfec2.ResourceVPCEndpointService(), resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccVPCEndpointService_tags(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_tags1(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCEndpointServiceConfig_tags2(rName, acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1Updated),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey2, acctest.CtValue2),
				),
			},
			{
				Config: testAccVPCEndpointServiceConfig_tags1(rName, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey2, acctest.CtValue2),
				),
			},
		},
	})
}

func TestAccVPCEndpointService_networkLoadBalancerARNs(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_networkLoadBalancerARNs(rName, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "network_load_balancer_arns.#", "1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCEndpointServiceConfig_networkLoadBalancerARNs(rName, 2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "network_load_balancer_arns.#", "2"),
				),
			},
		},
	})
}

func TestAccVPCEndpointService_supportedIPAddressTypes(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_supportedIPAddressTypesIPv4(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "supported_ip_address_types.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_ip_address_types.*", "ipv4"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCEndpointServiceConfig_supportedIPAddressTypesIPv4AndIPv6(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "supported_ip_address_types.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_ip_address_types.*", "ipv4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_ip_address_types.*", "ipv6"),
				),
			},
		},
	})
}

func TestAccVPCEndpointService_allowedPrincipals(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_allowedPrincipals(rName, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCEndpointServiceConfig_allowedPrincipals(rName, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "0"),
				),
			},
			{
				Config: testAccVPCEndpointServiceConfig_allowedPrincipals(rName, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "1"),
				),
			},
		},
	})
}

func TestAccVPCEndpointService_allowedTransitGatewayAttachmentPrincipals(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckAlternateAccount(t)
			testAccPreCheckELBv2GatewayLoadBalancer(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesAlternate(ctx, t),
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_allowedTransitGatewayAttachmentPrincipals(rName, "local.current_root"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "allowed_principals.*", "data.aws_arn.current_root", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "allowed_transit_gateway_attachment_principals.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "allowed_transit_gateway_attachment_principals.*", "data.aws_arn.current_root", names.AttrARN),
				),
			},
			{
				Config: testAccVPCEndpointServiceConfig_allowedTransitGatewayAttachmentPrincipals(rName, "local.current_root, local.alternate_root"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "allowed_transit_gateway_attachment_principals.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "allowed_transit_gateway_attachment_principals.*", "data.aws_arn.current_root", names.AttrARN),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "allowed_transit_gateway_attachment_principals.*", "data.aws_arn.alternate_root", names.AttrARN),
				),
			},
			{
				Config: testAccVPCEndpointServiceConfig_allowedTransitGatewayAttachmentPrincipals(rName, "local.alternate_root"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "allowed_principals.*", "data.aws_arn.current_root", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "allowed_transit_gateway_attachment_principals.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "allowed_transit_gateway_attachment_principals.*", "data.aws_arn.alternate_root", names.AttrARN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A transit-gateway-attachment permission from aws_vpc_endpoint_service_allowed_principal
// must not show up in allowed_principals, nor cause drift when the inline argument is unset.
func TestAccVPCEndpointService_allowedTransitGatewayAttachmentPrincipalsStandalone(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckELBv2GatewayLoadBalancer(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_allowedTransitGatewayAttachmentPrincipalsStandalone(rName),
			},
			{
				Config: testAccVPCEndpointServiceConfig_allowedTransitGatewayAttachmentPrincipalsStandalone(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "allowed_principals.*", "arn:"+acctest.Partition()+":iam::123456789012:root"),
					resource.TestCheckResourceAttr(resourceName, "allowed_transit_gateway_attachment_principals.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "allowed_transit_gateway_attachment_principals.*", "aws_vpc_endpoint_service_allowed_principal.test", "principal_arn"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccVPCEndpointService_gatewayLoadBalancerARNs(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckELBv2GatewayLoadBalancer(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_gatewayLoadBalancerARNs(rName, 1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "gateway_load_balancer_arns.#", "1"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCEndpointServiceConfig_gatewayLoadBalancerARNs(rName, 2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "gateway_load_balancer_arns.#", "2"),
				),
			},
		},
	})
}

func TestAccVPCEndpointService_privateDNSName(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit
	domainName1 := acctest.RandomSubdomain(t)
	domainName2 := acctest.RandomSubdomain(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_privateDNSName(rName, domainName1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name", domainName1),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_configuration.0.type", "TXT"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCEndpointServiceConfig_privateDNSName(rName, domainName2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name", domainName2),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_configuration.0.type", "TXT"),
				),
			},
		},
	})
}

func TestAccVPCEndpointService_crossRegion(t *testing.T) {
	ctx := acctest.Context(t)
	var svcCfg awstypes.ServiceConfiguration
	resourceName := "aws_vpc_endpoint_service.test"
	rName := acctest.RandomWithPrefix(t, "tfacctest") // 32 character limit
	supportedRegions := []string{
		endpoints.ApNortheast1RegionID,
		endpoints.ApSoutheast1RegionID,
		endpoints.ApSoutheast2RegionID,
		endpoints.EuWest1RegionID,
		endpoints.SaEast1RegionID,
		endpoints.UsEast1RegionID,
		endpoints.UsWest2RegionID,
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 3)
			acctest.PreCheckRegion(t, supportedRegions...)
			acctest.PreCheckAlternateRegion(t, supportedRegions...)
			acctest.PreCheckThirdRegion(t, supportedRegions...)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPCEndpointServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCEndpointServiceConfig_crossRegion(rName, acctest.Region(), acctest.AlternateRegion()),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "acceptance_required", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "allowed_principals.#", "0"),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "ec2", regexache.MustCompile(`vpc-endpoint-service/vpce-svc-.+`)),
					acctest.CheckResourceAttrGreaterThanValue(resourceName, "availability_zones.#", 0),
					acctest.CheckResourceAttrGreaterThanValue(resourceName, "base_endpoint_dns_names.#", 0),
					resource.TestCheckResourceAttr(resourceName, "gateway_load_balancer_arns.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "manages_vpc_endpoints", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "network_load_balancer_arns.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name", ""),
					resource.TestCheckResourceAttr(resourceName, "private_dns_name_configuration.#", "0"),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrServiceName),
					resource.TestCheckResourceAttr(resourceName, "service_type", "Interface"),
					resource.TestCheckResourceAttr(resourceName, "supported_ip_address_types.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_ip_address_types.*", "ipv4"),
					resource.TestCheckResourceAttr(resourceName, "supported_regions.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_regions.*", acctest.Region()),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_regions.*", acctest.AlternateRegion()),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCEndpointServiceConfig_crossRegion(rName, acctest.Region(), acctest.ThirdRegion()),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckVPCEndpointServiceExists(ctx, t, resourceName, &svcCfg),
					resource.TestCheckResourceAttr(resourceName, "supported_regions.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_regions.*", acctest.Region()),
					resource.TestCheckTypeSetElemAttr(resourceName, "supported_regions.*", acctest.ThirdRegion()),
				),
			},
		},
	})
}

func testAccCheckVPCEndpointServiceDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_vpc_endpoint_service" {
				continue
			}

			_, err := tfec2.FindVPCEndpointServiceConfigurationByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 VPC Endpoint Service %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckVPCEndpointServiceExists(ctx context.Context, t *testing.T, n string, v *awstypes.ServiceConfiguration) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No EC2 VPC Endpoint Service ID is set")
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindVPCEndpointServiceConfigurationByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName string, count int) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 2), fmt.Sprintf(`
resource "aws_lb" "test" {
  count = %[2]d

  load_balancer_type = "network"
  name               = "%[1]s-${count.index}"

  subnets = aws_subnet.test[*].id

  internal                   = true
  idle_timeout               = 60
  enable_deletion_protection = false

  tags = {
    Name = %[1]q
  }
}
`, rName, count))
}

func testAccVPCEndpointServiceConfig_baseSupportedIPAddressTypes(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigAvailableAZsNoOptIn(), fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block                       = "10.0.0.0/16"
  assign_generated_ipv6_cidr_block = true

  tags = {
    Name = %[1]q
  }
}

resource "aws_subnet" "test" {
  count = 2

  vpc_id            = aws_vpc.test.id
  cidr_block        = cidrsubnet(aws_vpc.test.cidr_block, 8, count.index)
  availability_zone = data.aws_availability_zones.available.names[count.index]
  ipv6_cidr_block   = cidrsubnet(aws_vpc.test.ipv6_cidr_block, 8, count.index)

  tags = {
    Name = %[1]q
  }
}

resource "aws_lb" "test" {
  load_balancer_type = "network"
  name               = %[1]q

  subnets = aws_subnet.test[*].id

  internal                   = true
  idle_timeout               = 60
  enable_deletion_protection = false

  ip_address_type = "dualstack"

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccVPCEndpointServiceConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), `
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn
}
`)
}

func testAccVPCEndpointServiceConfig_crossRegion(rName string, primaryRegion, altRegion string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), fmt.Sprintf(`
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn
  supported_regions          = [%[1]q,%[2]q]
}
`, primaryRegion, altRegion))
}

func testAccVPCEndpointServiceConfig_gatewayLoadBalancerARNs(rName string, count int) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 1), fmt.Sprintf(`
resource "aws_lb" "test" {
  count = %[2]d

  load_balancer_type = "gateway"
  name               = "%[1]s-${count.index}"

  subnet_mapping {
    subnet_id = aws_subnet.test[0].id
  }
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  gateway_load_balancer_arns = aws_lb.test[*].arn

  tags = {
    Name = %[1]q
  }
}
`, rName, count))
}

func testAccVPCEndpointServiceConfig_networkLoadBalancerARNs(rName string, count int) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, count), fmt.Sprintf(`
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccVPCEndpointServiceConfig_supportedIPAddressTypesIPv4(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseSupportedIPAddressTypes(rName), fmt.Sprintf(`
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn
  supported_ip_address_types = ["ipv4"]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccVPCEndpointServiceConfig_supportedIPAddressTypesIPv4AndIPv6(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseSupportedIPAddressTypes(rName), fmt.Sprintf(`
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn
  supported_ip_address_types = ["ipv4", "ipv6"]

  tags = {
    Name = %[1]q
  }
}
`, rName))
}

func testAccVPCEndpointServiceConfig_allowedPrincipals(rName string, count int) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_iam_session_context" "current" {
  arn = data.aws_caller_identity.current.arn
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn

  allowed_principals = (%[2]d == 0 ? [] : [data.aws_iam_session_context.current.issuer_arn])

  tags = {
    Name = %[1]q
  }
}
`, rName, count))
}

func testAccVPCEndpointServiceConfig_tags1(rName, tagKey1, tagValue1 string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), fmt.Sprintf(`
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn

  tags = {
    %[1]q = %[2]q
  }
}
`, tagKey1, tagValue1))
}

func testAccVPCEndpointServiceConfig_tags2(rName, tagKey1, tagValue1, tagKey2, tagValue2 string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), fmt.Sprintf(`
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn

  tags = {
    %[1]q = %[2]q
    %[3]q = %[4]q
  }
}
`, tagKey1, tagValue1, tagKey2, tagValue2))
}

func testAccVPCEndpointServiceConfig_privateDNSName(rName, dnsName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseNetworkLoadBalancer(rName, 1), fmt.Sprintf(`
resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = false
  network_load_balancer_arns = aws_lb.test[*].arn
  private_dns_name           = %[2]q

  tags = {
    Name = %[1]q
  }
}
`, rName, dnsName))
}

func testAccVPCEndpointServiceConfig_baseGatewayLoadBalancer(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 1), fmt.Sprintf(`
resource "aws_lb" "test" {
  load_balancer_type = "gateway"
  name               = %[1]q

  subnet_mapping {
    subnet_id = aws_subnet.test[0].id
  }
}
`, rName))
}

func testAccVPCEndpointServiceConfig_allowedTransitGatewayAttachmentPrincipals(rName, principals string) string {
	return acctest.ConfigCompose(acctest.ConfigAlternateAccountProvider(), testAccVPCEndpointServiceConfig_baseGatewayLoadBalancer(rName), fmt.Sprintf(`
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

data "aws_caller_identity" "alternate" {
  provider = "awsalternate"
}

locals {
  current_root   = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"
  alternate_root = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.alternate.account_id}:root"
}

# Expose the ARNs to the test checks.
data "aws_arn" "current_root" {
  arn = local.current_root
}

data "aws_arn" "alternate_root" {
  arn = local.alternate_root
}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = true
  gateway_load_balancer_arns = [aws_lb.test.arn]

  allowed_principals                            = [local.current_root]
  allowed_transit_gateway_attachment_principals = [%[2]s]

  tags = {
    Name = %[1]q
  }
}
`, rName, principals))
}

func testAccVPCEndpointServiceConfig_allowedTransitGatewayAttachmentPrincipalsStandalone(rName string) string {
	return acctest.ConfigCompose(testAccVPCEndpointServiceConfig_baseGatewayLoadBalancer(rName), fmt.Sprintf(`
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}

resource "aws_vpc_endpoint_service" "test" {
  acceptance_required        = true
  gateway_load_balancer_arns = [aws_lb.test.arn]
  allowed_principals         = ["arn:${data.aws_partition.current.partition}:iam::123456789012:root"]

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpc_endpoint_service_allowed_principal" "test" {
  vpc_endpoint_service_id = aws_vpc_endpoint_service.test.id
  principal_arn           = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"
  permission_type         = "transit-gateway-attachment"
}
`, rName))
}
