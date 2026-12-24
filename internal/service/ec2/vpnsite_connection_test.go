// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

type TunnelOptions struct {
	psk                          string
	tunnelCidr                   string
	dpdTimeoutAction             string
	dpdTimeoutSeconds            int
	enableTunnelLifecycleControl bool
	ikeVersions                  string
	phase1DhGroupNumbers         string
	phase1EncryptionAlgorithms   string
	phase1IntegrityAlgorithms    string
	phase1LifetimeSeconds        int
	phase2DhGroupNumbers         string
	phase2EncryptionAlgorithms   string
	phase2IntegrityAlgorithms    string
	phase2LifetimeSeconds        int
	rekeyFuzzPercentage          int
	rekeyMarginTimeSeconds       int
	replayWindowSize             int
	startupAction                string
}

func TestXmlConfigToTunnelInfo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		Name                  string
		XML                   string
		Tunnel1PreSharedKey   string
		Tunnel1InsideCidr     string
		Tunnel1InsideIpv6Cidr string
		ExpectError           bool
		ExpectTunnelInfo      tfec2.TunnelInfo
	}{
		{
			Name: "outside address sort",
			XML:  testAccVPNTunnelInfoXML,
			ExpectTunnelInfo: tfec2.TunnelInfo{
				Tunnel1Address:          "1.1.1.1",
				Tunnel1BGPASN:           "1111",
				Tunnel1BGPHoldTime:      31,
				Tunnel1CgwInsideAddress: "169.254.11.1",
				Tunnel1PreSharedKey:     "FIRST_KEY",
				Tunnel1VgwInsideAddress: "168.254.11.2",
				Tunnel2Address:          "2.2.2.2",
				Tunnel2BGPASN:           "2222",
				Tunnel2BGPHoldTime:      32,
				Tunnel2CgwInsideAddress: "169.254.12.1",
				Tunnel2PreSharedKey:     "SECOND_KEY",
				Tunnel2VgwInsideAddress: "169.254.12.2",
			},
		},
		{
			Name:                "Tunnel1PreSharedKey",
			XML:                 testAccVPNTunnelInfoXML,
			Tunnel1PreSharedKey: "SECOND_KEY",
			ExpectTunnelInfo: tfec2.TunnelInfo{
				Tunnel1Address:          "2.2.2.2",
				Tunnel1BGPASN:           "2222",
				Tunnel1BGPHoldTime:      32,
				Tunnel1CgwInsideAddress: "169.254.12.1",
				Tunnel1PreSharedKey:     "SECOND_KEY",
				Tunnel1VgwInsideAddress: "169.254.12.2",
				Tunnel2Address:          "1.1.1.1",
				Tunnel2BGPASN:           "1111",
				Tunnel2BGPHoldTime:      31,
				Tunnel2CgwInsideAddress: "169.254.11.1",
				Tunnel2PreSharedKey:     "FIRST_KEY",
				Tunnel2VgwInsideAddress: "168.254.11.2",
			},
		},
		{
			Name:              "Tunnel1InsideCidr",
			XML:               testAccVPNTunnelInfoXML,
			Tunnel1InsideCidr: "169.254.12.0/30",
			ExpectTunnelInfo: tfec2.TunnelInfo{
				Tunnel1Address:          "2.2.2.2",
				Tunnel1BGPASN:           "2222",
				Tunnel1BGPHoldTime:      32,
				Tunnel1CgwInsideAddress: "169.254.12.1",
				Tunnel1PreSharedKey:     "SECOND_KEY",
				Tunnel1VgwInsideAddress: "169.254.12.2",
				Tunnel2Address:          "1.1.1.1",
				Tunnel2BGPASN:           "1111",
				Tunnel2BGPHoldTime:      31,
				Tunnel2CgwInsideAddress: "169.254.11.1",
				Tunnel2PreSharedKey:     "FIRST_KEY",
				Tunnel2VgwInsideAddress: "168.254.11.2",
			},
		},
		// IPv6 logic is equivalent to IPv4, so we can reuse configuration, expected, etc.
		{
			Name:                  "Tunnel1InsideIpv6Cidr",
			XML:                   testAccVPNTunnelInfoXML,
			Tunnel1InsideIpv6Cidr: "169.254.12.1",
			ExpectTunnelInfo: tfec2.TunnelInfo{
				Tunnel1Address:          "2.2.2.2",
				Tunnel1BGPASN:           "2222",
				Tunnel1BGPHoldTime:      32,
				Tunnel1CgwInsideAddress: "169.254.12.1",
				Tunnel1PreSharedKey:     "SECOND_KEY",
				Tunnel1VgwInsideAddress: "169.254.12.2",
				Tunnel2Address:          "1.1.1.1",
				Tunnel2BGPASN:           "1111",
				Tunnel2BGPHoldTime:      31,
				Tunnel2CgwInsideAddress: "169.254.11.1",
				Tunnel2PreSharedKey:     "FIRST_KEY",
				Tunnel2VgwInsideAddress: "168.254.11.2",
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.Name, func(t *testing.T) {
			t.Parallel()

			tunnelInfo, err := tfec2.CustomerGatewayConfigurationToTunnelInfo(testCase.XML, testCase.Tunnel1PreSharedKey, testCase.Tunnel1InsideCidr, testCase.Tunnel1InsideIpv6Cidr)

			if err == nil && testCase.ExpectError {
				t.Fatalf("expected error, got none")
			}

			if err != nil && !testCase.ExpectError {
				t.Fatalf("expected no error, got: %s", err)
			}

			if actual, expected := *tunnelInfo, testCase.ExpectTunnelInfo; !reflect.DeepEqual(actual, expected) { // nosemgrep:ci.prefer-aws-go-sdk-pointer-conversion-assignment
				t.Errorf("expected tfec2.TunnelInfo:\n%+v\n\ngot:\n%+v\n\n", expected, actual)
			}
		})
	}
}

