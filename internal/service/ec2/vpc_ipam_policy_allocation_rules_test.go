// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestIPAMPolicyAllocationRulesImportIDParse(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		id      string
		wantID  string
		want    map[string]any
		wantErr bool
	}{
		"valid": {
			id:     "ipam-policy-0123456789abcdef0,us-west-2,eip",
			wantID: "ipam-policy-0123456789abcdef0,us-west-2,eip",
			want: map[string]any{
				"ipam_policy_id":       "ipam-policy-0123456789abcdef0",
				"locale":               "us-west-2",
				names.AttrResourceType: "eip",
			},
		},
		"too few parts": {
			id:      "ipam-policy-0123456789abcdef0,us-west-2",
			wantErr: true,
		},
		"too many parts": {
			id:      "ipam-policy-0123456789abcdef0,us-west-2,eip,extra",
			wantErr: true,
		},
		"empty part": {
			id:      "ipam-policy-0123456789abcdef0,,eip",
			wantErr: true,
		},
		"invalid resource type": {
			id:      "ipam-policy-0123456789abcdef0,us-west-2,bogus",
			wantErr: true,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			gotID, got, err := tfec2.IPAMPolicyAllocationRulesImportID{}.Parse(testCase.id)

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

func TestSelectIPAMPolicyAllocationRules(t *testing.T) {
	t.Parallel()

	rule := func(poolID string) awstypes.IpamPolicyAllocationRule {
		return awstypes.IpamPolicyAllocationRule{SourceIpamPoolId: aws.String(poolID)}
	}

	testCases := map[string]struct {
		documents []awstypes.IpamPolicyDocument
		want      []awstypes.IpamPolicyAllocationRule
		wantNF    bool
	}{
		"none": {
			wantNF: true,
		},
		// A filtered request for a pair with no rules returns this placeholder.
		"placeholder": {
			documents: []awstypes.IpamPolicyDocument{{
				AllocationRules: []awstypes.IpamPolicyAllocationRule{{}},
			}},
			wantNF: true,
		},
		"other resource type": {
			documents: []awstypes.IpamPolicyDocument{{
				AllocationRules: []awstypes.IpamPolicyAllocationRule{rule("ipam-pool-a")},
				Locale:          aws.String("us-west-2"),
				ResourceType:    awstypes.IpamPolicyResourceTypeRnat,
			}},
			wantNF: true,
		},
		"match keeps order": {
			documents: []awstypes.IpamPolicyDocument{{
				AllocationRules: []awstypes.IpamPolicyAllocationRule{rule("ipam-pool-b"), {}, rule("ipam-pool-a")},
				Locale:          aws.String("us-west-2"),
				ResourceType:    awstypes.IpamPolicyResourceTypeEip,
			}},
			want: []awstypes.IpamPolicyAllocationRule{rule("ipam-pool-b"), rule("ipam-pool-a")},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := tfec2.SelectIPAMPolicyAllocationRules(testCase.documents, "us-west-2", "eip")

			if testCase.wantNF {
				if !retry.NotFound(err) {
					t.Fatalf("want NotFound, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if diff := cmp.Diff(testCase.want, got.AllocationRules, cmpopts.IgnoreUnexported(awstypes.IpamPolicyAllocationRule{})); diff != "" {
				t.Errorf("unexpected diff (+want, -got): %s", diff)
			}
		})
	}
}

func TestAccVPCIPAMPolicyAllocationRules_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]map[string]func(t *testing.T){
		"IPAMPolicyAllocationRules": {
			acctest.CtBasic:      testAccVPCIPAMPolicyAllocationRules_basic,
			acctest.CtDisappears: testAccVPCIPAMPolicyAllocationRules_disappears,
			"update":             testAccVPCIPAMPolicyAllocationRules_update,
			"multipleTuples":     testAccVPCIPAMPolicyAllocationRules_multipleTuples,
			"resourceType":       testAccVPCIPAMPolicyAllocationRules_resourceType,
			"Identity":           testAccVPCIPAMPolicyAllocationRules_identitySerial,
		},
	}

	acctest.RunSerialTests2Levels(t, testCases, 0)
}

func testAccVPCIPAMPolicyAllocationRules_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.IpamPolicyDocument
	resourceName := "aws_vpc_ipam_policy_allocation_rules.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyAllocationRulesDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_rules(1, "eip", 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "ipam_policy_id", "aws_vpc_ipam_policy.test", names.AttrID),
					resource.TestCheckResourceAttrPair(resourceName, "locale", "data.aws_region.current", names.AttrRegion),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrResourceType), knownvalue.StringExact("eip")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("allocation_rule"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"source_ipam_pool_id": knownvalue.NotNull(),
						}),
					})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("allocation_rule").AtSliceIndex(0).AtMapKey("source_ipam_pool_id"), "aws_vpc_ipam_pool.test[0]", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "ipam_policy_id", "locale", names.AttrResourceType),
				ImportStateVerifyIdentifierAttribute: "ipam_policy_id",
			},
		},
	})
}

