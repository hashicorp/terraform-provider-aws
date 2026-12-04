// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfsecurityagent "github.com/hashicorp/terraform-provider-aws/internal/service/securityagent"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAgentSpaceAllTargetDomainsRemoved(t *testing.T) {
	t.Parallel()

	one := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("td-1")})
	empty := types.SetValueMust(types.StringType, []attr.Value{})
	null := types.SetNull(types.StringType)
	unknown := types.SetUnknown(types.StringType)

	testCases := map[string]struct {
		state, plan types.Set
		want        bool
	}{
		"remove all, null":   {state: one, plan: null, want: true},
		"remove all, empty":  {state: one, plan: empty, want: true},
		"unknown plan":       {state: one, plan: unknown, want: false},
		"unchanged":          {state: one, plan: one, want: false},
		"add to empty state": {state: null, plan: one, want: false},
		"null to null":       {state: null, plan: null, want: false},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := tfsecurityagent.AllTargetDomainsRemoved(tc.state, tc.plan); got != tc.want {
				t.Errorf("got %t, want %t", got, tc.want)
			}
		})
	}
}

func TestAccSecurityAgentAgentSpace_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrSet(resourceName, "agent_space_id"),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "securityagent", regexache.MustCompile(`agent-space/.+`)),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckNoResourceAttr(resourceName, names.AttrDescription),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "target_domain_ids.#", "0"),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrCreatedAt),
					resource.TestCheckResourceAttrSet(resourceName, "updated_at"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
			},
		},
	})
}

func TestAccSecurityAgentAgentSpace_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfsecurityagent.ResourceAgentSpace, resourceName),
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

func TestAccSecurityAgentAgentSpace_name(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName1 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rName2 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_basic(rName1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName1),
				),
			},
			{
				Config: testAccAgentSpaceConfig_basic(rName2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName2),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
			},
		},
	})
}

func TestAccSecurityAgentAgentSpace_description(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_description(rName, "initial description"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "initial description"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
			},
			{
				Config: testAccAgentSpaceConfig_description(rName, "updated description"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "updated description"),
				),
			},
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckNoResourceAttr(resourceName, names.AttrDescription),
				),
			},
		},
	})
}

func TestAccSecurityAgentAgentSpace_kmsKeyID(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_kmsKeyID(rName, "test1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrKMSKeyID, "aws_kms_key.test1", names.AttrARN),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
			},
			{
				Config: testAccAgentSpaceConfig_kmsKeyID(rName, "test2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrKMSKeyID, "aws_kms_key.test2", names.AttrARN),
				),
			},
		},
	})
}

func TestAccSecurityAgentAgentSpace_awsResources(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_awsResources(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.0.iam_roles.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "aws_resources.0.iam_roles.*", "aws_iam_role.test", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.0.vpcs.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "aws_resources.0.vpcs.0.vpc_arn", "aws_vpc.test", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.0.vpcs.0.subnet_arns.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "aws_resources.0.vpcs.0.subnet_arns.*", "aws_subnet.test.0", names.AttrARN),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "aws_resources.0.vpcs.0.subnet_arns.*", "aws_subnet.test.1", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.0.vpcs.0.security_group_arns.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "aws_resources.0.vpcs.0.security_group_arns.*", "aws_security_group.test", names.AttrARN),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
			},
			{
				Config: testAccAgentSpaceConfig_awsResources(rName, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.0.iam_roles.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.0.vpcs.#", "1"),
				),
			},
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "aws_resources.#", "0"),
				),
			},
		},
	})
}

func TestAccSecurityAgentAgentSpace_codeReviewSettings(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_codeReviewSettings(rName, true, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.0.controls_scanning", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.0.general_purpose_scanning", acctest.CtFalse),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
			},
			{
				Config: testAccAgentSpaceConfig_codeReviewSettings(rName, false, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.0.controls_scanning", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.0.general_purpose_scanning", acctest.CtTrue),
				),
			},
			{
				Config: testAccAgentSpaceConfig_codeReviewSettings(rName, false, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.0.controls_scanning", acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.0.general_purpose_scanning", acctest.CtFalse),
				),
			},
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "code_review_settings.#", "0"),
				),
			},
		},
	})
}

func TestAccSecurityAgentAgentSpace_targetDomainIDs(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	domainName1 := acctest.RandomDomainName(t)
	domainName2 := acctest.RandomDomainName(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_targetDomainIDs(rName, domainName1, domainName2, "test1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "target_domain_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "target_domain_ids.*", "aws_securityagent_target_domain.test1", "target_domain_id"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
			},
			{
				Config: testAccAgentSpaceConfig_targetDomainIDs(rName, domainName1, domainName2, "test1", "test2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "target_domain_ids.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "target_domain_ids.*", "aws_securityagent_target_domain.test1", "target_domain_id"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "target_domain_ids.*", "aws_securityagent_target_domain.test2", "target_domain_id"),
				),
			},
			{
				Config: testAccAgentSpaceConfig_targetDomainIDs(rName, domainName1, domainName2, "test2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "target_domain_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(resourceName, "target_domain_ids.*", "aws_securityagent_target_domain.test2", "target_domain_id"),
				),
			},
			{
				Config: testAccAgentSpaceConfig_targetDomainIDs(rName, domainName1, domainName2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckNoResourceAttr(resourceName, "target_domain_ids.#"),
				),
			},
		},
	})
}

func testAccCheckAgentSpaceDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).SecurityAgentClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_securityagent_agent_space" {
				continue
			}

			_, err := tfsecurityagent.FindAgentSpaceByID(ctx, conn, rs.Primary.Attributes["agent_space_id"])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Security Agent Agent Space %s still exists", rs.Primary.Attributes["agent_space_id"])
		}

		return nil
	}
}

func testAccCheckAgentSpaceExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).SecurityAgentClient(ctx)

		_, err := tfsecurityagent.FindAgentSpaceByID(ctx, conn, rs.Primary.Attributes["agent_space_id"])

		return err
	}
}

func testAccAgentSpaceConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_securityagent_agent_space" "test" {
  name = %[1]q
}
`, rName)
}

// The target domains always exist; domainRefs picks which ones the agent space uses.
func testAccAgentSpaceConfig_targetDomainIDs(rName, domainName1, domainName2 string, domainRefs ...string) string {
	ids := "null"
	if len(domainRefs) > 0 {
		ids = "["
		for i, ref := range domainRefs {
			if i > 0 {
				ids += ", "
			}
			ids += fmt.Sprintf("aws_securityagent_target_domain.%s.target_domain_id", ref)
		}
		ids += "]"
	}

	return fmt.Sprintf(`
resource "aws_securityagent_target_domain" "test1" {
  domain_name         = %[2]q
  verification_method = "DNS_TXT"
}

resource "aws_securityagent_target_domain" "test2" {
  domain_name         = %[3]q
  verification_method = "DNS_TXT"
}

resource "aws_securityagent_agent_space" "test" {
  name              = %[1]q
  target_domain_ids = %[4]s
}
`, rName, domainName1, domainName2, ids)
}

func testAccAgentSpaceConfig_description(rName, description string) string {
	return fmt.Sprintf(`
resource "aws_securityagent_agent_space" "test" {
  name        = %[1]q
  description = %[2]q
}
`, rName, description)
}

func testAccAgentSpaceConfig_codeReviewSettings(rName string, controlsScanning, generalPurposeScanning bool) string {
	return fmt.Sprintf(`
resource "aws_securityagent_agent_space" "test" {
  name = %[1]q

  code_review_settings {
    controls_scanning        = %[2]t
    general_purpose_scanning = %[3]t
  }
}
`, rName, controlsScanning, generalPurposeScanning)
}

// Two keys are created so that the key used by the agent space can be swapped.
func testAccAgentSpaceConfig_kmsKeyID(rName, keyName string) string {
	return fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

data "aws_iam_session_context" "current" {
  arn = data.aws_caller_identity.current.arn
}

locals {
  agent_space_arn = "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*"
  via_service     = "securityagent.${data.aws_region.current.region}.${data.aws_partition.current.dns_suffix}"
}

data "aws_iam_policy_document" "kms" {
  statement {
    sid       = "EnableIAMPermissions"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:${data.aws_partition.current.partition}:iam::${data.aws_caller_identity.current.account_id}:root"]
    }
  }

  statement {
    sid       = "AllowKeyMetadataValidationForAgentSpaces"
    actions   = ["kms:DescribeKey"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = [data.aws_iam_session_context.current.issuer_arn]
    }

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = [local.via_service]
    }
  }

  statement {
    sid = "AllowUseOfHierarchicalKeyringForAgentSpaces"
    actions = [
      "kms:GenerateDataKeyWithoutPlaintext",
      "kms:ReEncryptTo",
      "kms:ReEncryptFrom",
      "kms:Decrypt",
    ]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = [data.aws_iam_session_context.current.issuer_arn]
    }

    condition {
      test     = "StringLike"
      variable = "kms:EncryptionContext:aws:securityagent:agent-space"
      values   = [local.agent_space_arn]
    }

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = [local.via_service]
    }
  }

  statement {
    sid = "AllowAsynchronousDataAccessForAgentSpaces"
    actions = [
      "kms:GenerateDataKeyWithoutPlaintext",
      "kms:Decrypt",
      "kms:ReEncryptTo",
      "kms:ReEncryptFrom",
    ]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["securityagent.${data.aws_partition.current.dns_suffix}"]
    }

    condition {
      test     = "StringLike"
      variable = "kms:EncryptionContext:aws:securityagent:agent-space"
      values   = [local.agent_space_arn]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = [local.agent_space_arn]
    }
  }

  statement {
    sid       = "AllowAsynchronousDataAccessForCodeRemediation"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["securityagent.${data.aws_partition.current.dns_suffix}"]
    }
  }
}

resource "aws_kms_key" "test1" {
  description             = "%[1]s-1"
  deletion_window_in_days = 7
  policy                  = data.aws_iam_policy_document.kms.json
}

resource "aws_kms_key" "test2" {
  description             = "%[1]s-2"
  deletion_window_in_days = 7
  policy                  = data.aws_iam_policy_document.kms.json
}

resource "aws_securityagent_agent_space" "test" {
  name       = %[1]q
  kms_key_id = aws_kms_key.%[2]s.arn
}
`, rName, keyName)
}

func testAccAgentSpaceConfig_awsResources(rName string, withIAMRole bool) string {
	iamRoles := "null"
	if withIAMRole {
		iamRoles = "[aws_iam_role.test.arn]"
	}

	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 2), fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["securityagent.${data.aws_partition.current.dns_suffix}"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }
  }
}

resource "aws_iam_role" "test" {
  name               = %[1]q
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_security_group" "test" {
  name   = %[1]q
  vpc_id = aws_vpc.test.id
}

resource "aws_securityagent_agent_space" "test" {
  name = %[1]q

  aws_resources {
    iam_roles = %[2]s

    vpcs {
      vpc_arn             = aws_vpc.test.arn
      subnet_arns         = aws_subnet.test[*].arn
      security_group_arns = [aws_security_group.test.arn]
    }
  }
}
`, rName, iamRoles))
}
