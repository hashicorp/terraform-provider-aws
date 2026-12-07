// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/elbproxy"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfelbproxy "github.com/hashicorp/terraform-provider-aws/internal/service/elbproxy"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccELBProxyProxy_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"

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
				Config: testAccProxyConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("elasticloadbalancing", regexache.MustCompile(`proxy/`+rName+`.+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("certificate_arns"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"archive_base64": knownvalue.Null(),
							"file":           knownvalue.StringExact(testAccProxyEnvoyBootstrap("Your proxy is running") + "\n"),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrCreatedAt), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("customer_kms_key_arn"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ddos_protection_syn_cookie_mode"), knownvalue.StringExact("reactive")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("deletion_protection_enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDNSName), knownvalue.StringRegexp(regexache.MustCompile(`^internal-.+\.elb-proxy\..+\.on\.aws$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("envoy_component_log_level"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("envoy_log_level"), knownvalue.StringExact("warn")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"ipv4_addressability":      tfknownvalue.StringExact(awstypes.ProxyIpv4AddressabilityInternal),
							"ipv6_addressability":      tfknownvalue.StringExact(awstypes.ProxyIpv6AddressabilityOff),
							names.AttrSecurityGroupIDs: knownvalue.SetSizeExact(1),
							names.AttrSubnetIDs:        knownvalue.SetSizeExact(2),
							names.AttrVPCID:            knownvalue.NotNull(),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("proxy_version"), knownvalue.StringExact("1.40")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.ProxyStatusCodeActive)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrType), tfknownvalue.StringExact(awstypes.ProxyTypeEnvoy)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("waf_fail_open_enabled"), knownvalue.Bool(false)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration).AtSliceIndex(0).AtMapKey(names.AttrVPCID), "aws_vpc.test", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrRoleARN), "aws_iam_role.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
			},
		},
	})
}

func TestAccELBProxyProxy_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"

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
				Config: testAccProxyConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfelbproxy.ResourceProxy, resourceName),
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

func TestAccELBProxyProxy_configurationFile(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"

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
				Config: testAccProxyConfig_configurationFile(rName, "response one"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("file"), knownvalue.StringExact(testAccProxyEnvoyBootstrap("response one")+"\n")),
				},
			},
			{
				Config: testAccProxyConfig_configurationFile(rName, "response two"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("file"), knownvalue.StringExact(testAccProxyEnvoyBootstrap("response two")+"\n")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.ProxyStatusCodeActive)),
				},
			},
		},
	})
}

func TestAccELBProxyProxy_configurationArchive(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"
	archive1 := testAccProxyArchiveBase64(t, "archive one")
	archive2 := testAccProxyArchiveBase64(t, "archive two")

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
				Config: testAccProxyConfig_configurationArchive(rName, archive1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("archive_base64"), knownvalue.StringExact(archive1)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
			},
			// Replace the archive.
			{
				Config: testAccProxyConfig_configurationArchive(rName, archive2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("archive_base64"), knownvalue.StringExact(archive2)),
				},
			},
			// Remove the archive.
			{
				Config: testAccProxyConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
					testAccCheckProxyNoConfigurationArchive(&v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("archive_base64"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccELBProxyProxy_configurationInvalid(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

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
				Config:      testAccProxyConfig_configurationInvalid(rName),
				ExpectError: regexache.MustCompile(`ValidationException`),
			},
		},
	})
}

func TestAccELBProxyProxy_network(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"
	dnsName := statecheck.CompareValue(compare.ValuesSame())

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
				Config: testAccProxyConfig_network(rName, 0, 0, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					dnsName.AddStateValue(resourceName, tfjsonpath.New(names.AttrDNSName)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration).AtSliceIndex(0).AtMapKey(names.AttrSecurityGroupIDs).AtSliceIndex(0), "aws_security_group.test[0]", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			// Swap the security group and one subnet in place.
			{
				Config: testAccProxyConfig_network(rName, 1, 1, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					dnsName.AddStateValue(resourceName, tfjsonpath.New(names.AttrDNSName)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration).AtSliceIndex(0).AtMapKey(names.AttrSecurityGroupIDs).AtSliceIndex(0), "aws_security_group.test[1]", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration).AtSliceIndex(0).AtMapKey(names.AttrSubnetIDs), knownvalue.SetSizeExact(2)),
				},
			},
		},
	})
}

