// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53_test

import (
	"fmt"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccRoute53ZoneDataSource_id(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_route53_zone.test"
	dataSourceName := "data.aws_route53_zone.test"

	fqdn := acctest.RandomFQDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_id(fqdn),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrARN, dataSourceName, names.AttrARN),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "name_servers.#", dataSourceName, "name_servers.#"),
					resource.TestCheckResourceAttrPair(resourceName, "primary_name_server", dataSourceName, "primary_name_server"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTags, dataSourceName, names.AttrTags),
					resource.TestCheckResourceAttrPair(resourceName, "enable_accelerated_recovery", dataSourceName, "enable_accelerated_recovery"),
					resource.TestCheckResourceAttrPair(resourceName, "hosted_zone_tier", dataSourceName, "hosted_zone_tier"),
				),
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_name(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_route53_zone.test"
	dataSourceName := "data.aws_route53_zone.test"

	fqdn := acctest.RandomFQDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_name(fqdn),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "name_servers.#", dataSourceName, "name_servers.#"),
					resource.TestCheckResourceAttrPair(resourceName, "primary_name_server", dataSourceName, "primary_name_server"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTags, dataSourceName, names.AttrTags),
					resource.TestCheckResourceAttrPair(resourceName, "enable_accelerated_recovery", dataSourceName, "enable_accelerated_recovery"),
					resource.TestCheckResourceAttrPair(resourceName, "hosted_zone_tier", dataSourceName, "hosted_zone_tier"),
				),
			},
		},
	})
}

