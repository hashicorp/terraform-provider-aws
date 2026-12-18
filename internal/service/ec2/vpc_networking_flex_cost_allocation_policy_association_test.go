// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestFlexCostAllocationNetworkResourceScopeTypeFromID(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		id     string
		want   awstypes.FlexCostAllocationNetworkResourceScopeType
		wantOK bool
	}{
		"account": {
			id:     acctest.Ct12Digit,
			want:   awstypes.FlexCostAllocationNetworkResourceScopeTypeAccount,
			wantOK: true,
		},
		"vpc": {
			id:     "vpc-0123456789abcdef0",
			want:   awstypes.FlexCostAllocationNetworkResourceScopeTypeVpc,
			wantOK: true,
		},
		"subnet": {
			id:     "subnet-0123456789abcdef0",
			want:   awstypes.FlexCostAllocationNetworkResourceScopeTypeSubnet,
			wantOK: true,
		},
		"short account": {
			id: "12345678901",
		},
		"long account": {
			id: "1234567890123",
		},
		"NAT gateway": {
			id: "nat-0123456789abcdef0",
		},
		"VPC peering connection": {
			id: "pcx-0123456789abcdef0",
		},
		"VPC endpoint": {
			id: "vpce-0123456789abcdef0",
		},
		"empty": {
			id: "",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, ok := tfec2.FlexCostAllocationNetworkResourceScopeTypeFromID(testCase.id)
			if ok != testCase.wantOK {
				t.Fatalf("ok = %t, want %t", ok, testCase.wantOK)
			}
			if got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"
	policyResourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"
	vpcResourceName := "aws_vpc.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v),
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationEffectiveAfterAssociated(&v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("associated_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("association_mode"), tfknownvalue.StringExact(awstypes.FlexCostAllocationAssociationModeScope)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("expected_effective_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrID), knownvalue.StringRegexp(regexache.MustCompile(`^fcapassoc-[0-9a-f]+$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("managed_by"), tfknownvalue.StringExact(awstypes.ManagedByAccount)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_resource_id"), vpcResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_scope_type"), tfknownvalue.StringExact(awstypes.FlexCostAllocationNetworkResourceScopeTypeVpc)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("owner_account"), tfknownvalue.AccountID()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("policy_id"), policyResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceNetworkingFlexCostAllocationPolicyAssociation, resourceName),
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

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_scopeSubnet(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"
	subnetResourceName := "aws_subnet.test[0]"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_scopeSubnet(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("association_mode"), tfknownvalue.StringExact(awstypes.FlexCostAllocationAssociationModeScope)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_resource_id"), subnetResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_scope_type"), tfknownvalue.StringExact(awstypes.FlexCostAllocationNetworkResourceScopeTypeSubnet)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// An account can have only one account-scope association across all policy
// types, so account-scope tests run serially.
func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		"scopeAccount": testAccVPCNetworkingFlexCostAllocationPolicyAssociation_scopeAccount,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccVPCNetworkingFlexCostAllocationPolicyAssociation_scopeAccount(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t)
			testAccPreCheckNetworkingFlexCostAllocationPolicyAssociationNoAccountScope(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_scopeAccount(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("association_mode"), tfknownvalue.StringExact(awstypes.FlexCostAllocationAssociationModeScope)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_id"), tfknownvalue.AccountID()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_scope_type"), tfknownvalue.StringExact(awstypes.FlexCostAllocationNetworkResourceScopeTypeAccount)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_directPCX(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"
	peeringResourceName := "aws_vpc_peering_connection.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_direct(rName, "pcx", peeringResourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("association_mode"), tfknownvalue.StringExact(awstypes.FlexCostAllocationAssociationModeDirect)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_resource_id"), peeringResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_scope_type"), knownvalue.Null()),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_directNATGateway(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"
	natGatewayResourceName := "aws_nat_gateway.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_direct(rName, "natgw", natGatewayResourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("association_mode"), tfknownvalue.StringExact(awstypes.FlexCostAllocationAssociationModeDirect)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_resource_id"), natGatewayResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_scope_type"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_directInstance(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"
	instanceResourceName := "aws_instance.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_direct(rName, "ec2", instanceResourceName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("association_mode"), tfknownvalue.StringExact(awstypes.FlexCostAllocationAssociationModeDirect)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("network_resource_id"), instanceResourceName, tfjsonpath.New(names.AttrID), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_scope_type"), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_alreadyAssociated(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_twoPolicies(rName, "natgw", "natgw"),
				ExpectError: regexache.MustCompile(`(?s)ResourceAlreadyAssociated.*existing association\s+fcapassoc-`),
			},
		},
	})
}

// A resource can have only one association, even with policies of different types.
func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_scopeAcrossTypes(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_twoPolicies(rName, "natgw", "pcx"),
				ExpectError: regexache.MustCompile(`ResourceAlreadyAssociated`),
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_typeMismatch(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_direct(rName, "natgw", "aws_vpc_peering_connection.test"),
				ExpectError: regexache.MustCompile(`InvalidResource`),
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_policyForceNew(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.FlexCostAllocationPolicyAssociationDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy_association.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policySwap(rName, "first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("policy_id"), "aws_ec2_networking_flex_cost_allocation_policy.first", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policySwap(rName, "second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx, t, resourceName, &v2),
					testAccCheckNetworkingFlexCostAllocationPolicyAssociationRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("policy_id"), "aws_ec2_networking_flex_cost_allocation_policy.second", tfjsonpath.New(names.AttrID), compare.ValuesSame()),
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicyAssociation_validation(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_validation("fcap-0123456789abcdef0", "vpc-0123456789abcdef0", "account"),
				ExpectError: regexache.MustCompile(`network_resource_scope_type "account" requires network_resource_id to be a\s+12-digit account ID`),
			},
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_validation("fcap-0123456789abcdef0", acctest.Ct12Digit, "vpc"),
				ExpectError: regexache.MustCompile(`network_resource_scope_type "vpc" requires network_resource_id to be a VPC\s+ID`),
			},
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_validation("fcap-0123456789abcdef0", "nat-0123456789abcdef0", "subnet"),
				ExpectError: regexache.MustCompile(`network_resource_scope_type "subnet" requires network_resource_id to be a\s+subnet ID`),
			},
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_validation("fcap-0123456789abcdef0", "nat-0123456789abcdef0", "natgw"),
				ExpectError: regexache.MustCompile(`Invalid String Enum Value`),
			},
			{
				Config:      testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_validation("policy-0123456789abcdef0", "vpc-0123456789abcdef0", "vpc"),
				ExpectError: regexache.MustCompile(`must be a flex cost allocation policy ID`),
			},
		},
	})
}

func testAccCheckNetworkingFlexCostAllocationPolicyAssociationExists(ctx context.Context, t *testing.T, n string, v *awstypes.FlexCostAllocationPolicyAssociationDescription) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindNetworkingFlexCostAllocationPolicyAssociationByID(ctx, conn, rs.Primary.ID)
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckNetworkingFlexCostAllocationPolicyAssociationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ec2_networking_flex_cost_allocation_policy_association" {
				continue
			}

			_, err := tfec2.FindNetworkingFlexCostAllocationPolicyAssociationByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Networking Flex Cost Allocation Policy Association %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckNetworkingFlexCostAllocationPolicyAssociationRecreated(before, after *awstypes.FlexCostAllocationPolicyAssociationDescription) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.FcaPolicyAssociationId), aws.ToString(after.FcaPolicyAssociationId); before == after {
			return fmt.Errorf("EC2 Networking Flex Cost Allocation Policy Association (%s) not recreated", before)
		}

		return nil
	}
}

// An association takes effect later than it is created, never at once.
func testAccCheckNetworkingFlexCostAllocationPolicyAssociationEffectiveAfterAssociated(v *awstypes.FlexCostAllocationPolicyAssociationDescription) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		associatedAt, expectedEffectiveAt := aws.ToTime(v.AssociatedAt), aws.ToTime(v.ExpectedEffectiveAt)
		if !expectedEffectiveAt.After(associatedAt) {
			return fmt.Errorf("expected_effective_at (%s) is not after associated_at (%s)", expectedEffectiveAt.Format(time.RFC3339), associatedAt.Format(time.RFC3339))
		}

		return nil
	}
}

func testAccPreCheckNetworkingFlexCostAllocationPolicyAssociationNoAccountScope(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

	input := ec2.DescribeNetworkingFlexCostAllocationPolicyAssociationsInput{
		Filters: []awstypes.Filter{
			{
				Name:   aws.String("resource-id"),
				Values: []string{acctest.AccountID(ctx)},
			},
		},
	}

	output, err := conn.DescribeNetworkingFlexCostAllocationPolicyAssociations(ctx, &input)

	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}

	if len(output.FcaPolicyAssociations) > 0 {
		t.Skipf("skipping acceptance testing: account already has a scope association (%s)", aws.ToString(output.FcaPolicyAssociations[0].FcaPolicyAssociationId))
	}
}

func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy(name, networkResourceType string) string {
	documents := map[string]string{
		"ec2":   "instance_policy_document",
		"natgw": "nat_policy_document",
		"pcx":   "pcx_policy_document",
	}

	return fmt.Sprintf(`
resource "aws_ec2_networking_flex_cost_allocation_policy" %[1]q {
  network_resource_type = %[2]q

  %[3]s {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }
}
`, name, networkResourceType, documents[networkResourceType])
}

func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_basic(rName string) string {
	return acctest.ConfigCompose(
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("test", "natgw"),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.test.id
  network_resource_id         = aws_vpc.test.id
  network_resource_scope_type = "vpc"
}
`, rName))
}

func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_scopeSubnet(rName string) string {
	return acctest.ConfigCompose(
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("test", "natgw"),
		acctest.ConfigVPCWithSubnets(rName, 1),
		`
resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.test.id
  network_resource_id         = aws_subnet.test[0].id
  network_resource_scope_type = "subnet"
}
`)
}

func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_scopeAccount() string {
	return acctest.ConfigCompose(
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("test", "natgw"),
		`
data "aws_caller_identity" "current" {}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.test.id
  network_resource_id         = data.aws_caller_identity.current.account_id
  network_resource_scope_type = "account"
}
`)
}

// testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_direct creates
// a NAT gateway, an instance and a VPC peering connection, and associates a
// policy of the given type directly with one of them.
func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_direct(rName, networkResourceType, target string) string {
	var config string
	switch target {
	case "aws_instance.test":
		config = acctest.ConfigCompose(
			acctest.ConfigLatestAmazonLinux2HVMEBSX8664AMI(),
			acctest.AvailableEC2InstanceTypeForRegion("t3.micro", "t2.micro"),
			acctest.ConfigVPCWithSubnets(rName, 1),
			fmt.Sprintf(`
resource "aws_instance" "test" {
  ami           = data.aws_ami.amzn2-ami-minimal-hvm-ebs-x86_64.id
  instance_type = data.aws_ec2_instance_type_offering.available.instance_type
  subnet_id     = aws_subnet.test[0].id

  tags = {
    Name = %[1]q
  }
}
`, rName))
	case "aws_nat_gateway.test":
		// A private NAT gateway needs no internet gateway or Elastic IP.
		config = acctest.ConfigCompose(
			acctest.ConfigVPCWithSubnets(rName, 1),
			fmt.Sprintf(`
resource "aws_nat_gateway" "test" {
  connectivity_type = "private"
  subnet_id         = aws_subnet.test[0].id

  tags = {
    Name = %[1]q
  }
}
`, rName))
	case "aws_vpc_peering_connection.test":
		config = fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpc" "peer" {
  cidr_block = "10.1.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_vpc_peering_connection" "test" {
  vpc_id      = aws_vpc.test.id
  peer_vpc_id = aws_vpc.peer.id
  auto_accept = true

  tags = {
    Name = %[1]q
  }
}
`, rName)
	}

	return acctest.ConfigCompose(
		config,
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("test", networkResourceType),
		fmt.Sprintf(`
resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
  policy_id           = aws_ec2_networking_flex_cost_allocation_policy.test.id
  network_resource_id = %[1]s.id
}
`, target))
}

// testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_twoPolicies
// associates two policies with the same VPC, one after the other.
func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_twoPolicies(rName, firstType, secondType string) string {
	return acctest.ConfigCompose(
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("first", firstType),
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("second", secondType),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "first" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.first.id
  network_resource_id         = aws_vpc.test.id
  network_resource_scope_type = "vpc"
}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "second" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.second.id
  network_resource_id         = aws_vpc.test.id
  network_resource_scope_type = "vpc"

  depends_on = [aws_ec2_networking_flex_cost_allocation_policy_association.first]
}
`, rName))
}

func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policySwap(rName, policy string) string {
	return acctest.ConfigCompose(
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("first", "natgw"),
		testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_policy("second", "natgw"),
		fmt.Sprintf(`
resource "aws_vpc" "test" {
  cidr_block = "10.0.0.0/16"

  tags = {
    Name = %[1]q
  }
}

resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
  policy_id                   = aws_ec2_networking_flex_cost_allocation_policy.%[2]s.id
  network_resource_id         = aws_vpc.test.id
  network_resource_scope_type = "vpc"
}
`, rName, policy))
}

func testAccVPCNetworkingFlexCostAllocationPolicyAssociationConfig_validation(policyID, networkResourceID, scopeType string) string {
	return fmt.Sprintf(`
resource "aws_ec2_networking_flex_cost_allocation_policy_association" "test" {
  policy_id                   = %[1]q
  network_resource_id         = %[2]q
  network_resource_scope_type = %[3]q
}
`, policyID, networkResourceID, scopeType)
}