func testAccVPCIPAMPolicyAllocationRules_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.IpamPolicyDocument
	resourceName := "aws_vpc_ipam_policy_allocation_rules.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyAllocationRulesDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_rules(1, "eip", 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceIPAMPolicyAllocationRules, resourceName),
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

// Rule order is significant, so reordering updates the rules in place.
func testAccVPCIPAMPolicyAllocationRules_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.IpamPolicyDocument
	resourceName := "aws_vpc_ipam_policy_allocation_rules.test"

	poolIDs := func(indexes ...int) statecheck.StateCheck {
		checks := make([]knownvalue.Check, 0, len(indexes))
		for range indexes {
			checks = append(checks, knownvalue.ObjectExact(map[string]knownvalue.Check{
				"source_ipam_pool_id": knownvalue.NotNull(),
			}))
		}
		return statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("allocation_rule"), knownvalue.ListExact(checks))
	}
	poolAt := func(ruleIndex, poolIndex int) statecheck.StateCheck {
		return statecheck.CompareValuePairs(resourceName, tfjsonpath.New("allocation_rule").AtSliceIndex(ruleIndex).AtMapKey("source_ipam_pool_id"), fmt.Sprintf("aws_vpc_ipam_pool.test[%d]", poolIndex), tfjsonpath.New(names.AttrID), compare.ValuesSame())
	}
	updateInPlace := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
		},
	}

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyAllocationRulesDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_rules(2, "eip", 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					poolIDs(0),
					poolAt(0, 0),
				},
			},
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_rules(2, "eip", 0, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: updateInPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					poolIDs(0, 1),
					poolAt(0, 0),
					poolAt(1, 1),
				},
			},
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_rules(2, "eip", 1, 0),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: updateInPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					poolIDs(1, 0),
					poolAt(0, 1),
					poolAt(1, 0),
				},
			},
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_rules(2, "eip", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: updateInPlace,
				ConfigStateChecks: []statecheck.StateCheck{
					poolIDs(1),
					poolAt(0, 1),
				},
			},
		},
	})
}

// Rules for different resource types on one policy are independent.
func testAccVPCIPAMPolicyAllocationRules_multipleTuples(t *testing.T) {
	ctx := acctest.Context(t)
	var eip, rnat awstypes.IpamPolicyDocument
	eipResourceName := "aws_vpc_ipam_policy_allocation_rules.test"
	rnatResourceName := "aws_vpc_ipam_policy_allocation_rules.rnat"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyAllocationRulesDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_multipleTuples(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, eipResourceName, &eip),
					testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, rnatResourceName, &rnat),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(eipResourceName, tfjsonpath.New("allocation_rule").AtSliceIndex(0).AtMapKey("source_ipam_pool_id"), "aws_vpc_ipam_pool.test[0]", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.CompareValuePairs(rnatResourceName, tfjsonpath.New("allocation_rule").AtSliceIndex(0).AtMapKey("source_ipam_pool_id"), "aws_vpc_ipam_pool.test[1]", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
		},
	})
}

// Every resource type the API accepts.
func testAccVPCIPAMPolicyAllocationRules_resourceType(t *testing.T) {
	ctx := acctest.Context(t)
	resourceTypes := enum.Values[awstypes.IpamPolicyResourceType]()

	checks := make([]resource.TestCheckFunc, 0, len(resourceTypes))
	for i, resourceType := range resourceTypes {
		resourceName := fmt.Sprintf("aws_vpc_ipam_policy_allocation_rules.test.%d", i)
		checks = append(checks,
			testAccCheckIPAMPolicyAllocationRulesExists(ctx, t, resourceName, &awstypes.IpamPolicyDocument{}),
			resource.TestCheckResourceAttr(resourceName, names.AttrResourceType, resourceType),
		)
	}

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckIPAMPolicyAllocationRulesDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccIPAMPolicyAllocationRulesConfig_resourceTypes(resourceTypes),
				Check:  resource.ComposeAggregateTestCheckFunc(checks...),
			},
		},
	})
}

