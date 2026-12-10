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

func testAccCoreNetworkEndpoint_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetCoreNetworkEndpointOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_core_network_endpoint.test"
	coreNetworkResourceName := "aws_networkmanager_core_network.test"
	globalResolverResourceName := "aws_route53globalresolver_global_resolver.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCoreNetworkEndpointDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCoreNetworkEndpointConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.GlobalARNRegexp("route53globalresolver", regexache.MustCompile(`core-network-endpoint/cne-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("available_regions"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact(acctest.Region()),
						knownvalue.StringExact(acctest.AlternateRegion()),
					})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("core_network_arn"), coreNetworkResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("global_resolver_id"), globalResolverResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddress), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"dns_label":       knownvalue.StringExact("dns1"),
							names.AttrDNSName: knownvalue.StringRegexp(regexache.MustCompile(`^dns1-cne-[0-9a-f]+\.`)),
							"ipv4_address":    knownvalue.StringExact("10.255.0.53"),
							"ipv6_address":    knownvalue.Null(),
							"region_scope":    tfknownvalue.StringExact(awstypes.RegionScopeTypeAll),
							"regions":         knownvalue.Null(),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.Null()),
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

func testAccCoreNetworkEndpoint_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetCoreNetworkEndpointOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_core_network_endpoint.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCoreNetworkEndpointDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCoreNetworkEndpointConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfroute53globalresolver.ResourceCoreNetworkEndpoint, resourceName),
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

func testAccCoreNetworkEndpoint_ipAddresses(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetCoreNetworkEndpointOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_core_network_endpoint.test"
	regions := fmt.Sprintf("[%q, %q]", acctest.Region(), acctest.AlternateRegion())

	ipA := `
  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }
`
	ipB := `
  ip_address {
    ipv4_address = "10.255.0.54"
    dns_label    = "dns2"
    region_scope = "ALL"
  }
`
	ipBRegional := fmt.Sprintf(`
  ip_address {
    ipv4_address = "10.255.0.54"
    dns_label    = "dns2"
    region_scope = "REGIONAL"
    regions      = %[1]s
  }
`, regions)
	ipBNewLabel := fmt.Sprintf(`
  ip_address {
    ipv4_address = "10.255.0.54"
    dns_label    = "dns2b"
    region_scope = "REGIONAL"
    regions      = %[1]s
  }
`, regions)
	ipC := `
  ip_address {
    ipv6_address = "fd00::53"
    dns_label    = "dns3"
    region_scope = "ALL"
  }
`

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCoreNetworkEndpointDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Configuration errors, caught before any API call.
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, `
  ip_address {
    ipv4_address = "10.255.0.53"
    ipv6_address = "fd00::53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }
`),
				ExpectError: regexache.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, fmt.Sprintf(`
  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
    regions      = %[1]s
  }
`, regions)),
				ExpectError: regexache.MustCompile(`"regions" must not be set`),
			},
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, `
  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "REGIONAL"
  }
`),
				ExpectError: regexache.MustCompile(`"regions" must be set`),
			},
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, ipA+`
  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns9"
    region_scope = "ALL"
  }
`),
				ExpectError: regexache.MustCompile(`Duplicate IP Address`),
			},
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, `
  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "DNS1"
    region_scope = "ALL"
  }
`),
				ExpectError: regexache.MustCompile(`must not contain uppercase letters`),
			},
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, ipA),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddress), knownvalue.SetSizeExact(1)),
				},
			},
			// Add an IPv4 and an IPv6 address.
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, ipA+ipB+ipC),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddress), knownvalue.SetExact([]knownvalue.Check{
						testAccCoreNetworkEndpointIPAddressCheck("10.255.0.53", "", "dns1", awstypes.RegionScopeTypeAll, nil),
						testAccCoreNetworkEndpointIPAddressCheck("10.255.0.54", "", "dns2", awstypes.RegionScopeTypeAll, nil),
						testAccCoreNetworkEndpointIPAddressCheck("", "fd00::53", "dns3", awstypes.RegionScopeTypeAll, nil),
					})),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Narrow one address to specific Regions.
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, ipA+ipBRegional+ipC),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddress), knownvalue.SetExact([]knownvalue.Check{
						testAccCoreNetworkEndpointIPAddressCheck("10.255.0.53", "", "dns1", awstypes.RegionScopeTypeAll, nil),
						testAccCoreNetworkEndpointIPAddressCheck("10.255.0.54", "", "dns2", awstypes.RegionScopeTypeRegional, []string{acctest.Region(), acctest.AlternateRegion()}),
						testAccCoreNetworkEndpointIPAddressCheck("", "fd00::53", "dns3", awstypes.RegionScopeTypeAll, nil),
					})),
				},
			},
			// The DNS label of an existing address cannot change.
			{
				Config:      testAccCoreNetworkEndpointConfig_ipAddresses(rName, ipA+ipBNewLabel+ipC),
				ExpectError: regexache.MustCompile(`DNS label of IP address 10.255.0.54 cannot be changed`),
			},
			// Remove an address.
			{
				Config: testAccCoreNetworkEndpointConfig_ipAddresses(rName, ipBRegional+ipC),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrIPAddress), knownvalue.SetExact([]knownvalue.Check{
						testAccCoreNetworkEndpointIPAddressCheck("10.255.0.54", "", "dns2", awstypes.RegionScopeTypeRegional, []string{acctest.Region(), acctest.AlternateRegion()}),
						testAccCoreNetworkEndpointIPAddressCheck("", "fd00::53", "dns3", awstypes.RegionScopeTypeAll, nil),
					})),
				},
			},
		},
	})
}

