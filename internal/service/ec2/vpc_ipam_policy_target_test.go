// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccVPCIPAMPolicyTarget_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
		"IPAMPolicyTarget": {
			acctest.CtBasic:      testAccVPCIPAMPolicyTarget_basic,
			acctest.CtDisappears: testAccVPCIPAMPolicyTarget_disappears,
			"replaced":           testAccVPCIPAMPolicyTarget_replaced,
			"Identity":           testAccVPCIPAMPolicyTarget_identitySerial,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

// Prerequisites:
// * AWS Organization with trusted access enabled for ipam.amazonaws.com
// * IPAM delegated administrator account
// Authenticate with the IPAM delegated administrator account as target account and the management account as alternate.
func TestAccVPCIPAMPolicyTarget_organizationSerial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
		"IPAMPolicyTarget": {
			"organizationalUnit": testAccVPCIPAMPolicyTarget_organizationalUnit,
			"account":            testAccVPCIPAMPolicyTarget_account,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

func TestIPAMPolicyTargetImportIDParse(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		id      string
		wantID  string
		want    map[string]any
		wantErr bool
	}{
		"own account": {
			id:     "ipam-policy-0123456789abcdef0",
			wantID: "ipam-policy-0123456789abcdef0",
			want: map[string]any{
				"ipam_policy_id": "ipam-policy-0123456789abcdef0",
			},
		},
		"organizational unit": {
			id:     "ipam-policy-0123456789abcdef0,ou-ab12-cd345678",
			wantID: "ipam-policy-0123456789abcdef0,ou-ab12-cd345678",
			want: map[string]any{
				"ipam_policy_id":         "ipam-policy-0123456789abcdef0",
				"organization_target_id": "ou-ab12-cd345678",
			},
		},
		"account": {
			id:     "ipam-policy-0123456789abcdef0," + acctest.Ct12Digit,
			wantID: "ipam-policy-0123456789abcdef0," + acctest.Ct12Digit,
			want: map[string]any{
				"ipam_policy_id":         "ipam-policy-0123456789abcdef0",
				"organization_target_id": acctest.Ct12Digit,
			},
		},
		"not a policy ID": {
			id:      "ou-ab12-cd345678",
			wantErr: true,
		},
		"empty target": {
			id:      "ipam-policy-0123456789abcdef0,",
			wantErr: true,
		},
		"too many parts": {
			id:      "ipam-policy-0123456789abcdef0,ou-ab12-cd345678,extra",
			wantErr: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			gotID, got, err := tfec2.IPAMPolicyTargetImportID{}.Parse(testCase.id)

			if got, want := err != nil, testCase.wantErr; got != want {
				t.Fatalf("Parse(%q) err %t, want %t: %v", testCase.id, got, want, err)
			}

			if gotID != testCase.wantID {
				t.Errorf("Parse(%q) ID %q, want %q", testCase.id, gotID, testCase.wantID)
			}

			if diff := cmp.Diff(testCase.want, got); diff != "" {
				t.Errorf("unexpected diff (+want, -got): %s", diff)
			}
		})
	}
}

func testAccVPCIPAMPolicyTarget_basic(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_vpc_ipam_policy_target.test"
	policyResourceName := "aws_vpc_ipam_policy.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyTargetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyTargetConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyTargetExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, "ipam_policy_id", policyResourceName, names.AttrID),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("organization_target_id"), knownvalue.Null()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "ipam_policy_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "ipam_policy_id",
			},
		},
	})
}

func testAccVPCIPAMPolicyTarget_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_vpc_ipam_policy_target.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyTargetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyTargetConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyTargetExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceIPAMPolicyTarget, resourceName),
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

// Enabling another policy for the same target replaces the managed one, which Terraform then re-creates.
func testAccVPCIPAMPolicyTarget_replaced(t *testing.T) {
	ctx := acctest.Context(t)
	resourceName := "aws_vpc_ipam_policy_target.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyTargetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyTargetConfig_replaced(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyTargetExists(ctx, t, resourceName),
					testAccCheckIPAMPolicyEnableForOwnAccount(ctx, t, "aws_vpc_ipam_policy.other"),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				// Re-enabling the managed policy replaces the other one again, so both policies can be destroyed.
				Config: testAccIPAMPolicyTargetConfig_replaced(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyTargetExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
		},
	})
}

func testAccVPCIPAMPolicyTarget_organizationalUnit(t *testing.T) {
	ctx := acctest.Context(t)
	providers := make(map[string]*schema.Provider)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_vpc_ipam_policy_target.test"
	ouResourceName := "aws_organizations_organizational_unit.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckAlternateAccount(t)
			acctest.PreCheckOrganizationMemberAccount(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesNamedAlternate(ctx, t, providers),
		CheckDestroy:             testAccCheckIPAMPolicyTargetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// Run a simple configuration to initialize the alternate providers.
				Config: testAccIPAMPolicyTargetConfig_init(),
			},
			{
				PreConfig: func() {
					// Can only run check here because the provider is not available until the previous step.
					acctest.PreCheckOrganizationManagementAccountWithProvider(ctx, t, acctest.NamedProviderFunc(acctest.ProviderNameAlternate, providers))
				},
				Config: testAccIPAMPolicyTargetConfig_organizationalUnit(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyTargetExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, "organization_target_id", ouResourceName, names.AttrID),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectIdentity(resourceName, map[string]knownvalue.Check{
						names.AttrAccountID:      knownvalue.NotNull(),
						names.AttrRegion:         knownvalue.StringExact(acctest.Region()),
						"ipam_policy_id":         knownvalue.NotNull(),
						"organization_target_id": knownvalue.NotNull(),
					}),
					statecheck.ExpectIdentityValueMatchesState(resourceName, tfjsonpath.New("organization_target_id")),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, ",", "ipam_policy_id", "organization_target_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "ipam_policy_id",
			},
			{
				ResourceName:    resourceName,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		},
	})
}

