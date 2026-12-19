// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfdevopsagent "github.com/hashicorp/terraform-provider-aws/internal/service/devopsagent"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccDevOpsAgentAgentSpace_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttrSet(resourceName, "agent_space_id"),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "aidevops", regexache.MustCompile(`agentspace/.+`)),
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

func TestAccDevOpsAgentAgentSpace_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfdevopsagent.ResourceAgentSpace, resourceName),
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

func TestAccDevOpsAgentAgentSpace_description(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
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
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "updated description"),
				),
			},
		},
	})
}

func TestAccDevOpsAgentAgentSpace_kmsKeyARN(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_kmsKeyARN(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrKMSKeyARN, "aws_kms_key.test", names.AttrARN),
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

func TestAccDevOpsAgentAgentSpace_locale(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_locale(rName, "en"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "locale", "en"),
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
				Config: testAccAgentSpaceConfig_locale(rName, "fr"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "locale", "fr"),
				),
			},
		},
	})
}

func testAccCheckAgentSpaceDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).DevOpsAgentClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_devopsagent_agent_space" {
				continue
			}

			_, err := tfdevopsagent.FindAgentSpaceByID(ctx, conn, rs.Primary.Attributes["agent_space_id"])
			if err == nil {
				return fmt.Errorf("DevOps Agent Space %s still exists", rs.Primary.Attributes["agent_space_id"])
			}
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

		conn := acctest.ProviderMeta(ctx, t).DevOpsAgentClient(ctx)

		_, err := tfdevopsagent.FindAgentSpaceByID(ctx, conn, rs.Primary.Attributes["agent_space_id"])

		return err
	}
}

func testAccAgentSpaceConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_devopsagent_agent_space" "test" {
  name = %[1]q
}
`, rName)
}

func testAccAgentSpaceConfig_description(rName, description string) string {
	return fmt.Sprintf(`
resource "aws_devopsagent_agent_space" "test" {
  name        = %[1]q
  description = %[2]q
}
`, rName, description)
}

func testAccAgentSpaceConfig_kmsKeyARN(rName string) string {
	return fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

data "aws_iam_policy_document" "test" {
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
    sid       = "AllowDevOpsAgentDescribeKey"
    actions   = ["kms:DescribeKey"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["aidevops.${data.aws_partition.current.dns_suffix}"]
    }
  }

  statement {
    sid = "AllowDevOpsAgentEncryption"
    actions = [
      "kms:Decrypt",
      "kms:Encrypt",
      "kms:GenerateDataKey*",
      "kms:ReEncrypt*",
    ]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["aidevops.${data.aws_partition.current.dns_suffix}"]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:${data.aws_partition.current.partition}:aidevops:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agentspace/*"]
    }

    condition {
      test     = "StringLike"
      variable = "kms:EncryptionContext:aws-crypto-ec:aws:aidevops:arn"
      values   = ["arn:${data.aws_partition.current.partition}:aidevops:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agentspace/*"]
    }
  }
}

resource "aws_kms_key" "test" {
  description             = %[1]q
  deletion_window_in_days = 7
  policy                  = data.aws_iam_policy_document.test.json
}

resource "aws_devopsagent_agent_space" "test" {
  name        = %[1]q
  kms_key_arn = aws_kms_key.test.arn
}
`, rName)
}

func testAccAgentSpaceConfig_locale(rName, locale string) string {
	return fmt.Sprintf(`
resource "aws_devopsagent_agent_space" "test" {
  name   = %[1]q
  locale = %[2]q
}
`, rName, locale)
}

func TestAccDevOpsAgentAgentSpace_operatorAppIAM(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_operatorAppIAM(rName, "test1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.iam.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "operator_app.0.iam.0.operator_app_role_arn", "aws_iam_role.test1", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idc.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idp.#", "0"),
					resource.TestCheckResourceAttrSet(resourceName, "operator_app.0.operator_app_url"),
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
				Config: testAccAgentSpaceConfig_operatorAppIAM(rName, "test2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "operator_app.0.iam.0.operator_app_role_arn", "aws_iam_role.test2", names.AttrARN),
					resource.TestCheckResourceAttrSet(resourceName, "operator_app.0.operator_app_url"),
				),
			},
		},
	})
}

func TestAccDevOpsAgentAgentSpace_operatorAppAddRemove(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.#", "0"),
				),
			},
			{
				Config: testAccAgentSpaceConfig_operatorAppIAM(rName, "test1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "operator_app.0.operator_app_url"),
				),
			},
			{
				Config: testAccAgentSpaceConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.#", "0"),
				),
			},
		},
	})
}

