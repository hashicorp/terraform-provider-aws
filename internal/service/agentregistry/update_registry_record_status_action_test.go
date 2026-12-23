// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_approve(t *testing.T) {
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
				Config: testAccUpdateRegistryRecordStatusActionConfig_base(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordSubmitForApproval(ctx, t, resourceName),
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
				),
			},
			{
				Config: testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(awstypes.RegistryRecordStatusApproved), "trigger"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusApproved),
				),
			},
		},
	})
}

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_reject(t *testing.T) {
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
				Config: testAccUpdateRegistryRecordStatusActionConfig_base(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordSubmitForApproval(ctx, t, resourceName),
				),
			},
			{
				Config: testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(awstypes.RegistryRecordStatusRejected), "trigger"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusRejected),
				),
			},
		},
	})
}

// A DRAFT record can be deprecated directly. Running the action again on the
// DEPRECATED record is a no-op, although the API rejects that call.
func TestAccAgentRegistryUpdateRegistryRecordStatusAction_deprecateTwice(t *testing.T) {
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
				Config: testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(awstypes.RegistryRecordStatusDeprecated), "first"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusDeprecated),
				),
			},
			{
				Config: testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(awstypes.RegistryRecordStatusDeprecated), "second"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusDeprecated),
				),
			},
		},
	})
}

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_invalidTransition(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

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
				// A DRAFT record must be submitted for approval before it can be approved.
				Config:      testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(awstypes.RegistryRecordStatusApproved), "trigger"),
				ExpectError: regexache.MustCompile(`Invalid status\s+transition from DRAFT to APPROVED`),
			},
		},
	})
}

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_invalidStatus(t *testing.T) {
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
				Config:      testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(awstypes.RegistryRecordStatusDraft), "trigger"),
				ExpectError: regexache.MustCompile(`Invalid Attribute Value Match`),
			},
		},
	})
}

// The status validator doesn't run on a value from a variable. The action rejects it before it
// checks the record, which is already in the requested DRAFT status.
func TestAccAgentRegistryUpdateRegistryRecordStatusAction_invalidStatusFromVariable(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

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
				Config:      testAccUpdateRegistryRecordStatusActionConfig_statusFromVariable(rName, string(awstypes.RegistryRecordStatusDraft)),
				ExpectError: regexache.MustCompile(`status must be one of APPROVED, REJECTED, DEPRECATED`),
			},
		},
	})
}

// testAccCheckRegistryRecordSubmitForApproval moves a DRAFT record to PENDING_APPROVAL, as test setup.
func testAccCheckRegistryRecordSubmitForApproval(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).AgentRegistryClient(ctx)

		input := agentregistrycontrol.SubmitRegistryRecordForApprovalInput{
			RecordId:   aws.String(rs.Primary.Attributes["record_arn"]),
			RegistryId: aws.String(rs.Primary.Attributes["registry_arn"]),
		}
		_, err := conn.SubmitRegistryRecordForApproval(ctx, &input)

		return err
	}
}

func testAccUpdateRegistryRecordStatusActionConfig_base(rName string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry" "test" {
  name = %[1]q

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry.test.registry_id
  name        = %[1]q
  record_type = "CUSTOM"

  descriptors {
    custom {
      data = jsonencode({ key = "value" })
    }
  }
}
`, rName)
}

func testAccUpdateRegistryRecordStatusActionConfig_status(rName, status, trigger string) string {
	return acctest.ConfigCompose(
		testAccUpdateRegistryRecordStatusActionConfig_base(rName),
		fmt.Sprintf(`
action "aws_agentregistry_update_registry_record_status" "test" {
  config {
    registry_id   = aws_agentregistry_registry_record.test.registry_id
    record_id     = aws_agentregistry_registry_record.test.record_id
    status        = %[1]q
    status_reason = "Set by acceptance test"
  }
}

resource "terraform_data" "test" {
  input = %[2]q

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_agentregistry_update_registry_record_status.test]
    }
  }
}
`, status, trigger))
}

func testAccUpdateRegistryRecordStatusActionConfig_statusFromVariable(rName, status string) string {
	return acctest.ConfigCompose(
		testAccUpdateRegistryRecordStatusActionConfig_base(rName),
		fmt.Sprintf(`
variable "status" {
  type    = string
  default = %[1]q
}

action "aws_agentregistry_update_registry_record_status" "test" {
  config {
    registry_id   = aws_agentregistry_registry_record.test.registry_id
    record_id     = aws_agentregistry_registry_record.test.record_id
    status        = var.status
    status_reason = "Set by acceptance test"
  }
}

resource "terraform_data" "test" {
  input = "trigger"

  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.aws_agentregistry_update_registry_record_status.test]
    }
  }
}
`, status))
}
