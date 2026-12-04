// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfsecurityagent "github.com/hashicorp/terraform-provider-aws/internal/service/securityagent"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// The domains used here are never verified; ownership verification is only required to run pentests.

func TestAccSecurityAgentTargetDomain_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_target_domain.test"
	domainName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckTargetDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccTargetDomainConfig_basic(domainName, "DNS_TXT"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetDomainExists(ctx, t, resourceName),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "securityagent", regexache.MustCompile(`target-domain/.+`)),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrCreatedAt),
					resource.TestCheckResourceAttr(resourceName, names.AttrDomainName, domainName),
					resource.TestCheckResourceAttrSet(resourceName, "target_domain_id"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.dns_txt.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "verification_details.0.dns_txt.0.dns_record_name"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.dns_txt.0.dns_record_type", "TXT"),
					resource.TestCheckResourceAttrSet(resourceName, "verification_details.0.dns_txt.0.token"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.http_route.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "verification_method", "DNS_TXT"),
					resource.TestCheckResourceAttr(resourceName, "verification_status", "PENDING"),
					resource.TestCheckNoResourceAttr(resourceName, "verified_at"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "target_domain_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "target_domain_id",
			},
		},
	})
}

func TestAccSecurityAgentTargetDomain_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_target_domain.test"
	domainName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckTargetDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccTargetDomainConfig_basic(domainName, "DNS_TXT"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetDomainExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfsecurityagent.ResourceTargetDomain, resourceName),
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

func TestAccSecurityAgentTargetDomain_domainName(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_target_domain.test"
	domainName1 := acctest.RandomDomainName(t)
	domainName2 := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckTargetDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccTargetDomainConfig_basic(domainName1, "DNS_TXT"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetDomainExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDomainName, domainName1),
				),
			},
			{
				Config: testAccTargetDomainConfig_basic(domainName2, "DNS_TXT"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetDomainExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDomainName, domainName2),
				),
			},
		},
	})
}

func TestAccSecurityAgentTargetDomain_verificationMethod(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_target_domain.test"
	domainName := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckTargetDomainDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccTargetDomainConfig_basic(domainName, "HTTP_ROUTE"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetDomainExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "verification_method", "HTTP_ROUTE"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.dns_txt.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.http_route.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "verification_details.0.http_route.0.route_path"),
					resource.TestCheckResourceAttrSet(resourceName, "verification_details.0.http_route.0.token"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "target_domain_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "target_domain_id",
			},
			{
				Config: testAccTargetDomainConfig_basic(domainName, "DNS_TXT"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetDomainExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "verification_method", "DNS_TXT"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.dns_txt.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.http_route.#", "0"),
				),
			},
			{
				Config: testAccTargetDomainConfig_basic(domainName, "PRIVATE_VPC"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckTargetDomainExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "verification_method", "PRIVATE_VPC"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.dns_txt.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "verification_details.0.http_route.#", "0"),
				),
			},
		},
	})
}

func testAccCheckTargetDomainDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).SecurityAgentClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_securityagent_target_domain" {
				continue
			}

			_, err := tfsecurityagent.FindTargetDomainByID(ctx, conn, rs.Primary.Attributes["target_domain_id"])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Security Agent Target Domain %s still exists", rs.Primary.Attributes["target_domain_id"])
		}

		return nil
	}
}

func testAccCheckTargetDomainExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).SecurityAgentClient(ctx)

		_, err := tfsecurityagent.FindTargetDomainByID(ctx, conn, rs.Primary.Attributes["target_domain_id"])

		return err
	}
}

func testAccTargetDomainConfig_basic(domainName, method string) string {
	return fmt.Sprintf(`
resource "aws_securityagent_target_domain" "test" {
  domain_name         = %[1]q
  verification_method = %[2]q
}
`, domainName, method)
}
