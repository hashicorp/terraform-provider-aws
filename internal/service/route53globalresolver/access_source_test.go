// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53globalresolver/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfroute53globalresolver "github.com/hashicorp/terraform-provider-aws/internal/service/route53globalresolver"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccAccessSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetAccessSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_source.test"
	dnsViewResourceName := "aws_route53globalresolver_dns_view.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessSourceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv4)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.GlobalARNRegexp("route53globalresolver", regexache.MustCompile(`access-source/as-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cidr"), knownvalue.StringExact("198.51.100.0/24")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("core_network_endpoint_id"), knownvalue.Null()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("dns_view_id"), dnsViewResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv4)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrProtocol), tfknownvalue.StringExact(awstypes.DnsProtocolDo53)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("segment"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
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

func testAccAccessSource_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetAccessSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_source.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessSourceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfroute53globalresolver.ResourceAccessSource, resourceName),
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

// Configuration errors, caught before any API call.
func testAccAccessSource_validation(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  cidr     = "198.51.100.0/24"
  protocol = "DO53"
  segment  = "test"

  core_network_endpoint_id = "cne-1234567890abcdef"
`),
				ExpectError: regexache.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config:      testAccAccessSourceConfig_arguments(rName, `protocol = "DO53"`),
				ExpectError: regexache.MustCompile(`Missing Attribute Configuration`),
			},
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  protocol = "DO53"
  segment  = "test"
`),
				ExpectError: regexache.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  protocol        = "DO53"
  segment         = "test"
  ip_address_type = "IPV4"

  core_network_endpoint_id = "cne-1234567890abcdef"
`),
				ExpectError: regexache.MustCompile(`"ip_address_type" must be "NONE" or omitted`),
			},
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  cidr            = "3fff::/48"
  protocol        = "DO53"
  ip_address_type = "IPV4"
`),
				ExpectError: regexache.MustCompile(`"ip_address_type" must match the address family`),
			},
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  cidr            = "198.51.100.0/24"
  protocol        = "DO53"
  ip_address_type = "NONE"
`),
				ExpectError: regexache.MustCompile(`"ip_address_type" must match the address family`),
			},
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  cidr     = "198.51.100.1/24"
  protocol = "DO53"
`),
				ExpectError: regexache.MustCompile(`Invalid CIDR Block Value`),
			},
		},
	})
}

func testAccAccessSource_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetAccessSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_source.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  cidr     = "198.51.100.0/24"
  protocol = "DO53"
  name     = "access source 1"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cidr"), knownvalue.StringExact("198.51.100.0/24")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact("access source 1")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrProtocol), tfknownvalue.StringExact(awstypes.DnsProtocolDo53)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAccessSourceConfig_arguments(rName, `
  cidr     = "203.0.113.0/24"
  protocol = "DOH"
  name     = "access source 2"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cidr"), knownvalue.StringExact("203.0.113.0/24")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv4)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact("access source 2")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrProtocol), tfknownvalue.StringExact(awstypes.DnsProtocolDoh)),
				},
			},
			{
				// The API cannot clear a name.
				Config: testAccAccessSourceConfig_arguments(rName, `
  cidr     = "203.0.113.0/24"
  protocol = "DOT"
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrProtocol), tfknownvalue.StringExact(awstypes.DnsProtocolDot)),
				},
			},
		},
	})
}

func testAccAccessSource_dnsViewForceNew(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 route53globalresolver.GetAccessSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_source.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessSourceConfig_dnsView(rName, "test"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("dns_view_id"), "aws_route53globalresolver_dns_view.test", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				// The API cannot move an access source to another DNS view.
				Config: testAccAccessSourceConfig_dnsView(rName, "test2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v2),
					testAccCheckAccessSourceRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("dns_view_id"), "aws_route53globalresolver_dns_view.test2", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
		},
	})
}

func testAccAccessSource_ipv6(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2, v3 route53globalresolver.GetAccessSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_source.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// An IPv6 access source needs a dual-stack global resolver; the quota is one /48 block of IPv6 access sources per global resolver.
				Config: testAccAccessSourceConfig_dualStack(rName, "3fff::/48"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v1),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv6)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cidr"), knownvalue.StringExact("3fff::/48")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv6)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Switching the address family is an in-place update.
				Config: testAccAccessSourceConfig_dualStack(rName, "198.51.100.0/24"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v2),
					testAccCheckAccessSourceNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv4)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cidr"), knownvalue.StringExact("198.51.100.0/24")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv4)),
				},
			},
			{
				Config: testAccAccessSourceConfig_dualStack(rName, "3fff::/48"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v3),
					testAccCheckAccessSourceNotRecreated(&v2, &v3),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv6)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cidr"), knownvalue.StringExact("3fff::/48")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeIpv6)),
				},
			},
		},
	})
}

// One core network endpoint lifecycle (about 35 minutes) covers the Cloud WAN segment cases.
func testAccAccessSource_coreNetworkSegment(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2, v3, v4, v5 route53globalresolver.GetAccessSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_access_source.test"
	coreNetworkEndpointResourceName := "aws_route53globalresolver_core_network_endpoint.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAccessSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAccessSourceConfig_coreNetworkCIDR(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v1),
				),
			},
			{
				// Switching from a CIDR block to a segment replaces the access source.
				Config: testAccAccessSourceConfig_coreNetworkSegment(rName, "test", awstypes.DnsProtocolDo53),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v2),
					testAccCheckAccessSourceRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeNone)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cidr"), knownvalue.Null()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("core_network_endpoint_id"), coreNetworkEndpointResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddressType), tfknownvalue.StringExact(awstypes.IpAddressTypeNone)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("segment"), knownvalue.StringExact("test")),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccAccessSourceConfig_coreNetworkSegment(rName, "test", awstypes.DnsProtocolDoh),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v3),
					testAccCheckAccessSourceNotRecreated(&v2, &v3),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrProtocol), tfknownvalue.StringExact(awstypes.DnsProtocolDoh)),
				},
			},
			{
				Config: testAccAccessSourceConfig_coreNetworkSegment(rName, "prod", awstypes.DnsProtocolDoh),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v4),
					testAccCheckAccessSourceRecreated(&v3, &v4),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("segment"), knownvalue.StringExact("prod")),
				},
			},
			{
				// "*" selects all segments.
				Config: testAccAccessSourceConfig_coreNetworkSegment(rName, "*", awstypes.DnsProtocolDoh),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAccessSourceExists(ctx, t, resourceName, &v5),
					testAccCheckAccessSourceRecreated(&v4, &v5),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("segment"), knownvalue.StringExact("*")),
				},
			},
		},
	})
}

func testAccCheckAccessSourceDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53globalresolver_access_source" {
				continue
			}

			_, err := tfroute53globalresolver.FindAccessSourceByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Route 53 Global Resolver Access Source %s still exists", rs.Primary.Attributes[names.AttrID])
		}

		return nil
	}
}

func testAccCheckAccessSourceExists(ctx context.Context, t *testing.T, n string, v *route53globalresolver.GetAccessSourceOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		output, err := tfroute53globalresolver.FindAccessSourceByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckAccessSourceRecreated(before, after *route53globalresolver.GetAccessSourceOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Id, *after.Id; before == after {
			return fmt.Errorf("Access Source (%s) not recreated", before)
		}

		return nil
	}
}

func testAccCheckAccessSourceNotRecreated(before, after *route53globalresolver.GetAccessSourceOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Id, *after.Id; before != after {
			return fmt.Errorf("Access Source (%s) recreated as %s", before, after)
		}

		return nil
	}
}

func testAccAccessSourceConfig_base(rName string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name    = %[1]q
  regions = [%[2]q, %[3]q]
}

resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = %[1]q
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccAccessSourceConfig_basic(rName string) string {
	return testAccAccessSourceConfig_arguments(rName, `
  cidr     = "198.51.100.0/24"
  protocol = "DO53"
`)
}

func testAccAccessSourceConfig_arguments(rName, arguments string) string {
	return acctest.ConfigCompose(testAccAccessSourceConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_access_source" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
%[1]s
}
`, arguments))
}

