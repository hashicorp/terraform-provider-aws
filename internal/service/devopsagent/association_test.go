// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package devopsagent_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsagent"
	awstypes "github.com/aws/aws-sdk-go-v2/service/devopsagent/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccDevOpsAgentAssociation_constellation(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_association.test"
	agentSpaceID := os.Getenv("DEVOPSAGENT_CONSTELLATION_AGENT_SPACE_ID")
	serviceID := os.Getenv("DEVOPSAGENT_CONSTELLATION_SERVICE_ID")
	targetARN := os.Getenv("DEVOPSAGENT_CONSTELLATION_TARGET_AGENT_SPACE_ARN")
	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			if agentSpaceID == "" || serviceID == "" || targetARN == "" {
				t.Skip("Set DEVOPSAGENT_CONSTELLATION_AGENT_SPACE_ID, DEVOPSAGENT_CONSTELLATION_SERVICE_ID, and DEVOPSAGENT_CONSTELLATION_TARGET_AGENT_SPACE_ARN to use a dedicated constellation fixture")
			}
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "aws_devopsagent_association" "test" {
  agent_space_id = %[1]q
  service_id     = %[2]q

  configuration {
    agentspace {
      target_agent_space_arn = %[3]q
      relationship_type      = "lead"
    }
  }
}
`, agentSpaceID, serviceID, targetARN),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAssociationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrSet(resourceName, "association_id"),
					resource.TestCheckResourceAttr(resourceName, "configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.agentspace.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.agentspace.0.target_agent_space_arn", targetARN),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.agentspace.0.relationship_type", "lead"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.aws.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.source_aws.#", "0"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccAssociationImportStateID(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "association_id",
				ImportStateVerifyIgnore:              []string{"status"},
			},
		},
	})
}

func TestAccDevOpsAgentAssociation_monitor(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_association.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccAssociationConfig_monitor(rName, "test1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAssociationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrSet(resourceName, "association_id"),
					resource.TestCheckResourceAttr(resourceName, "service_id", "aws"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.agentspace.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.aws.#", "1"),
					acctest.CheckResourceAttrAccountID(ctx, resourceName, "configuration.0.aws.0.account_id"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.aws.0.account_type", "monitor"),
					resource.TestCheckResourceAttrPair(resourceName, "configuration.0.aws.0.assumable_role_arn", "aws_iam_role.test1", names.AttrARN),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.source_aws.#", "0"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccAssociationImportStateID(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "association_id",
				ImportStateVerifyIgnore:              []string{"status"},
			},
			{
				Config: testAccAssociationConfig_monitor(rName, "test2"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAssociationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, "configuration.0.aws.0.assumable_role_arn", "aws_iam_role.test2", names.AttrARN),
				),
			},
		},
	})
}

func TestAccDevOpsAgentAssociation_source(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_devopsagent_association.test"
	agentSpaceID := os.Getenv("DEVOPSAGENT_ASSOCIATION_AGENT_SPACE_ID")
	accountID := os.Getenv("DEVOPSAGENT_ASSOCIATION_SOURCE_ACCOUNT_ID")
	roleARN := os.Getenv("DEVOPSAGENT_ASSOCIATION_SOURCE_ROLE_ARN")
	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			if agentSpaceID == "" || accountID == "" || roleARN == "" {
				t.Skip("Set DEVOPSAGENT_ASSOCIATION_AGENT_SPACE_ID, DEVOPSAGENT_ASSOCIATION_SOURCE_ACCOUNT_ID, and DEVOPSAGENT_ASSOCIATION_SOURCE_ROLE_ARN to use a dedicated Agent Space and a role in the source account")
			}
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.DevOpsAgentServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "aws_devopsagent_association" "test" {
  agent_space_id = %[1]q
  service_id     = "aws"

  configuration {
    source_aws {
      account_id         = %[2]q
      account_type       = "source"
      assumable_role_arn = %[3]q
    }
  }
}
`, agentSpaceID, accountID, roleARN),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckAssociationExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrSet(resourceName, "association_id"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.aws.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.source_aws.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.source_aws.0.account_id", accountID),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.source_aws.0.account_type", "source"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.source_aws.0.assumable_role_arn", roleARN),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    testAccAssociationImportStateID(resourceName),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "association_id",
				ImportStateVerifyIgnore:              []string{"status"},
			},
		},
	})
}

func testAccAssociationImportStateID(resourceName string) resource.ImportStateIdFunc {
	return acctest.AttrsImportStateIdFunc(resourceName, ",", "agent_space_id", "association_id")
}

func testAccCheckAssociationExists(ctx context.Context, t *testing.T, name string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs := state.RootModule().Resources[name]
		if rs == nil {
			return fmt.Errorf("association resource %q not found in state", name)
		}
		_, err := acctest.ProviderMeta(ctx, t).DevOpsAgentClient(ctx).GetAssociation(ctx, associationLookupInput(rs))
		return err
	}
}

func testAccCheckAssociationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).DevOpsAgentClient(ctx)
		for _, rs := range state.RootModule().Resources {
			if rs.Type != "aws_devopsagent_association" {
				continue
			}
			input := associationLookupInput(rs)
			_, err := conn.GetAssociation(ctx, input)
			if errs.IsA[*awstypes.ResourceNotFoundException](err) {
				continue
			}
			if err != nil {
				return err
			}
			return fmt.Errorf("association %q still exists", aws.ToString(input.AssociationId))
		}
		return nil
	}
}

func associationLookupInput(rs *terraform.ResourceState) *devopsagent.GetAssociationInput {
	return &devopsagent.GetAssociationInput{
		AgentSpaceId:  aws.String(rs.Primary.Attributes["agent_space_id"]),
		AssociationId: aws.String(rs.Primary.Attributes["association_id"]),
	}
}

func testAccAssociationConfig_monitor(rName, activeRole string) string {
	return fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_partition" "current" {}

data "aws_region" "current" {}

data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole", "sts:TagSession"]

    principals {
      type        = "Service"
      identifiers = ["aidevops.amazonaws.com"]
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

resource "aws_iam_role_policy_attachment" "test1" {
  role       = aws_iam_role.test1.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/AIDevOpsAgentAccessPolicy"
}

resource "aws_iam_role_policy_attachment" "test2" {
  role       = aws_iam_role.test2.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/AIDevOpsAgentAccessPolicy"
}

resource "aws_devopsagent_agent_space" "test" {
  name = %[1]q
}

resource "aws_devopsagent_association" "test" {
  agent_space_id = aws_devopsagent_agent_space.test.agent_space_id
  service_id     = "aws"

  configuration {
    aws {
      account_id         = data.aws_caller_identity.current.account_id
      account_type       = "monitor"
      assumable_role_arn = aws_iam_role.%[2]s.arn
    }
  }

  depends_on = [aws_iam_role_policy_attachment.test1, aws_iam_role_policy_attachment.test2]
}
`, rName, activeRole)
}
