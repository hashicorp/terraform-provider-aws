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
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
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
		CheckDestroy: testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_recordNotFound(rName),
				ExpectError: regexache.MustCompile(`registry record abcdefghijkl not found`),
			},
		},
	})
}

// A record that another caller rejects or deprecates is left alone by the action.
func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_rejected(t *testing.T) {
	testAccSubmitRegistryRecordForApprovalActionNoOp(t, awstypes.RegistryRecordStatusRejected)
}

func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_deprecated(t *testing.T) {
	testAccSubmitRegistryRecordForApprovalActionNoOp(t, awstypes.RegistryRecordStatusDeprecated)
}

func testAccSubmitRegistryRecordForApprovalActionNoOp(t *testing.T, status awstypes.RegistryRecordStatus) {
	t.Helper()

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
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
					testAccCheckRegistryRecordSetStatus(ctx, t, resourceName, status),
				),
			},
			{
				// A tags-only update runs the action, which leaves the record alone.
				Config: testAccSubmitRegistryRecordForApprovalActionConfig_tags(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, status),
				),
			},
		},
	})
}

// The action runs on demand, without an action_trigger, as with terraform apply -invoke.
func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_invoke(t *testing.T) {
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
				Config: testAccSubmitRegistryRecordForApprovalActionConfig_untriggered(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusDraft),
					testAccCheckInvokeSubmitRegistryRecordForApproval(ctx, t, resourceName),
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
					// Run it again: the record is no longer in DRAFT, so the action does nothing.
					testAccCheckInvokeSubmitRegistryRecordForApproval(ctx, t, resourceName),
					testAccCheckRegistryRecordStatus(ctx, t, resourceName, awstypes.RegistryRecordStatusPendingApproval),
				),
			},
		},
	})
}