func TestAccSiteVPNConnection_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_basic(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "ec2", regexache.MustCompile(`vpn-connection/vpn-.+`)),
					resource.TestCheckResourceAttr(resourceName, "core_network_arn", ""),
					resource.TestCheckResourceAttr(resourceName, "core_network_attachment_arn", ""),
					resource.TestCheckResourceAttrSet(resourceName, "customer_gateway_configuration"),
					resource.TestCheckResourceAttr(resourceName, "enable_acceleration", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "local_ipv4_network_cidr", "0.0.0.0/0"),
					resource.TestCheckResourceAttr(resourceName, "local_ipv6_network_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "outside_ip_address_type", "PublicIpv4"),
					resource.TestCheckResourceAttr(resourceName, "preshared_key_storage", "Standard"),
					resource.TestCheckResourceAttr(resourceName, "remote_ipv4_network_cidr", "0.0.0.0/0"),
					resource.TestCheckResourceAttr(resourceName, "remote_ipv6_network_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "routes.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "static_routes_only", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrTransitGatewayAttachmentID, ""),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_action", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_ike_versions"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_inside_cidr"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtFalse),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase1_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase1_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase1_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_lifetime_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase2_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase2_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase2_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_lifetime_seconds", "0"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_preshared_key"),
					testAccCheckResourceAttrNotContains(resourceName, "tunnel1_preshared_key", "REDACTED"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_fuzz_percentage", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_margin_time_seconds", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_replay_window_size", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_startup_action", ""),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_vgw_inside_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_action", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_ike_versions"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_inside_cidr"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtFalse),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase1_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase1_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase1_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_lifetime_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase2_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase2_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase2_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_lifetime_seconds", "0"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_preshared_key"),
					testAccCheckResourceAttrNotContains(resourceName, "tunnel2_preshared_key", "REDACTED"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_fuzz_percentage", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_margin_time_seconds", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_replay_window_size", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_startup_action", ""),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_vgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel_inside_ip_version", "ipv4"),
					resource.TestCheckResourceAttr(resourceName, "vgw_telemetry.#", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_withoutTGWorVGW(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_withoutTGWorVGW(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "ec2", regexache.MustCompile(`vpn-connection/vpn-.+`)),
					resource.TestCheckResourceAttr(resourceName, "core_network_arn", ""),
					resource.TestCheckResourceAttr(resourceName, "core_network_attachment_arn", ""),
					resource.TestCheckResourceAttrSet(resourceName, "customer_gateway_configuration"),
					resource.TestCheckResourceAttr(resourceName, "enable_acceleration", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "local_ipv4_network_cidr", "0.0.0.0/0"),
					resource.TestCheckResourceAttr(resourceName, "local_ipv6_network_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "outside_ip_address_type", "PublicIpv4"),
					resource.TestCheckResourceAttr(resourceName, "remote_ipv4_network_cidr", "0.0.0.0/0"),
					resource.TestCheckResourceAttr(resourceName, "remote_ipv6_network_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "routes.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "static_routes_only", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrTransitGatewayAttachmentID, ""),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_action", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_ike_versions"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_inside_cidr"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtFalse),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase1_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase1_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase1_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_lifetime_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase2_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase2_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel1_phase2_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_lifetime_seconds", "0"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_preshared_key"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_fuzz_percentage", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_margin_time_seconds", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_replay_window_size", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_startup_action", ""),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_vgw_inside_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_action", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_ike_versions"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_inside_cidr"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtFalse),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase1_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase1_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase1_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_lifetime_seconds", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase2_dh_group_numbers"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase2_encryption_algorithms"),
					resource.TestCheckNoResourceAttr(resourceName, "tunnel2_phase2_integrity_algorithms"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_lifetime_seconds", "0"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_preshared_key"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_fuzz_percentage", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_margin_time_seconds", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_replay_window_size", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_startup_action", ""),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_vgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel_inside_ip_version", "ipv4"),
					resource.TestCheckResourceAttr(resourceName, "vgw_telemetry.#", "2"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_additionalKeyExchange(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn1, vpn2, vpn3 awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_additionalKeyExchange(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn1),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_additional_key_exchange.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "tunnel1_phase1_additional_key_exchange.*", map[string]string{
						"round":                  "1",
						"requirement":            "optional",
						"key_exchange_methods.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_additional_key_exchange.*.key_exchange_methods.*", "36"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_additional_key_exchange.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "tunnel1_phase2_additional_key_exchange.*", map[string]string{
						"round":                  "1",
						"requirement":            "required",
						"key_exchange_methods.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_additional_key_exchange.*.key_exchange_methods.*", "36"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_additional_key_exchange.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "tunnel2_phase1_additional_key_exchange.*", map[string]string{
						"round":                  "1",
						"requirement":            "optional",
						"key_exchange_methods.#": "2",
					}),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_additional_key_exchange.*.key_exchange_methods.*", "36"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_additional_key_exchange.*.key_exchange_methods.*", "37"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_additional_key_exchange.#", "0"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_additionalKeyExchangeUpdated(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn2),
					testAccCheckVPNConnectionNotRecreated(&vpn1, &vpn2),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_additional_key_exchange.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "tunnel1_phase1_additional_key_exchange.*", map[string]string{
						"round":                  "1",
						"requirement":            "required",
						"key_exchange_methods.#": "2",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "tunnel1_phase1_additional_key_exchange.*", map[string]string{
						"round":                  "2",
						"requirement":            "optional",
						"key_exchange_methods.#": "1",
					}),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_additional_key_exchange.*.key_exchange_methods.*", "35"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_additional_key_exchange.*.key_exchange_methods.*", "37"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_additional_key_exchange.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_additional_key_exchange.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_additional_key_exchange.#", "0"),
				),
			},
			{
				Config: testAccVPNConnectionConfig_additionalKeyExchangeRemoved(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn3),
					testAccCheckVPNConnectionNotRecreated(&vpn2, &vpn3),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_additional_key_exchange.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_additional_key_exchange.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_additional_key_exchange.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_additional_key_exchange.#", "0"),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_cloudWatchLogOptions(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_cloudWatchLogOptions(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttrPair(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.log_group_arn", "aws_cloudwatch_log_group.test", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.log_output_format", names.AttrJSON),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_cloudWatchLogOptionsUpdated(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.log_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttrPair(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.log_group_arn", "aws_cloudwatch_log_group.test", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.log_output_format", "text"),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_cloudWatchLogOptionsBGPLog(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_cloudWatchLogOptionsBGPLog(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.bgp_log_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttrPair(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.bgp_log_group_arn", "aws_cloudwatch_log_group.test", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.bgp_log_output_format", names.AttrJSON),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.bgp_log_enabled", acctest.CtFalse),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_cloudWatchLogOptionsBGPLogUpdated(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_log_options.0.cloudwatch_log_options.0.bgp_log_enabled", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.bgp_log_enabled", acctest.CtTrue),
					resource.TestCheckResourceAttrPair(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.bgp_log_group_arn", "aws_cloudwatch_log_group.test", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_log_options.0.cloudwatch_log_options.0.bgp_log_output_format", "text"),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_transitGatewayID(t *testing.T) {
	ctx := acctest.Context(t)
	var vpn awstypes.VpnConnection
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	transitGatewayResourceName := "aws_ec2_transit_gateway.test"
	resourceName := "aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckTransitGateway(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_transitGateway(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestMatchResourceAttr(resourceName, names.AttrTransitGatewayAttachmentID, regexache.MustCompile(`tgw-attach-.+`)),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTransitGatewayID, transitGatewayResourceName, names.AttrID),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_vpnConcentratorID(t *testing.T) {
	ctx := acctest.Context(t)
	var vpn awstypes.VpnConnection
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	vpnConcentratorResourceName := "aws_vpn_concentrator.test"
	resourceName := "aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_vpnConcentrator(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttrPair(resourceName, "vpn_concentrator_id", vpnConcentratorResourceName, "vpn_concentrator_id"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_tunnel1InsideCIDR(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_tunnel1InsideCIDR(rName, rBgpAsn, "169.254.8.0/30", "169.254.9.0/30"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.8.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.9.0/30"),
				),
			},
			{
				Config: testAccVPNConnectionConfig_tunnel1InsideCIDR(rName, rBgpAsn, "169.254.10.0/30", "169.254.11.0/30"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.10.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.11.0/30"),
				),
			},
			// NOTE: Import does not currently have access to the Terraform configuration,
			//       so proper tunnel ordering is not guaranteed on import. The import
			//       identifier could potentially be updated to accept optional tunnel
			//       configuration information, however the format for this could be
			//       confusing and/or difficult to implement.
		},
	})
}

func TestAccSiteVPNConnection_tunnel1InsideIPv6CIDR(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccVPNConnectionConfig_tunnel1InsideIPv6CIDR(rName, rBgpAsn, "fd00:2001:db8::1:0/125", "fd00:2001:db8::2:0/125"),
				ExpectError: regexache.MustCompile(`expected "\w+" to contain a network Value with between 126 and 126 significant bits`),
			},
			{
				Config:      testAccVPNConnectionConfig_tunnel1InsideIPv6CIDR(rName, rBgpAsn, "fcff:2001:db8:2:2d1:81ff:fe41:d200/126", "fcff:2001:db8:2:2d1:81ff:fe41:0/126"),
				ExpectError: regexache.MustCompile(`must be within fd00::/8`),
			},
			{
				Config: testAccVPNConnectionConfig_tunnel1InsideIPv6CIDR(rName, rBgpAsn, "fd00:2001:db8:2:2d1:81ff:fe41:d200/126", "fdff:2001:db8:2:2d1:81ff:fe41:d204/126"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", "fd00:2001:db8:2:2d1:81ff:fe41:d200/126"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", "fdff:2001:db8:2:2d1:81ff:fe41:d204/126"),
				),
			},
			{
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Config: testAccVPNConnectionConfig_tunnel1InsideIPv6CIDR(rName, rBgpAsn, "fd00:2001:db8:2:2d1:81ff:fe41:d208/126", "fdff:2001:db8:2:2d1:81ff:fe41:d20c/126"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", "fd00:2001:db8:2:2d1:81ff:fe41:d208/126"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", "fdff:2001:db8:2:2d1:81ff:fe41:d20c/126"),
				),
			},
			// NOTE: Import does not currently have access to the Terraform configuration,
			//       so proper tunnel ordering is not guaranteed on import. The import
			//       identifier could potentially be updated to accept optional tunnel
			//       configuration information, however the format for this could be
			//       confusing and/or difficult to implement.
		},
	})
}

