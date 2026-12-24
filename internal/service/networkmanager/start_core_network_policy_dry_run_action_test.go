// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfnetworkmanager "github.com/hashicorp/terraform-provider-aws/internal/service/networkmanager"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccNetworkManagerStartCoreNetworkPolicyDryRunAction_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	var firstRun time.Time

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		CheckDestroy: testAccCheckCoreNetworkDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				// The policy attachment makes version 1 LIVE; version 2 is put without being executed.
				Config: testAccCoreNetworkPolicyDryRunConfig_base(rName),
				Check:  testAccPutCoreNetworkPolicyVersion(ctx, t, "aws_networkmanager_core_network.test", "data.aws_networkmanager_core_network_policy_document.next", 2),
			},
			{
				Config: testAccStartCoreNetworkPolicyDryRunActionConfig_basic(rName, 2, "1"),
				Check:  testAccCheckCoreNetworkPolicyDryRunAvailable(ctx, t, "aws_networkmanager_core_network.test", 2, &firstRun),
			},
			{
				// Triggering the action again starts a new dry run.
				Config: testAccStartCoreNetworkPolicyDryRunActionConfig_basic(rName, 2, "2"),
				Check: func(s *terraform.State) error {
					var secondRun time.Time
					if err := testAccCheckCoreNetworkPolicyDryRunAvailable(ctx, t, "aws_networkmanager_core_network.test", 2, &secondRun)(s); err != nil {
						return err
					}
					if !secondRun.After(firstRun) {
						return fmt.Errorf("dry run not run again: updated at %s, first run at %s", secondRun, firstRun)
					}
					return nil
				},
			},
		},
	})
}

func TestAccNetworkManagerStartCoreNetworkPolicyDryRunAction_liveVersion(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:   acctest.ErrorCheck(t, names.NetworkManagerServiceID),
		CheckDestroy: testAccCheckCoreNetworkDestroy(ctx, t),
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccStartCoreNetworkPolicyDryRunActionConfig_basic(rName, 1, "1"),
				ExpectError: regexache.MustCompile(`a dry run needs\s+READY_TO_EXECUTE`),
			},
		},
	})
}

// testAccPutCoreNetworkPolicyVersion puts the policy document of data source d on core network n without executing it,
// as a change made outside Terraform would, and waits for the version to become READY_TO_EXECUTE.
func testAccPutCoreNetworkPolicyVersion(ctx context.Context, t *testing.T, n, d string, wantVersionID int32) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}
		ds, ok := s.RootModule().Resources[d]
		if !ok {
			return fmt.Errorf("Not found: %s", d)
		}

		conn := acctest.ProviderMeta(ctx, t).NetworkManagerClient(ctx)
		coreNetworkID := rs.Primary.ID

		input := networkmanager.PutCoreNetworkPolicyInput{
			CoreNetworkId:  aws.String(coreNetworkID),
			PolicyDocument: aws.String(ds.Primary.Attributes[names.AttrJSON]),
		}
		output, err := conn.PutCoreNetworkPolicy(ctx, &input)
		if err != nil {
			return err
		}

		// The test configuration refers to the version by its ID, so it must be the one expected.
		if got := aws.ToInt32(output.CoreNetworkPolicy.PolicyVersionId); got != wantVersionID {
			return fmt.Errorf("put policy version %d on core network %s, want %d", got, coreNetworkID, wantVersionID)
		}

		_, err = tfnetworkmanager.WaitCoreNetworkPolicyCreated(ctx, conn, coreNetworkID, wantVersionID, 10*time.Minute)

		return err
	}
}

func testAccCheckCoreNetworkPolicyDryRunAvailable(ctx context.Context, t *testing.T, n string, policyVersionID int32, updatedAt *time.Time) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).NetworkManagerClient(ctx)

		output, err := tfnetworkmanager.FindCoreNetworkPolicyByTwoPartKey(ctx, conn, rs.Primary.ID, policyVersionID)
		if err != nil {
			return err
		}

		if got, want := output.DryRunState, awstypes.DryRunStateAvailable; got != want {
			return fmt.Errorf("dry run state of policy version %d on core network %s is %s, want %s", policyVersionID, rs.Primary.ID, got, want)
		}

		*updatedAt = aws.ToTime(output.DryRunUpdatedAt)

		return nil
	}
}

// testAccCoreNetworkPolicyDryRunConfig_base attaches a VPC so that the dry run has routes to predict.
func testAccCoreNetworkPolicyDryRunConfig_base(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 2), fmt.Sprintf(`
resource "aws_networkmanager_global_network" "test" {}

data "aws_networkmanager_core_network_policy_document" "test" {
  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[1]q
    }
  }

  segments {
    name                          = "prod"
    require_attachment_acceptance = false
  }

  attachment_policies {
    rule_number     = 1
    condition_logic = "or"

    conditions {
      type = "any"
    }

    action {
      association_method = "constant"
      segment            = "prod"
    }
  }
}

data "aws_networkmanager_core_network_policy_document" "next" {
  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[1]q
    }
  }

  segments {
    name                          = "prod"
    require_attachment_acceptance = false
  }

  attachment_policies {
    rule_number     = 1
    condition_logic = "or"

    conditions {
      type = "any"
    }

    action {
      association_method = "constant"
      segment            = "prod"
    }
  }

  segments {
    name = "dev"
  }
}

resource "aws_networkmanager_core_network" "test" {
  global_network_id = aws_networkmanager_global_network.test.id
}

resource "aws_networkmanager_core_network_policy_attachment" "test" {
  core_network_id = aws_networkmanager_core_network.test.id
  policy_document = data.aws_networkmanager_core_network_policy_document.test.json
}

resource "aws_networkmanager_vpc_attachment" "test" {
  core_network_id = aws_networkmanager_core_network_policy_attachment.test.core_network_id
  subnet_arns     = aws_subnet.test[*].arn
  vpc_arn         = aws_vpc.test.arn
}
`, acctest.Region()))
}

func testAccStartCoreNetworkPolicyDryRunActionConfig_basic(rName string, policyVersionID int32, trigger string) string {
	return acctest.ConfigCompose(testAccCoreNetworkPolicyDryRunConfig_base(rName), fmt.Sprintf(`
action "aws_networkmanager_start_core_network_policy_dry_run" "test" {
  config {
    core_network_id   = aws_networkmanager_core_network.test.id
    policy_version_id = %[1]d
  }
}

resource "terraform_data" "test" {
  input = %[2]q

  lifecycle {
    action_trigger {
      events  = [after_create, after_update]
      actions = [action.aws_networkmanager_start_core_network_policy_dry_run.test]
    }
  }

  depends_on = [aws_networkmanager_vpc_attachment.test]
}
`, policyVersionID, trigger))
}
