// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfagentregistry "github.com/hashicorp/terraform-provider-aws/internal/service/agentregistry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

var (
	checkRegistryARN                knownvalue.Check = tfknownvalue.RegionalARNRegexp("agent-registry", regexache.MustCompile(`registry/[a-zA-Z0-9]{12,16}`))
	checkRegistryARNAlternateRegion knownvalue.Check = tfknownvalue.RegionalARNAlternateRegionRegexp("agent-registry", regexache.MustCompile(`registry/[a-zA-Z0-9]{12,16}`))
)

func init() {
	acctest.RegisterServiceErrorCheckFunc(names.AgentRegistryServiceID, testAccErrorCheckSkip)
}

func testAccErrorCheckSkip(t *testing.T) resource.ErrorCheckFunc {
	return acctest.ErrorCheckSequence(
		acctest.ErrorCheckSkipMessagesMatches(t,
			regexache.MustCompile(`ValidationException: privateEndpoint or privateEndpointOverrides are not yet\s+supported`),
		),
	)
}

func TestAccAgentRegistryRegistry_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("approval_configuration"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_configuration"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListSizeExact(0),
						"authorizer_type":          tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeAwsIam),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEncryptionConfiguration), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_visibility_configuration"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_arn"), checkRegistryARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

func TestAccAgentRegistryRegistry_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfagentregistry.ResourceRegistry, resourceName),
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

func TestAccAgentRegistryRegistry_name(t *testing.T) {
	ctx := acctest.Context(t)
	rName1 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	rName2 := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName1),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("approval_configuration"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListSizeExact(0),
						"authorizer_type":          tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeAwsIam),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEncryptionConfiguration), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_arn"), checkRegistryARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName1),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName2),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("approval_configuration"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListSizeExact(0),
						"authorizer_type":          tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeAwsIam),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEncryptionConfiguration), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName2)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_arn"), checkRegistryARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
				},
			},
		},
	})
}

func TestAccAgentRegistryRegistry_description(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/description/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("description1"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description1")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/description/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("description2"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description2")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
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
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/description/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("description1"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description1")),
				},
			},
		},
	})
}

func TestAccAgentRegistryRegistry_approvalConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/approval_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("approval_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"auto_approval_rules": knownvalue.SetExact([]knownvalue.Check{
							tfknownvalue.StringExact(awstypes.AutoApprovalRuleApproveAll),
						}),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/approval_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("approval_configuration"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/approval_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("approval_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"auto_approval_rules": knownvalue.SetExact([]knownvalue.Check{
							tfknownvalue.StringExact(awstypes.AutoApprovalRuleApproveAll),
						}),
					})})),
				},
			},
		},
	})
}

func TestAccAgentRegistryRegistry_customJWTAuthorizerBasic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"custom_jwt_authorizer": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"allowed_audience": knownvalue.Null(),
								"allowed_clients": knownvalue.ListExact([]knownvalue.Check{
									knownvalue.StringExact("client1"),
								}),
								"allowed_scopes":            knownvalue.Null(),
								"custom_claim":              knownvalue.SetSizeExact(0),
								"discovery_url":             knownvalue.StringExact("https://accounts.google.com/.well-known/openid-configuration"),
								"private_endpoint":          knownvalue.ListSizeExact(0),
								"private_endpoint_override": knownvalue.ListSizeExact(0),
							})}),
						})}),
						"authorizer_type": tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeCustomJwt),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