func TestAccSiteVPNConnection_tunnel1PreSharedKey(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_tunnel1PresharedKey(rName, rBgpAsn, "tunnel1presharedkey", "tunnel2presharedkey"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_preshared_key", "tunnel1presharedkey"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_preshared_key", "tunnel2presharedkey"),
				),
			},
			// NOTE: Import does not currently have access to the Terraform configuration,
			//       so proper tunnel ordering is not guaranteed on import. The import
			//       identifier could potentially be updated to accept optional tunnel
			//       configuration information, however the format for this could be
			//       confusing and/or difficult to implement.
		},
	})
}

func TestAccSiteVPNConnection_tunnelOptions(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	badCidrRangeErr := regexache.MustCompile(`expected \w+ to not be any of \[[\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\/30\s?]+\]`)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	tunnel1 := TunnelOptions{
		psk:                          "12345678",
		tunnelCidr:                   "169.254.8.0/30",
		dpdTimeoutAction:             "clear",
		dpdTimeoutSeconds:            30,
		enableTunnelLifecycleControl: false,
		ikeVersions:                  "\"ikev1\", \"ikev2\"",
		phase1DhGroupNumbers:         "2, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24",
		phase1EncryptionAlgorithms:   "\"AES128\", \"AES256\", \"AES128-GCM-16\", \"AES256-GCM-16\"",
		phase1IntegrityAlgorithms:    "\"SHA1\", \"SHA2-256\", \"SHA2-384\", \"SHA2-512\"",
		phase1LifetimeSeconds:        28800,
		phase2DhGroupNumbers:         "2, 5, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24",
		phase2EncryptionAlgorithms:   "\"AES128\", \"AES256\", \"AES128-GCM-16\", \"AES256-GCM-16\"",
		phase2IntegrityAlgorithms:    "\"SHA1\", \"SHA2-256\", \"SHA2-384\", \"SHA2-512\"",
		phase2LifetimeSeconds:        3600,
		rekeyFuzzPercentage:          100,
		rekeyMarginTimeSeconds:       540,
		replayWindowSize:             1024,
		startupAction:                "add",
	}

	tunnel2 := TunnelOptions{
		psk:                          "abcdefgh",
		tunnelCidr:                   "169.254.9.0/30",
		dpdTimeoutAction:             "clear",
		dpdTimeoutSeconds:            30,
		enableTunnelLifecycleControl: false,
		ikeVersions:                  "\"ikev1\", \"ikev2\"",
		phase1DhGroupNumbers:         "2, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24",
		phase1EncryptionAlgorithms:   "\"AES128\", \"AES256\", \"AES128-GCM-16\", \"AES256-GCM-16\"",
		phase1IntegrityAlgorithms:    "\"SHA1\", \"SHA2-256\", \"SHA2-384\", \"SHA2-512\"",
		phase1LifetimeSeconds:        28800,
		phase2DhGroupNumbers:         "2, 5, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24",
		phase2EncryptionAlgorithms:   "\"AES128\", \"AES256\", \"AES128-GCM-16\", \"AES256-GCM-16\"",
		phase2IntegrityAlgorithms:    "\"SHA1\", \"SHA2-256\", \"SHA2-384\", \"SHA2-512\"",
		phase2LifetimeSeconds:        3600,
		rekeyFuzzPercentage:          100,
		rekeyMarginTimeSeconds:       540,
		replayWindowSize:             1024,
		startupAction:                "add",
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "not-a-cidr"),
				ExpectError: regexache.MustCompile(`invalid CIDR address: not-a-cidr`),
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.254.0/31"),
				ExpectError: regexache.MustCompile(`expected "\w+" to contain a network Value with between 30 and 30 significant bits`),
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "172.16.0.0/30"),
				ExpectError: regexache.MustCompile(`must be within 169.254.0.0/16`),
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.0.0/30"),
				ExpectError: badCidrRangeErr,
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.1.0/30"),
				ExpectError: badCidrRangeErr,
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.2.0/30"),
				ExpectError: badCidrRangeErr,
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.3.0/30"),
				ExpectError: badCidrRangeErr,
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.4.0/30"),
				ExpectError: badCidrRangeErr,
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.5.0/30"),
				ExpectError: badCidrRangeErr,
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "12345678", "169.254.169.252/30"),
				ExpectError: badCidrRangeErr,
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "1234567", "169.254.254.0/30"),
				ExpectError: regexache.MustCompile(`expected length of \w+ to be in the range \(8 - 64\)`),
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, acctest.RandStringFromCharSet(t, 65, acctest.CharSetAlpha), "169.254.254.0/30"),
				ExpectError: regexache.MustCompile(`expected length of \w+ to be in the range \(8 - 64\)`),
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "01234567", "169.254.254.0/30"),
				ExpectError: regexache.MustCompile(`cannot start with zero character`),
			},
			{
				Config:      testAccVPNConnectionConfig_singleTunnelOptions(rName, rBgpAsn, "1234567!", "169.254.254.0/30"),
				ExpectError: regexache.MustCompile(`can only contain alphanumeric, period and underscore characters`),
			},
			{
				Config: testAccVPNConnectionConfig_tunnelOptions(rName, rBgpAsn, "192.168.1.1/32", "192.168.1.2/32", tunnel1, tunnel2),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "static_routes_only", acctest.CtFalse),

					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.8.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_preshared_key", "12345678"),

					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.9.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_preshared_key", "abcdefgh"),
				),
			},
			// NOTE: Import does not currently have access to the Terraform configuration,
			//       so proper tunnel ordering is not guaranteed on import. The import
			//       identifier could potentially be updated to accept optional tunnel
			//       configuration information, however the format for this could be
			//       confusing and/or difficult to implement.
		},
	})
}

