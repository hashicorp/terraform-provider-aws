// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53globalresolver_test

import (
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccRoute53GlobalResolverManagedFirewallDomainListDataSource_byTypeName(t *testing.T) {
	ctx := acctest.Context(t)
	dataSourceName := "data.aws_route53globalresolver_managed_firewall_domain_list.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccManagedFirewallDomainListDataSourceConfig_byTypeName(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(dataSourceName, names.AttrID),
					resource.TestCheckResourceAttr(dataSourceName, names.AttrName, "Malware"),
					resource.TestCheckResourceAttrSet(dataSourceName, "managed_firewall_domain_list_id"),
					resource.TestCheckResourceAttr(dataSourceName, "managed_list_type", "THREAT"),
				),
			},
		},
	})
}

func TestAccRoute53GlobalResolverManagedFirewallDomainListDataSource_byID(t *testing.T) {
	ctx := acctest.Context(t)
	dataSourceName := "data.aws_route53globalresolver_managed_firewall_domain_list.test"
	typeDataSourceName := "data.aws_route53globalresolver_managed_firewall_domain_list.by_type"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccManagedFirewallDomainListDataSourceConfig_byID(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, names.AttrID, typeDataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(dataSourceName, names.AttrName, typeDataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(dataSourceName, "managed_firewall_domain_list_id", typeDataSourceName, "managed_firewall_domain_list_id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "managed_list_type", typeDataSourceName, "managed_list_type"),
				),
			},
		},
	})
}

func TestAccRoute53GlobalResolverManagedFirewallDomainListDataSource_invalidType(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccManagedFirewallDomainListDataSourceConfig_invalidType(),
				ExpectError: regexache.MustCompile(`(?i)managed_list_type`),
			},
		},
	})
}

func TestAccRoute53GlobalResolverManagedFirewallDomainListDataSource_notFound(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53GlobalResolverServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccManagedFirewallDomainListDataSourceConfig_notFound(),
				ExpectError: regexache.MustCompile(`(?i)ResourceNotFoundException|GR-ERR05501|No Managed Firewall Domain List|couldn't find resource`),
			},
		},
	})
}

func testAccManagedFirewallDomainListDataSourceConfig_byTypeName() string {
	return `
data "aws_route53globalresolver_managed_firewall_domain_list" "test" {
  managed_list_type = "THREAT"
  name              = "Malware"
}
`
}

func testAccManagedFirewallDomainListDataSourceConfig_byID() string {
	return `
data "aws_route53globalresolver_managed_firewall_domain_list" "by_type" {
  managed_list_type = "THREAT"
  name              = "Malware"
}

data "aws_route53globalresolver_managed_firewall_domain_list" "test" {
  managed_firewall_domain_list_id = data.aws_route53globalresolver_managed_firewall_domain_list.by_type.id
}
`
}

func testAccManagedFirewallDomainListDataSourceConfig_invalidType() string {
	return `
data "aws_route53globalresolver_managed_firewall_domain_list" "test" {
  managed_list_type = "INVALID"
}
`
}

func testAccManagedFirewallDomainListDataSourceConfig_notFound() string {
	return `
data "aws_route53globalresolver_managed_firewall_domain_list" "test" {
  managed_firewall_domain_list_id = "md-00000000000000000000000000000000"
}
`
}