func TestAccELBProxyProxy_attributes(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"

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
				Config: testAccProxyConfig_attributes(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ddos_protection_syn_cookie_mode"), knownvalue.StringExact("continuous")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("deletion_protection_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("envoy_component_log_level"), knownvalue.StringExact("upstream:debug")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("envoy_log_level"), knownvalue.StringExact("info")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("waf_fail_open_enabled"), knownvalue.Bool(true)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
			},
			// Remove the arguments, reverting them to the service defaults. This also turns off deletion protection so that the proxy can be destroyed.
			{
				Config: testAccProxyConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ddos_protection_syn_cookie_mode"), knownvalue.StringExact("reactive")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("deletion_protection_enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("envoy_component_log_level"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("envoy_log_level"), knownvalue.StringExact("warn")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("waf_fail_open_enabled"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccELBProxyProxy_kmsKey(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"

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
				Config: testAccProxyConfig_kmsKey(rName, 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("customer_kms_key_arn"), "aws_kms_key.test[0]", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
			},
			// Switch to a different customer managed key.
			{
				Config: testAccProxyConfig_kmsKey(rName, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("customer_kms_key_arn"), "aws_kms_key.test[1]", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.ProxyStatusCodeActive)),
				},
			},
			// Remove the customer managed key, reverting to an AWS owned key.
			{
				Config: testAccProxyConfig_kmsKey(rName, -1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("customer_kms_key_arn"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccELBProxyProxy_ipAddressing(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"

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
				Config: testAccProxyConfig_ipAddressing(rName, string(awstypes.ProxyIpv4AddressabilityInternal)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration).AtSliceIndex(0).AtMapKey("ipv4_addressability"), tfknownvalue.StringExact(awstypes.ProxyIpv4AddressabilityInternal)),
				},
			},
			// Changing the IP addressing replaces the proxy.
			{
				Config: testAccProxyConfig_ipAddressing(rName, string(awstypes.ProxyIpv4AddressabilityInternetFacing)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v2),
					testAccCheckProxyRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration).AtSliceIndex(0).AtMapKey("ipv4_addressability"), tfknownvalue.StringExact(awstypes.ProxyIpv4AddressabilityInternetFacing)),
				},
			},
		},
	})
}

func TestAccELBProxyProxy_certificateARNs(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy.test"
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
			// Create with a TLS listener that references a certificate associated by the same resource.
			{
				Config: testAccProxyConfig_certificateARNs(rName, key1, certificate1, key2, certificate2, "[aws_acm_certificate.test[0].arn]", 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("certificate_arns"), knownvalue.SetSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.ProxyStatusCodeActive)),
				},
			},
			// Add a second certificate and switch the listener to it.
			{
				Config: testAccProxyConfig_certificateARNs(rName, key1, certificate1, key2, certificate2, "aws_acm_certificate.test[*].arn", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("certificate_arns"), knownvalue.SetSizeExact(2)),
				},
			},
			// Remove the certificate that is no longer referenced.
			{
				Config: testAccProxyConfig_certificateARNs(rName, key1, certificate1, key2, certificate2, "[aws_acm_certificate.test[1].arn]", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("certificate_arns"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.NotNull(),
					})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("certificate_arns").AtSliceIndex(0), "aws_acm_certificate.test[1]", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
		},
	})
}

func TestAccELBProxyProxy_wafWebACLAssociation(t *testing.T) {
	ctx := acctest.Context(t)
	var v elbproxy.GetProxyOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	proxyResourceName := "aws_elbproxy_proxy.test"
	resourceName := "aws_wafv2_web_acl_association.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID, names.WAFV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyConfig_wafWebACLAssociation(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyExists(ctx, t, proxyResourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrResourceARN), proxyResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("web_acl_arn"), "aws_wafv2_web_acl.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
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

func testAccCheckProxyDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_elbproxy_proxy" {
				continue
			}

			ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
			conn := acctest.ProviderMeta(ctx, t).ELBProxyClient(ctx)

			_, err := tfelbproxy.FindProxyByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return create.Error(names.ELBProxy, create.ErrActionCheckingDestroyed, tfelbproxy.ResNameProxy, rs.Primary.Attributes[names.AttrARN], err)
			}

			return create.Error(names.ELBProxy, create.ErrActionCheckingDestroyed, tfelbproxy.ResNameProxy, rs.Primary.Attributes[names.AttrARN], errors.New("not destroyed"))
		}

		return nil
	}
}

