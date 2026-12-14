// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package bedrockagentcorecontrol_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfbedrockagentcorecontrol "github.com/hashicorp/terraform-provider-aws/internal/service/bedrockagentcorecontrol"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccBedrockAgentCoreControlCodeInterpreter_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var codeInterpreter bedrockagentcorecontrol.GetCodeInterpreterOutput
	rName := strings.ReplaceAll(acctest.RandomWithPrefix(t, acctest.ResourcePrefix), "-", "_")
	resourceName := "aws_bedrockagentcore_code_interpreter.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.BedrockEndpointID)
			testAccPreCheckCodeInterpreters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.BedrockAgentCoreControlServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCodeInterpreterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCodeInterpreterConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCodeInterpreterExists(ctx, t, resourceName, &codeInterpreter),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("code_interpreter_arn"), tfknownvalue.RegionalARNRegexp("bedrock-agentcore", regexache.MustCompile(`code-interpreter-custom/.+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("code_interpreter_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "code_interpreter_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "code_interpreter_id",
			},
		},
	})
}

func TestAccBedrockAgentCoreControlCodeInterpreter_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var codeinterpreter bedrockagentcorecontrol.GetCodeInterpreterOutput
	rName := strings.ReplaceAll(acctest.RandomWithPrefix(t, acctest.ResourcePrefix), "-", "_")
	resourceName := "aws_bedrockagentcore_code_interpreter.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.BedrockEndpointID)
			testAccPreCheckCodeInterpreters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.BedrockAgentCoreControlServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCodeInterpreterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCodeInterpreterConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCodeInterpreterExists(ctx, t, resourceName, &codeinterpreter),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfbedrockagentcorecontrol.ResourceCodeInterpreter, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func TestAccBedrockAgentCoreControlCodeInterpreter_certificates(t *testing.T) {
	ctx := acctest.Context(t)
	var codeInterpreter bedrockagentcorecontrol.GetCodeInterpreterOutput
	rName := strings.ReplaceAll(acctest.RandomWithPrefix(t, acctest.ResourcePrefix), "-", "_")
	resourceName := "aws_bedrockagentcore_code_interpreter.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.BedrockEndpointID)
			testAccPreCheckCodeInterpreters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.BedrockAgentCoreControlServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCodeInterpreterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCodeInterpreterConfig_certificates(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCodeInterpreterExists(ctx, t, resourceName, &codeInterpreter),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrCertificate), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrLocation: knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"secrets_manager": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"secret_arn": tfknownvalue.RegionalARNRegexp("secretsmanager", regexache.MustCompile(`secret:.+`)),
							})}),
						})}),
					})})),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "code_interpreter_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "code_interpreter_id",
			},
		},
	})
}

func TestAccBedrockAgentCoreControlCodeInterpreter_full(t *testing.T) {
	ctx := acctest.Context(t)
	var codeInterpreter bedrockagentcorecontrol.GetCodeInterpreterOutput
	rName := strings.ReplaceAll(acctest.RandomWithPrefix(t, acctest.ResourcePrefix), "-", "_")
	resourceName := "aws_bedrockagentcore_code_interpreter.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.BedrockEndpointID)
			testAccPreCheckCodeInterpreters(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.BedrockAgentCoreControlServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckCodeInterpreterDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccCodeInterpreterConfig_full(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckCodeInterpreterExists(ctx, t, resourceName, &codeInterpreter),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "code_interpreter_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "code_interpreter_id",
			},
		},
	})
}

func testAccCheckCodeInterpreterDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).BedrockAgentCoreControlClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_bedrockagentcore_code_interpreter" {
				continue
			}

			_, err := tfbedrockagentcorecontrol.FindCodeInterpreterByID(ctx, conn, rs.Primary.Attributes["code_interpreter_id"])
			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Bedrock Agent Core Code Interpreter %s still exists", rs.Primary.Attributes["code_interpreter_id"])
		}

		return nil
	}
}

func testAccCheckCodeInterpreterExists(ctx context.Context, t *testing.T, n string, v *bedrockagentcorecontrol.GetCodeInterpreterOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).BedrockAgentCoreControlClient(ctx)

		resp, err := tfbedrockagentcorecontrol.FindCodeInterpreterByID(ctx, conn, rs.Primary.Attributes["code_interpreter_id"])
		if err != nil {
			return err
		}

		*v = *resp

		return nil
	}
}

func testAccPreCheckCodeInterpreters(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).BedrockAgentCoreControlClient(ctx)

	input := bedrockagentcorecontrol.ListCodeInterpretersInput{}

	_, err := conn.ListCodeInterpreters(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}
	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}

func testAccCodeInterpreterConfig_full(rName string) string {
	return fmt.Sprintf(`
data "aws_iam_policy_document" "test" {
  statement {
    effect  = "Allow"
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["bedrock-agentcore.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "test" {
  name               = %[1]q
  assume_role_policy = data.aws_iam_policy_document.test.json
}

resource "aws_bedrockagentcore_code_interpreter" "test" {
  name               = %[1]q
  description        = "test"
  execution_role_arn = aws_iam_role.test.arn

  network_configuration {
    network_mode = "SANDBOX"
  }
}
`, rName)
}

func testAccCodeInterpreterConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_bedrockagentcore_code_interpreter" "test" {
  name = %[1]q

  network_configuration {
    network_mode = "SANDBOX"
  }
}
`, rName)
}

func testAccCodeInterpreterConfig_certificates(rName string) string {
	return fmt.Sprintf(`
resource "aws_secretsmanager_secret" "test" {
  name                    = %[1]q
  recovery_window_in_days = 0
}

resource "aws_secretsmanager_secret_version" "test" {
  secret_id     = aws_secretsmanager_secret.test.id
  secret_string = "-----BEGIN CERTIFICATE-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA\n-----END CERTIFICATE-----\n"
}

resource "aws_bedrockagentcore_code_interpreter" "test" {
  name = %[1]q

  network_configuration {
    network_mode = "SANDBOX"
  }

  certificate {
    location {
      secrets_manager {
        secret_arn = aws_secretsmanager_secret_version.test.arn
      }
    }
  }
}
`, rName)
}
