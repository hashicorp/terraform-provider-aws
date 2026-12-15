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
					resource.TestCheckResourceAttrSet(resourceName, "association_id"),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.agentspace.0.target_agent_space_arn", targetARN),
					resource.TestCheckResourceAttr(resourceName, "configuration.0.agentspace.0.relationship_type", "lead"),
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
