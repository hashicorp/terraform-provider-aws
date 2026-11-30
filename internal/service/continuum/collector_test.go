// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package continuum_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/continuum"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfcontinuum "github.com/hashicorp/terraform-provider-aws/internal/service/continuum"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func testAccCollector_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v continuum.GetCollectorOutput
	resourceName := "aws_continuum_collector.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ContinuumServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCollectorDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCollectorConfig_basic(),
				Check:  testAccCheckCollectorExists(ctx, t, resourceName, &v),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrType), knownvalue.StringExact("AWS_COLLECTOR")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), knownvalue.StringExact("ACTIVE")),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "collector_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "collector_id",
			},
		},
	})
}

func testAccCollector_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v continuum.GetCollectorOutput
	resourceName := "aws_continuum_collector.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ContinuumServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCollectorDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCollectorConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCollectorExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfcontinuum.ResourceCollector, resourceName),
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

func testAccCollector_kubernetesClusterRole(t *testing.T) {
	ctx := acctest.Context(t)
	var v continuum.GetCollectorOutput
	resourceName := "aws_continuum_collector.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	roleARNPath := tfjsonpath.New("kubernetes_cluster_role").AtSliceIndex(0).AtMapKey(names.AttrRoleARN)
	externalIDPath := tfjsonpath.New("kubernetes_cluster_role").AtSliceIndex(0).AtMapKey(names.AttrExternalID)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ContinuumServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCollectorDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCollectorConfig_kubernetesClusterRole(rName, "test", rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCollectorExists(ctx, t, resourceName, &v),
					testAccCheckCollectorKubernetesClusterRoleARN(resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, roleARNPath, "aws_iam_role.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, externalIDPath, knownvalue.StringExact(rName)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "collector_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "collector_id",
				ImportStateVerifyIgnore:              []string{"kubernetes_cluster_role.0.external_id"},
			},
			{
				Config: testAccCollectorConfig_kubernetesClusterRole(rName, "test", rName+"-2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCollectorExists(ctx, t, resourceName, &v),
					testAccCheckCollectorKubernetesClusterRoleARN(resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, roleARNPath, "aws_iam_role.test", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, externalIDPath, knownvalue.StringExact(rName+"-2")),
				},
			},
			{
				Config: testAccCollectorConfig_kubernetesClusterRole(rName, "test2", rName+"-2"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCollectorExists(ctx, t, resourceName, &v),
					testAccCheckCollectorKubernetesClusterRoleARN(resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, roleARNPath, "aws_iam_role.test2", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, externalIDPath, knownvalue.StringExact(rName+"-2")),
				},
			},
			{
				Config: testAccCollectorConfig_noKubernetesClusterRole(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCollectorExists(ctx, t, resourceName, &v),
					testAccCheckCollectorKubernetesClusterRoleARN(resourceName, &v),
					resource.TestCheckResourceAttr(resourceName, "kubernetes_cluster_role.#", "0"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: testAccCollectorConfig_kubernetesClusterRoleNoExternalID(rName, "test3"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckCollectorExists(ctx, t, resourceName, &v),
					testAccCheckCollectorKubernetesClusterRoleARN(resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, roleARNPath, "aws_iam_role.test3", tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, externalIDPath, knownvalue.Null()),
				},
			},
		},
	})
}

func testAccCheckCollectorExists(ctx context.Context, t *testing.T, n string, v *continuum.GetCollectorOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ContinuumClient(ctx)

		output, err := tfcontinuum.FindCollectorByID(ctx, conn, rs.Primary.Attributes["collector_id"])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckCollectorDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ContinuumClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_continuum_collector" {
				continue
			}

			_, err := tfcontinuum.FindCollectorByID(ctx, conn, rs.Primary.Attributes["collector_id"])
			if retry.NotFound(err) {
				continue
			}
			if err != nil {
				return err
			}

			return fmt.Errorf("Continuum Collector %s still exists", rs.Primary.Attributes["collector_id"])
		}

		return nil
	}
}

// testAccCheckCollectorKubernetesClusterRoleARN checks that AWS holds the role ARN recorded in state.
func testAccCheckCollectorKubernetesClusterRoleARN(n string, v *continuum.GetCollectorOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		want := rs.Primary.Attributes["kubernetes_cluster_role.0.role_arn"]
		if got := aws.ToString(v.KubernetesClusterRoleArn); got != want {
			return fmt.Errorf("Continuum Collector Kubernetes cluster role ARN = %q, want %q", got, want)
		}

		return nil
	}
}

func testAccCollectorConfig_basic() string {
	return `
resource "aws_continuum_collector" "test" {}
`
}

func testAccCollectorConfig_base(rName string) string {
	return fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

# Mirrors the role the Continuum console creates. The console pins aws:SourceArn to the collector's ARN,
# which is unknown until the collector exists, so the test allows any collector in the account and Region.
data "aws_iam_policy_document" "trust" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["collector.continuum.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:${data.aws_partition.current.partition}:continuum:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:collectors/*"]
    }

    condition {
      test     = "StringEquals"
      variable = "sts:ExternalId"
      values   = ["%[1]s", "%[1]s-2"]
    }
  }
}

data "aws_iam_policy_document" "trust_no_external_id" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["collector.continuum.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:${data.aws_partition.current.partition}:continuum:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:collectors/*"]
    }
  }
}

resource "aws_iam_role" "test" {
  name               = %[1]q
  assume_role_policy = data.aws_iam_policy_document.trust.json
}

resource "aws_iam_role" "test2" {
  name               = "%[1]s-2"
  assume_role_policy = data.aws_iam_policy_document.trust.json
}

resource "aws_iam_role" "test3" {
  name               = "%[1]s-3"
  assume_role_policy = data.aws_iam_policy_document.trust_no_external_id.json
}
`, rName)
}

func testAccCollectorConfig_kubernetesClusterRole(rName, role, externalID string) string {
	return acctest.ConfigCompose(testAccCollectorConfig_base(rName), fmt.Sprintf(`
resource "aws_continuum_collector" "test" {
  kubernetes_cluster_role {
    role_arn    = aws_iam_role.%[1]s.arn
    external_id = %[2]q
  }
}
`, role, externalID))
}

func testAccCollectorConfig_kubernetesClusterRoleNoExternalID(rName, role string) string {
	return acctest.ConfigCompose(testAccCollectorConfig_base(rName), fmt.Sprintf(`
resource "aws_continuum_collector" "test" {
  kubernetes_cluster_role {
    role_arn = aws_iam_role.%[1]s.arn
  }
}
`, role))
}

func testAccCollectorConfig_noKubernetesClusterRole(rName string) string {
	return acctest.ConfigCompose(testAccCollectorConfig_base(rName), `
resource "aws_continuum_collector" "test" {}
`)
}
