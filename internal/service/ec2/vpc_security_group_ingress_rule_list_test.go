// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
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

func TestAccVPCSecurityGroupIngressRule_List_basic(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_vpc_security_group_ingress_rule.test[0]"
	resourceName2 := "aws_vpc_security_group_ingress_rule.test[1]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	ruleID1 := tfstatecheck.StateValue()
	ruleID2 := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecurityGroupIngressRuleDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_basic"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					ruleID1.GetStateValue(resourceName1, tfjsonpath.New(names.AttrID)),
					ruleID2.GetStateValue(resourceName2, tfjsonpath.New(names.AttrID)),
				},
			},
			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_basic"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ruleID1.ValueCheck(),
					}),
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ruleID2.ValueCheck(),
					}),
					querycheck.ExpectResourceDisplayName("aws_vpc_security_group_ingress_rule.test", queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ruleID1.ValueCheck(),
					}), ruleID1.ValueCheck()),
					querycheck.ExpectResourceDisplayName("aws_vpc_security_group_ingress_rule.test", queryfilter.ByResourceIdentity(map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ruleID2.ValueCheck(),
					}), ruleID2.ValueCheck()),
				},
			},
		},
	})
}

func TestAccVPCSecurityGroupIngressRule_List_filter(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_vpc_security_group_ingress_rule.expected[0]"
	resourceName2 := "aws_vpc_security_group_ingress_rule.expected[1]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	ruleID1 := tfstatecheck.StateValue()
	ruleID2 := tfstatecheck.StateValue()
	notExpectedRuleID1 := tfstatecheck.StateValue()
	notExpectedRuleID2 := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecurityGroupIngressRuleDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_filter"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					ruleID1.GetStateValue(resourceName1, tfjsonpath.New(names.AttrID)),
					ruleID2.GetStateValue(resourceName2, tfjsonpath.New(names.AttrID)),
					notExpectedRuleID1.GetStateValue("aws_vpc_security_group_ingress_rule.not_expected[0]", tfjsonpath.New(names.AttrID)),
					notExpectedRuleID2.GetStateValue("aws_vpc_security_group_ingress_rule.not_expected[1]", tfjsonpath.New(names.AttrID)),
				},
			},
			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_filter"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ruleID1.ValueCheck(),
					}),
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ruleID2.ValueCheck(),
					}),
					querycheck.ExpectNoIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        notExpectedRuleID1.ValueCheck(),
					}),
					querycheck.ExpectNoIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        notExpectedRuleID2.ValueCheck(),
					}),
				},
			},
		},
	})
}

func TestAccVPCSecurityGroupIngressRule_List_excludeEgress(t *testing.T) {
	ctx := acctest.Context(t)

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	ingressRuleID1 := tfstatecheck.StateValue()
	ingressRuleID2 := tfstatecheck.StateValue()
	egressRuleID1 := tfstatecheck.StateValue()
	egressRuleID2 := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecurityGroupIngressRuleDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_exclude_egress"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					ingressRuleID1.GetStateValue("aws_vpc_security_group_ingress_rule.test[0]", tfjsonpath.New(names.AttrID)),
					ingressRuleID2.GetStateValue("aws_vpc_security_group_ingress_rule.test[1]", tfjsonpath.New(names.AttrID)),
					egressRuleID1.GetStateValue("aws_vpc_security_group_egress_rule.test[0]", tfjsonpath.New(names.AttrID)),
					egressRuleID2.GetStateValue("aws_vpc_security_group_egress_rule.test[1]", tfjsonpath.New(names.AttrID)),
				},
			},
			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_exclude_egress"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ingressRuleID1.ValueCheck(),
					}),
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        ingressRuleID2.ValueCheck(),
					}),
					querycheck.ExpectNoIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        egressRuleID1.ValueCheck(),
					}),
					querycheck.ExpectNoIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        egressRuleID2.ValueCheck(),
					}),
				},
			},
		},
	})
}

func TestAccVPCSecurityGroupIngressRule_List_filterByRuleIDs(t *testing.T) {
	ctx := acctest.Context(t)

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	expectedRuleID := tfstatecheck.StateValue()
	notExpectedRuleID := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecurityGroupIngressRuleDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_filter_rule_ids"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					expectedRuleID.GetStateValue("aws_vpc_security_group_ingress_rule.test[0]", tfjsonpath.New(names.AttrID)),
					notExpectedRuleID.GetStateValue("aws_vpc_security_group_ingress_rule.test[1]", tfjsonpath.New(names.AttrID)),
				},
			},
			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_filter_rule_ids"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        expectedRuleID.ValueCheck(),
					}),
					querycheck.ExpectNoIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.Region()),
						names.AttrID:        notExpectedRuleID.ValueCheck(),
					}),
				},
			},
		},
	})
}