func TestAccAgentRegistryRegistry_customJWTAuthorizerFull(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.full/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"custom_jwt_authorizer": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"allowed_audience": knownvalue.ListExact([]knownvalue.Check{
									knownvalue.StringExact("audience-Z"),
									knownvalue.StringExact("audience-A"),
								}),
								"allowed_clients": knownvalue.ListExact([]knownvalue.Check{
									knownvalue.StringExact("client-Z"),
									knownvalue.StringExact("client-A"),
								}),
								"allowed_scopes": knownvalue.ListExact([]knownvalue.Check{
									knownvalue.StringExact("scope-99"),
									knownvalue.StringExact("scope-01"),
								}),
								"custom_claim": knownvalue.SetExact([]knownvalue.Check{
									knownvalue.MapExact(map[string]knownvalue.Check{
										"authorizing_claim_match_value": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
											"claim_match_operator": tfknownvalue.StringExact(awstypes.ClaimMatchOperatorTypeEquals),
											"claim_match_value": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
												"match_value_string":      knownvalue.StringExact("value01"),
												"match_value_string_list": knownvalue.Null(),
											})}),
										})}),
										"inbound_token_claim_name":       knownvalue.StringExact("claim_99"),
										"inbound_token_claim_value_type": tfknownvalue.StringExact(awstypes.InboundTokenClaimValueTypeString),
									}),
									knownvalue.MapExact(map[string]knownvalue.Check{
										"authorizing_claim_match_value": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
											"claim_match_operator": tfknownvalue.StringExact(awstypes.ClaimMatchOperatorTypeContainsAny),
											"claim_match_value": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
												"match_value_string": knownvalue.Null(),
												"match_value_string_list": knownvalue.SetExact([]knownvalue.Check{
													knownvalue.StringExact("value99"),
													knownvalue.StringExact("value01"),
													knownvalue.StringExact("12345"),
												}),
											})}),
										})}),
										"inbound_token_claim_name":       knownvalue.StringExact("claim_01"),
										"inbound_token_claim_value_type": tfknownvalue.StringExact(awstypes.InboundTokenClaimValueTypeStringArray),
									}),
								}),
								"discovery_url":             knownvalue.StringExact("https://accounts.google.com/.well-known/openid-configuration"),
								"private_endpoint":          knownvalue.ListSizeExact(0),
								"private_endpoint_override": knownvalue.ListSizeExact(0),
							})}),
						})}),
						"authorizer_type": tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeCustomJwt),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.full/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

func TestAccAgentRegistryRegistry_customJWTAuthorizerPrivateEndpointOverride(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.private_endpoint_override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"custom_jwt_authorizer": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"allowed_audience": knownvalue.Null(),
								"allowed_clients": knownvalue.ListExact([]knownvalue.Check{
									knownvalue.StringExact("client1"),
								}),
								"allowed_scopes":            knownvalue.Null(),
								"custom_claim":              knownvalue.SetSizeExact(0),
								"discovery_url":             knownvalue.StringExact("https://accounts.google.com/.well-known/openid-configuration"),
								"private_endpoint":          knownvalue.ListSizeExact(1),
								"private_endpoint_override": knownvalue.ListSizeExact(1),
							})}),
						})}),
						"authorizer_type": tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeCustomJwt),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.private_endpoint_override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/50022.
func TestAccAgentRegistryRegistry_customJWTAuthorizerAllowedScopes(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.allowed_scopes/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"custom_jwt_authorizer": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"allowed_audience": knownvalue.Null(),
								"allowed_clients":  knownvalue.Null(),
								"allowed_scopes": knownvalue.ListExact([]knownvalue.Check{
									knownvalue.StringExact("test/invoke"),
								}),
								"custom_claim":              knownvalue.SetSizeExact(0),
								"discovery_url":             knownvalue.StringExact("https://accounts.google.com/.well-known/openid-configuration"),
								"private_endpoint":          knownvalue.ListSizeExact(0),
								"private_endpoint_override": knownvalue.ListSizeExact(0),
							})}),
						})}),
						"authorizer_type": tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeCustomJwt),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.allowed_scopes/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

// https://github.com/hashicorp/terraform-provider-aws/issues/50277.
func TestAccAgentRegistryRegistry_customJWTAuthorizerCustomClaim(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.custom_claim/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("discovery_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"authorizer_configuration": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"custom_jwt_authorizer": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"allowed_audience": knownvalue.Null(),
								"allowed_clients":  knownvalue.Null(),
								"allowed_scopes":   knownvalue.Null(),
								"custom_claim": knownvalue.SetExact([]knownvalue.Check{
									knownvalue.MapExact(map[string]knownvalue.Check{
										"authorizing_claim_match_value": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
											"claim_match_operator": tfknownvalue.StringExact(awstypes.ClaimMatchOperatorTypeEquals),
											"claim_match_value": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
												"match_value_string":      knownvalue.StringExact("value01"),
												"match_value_string_list": knownvalue.Null(),
											})}),
										})}),
										"inbound_token_claim_name":       knownvalue.StringExact("claim_99"),
										"inbound_token_claim_value_type": tfknownvalue.StringExact(awstypes.InboundTokenClaimValueTypeString),
									}),
								}),
								"discovery_url":             knownvalue.StringExact("https://accounts.google.com/.well-known/openid-configuration"),
								"private_endpoint":          knownvalue.ListSizeExact(0),
								"private_endpoint_override": knownvalue.ListSizeExact(0),
							})}),
						})}),
						"authorizer_type": tfknownvalue.StringExact(awstypes.RegistryAuthorizerTypeCustomJwt),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_jwt_authorizer.custom_claim/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