func testAccCoreNetworkEndpoint_name(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2, v3 route53globalresolver.GetCoreNetworkEndpointOutput
	rName1 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rName2 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_core_network_endpoint.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCoreNetworkEndpointDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCoreNetworkEndpointConfig_name(rName1, rName1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName1)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCoreNetworkEndpointConfig_name(rName1, rName2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v2),
					testAccCheckCoreNetworkEndpointNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName2)),
				},
			},
			// The API cannot clear a name.
			{
				Config: testAccCoreNetworkEndpointConfig_basic(rName1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v3),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.Null()),
				},
			},
		},
	})
}

func testAccCoreNetworkEndpoint_tags(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetCoreNetworkEndpointOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_core_network_endpoint.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCoreNetworkEndpointDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCoreNetworkEndpointConfig_tags1(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
					})),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccCoreNetworkEndpointConfig_tags2(rName, acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1Updated),
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
			{
				Config: testAccCoreNetworkEndpointConfig_tags1(rName, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
		},
	})
}

// A global resolver without public IP addresses, reached only through the core network, with a DNS view.
// Destroy must delete the DNS view, then the endpoint, then the global resolver, and leave the core network
// deletable.
func testAccCoreNetworkEndpoint_privateAccessOnly(t *testing.T) {
	ctx := acctest.Context(t)
	var v route53globalresolver.GetCoreNetworkEndpointOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_route53globalresolver_core_network_endpoint.test"
	dnsViewResourceName := "aws_route53globalresolver_dns_view.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			testAccCheckCoreNetworkEndpointDestroy(ctx, t),
			testAccCheckDNSViewDestroy(ctx, t),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccCoreNetworkEndpointConfig_privateAccessOnly(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCoreNetworkEndpointExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dnsViewResourceName, tfjsonpath.New(names.AttrEnabled), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("aws_route53globalresolver_global_resolver.test", tfjsonpath.New("public_ip_status"), tfknownvalue.StringExact(awstypes.PublicIpStatusDisabledReleased)),
				},
			},
		},
	})
}

func testAccCoreNetworkEndpointIPAddressCheck(ipv4, ipv6, dnsLabel string, regionScope awstypes.RegionScopeType, regions []string) knownvalue.Check {
	stringOrNull := func(s string) knownvalue.Check {
		if s == "" {
			return knownvalue.Null()
		}
		return knownvalue.StringExact(s)
	}

	var regionsCheck knownvalue.Check = knownvalue.Null()
	if len(regions) > 0 {
		var checks []knownvalue.Check
		for _, r := range regions {
			checks = append(checks, knownvalue.StringExact(r))
		}
		regionsCheck = knownvalue.SetExact(checks)
	}

	return knownvalue.ObjectExact(map[string]knownvalue.Check{
		"dns_label":       knownvalue.StringExact(dnsLabel),
		names.AttrDNSName: knownvalue.StringRegexp(regexache.MustCompile(`^` + dnsLabel + `-cne-[0-9a-f]+\.`)),
		"ipv4_address":    stringOrNull(ipv4),
		"ipv6_address":    stringOrNull(ipv6),
		"region_scope":    tfknownvalue.StringExact(regionScope),
		"regions":         regionsCheck,
	})
}

func testAccCheckCoreNetworkEndpointDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_route53globalresolver_core_network_endpoint" {
				continue
			}

			_, err := tfroute53globalresolver.FindCoreNetworkEndpointByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Route 53 Global Resolver Core Network Endpoint %s still exists", rs.Primary.Attributes[names.AttrID])
		}

		return nil
	}
}

func testAccCheckCoreNetworkEndpointExists(ctx context.Context, t *testing.T, n string, v *route53globalresolver.GetCoreNetworkEndpointOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

		output, err := tfroute53globalresolver.FindCoreNetworkEndpointByID(ctx, conn, rs.Primary.Attributes[names.AttrID])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckCoreNetworkEndpointNotRecreated(before, after *route53globalresolver.GetCoreNetworkEndpointOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Id, *after.Id; before != after {
			return fmt.Errorf("Route 53 Global Resolver Core Network Endpoint (%s) recreated as %s", before, after)
		}

		return nil
	}
}

func testAccCoreNetworkEndpointConfig_base(rName string) string {
	return fmt.Sprintf(`
resource "aws_route53globalresolver_global_resolver" "test" {
  name             = %[1]q
  regions          = [%[2]q, %[3]q]
  public_ip_status = "DISABLED_RELEASED"
}

resource "aws_networkmanager_global_network" "test" {}

data "aws_networkmanager_core_network_policy_document" "test" {
  version = "2025.11"

  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[2]q
    }

    edge_locations {
      location = %[3]q
    }
  }

  segments {
    name = "test"
  }
}

resource "aws_networkmanager_core_network" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

resource "aws_networkmanager_core_network_policy_attachment" "test" {
  core_network_id = aws_networkmanager_core_network.test.id
  policy_document = data.aws_networkmanager_core_network_policy_document.test.json
}
`, rName, acctest.Region(), acctest.AlternateRegion())
}

func testAccCoreNetworkEndpointConfig_basic(rName string) string {
	return testAccCoreNetworkEndpointConfig_ipAddresses(rName, `
  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }
`)
}

func testAccCoreNetworkEndpointConfig_ipAddresses(rName, ipAddresses string) string {
	return acctest.ConfigCompose(testAccCoreNetworkEndpointConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_core_network_endpoint" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  core_network_arn   = aws_networkmanager_core_network.test.arn
%[1]s
  depends_on = [aws_networkmanager_core_network_policy_attachment.test]
}
`, ipAddresses))
}

func testAccCoreNetworkEndpointConfig_name(rName, name string) string {
	return acctest.ConfigCompose(testAccCoreNetworkEndpointConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_core_network_endpoint" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  core_network_arn   = aws_networkmanager_core_network.test.arn
  name               = %[1]q

  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }

  depends_on = [aws_networkmanager_core_network_policy_attachment.test]
}
`, name))
}

func testAccCoreNetworkEndpointConfig_tags1(rName, tagKey1, tagValue1 string) string {
	return acctest.ConfigCompose(testAccCoreNetworkEndpointConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_core_network_endpoint" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  core_network_arn   = aws_networkmanager_core_network.test.arn

  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }

  tags = {
    %[1]q = %[2]q
  }

  depends_on = [aws_networkmanager_core_network_policy_attachment.test]
}
`, tagKey1, tagValue1))
}

func testAccCoreNetworkEndpointConfig_tags2(rName, tagKey1, tagValue1, tagKey2, tagValue2 string) string {
	return acctest.ConfigCompose(testAccCoreNetworkEndpointConfig_base(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_core_network_endpoint" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  core_network_arn   = aws_networkmanager_core_network.test.arn

  ip_address {
    ipv4_address = "10.255.0.53"
    dns_label    = "dns1"
    region_scope = "ALL"
  }

  tags = {
    %[1]q = %[2]q
    %[3]q = %[4]q
  }

  depends_on = [aws_networkmanager_core_network_policy_attachment.test]
}
`, tagKey1, tagValue1, tagKey2, tagValue2))
}

func testAccCoreNetworkEndpointConfig_privateAccessOnly(rName string) string {
	return acctest.ConfigCompose(testAccCoreNetworkEndpointConfig_basic(rName), fmt.Sprintf(`
resource "aws_route53globalresolver_dns_view" "test" {
  global_resolver_id = aws_route53globalresolver_global_resolver.test.id
  name               = %[1]q

  # A global resolver without public IP addresses accepts a DNS view only once it has a core network endpoint,
  # and the endpoint can only be deleted once the DNS view is gone.
  depends_on = [aws_route53globalresolver_core_network_endpoint.test]
}
`, rName))
}