func TestAccVPCSecurityGroupIngressRule_List_includeResource(t *testing.T) {
	ctx := acctest.Context(t)

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	identityTCP := tfstatecheck.Identity()
	identityAllProtocols := tfstatecheck.Identity()
	identityIPv6 := tfstatecheck.Identity()
	identityReferencedSG := tfstatecheck.Identity()
	identityPrefixList := tfstatecheck.Identity()
	securityGroupID := tfstatecheck.StateValue()
	referencedSecurityGroupID := tfstatecheck.StateValue()
	prefixListID := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSecurityGroupIngressRuleDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_include_resource"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					identityTCP.GetIdentity("aws_vpc_security_group_ingress_rule.tcp"),
					identityAllProtocols.GetIdentity("aws_vpc_security_group_ingress_rule.all_protocols"),
					identityIPv6.GetIdentity("aws_vpc_security_group_ingress_rule.ipv6"),
					identityReferencedSG.GetIdentity("aws_vpc_security_group_ingress_rule.referenced_sg"),
					identityPrefixList.GetIdentity("aws_vpc_security_group_ingress_rule.prefix_list"),
					securityGroupID.GetStateValue("aws_security_group.test", tfjsonpath.New(names.AttrID)),
					referencedSecurityGroupID.GetStateValue("aws_security_group.referenced", tfjsonpath.New(names.AttrID)),
					prefixListID.GetStateValue("aws_ec2_managed_prefix_list.test", tfjsonpath.New(names.AttrID)),
				},
			},
			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_include_resource"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					tfquerycheck.ExpectIdentityFunc("aws_vpc_security_group_ingress_rule.test", identityTCP.Checks()),
					tfquerycheck.ExpectIdentityFunc("aws_vpc_security_group_ingress_rule.test", identityAllProtocols.Checks()),
					tfquerycheck.ExpectIdentityFunc("aws_vpc_security_group_ingress_rule.test", identityIPv6.Checks()),
					tfquerycheck.ExpectIdentityFunc("aws_vpc_security_group_ingress_rule.test", identityReferencedSG.Checks()),
					tfquerycheck.ExpectIdentityFunc("aws_vpc_security_group_ingress_rule.test", identityPrefixList.Checks()),
					querycheck.ExpectResourceDisplayName("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityTCP.Checks()), knownvalue.StringRegexp(regexache.MustCompile(`^`+rName+`-tcp \(sgr-.+\)$`))),
					querycheck.ExpectResourceDisplayName("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityAllProtocols.Checks()), knownvalue.StringRegexp(regexache.MustCompile(`^`+rName+`-all_protocols \(sgr-.+\)$`))),
					querycheck.ExpectResourceDisplayName("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityIPv6.Checks()), knownvalue.StringRegexp(regexache.MustCompile(`^`+rName+`-ipv6 \(sgr-.+\)$`))),
					querycheck.ExpectResourceDisplayName("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityReferencedSG.Checks()), knownvalue.StringRegexp(regexache.MustCompile(`^`+rName+`-referenced_sg \(sgr-.+\)$`))),
					querycheck.ExpectResourceDisplayName("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityPrefixList.Checks()), knownvalue.StringRegexp(regexache.MustCompile(`^`+rName+`-prefix_list \(sgr-.+\)$`))),
					querycheck.ExpectResourceKnownValues("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityTCP.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("ec2", regexache.MustCompile(`security-group-rule/sgr-.+`))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv4"), knownvalue.StringExact("10.0.0.0/24")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv6"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrDescription), knownvalue.StringExact(rName)),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("from_port"), knownvalue.Int64Exact(80)),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("ip_protocol"), knownvalue.StringExact("tcp")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("prefix_list_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("referenced_security_group_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_id"), securityGroupID.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_rule_id"), knownvalue.NotNull()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-tcp"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTagsAll), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-tcp"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("to_port"), knownvalue.Int64Exact(80)),
					}),
					querycheck.ExpectResourceKnownValues("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityAllProtocols.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("ec2", regexache.MustCompile(`security-group-rule/sgr-.+`))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv4"), knownvalue.StringExact("10.0.1.0/24")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv6"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("from_port"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("ip_protocol"), knownvalue.StringExact("-1")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("prefix_list_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("referenced_security_group_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_id"), securityGroupID.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_rule_id"), knownvalue.NotNull()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-all_protocols"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTagsAll), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-all_protocols"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("to_port"), knownvalue.Null()),
					}),
					querycheck.ExpectResourceKnownValues("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityIPv6.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("ec2", regexache.MustCompile(`security-group-rule/sgr-.+`))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv4"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv6"), knownvalue.StringExact("2001:db8::/64")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("from_port"), knownvalue.Int64Exact(443)),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("ip_protocol"), knownvalue.StringExact("tcp")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("prefix_list_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("referenced_security_group_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_id"), securityGroupID.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_rule_id"), knownvalue.NotNull()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-ipv6"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTagsAll), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-ipv6"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("to_port"), knownvalue.Int64Exact(443)),
					}),
					querycheck.ExpectResourceKnownValues("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityReferencedSG.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("ec2", regexache.MustCompile(`security-group-rule/sgr-.+`))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv4"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv6"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("from_port"), knownvalue.Int64Exact(22)),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("ip_protocol"), knownvalue.StringExact("tcp")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("prefix_list_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("referenced_security_group_id"), referencedSecurityGroupID.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_id"), securityGroupID.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_rule_id"), knownvalue.NotNull()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-referenced_sg"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTagsAll), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-referenced_sg"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("to_port"), knownvalue.Int64Exact(22)),
					}),
					querycheck.ExpectResourceKnownValues("aws_vpc_security_group_ingress_rule.test", tfqueryfilter.ByResourceIdentityFunc(identityPrefixList.Checks()), []querycheck.KnownValueCheck{
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("ec2", regexache.MustCompile(`security-group-rule/sgr-.+`))),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv4"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("cidr_ipv6"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("from_port"), knownvalue.Int64Exact(8080)),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("ip_protocol"), knownvalue.StringExact("tcp")),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("prefix_list_id"), prefixListID.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("referenced_security_group_id"), knownvalue.Null()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_id"), securityGroupID.ValueCheck()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("security_group_rule_id"), knownvalue.NotNull()),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-prefix_list"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New(names.AttrTagsAll), knownvalue.MapExact(map[string]knownvalue.Check{
							"Name": knownvalue.StringExact(rName + "-prefix_list"),
						})),
						tfquerycheck.KnownValueCheck(tfjsonpath.New("to_port"), knownvalue.Int64Exact(8080)),
					}),
				},
			},
		},
	})
}