func testAccCheckIPAMPolicyAllocationRulesExists(ctx context.Context, t *testing.T, n string, v *awstypes.IpamPolicyDocument) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindIPAMPolicyAllocationRulesByThreePartKey(ctx, conn, rs.Primary.Attributes["ipam_policy_id"], rs.Primary.Attributes["locale"], rs.Primary.Attributes[names.AttrResourceType])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckIPAMPolicyAllocationRulesDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_vpc_ipam_policy_allocation_rules" {
				continue
			}

			policyID, locale, resourceType := rs.Primary.Attributes["ipam_policy_id"], rs.Primary.Attributes["locale"], rs.Primary.Attributes[names.AttrResourceType]
			_, err := tfec2.FindIPAMPolicyAllocationRulesByThreePartKey(ctx, conn, policyID, locale, resourceType)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("IPAM Policy Allocation Rules %s,%s,%s still exist", policyID, locale, resourceType)
		}

		return nil
	}
}

// testAccIPAMPolicyAllocationRulesConfig_base creates an IPAM, a policy and poolCount public-scope pools with no CIDRs provisioned.
func testAccIPAMPolicyAllocationRulesConfig_base(poolCount int) string {
	return acctest.ConfigCompose(testAccIPAMPolicyConfig_basic(), fmt.Sprintf(`
resource "aws_vpc_ipam_pool" "test" {
  count = %[1]d

  address_family   = "ipv4"
  ipam_scope_id    = aws_vpc_ipam.test.public_default_scope_id
  locale           = data.aws_region.current.region
  aws_service      = "ec2"
  public_ip_source = "amazon"
}
`, poolCount))
}

func testAccIPAMPolicyAllocationRulesConfig_rules(poolCount int, resourceType string, poolIndexes ...int) string {
	indexes := tfslices.ApplyToAll(poolIndexes, strconv.Itoa)

	return acctest.ConfigCompose(testAccIPAMPolicyAllocationRulesConfig_base(poolCount), fmt.Sprintf(`
resource "aws_vpc_ipam_policy_allocation_rules" "test" {
  ipam_policy_id = aws_vpc_ipam_policy.test.id
  locale         = data.aws_region.current.region
  resource_type  = %[1]q

  dynamic "allocation_rule" {
    for_each = [%[2]s]

    content {
      source_ipam_pool_id = aws_vpc_ipam_pool.test[allocation_rule.value].id
    }
  }
}
`, resourceType, strings.Join(indexes, ", ")))
}

func testAccIPAMPolicyAllocationRulesConfig_multipleTuples() string {
	return acctest.ConfigCompose(testAccIPAMPolicyAllocationRulesConfig_rules(2, "eip", 0), `
resource "aws_vpc_ipam_policy_allocation_rules" "rnat" {
  ipam_policy_id = aws_vpc_ipam_policy.test.id
  locale         = data.aws_region.current.region
  resource_type  = "rnat"

  allocation_rule {
    source_ipam_pool_id = aws_vpc_ipam_pool.test[1].id
  }
}
`)
}

func testAccIPAMPolicyAllocationRulesConfig_resourceTypes(resourceTypes []string) string {
	return acctest.ConfigCompose(testAccIPAMPolicyAllocationRulesConfig_base(1), fmt.Sprintf(`
resource "aws_vpc_ipam_policy_allocation_rules" "test" {
  count = length(local.resource_types)

  ipam_policy_id = aws_vpc_ipam_policy.test.id
  locale         = data.aws_region.current.region
  resource_type  = local.resource_types[count.index]

  allocation_rule {
    source_ipam_pool_id = aws_vpc_ipam_pool.test[0].id
  }
}

locals {
  resource_types = [%[1]s]
}
`, `"`+strings.Join(resourceTypes, `", "`)+`"`))
}
