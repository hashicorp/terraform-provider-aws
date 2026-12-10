// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package resiliencehubv2_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/resiliencehubv2/types"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	tfresiliencehubv2 "github.com/hashicorp/terraform-provider-aws/internal/service/resiliencehubv2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// The scoring configuration is a per-account, per-Region singleton, so its tests run serially.
func TestAccResilienceHubV2ScoringConfiguration_serial(t *testing.T) {
	t.Parallel()

	testCases := map[string]func(t *testing.T){
		acctest.CtBasic:           testAccScoringConfiguration_basic,
		acctest.CtDisappears:      testAccScoringConfiguration_disappears,
		"update":                  testAccScoringConfiguration_update,
		"alreadyExists":           testAccScoringConfiguration_alreadyExists,
		"orgStandard":             testAccScoringConfiguration_orgStandard,
		"Identity_basic":          testAccResilienceHubV2ScoringConfiguration_Identity_basic,
		"Identity_regionOverride": testAccResilienceHubV2ScoringConfiguration_Identity_regionOverride,
	}

	acctest.RunSerialTests1Level(t, testCases, 0)
}

func testAccScoringConfiguration_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var scoringConfiguration awstypes.ScoringConfiguration
	resourceName := "aws_resiliencehubv2_scoring_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ResilienceHubV2),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckScoringConfigurationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ScoringConfiguration/basic/"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckScoringConfigurationExists(ctx, t, resourceName, &scoringConfiguration),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrRegion), knownvalue.StringExact(acctest.Region())),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrScope), tfknownvalue.StringExact(awstypes.ScoringConfigurationScopeAccount)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("score_thresholds"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"fair": knownvalue.Int32Exact(60),
						"good": knownvalue.Int32Exact(80),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signals"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"failure_mode_assessment": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"failure_mode_assessment_recency": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"staleness_threshold_days": knownvalue.Int32Exact(30),
								names.AttrStatus:           tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
								names.AttrWeight:           knownvalue.Int32Exact(10),
							})}),
							"failure_mode_finding_resolution_rate": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"resolution_target_days": knownvalue.Int32Exact(30),
								names.AttrStatus:         tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
								names.AttrWeight:         knownvalue.Int32Exact(20),
							})}),
							"failure_mode_finding_severity": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								names.AttrStatus: tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
								names.AttrWeight: knownvalue.Int32Exact(30),
							})}),
							"policy_achievability": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								names.AttrStatus: tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
								names.AttrWeight: knownvalue.Int32Exact(20),
							})}),
						})}),
						"resilience_testing": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"test_run_success_rate": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								names.AttrStatus: tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
								names.AttrWeight: knownvalue.Int32Exact(20),
							})}),
						})}),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrSource), tfknownvalue.StringExact(awstypes.ScoringConfigurationSourceSelf)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.EnablementStatusEnabled)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("updated_at"), knownvalue.NotNull()),
				},
			},
			{
				ConfigDirectory:                      config.StaticDirectory("testdata/ScoringConfiguration/basic/"),
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: names.AttrRegion,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrRegion),
			},
		},
	})
}