// Verifies the data source works when name is set and zone_id is an empty string.
//
// This may be behavior we want to disable in the future with an ExactlyOneOf
// constraint, but because we've historically allowed it we need to continue
// doing so until a major version bump.
//
// Ref: https://github.com/hashicorp/terraform-provider-aws/issues/37683
func TestAccRoute53ZoneDataSource_name_idEmptyString(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_route53_zone.test"
	dataSourceName := "data.aws_route53_zone.test"

	fqdn := acctest.RandomFQDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_name_idEmptyString(fqdn),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "name_servers.#", dataSourceName, "name_servers.#"),
					resource.TestCheckResourceAttrPair(resourceName, "primary_name_server", dataSourceName, "primary_name_server"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTags, dataSourceName, names.AttrTags),
				),
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_tags(t *testing.T) {
	ctx := acctest.Context(t)
	rInt := acctest.RandInt(t)
	resourceName := "aws_route53_zone.test"
	dataSourceName := "data.aws_route53_zone.test"

	fqdn := acctest.RandomFQDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_tagsPrivate(fqdn, rInt),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "name_servers.#", dataSourceName, "name_servers.#"),
					resource.TestCheckResourceAttrPair(resourceName, "primary_name_server", dataSourceName, "primary_name_server"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTags, dataSourceName, names.AttrTags),
				),
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_tagsOnly(t *testing.T) {
	ctx := acctest.Context(t)
	rInt := acctest.RandInt(t)
	resourceName := "aws_route53_zone.test"
	dataSourceName := "data.aws_route53_zone.test"

	fqdn := acctest.RandomFQDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_tagsOnly(fqdn, rInt),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "name_servers.#", dataSourceName, "name_servers.#"),
					resource.TestCheckResourceAttrPair(resourceName, "primary_name_server", dataSourceName, "primary_name_server"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTags, dataSourceName, names.AttrTags),
				),
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_vpc(t *testing.T) {
	ctx := acctest.Context(t)
	rInt := acctest.RandInt(t)
	resourceName := "aws_route53_zone.test"
	dataSourceName := "data.aws_route53_zone.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_vpc(rInt),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "name_servers.#", dataSourceName, "name_servers.#"),
					resource.TestCheckResourceAttrPair(resourceName, "primary_name_server", dataSourceName, "primary_name_server"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTags, dataSourceName, names.AttrTags),
				),
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_vpcOnly(t *testing.T) {
	ctx := acctest.Context(t)
	rInt := acctest.RandInt(t)
	resourceName := "aws_route53_zone.test"
	dataSourceName := "data.aws_route53_zone.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_vpcOnly(rInt),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, names.AttrID, dataSourceName, names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrName, dataSourceName, names.AttrName),
					resource.TestCheckResourceAttrPair(resourceName, "name_servers.#", dataSourceName, "name_servers.#"),
					resource.TestCheckResourceAttrPair(resourceName, "primary_name_server", dataSourceName, "primary_name_server"),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrTags, dataSourceName, names.AttrTags),
				),
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_serviceDiscovery(t *testing.T) {
	ctx := acctest.Context(t)
	rInt := acctest.RandInt(t)
	resourceName := "aws_service_discovery_private_dns_namespace.test"
	dataSourceName := "data.aws_route53_zone.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, "servicediscovery") },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_serviceDiscovery(rInt),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, names.AttrName, resourceName, names.AttrName),
					resource.TestCheckResourceAttr(dataSourceName, "linked_service_principal", "servicediscovery.amazonaws.com"),
					resource.TestCheckResourceAttrPair(dataSourceName, "linked_service_description", resourceName, names.AttrARN),
				),
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_hostedZoneTier(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_route53_zone.test"
	dataSourceByIDName := "data.aws_route53_zone.by_id"
	dataSourceByNameName := "data.aws_route53_zone.by_name"
	fqdn := acctest.RandomFQDomainName(t)
	enabled, disabled := awstypes.ChangeGuardrailStatusEnabled, awstypes.ChangeGuardrailStatusDisabled
	// ALIAS_TARGET_CHECK is turned on by the ADVANCED tier.
	wantGuardrails := knownvalue.SetExact([]knownvalue.Check{
		testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameNsOcclusionCheck, enabled),
		testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameAliasTargetCheck, enabled),
		testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameActiveRecordCheck, enabled),
		testAccChangeGuardrailValue(awstypes.ChangeGuardrailNameActiveDelegationCheck, disabled),
	})

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_hostedZoneTier(fqdn),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(resourceName, "change_history_retention_starts_at", dataSourceByIDName, "change_history_retention_starts_at"),
					resource.TestCheckResourceAttrPair(resourceName, "change_history_retention_starts_at", dataSourceByNameName, "change_history_retention_starts_at"),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceByIDName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierAdvanced)),
					statecheck.ExpectKnownValue(dataSourceByIDName, tfjsonpath.New("change_history_status"), tfknownvalue.StringExact(awstypes.FeatureEnablementEnabled)),
					statecheck.ExpectKnownValue(dataSourceByIDName, tfjsonpath.New("change_guardrail"), wantGuardrails),
					statecheck.ExpectKnownValue(dataSourceByIDName, tfjsonpath.New("enable_public_dns_fallback"), knownvalue.Bool(false)),
					// The name lookup reads ListHostedZones, the ID lookup GetHostedZone.
					statecheck.ExpectKnownValue(dataSourceByNameName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierAdvanced)),
					statecheck.ExpectKnownValue(dataSourceByNameName, tfjsonpath.New("change_history_status"), tfknownvalue.StringExact(awstypes.FeatureEnablementEnabled)),
					statecheck.ExpectKnownValue(dataSourceByNameName, tfjsonpath.New("change_guardrail"), wantGuardrails),
					statecheck.ExpectKnownValue(dataSourceByNameName, tfjsonpath.New("enable_public_dns_fallback"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccRoute53ZoneDataSource_publicDNSFallback(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_route53_zone.test"
	zoneName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.Route53ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckZoneDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccZoneDataSourceConfig_publicDNSFallback(rName, zoneName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("hosted_zone_tier"), tfknownvalue.StringExact(awstypes.HostedZoneTierAdvanced)),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("enable_public_dns_fallback"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func testAccZoneDataSourceConfig_id(fqdn string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = %[1]q
}

data "aws_route53_zone" "test" {
  zone_id = aws_route53_zone.test.zone_id
}
`, fqdn)
}

func testAccZoneDataSourceConfig_name(fqdn string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = %[1]q
}

data "aws_route53_zone" "test" {
  name = aws_route53_zone.test.name
}
`, fqdn)
}

func testAccZoneDataSourceConfig_name_idEmptyString(fqdn string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = %[1]q
}

data "aws_route53_zone" "test" {
  zone_id = ""
  name    = aws_route53_zone.test.name
}
`, fqdn)
}

func testAccZoneDataSourceConfig_tagsPrivate(fqdn string, rInt int) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"
}

resource "aws_route53_zone" "test" {
  name = %[1]q

  vpc {
    vpc_id = aws_vpc.test.id
  }

  tags = {
    Environment = "tf-acc-test-%[2]d"
    Name        = "tf-acc-test-%[2]d"
  }
}

data "aws_route53_zone" "test" {
  name         = aws_route53_zone.test.name
  private_zone = true
  vpc_id       = aws_vpc.test.id

  tags = {
    Environment = "tf-acc-test-%[2]d"
  }
}
`, fqdn, rInt)
}

