// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfagentregistry "github.com/hashicorp/terraform-provider-aws/internal/service/agentregistry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		CheckDestroy: testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// The action runs after the record is created.
				Config: testAccSubmitRegistryRecordForApprovalActionConfig_basic(rName, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
				),
			},
			{
				// A content update returns the record to DRAFT; the action submits it again.
				Config: testAccSubmitRegistryRecordForApprovalActionConfig_basic(rName, acctest.CtValue2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
				),
			},
		},
	})
}

func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_notDraft(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		CheckDestroy: testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSubmitRegistryRecordForApprovalActionConfig_basic(rName, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
				),
			},
			{
				// A tags-only update leaves the record in PENDING_APPROVAL, so the action does nothing and does not fail.
				Config: testAccSubmitRegistryRecordForApprovalActionConfig_tags(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
				),
			},
		},
	})
}

func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_autoApproval(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		CheckDestroy: testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSubmitRegistryRecordForApprovalActionConfig_autoApproval(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusApproved),
				),
			},
		},
	})
}

func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_recordNotFound(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_recordNotFound(rName),
				ExpectError: regexache.MustCompile(`registry record abcdefghijkl not found`),
			},
		},
	})
}

func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_emptyID(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_emptyID,
				ExpectError: regexache.MustCompile(`Attribute record_id string length must be at least 1`),
			},
		},
	})
}

func testAccCheckRegistryRecordStatus(ctx context.Context, t *testing.T, n string, want awstypes.RegistryRecordStatus) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).AgentRegistryClient(ctx)

		output, err := tfagentregistry.FindRegistryRecordByARN(ctx, conn, rs.Primary.Attributes["record_arn"])
		if err != nil {
			return err
		}

		if got := output.Status; got != want {
			return fmt.Errorf("Agent Registry Registry Record %s status: got %s, want %s", rs.Primary.Attributes["record_arn"], got, want)
		}

		return nil
	}
}

func testAccSubmitRegistryRecordForApprovalActionConfig_registry(rName string, autoApproval bool) string {
	approval := ""
	if autoApproval {
		approval = `
  approval_configuration {
    auto_approval_rules = ["APPROVE_ALL"]
  }
`
	}

	return fmt.Sprintf(`
resource "aws_agentregistry_registry" "test" {
  name = %[1]q
%[2]s
  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}
`, rName, approval)
}

// The record triggers "test". "resubmit" is listed in no action_trigger, so it can be run with
// terraform apply -invoke on every Terraform version; Terraform 1.16 and later can't -invoke "test",
// because its config references the resource that triggers it.
const testAccSubmitRegistryRecordForApprovalActionConfig_action = `
action "aws_agentregistry_submit_registry_record_for_approval" "test" {
  config {
    registry_id = aws_agentregistry_registry_record.test.registry_id
    record_id   = aws_agentregistry_registry_record.test.record_id
  }
}

action "aws_agentregistry_submit_registry_record_for_approval" "resubmit" {
  config {
    registry_id = aws_agentregistry_registry_record.test.registry_id
    record_id   = aws_agentregistry_registry_record.test.record_id
  }
}
`

// The record runs the action after it is created or updated.
func testAccSubmitRegistryRecordForApprovalActionConfig_selfTriggeredRecord(rName, value, tags string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry.test.registry_id
  name        = %[1]q
  record_type = "CUSTOM"

  descriptors {
    custom {
      data = jsonencode({ key = %[2]q })
    }
  }
%[3]s
  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_agentregistry_submit_registry_record_for_approval.test]
    }
  }
}
`, rName, value, tags)
}

func testAccSubmitRegistryRecordForApprovalActionConfig_basic(rName, value string) string {
	return acctest.ConfigCompose(
		testAccSubmitRegistryRecordForApprovalActionConfig_registry(rName, false),
		testAccSubmitRegistryRecordForApprovalActionConfig_selfTriggeredRecord(rName, value, ""),
		testAccSubmitRegistryRecordForApprovalActionConfig_action,
	)
}

func testAccSubmitRegistryRecordForApprovalActionConfig_autoApproval(rName string) string {
	return acctest.ConfigCompose(
		testAccSubmitRegistryRecordForApprovalActionConfig_registry(rName, true),
		testAccSubmitRegistryRecordForApprovalActionConfig_selfTriggeredRecord(rName, acctest.CtValue1, ""),
		testAccSubmitRegistryRecordForApprovalActionConfig_action,
	)
}

func testAccSubmitRegistryRecordForApprovalActionConfig_tags(rName, tagKey, tagValue string) string {
	return acctest.ConfigCompose(
		testAccSubmitRegistryRecordForApprovalActionConfig_registry(rName, false),
		testAccSubmitRegistryRecordForApprovalActionConfig_selfTriggeredRecord(rName, acctest.CtValue1, fmt.Sprintf(`
  tags = {
    %[1]q = %[2]q
  }
`, tagKey, tagValue)),
		testAccSubmitRegistryRecordForApprovalActionConfig_action,
	)
}

func testAccSubmitRegistryRecordForApprovalActionConfig_recordNotFound(rName string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry" "test" {
  name = %[1]q

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

action "aws_agentregistry_submit_registry_record_for_approval" "test" {
  config {
    registry_id = aws_agentregistry_registry.test.registry_id
    record_id   = "abcdefghijkl"
  }
}

resource "terraform_data" "test" {
  input = aws_agentregistry_registry.test.registry_id

  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.aws_agentregistry_submit_registry_record_for_approval.test]
    }
  }
}
`, rName)
}

const testAccSubmitRegistryRecordForApprovalActionConfig_emptyID = `
action "aws_agentregistry_submit_registry_record_for_approval" "test" {
  config {
    registry_id = "abcdefghijklmnop"
    record_id   = ""
  }
}

resource "terraform_data" "test" {
  input = "trigger"

  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.aws_agentregistry_submit_registry_record_for_approval.test]
    }
  }
}
`