func testAccScoringConfiguration_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var scoringConfiguration awstypes.ScoringConfiguration
	resourceName := "aws_resiliencehubv2_scoring_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ResilienceHubV2),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckScoringConfigurationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ScoringConfiguration/basic/"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckScoringConfigurationExists(ctx, t, resourceName, &scoringConfiguration),
					// nosemgrep:ci.semgrep.acctest.disappears-expect-resource-action -- The scoring configuration is a singleton that always exists; "disappearing" it disables scoring, so the plan is an update, not a create.
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfresiliencehubv2.ResourceScoringConfiguration, resourceName),
				),
				ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func testAccScoringConfiguration_update(t *testing.T) {
	ctx := acctest.Context(t)
	var scoringConfiguration awstypes.ScoringConfiguration
	resourceName := "aws_resiliencehubv2_scoring_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ResilienceHubV2),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckScoringConfigurationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ScoringConfiguration/update/"),
				ConfigVariables: config.Variables{
					"fair":                                 config.IntegerVariable(60),
					"good":                                 config.IntegerVariable(80),
					"failure_mode_finding_severity_weight": config.IntegerVariable(50),
					"test_run_success_rate_status":         config.StringVariable(string(awstypes.EnablementStatusEnabled)),
					"test_run_success_rate_weight":         config.IntegerVariable(50),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckScoringConfigurationExists(ctx, t, resourceName, &scoringConfiguration),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("score_thresholds"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"fair": knownvalue.Int32Exact(60),
						"good": knownvalue.Int32Exact(80),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signals").AtSliceIndex(0).AtMapKey("failure_mode_assessment").AtSliceIndex(0).AtMapKey("failure_mode_finding_severity"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrStatus: tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
						names.AttrWeight: knownvalue.Int32Exact(50),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signals").AtSliceIndex(0).AtMapKey("resilience_testing").AtSliceIndex(0).AtMapKey("test_run_success_rate"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrStatus: tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
						names.AttrWeight: knownvalue.Int32Exact(50),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.EnablementStatusEnabled)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/ScoringConfiguration/update/"),
				ConfigVariables: config.Variables{
					"fair":                                 config.IntegerVariable(50),
					"good":                                 config.IntegerVariable(90),
					"failure_mode_finding_severity_weight": config.IntegerVariable(100),
					"test_run_success_rate_status":         config.StringVariable(string(awstypes.EnablementStatusDisabled)),
					"test_run_success_rate_weight":         config.IntegerVariable(0),
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckScoringConfigurationExists(ctx, t, resourceName, &scoringConfiguration),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("score_thresholds"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"fair": knownvalue.Int32Exact(50),
						"good": knownvalue.Int32Exact(90),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signals").AtSliceIndex(0).AtMapKey("failure_mode_assessment").AtSliceIndex(0).AtMapKey("failure_mode_finding_severity"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrStatus: tfknownvalue.StringExact(awstypes.EnablementStatusEnabled),
						names.AttrWeight: knownvalue.Int32Exact(100),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signals").AtSliceIndex(0).AtMapKey("resilience_testing").AtSliceIndex(0).AtMapKey("test_run_success_rate"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrStatus: tfknownvalue.StringExact(awstypes.EnablementStatusDisabled),
						names.AttrWeight: knownvalue.Int32Exact(0),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.EnablementStatusEnabled)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/ScoringConfiguration/disabled/"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckScoringConfigurationExists(ctx, t, resourceName, &scoringConfiguration),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrScope), tfknownvalue.StringExact(awstypes.ScoringConfigurationScopeAccount)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("score_thresholds"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("signals"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.EnablementStatusDisabled)),
				},
			},
		},
	})
}

// testAccScoringConfiguration_alreadyExists creates a second resource after the first enabled scoring, so its
// Create must fail instead of overwriting.
func testAccScoringConfiguration_alreadyExists(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ResilienceHubV2),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckScoringConfigurationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ScoringConfiguration/already_exists/"),
				ExpectError:     regexache.MustCompile(`scoring configuration already exists \(status ENABLED, source SELF\);\s+import it`),
			},
		},
	})
}

// testAccScoringConfiguration_orgStandard requires an AWS Organizations management account or a Resilience Hub
// delegated administrator account. The service rejects PutScoringConfiguration with scope ORG_STANDARD from any
// other account, so the test is gated with PreCheckOrganizationManagementAccount and skips when that condition is
// not met. Destroying the resource disables the configuration, which lifts the standard for the organization.
func testAccScoringConfiguration_orgStandard(t *testing.T) {
	ctx := acctest.Context(t)
	var scoringConfiguration awstypes.ScoringConfiguration
	resourceName := "aws_resiliencehubv2_scoring_configuration.test"

	acctest.Test(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckOrganizationManagementAccount(ctx, t)
			testAccPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ResilienceHubV2),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckScoringConfigurationDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/ScoringConfiguration/org_standard/"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckScoringConfigurationExists(ctx, t, resourceName, &scoringConfiguration),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrScope), tfknownvalue.StringExact(awstypes.ScoringConfigurationScopeOrgStandard)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrSource), tfknownvalue.StringExact(awstypes.ScoringConfigurationSourceSelf)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.EnablementStatusEnabled)),
				},
			},
		},
	})
}

// testAccCheckScoringConfigurationDestroy checks that destroy left scoring disabled for the account: the
// configuration always exists, so there is nothing to find missing.
func testAccCheckScoringConfigurationDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ResilienceHubV2Client(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_resiliencehubv2_scoring_configuration" {
				continue
			}

			output, err := tfresiliencehubv2.FindScoringConfiguration(ctx, conn)

			if err != nil {
				return err
			}

			if output.Status == awstypes.EnablementStatusDisabled && output.Scope == awstypes.ScoringConfigurationScopeAccount {
				continue
			}

			return fmt.Errorf("Resilience Hub V2 Scoring Configuration in %s is still %s with scope %s", rs.Primary.Attributes[names.AttrRegion], output.Status, output.Scope)
		}

		return nil
	}
}

func testAccCheckScoringConfigurationExists(ctx context.Context, t *testing.T, n string, v *awstypes.ScoringConfiguration) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if _, ok := s.RootModule().Resources[n]; !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ResilienceHubV2Client(ctx)

		output, err := tfresiliencehubv2.FindScoringConfiguration(ctx, conn)
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}
