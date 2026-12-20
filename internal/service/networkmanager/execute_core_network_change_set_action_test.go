// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager_test

import (
	"context"
	"fmt"
	"testing"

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

func TestAccNetworkManagerExecuteCoreNetworkChangeSetAction_basic(t *testing.T) {
	ctx := acctest.Context(t)
	const coreNetworkResourceName = "aws_networkmanager_core_network.test"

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
				// Version 1 is LIVE from creation; versions 2 and 3 are put without being executed.
				Config: testAccExecuteCoreNetworkChangeSetConfig_base(),
				Check: resource.ComposeTestCheckFunc(
					testAccPutCoreNetworkPolicyVersion(ctx, t, coreNetworkResourceName, "data.aws_networkmanager_core_network_policy_document.v2", 2),
					testAccPutCoreNetworkPolicyVersion(ctx, t, coreNetworkResourceName, "data.aws_networkmanager_core_network_policy_document.v3", 3),
				),
			},
			{
				Config: testAccExecuteCoreNetworkChangeSetActionConfig_basic(2, "1"),
				Check:  testAccCheckCoreNetworkLivePolicyVersion(ctx, t, coreNetworkResourceName, 2),
			},
			{
				// Invoking the action again on the live version is a no-op.
				Config: testAccExecuteCoreNetworkChangeSetActionConfig_basic(2, "2"),
				Check:  testAccCheckCoreNetworkLivePolicyVersion(ctx, t, coreNetworkResourceName, 2),
			},
			{
				// Executing version 2 made version 3 out of date.
				Config:      testAccExecuteCoreNetworkChangeSetActionConfig_basic(3, "3"),
				ExpectError: regexache.MustCompile(`change\s+set\s+state\s+OUT_OF_DATE`),
			},
		},
	})
}

func testAccCheckCoreNetworkLivePolicyVersion(ctx context.Context, t *testing.T, n string, want int32) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).NetworkManagerClient(ctx)

		input := networkmanager.GetCoreNetworkPolicyInput{
			Alias:         awstypes.CoreNetworkPolicyAliasLive,
			CoreNetworkId: aws.String(rs.Primary.ID),
		}
		output, err := conn.GetCoreNetworkPolicy(ctx, &input)
		if err != nil {
			return err
		}

		if got := aws.ToInt32(output.CoreNetworkPolicy.PolicyVersionId); got != want {
			return fmt.Errorf("live policy version of core network %s is %d, want %d", rs.Primary.ID, got, want)
		}

		policy, err := tfnetworkmanager.FindCoreNetworkPolicyByTwoPartKey(ctx, conn, rs.Primary.ID, want)
		if err != nil {
			return err
		}

		if got, want := policy.ChangeSetState, awstypes.ChangeSetStateExecutionSucceeded; got != want {
			return fmt.Errorf("change set state of live policy version %d is %s, want %s", aws.ToInt32(policy.PolicyVersionId), got, want)
		}

		return nil
	}
}

// testAccExecuteCoreNetworkChangeSetConfig_base creates the core network with its first policy version rather than
// with an aws_networkmanager_core_network_policy_attachment, which would see the executed version as drift.
func testAccExecuteCoreNetworkChangeSetConfig_base() string {
	return fmt.Sprintf(`
resource "aws_networkmanager_global_network" "test" {}

data "aws_networkmanager_core_network_policy_document" "v1" {
  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[1]q
    }
  }

  segments {
    name = "prod"
  }
}

data "aws_networkmanager_core_network_policy_document" "v2" {
  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[1]q
    }
  }

  segments {
    name = "prod"
  }

  segments {
    name = "dev"
  }
}

data "aws_networkmanager_core_network_policy_document" "v3" {
  core_network_configuration {
    asn_ranges = ["64512-65534"]

    edge_locations {
      location = %[1]q
    }
  }

  segments {
    name = "prod"
  }

  segments {
    name = "test"
  }
}

resource "aws_networkmanager_core_network" "test" {
  global_network_id    = aws_networkmanager_global_network.test.id
  create_base_policy   = true
  base_policy_document = data.aws_networkmanager_core_network_policy_document.v1.json
}
`, acctest.Region())
}

func testAccExecuteCoreNetworkChangeSetActionConfig_basic(policyVersionID int32, trigger string) string {
	return acctest.ConfigCompose(testAccExecuteCoreNetworkChangeSetConfig_base(), fmt.Sprintf(`
action "aws_networkmanager_execute_core_network_change_set" "test" {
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
      actions = [action.aws_networkmanager_execute_core_network_change_set.test]
    }
  }
}
`, policyVersionID, trigger))
}