func testAccCheckProxyExists(ctx context.Context, t *testing.T, n string, v *elbproxy.GetProxyOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return create.Error(names.ELBProxy, create.ErrActionCheckingExistence, tfelbproxy.ResNameProxy, n, errors.New("not found"))
		}

		ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
		conn := acctest.ProviderMeta(ctx, t).ELBProxyClient(ctx)

		output, err := tfelbproxy.FindProxyByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])
		if err != nil {
			return create.Error(names.ELBProxy, create.ErrActionCheckingExistence, tfelbproxy.ResNameProxy, rs.Primary.Attributes[names.AttrARN], err)
		}

		*v = *output

		return nil
	}
}

// testAccCheckProxyNoConfigurationArchive checks that the service no longer reports an archive after it is removed.
func testAccCheckProxyNoConfigurationArchive(v *elbproxy.GetProxyOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if v.ConfigurationMetadata != nil && v.ConfigurationMetadata.ConfigArchiveHash != nil {
			return fmt.Errorf("ELB for Envoy Proxy %s still has a configuration archive", *v.Arn)
		}

		return nil
	}
}

func testAccCheckProxyRecreated(before, after *elbproxy.GetProxyOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := *before.Arn, *after.Arn; before == after {
			return fmt.Errorf("ELB for Envoy Proxy %s not recreated", before)
		}

		return nil
	}
}