func TestAccVPCSecurityGroupIngressRule_List_regionOverride(t *testing.T) {
	ctx := acctest.Context(t)

	resourceName1 := "aws_vpc_security_group_ingress_rule.test[0]"
	resourceName2 := "aws_vpc_security_group_ingress_rule.test[1]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	ruleID1 := tfstatecheck.StateValue()
	ruleID2 := tfstatecheck.StateValue()

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckMultipleRegion(t, 2) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		CheckDestroy:             testAccCheckSecurityGroupIngressRuleDestroy(ctx, t),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			// Step 1: Setup
			{
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_region_override"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					"region":         config.StringVariable(acctest.AlternateRegion()),
				},
				ConfigStateChecks: []statecheck.StateCheck{
					ruleID1.GetStateValue(resourceName1, tfjsonpath.New(names.AttrID)),
					ruleID2.GetStateValue(resourceName2, tfjsonpath.New(names.AttrID)),
				},
			},
			// Step 2: Query
			{
				Query:           true,
				ConfigDirectory: config.StaticDirectory("testdata/SecurityGroupIngressRule/list_region_override"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"resource_count": config.IntegerVariable(2),
					"region":         config.StringVariable(acctest.AlternateRegion()),
				},
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.AlternateRegion()),
						names.AttrID:        ruleID1.ValueCheck(),
					}),
					querycheck.ExpectIdentity("aws_vpc_security_group_ingress_rule.test", map[string]knownvalue.Check{
						names.AttrAccountID: tfknownvalue.AccountID(),
						names.AttrRegion:    knownvalue.StringExact(acctest.AlternateRegion()),
						names.AttrID:        ruleID2.ValueCheck(),
					}),
				},
			},
		},
	})
}
