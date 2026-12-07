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
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccApplicationConfig_basic(rName),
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
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccApplicationConfig_basic(rName),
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

func testAccApplication_roleARN(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccApplicationConfig_roleARN(rName, "test1"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, names.AttrRoleARN, "aws_iam_role.test1", names.AttrARN),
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
				Config: testAccApplicationConfig_roleARN(rName, "test2"),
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
		},
	})
}

func testAccApplication_defaultKMSKeyID(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_securityagent_application.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccApplicationConfig_defaultKMSKeyID(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckApplicationExists(ctx, t, resourceName),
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
				Config: testAccApplicationConfig_basic(rName),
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
			acctest.PreCheck(ctx, t)
			acctest.PreCheckSSOAdminInstances(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.SecurityAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckApplicationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccApplicationConfig_idcConfiguration(rName),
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
				Config: testAccApplicationConfig_basic(rName),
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

func testAccApplicationConfig_base(rName string, roleNames ...string) string {
	config := `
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

func testAccApplicationConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccApplicationConfig_base(rName, "test"), `
resource "aws_securityagent_application" "test" {
  role_arn = aws_iam_role.test.arn
}
`)
}

func testAccApplicationConfig_roleARN(rName, roleName string) string {
	return acctest.ConfigCompose(testAccApplicationConfig_base(rName, "test1", "test2"), fmt.Sprintf(`
resource "aws_securityagent_application" "test" {
  role_arn = aws_iam_role.%[1]s.arn
}
`, roleName))
}

func testAccApplicationConfig_defaultKMSKeyID(rName string) string {
	return acctest.ConfigCompose(testAccApplicationConfig_base(rName, "test"), fmt.Sprintf(`
resource "aws_kms_key" "test" {
  description             = %[1]q
  deletion_window_in_days = 7
}

resource "aws_securityagent_application" "test" {
  role_arn           = aws_iam_role.test.arn
  default_kms_key_id = aws_kms_key.test.arn
}
`, rName))
}

func testAccApplicationConfig_idcConfiguration(rName string) string {
	return acctest.ConfigCompose(testAccApplicationConfig_base(rName, "test"), `
data "aws_ssoadmin_instances" "test" {}

resource "aws_securityagent_application" "test" {
  role_arn = aws_iam_role.test.arn

  idc_configuration {
    idc_instance_arn = tolist(data.aws_ssoadmin_instances.test.arns)[0]
  }
}
`)
}
