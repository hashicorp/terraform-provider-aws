// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"context"
	"fmt"
	"strings"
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

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_basic(t *testing.T) {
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

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_approvedToRejected(t *testing.T) {
	testAccUpdateRegistryRecordStatusActionTransition(t, awstypes.RegistryRecordStatusApproved, awstypes.RegistryRecordStatusRejected)
}

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_rejectedToApproved(t *testing.T) {
	testAccUpdateRegistryRecordStatusActionTransition(t, awstypes.RegistryRecordStatusRejected, awstypes.RegistryRecordStatusApproved)
}

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_pendingApprovalToDeprecated(t *testing.T) {
	testAccUpdateRegistryRecordStatusActionTransition(t, awstypes.RegistryRecordStatusPendingApproval, awstypes.RegistryRecordStatusDeprecated)
}

// Running the action on a record that already has the requested status is a no-op. Skipping the call is the action's
// choice: the service accepts a change to the same status for any status other than DEPRECATED.
func TestAccAgentRegistryUpdateRegistryRecordStatusAction_approvedToApproved(t *testing.T) {
	testAccUpdateRegistryRecordStatusActionTransition(t, awstypes.RegistryRecordStatusApproved, awstypes.RegistryRecordStatusApproved)
}

// testAccUpdateRegistryRecordStatusActionTransition submits a record for approval, sets it to from outside of
// Terraform, and then runs the action to change it to to.
func testAccUpdateRegistryRecordStatusActionTransition(t *testing.T, from, to awstypes.RegistryRecordStatus) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	setup := []resource.TestCheckFunc{testAccCheckRegistryRecordSubmitForApproval(ctx, t, resourceName)}
	if from != awstypes.RegistryRecordStatusPendingApproval {
		setup = append(setup, testAccCheckRegistryRecordSetStatus(ctx, t, resourceName, from))
	}
	setup = append(setup, testAccCheckRegistryRecordStatus(ctx, t, resourceName, from))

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
				Check:  resource.ComposeTestCheckFunc(setup...),
			},
			{
				Config: testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(to), "trigger"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, to),
				),
			},
		},
	})
}

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_recordNotFound(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		CheckDestroy: testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_recordNotFound(rName),
				ExpectError: regexache.MustCompile(`registry record abcdefghijkl not found`),
			},
		},
	})
}

// A DRAFT record can be deprecated directly. Running the action again on the
// DEPRECATED record is a no-op: the action skips the call, which the service
// would reject for a DEPRECATED record.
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
		CheckDestroy: testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_status(rName, string(awstypes.RegistryRecordStatusDraft), "trigger"),
				ExpectError: regexache.MustCompile(`Attribute status value must be one of:\s+\["APPROVED"\s+"REJECTED"\s+"DEPRECATED"\],\s+got:\s+"DRAFT"`),
			},
			{
				// A value that is no record status at all gets the same message.
				Config:      testAccUpdateRegistryRecordStatusActionConfig_status(rName, "approved", "trigger"),
				ExpectError: regexache.MustCompile(`Attribute status value must be one of:\s+\["APPROVED"\s+"REJECTED"\s+"DEPRECATED"\],\s+got:\s+"approved"`),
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

func TestAccAgentRegistryUpdateRegistryRecordStatusAction_validation(t *testing.T) {
	ctx := acctest.Context(t)
	long := strings.Repeat("a", 2049)
	otherRecordARN := fmt.Sprintf("arn:%s:agent-registry:%s:%s:registry/abcdefghijklmnop/record/abcdefghijkl", acctest.Partition(), acctest.Region(), acctest.Ct12Digit)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal("abcdefghijklmnop", "", "reason", ""),
				ExpectError: regexache.MustCompile(`Attribute record_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal("abcdefghijklmnop", long, "reason", ""),
				ExpectError: regexache.MustCompile(`Attribute record_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal("", "abcdefghijkl", "reason", ""),
				ExpectError: regexache.MustCompile(`Attribute registry_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal(long, "abcdefghijkl", "reason", ""),
				ExpectError: regexache.MustCompile(`Attribute registry_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal("abcdefghijklmnop", "abcdefghijkl", strings.Repeat("a", 256), ""),
				ExpectError: regexache.MustCompile(`Attribute\s+status_reason\s+UTF-8\s+character\s+count\s+must\s+be\s+at\s+most\s+255`),
			},
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal("abcdefghijklmnop", "abcdefghijkl", "reason", "timeout = 29"),
				ExpectError: regexache.MustCompile(`Attribute timeout value must be between 30 and 3600`),
			},
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal("abcdefghijklmnop", "abcdefghijkl", "reason", "timeout = 3601"),
				ExpectError: regexache.MustCompile(`Attribute timeout value must be between 30 and 3600`),
			},
			{
				Config:      testAccUpdateRegistryRecordStatusActionConfig_literal("qrstuvwxyzabcdef", otherRecordARN, "reason", ""),
				ExpectError: regexache.MustCompile(`is a record in registry\s+\S+,\s+not\s+in\s+registry_id\s+qrstuvwxyzabcdef`),
			},
			{
				// A registry_id that isn't known until apply is checked when the action runs.
				Config:      testAccUpdateRegistryRecordStatusActionConfig_unknownRegistryID(otherRecordARN),
				ExpectError: regexache.MustCompile(`is a record in registry\s+\S+,\s+not\s+in\s+registry_id\s+\S+`),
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

func testAccUpdateRegistryRecordStatusActionConfig_recordNotFound(rName string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry" "test" {
  name = %[1]q

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

action "aws_agentregistry_update_registry_record_status" "test" {
  config {
    registry_id   = aws_agentregistry_registry.test.registry_id
    record_id     = "abcdefghijkl"
    status        = "DEPRECATED"
    status_reason = "Set by acceptance test"
  }
}

resource "terraform_data" "test" {
  input = aws_agentregistry_registry.test.registry_id

  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.aws_agentregistry_update_registry_record_status.test]
    }
  }
}
`, rName)
}

// testAccUpdateRegistryRecordStatusActionConfig_literal fails validation before anything is created.
func testAccUpdateRegistryRecordStatusActionConfig_literal(registryID, recordID, statusReason, extra string) string {
	return fmt.Sprintf(`
action "aws_agentregistry_update_registry_record_status" "test" {
  config {
    registry_id   = %[1]q
    record_id     = %[2]q
    status        = "APPROVED"
    status_reason = %[3]q
    %[4]s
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
`, registryID, recordID, statusReason, extra)
}

// testAccUpdateRegistryRecordStatusActionConfig_unknownRegistryID sets registry_id to a value that isn't known until
// apply, without creating any AWS resource.
func testAccUpdateRegistryRecordStatusActionConfig_unknownRegistryID(recordID string) string {
	return fmt.Sprintf(`
resource "terraform_data" "registry" {}

action "aws_agentregistry_update_registry_record_status" "test" {
  config {
    registry_id   = terraform_data.registry.id
    record_id     = %[1]q
    status        = "APPROVED"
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
`, recordID)
}
