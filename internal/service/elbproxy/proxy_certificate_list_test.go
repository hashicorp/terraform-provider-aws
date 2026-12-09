// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbproxy_test

import (
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/elbproxy/types"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	tfquerycheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/querycheck"
	tfqueryfilter "github.com/hashicorp/terraform-provider-aws/internal/acctest/queryfilter"
	tfstatecheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/statecheck"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccELBProxyProxyCertificate_List_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName1 := "aws_elbproxy_proxy_certificate.test[0]"
	resourceName2 := "aws_elbproxy_proxy_certificate.test[1]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()
	configVariables := testAccProxyCertificateListConfigVariables(t, rName, 2)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0)},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		CheckDestroy:             testAccCheckProxyCertificateDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ProxyCertificate/list_basic/"),
				ConfigVariables: configVariables,
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					identity2.GetIdentity(resourceName2),
				},
			},
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/ProxyCertificate/list_basic/"),
				ConfigVariables: configVariables,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("aws_elbproxy_proxy_certificate.test", 2),

					tfquerycheck.ExpectIdentityFunc("aws_elbproxy_proxy_certificate.test", identity1.Checks()),
					querycheck.ExpectResourceDisplayName("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), checkCertificateARN()),
					tfquerycheck.ExpectNoResourceObject("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks())),

					tfquerycheck.ExpectIdentityFunc("aws_elbproxy_proxy_certificate.test", identity2.Checks()),
					querycheck.ExpectResourceDisplayName("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity2.Checks()), checkCertificateARN()),
					tfquerycheck.ExpectNoResourceObject("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity2.Checks())),
				},
			},
		},
	})
}

func TestAccELBProxyProxyCertificate_List_includeResource(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_elbproxy_proxy_certificate.test[0]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	identity := tfstatecheck.Identity()
	configVariables := testAccProxyCertificateListConfigVariables(t, rName, 1)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0)},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		CheckDestroy:             testAccCheckProxyCertificateDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ProxyCertificate/list_include_resource/"),
				ConfigVariables: configVariables,
				ConfigStateChecks: []statecheck.StateCheck{
					identity.GetIdentity(resourceName),
				},
			},
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/ProxyCertificate/list_include_resource/"),
				ConfigVariables: configVariables,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("aws_elbproxy_proxy_certificate.test", 1),

					tfquerycheck.ExpectIdentityFunc("aws_elbproxy_proxy_certificate.test", identity.Checks()),
					querycheck.ExpectResourceDisplayName("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity.Checks()), checkCertificateARN()),
					querycheck.ExpectResourceKnownValues("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrCertificateARN), checkCertificateARN()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrCreatedAt), knownvalue.NotNull()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("proxy_arn"), checkProxyCertificateProxyARN(rName)),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.CertificateAssociationStatusCodeActive)),
					}),
				},
			},
		},
	})
}

func TestAccELBProxyProxyCertificate_List_regionOverride(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName1 := "aws_elbproxy_proxy_certificate.test[0]"
	resourceName2 := "aws_elbproxy_proxy_certificate.test[1]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()
	configVariables := testAccProxyCertificateListConfigVariables(t, rName, 2)
	configVariables[names.AttrRegion] = config.StringVariable(acctest.AlternateRegion())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0)},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ELBProxyServiceID),
		CheckDestroy:             testAccCheckProxyCertificateDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ProxyCertificate/list_region_override/"),
				ConfigVariables: configVariables,
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					statecheck.ExpectKnownValue(resourceName1, tfjsonpath.New("proxy_arn"), checkProxyCertificateProxyARNAlternateRegion(rName)),

					identity2.GetIdentity(resourceName2),
					statecheck.ExpectKnownValue(resourceName2, tfjsonpath.New("proxy_arn"), checkProxyCertificateProxyARNAlternateRegion(rName)),
				},
			},
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/ProxyCertificate/list_region_override/"),
				ConfigVariables: configVariables,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength("aws_elbproxy_proxy_certificate.test", 2),

					tfquerycheck.ExpectIdentityFunc("aws_elbproxy_proxy_certificate.test", identity1.Checks()),
					querycheck.ExpectResourceDisplayName("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), checkCertificateARNAlternateRegion()),

					tfquerycheck.ExpectIdentityFunc("aws_elbproxy_proxy_certificate.test", identity2.Checks()),
					querycheck.ExpectResourceDisplayName("aws_elbproxy_proxy_certificate.test", tfqueryfilter.ByResourceIdentityFunc(identity2.Checks()), checkCertificateARNAlternateRegion()),
				},
			},
		},
	})
}

// testAccProxyCertificateListConfigVariables returns the variables for the list test configurations,
// with one self-signed certificate per association.
func testAccProxyCertificateListConfigVariables(t *testing.T, rName string, n int) config.Variables {
	t.Helper()

	certificatePEMs := make([]config.Variable, n)
	privateKeyPEMs := make([]config.Variable, n)
	for i := range n {
		privateKeyPEM := acctest.TLSRSAPrivateKeyPEM(t, 2048)
		certificatePEM := acctest.TLSRSAX509SelfSignedCertificatePEM(t, privateKeyPEM, acctest.RandomDomain(t).String())
		certificatePEMs[i] = config.StringVariable(certificatePEM)
		privateKeyPEMs[i] = config.StringVariable(privateKeyPEM)
	}

	return config.Variables{
		acctest.CtRName:    config.StringVariable(rName),
		"certificate_pems": config.ListVariable(certificatePEMs...),
		"private_key_pems": config.ListVariable(privateKeyPEMs...),
	}
}

func checkCertificateARN() knownvalue.Check {
	return tfknownvalue.RegionalARNRegexp("acm", regexache.MustCompile(`certificate/.+`))
}

func checkCertificateARNAlternateRegion() knownvalue.Check {
	return tfknownvalue.RegionalARNAlternateRegionRegexp("acm", regexache.MustCompile(`certificate/.+`))
}

func checkProxyCertificateProxyARN(name string) knownvalue.Check {
	return tfknownvalue.RegionalARNRegexp("elasticloadbalancing", regexache.MustCompile(`proxy/`+name+`:[0-9a-f]{16}`))
}

func checkProxyCertificateProxyARNAlternateRegion(name string) knownvalue.Check {
	return tfknownvalue.RegionalARNAlternateRegionRegexp("elasticloadbalancing", regexache.MustCompile(`proxy/`+name+`:[0-9a-f]{16}`))
}