func TestAccAgentRegistrySubmitRegistryRecordForApprovalAction_validation(t *testing.T) {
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
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_literal("abcdefghijklmnop", "", ""),
				ExpectError: regexache.MustCompile(`Attribute record_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_literal("abcdefghijklmnop", long, ""),
				ExpectError: regexache.MustCompile(`Attribute record_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_literal("", "abcdefghijkl", ""),
				ExpectError: regexache.MustCompile(`Attribute registry_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_literal(long, "abcdefghijkl", ""),
				ExpectError: regexache.MustCompile(`Attribute registry_id string length must be between 1 and 2048`),
			},
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_literal("abcdefghijklmnop", "abcdefghijkl", "timeout = 29"),
				ExpectError: regexache.MustCompile(`Attribute timeout value must be between 30 and 3600`),
			},
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_literal("abcdefghijklmnop", "abcdefghijkl", "timeout = 3601"),
				ExpectError: regexache.MustCompile(`Attribute timeout value must be between 30 and 3600`),
			},
			{
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_literal("qrstuvwxyzabcdef", otherRecordARN, ""),
				ExpectError: regexache.MustCompile(`is a record in registry\s+\S+,\s+not\s+in\s+registry_id\s+qrstuvwxyzabcdef`),
			},
			{
				// A registry_id that isn't known until apply is checked when the action runs.
				Config:      testAccSubmitRegistryRecordForApprovalActionConfig_unknownRegistryID(otherRecordARN),
				ExpectError: regexache.MustCompile(`is a record in registry\s+\S+,\s+not\s+in\s+registry_id\s+\S+`),
			},
		},
	})
}

// testAccCheckRegistryRecordSetStatus sets the status of a record outside of Terraform, as a curator would.
func testAccCheckRegistryRecordSetStatus(ctx context.Context, t *testing.T, n string, status awstypes.RegistryRecordStatus) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).AgentRegistryClient(ctx)

		input := agentregistrycontrol.UpdateRegistryRecordStatusInput{
			RecordId:     aws.String(rs.Primary.Attributes["record_arn"]),
			RegistryId:   aws.String(rs.Primary.Attributes["registry_arn"]),
			Status:       status,
			StatusReason: aws.String("Set by acceptance test"),
		}
		_, err := conn.UpdateRegistryRecordStatus(ctx, &input)

		return err
	}
}

// testAccCheckInvokeSubmitRegistryRecordForApproval runs the action through the provider protocol.
func testAccCheckInvokeSubmitRegistryRecordForApproval(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		return testAccInvokeAction(ctx, t, "aws_agentregistry_submit_registry_record_for_approval", map[string]tftypes.Value{
			"record_id":       tftypes.NewValue(tftypes.String, rs.Primary.Attributes["record_id"]),
			"registry_id":     tftypes.NewValue(tftypes.String, rs.Primary.Attributes["registry_id"]),
			names.AttrTimeout: tftypes.NewValue(tftypes.Number, nil),
			names.AttrRegion:  tftypes.NewValue(tftypes.String, nil),
		})
	}
}

// testAccInvokeAction invokes an action through the provider protocol and returns its error diagnostics.
func testAccInvokeAction(ctx context.Context, t *testing.T, actionType string, config map[string]tftypes.Value) error {
	t.Helper()

	server, err := acctest.ProtoV5ProviderFactories["aws"]()
	if err != nil {
		return err
	}
	p, ok := server.(tfprotov5.ProviderServerWithActions) //nolint:staticcheck // SA1019: actions are in technical preview
	if !ok {
		return fmt.Errorf("provider does not implement actions")
	}

	schemaResp, err := p.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		return err
	}

	providerType := schemaResp.Provider.Block.ValueType()
	providerConfig := make(map[string]tftypes.Value)
	if objectType, ok := providerType.(tftypes.Object); ok {
		for name, attrType := range objectType.AttributeTypes {
			providerConfig[name] = tftypes.NewValue(attrType, nil)
		}
	}
	providerValue, err := tfprotov5.NewDynamicValue(providerType, tftypes.NewValue(providerType, providerConfig))
	if err != nil {
		return err
	}
	configureResp, err := p.ConfigureProvider(ctx, &tfprotov5.ConfigureProviderRequest{TerraformVersion: "1.14.0", Config: &providerValue})
	if err != nil {
		return err
	}
	if err := testAccDiagnosticsError(configureResp.Diagnostics); err != nil {
		return err
	}

	attrTypes := make(map[string]tftypes.Type, len(config))
	for name, v := range config {
		attrTypes[name] = v.Type()
	}
	configType := tftypes.Object{AttributeTypes: attrTypes}
	configValue, err := tfprotov5.NewDynamicValue(configType, tftypes.NewValue(configType, config))
	if err != nil {
		return err
	}

	invokeResp, err := p.InvokeAction(ctx, &tfprotov5.InvokeActionRequest{ActionType: actionType, Config: &configValue})
	if err != nil {
		return err
	}

	for event := range invokeResp.Events {
		switch v := event.Type.(type) {
		case tfprotov5.ProgressInvokeActionEventType:
			t.Logf("Progress: %s", v.Message)
		case tfprotov5.CompletedInvokeActionEventType:
			return testAccDiagnosticsError(v.Diagnostics)
		}
	}

	return fmt.Errorf("action %s did not complete", actionType)
}

func testAccDiagnosticsError(diags []*tfprotov5.Diagnostic) error {
	var errs []string
	for _, d := range diags {
		if d.Severity == tfprotov5.DiagnosticSeverityError {
			errs = append(errs, d.Summary+": "+d.Detail)
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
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

// The record triggers the action. Terraform 1.16 and later warn that its config references the
// triggering resource; the docs explain the warning and how to run the action on demand.
const testAccSubmitRegistryRecordForApprovalActionConfig_action = `
action "aws_agentregistry_submit_registry_record_for_approval" "test" {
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

func testAccSubmitRegistryRecordForApprovalActionConfig_untriggered(rName string) string {
	return acctest.ConfigCompose(
		testAccSubmitRegistryRecordForApprovalActionConfig_registry(rName, false),
		fmt.Sprintf(`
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
`, rName))
}

// testAccSubmitRegistryRecordForApprovalActionConfig_literal fails validation before anything is created.
func testAccSubmitRegistryRecordForApprovalActionConfig_literal(registryID, recordID, extra string) string {
	return fmt.Sprintf(`
action "aws_agentregistry_submit_registry_record_for_approval" "test" {
  config {
    registry_id = %[1]q
    record_id   = %[2]q
    %[3]s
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
`, registryID, recordID, extra)
}

// testAccSubmitRegistryRecordForApprovalActionConfig_unknownRegistryID sets registry_id to a value that isn't known
// until apply, without creating any AWS resource.
func testAccSubmitRegistryRecordForApprovalActionConfig_unknownRegistryID(recordID string) string {
	return fmt.Sprintf(`
resource "terraform_data" "registry" {}

action "aws_agentregistry_submit_registry_record_for_approval" "test" {
  config {
    registry_id = terraform_data.registry.id
    record_id   = %[1]q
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
`, recordID)
}