func testAccVPCIPAMPolicyTarget_account(t *testing.T) {
	ctx := acctest.Context(t)
	providers := make(map[string]*schema.Provider)
	resourceName := "aws_vpc_ipam_policy_target.test"
	callerResourceName := "data.aws_caller_identity.alternate"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckAlternateAccount(t)
			acctest.PreCheckOrganizationMemberAccount(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesNamedAlternate(ctx, t, providers),
		CheckDestroy:             testAccCheckIPAMPolicyTargetDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// Run a simple configuration to initialize the alternate providers.
				Config: testAccIPAMPolicyTargetConfig_init(),
			},
			{
				PreConfig: func() {
					// Can only run check here because the provider is not available until the previous step.
					acctest.PreCheckOrganizationManagementAccountWithProvider(ctx, t, acctest.NamedProviderFunc(acctest.ProviderNameAlternate, providers))
				},
				Config: testAccIPAMPolicyTargetConfig_account(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyTargetExists(ctx, t, resourceName),
					resource.TestCheckResourceAttrPair(resourceName, "organization_target_id", callerResourceName, names.AttrAccountID),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, ",", "ipam_policy_id", "organization_target_id"),
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "ipam_policy_id",
			},
		},
	})
}

func testAccCheckIPAMPolicyTargetExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		return tfec2.FindIPAMPolicyTargetByTwoPartKey(ctx, conn, rs.Primary.Attributes["ipam_policy_id"], rs.Primary.Attributes["organization_target_id"])
	}
}

func testAccCheckIPAMPolicyTargetDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_vpc_ipam_policy_target" {
				continue
			}

			err := tfec2.FindIPAMPolicyTargetByTwoPartKey(ctx, conn, rs.Primary.Attributes["ipam_policy_id"], rs.Primary.Attributes["organization_target_id"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("IPAM Policy Target %s still exists", rs.Primary.Attributes["ipam_policy_id"])
		}

		return nil
	}
}

func testAccCheckIPAMPolicyEnableForOwnAccount(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)
		id := rs.Primary.Attributes[names.AttrID]

		input := ec2.EnableIpamPolicyInput{
			IpamPolicyId: aws.String(id),
		}
		if _, err := conn.EnableIpamPolicy(ctx, &input); err != nil {
			return err
		}

		// Wait until the newly enabled policy is reported, otherwise the post-apply refresh can still see the old one.
		_, err := tfresource.RetryWhenNotFound(ctx, 5*time.Minute, func(ctx context.Context) (any, error) {
			return nil, tfec2.FindIPAMPolicyTargetByTwoPartKey(ctx, conn, id, "")
		})

		return err
	}
}

// Enabling a policy only takes effect on an Advanced Tier IPAM.
const testAccIPAMPolicyTargetConfig_base = `
data "aws_region" "current" {}

resource "aws_vpc_ipam" "test" {
  tier = "advanced"

  operating_regions {
    region_name = data.aws_region.current.region
  }

  cascade = true
}

resource "aws_vpc_ipam_policy" "test" {
  ipam_id = aws_vpc_ipam.test.id
}
`

func testAccIPAMPolicyTargetConfig_basic() string {
	return acctest.ConfigCompose(testAccIPAMPolicyTargetConfig_base, `
resource "aws_vpc_ipam_policy_target" "test" {
  ipam_policy_id = aws_vpc_ipam_policy.test.id
}
`)
}

func testAccIPAMPolicyTargetConfig_replaced() string {
	return acctest.ConfigCompose(testAccIPAMPolicyTargetConfig_base, `
resource "aws_vpc_ipam_policy" "other" {
  ipam_id = aws_vpc_ipam.test.id
}

resource "aws_vpc_ipam_policy_target" "test" {
  ipam_policy_id = aws_vpc_ipam_policy.test.id
}
`)
}

func testAccIPAMPolicyTargetConfig_init() string {
	return acctest.ConfigCompose(acctest.ConfigAlternateAccountProvider(), `
data "aws_caller_identity" "alternate" {
  provider = "awsalternate"
}
`)
}

func testAccIPAMPolicyTargetConfig_organizationalUnit(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigAlternateAccountProvider(), testAccIPAMPolicyTargetConfig_base, fmt.Sprintf(`
data "aws_organizations_organization" "test" {
  provider = "awsalternate"
}

# An empty OU, so that no account is affected by the policy.
resource "aws_organizations_organizational_unit" "test" {
  provider = "awsalternate"

  name      = %[1]q
  parent_id = data.aws_organizations_organization.test.roots[0].id
}

resource "aws_vpc_ipam_policy_target" "test" {
  ipam_policy_id         = aws_vpc_ipam_policy.test.id
  organization_target_id = aws_organizations_organizational_unit.test.id
}
`, rName))
}

func testAccIPAMPolicyTargetConfig_account() string {
	return acctest.ConfigCompose(acctest.ConfigAlternateAccountProvider(), testAccIPAMPolicyTargetConfig_base, `
data "aws_caller_identity" "alternate" {
  provider = "awsalternate"
}

resource "aws_vpc_ipam_policy_target" "test" {
  ipam_policy_id         = aws_vpc_ipam_policy.test.id
  organization_target_id = data.aws_caller_identity.alternate.account_id
}
`)
}
