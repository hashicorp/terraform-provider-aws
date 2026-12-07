// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent_test

import (
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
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

func TestAccSecurityAgentTargetDomain_List_basic(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_securityagent_target_domain.test[0]"
	resourceName2 := "aws_securityagent_target_domain.test[1]"
	rName := acctest.RandomDomainName(t)

	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		CheckDestroy:             testAccCheckTargetDomainDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TargetDomain/list_basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					statecheck.ExpectKnownValue(resourceName1, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("securityagent", regexache.MustCompile(`target-domain/.+`))),

					identity2.GetIdentity(resourceName2),
					statecheck.ExpectKnownValue(resourceName2, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("securityagent", regexache.MustCompile(`target-domain/.+`))),
				},
			},

			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/TargetDomain/list_basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc("aws_securityagent_target_domain.test", identity1.Checks()),
					querycheck.ExpectResourceDisplayName("aws_securityagent_target_domain.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), knownvalue.StringExact(fmt.Sprintf("0.%s", rName))),
					tfquerycheck.ExpectNoResourceObject("aws_securityagent_target_domain.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks())),

					tfquerycheck.ExpectIdentityFunc("aws_securityagent_target_domain.test", identity2.Checks()),
					querycheck.ExpectResourceDisplayName("aws_securityagent_target_domain.test", tfqueryfilter.ByResourceIdentityFunc(identity2.Checks()), knownvalue.StringExact(fmt.Sprintf("1.%s", rName))),
					tfquerycheck.ExpectNoResourceObject("aws_securityagent_target_domain.test", tfqueryfilter.ByResourceIdentityFunc(identity2.Checks())),
				},
			},
		},
	})
}

func TestAccSecurityAgentTargetDomain_List_includeResource(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_securityagent_target_domain.test[0]"
	resourceName2 := "aws_securityagent_target_domain.test[1]"
	rName := acctest.RandomDomainName(t)

	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		CheckDestroy:             testAccCheckTargetDomainDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TargetDomain/list_include_resource/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					acctest.CtResourceTags: config.MapVariable(map[string]config.Variable{
						acctest.CtKey1: config.StringVariable(acctest.CtValue1),
					}),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					statecheck.ExpectKnownValue(resourceName1, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("securityagent", regexache.MustCompile(`target-domain/.+`))),

					identity2.GetIdentity(resourceName2),
					statecheck.ExpectKnownValue(resourceName2, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("securityagent", regexache.MustCompile(`target-domain/.+`))),
				},
			},

			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/TargetDomain/list_include_resource/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					acctest.CtResourceTags: config.MapVariable(map[string]config.Variable{
						acctest.CtKey1: config.StringVariable(acctest.CtValue1),
					}),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc("aws_securityagent_target_domain.test", identity1.Checks()),
					querycheck.ExpectResourceDisplayName("aws_securityagent_target_domain.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), knownvalue.StringExact(fmt.Sprintf("0.%s", rName))),
					querycheck.ExpectResourceKnownValues("aws_securityagent_target_domain.test", tfqueryfilter.ByResourceIdentityFunc(identity1.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("securityagent", regexache.MustCompile(`target-domain/.+`))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrCreatedAt), tfknownvalue.StringNotEmpty()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrDomainName), knownvalue.StringExact(fmt.Sprintf("0.%s", rName))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("target_domain_id"), tfknownvalue.StringNotEmpty()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("dns_txt_record_name"), tfknownvalue.StringNotEmpty()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("dns_txt_token"), tfknownvalue.StringNotEmpty()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("verification_method"), knownvalue.StringExact("DNS_TXT")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("verification_status"), tfknownvalue.StringNotEmpty()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTagsAll), knownvalue.MapExact(map[string]knownvalue.Check{
							acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
						})),
					}),
				},
			},
		},
	})
}

func TestAccSecurityAgentTargetDomain_List_regionOverride(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_securityagent_target_domain.test[0]"
	resourceName2 := "aws_securityagent_target_domain.test[1]"
	rName := acctest.RandomDomainName(t)

	identity1 := tfstatecheck.Identity()
	identity2 := tfstatecheck.Identity()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckMultipleRegion(t, 2)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		CheckDestroy:             testAccCheckTargetDomainDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/TargetDomain/list_region_override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					"region":         config.StringVariable(acctest.AlternateRegion()),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identity1.GetIdentity(resourceName1),
					statecheck.ExpectKnownValue(resourceName1, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNAlternateRegionRegexp("securityagent", regexache.MustCompile(`target-domain/.+`))),

					identity2.GetIdentity(resourceName2),
					statecheck.ExpectKnownValue(resourceName2, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNAlternateRegionRegexp("securityagent", regexache.MustCompile(`target-domain/.+`))),
				},
			},

			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/TargetDomain/list_region_override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					"region":         config.StringVariable(acctest.AlternateRegion()),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc("aws_securityagent_target_domain.test", identity1.Checks()),

					tfquerycheck.ExpectIdentityFunc("aws_securityagent_target_domain.test", identity2.Checks()),
				},
			},
		},
	})
}
