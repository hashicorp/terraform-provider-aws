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

func testAccApplication_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccConfigApplication_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrApplicationID),
					acctest.MatchResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "securityagent", regexache.MustCompile(`application/.+`)),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrRoleARN, "aws_iam_role.test", names.AttrARN),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrDomain),
					resource.TestCheckResourceAttrSet(resourceName, names.AttrName),
					resource.TestCheckNoResourceAttr(resourceName, "default_kms_key_id"),
					resource.TestCheckResourceAttr(resourceName, "idc_configuration.#", "0"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrApplicationID),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrApplicationID,
			},
		},
	})
}

func testAccApplication_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccConfigApplication_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfsecurityagent.ResourceApplication, resourceName),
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

func testAccApplication_update(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccConfigApplication_update(rName, "test1", false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrRoleARN, "aws_iam_role.test1", names.AttrARN),
					resource.TestCheckNoResourceAttr(resourceName, "default_kms_key_id"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrApplicationID),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrApplicationID,
			},
			{
				Config: testAccConfigApplication_update(rName, "test2", false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrRoleARN, "aws_iam_role.test2", names.AttrARN),
				),
			},
			{
				Config: testAccConfigApplication_update(rName, "test2", true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrRoleARN, "aws_iam_role.test2", names.AttrARN),
					resource.TestCheckResourceAttrPair(resourceName, "default_kms_key_id", "aws_kms_key.test", names.AttrARN),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrApplicationID),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrApplicationID,
			},
			{
				Config: testAccConfigApplication_update(rName, "test2", false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckNoResourceAttr(resourceName, "default_kms_key_id"),
				),
			},
		},
	})
}

func testAccApplication_idcConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(ctx, t)
			acctest.PreCheckSSOAdminInstances(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccConfigApplication_idcConfiguration(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "idc_configuration.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "idc_configuration.0.idc_instance_arn", "data.aws_ssoadmin_instances.test", "arns.0"),
					resource.TestCheckResourceAttrSet(resourceName, "idc_configuration.0.idc_application_arn"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrApplicationID),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrApplicationID,
			},
			{
				Config: testAccConfigApplication_idcConfigurationTags(rName, acctest.CtKey1, acctest.CtValue1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "idc_configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1),
				),
			},
			{
				Config: testAccConfigApplication_basic(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttr(resourceName, "idc_configuration.#", "0"),
				),
			},
		},
	})
}

func testAccCheckApplicationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).SecurityAgentClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_securityagent_application" {
				continue
			}

			_, err := tfsecurityagent.FindApplicationByID(ctx, conn, rs.Primary.Attributes[names.AttrApplicationID])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Security Agent Application %s still exists", rs.Primary.Attributes[names.AttrApplicationID])
		}

		return nil
	}
}

func testAccCheckApplicationExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).SecurityAgentClient(ctx)

		_, err := tfsecurityagent.FindApplicationByID(ctx, conn, rs.Primary.Attributes[names.AttrApplicationID])

		return err
	}
}

func testAccConfigApplication_base(rName string, roleNames ...string) string {
	config := `
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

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

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values = [
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:application/*",
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*",
      ]
    }
  }
}
`
	for _, roleName := range roleNames {
		config += fmt.Sprintf(`
resource "aws_iam_role" %[2]q {
  name               = "%[1]s-%[2]s"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
}
`, rName, roleName)
	}

	return config
}

func testAccConfigApplication_basic(rName string) string {
	return acctest.ConfigCompose(testAccConfigApplication_base(rName, "test"), `
resource "aws_securityagent_application" "test" {
  role_arn = aws_iam_role.test.arn
}
`)
}

func testAccConfigApplication_update(rName, roleName string, withKMSKey bool) string {
	kmsKey := ""
	kmsKeyARN := "null"
	if withKMSKey {
		kmsKey = fmt.Sprintf(`
resource "aws_kms_key" "test" {
  description             = %[1]q
  deletion_window_in_days = 7
}
`, rName)
		kmsKeyARN = "aws_kms_key.test.arn"
	}

	return acctest.ConfigCompose(testAccConfigApplication_base(rName, "test1", "test2"), kmsKey, fmt.Sprintf(`
resource "aws_securityagent_application" "test" {
  role_arn           = aws_iam_role.%[1]s.arn
  default_kms_key_id = %[2]s
}
`, roleName, kmsKeyARN))
}

func testAccConfigApplication_idcConfiguration(rName string) string {
	return acctest.ConfigCompose(testAccConfigApplication_base(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

data "aws_iam_policy_document" "assume_role_idc" {
  source_policy_documents = [data.aws_iam_policy_document.assume_role.json]

  statement {
    sid     = "AllowServiceSetContext"
    actions = ["sts:SetContext"]

    principals {
      type        = "Service"
      identifiers = ["securityagent.${data.aws_partition.current.dns_suffix}"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ForAllValues:ArnEquals"
      variable = "sts:RequestContextProviders"
      values   = ["arn:${data.aws_partition.current.partition}:iam::aws:contextProvider/IdentityCenter"]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values = [
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:application/*",
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*",
      ]
    }
  }
}

resource "aws_iam_role" "test" {
  name               = %[1]q
  assume_role_policy = data.aws_iam_policy_document.assume_role_idc.json
}

resource "aws_securityagent_application" "test" {
  role_arn = aws_iam_role.test.arn

  idc_configuration {
    idc_instance_arn = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  }
}
`, rName))
}

func testAccConfigApplication_idcConfigurationTags(rName, tagKey, tagValue string) string {
	return acctest.ConfigCompose(testAccConfigApplication_base(rName), fmt.Sprintf(`
data "aws_ssoadmin_instances" "test" {}

data "aws_iam_policy_document" "assume_role_idc" {
  source_policy_documents = [data.aws_iam_policy_document.assume_role.json]

  statement {
    sid     = "AllowServiceSetContext"
    actions = ["sts:SetContext"]

    principals {
      type        = "Service"
      identifiers = ["securityagent.${data.aws_partition.current.dns_suffix}"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ForAllValues:ArnEquals"
      variable = "sts:RequestContextProviders"
      values   = ["arn:${data.aws_partition.current.partition}:iam::aws:contextProvider/IdentityCenter"]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values = [
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:application/*",
        "arn:${data.aws_partition.current.partition}:securityagent:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:agent-space/*",
      ]
    }
  }
}

resource "aws_iam_role" "test" {
  name               = %[1]q
  assume_role_policy = data.aws_iam_policy_document.assume_role_idc.json
}

resource "aws_securityagent_application" "test" {
  role_arn = aws_iam_role.test.arn

  idc_configuration {
    idc_instance_arn = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  }

  tags = {
    %[2]q = %[3]q
  }
}
`, rName, tagKey, tagValue))
}
