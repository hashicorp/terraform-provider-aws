// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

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
	tfstatecheck "github.com/hashicorp/terraform-provider-aws/internal/acctest/statecheck"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccVPCNetworkingFlexCostAllocationPolicy_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					tfstatecheck.ExpectRegionalARNFormat(resourceName, tfjsonpath.New(names.AttrARN), "ec2", "fca-policy/{id}"),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrID), knownvalue.StringRegexp(regexache.MustCompile(`^fcap-[0-9a-f]{17}$`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_policy_document"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("managed_by"), tfknownvalue.StringExact(awstypes.ManagedByAccount)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("nat_policy_document"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"cidr_range_specifications": knownvalue.ListExact([]knownvalue.Check{}),
							"dimensions": knownvalue.SetExact([]knownvalue.Check{
								tfknownvalue.StringExact(awstypes.FlexCostAllocationCostDimensionDataProcessing),
								tfknownvalue.StringExact(awstypes.FlexCostAllocationCostDimensionDataTransfer),
							}),
							"reporting_granularity": knownvalue.ListExact([]knownvalue.Check{
								tfknownvalue.StringExact(awstypes.FlexCostAllocationReportingGranularityVpc),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_type"), tfknownvalue.StringExact(awstypes.FlexCostAllocationNetworkResourceTypeNatgw)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("owner_account"), tfknownvalue.AccountID()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("pcx_policy_document"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("policy_created_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("show_back_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTagsAll), knownvalue.MapExact(map[string]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("updated_at"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("version_expected_effective_at"), knownvalue.NotNull()),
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

func TestAccVPCNetworkingFlexCostAllocationPolicy_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfec2.ResourceNetworkingFlexCostAllocationPolicy, resourceName),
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

func TestAccVPCNetworkingFlexCostAllocationPolicy_description(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"
	// A description change must not bump updated_at, or apply returns an inconsistent result.
	compareUpdatedAt := statecheck.CompareValue(compare.ValuesSame())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_description("first"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("first")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(1)),
					compareUpdatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// A description change doesn't create a new policy version.
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_description("second"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(1)),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("second")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(1)),
					compareUpdatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(1)),
					compareUpdatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicy_showBackEnabled(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_showBackEnabled(false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("show_back_enabled"), knownvalue.Bool(false)),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_showBackEnabled(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("latest_version")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("show_back_enabled"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicy_updateGranularity(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_granularity(string(awstypes.FlexCostAllocationReportingGranularityVpc)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("nat_policy_document").AtSliceIndex(0).AtMapKey("reporting_granularity"), knownvalue.ListExact([]knownvalue.Check{
						tfknownvalue.StringExact(awstypes.FlexCostAllocationReportingGranularityVpc),
					})),
				},
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_granularity(string(awstypes.FlexCostAllocationReportingGranularitySubnet)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("latest_version")),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("updated_at")),
						plancheck.ExpectUnknownValue(resourceName, tfjsonpath.New("version_expected_effective_at")),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("nat_policy_document").AtSliceIndex(0).AtMapKey("reporting_granularity"), knownvalue.ListExact([]knownvalue.Check{
						tfknownvalue.StringExact(awstypes.FlexCostAllocationReportingGranularitySubnet),
					})),
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicy_natgwCIDR(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_natgwCIDR(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("nat_policy_document").AtSliceIndex(0).AtMapKey("cidr_range_specifications"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrPrefix: knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"cidr_label": knownvalue.StringExact("team-b"),
									"cidr_range": knownvalue.StringExact("10.1.0.0/16"),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"cidr_label": knownvalue.StringExact("team-a"),
									"cidr_range": knownvalue.StringExact("10.0.0.0/16"),
								}),
							}),
							"prefixes_type": knownvalue.StringExact("source-prefixes"),
						}),
					})),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_natgwCIDRUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("latest_version"), knownvalue.Int32Exact(2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("nat_policy_document").AtSliceIndex(0).AtMapKey("cidr_range_specifications"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrPrefix: knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"cidr_label": knownvalue.StringExact("team-a"),
									"cidr_range": knownvalue.StringExact("10.0.0.0/16"),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"cidr_label": knownvalue.StringExact("team-b"),
									"cidr_range": knownvalue.StringExact("10.1.0.0/16"),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"cidr_label": knownvalue.StringExact("team-v6"),
									"cidr_range": knownvalue.StringExact("2001:db8::/32"),
								}),
							}),
							"prefixes_type": knownvalue.StringExact("destination-prefixes"),
						}),
					})),
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicy_instance(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_instance(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("instance_policy_document"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"cidr_range_specifications": knownvalue.ListExact([]knownvalue.Check{}),
							"dimensions": knownvalue.SetExact([]knownvalue.Check{
								tfknownvalue.StringExact(awstypes.FlexCostAllocationCostDimensionDataTransfer),
							}),
							"reporting_granularity": knownvalue.ListExact([]knownvalue.Check{
								tfknownvalue.StringExact(awstypes.FlexCostAllocationReportingGranularityEc2),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("nat_policy_document"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_type"), tfknownvalue.StringExact(awstypes.FlexCostAllocationNetworkResourceTypeEc2)),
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

func TestAccVPCNetworkingFlexCostAllocationPolicy_pcx(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_pcx(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("nat_policy_document"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("network_resource_type"), tfknownvalue.StringExact(awstypes.FlexCostAllocationNetworkResourceTypePcx)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("pcx_policy_document"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"cidr_range_specifications": knownvalue.ListExact([]knownvalue.Check{}),
							"dimensions": knownvalue.SetExact([]knownvalue.Check{
								tfknownvalue.StringExact(awstypes.FlexCostAllocationCostDimensionDataTransfer),
							}),
							"reporting_granularity": knownvalue.ListExact([]knownvalue.Check{
								tfknownvalue.StringExact(awstypes.FlexCostAllocationReportingGranularityPeeringId),
							}),
						}),
					})),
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

func TestAccVPCNetworkingFlexCostAllocationPolicy_networkResourceTypeForceNew(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.FlexCostAllocationPolicyDescription
	resourceName := "aws_ec2_networking_flex_cost_allocation_policy.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_basic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v1),
				),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_instance(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx, t, resourceName, &v2),
					testAccCheckNetworkingFlexCostAllocationPolicyRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}

func TestAccVPCNetworkingFlexCostAllocationPolicy_validation(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.EC2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("ec2", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["vpc"]
}
`),
				ExpectError: regexache.MustCompile(`requires\s+network_resource_type\s+"natgw"`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["vpc"]
}
pcx_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["vpc"]
}
`),
				ExpectError: regexache.MustCompile(`Exactly\s+one\s+of\s+instance_policy_document,\s+nat_policy_document\s+or\s+pcx_policy_document\s+must\s+be\s+specified`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["cidr"]
}
`),
				ExpectError: regexache.MustCompile(`cidr_range_specifications\s+is\s+required\s+when\s+reporting_granularity\s+is\s+"cidr"`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["vpc"]

  cidr_range_specifications {
    prefixes_type = "source-prefixes"

    prefix {
      cidr_label = "team-a"
      cidr_range = "10.0.0.0/16"
    }
  }
}
`),
				ExpectError: regexache.MustCompile(`cidr_range_specifications\s+can\s+only\s+be\s+specified\s+when\s+reporting_granularity`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("ec2", `
instance_policy_document {
  dimensions            = ["data-processing"]
  reporting_granularity = ["vpc"]
}
`),
				ExpectError: regexache.MustCompile(`Invalid\s+Attribute\s+Value\s+Match`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("pcx", `
pcx_policy_document {
  dimensions            = ["data-processing"]
  reporting_granularity = ["vpc"]
}
`),
				ExpectError: regexache.MustCompile(`Invalid\s+Attribute\s+Value\s+Match`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["peering-id"]
}
`),
				ExpectError: regexache.MustCompile(`Invalid\s+Attribute\s+Value\s+Match`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["vpc", "subnet"]
}
`),
				ExpectError: regexache.MustCompile(`list\s+must\s+contain\s+at\s+least\s+1\s+elements\s+and\s+at\s+most\s+1\s+elements`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["cidr"]

  cidr_range_specifications {
    prefixes_type = "source-prefixes"

    dynamic "prefix" {
      for_each = range(101)

      content {
        cidr_label = "label-${prefix.key}"
        cidr_range = "10.${prefix.key}.0.0/16"
      }
    }
  }
}
`),
				ExpectError: regexache.MustCompile(`set\s+must\s+contain\s+at\s+least\s+1\s+elements\s+and\s+at\s+most\s+100\s+elements`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["cidr"]

  cidr_range_specifications {
    prefixes_type = "source-prefixes"

    prefix {
      cidr_label = "team-a"
      cidr_range = "10.0.0.0/16"
    }

    prefix {
      cidr_label = "team-b"
      cidr_range = "10.0.0.0/16"
    }
  }
}
`),
				ExpectError: regexache.MustCompile(`cidr_range\s+"10.0.0.0/16"\s+is\s+specified\s+more\s+than\s+once`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["cidr"]

  cidr_range_specifications {
    prefixes_type = "source-prefixes"

    prefix {
      cidr_label = "team-a"
      cidr_range = "10.0.0.1/16"
    }
  }
}
`),
				ExpectError: regexache.MustCompile(`Invalid\s+Attribute\s+Value`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", `
nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["cidr"]

  cidr_range_specifications {
    prefixes_type = "source-prefixes"

    prefix {
      cidr_label = "-team-a"
      cidr_range = "10.0.0.0/16"
    }
  }
}
`),
				ExpectError: regexache.MustCompile(`must\s+start\s+with\s+a\s+letter\s+or\s+number`),
			},
			{
				Config: testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation("natgw", fmt.Sprintf(`
description = %[1]q

nat_policy_document {
  dimensions            = ["data-transfer"]
  reporting_granularity = ["vpc"]
}
`, strings.Repeat("a", 1025))),
				ExpectError: regexache.MustCompile(`string\s+length\s+must\s+be\s+between\s+1\s+and\s+1024`),
			},
		},
	})
}

func testAccCheckNetworkingFlexCostAllocationPolicyExists(ctx context.Context, t *testing.T, n string, v *awstypes.FlexCostAllocationPolicyDescription) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		output, err := tfec2.FindNetworkingFlexCostAllocationPolicyByID(ctx, conn, rs.Primary.ID)
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckNetworkingFlexCostAllocationPolicyDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ec2_networking_flex_cost_allocation_policy" {
				continue
			}

			_, err := tfec2.FindNetworkingFlexCostAllocationPolicyByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EC2 Networking Flex Cost Allocation Policy %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckNetworkingFlexCostAllocationPolicyRecreated(before, after *awstypes.FlexCostAllocationPolicyDescription) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.FcaPolicyId), aws.ToString(after.FcaPolicyId); before == after {
			return fmt.Errorf("EC2 Networking Flex Cost Allocation Policy (%s) not recreated", before)
		}

		return nil
	}
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_basic() string {
	return `
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer", "data-processing"]
    reporting_granularity = ["vpc"]
  }
}
`
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_description(description string) string {
	return fmt.Sprintf(`
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "natgw"
  description           = %[1]q

  nat_policy_document {
    dimensions            = ["data-transfer", "data-processing"]
    reporting_granularity = ["vpc"]
  }
}
`, description)
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_showBackEnabled(showBackEnabled bool) string {
	return fmt.Sprintf(`
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "natgw"
  show_back_enabled     = %[1]t

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["vpc"]
  }
}
`, showBackEnabled)
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_granularity(granularity string) string {
	return fmt.Sprintf(`
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = [%[1]q]
  }
}
`, granularity)
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_natgwCIDR() string {
	return `
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["cidr"]

    cidr_range_specifications {
      prefixes_type = "source-prefixes"

      prefix {
        cidr_label = "team-b"
        cidr_range = "10.1.0.0/16"
      }

      prefix {
        cidr_label = "team-a"
        cidr_range = "10.0.0.0/16"
      }
    }
  }
}
`
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_natgwCIDRUpdated() string {
	return `
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "natgw"

  nat_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["cidr"]

    cidr_range_specifications {
      prefixes_type = "destination-prefixes"

      prefix {
        cidr_label = "team-b"
        cidr_range = "10.1.0.0/16"
      }

      prefix {
        cidr_label = "team-a"
        cidr_range = "10.0.0.0/16"
      }

      prefix {
        cidr_label = "team-v6"
        cidr_range = "2001:db8::/32"
      }
    }
  }
}
`
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_instance() string {
	return `
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "ec2"

  instance_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["ec2"]
  }
}
`
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_pcx() string {
	return `
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = "pcx"

  pcx_policy_document {
    dimensions            = ["data-transfer"]
    reporting_granularity = ["peering-id"]
  }
}
`
}

func testAccVPCNetworkingFlexCostAllocationPolicyConfig_validation(networkResourceType, body string) string {
	return fmt.Sprintf(`
resource "aws_ec2_networking_flex_cost_allocation_policy" "test" {
  network_resource_type = %[1]q

%[2]s
}
`, networkResourceType, body)
}

func testAccPreCheckNetworkingFlexCostAllocationPolicy(ctx context.Context, t *testing.T) {
	conn := acctest.ProviderMeta(ctx, t).EC2Client(ctx)

	input := ec2.DescribeNetworkingFlexCostAllocationPoliciesInput{
		MaxResults: aws.Int32(5),
	}

	_, err := conn.DescribeNetworkingFlexCostAllocationPolicies(ctx, &input)

	if acctest.PreCheckSkipError(err) {
		t.Skipf("skipping acceptance testing: %s", err)
	}

	if err != nil {
		t.Fatalf("unexpected PreCheck error: %s", err)
	}
}
