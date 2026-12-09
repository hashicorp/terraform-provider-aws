// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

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

func TestAccELBProxyProxyCertificate_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.CertificateAssociation
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy_certificate.test"
	key := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate := acctest.TLSRSAX509SelfSignedCertificatePEM(t, key, acctest.RandomDomain(t).String())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyCertificateDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyCertificateConfig_basic(rName, key, certificate),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyCertificateExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrCertificateARN), "aws_acm_certificate.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrCreatedAt), knownvalue.NotNull()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("proxy_arn"), "aws_elbproxy_proxy.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.CertificateAssociationStatusCodeActive)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccProxyCertificateImportStateIDFunc(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrCertificateARN,
				ImportStateVerifyIgnore:              []string{names.AttrTimeouts},
			},
		},
	})
}

func TestAccELBProxyProxyCertificate_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.CertificateAssociation
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy_certificate.test"
	key := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate := acctest.TLSRSAX509SelfSignedCertificatePEM(t, key, acctest.RandomDomain(t).String())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyCertificateDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyCertificateConfig_basic(rName, key, certificate),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyCertificateExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfelbproxy.ResourceProxyCertificate, resourceName),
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

func TestAccELBProxyProxyCertificate_Disappears_proxy(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.CertificateAssociation
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy_certificate.test"
	proxyResourceName := "aws_elbproxy_proxy.test"
	key := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate := acctest.TLSRSAX509SelfSignedCertificatePEM(t, key, acctest.RandomDomain(t).String())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyCertificateDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyCertificateConfig_basic(rName, key, certificate),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyCertificateExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfelbproxy.ResourceProxy, proxyResourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(proxyResourceName, plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

// TestAccELBProxyProxyCertificate_withTLSListener associates a certificate with a proxy that has a plain HTTP listener,
// then switches the proxy configuration to a TLS listener that uses it.
// The service rejects a proxy configuration that references a certificate that isn't associated.
func TestAccELBProxyProxyCertificate_withTLSListener(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.CertificateAssociation
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_elbproxy_proxy_certificate.test"
	proxyResourceName := "aws_elbproxy_proxy.test"
	key := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate := acctest.TLSRSAX509SelfSignedCertificatePEM(t, key, acctest.RandomDomain(t).String())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckProxyCertificateDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccProxyCertificateConfig_basic(rName, key, certificate),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyCertificateExists(ctx, t, resourceName, &v),
				),
			},
			{
				Config: testAccProxyCertificateConfig_tlsListener(rName, key, certificate),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckProxyCertificateExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(proxyResourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(proxyResourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.ProxyStatusCodeActive)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.CertificateAssociationStatusCodeActive)),
				},
			},
		},
	})
}

func testAccCheckProxyCertificateDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_elbproxy_proxy_certificate" {
				continue
			}

			ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
			conn := acctest.ProviderMeta(ctx, t).ELBProxyClient(ctx)

			_, err := tfelbproxy.FindCertificateAssociationByTwoPartKey(ctx, conn, rs.Primary.Attributes["proxy_arn"], rs.Primary.Attributes[names.AttrCertificateARN])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return create.Error(names.ELBProxy, create.ErrActionCheckingDestroyed, tfelbproxy.ResNameProxyCertificate, rs.Primary.Attributes[names.AttrCertificateARN], err)
			}

			return create.Error(names.ELBProxy, create.ErrActionCheckingDestroyed, tfelbproxy.ResNameProxyCertificate, rs.Primary.Attributes[names.AttrCertificateARN], errors.New("not destroyed"))
		}

		return testAccCheckProxyDestroy(ctx, t)(s)
	}
}

func testAccCheckProxyCertificateExists(ctx context.Context, t *testing.T, n string, v *awstypes.CertificateAssociation) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return create.Error(names.ELBProxy, create.ErrActionCheckingExistence, tfelbproxy.ResNameProxyCertificate, n, errors.New("not found"))
		}

		ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
		conn := acctest.ProviderMeta(ctx, t).ELBProxyClient(ctx)

		output, err := tfelbproxy.FindCertificateAssociationByTwoPartKey(ctx, conn, rs.Primary.Attributes["proxy_arn"], rs.Primary.Attributes[names.AttrCertificateARN])
		if err != nil {
			return create.Error(names.ELBProxy, create.ErrActionCheckingExistence, tfelbproxy.ResNameProxyCertificate, rs.Primary.Attributes[names.AttrCertificateARN], err)
		}

		*v = *output

		return nil
	}
}

func testAccProxyCertificateImportStateIDFunc(resourceName string) resource.ImportStateIdFunc {
	return acctest.AttrsImportStateIdFunc(resourceName, ",", "proxy_arn", names.AttrCertificateARN)
}

func testAccProxyCertificateConfig_certificate(key, certificate string) string {
	return fmt.Sprintf(`
resource "aws_acm_certificate" "test" {
  certificate_body = "%[1]s"
  private_key      = "%[2]s"
}

resource "aws_elbproxy_proxy_certificate" "test" {
  proxy_arn       = aws_elbproxy_proxy.test.arn
  certificate_arn = aws_acm_certificate.test.arn
}
`, acctest.TLSPEMEscapeNewlines(certificate), acctest.TLSPEMEscapeNewlines(key))
}

func testAccProxyCertificateConfig_basic(rName, key, certificate string) string {
	return acctest.ConfigCompose(testAccProxyConfig_basic(rName), testAccProxyCertificateConfig_certificate(key, certificate))
}

// testAccProxyCertificateConfig_tlsListener switches the proxy to a TLS listener that references the associated certificate.
func testAccProxyCertificateConfig_tlsListener(rName, key, certificate string) string {
	return acctest.ConfigCompose(
		testAccProxyConfig_proxy(rName, testAccProxyEnvoyBootstrapTLS("aws_acm_certificate.test.arn"), "", testAccProxyNetworkConfiguration(0, 0, 1)),
		testAccProxyCertificateConfig_certificate(key, certificate),
	)
}
