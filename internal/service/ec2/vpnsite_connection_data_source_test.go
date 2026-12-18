// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccSiteVPNConnectionDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 65501, 65534)
	dataSourceName := "data.aws_vpn_connection.test"
	resourceName := "aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionDataSourceConfig_byId(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "vpn_connection_id", resourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(dataSourceName, "customer_gateway_id", resourceName, "customer_gateway_id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "vpn_gateway_id", resourceName, "vpn_gateway_id"),
					resource.TestCheckResourceAttrPair(dataSourceName, names.AttrType, resourceName, names.AttrType),
					resource.TestCheckResourceAttrSet(dataSourceName, names.AttrState),
					resource.TestCheckResourceAttrSet(dataSourceName, "customer_gateway_configuration"),
					resource.TestCheckResourceAttrSet(dataSourceName, "category"),
					resource.TestCheckResourceAttr(dataSourceName, "routes.#", "0"),
					resource.TestCheckResourceAttr(dataSourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(dataSourceName, "tags.Name", rName),
					resource.TestCheckResourceAttr(dataSourceName, "vgw_telemetries.#", "2"),
					resource.TestCheckResourceAttr(dataSourceName, "tunnel_options.#", "2"),
					resource.TestCheckResourceAttrSet(dataSourceName, "tunnel_options.0.outside_ip_address"),
					resource.TestCheckResourceAttrSet(dataSourceName, "tunnel_options.0.tunnel_inside_cidr"),
					resource.TestCheckNoResourceAttr(dataSourceName, "tunnel_options.0.pre_shared_key"),
				),
			},
		},
	})
}

func TestAccSiteVPNConnectionDataSource_tunnelOptions(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 65501, 65534)
	dataSourceName := "data.aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionDataSourceConfig_tunnelOptions(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "tunnel_options.#", "2"),
					// Both tunnels share one configuration, so assertions don't depend on tunnel order.
					testAccCheckVPNConnectionDataSourceTunnelOption(dataSourceName, 0),
					testAccCheckVPNConnectionDataSourceTunnelOption(dataSourceName, 1),
				),
			},
		},
	})
}

func testAccCheckVPNConnectionDataSourceTunnelOption(dataSourceName string, index int) resource.TestCheckFunc {
	prefix := fmt.Sprintf("tunnel_options.%d.", index)

	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(dataSourceName, prefix+"dpd_timeout_action", "restart"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"dpd_timeout_seconds", "40"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"ike_versions.#", "1"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"ike_versions.0", "ikev2"),
		resource.TestCheckResourceAttrSet(dataSourceName, prefix+"outside_ip_address"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_additional_key_exchange.#", "0"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_dh_group_numbers.#", "1"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_dh_group_numbers.0", "20"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_encryption_algorithms.#", "1"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_encryption_algorithms.0", "AES256-GCM-16"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_integrity_algorithms.#", "1"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_integrity_algorithms.0", "SHA2-384"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase1_lifetime_seconds", "14400"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_additional_key_exchange.#", "0"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_dh_group_numbers.#", "1"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_dh_group_numbers.0", "20"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_encryption_algorithms.#", "1"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_encryption_algorithms.0", "AES256-GCM-16"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_integrity_algorithms.#", "1"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_integrity_algorithms.0", "SHA2-384"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"phase2_lifetime_seconds", "1800"),
		resource.TestCheckNoResourceAttr(dataSourceName, prefix+"pre_shared_key"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"rekey_fuzz_percentage", "90"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"rekey_margin_time_seconds", "360"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"replay_window_size", "512"),
		resource.TestCheckResourceAttr(dataSourceName, prefix+"startup_action", "add"),
		resource.TestCheckResourceAttrSet(dataSourceName, prefix+"tunnel_inside_cidr"),
	)
}

func TestAccSiteVPNConnectionDataSource_byFilter(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 65501, 65534)
	dataSourceName := "data.aws_vpn_connection.test"
	resourceName := "aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionDataSourceConfig_byFilter(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "vpn_connection_id", resourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(dataSourceName, "customer_gateway_id", resourceName, "customer_gateway_id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "vpn_gateway_id", resourceName, "vpn_gateway_id"),
					resource.TestCheckResourceAttrPair(dataSourceName, names.AttrType, resourceName, names.AttrType),
					resource.TestCheckResourceAttrSet(dataSourceName, names.AttrState),
					resource.TestCheckResourceAttrSet(dataSourceName, "customer_gateway_configuration"),
				),
			},
		},
	})
}