func TestAccAgentRegistryRegistry_autoDetectionConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckOrganizationManagementAccount(ctx, t)
			// https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/registry-organizations.html.
			acctest.PreCheckIAMServiceLinkedRole(ctx, t, "/aws-service-role/agent-registry.amazonaws.com")
			acctest.PreCheckOrganizationsEnabledServicePrincipal(ctx, t, "agent-registry.amazonaws.com")
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/auto_detection_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"enabled":       config.BoolVariable(true),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrEnabled: knownvalue.Bool(true),
						names.AttrScope:   tfknownvalue.StringExact(awstypes.AutoDetectionScopeOrganization),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/auto_detection_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"enabled":       config.BoolVariable(true),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/auto_detection_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"enabled":       config.BoolVariable(false),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrEnabled: knownvalue.Bool(false),
						names.AttrScope:   tfknownvalue.StringExact(awstypes.AutoDetectionScopeOrganization),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/auto_detection_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"enabled":       config.BoolVariable(true),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrEnabled: knownvalue.Bool(true),
						names.AttrScope:   tfknownvalue.StringExact(awstypes.AutoDetectionScopeOrganization),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/auto_detection_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"enabled":       config.BoolVariable(false),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("auto_detection_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrEnabled: knownvalue.Bool(false),
						names.AttrScope:   tfknownvalue.StringExact(awstypes.AutoDetectionScopeOrganization),
					})})),
				},
			},
		},
	})
}

func TestAccAgentRegistryRegistry_encryptionConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/encryption_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrEncryptionConfiguration), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						names.AttrKMSKeyARN: knownvalue.NotNull(),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/encryption_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

func TestAccAgentRegistryRegistry_customMetadataSchemaConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration.empty/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ExpectError: regexache.MustCompile(`Invalid Attribute Combination`),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration.duplicate_override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ExpectError: regexache.MustCompile(`Duplicate Record Type`),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_configuration"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				// Adding the configuration to an existing registry is an in-place update.
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"default_fields": config.ListVariable(config.StringVariable("team")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"default_schema":              knownvalue.StringExact(`{"properties":{"team":{"type":"string"}},"type":"object"}`),
						"record_type_schema_override": knownvalue.SetSizeExact(0),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"default_fields": config.ListVariable(config.StringVariable("team")),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
			{
				// Adding fields and a record type override is an in-place update.
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration.override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"default_fields": config.ListVariable(config.StringVariable("team"), config.StringVariable("owner")),
					"mcp_fields":     config.ListVariable(config.StringVariable("transport")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"default_schema": knownvalue.StringExact(`{"properties":{"owner":{"type":"string"},"team":{"type":"string"}},"type":"object"}`),
						"record_type_schema_override": knownvalue.SetExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"record_type":    tfknownvalue.StringExact(awstypes.RecordTypeMcp),
							names.AttrSchema: knownvalue.StringExact(`{"properties":{"transport":{"type":"string"}},"type":"object"}`),
						})}),
					})})),
				},
			},
			{
				// Removing a field can't be done in place, so the update fails.
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration.override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"default_fields": config.ListVariable(config.StringVariable("team")),
					"mcp_fields":     config.ListVariable(config.StringVariable("transport")),
				},
				ExpectError: regexache.MustCompile(`ValidationException`),
			},
			{
				// Adding the override's field to the default schema is an in-place update.
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration.override/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"default_fields": config.ListVariable(config.StringVariable("team"), config.StringVariable("owner"), config.StringVariable("transport")),
					"mcp_fields":     config.ListVariable(config.StringVariable("transport")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				// The default schema now covers the override, so removing the override is an in-place update.
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"default_fields": config.ListVariable(config.StringVariable("team"), config.StringVariable("owner"), config.StringVariable("transport")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"default_schema":              knownvalue.StringExact(`{"properties":{"owner":{"type":"string"},"team":{"type":"string"},"transport":{"type":"string"}},"type":"object"}`),
						"record_type_schema_override": knownvalue.SetSizeExact(0),
					})})),
				},
			},
			{
				// The API can't remove the configuration, so removing it replaces the registry.
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_configuration"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func TestAccAgentRegistryRegistry_customMetadataSchemaConfigurationOverrideOnly(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration.override_only/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"default_schema": knownvalue.Null(),
						"record_type_schema_override": knownvalue.SetExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"record_type":    tfknownvalue.StringExact(awstypes.RecordTypeMcp),
							names.AttrSchema: knownvalue.StringExact(`{"properties":{"transport":{"type":"string"}},"type":"object"}`),
						})}),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/custom_metadata_schema_configuration.override_only/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
		},
	})
}