func testAccPreCheck(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).ELBProxyClient(ctx)

	var input elbproxy.ListProxiesInput
	_, err := conn.ListProxies(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

// testAccProxyEnvoyBootstrap returns the Envoy bootstrap from the getting started guide: a listener on port 80 that returns a fixed response.
// It has no trailing newline; the heredoc that renders it adds one.
func testAccProxyEnvoyBootstrap(response string) string {
	return fmt.Sprintf(`admin:
  address:
    socket_address:
      address: 127.0.0.1
      port_value: 9901
static_resources:
  listeners:
    - name: listener_0
      address:
        socket_address:
          address: 0.0.0.0
          port_value: 80
      filter_chains:
        - filters:
            - name: envoy.filters.network.http_connection_manager
              typed_config:
                "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
                stat_prefix: ingress_http
                route_config:
                  name: local_route
                  virtual_hosts:
                    - name: local_service
                      domains: ["*"]
                      routes:
                        - match:
                            prefix: "/"
                          direct_response:
                            status: 200
                            body:
                              inline_string: %[1]q
                http_filters:
                  - name: envoy.filters.http.router
                    typed_config:
                      "@type": type.googleapis.com/envoy.extensions.filters.http.router.v3.Router`, response)
}

// testAccProxyEnvoyBootstrapTLS returns an Envoy bootstrap with a TLS listener on port 443 that uses an associated ACM certificate.
// certificateARN is a Terraform expression.
func testAccProxyEnvoyBootstrapTLS(certificateARN string) string {
	return fmt.Sprintf(`admin:
  address:
    socket_address:
      address: 127.0.0.1
      port_value: 9901
static_resources:
  listeners:
    - name: https_listener
      address:
        socket_address:
          address: 0.0.0.0
          port_value: 443
      filter_chains:
        - transport_socket:
            name: envoy.transport_sockets.tls
            typed_config:
              "@type": type.googleapis.com/envoy.extensions.transport_sockets.tls.v3.DownstreamTlsContext
              common_tls_context:
                tls_certificate_sds_secret_configs:
                  - name: "${%[1]s}"
          filters:
            - name: envoy.filters.network.http_connection_manager
              typed_config:
                "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
                stat_prefix: ingress_https
                route_config:
                  name: local_route
                  virtual_hosts:
                    - name: local_service
                      domains: ["*"]
                      routes:
                        - match:
                            prefix: "/"
                          direct_response:
                            status: 200
                            body:
                              inline_string: "Your proxy is running"
                http_filters:
                  - name: envoy.filters.http.router
                    typed_config:
                      "@type": type.googleapis.com/envoy.extensions.filters.http.router.v3.Router`, certificateARN)
}

// testAccProxyArchiveBase64 returns a base64-encoded ZIP archive with a single file.
// The modification time is fixed so that the archive bytes are stable across test steps.
func testAccProxyArchiveBase64(t *testing.T, content string) string {
	t.Helper()

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.CreateHeader(&zip.FileHeader{
		Name:     "response.txt",
		Method:   zip.Deflate,
		Modified: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func testAccProxyConfig_base(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 3), fmt.Sprintf(`
data "aws_partition" "current" {}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "elasticloadbalancing.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy" "test" {
  name = %[1]q
  role = aws_iam_role.test.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = [
        "logs:CreateLogGroup",
        "logs:CreateLogStream",
        "logs:PutLogEvents",
      ]
      Resource = [
        "arn:${data.aws_partition.current.partition}:logs:*:*:log-group:/aws/elb-proxy/*",
        "arn:${data.aws_partition.current.partition}:logs:*:*:log-group:/aws/elb-proxy/*:log-stream:*",
      ]
    }]
  })
}

resource "aws_security_group" "test" {
  count = 2

  name   = "%[1]s-${count.index}"
  vpc_id = aws_vpc.test.id
}
`, rName))
}

// testAccProxyConfig_proxy renders a proxy with the given file content (a Terraform heredoc body), extra arguments and network configuration.
func testAccProxyConfig_proxy(rName, file, arguments, networkConfiguration string) string {
	return acctest.ConfigCompose(testAccProxyConfig_base(rName), fmt.Sprintf(`
resource "aws_elbproxy_proxy" "test" {
  name          = %[1]q
  type          = "envoy"
  proxy_version = "1.40"
  role_arn      = aws_iam_role.test.arn

%[3]s

  configuration {
    file = <<-YAML
%[2]s
YAML
  }

%[4]s

  depends_on = [aws_iam_role_policy.test]
}
`, rName, file, arguments, networkConfiguration))
}

func testAccProxyNetworkConfiguration(securityGroupIndex, subnetIndex1, subnetIndex2 int) string {
	return fmt.Sprintf(`
  network_configuration {
    ipv4_addressability = "internal"
    ipv6_addressability = "off"
    security_group_ids  = [aws_security_group.test[%[1]d].id]
    subnet_ids          = [aws_subnet.test[%[2]d].id, aws_subnet.test[%[3]d].id]
  }
`, securityGroupIndex, subnetIndex1, subnetIndex2)
}

func testAccProxyConfig_basic(rName string) string {
	return testAccProxyConfig_configurationFile(rName, "Your proxy is running")
}

func testAccProxyConfig_configurationFile(rName, response string) string {
	return testAccProxyConfig_proxy(rName, testAccProxyEnvoyBootstrap(response), "", testAccProxyNetworkConfiguration(0, 0, 1))
}

func testAccProxyConfig_configurationArchive(rName, archive string) string {
	return acctest.ConfigCompose(testAccProxyConfig_base(rName), fmt.Sprintf(`
resource "aws_elbproxy_proxy" "test" {
  name          = %[1]q
  type          = "envoy"
  proxy_version = "1.40"
  role_arn      = aws_iam_role.test.arn

  configuration {
    archive_base64 = %[3]q
    file           = <<-YAML
%[2]s
YAML
  }

%[4]s

  depends_on = [aws_iam_role_policy.test]
}
`, rName, testAccProxyEnvoyBootstrap("Your proxy is running"), archive, testAccProxyNetworkConfiguration(0, 0, 1)))
}

func testAccProxyConfig_configurationInvalid(rName string) string {
	return testAccProxyConfig_proxy(rName, "static_resources: not-a-map", "", testAccProxyNetworkConfiguration(0, 0, 1))
}

func testAccProxyConfig_network(rName string, securityGroupIndex, subnetIndex1, subnetIndex2 int) string {
	return testAccProxyConfig_proxy(rName, testAccProxyEnvoyBootstrap("Your proxy is running"), "", testAccProxyNetworkConfiguration(securityGroupIndex, subnetIndex1, subnetIndex2))
}

func testAccProxyConfig_attributes(rName string) string {
	return testAccProxyConfig_proxy(rName, testAccProxyEnvoyBootstrap("Your proxy is running"), `
  ddos_protection_syn_cookie_mode = "continuous"
  deletion_protection_enabled     = true
  envoy_component_log_level       = "upstream:debug"
  envoy_log_level                 = "info"
  waf_fail_open_enabled           = true
`, testAccProxyNetworkConfiguration(0, 0, 1))
}

// testAccProxyConfig_kmsKey uses the key with the given index, or no customer managed key when the index is negative.
func testAccProxyConfig_kmsKey(rName string, keyIndex int) string {
	var arguments string
	if keyIndex >= 0 {
		arguments = fmt.Sprintf(`  customer_kms_key_arn = aws_kms_key.test[%[1]d].arn`, keyIndex)
	}

	return acctest.ConfigCompose(testAccProxyConfig_proxy(rName, testAccProxyEnvoyBootstrap("Your proxy is running"), arguments, testAccProxyNetworkConfiguration(0, 0, 1)), fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_region" "current" {}

resource "aws_kms_key" "test" {
  count = 2

  description             = "%[1]s-${count.index}"
  deletion_window_in_days = 7
  enable_key_rotation     = true

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid       = "Enable IAM User Permissions"
        Effect    = "Allow"
        Principal = { AWS = "arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root" }
        Action    = "kms:*"
        Resource  = "*"
      },
      {
        Sid       = "Allow ELB for Envoy to decrypt proxy configuration"
        Effect    = "Allow"
        Principal = { Service = "elasticloadbalancing.amazonaws.com" }
        Action    = "kms:Decrypt"
        Resource  = "*"
        Condition = {
          StringEquals = {
            "aws:SourceAccount" = data.aws_caller_identity.current.account_id
          }
          ArnLike = {
            "aws:SourceArn" = "arn:${data.aws_partition.current.partition}:elasticloadbalancing:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:proxy/*"
          }
          StringLike = {
            "kms:EncryptionContext:aws:elasticloadbalancing:proxy-arn" = "arn:${data.aws_partition.current.partition}:elasticloadbalancing:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:proxy/*"
          }
        }
      },
    ]
  })
}
`, rName))
}

func testAccProxyConfig_ipAddressing(rName, ipv4Addressability string) string {
	return acctest.ConfigCompose(testAccProxyConfig_proxy(rName, testAccProxyEnvoyBootstrap("Your proxy is running"), "", fmt.Sprintf(`
  network_configuration {
    ipv4_addressability = %[1]q
    ipv6_addressability = "off"
    security_group_ids  = [aws_security_group.test[0].id]
    subnet_ids          = [aws_subnet.test[0].id, aws_subnet.test[1].id]
  }