func testAccAccessSourceConfig_dnsView(rName, dnsView string) string {
	return acctest.ConfigCompose(testAccAccessSourceConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_dns_view" "test2" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = "%[1]s-2"
}

resource "aws_route53globalresolver_access_source" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.%[2]s.id
  cidr        = "198.51.100.0/24"
  protocol    = "DO53"
}
`, rName, dnsView))
}

func testAccAccessSourceConfig_dualStack(rName, cidr string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name            = %[1]q
  regions         = [%[2]q, %[3]q]
  ip_address_type = "DUAL_STACK"
}

resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = %[1]q
}

resource "aws_route53globalresolver_access_source" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
  cidr        = %[4]q
  protocol    = "DO53"
}
`, rName, acctest.Region(), acctest.AlternateRegion(), cidr)
}

func testAccAccessSourceConfig_coreNetworkBase(rName string) string {
	return acctest.ConfigCompose(testAccAccessSourceConfig_base(rName), fmt.Sprintf(`
resource "aws_networkmanager_global_network" "test" {}

data "aws_networkmanager_core_network_policy_document" "test" {
  version = "2025.11"

  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[1]q
    }

    edge_locations {
      location = %[2]q
    }
  }

  segments {
    name = "test"
  }

  segments {
    name = "prod"
  }
}

resource "aws_networkmanager_core_network" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

resource "aws_networkmanager_core_network_policy_attachment" "test" {
  core_network_id = aws_networkmanager_core_network.test.id
  policy_document = data.aws_networkmanager_core_network_policy_document.test.json
}

resource "aws_route53globalresolver_core_network_endpoint" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  core_network_arn   = aws_networkmanager_core_network.test.arn

  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }

  depends_on = [aws_networkmanager_core_network_policy_attachment.test]
}
`, acctest.Region(), acctest.AlternateRegion()))
}

func testAccAccessSourceConfig_coreNetworkCIDR(rName string) string {
	return acctest.ConfigCompose(testAccAccessSourceConfig_coreNetworkBase(rName), `
resource "aws_route53globalresolver_access_source" "test" {
  dns_view_id = aws_route53globalresolver_dns_view.test.id
  cidr        = "198.51.100.0/24"
  protocol    = "DO53"
}
`)
}

func testAccAccessSourceConfig_coreNetworkSegment(rName, segment string, protocol awstypes.DnsProtocol) string {
	return acctest.ConfigCompose(testAccAccessSourceConfig_coreNetworkBase(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_access_source" "test" {
  dns_view_id              = aws_route53globalresolver_dns_view.test.id
  core_network_endpoint_id = aws_route53globalresolver_core_network_endpoint.test.id
  segment                  = %[1]q
  protocol                 = %[2]q
}
`, segment, protocol))
}