func TestAccAgentRegistryRegistry_recordVisibilityConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"
	expectedDocument := func(recordType string) string {
		return fmt.Sprintf(`{"statements":[{"effect":"Allow","principal":"*","resource":{"recordType":{"StringEquals":%q}},"sid":"visible"}],"version":"1"}`, recordType)
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_visibility_configuration"), knownvalue.Null()),
				},
			},
			{
				// Adding the configuration to an existing registry is an in-place update.
				ConfigDirectory: config.StaticDirectory("testdata/Registry/record_visibility_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"record_type":   config.StringVariable("MCP"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_visibility_configuration"), knownvalue.StringExact(expectedDocument("MCP"))),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/record_visibility_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"record_type":   config.StringVariable("MCP"),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "registry_id"),
				ImportStateVerifyIdentifierAttribute: "registry_id",
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/record_visibility_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"record_type":   config.StringVariable("AGENT"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_visibility_configuration"), knownvalue.StringExact(expectedDocument("AGENT"))),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_visibility_configuration"), knownvalue.Null()),
				},
			},
		},
	})
}

// TestAccAgentRegistryRegistry_recordVisibilityConfigurationImport checks that importing a registry whose
// configured record visibility document differs from the stored one only in formatting and key order
// doesn't update the registry. The service compacts the document, so the import reads text that differs
// from the configuration, and Terraform plans an in-place update.
func TestAccAgentRegistryRegistry_recordVisibilityConfigurationImport(t *testing.T) {
	ctx := acctest.Context(t)
	var before, after agentregistrycontrol.GetRegistryOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry.test"
	importedResourceName := "aws_agentregistry_registry.imported"
	importVariables := config.Variables{
		acctest.CtRName: config.StringVariable(rName),
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_7_0),
		},
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/Registry/record_visibility_configuration/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"record_type":   config.StringVariable("MCP"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryOutput(ctx, t, resourceName, &before),
				),
			},
			{
				// Forget the registry and import it to another address with the document reformatted.
				PreConfig: func() {
					importVariables["import_id"] = config.StringVariable(aws.ToString(before.RegistryId))
				},
				ConfigDirectory: config.StaticDirectory("testdata/Registry/record_visibility_configuration.import/"),
				ConfigVariables: importVariables,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryOutput(ctx, t, importedResourceName, &after),
					func(s *terraform.State) error {
						if got, want := aws.ToString(after.RegistryId), aws.ToString(before.RegistryId); got != want {
							return fmt.Errorf("imported registry %s, want %s", got, want)
						}
						if got, want := after.UpdatedAt, before.UpdatedAt; !aws.ToTime(got).Equal(aws.ToTime(want)) {
							return fmt.Errorf("registry updated at %s, want no update since %s", aws.ToTime(got), aws.ToTime(want))
						}
						if recordVisibilityConfigurationRevision(&before) == "" {
							return errors.New("no record visibility configuration in force before the import")
						}
						if got, want := recordVisibilityConfigurationRevision(&after), recordVisibilityConfigurationRevision(&before); got != want {
							return fmt.Errorf("record visibility configuration revision %q, want %q", got, want)
						}
						return nil
					},
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(importedResourceName, plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func recordVisibilityConfigurationRevision(registry *agentregistrycontrol.GetRegistryOutput) string {
	if registry.RecordVisibilityConfigurationState == nil || registry.RecordVisibilityConfigurationState.Current == nil {
		return ""
	}

	return aws.ToString(registry.RecordVisibilityConfigurationState.Current.Revision)
}

func testAccCheckRegistryOutput(ctx context.Context, t *testing.T, n string, v *agentregistrycontrol.GetRegistryOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).AgentRegistryClient(ctx)

		output, err := tfagentregistry.FindRegistryByID(ctx, conn, rs.Primary.Attributes["registry_id"])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckRegistryExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).AgentRegistryClient(ctx)

		_, err := tfagentregistry.FindRegistryByID(ctx, conn, rs.Primary.Attributes["registry_id"])

		return err
	}
}

func testAccCheckRegistryDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).AgentRegistryClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_agentregistry_registry" {
				continue
			}

			_, err := tfagentregistry.FindRegistryByID(ctx, conn, rs.Primary.Attributes["registry_id"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Agent Registry Registry %s still exists", rs.Primary.Attributes["registry_id"])
		}

		return nil
	}
}