// TestAccSiteVPNConnection_tunnelOptionsLesser tests less algorithms such as those supported in GovCloud.
func TestAccSiteVPNConnection_tunnelOptionsLesser(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn1, vpn2, vpn3, vpn4, vpn5 awstypes.VpnConnection

	tunnel1 := TunnelOptions{
		psk:                          "12345678",
		tunnelCidr:                   "169.254.8.0/30",
		dpdTimeoutAction:             "clear",
		dpdTimeoutSeconds:            30,
		enableTunnelLifecycleControl: false,
		ikeVersions:                  "\"ikev1\", \"ikev2\"",
		phase1DhGroupNumbers:         "14, 15, 16, 17, 18, 19, 20, 21",
		phase1EncryptionAlgorithms:   "\"AES128\", \"AES256\", \"AES128-GCM-16\", \"AES256-GCM-16\"",
		phase1IntegrityAlgorithms:    "\"SHA2-256\", \"SHA2-384\", \"SHA2-512\"",
		phase1LifetimeSeconds:        28800,
		phase2DhGroupNumbers:         "2, 5, 22, 23, 24",
		phase2EncryptionAlgorithms:   "\"AES128\", \"AES128-GCM-16\"",
		phase2IntegrityAlgorithms:    "\"SHA1\", \"SHA2-256\"",
		phase2LifetimeSeconds:        3600,
		rekeyFuzzPercentage:          100,
		rekeyMarginTimeSeconds:       540,
		replayWindowSize:             1024,
		startupAction:                "add",
	}

	tunnel2 := TunnelOptions{
		psk:                          "abcdefgh",
		tunnelCidr:                   "169.254.9.0/30",
		dpdTimeoutAction:             "none",
		dpdTimeoutSeconds:            45,
		enableTunnelLifecycleControl: true,
		ikeVersions:                  "\"ikev2\"",
		phase1DhGroupNumbers:         "18, 19, 20, 21, 22, 23, 24",
		phase1EncryptionAlgorithms:   "\"AES128\", \"AES256\"",
		phase1IntegrityAlgorithms:    "\"SHA2-384\", \"SHA2-512\"",
		phase1LifetimeSeconds:        1800,
		phase2DhGroupNumbers:         "15, 16, 17, 18, 19, 20, 21, 22",
		phase2EncryptionAlgorithms:   "\"AES128\", \"AES256\", \"AES128-GCM-16\", \"AES256-GCM-16\"",
		phase2IntegrityAlgorithms:    "\"SHA2-256\", \"SHA2-384\", \"SHA2-512\"",
		phase2LifetimeSeconds:        1200,
		rekeyFuzzPercentage:          90,
		rekeyMarginTimeSeconds:       360,
		replayWindowSize:             512,
		startupAction:                "start",
	}

	// inside_cidr can't be updated in-place.
	tunnel1Updated := tunnel2
	tunnel1Updated.tunnelCidr = tunnel1.tunnelCidr

	tunnel2Updated := tunnel1
	tunnel2Updated.tunnelCidr = tunnel2.tunnelCidr

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_tunnelOptions(rName, rBgpAsn, "192.168.1.1/32", "192.168.1.2/32", tunnel1, tunnel2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn1),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_action", "clear"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_seconds", "30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_enable_tunnel_lifecycle_control", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_ike_versions.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_ike_versions.*", "ikev1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.8.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "14"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_lifetime_seconds", "28800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_dh_group_numbers.#", "5"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "5"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_lifetime_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_preshared_key", "12345678"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_fuzz_percentage", "100"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_margin_time_seconds", "540"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_replay_window_size", "1024"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_startup_action", "add"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_vgw_inside_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_action", "none"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_seconds", "45"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_enable_tunnel_lifecycle_control", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_ike_versions.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.9.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_dh_group_numbers.#", "7"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_lifetime_seconds", "1800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_lifetime_seconds", "1200"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_preshared_key", "abcdefgh"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_fuzz_percentage", "90"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_margin_time_seconds", "360"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_replay_window_size", "512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_startup_action", "start"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_vgw_inside_address"),
				),
			},
			// Update just tunnel1.
			{
				Config: testAccVPNConnectionConfig_tunnelOptions(rName, rBgpAsn, "192.168.1.1/32", "192.168.1.2/32", tunnel1Updated, tunnel2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn2),
					testAccCheckVPNConnectionNotRecreated(&vpn1, &vpn2),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_action", "none"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_seconds", "45"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_enable_tunnel_lifecycle_control", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_ike_versions.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.8.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_dh_group_numbers.#", "7"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_lifetime_seconds", "1800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_lifetime_seconds", "1200"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_preshared_key", "abcdefgh"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_fuzz_percentage", "90"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_margin_time_seconds", "360"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_replay_window_size", "512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_startup_action", "start"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_vgw_inside_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_action", "none"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_seconds", "45"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_enable_tunnel_lifecycle_control", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_ike_versions.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.9.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_dh_group_numbers.#", "7"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_lifetime_seconds", "1800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_lifetime_seconds", "1200"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_preshared_key", "abcdefgh"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_fuzz_percentage", "90"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_margin_time_seconds", "360"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_replay_window_size", "512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_startup_action", "start"),
				),
			},
			// Update just tunnel2.
			{
				Config: testAccVPNConnectionConfig_tunnelOptions(rName, rBgpAsn, "192.168.1.1/32", "192.168.1.2/32", tunnel1Updated, tunnel2Updated),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn3),
					testAccCheckVPNConnectionNotRecreated(&vpn2, &vpn3),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_action", "none"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_seconds", "45"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_enable_tunnel_lifecycle_control", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_ike_versions.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.8.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_dh_group_numbers.#", "7"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_lifetime_seconds", "1800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_lifetime_seconds", "1200"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_preshared_key", "abcdefgh"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_fuzz_percentage", "90"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_margin_time_seconds", "360"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_replay_window_size", "512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_startup_action", "start"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_vgw_inside_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_action", "clear"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_seconds", "30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_enable_tunnel_lifecycle_control", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_ike_versions.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_ike_versions.*", "ikev1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.9.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "14"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_lifetime_seconds", "28800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_dh_group_numbers.#", "5"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "5"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_lifetime_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_preshared_key", "12345678"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_fuzz_percentage", "100"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_margin_time_seconds", "540"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_replay_window_size", "1024"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_startup_action", "add"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_vgw_inside_address"),
				),
			},
			// Update tunnel1 and tunnel2.
			{
				Config: testAccVPNConnectionConfig_tunnelOptions(rName, rBgpAsn, "192.168.1.1/32", "192.168.1.2/32", tunnel1, tunnel2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn4),
					testAccCheckVPNConnectionNotRecreated(&vpn3, &vpn4),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_action", "clear"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_seconds", "30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_enable_tunnel_lifecycle_control", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_ike_versions.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_ike_versions.*", "ikev1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.8.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "14"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_lifetime_seconds", "28800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_dh_group_numbers.#", "5"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "5"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel1_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_lifetime_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_preshared_key", "12345678"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_fuzz_percentage", "100"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_margin_time_seconds", "540"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_replay_window_size", "1024"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_startup_action", "add"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_vgw_inside_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_action", "none"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_seconds", "45"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_enable_tunnel_lifecycle_control", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_ike_versions.#", "1"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_ike_versions.*", "ikev2"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.9.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_dh_group_numbers.#", "7"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "22"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "23"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_dh_group_numbers.*", "24"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_encryption_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_encryption_algorithms.*", "AES256"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_integrity_algorithms.#", "2"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase1_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_lifetime_seconds", "1800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_dh_group_numbers.#", "8"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "15"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "17"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "18"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "19"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "20"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "21"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_dh_group_numbers.*", "22"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_encryption_algorithms.#", "4"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES128-GCM-16"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_encryption_algorithms.*", "AES256-GCM-16"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_integrity_algorithms.#", "3"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-256"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-384"),
					resource.TestCheckTypeSetElemAttr(resourceName, "tunnel2_phase2_integrity_algorithms.*", "SHA2-512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_lifetime_seconds", "1200"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_preshared_key", "abcdefgh"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_fuzz_percentage", "90"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_margin_time_seconds", "360"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_replay_window_size", "512"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_startup_action", "start"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_vgw_inside_address"),
				),
			},
			// Test resetting to defaults.
			// [local|remote]_ipv[4|6]_network_cidr, tunnel[1|2]_inside_[ipv6_]cidr and tunnel[1|2]_preshared_key are Computed so no diffs will be detected.
			{
				Config: testAccVPNConnectionConfig_basic(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn5),
					testAccCheckVPNConnectionNotRecreated(&vpn4, &vpn5),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_action", "clear"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_dpd_timeout_seconds", "30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_enable_tunnel_lifecycle_control", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_ike_versions.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_cidr", "169.254.8.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_dh_group_numbers.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_encryption_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_integrity_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase1_lifetime_seconds", "28800"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_dh_group_numbers.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_encryption_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_integrity_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_phase2_lifetime_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_preshared_key", "12345678"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_fuzz_percentage", "100"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_rekey_margin_time_seconds", "540"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_replay_window_size", "1024"),
					resource.TestCheckResourceAttr(resourceName, "tunnel1_startup_action", "add"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel1_vgw_inside_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_address"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_bgp_asn"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_bgp_holdtime", "30"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_cgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_action", "clear"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_dpd_timeout_seconds", "30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_enable_tunnel_lifecycle_control", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_ike_versions.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_cidr", "169.254.9.0/30"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_inside_ipv6_cidr", ""),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_dh_group_numbers.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_encryption_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase1_integrity_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_dh_group_numbers.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_encryption_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_integrity_algorithms.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_phase2_lifetime_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_preshared_key", "abcdefgh"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_fuzz_percentage", "100"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_rekey_margin_time_seconds", "540"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_replay_window_size", "1024"),
					resource.TestCheckResourceAttr(resourceName, "tunnel2_startup_action", "add"),
					resource.TestCheckResourceAttrSet(resourceName, "tunnel2_vgw_inside_address"),
					resource.TestCheckResourceAttr(resourceName, "tunnel_inside_ip_version", "ipv4"),
					resource.TestCheckResourceAttr(resourceName, "vgw_telemetry.#", "2"),
				),
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestAccSiteVPNConnection_staticRoutes(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_staticRoutes(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "static_routes_only", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_outsideAddressTypePrivate(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_outsideAddressTypePrivate(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "outside_ip_address_type", "PrivateIpv4"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_outsideAddressTypePublic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_outsideAddressTypePublic(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "outside_ip_address_type", "PublicIpv4"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_enableAcceleration(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_enableAcceleration(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "enable_acceleration", acctest.CtTrue),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_ipv6(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_ipv6(rName, rBgpAsn, "fd00:2001:db8:2:2d1:81ff:fe41:d201/128", "fd00:2001:db8:2:2d1:81ff:fe41:d202/128", "fd00:2001:db8:2:2d1:81ff:fe41:d200/126", "fd00:2001:db8:2:2d1:81ff:fe41:d204/126"),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_largeBandwidthTunnel_TGW(t *testing.T) {
	ctx := acctest.Context(t)
	var vpn awstypes.VpnConnection
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	transitGatewayResourceName := "aws_ec2_transit_gateway.test"
	resourceName := "aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckTransitGateway(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_largeBandwidth_TGW(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel_bandwidth", "large"),
					resource.TestMatchResourceAttr(resourceName, names.AttrTransitGatewayAttachmentID, regexache.MustCompile(`tgw-attach-.+`)),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTransitGatewayID, transitGatewayResourceName, names.AttrID),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_largeBandwidthTunnel_withoutTGWorVGW(t *testing.T) {
	ctx := acctest.Context(t)
	var vpn awstypes.VpnConnection
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckTransitGateway(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_largeBandwidth_WithoutTGWorVGW(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "tunnel_bandwidth", "large"),
					resource.TestCheckResourceAttr(resourceName, "core_network_arn", ""),
					resource.TestCheckResourceAttr(resourceName, "core_network_attachment_arn", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
		},
	})
}

func TestAccSiteVPNConnection_TunnelBandwidth_modify(t *testing.T) {
	ctx := acctest.Context(t)
	var vpn awstypes.VpnConnection
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckTransitGateway(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_tunnelBandwidth(rBgpAsn, awstypes.VpnTunnelBandwidthStandard),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("tunnel_bandwidth"), tfknownvalue.StringExact(awstypes.VpnTunnelBandwidthStandard)),
				},
			},
			{
				Config: testAccVPNConnectionConfig_tunnelBandwidth(rBgpAsn, awstypes.VpnTunnelBandwidthLarge),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("tunnel_bandwidth"), tfknownvalue.StringExact(awstypes.VpnTunnelBandwidthLarge)),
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

func TestAccSiteVPNConnection_tags(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_tags1(rName, rBgpAsn, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_tags2(rName, rBgpAsn, acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1Updated),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey2, acctest.CtValue2),
				),
			},
			{
				Config: testAccVPNConnectionConfig_tags1(rName, rBgpAsn, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey2, acctest.CtValue2),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_specifyIPv4(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_localRemoteIPv4CIDRs(rName, rBgpAsn, "10.111.0.0/16", "10.222.33.0/24"),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "local_ipv4_network_cidr", "10.111.0.0/16"),
					resource.TestCheckResourceAttr(resourceName, "remote_ipv4_network_cidr", "10.222.33.0/24"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_localRemoteIPv4CIDRs(rName, rBgpAsn, "10.112.0.0/16", "10.222.32.0/24"),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "local_ipv4_network_cidr", "10.112.0.0/16"),
					resource.TestCheckResourceAttr(resourceName, "remote_ipv4_network_cidr", "10.222.32.0/24"),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_specifyIPv6(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_ipv6(rName, rBgpAsn, "1111:2222:3333:4444::/64", "5555:6666:7777::/48", "fd00:2001:db8:2:2d1:81ff:fe41:d200/126", "fd00:2001:db8:2:2d1:81ff:fe41:d204/126"),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "local_ipv6_network_cidr", "1111:2222:3333:4444::/64"),
					resource.TestCheckResourceAttr(resourceName, "remote_ipv6_network_cidr", "5555:6666:7777::/48"),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_basic(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					acctest.CheckSDKResourceDisappears(ctx, t, tfec2.ResourceVPNConnection(), resourceName),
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

func TestAccSiteVPNConnection_updateCustomerGatewayID(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn1 := acctest.RandIntRange(t, 64512, 65534)
	rBgpAsn2 := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn1, vpn2 awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_customerGatewayID(rName, rBgpAsn1, rBgpAsn2),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn1),
					resource.TestCheckResourceAttrPair(resourceName, "customer_gateway_id", "aws_customer_gateway.test1", names.AttrID),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_customerGatewayIDUpdated(rName, rBgpAsn1, rBgpAsn2),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn2),
					testAccCheckVPNConnectionNotRecreated(&vpn1, &vpn2),
					resource.TestCheckResourceAttrPair(resourceName, "customer_gateway_id", "aws_customer_gateway.test2", names.AttrID),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_updateVPNGatewayID(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn1, vpn2 awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_vpnGatewayID(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn1),
					resource.TestCheckResourceAttrPair(resourceName, "vpn_gateway_id", "aws_vpn_gateway.test1", names.AttrID),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_vpnGatewayIDUpdated(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn2),
					testAccCheckVPNConnectionNotRecreated(&vpn1, &vpn2),
					resource.TestCheckResourceAttrPair(resourceName, "vpn_gateway_id", "aws_vpn_gateway.test2", names.AttrID),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_updateTransitGatewayID(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn1, vpn2 awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckTransitGateway(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_transitGatewayID(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn1),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrTransitGatewayAttachmentID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTransitGatewayID, "aws_ec2_transit_gateway.test1", names.AttrID),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_transitGatewayIDUpdated(rName, rBgpAsn),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn2),
					testAccCheckVPNConnectionNotRecreated(&vpn1, &vpn2),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrTransitGatewayAttachmentID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTransitGatewayID, "aws_ec2_transit_gateway.test2", names.AttrID),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_vpnGatewayIDToTransitGatewayID(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn1, vpn2 awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_transitGatewayIDOrVPNGatewayID(rName, rBgpAsn, false),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn1),
					resource.TestCheckResourceAttr(resourceName, names.AttrTransitGatewayID, ""),
					resource.TestCheckResourceAttrPair(resourceName, "vpn_gateway_id", "aws_vpn_gateway.test", names.AttrID),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_transitGatewayIDOrVPNGatewayID(rName, rBgpAsn, true),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn2),
					testAccCheckVPNConnectionNotRecreated(&vpn1, &vpn2),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTransitGatewayID, "aws_ec2_transit_gateway.test", names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "vpn_gateway_id", ""),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_transitGatewayIDToVPNGatewayID(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn1, vpn2 awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_transitGatewayIDOrVPNGatewayID(rName, rBgpAsn, true),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn1),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTransitGatewayID, "aws_ec2_transit_gateway.test", names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "vpn_gateway_id", ""),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_transitGatewayIDOrVPNGatewayID(rName, rBgpAsn, false),
				Check: resource.ComposeTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn2),
					testAccCheckVPNConnectionNotRecreated(&vpn1, &vpn2),
					resource.TestCheckResourceAttr(resourceName, names.AttrTransitGatewayID, ""),
					resource.TestCheckResourceAttrPair(resourceName, "vpn_gateway_id", "aws_vpn_gateway.test", names.AttrID),
				),
			},
		},
	})
}