`, ipv4Addressability)), `
# An internet-facing proxy needs an internet gateway attached to the VPC.
resource "aws_internet_gateway" "test" {
  vpc_id = aws_vpc.test.id
}
`)
}

// testAccProxyConfig_certificateARNs imports two self-signed certificates into ACM.
// certificateARNs is a Terraform expression for the associated certificates; the TLS listener references the certificate with listenerCertificateIndex.
func testAccProxyConfig_certificateARNs(rName, key1, certificate1, key2, certificate2, certificateARNs string, listenerCertificateIndex int) string {
	return acctest.ConfigCompose(testAccProxyConfig_proxy(rName,
		testAccProxyEnvoyBootstrapTLS(fmt.Sprintf("aws_acm_certificate.test[%d].arn", listenerCertificateIndex)),
		fmt.Sprintf(`  certificate_arns = %s`, certificateARNs),
		testAccProxyNetworkConfiguration(0, 0, 1),
	), fmt.Sprintf(`
locals {
  certificates = [
    {
      body = "%[1]s"
      key  = "%[2]s"
    },
    {
      body = "%[3]s"
      key  = "%[4]s"
    },
  ]
}

resource "aws_acm_certificate" "test" {
  count = 2

  certificate_body = local.certificates[count.index].body
  private_key      = local.certificates[count.index].key
}
`, acctest.TLSPEMEscapeNewlines(certificate1), acctest.TLSPEMEscapeNewlines(key1), acctest.TLSPEMEscapeNewlines(certificate2), acctest.TLSPEMEscapeNewlines(key2)))
}

func testAccProxyConfig_wafWebACLAssociation(rName string) string {
	return acctest.ConfigCompose(testAccProxyConfig_basic(rName), fmt.Sprintf(`
resource "aws_wafv2_web_acl" "test" {
  name  = %[1]q
  scope = "REGIONAL"

  default_action {
    allow {}
  }

  visibility_config {
    cloudwatch_metrics_enabled = false
    metric_name                = %[1]q
    sampled_requests_enabled   = false
  }
}

resource "aws_wafv2_web_acl_association" "test" {
  resource_arn = aws_elbproxy_proxy.test.arn
  web_acl_arn  = aws_wafv2_web_acl.test.arn
}
`, rName))
}