func TestAccSiteVPNConnectionDataSource_nonExistentId(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccVPNConnectionDataSourceConfig_nonExistentId(),
				ExpectError: regexache.MustCompile(`couldn't find resource`),
			},
		},
	})
}

func TestAccSiteVPNConnectionDataSource_noInput(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccVPNConnectionDataSourceConfig_noInput(),
				ExpectError: regexache.MustCompile(`Missing Attribute Configuration`),
			},
		},
	})
}

func testAccVPNConnectionDataSourceConfigBase(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_vpn_gateway" "test" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_customer_gateway" "test" {
  bgp_asn    = %[2]d
  ip_address = "178.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionDataSourceConfig_byId(rName string, rBgpAsn int) string {
	return acctest.ConfigCompose(
		testAccVPNConnectionDataSourceConfigBase(rName, rBgpAsn),
		`
data "aws_vpn_connection" "test" {
  vpn_connection_id = aws_vpn_connection.test.id
}
`)
}

func testAccVPNConnectionDataSourceConfig_tunnelOptions(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_vpn_gateway" "test" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_customer_gateway" "test" {
  bgp_asn    = %[2]d
  ip_address = "178.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_dpd_timeout_action           = "restart"
  tunnel1_dpd_timeout_seconds          = 40
  tunnel1_ike_versions                 = ["ikev2"]
  tunnel1_phase1_dh_group_numbers      = [20]
  tunnel1_phase1_encryption_algorithms = ["AES256-GCM-16"]
  tunnel1_phase1_integrity_algorithms  = ["SHA2-384"]
  tunnel1_phase1_lifetime_seconds      = 14400
  tunnel1_phase2_dh_group_numbers      = [20]
  tunnel1_phase2_encryption_algorithms = ["AES256-GCM-16"]
  tunnel1_phase2_integrity_algorithms  = ["SHA2-384"]
  tunnel1_phase2_lifetime_seconds      = 1800
  tunnel1_rekey_fuzz_percentage        = 90
  tunnel1_rekey_margin_time_seconds    = 360
  tunnel1_replay_window_size           = 512
  tunnel1_startup_action               = "add"

  tunnel2_dpd_timeout_action           = "restart"
  tunnel2_dpd_timeout_seconds          = 40
  tunnel2_ike_versions                 = ["ikev2"]
  tunnel2_phase1_dh_group_numbers      = [20]
  tunnel2_phase1_encryption_algorithms = ["AES256-GCM-16"]
  tunnel2_phase1_integrity_algorithms  = ["SHA2-384"]
  tunnel2_phase1_lifetime_seconds      = 14400
  tunnel2_phase2_dh_group_numbers      = [20]
  tunnel2_phase2_encryption_algorithms = ["AES256-GCM-16"]
  tunnel2_phase2_integrity_algorithms  = ["SHA2-384"]
  tunnel2_phase2_lifetime_seconds      = 1800
  tunnel2_rekey_fuzz_percentage        = 90
  tunnel2_rekey_margin_time_seconds    = 360
  tunnel2_replay_window_size           = 512
  tunnel2_startup_action               = "add"

  tags = {
    Name = %[1]q
  }
}

data "aws_vpn_connection" "test" {
  vpn_connection_id = aws_vpn_connection.test.id
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionDataSourceConfig_byFilter(rName string, rBgpAsn int) string {
	return acctest.ConfigCompose(
		testAccVPNConnectionDataSourceConfigBase(rName, rBgpAsn),
		`
data "aws_vpn_connection" "test" {
  filter {
    name   = "customer-gateway-id"
    values = [aws_customer_gateway.test.id]
  }

  filter {
    name   = "vpn-gateway-id"
    values = [aws_vpn_gateway.test.id]
  }

  depends_on = [aws_vpn_connection.test]
}
`)
}

func testAccVPNConnectionDataSourceConfig_nonExistentId() string {
	return `
data "aws_vpn_connection" "test" {
  vpn_connection_id = "vpn-12345678901234567"
}
`
}

func testAccVPNConnectionDataSourceConfig_noInput() string {
	return `
data "aws_vpn_connection" "test" {
  # No vpn_connection_id or filter specified
}
`
}