func TestAccSiteVPNConnection_preSharedKeyStorage(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rBgpAsn := acctest.RandIntRange(t, 64512, 65534)
	resourceName := "aws_vpn_connection.test"
	var vpn awstypes.VpnConnection

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckVPNConnectionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPNConnectionConfig_preSharedKeyStorage(rName, rBgpAsn, "SecretsManager"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "preshared_key_storage", "SecretsManager"),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, "preshared_key_arn", "secretsmanager", regexache.MustCompile(`secret:s2svpn!vpn-*`)),
					acctest.CheckResourceAttrContains(resourceName, "tunnel1_preshared_key", "REDACTED"),
					acctest.CheckResourceAttrContains(resourceName, "tunnel2_preshared_key", "REDACTED"),
				),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"vgw_telemetry"},
			},
			{
				Config: testAccVPNConnectionConfig_preSharedKeyStorage(rName, rBgpAsn, "Standard"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "preshared_key_storage", "Standard"),
					testAccCheckResourceAttrNotContains(resourceName, "tunnel1_preshared_key", "REDACTED"),
					testAccCheckResourceAttrNotContains(resourceName, "tunnel2_preshared_key", "REDACTED"),
				),
			},
			{
				Config: testAccVPNConnectionConfig_preSharedKeyStorage(rName, rBgpAsn, "SecretsManager"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "preshared_key_storage", "SecretsManager"),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, "preshared_key_arn", "secretsmanager", regexache.MustCompile(`secret:s2svpn!vpn-*`)),
					acctest.CheckResourceAttrContains(resourceName, "tunnel1_preshared_key", "REDACTED"),
					acctest.CheckResourceAttrContains(resourceName, "tunnel2_preshared_key", "REDACTED"),
				),
			},
			{
				Config: testAccVPNConnectionConfig_basic(rName, rBgpAsn),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccVPNConnectionExists(ctx, t, resourceName, &vpn),
					resource.TestCheckResourceAttr(resourceName, "preshared_key_storage", "SecretsManager"),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, "preshared_key_arn", "secretsmanager", regexache.MustCompile(`secret:s2svpn!vpn-*`)),
					acctest.CheckResourceAttrContains(resourceName, "tunnel1_preshared_key", "REDACTED"),
					acctest.CheckResourceAttrContains(resourceName, "tunnel2_preshared_key", "REDACTED"),
				),
			},
		},
	})
}

func testAccCheckVPNConnectionDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_vpn_connection" {
				continue
			}

			_, err := tfec2.FindVPNConnectionByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 VPN Connection %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccVPNConnectionExists(ctx context.Context, t *testing.T, n string, v *awstypes.VpnConnection) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No EC2 VPN Connection ID is set")
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindVPNConnectionByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckVPNConnectionNotRecreated(before, after *awstypes.VpnConnection) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.VpnConnectionId), aws.ToString(after.VpnConnectionId); before != after {
			return fmt.Errorf("Expected EC2 VPN Connection IDs not to change, but got before: %s, after: %s", before, after)
		}

		return nil
	}
}

func testAccCheckResourceAttrNotContains(name, key, substr string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttrWith(name, key, func(value string) error {
		if !strings.Contains(value, substr) {
			return nil
		}
		return fmt.Errorf("%s: Attribute '%s' expected not contains %#v, got %#v", name, key, substr, value)
	})
}

func testAccVPNConnectionConfig_basic(rName string, rBgpAsn int) string {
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
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_withoutTGWorVGW(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_customer_gateway" "test" {
  bgp_asn    = %[2]d
  ip_address = "178.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_additionalKeyExchangeBase(rName string, rBgpAsn int) string {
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
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_additionalKeyExchange(rName string, rBgpAsn int) string {
	return acctest.ConfigCompose(testAccVPNConnectionConfig_additionalKeyExchangeBase(rName, rBgpAsn), `
resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_ike_versions            = ["ikev2"]
  tunnel1_phase1_dh_group_numbers = [20]
  tunnel1_phase2_dh_group_numbers = [20]

  tunnel1_phase1_additional_key_exchange {
    round                = 1
    key_exchange_methods = [36]
    requirement          = "optional"
  }

  tunnel1_phase2_additional_key_exchange {
    round                = 1
    key_exchange_methods = [36]
  }

  tunnel2_ike_versions            = ["ikev2"]
  tunnel2_phase1_dh_group_numbers = [20]

  tunnel2_phase1_additional_key_exchange {
    round                = 1
    key_exchange_methods = [36, 37]
    requirement          = "optional"
  }
}
`)
}

func testAccVPNConnectionConfig_additionalKeyExchangeUpdated(rName string, rBgpAsn int) string {
	return acctest.ConfigCompose(testAccVPNConnectionConfig_additionalKeyExchangeBase(rName, rBgpAsn), `
resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_ike_versions            = ["ikev2"]
  tunnel1_phase1_dh_group_numbers = [20]
  tunnel1_phase2_dh_group_numbers = [20]

  tunnel1_phase1_additional_key_exchange {
    round                = 1
    key_exchange_methods = [36, 37]
    requirement          = "required"
  }

  tunnel1_phase1_additional_key_exchange {
    round                = 2
    key_exchange_methods = [35]
    requirement          = "optional"
  }

  tunnel2_ike_versions            = ["ikev2"]
  tunnel2_phase1_dh_group_numbers = [20]

  tunnel2_phase1_additional_key_exchange {
    round                = 1
    key_exchange_methods = [36, 37]
    requirement          = "optional"
  }
}
`)
}

func testAccVPNConnectionConfig_additionalKeyExchangeRemoved(rName string, rBgpAsn int) string {
	return acctest.ConfigCompose(testAccVPNConnectionConfig_additionalKeyExchangeBase(rName, rBgpAsn), `
resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_ike_versions            = ["ikev2"]
  tunnel1_phase1_dh_group_numbers = [20]
  tunnel1_phase2_dh_group_numbers = [20]

  tunnel2_ike_versions            = ["ikev2"]
  tunnel2_phase1_dh_group_numbers = [20]
}
`)
}

func testAccVPNConnectionConfig_cloudWatchLogOptions(rName string, rBgpAsn int) string {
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

resource "aws_cloudwatch_log_group" "test" {
  name = %[1]q
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_log_options {
    cloudwatch_log_options {
      log_enabled       = true
      log_group_arn     = aws_cloudwatch_log_group.test.arn
      log_output_format = "json"
    }
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_cloudWatchLogOptionsUpdated(rName string, rBgpAsn int) string {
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

resource "aws_cloudwatch_log_group" "test" {
  name = %[1]q
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_log_options {
    cloudwatch_log_options {
      log_enabled = false
    }
  }

  tunnel2_log_options {
    cloudwatch_log_options {
      log_enabled       = true
      log_group_arn     = aws_cloudwatch_log_group.test.arn
      log_output_format = "text"
    }
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_cloudWatchLogOptionsBGPLog(rName string, rBgpAsn int) string {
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

resource "aws_cloudwatch_log_group" "test" {
  name = %[1]q
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_log_options {
    cloudwatch_log_options {
      bgp_log_enabled       = true
      bgp_log_group_arn     = aws_cloudwatch_log_group.test.arn
      bgp_log_output_format = "json"
    }
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_cloudWatchLogOptionsBGPLogUpdated(rName string, rBgpAsn int) string {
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

resource "aws_cloudwatch_log_group" "test" {
  name = %[1]q
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"

  tunnel1_log_options {
    cloudwatch_log_options {
      bgp_log_enabled = false
    }
  }

  tunnel2_log_options {
    cloudwatch_log_options {
      bgp_log_enabled       = true
      bgp_log_group_arn     = aws_cloudwatch_log_group.test.arn
      bgp_log_output_format = "text"
    }
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_customerGatewayID(rName string, rBgpAsn1, rBgpAsn2 int) string {
	return fmt.Sprintf(`
resource "aws_vpn_gateway" "test" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_customer_gateway" "test1" {
  bgp_asn    = %[2]d
  ip_address = "178.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_customer_gateway" "test2" {
  bgp_asn    = %[3]d
  ip_address = "178.0.0.16"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test1.id
  type                = "ipsec.1"
}
`, rName, rBgpAsn1, rBgpAsn2)
}

func testAccVPNConnectionConfig_customerGatewayIDUpdated(rName string, rBgpAsn1, rBgpAsn2 int) string {
	return fmt.Sprintf(`
resource "aws_vpn_gateway" "test" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_customer_gateway" "test1" {
  bgp_asn    = %[2]d
  ip_address = "178.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_customer_gateway" "test2" {
  bgp_asn    = %[3]d
  ip_address = "178.0.0.16"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  vpn_gateway_id      = aws_vpn_gateway.test.id
  customer_gateway_id = aws_customer_gateway.test2.id
  type                = "ipsec.1"
}
`, rName, rBgpAsn1, rBgpAsn2)
}

func testAccVPNConnectionConfig_vpnGatewayID(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_vpn_gateway" "test1" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_gateway" "test2" {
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
  vpn_gateway_id      = aws_vpn_gateway.test1.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_vpnGatewayIDUpdated(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_vpn_gateway" "test1" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_gateway" "test2" {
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
  vpn_gateway_id      = aws_vpn_gateway.test2.id
  customer_gateway_id = aws_customer_gateway.test.id
  type                = "ipsec.1"
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_outsideAddressTypePrivate(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_dx_gateway" "test" {
  name            = %[1]q
  amazon_side_asn = "64521"
}

resource "aws_ec2_transit_gateway" "test" {
  amazon_side_asn = "64522"
  description     = %[1]q
  transit_gateway_cidr_blocks = [
    "10.0.0.0/24",
  ]
}

resource "aws_customer_gateway" "test" {
  bgp_asn    = 64523
  ip_address = "10.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_dx_gateway_association" "test" {
  dx_gateway_id         = aws_dx_gateway.test.id
  associated_gateway_id = aws_ec2_transit_gateway.test.id

  allowed_prefixes = [
    "10.0.0.0/8",
  ]
}

data "aws_ec2_transit_gateway_dx_gateway_attachment" "test" {
  transit_gateway_id = aws_ec2_transit_gateway.test.id
  dx_gateway_id      = aws_dx_gateway.test.id

  depends_on = [
    aws_dx_gateway_association.test
  ]
}

resource "aws_vpn_connection" "test" {
  customer_gateway_id                     = aws_customer_gateway.test.id
  outside_ip_address_type                 = "PrivateIpv4"
  transit_gateway_id                      = aws_ec2_transit_gateway.test.id
  transport_transit_gateway_attachment_id = data.aws_ec2_transit_gateway_dx_gateway_attachment.test.id
  type                                    = "ipsec.1"

  tags = {
    Name = %[1]q
  }

  depends_on = [
    aws_dx_gateway_association.test
  ]
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_outsideAddressTypePublic(rName string, rBgpAsn int) string {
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
  customer_gateway_id     = aws_customer_gateway.test.id
  outside_ip_address_type = "PublicIpv4"
  type                    = "ipsec.1"
  vpn_gateway_id          = aws_vpn_gateway.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_staticRoutes(rName string, rBgpAsn int) string {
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
  static_routes_only  = true

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_enableAcceleration(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_ec2_transit_gateway" "test" {
  description = %[1]q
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
  customer_gateway_id = aws_customer_gateway.test.id
  transit_gateway_id  = aws_ec2_transit_gateway.test.id
  type                = "ipsec.1"
  static_routes_only  = false
  enable_acceleration = true

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_ipv6(rName string, rBgpAsn int, localIpv6NetworkCidr string, remoteIpv6NetworkCidr string, tunnel1InsideIpv6Cidr string, tunnel2InsideIpv6Cidr string) string {
	return fmt.Sprintf(`
resource "aws_ec2_transit_gateway" "test" {
  description = %[1]q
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
  customer_gateway_id = aws_customer_gateway.test.id
  transit_gateway_id  = aws_ec2_transit_gateway.test.id
  type                = "ipsec.1"
  static_routes_only  = false
  enable_acceleration = false

  local_ipv6_network_cidr  = %[3]q
  remote_ipv6_network_cidr = %[4]q
  tunnel_inside_ip_version = "ipv6"

  tunnel1_inside_ipv6_cidr = %[5]q
  tunnel2_inside_ipv6_cidr = %[6]q

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn, localIpv6NetworkCidr, remoteIpv6NetworkCidr, tunnel1InsideIpv6Cidr, tunnel2InsideIpv6Cidr)
}

func testAccVPNConnectionConfig_singleTunnelOptions(rName string, rBgpAsn int, psk string, tunnelCidr string) string {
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
  static_routes_only  = false

  tunnel1_inside_cidr   = %[3]q
  tunnel1_preshared_key = %[4]q

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn, tunnelCidr, psk)
}

func testAccVPNConnectionConfig_transitGateway(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_ec2_transit_gateway" "test" {
  description = %[1]q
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
  customer_gateway_id = aws_customer_gateway.test.id
  transit_gateway_id  = aws_ec2_transit_gateway.test.id
  type                = aws_customer_gateway.test.type

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_transitGatewayID(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_ec2_transit_gateway" "test1" {
  description = "%[1]s-1"
}

resource "aws_ec2_transit_gateway" "test2" {
  description = "%[1]s-2"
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
  customer_gateway_id = aws_customer_gateway.test.id
  transit_gateway_id  = aws_ec2_transit_gateway.test1.id
  type                = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_transitGatewayIDUpdated(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_ec2_transit_gateway" "test1" {
  description = "%[1]s-1"
}

resource "aws_ec2_transit_gateway" "test2" {
  description = "%[1]s-2"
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
  customer_gateway_id = aws_customer_gateway.test.id
  transit_gateway_id  = aws_ec2_transit_gateway.test2.id
  type                = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_tunnel1InsideCIDR(rName string, rBgpAsn int, tunnel1InsideCidr string, tunnel2InsideCidr string) string {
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
  customer_gateway_id = aws_customer_gateway.test.id
  tunnel1_inside_cidr = %[3]q
  tunnel2_inside_cidr = %[4]q
  type                = "ipsec.1"
  vpn_gateway_id      = aws_vpn_gateway.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn, tunnel1InsideCidr, tunnel2InsideCidr)
}

func testAccVPNConnectionConfig_tunnel1InsideIPv6CIDR(rName string, rBgpAsn int, tunnel1InsideIpv6Cidr string, tunnel2InsideIpv6Cidr string) string {
	return fmt.Sprintf(`
resource "aws_customer_gateway" "test" {
  bgp_asn    = %[2]d
  ip_address = "178.0.0.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  customer_gateway_id      = aws_customer_gateway.test.id
  tunnel_inside_ip_version = "ipv6"
  tunnel1_inside_ipv6_cidr = %[3]q
  tunnel2_inside_ipv6_cidr = %[4]q
  type                     = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn, tunnel1InsideIpv6Cidr, tunnel2InsideIpv6Cidr)
}

func testAccVPNConnectionConfig_tunnel1PresharedKey(rName string, rBgpAsn int, tunnel1PresharedKey string, tunnel2PresharedKey string) string {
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
  customer_gateway_id   = aws_customer_gateway.test.id
  tunnel1_preshared_key = %[3]q
  tunnel2_preshared_key = %[4]q
  type                  = "ipsec.1"
  vpn_gateway_id        = aws_vpn_gateway.test.id

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn, tunnel1PresharedKey, tunnel2PresharedKey)
}

func testAccVPNConnectionConfig_tunnelOptions(
	rName string,
	rBgpAsn int,
	localIpv4NetworkCidr string,
	remoteIpv4NetworkCidr string,
	tunnel1 TunnelOptions,
	tunnel2 TunnelOptions,
) string {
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

  local_ipv4_network_cidr  = %[3]q
  remote_ipv4_network_cidr = %[4]q

  tunnel1_inside_cidr                     = %[5]q
  tunnel1_preshared_key                   = %[6]q
  tunnel1_dpd_timeout_action              = %[7]q
  tunnel1_dpd_timeout_seconds             = %[8]d
  tunnel1_enable_tunnel_lifecycle_control = %[9]t
  tunnel1_ike_versions                    = [%[10]s]
  tunnel1_phase1_dh_group_numbers         = [%[11]s]
  tunnel1_phase1_encryption_algorithms    = [%[12]s]
  tunnel1_phase1_integrity_algorithms     = [%[13]s]
  tunnel1_phase1_lifetime_seconds         = %[14]d
  tunnel1_phase2_dh_group_numbers         = [%[15]s]
  tunnel1_phase2_encryption_algorithms    = [%[16]s]
  tunnel1_phase2_integrity_algorithms     = [%[17]s]
  tunnel1_phase2_lifetime_seconds         = %[18]d
  tunnel1_rekey_fuzz_percentage           = %[19]d
  tunnel1_rekey_margin_time_seconds       = %[20]d
  tunnel1_replay_window_size              = %[21]d
  tunnel1_startup_action                  = %[22]q

  tunnel2_inside_cidr                     = %[23]q
  tunnel2_preshared_key                   = %[24]q
  tunnel2_dpd_timeout_action              = %[25]q
  tunnel2_dpd_timeout_seconds             = %[26]d
  tunnel2_enable_tunnel_lifecycle_control = %[27]t
  tunnel2_ike_versions                    = [%[28]s]
  tunnel2_phase1_dh_group_numbers         = [%[29]s]
  tunnel2_phase1_encryption_algorithms    = [%[30]s]
  tunnel2_phase1_integrity_algorithms     = [%[31]s]
  tunnel2_phase1_lifetime_seconds         = %[32]d
  tunnel2_phase2_dh_group_numbers         = [%[33]s]
  tunnel2_phase2_encryption_algorithms    = [%[34]s]
  tunnel2_phase2_integrity_algorithms     = [%[35]s]
  tunnel2_phase2_lifetime_seconds         = %[36]d
  tunnel2_rekey_fuzz_percentage           = %[37]d
  tunnel2_rekey_margin_time_seconds       = %[38]d
  tunnel2_replay_window_size              = %[39]d
  tunnel2_startup_action                  = %[40]q

  tags = {
    Name = %[1]q
  }
}
`,
		rName,
		rBgpAsn,
		localIpv4NetworkCidr,
		remoteIpv4NetworkCidr,
		tunnel1.tunnelCidr,
		tunnel1.psk,
		tunnel1.dpdTimeoutAction,
		tunnel1.dpdTimeoutSeconds,
		tunnel1.enableTunnelLifecycleControl,
		tunnel1.ikeVersions,
		tunnel1.phase1DhGroupNumbers,
		tunnel1.phase1EncryptionAlgorithms,
		tunnel1.phase1IntegrityAlgorithms,
		tunnel1.phase1LifetimeSeconds,
		tunnel1.phase2DhGroupNumbers,
		tunnel1.phase2EncryptionAlgorithms,
		tunnel1.phase2IntegrityAlgorithms,
		tunnel1.phase2LifetimeSeconds,
		tunnel1.rekeyFuzzPercentage,
		tunnel1.rekeyMarginTimeSeconds,
		tunnel1.replayWindowSize,
		tunnel1.startupAction,
		tunnel2.tunnelCidr,
		tunnel2.psk,
		tunnel2.dpdTimeoutAction,
		tunnel2.dpdTimeoutSeconds,
		tunnel2.enableTunnelLifecycleControl,
		tunnel2.ikeVersions,
		tunnel2.phase1DhGroupNumbers,
		tunnel2.phase1EncryptionAlgorithms,
		tunnel2.phase1IntegrityAlgorithms,
		tunnel2.phase1LifetimeSeconds,
		tunnel2.phase2DhGroupNumbers,
		tunnel2.phase2EncryptionAlgorithms,
		tunnel2.phase2IntegrityAlgorithms,
		tunnel2.phase2LifetimeSeconds,
		tunnel2.rekeyFuzzPercentage,
		tunnel2.rekeyMarginTimeSeconds,
		tunnel2.replayWindowSize,
		tunnel2.startupAction)
}

func testAccVPNConnectionConfig_tags1(rName string, rBgpAsn int, tagKey1, tagValue1 string) string {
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
  static_routes_only  = true

  tags = {
    %[3]q = %[4]q
  }
}
`, rName, rBgpAsn, tagKey1, tagValue1)
}

func testAccVPNConnectionConfig_tags2(rName string, rBgpAsn int, tagKey1, tagValue1, tagKey2, tagValue2 string) string {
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
  static_routes_only  = true

  tags = {
    %[3]q = %[4]q
    %[5]q = %[6]q
  }
}
`, rName, rBgpAsn, tagKey1, tagValue1, tagKey2, tagValue2)
}

func testAccVPNConnectionConfig_localRemoteIPv4CIDRs(rName string, rBgpAsn int, localIpv4Cidr string, remoteIpv4Cidr string) string {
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
  static_routes_only  = false

  local_ipv4_network_cidr  = %[3]q
  remote_ipv4_network_cidr = %[4]q

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn, localIpv4Cidr, remoteIpv4Cidr)
}

func testAccVPNConnectionConfig_transitGatewayIDOrVPNGatewayID(rName string, rBgpAsn int, useTransitGateway bool) string {
	return fmt.Sprintf(`
resource "aws_vpn_gateway" "test" {
  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_transit_gateway" "test" {
  description = %[1]q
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
  customer_gateway_id = aws_customer_gateway.test.id
  transit_gateway_id  = %[3]t ? aws_ec2_transit_gateway.test.id : null
  vpn_gateway_id      = %[3]t ? null : aws_vpn_gateway.test.id
  type                = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn, useTransitGateway)
}

func testAccVPNConnectionConfig_preSharedKeyStorage(rName string, rBgpAsn int, preSharedKeyStorage string) string {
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
  vpn_gateway_id        = aws_vpn_gateway.test.id
  customer_gateway_id   = aws_customer_gateway.test.id
  type                  = "ipsec.1"
  preshared_key_storage = %[3]q
}
`, rName, rBgpAsn, preSharedKeyStorage)
}

// Test our VPN tunnel config XML parsing
const testAccVPNTunnelInfoXML = `
<vpn_connection id="vpn-abc123">
  <ipsec_tunnel>
    <customer_gateway>
      <tunnel_outside_address>
        <ip_address>22.22.22.22</ip_address>
      </tunnel_outside_address>
      <tunnel_inside_address>
        <ip_address>169.254.12.1</ip_address>
        <network_mask>255.255.255.252</network_mask>
        <network_cidr>30</network_cidr>
      </tunnel_inside_address>
    </customer_gateway>
    <vpn_gateway>
      <tunnel_outside_address>
        <ip_address>2.2.2.2</ip_address>
      </tunnel_outside_address>
      <tunnel_inside_address>
        <ip_address>169.254.12.2</ip_address>
        <network_mask>255.255.255.252</network_mask>
        <network_cidr>30</network_cidr>
      </tunnel_inside_address>
      <bgp>
        <asn>2222</asn>
        <hold_time>32</hold_time>
      </bgp>
    </vpn_gateway>
    <ike>
      <pre_shared_key>SECOND_KEY</pre_shared_key>
    </ike>
  </ipsec_tunnel>
  <ipsec_tunnel>
    <customer_gateway>
      <tunnel_outside_address>
        <ip_address>11.11.11.11</ip_address>
      </tunnel_outside_address>
      <tunnel_inside_address>
        <ip_address>169.254.11.1</ip_address>
        <network_mask>255.255.255.252</network_mask>
        <network_cidr>30</network_cidr>
      </tunnel_inside_address>
    </customer_gateway>
    <vpn_gateway>
      <tunnel_outside_address>
        <ip_address>1.1.1.1</ip_address>
      </tunnel_outside_address>
      <tunnel_inside_address>
        <ip_address>168.254.11.2</ip_address>
        <network_mask>255.255.255.252</network_mask>
        <network_cidr>30</network_cidr>
      </tunnel_inside_address>
      <bgp>
        <asn>1111</asn>
        <hold_time>31</hold_time>
      </bgp>
    </vpn_gateway>
    <ike>
      <pre_shared_key>FIRST_KEY</pre_shared_key>
    </ike>
  </ipsec_tunnel>
</vpn_connection>
`

func testAccVPNConnectionConfig_largeBandwidth_TGW(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_customer_gateway" "test" {
  bgp_asn    = %[2]d
  ip_address = "198.51.100.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_transit_gateway" "test" {
  description = %[1]q
}

resource "aws_vpn_connection" "test" {
  customer_gateway_id = aws_customer_gateway.test.id
  transit_gateway_id  = aws_ec2_transit_gateway.test.id
  tunnel_bandwidth    = "large"
  type                = "ipsec.1"
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_largeBandwidth_WithoutTGWorVGW(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_customer_gateway" "test" {
  bgp_asn    = %[2]d
  ip_address = "198.51.100.2"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  customer_gateway_id = aws_customer_gateway.test.id
  tunnel_bandwidth    = "large"
  type                = "ipsec.1"
}
`, rName, rBgpAsn)
}

func testAccVPNConnectionConfig_tunnelBandwidth(rBgpAsn int, tunnelBandwidth awstypes.VpnTunnelBandwidth) string {
	return fmt.Sprintf(`
resource "aws_customer_gateway" "test" {
  bgp_asn    = %[1]d
  ip_address = "198.51.100.2"
  type       = "ipsec.1"
}

resource "aws_vpn_connection" "test" {
  customer_gateway_id = aws_customer_gateway.test.id
  tunnel_bandwidth    = %[2]q
  type                = "ipsec.1"
}
`, rBgpAsn, tunnelBandwidth)
}

func testAccVPNConnectionConfig_vpnConcentrator(rName string, rBgpAsn int) string {
	return fmt.Sprintf(`
resource "aws_ec2_transit_gateway" "test" {
  description = %[1]q
}

resource "aws_vpn_concentrator" "test" {
  type               = "ipsec.1"
  transit_gateway_id = aws_ec2_transit_gateway.test.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_customer_gateway" "test" {
  bgp_asn    = %[2]d
  ip_address = "198.51.100.1"
  type       = "ipsec.1"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpn_connection" "test" {
  customer_gateway_id = aws_customer_gateway.test.id
  vpn_concentrator_id = aws_vpn_concentrator.test.vpn_concentrator_id
  type                = aws_customer_gateway.test.type

  tags = {
    Name = %[1]q
  }
}
`, rName, rBgpAsn)
}
