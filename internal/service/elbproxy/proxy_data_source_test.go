// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccELBProxyProxyDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_elbproxy_proxy.test"
	resourceName := "aws_elbproxy_proxy.test"
	fileHash := sha256.Sum256([]byte(testAccProxyEnvoyBootstrap("Your proxy is running") + "\n"))

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyDataSourceConfig_basic(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrARN), resourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("certificate_arns"), knownvalue.SetSizeExact(0)),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("configuration_metadata"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"config_archive_hash":            knownvalue.Null(),
							"config_archive_last_updated_at": knownvalue.Null(),
							"config_file_hash":               knownvalue.StringExact(hex.EncodeToString(fileHash[:])),
							"config_file_last_updated_at":    knownvalue.NotNull(),
						}),
					})),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrCreatedAt), resourceName, tfjsonpath.New(names.AttrCreatedAt), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("customer_kms_key_arn"), resourceName, tfjsonpath.New("customer_kms_key_arn"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("ddos_protection_syn_cookie_mode"), resourceName, tfjsonpath.New("ddos_protection_syn_cookie_mode"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("deletion_protection_enabled"), resourceName, tfjsonpath.New("deletion_protection_enabled"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrDNSName), resourceName, tfjsonpath.New(names.AttrDNSName), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("envoy_component_log_level"), resourceName, tfjsonpath.New("envoy_component_log_level"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("envoy_log_level"), resourceName, tfjsonpath.New("envoy_log_level"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrName), resourceName, tfjsonpath.New(names.AttrName), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrNetworkConfiguration), resourceName, tfjsonpath.New(names.AttrNetworkConfiguration), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("proxy_version"), resourceName, tfjsonpath.New("proxy_version"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrRoleARN), resourceName, tfjsonpath.New(names.AttrRoleARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.ProxyStatusCodeActive)),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(names.AttrType), resourceName, tfjsonpath.New(names.AttrType), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("waf_fail_open_enabled"), resourceName, tfjsonpath.New("waf_fail_open_enabled"), compare.ValuesSame()),
				},
			},
		},
	})
}

func TestAccELBProxyProxyDataSource_certificateARNs(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_elbproxy_proxy.test"
	commonName := acctest.RandomDomain(t).String()
	key1 := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate1 := acctest.TLSRSAX509SelfSignedCertificatePEM(t, key1, commonName)
	key2 := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate2 := acctest.TLSRSAX509SelfSignedCertificatePEM(t, key2, commonName)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyDataSourceConfig_certificateARNs(rName, key1, certificate1, key2, certificate2),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("certificate_arns"), knownvalue.SetSizeExact(2)),
					statecheck.CompareValueCollection(dataSourceName, []tfjsonpath.Path{tfjsonpath.New("certificate_arns")}, "aws_acm_certificate.test[0]", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.CompareValueCollection(dataSourceName, []tfjsonpath.Path{tfjsonpath.New("certificate_arns")}, "aws_acm_certificate.test[1]", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
		},
	})
}

func testAccProxyDataSourceConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccProxyConfig_basic(rName), `
data "aws_elbproxy_proxy" "test" {
  arn = aws_elbproxy_proxy.test.arn
}
`)
}

func testAccProxyDataSourceConfig_certificateARNs(rName, key1, certificate1, key2, certificate2 string) string {
	return acctest.ConfigCompose(testAccProxyConfig_certificateARNs(rName, key1, certificate1, key2, certificate2, "aws_acm_certificate.test[*].arn", 0), `
data "aws_elbproxy_proxy" "test" {
  arn = aws_elbproxy_proxy.test.arn
}
`)
}