func testAccZoneDataSourceConfig_tagsOnly(fqdn string, rInt int) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = %[1]q

  tags = {
    Environment = "tf-acc-test-%[2]d"
    Name        = "tf-acc-test-%[2]d"
  }
}

data "aws_route53_zone" "test" {
  tags = {
    Environment = "tf-acc-test-%[2]d"
    Name        = "tf-acc-test-%[2]d"
  }

  depends_on = [aws_route53_zone.test]
}
`, fqdn, rInt)
}

func testAccZoneDataSourceConfig_vpc(rInt int) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = "terraform-testacc-r53-zone-data-source-%[1]d"
  }
}

resource "aws_route53_zone" "test" {
  name = "test.acc-%[1]d."

  vpc {
    vpc_id = aws_vpc.test.id
  }

  tags = {
    Environment = "dev-%[1]d"
  }
}

data "aws_route53_zone" "test" {
  name         = aws_route53_zone.test.name
  private_zone = true
  vpc_id       = aws_vpc.test.id
}
`, rInt)
}

func testAccZoneDataSourceConfig_vpcOnly(rInt int) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = "terraform-testacc-r53-zone-data-source-%[1]d"
  }
}

resource "aws_route53_zone" "test" {
  name = "test.acc-%[1]d."

  vpc {
    vpc_id = aws_vpc.test.id
  }

  tags = {
    Environment = "dev-%[1]d"
  }
}

data "aws_route53_zone" "test" {
  vpc_id = aws_vpc.test.id

  depends_on = [aws_route53_zone.test]
}
`, rInt)
}

func testAccZoneDataSourceConfig_serviceDiscovery(rInt int) string {
	return fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = "terraform-testacc-r53-zone-data-source-%[1]d"
  }
}

resource "aws_service_discovery_private_dns_namespace" "test" {
  name = "test.acc-sd-%[1]d"
  vpc  = aws_vpc.test.id
}

data "aws_route53_zone" "test" {
  name   = aws_service_discovery_private_dns_namespace.test.name
  vpc_id = aws_vpc.test.id
}
`, rInt)
}

func testAccZoneDataSourceConfig_hostedZoneTier(fqdn string) string {
	return fmt.Sprintf(`
resource "aws_route53_zone" "test" {
  name = %[1]q

  hosted_zone_tier = "ADVANCED"

  change_guardrail {
    name   = "NS_OCCLUSION_CHECK"
    status = "ENABLED"
  }

  change_guardrail {
    name   = "ACTIVE_RECORD_CHECK"
    status = "ENABLED"
  }
}

data "aws_route53_zone" "by_id" {
  zone_id = aws_route53_zone.test.zone_id
}

data "aws_route53_zone" "by_name" {
  name = aws_route53_zone.test.name

  depends_on = [aws_route53_zone.test]
}
`, fqdn)
}

func testAccZoneDataSourceConfig_publicDNSFallback(rName, zoneName string) string {
	return acctest.ConfigCompose(testAccZoneConfig_publicDNSFallback(rName, zoneName, awstypes.HostedZoneTierAdvanced, acctest.CtTrue), `
data "aws_route53_zone" "test" {
  name         = aws_route53_zone.test.name
  private_zone = true
  vpc_id       = aws_vpc.test1.id
}
`)
}
