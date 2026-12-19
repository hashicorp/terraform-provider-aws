// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudwatchomni_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudwatchomni/types"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfcloudwatchomni "github.com/hashicorp/terraform-provider-aws/internal/service/cloudwatchomni"
	"github.com/hashicorp/terraform-provider-aws/names"
)

var (
	checkSLOARN = tfknownvalue.RegionalARNRegexp("cloudwatch", regexache.MustCompile(`omni-slo/[0-9a-f]+`))
	checkSLOID  = knownvalue.StringRegexp(regexache.MustCompile(`^[0-9a-f]+$`))
)

func testAccSLO_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.OmniSlo
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_cloudwatchomni_slo.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudWatchOmniServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSLODestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSLOExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), checkSLOARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("objective"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrTarget: knownvalue.Float64Exact(99.9),
							"time_window": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"calendar": knownvalue.ListSizeExact(0),
									"rolling": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"days": knownvalue.Int32Exact(30),
										}),
									}),
								}),
							}),
							"warning_budget_consumed_ratio": knownvalue.Null(),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_attributes"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"cloud_account_id":            knownvalue.Null(),
							"cloud_provider":              knownvalue.Null(),
							"cloud_region":                knownvalue.Null(),
							"deployment_environment_name": knownvalue.Null(),
							names.AttrServiceName:         knownvalue.StringExact("checkout"),
							"service_namespace":           knownvalue.Null(),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("sli"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"events": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"bad": knownvalue.ListSizeExact(0),
									"good": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											names.AttrExpression: knownvalue.StringExact(`sum(increase(http_requests_total{code="200"}[$__interval]))`),
											"language":           tfknownvalue.StringExact(awstypes.QueryLanguagePromql),
										}),
									}),
									"total": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											names.AttrExpression: knownvalue.StringExact("sum(increase(http_requests_total[$__interval]))"),
											"language":           tfknownvalue.StringExact(awstypes.QueryLanguagePromql),
										}),
									}),
								}),
							}),
							"periods": knownvalue.ListSizeExact(0),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("slo_id"), checkSLOID),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("space_id"), knownvalue.NotNull()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "space_id", "slo_id"),
				ImportStateVerifyIdentifierAttribute: "slo_id",
			},
		},
	})
}

func testAccSLO_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.OmniSlo
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_cloudwatchomni_slo.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudWatchOmniServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSLODestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSLOExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfcloudwatchomni.ResourceSLO, resourceName),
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

// testAccSLO_update switches the time window from rolling to calendar and the SLI from
// events to periods in place, and sets every optional argument.
func testAccSLO_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.OmniSlo
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_cloudwatchomni_slo.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudWatchOmniServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSLODestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSLOExists(ctx, t, resourceName, &v1),
				),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/update/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSLOExists(ctx, t, resourceName, &v2),
					testAccCheckSLONotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("checkout latency")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("objective"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							names.AttrTarget: knownvalue.Float64Exact(99.5),
							"time_window": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"calendar": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"time_zone":      knownvalue.StringExact("Europe/London"),
											names.AttrUnit:   tfknownvalue.StringExact(awstypes.SloCalendarUnitWeek),
											"week_start_day": tfknownvalue.StringExact(awstypes.SloWeekDaySunday),
										}),
									}),
									"rolling": knownvalue.ListSizeExact(0),
								}),
							}),
							"warning_budget_consumed_ratio": knownvalue.Float64Exact(0.5),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_attributes"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"cloud_account_id":            knownvalue.NotNull(),
							"cloud_provider":              knownvalue.StringExact("aws"),
							"cloud_region":                knownvalue.StringExact(acctest.Region()),
							"deployment_environment_name": knownvalue.StringExact("prod"),
							names.AttrServiceName:         knownvalue.StringExact("checkout"),
							"service_namespace":           knownvalue.StringExact("shop"),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("sli"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"events": knownvalue.ListSizeExact(0),
							"periods": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"bad": knownvalue.ListSizeExact(0),
									"good": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"comparator": tfknownvalue.StringExact(awstypes.ComparatorLte),
											"threshold":  knownvalue.Float64Exact(0.5),
										}),
									}),
									"period_minutes": knownvalue.Int32Exact(5),
									"query": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											names.AttrExpression: knownvalue.NotNull(),
											"language":           tfknownvalue.StringExact(awstypes.QueryLanguagePromql),
										}),
									}),
								}),
							}),
						}),
					})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/update/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrsImportStateIdFunc(resourceName, flex.ResourceIdSeparator, "space_id", "slo_id"),
				ImportStateVerifyIdentifierAttribute: "slo_id",
			},
			{
				// Back to the basic configuration in place, which also clears the description.
				ConfigDirectory: config.StaticDirectory("testdata/SLO/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSLOExists(ctx, t, resourceName, &v2),
					testAccCheckSLONotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
				},
			},
		},
	})
}

// testAccSLO_updateDefaults adds a calendar window and a period SLI in place without
// setting time_zone or period_minutes, so the service defaults must be read back.
func testAccSLO_updateDefaults(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 awstypes.OmniSlo
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_cloudwatchomni_slo.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudWatchOmniServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSLODestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSLOExists(ctx, t, resourceName, &v1),
				),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/SLO/update_defaults/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSLOExists(ctx, t, resourceName, &v2),
					testAccCheckSLONotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("objective").AtSliceIndex(0).AtMapKey("time_window").AtSliceIndex(0).AtMapKey("calendar"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"time_zone":    knownvalue.StringExact("UTC"),
							names.AttrUnit: tfknownvalue.StringExact(awstypes.SloCalendarUnitMonth),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("sli").AtSliceIndex(0).AtMapKey("periods").AtSliceIndex(0).AtMapKey("period_minutes"), knownvalue.Int32Exact(1)),
				},
			},
		},
	})
}

func testAccCheckSLODestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).CloudWatchOmniClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_cloudwatchomni_slo" {
				continue
			}

			_, err := tfcloudwatchomni.FindSLOByTwoPartKey(ctx, conn, rs.Primary.Attributes["space_id"], rs.Primary.Attributes["slo_id"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("CloudWatch Omni SLO %s still exists", rs.Primary.Attributes["slo_id"])
		}

		return nil
	}
}

func testAccCheckSLOExists(ctx context.Context, t *testing.T, n string, v *awstypes.OmniSlo) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).CloudWatchOmniClient(ctx)

		output, err := tfcloudwatchomni.FindSLOByTwoPartKey(ctx, conn, rs.Primary.Attributes["space_id"], rs.Primary.Attributes["slo_id"])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckSLONotRecreated(before, after *awstypes.OmniSlo) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := before.SloId, after.SloId; *before != *after {
			return fmt.Errorf("CloudWatch Omni SLO recreated: %s, %s", *before, *after)
		}

		return nil
	}
}
