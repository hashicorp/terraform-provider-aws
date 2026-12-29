// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver_test

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/route53globalresolver"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
)

// Global resolvers are limited to 2 per account by default.
func TestAccRoute53GlobalResolver_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
		"AccessSource": {
			acctest.CtBasic:      testAccAccessSource_basic,
			acctest.CtDisappears: testAccAccessSource_disappears,
			"validation":         testAccAccessSource_validation,
			"update":             testAccAccessSource_update,
			"dnsViewForceNew":    testAccAccessSource_dnsViewForceNew,
			"ipv6":               testAccAccessSource_ipv6,
			"coreNetworkSegment": testAccAccessSource_coreNetworkSegment,
			"Identity":           testAccRoute53GlobalResolverAccessSource_identitySerial,
			"Tags":               testAccRoute53GlobalResolverAccessSource_tagsSerial,
		},
		"AccessToken": {
			acctest.CtBasic:      testAccAccessToken_basic,
			acctest.CtDisappears: testAccAccessToken_disappears,
			acctest.CtName:       testAccAccessToken_name,
			"expiresAt":          testAccAccessToken_expiresAt,
			"dnsViewForceNew":    testAccAccessToken_dnsViewForceNew,
			"validation":         testAccAccessToken_validation,
			"Identity":           testAccRoute53GlobalResolverAccessToken_identitySerial,
			"Tags":               testAccRoute53GlobalResolverAccessToken_tagsSerial,
		},
		"CoreNetworkEndpoint": {
			acctest.CtBasic:      testAccCoreNetworkEndpoint_basic,
			acctest.CtDisappears: testAccCoreNetworkEndpoint_disappears,
			"ipAddresses":        testAccCoreNetworkEndpoint_ipAddresses,
			acctest.CtName:       testAccCoreNetworkEndpoint_name,
			"tags":               testAccCoreNetworkEndpoint_tags,
			"privateAccessOnly":  testAccCoreNetworkEndpoint_privateAccessOnly,
			"Identity":           testAccRoute53GlobalResolverCoreNetworkEndpoint_identitySerial,
		},
		"DNSView": {
			acctest.CtBasic:      testAccDNSView_basic,
			acctest.CtDisappears: testAccDNSView_disappears,
			"update":             testAccDNSView_update,
			"enabled":            testAccDNSView_enabled,
			"createDisabled":     testAccDNSView_createDisabled,
			"Identity":           testAccRoute53GlobalResolverDNSView_identitySerial,
			"Tags":               testAccRoute53GlobalResolverDNSView_tagsSerial,
		},
		"GlobalResolver": {
			acctest.CtBasic:                          testAccGlobalResolver_basic,
			acctest.CtDisappears:                     testAccGlobalResolver_disappears,
			"update":                                 testAccGlobalResolver_update,
			"ipAddressType":                          testAccGlobalResolver_ipAddressType,
			"publicIPStatus":                         testAccGlobalResolver_publicIPStatus,
			"publicIPStatusDisabledReservedOnCreate": testAccGlobalResolver_publicIPStatusDisabledReservedOnCreate,
			"observabilityRegion":                    testAccGlobalResolver_observabilityRegion,
			"regions":                                testAccGlobalResolver_regions,
			"Identity":                               testAccRoute53GlobalResolverGlobalResolver_identitySerial,
			"Tags":                                   testAccRoute53GlobalResolverGlobalResolver_tagsSerial,
		},
		"HostedZoneAssociation": {
			acctest.CtBasic:      testAccHostedZoneAssociation_basic,
			acctest.CtDisappears: testAccHostedZoneAssociation_disappears,
			acctest.CtName:       testAccHostedZoneAssociation_name,
			"validation":         testAccHostedZoneAssociation_validation,
			"dnsViewForceNew":    testAccHostedZoneAssociation_dnsViewForceNew,
			"Identity":           testAccRoute53GlobalResolverHostedZoneAssociation_identitySerial,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

func testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).Route53GlobalResolverClient(ctx)

	var input route53globalresolver.ListGlobalResolversInput
	_, err := conn.ListGlobalResolvers(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}