func TestAccDevOpsAgentAgentSpace_operatorAppIdP(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	var createdAt time.Time

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_operatorAppIdP(rName, "https://accounts.google.com", "client-id", "secret-1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.iam.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idp.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idp.0.issuer_url", "https://accounts.google.com"),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idp.0.client_id", "client-id"),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idp.0.provider", "okta"),
					resource.TestCheckResourceAttrSet(resourceName, "operator_app.0.operator_app_url"),
					testAccCheckOperatorAppIdPCreatedAt(ctx, t, resourceName, &createdAt, false),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "agent_space_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "agent_space_id",
				ImportStateVerifyIgnore:              []string{"operator_app.0.idp.0.client_secret"},
			},
			{
				// Only the client secret is updated in place: the flow is not disabled and enabled again.
				Config: testAccAgentSpaceConfig_operatorAppIdP(rName, "https://accounts.google.com", "client-id", "secret-2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idp.0.client_secret", "secret-2"),
					testAccCheckOperatorAppIdPCreatedAt(ctx, t, resourceName, &createdAt, true),
				),
			},
			{
				// Any other change disables the flow and enables it again.
				Config: testAccAgentSpaceConfig_operatorAppIdP(rName, "https://gitlab.com", "client-id", "secret-2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idp.0.issuer_url", "https://gitlab.com"),
					testAccCheckOperatorAppIdPCreatedAt(ctx, t, resourceName, &createdAt, false),
				),
			},
		},
	})
}

// Skipped unless the account has an IAM Identity Center instance in the Region.
func TestAccDevOpsAgentAgentSpace_operatorAppIdC(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_agent_space.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckSSOAdminInstances(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAgentSpaceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAgentSpaceConfig_operatorAppIdC(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckAgentSpaceExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "operator_app.0.idc.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "operator_app.0.idc.0.idc_application_arn"),
					resource.TestCheckResourceAttrSet(resourceName, "operator_app.0.operator_app_url"),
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

// testAccCheckOperatorAppIdPCreatedAt records the creation time of the IdP flow, or checks that it is unchanged (same) or new.
func testAccCheckOperatorAppIdPCreatedAt(ctx context.Context, t *testing.T, n string, createdAt *time.Time, same bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).DevOpsAgentClient(ctx)

		output, err := tfdevopsagent.FindOperatorAppByAgentSpaceID(ctx, conn, rs.Primary.Attributes["agent_space_id"])
		if err != nil {
			return err
		}
		if output.Idp == nil || output.Idp.CreatedAt == nil {
			return fmt.Errorf("DevOps Agent Operator App %s has no IdP flow", rs.Primary.Attributes["agent_space_id"])
		}

		switch got := *output.Idp.CreatedAt; {
		case createdAt.IsZero():
		case same && !got.Equal(*createdAt):
			return fmt.Errorf("IdP flow was created again (%s, was %s), want an in-place update", got, createdAt)
		case !same && got.Equal(*createdAt):
			return fmt.Errorf("IdP flow was not created again (%s), want disable and enable", got)
		}
		*createdAt = *output.Idp.CreatedAt

		return nil
	}
}

func testAccAgentSpaceConfig_operatorAppRoles(rName string) string {
	return fmt.Sprintf(`
data "aws_partition" "current" {}
data "aws_region" "current" {}
data "aws_caller_identity" "current" {}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole", "sts:TagSession"]

    principals {
      type        = "Service"
      identifiers = ["aidevops.${data.aws_partition.current.dns_suffix}"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:${data.aws_partition.current.partition}:aidevops:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agentspace/*"]
    }
  }
}

resource "aws_iam_role" "test1" {
  name               = "%[1]s-1"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}

resource "aws_iam_role" "test2" {
  name               = "%[1]s-2"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}
`, rName)
}

func testAccAgentSpaceConfig_operatorAppIAM(rName, activeRole string) string {
	return acctest.ConfigCompose(testAccAgentSpaceConfig_operatorAppRoles(rName), fmt.Sprintf(`
resource "aws_devopsagent_agent_space" "test" {
  name = %[1]q

  operator_app {
    iam {
      operator_app_role_arn = aws_iam_role.%[2]s.arn
    }
  }
}
`, rName, activeRole))
}

func testAccAgentSpaceConfig_operatorAppIdP(rName, issuerURL, clientID, clientSecret string) string {
	return acctest.ConfigCompose(testAccAgentSpaceConfig_operatorAppRoles(rName), fmt.Sprintf(`
resource "aws_devopsagent_agent_space" "test" {
  name = %[1]q

  operator_app {
    idp {
      issuer_url            = %[2]q
      client_id             = %[3]q
      client_secret         = %[4]q
      provider              = "okta"
      operator_app_role_arn = aws_iam_role.test1.arn
    }
  }
}
`, rName, issuerURL, clientID, clientSecret))
}

func testAccAgentSpaceConfig_operatorAppIdC(rName string) string {
	return acctest.ConfigCompose(testAccAgentSpaceConfig_operatorAppRoles(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

resource "aws_devopsagent_agent_space" "test" {
  name = %[1]q

  operator_app {
    idc {
      idc_instance_arn      = tolist(data.aws_ssoadmin_instances.test.arns)[0]
      operator_app_role_arn = aws_iam_role.test1.arn
    }
  }
}
`, rName))
}
