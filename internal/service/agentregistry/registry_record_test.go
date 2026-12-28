// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfagentregistry "github.com/hashicorp/terraform-provider-aws/internal/service/agentregistry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

var (
	checkRegistryRecordARN                knownvalue.Check = tfknownvalue.RegionalARNRegexp("agent-registry", regexache.MustCompile(`registry/[a-zA-Z0-9]+/record/[a-zA-Z0-9]+`))
	checkRegistryRecordARNAlternateRegion knownvalue.Check = tfknownvalue.RegionalARNAlternateRegionRegexp("agent-registry", regexache.MustCompile(`registry/[a-zA-Z0-9]+/record/[a-zA-Z0-9]+`))
)

func TestAccAgentRegistryRegistryRecord_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("artifact"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrCreatedAt), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("created_by"), tfknownvalue.AccountID()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("created_by_auto_detection"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("custom_metadata_schema_compliance_status"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"custom": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"data": knownvalue.StringExact(`{"key":"value"}`),
						})}),
						"mcp_server": knownvalue.ListSizeExact(0),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDisplayName), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("provenance"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("quarantine_reason"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("quarantine_status"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("quarantined_at"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("quarantined_by"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_arn"), checkRegistryRecordARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeCustom)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_version"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_arn"), checkRegistryARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatusReason), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("synchronization_trigger"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("synchronized_source"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("updated_at"), knownvalue.NotNull()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("registry_id"), "aws_agentregistry_registry.test", tfjsonpath.New("registry_id"), compare.ValuesSame()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfagentregistry.ResourceRegistryRecord, resourceName),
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

func TestAccAgentRegistryRegistryRecord_update(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/update/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"record_name":    config.StringVariable(rName),
					"description":    config.StringVariable("first"),
					"display_name":   config.StringVariable("First"),
					"record_version": config.StringVariable("1.0"),
					"data":           config.StringVariable("one"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("first")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDisplayName), knownvalue.StringExact("First")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_version"), knownvalue.StringExact("1.0")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/update/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"record_name":    config.StringVariable(rName + "-updated"),
					"description":    config.StringVariable("second"),
					"display_name":   config.StringVariable("Second"),
					"record_version": config.StringVariable("2.0"),
					"data":           config.StringVariable("two"),
					"record_type":    config.StringVariable(string(awstypes.RecordTypeAgent)),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("second")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("custom").AtSliceIndex(0).AtMapKey("data"), knownvalue.StringExact(`{"key":"two"}`)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDisplayName), knownvalue.StringExact("Second")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName+"-updated")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeAgent)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_version"), knownvalue.StringExact("2.0")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			// Removing display_name clears it.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/update/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"record_name":    config.StringVariable(rName + "-updated"),
					"description":    config.StringVariable("second"),
					"record_version": config.StringVariable("2.0"),
					"data":           config.StringVariable("two"),
					"record_type":    config.StringVariable(string(awstypes.RecordTypeAgent)),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDisplayName), knownvalue.Null()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/update/"),
				ConfigVariables: config.Variables{
					acctest.CtRName:  config.StringVariable(rName),
					"record_name":    config.StringVariable(rName + "-updated"),
					"description":    config.StringVariable("second"),
					"record_version": config.StringVariable("2.0"),
					"data":           config.StringVariable("two"),
					"record_type":    config.StringVariable(string(awstypes.RecordTypeAgent)),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

// mcp_server.source isn't tested: the registry reads the source as a live MCP endpoint, which a test can't provide without hosting one.
func TestAccAgentRegistryRegistryRecord_mcpServer(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/mcp_server/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("mcp_server"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"additional_data": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"tools": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
								"data":                knownvalue.StringRegexp(regexache.MustCompile(`"name":"echo"`)),
								"data_schema_version": knownvalue.NotNull(),
							})}),
						})}),
						"data":                knownvalue.StringRegexp(regexache.MustCompile(`"version":"1.0.0"`)),
						"data_schema_version": knownvalue.NotNull(),
						names.AttrSource:      knownvalue.ListSizeExact(0),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeMcp)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/mcp_server/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_a2aAgentCard(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/a2a_agent_card/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("first"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("a2a_agent_card"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"data":                knownvalue.StringRegexp(regexache.MustCompile(`"description":"first"`)),
						"data_schema_version": knownvalue.StringExact("0.3"),
						names.AttrSource:      knownvalue.ListSizeExact(0),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeAgent)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/a2a_agent_card/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("second"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("a2a_agent_card").AtSliceIndex(0).AtMapKey("data"), knownvalue.StringRegexp(regexache.MustCompile(`"description":"second"`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("a2a_agent_card").AtSliceIndex(0).AtMapKey("data_schema_version"), knownvalue.StringExact("0.3")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/a2a_agent_card/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("second"),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_signatureAgentCard(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/signature_agent_card/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"category":      config.StringVariable(string(awstypes.BotCategoryAiAssistant)),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("signature_agent_card"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"additional_data": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"category": tfknownvalue.StringExact(awstypes.BotCategoryAiAssistant),
						})}),
						"data":                knownvalue.StringExact(`{"client_name":"` + rName + `","jwks_uri":"https://example.com/.well-known/jwks.json"}`),
						"data_schema_version": knownvalue.NotNull(),
						names.AttrSource:      knownvalue.ListSizeExact(0),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeWebBot)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/signature_agent_card/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"category":      config.StringVariable(string(awstypes.BotCategoryAiSearch)),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("signature_agent_card").AtSliceIndex(0).AtMapKey("additional_data").AtSliceIndex(0).AtMapKey("category"), tfknownvalue.StringExact(awstypes.BotCategoryAiSearch)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/signature_agent_card/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"category":      config.StringVariable(string(awstypes.BotCategoryAiSearch)),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

// An http or agui descriptor holds only a source URL. The tests use example.com, a domain reserved for documentation.
func TestAccAgentRegistryRegistryRecord_http(t *testing.T) {
	testAccRegistryRecordSourceOnlyDescriptor(t, "http")
}

func TestAccAgentRegistryRegistryRecord_agui(t *testing.T) {
	testAccRegistryRecordSourceOnlyDescriptor(t, "agui")
}

func testAccRegistryRecordSourceOnlyDescriptor(t *testing.T, descriptor string) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	configDirectory := config.StaticDirectory("testdata/RegistryRecord/" + descriptor + "/")
	checkURL := func(url string) statecheck.StateCheck {
		return statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey(descriptor), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
			names.AttrSource: knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
				"from_url": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
					"credential_provider_configuration": knownvalue.ListSizeExact(0),
					names.AttrURL:                       knownvalue.StringExact(url),
				})}),
			})}),
		})}))
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: configDirectory,
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"source_url":    config.StringVariable("https://example.com/first"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					checkURL("https://example.com/first"),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeAgent)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: configDirectory,
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"source_url":    config.StringVariable("https://example.com/second"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					checkURL("https://example.com/second"),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: configDirectory,
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"source_url":    config.StringVariable("https://example.com/second"),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

// The registry rejects custom_metadata unless the registry has a custom metadata schema,
// which aws_agentregistry_registry doesn't manage yet, so only the rejection is tested.
func TestAccAgentRegistryRegistryRecord_customMetadataWithoutSchema(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/custom_metadata/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ExpectError: regexache.MustCompile(`(?i)custom\s+metadata\s+schema`),
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_registryID(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	sameRecord := statecheck.CompareValue(compare.ValuesSame())
	updatedAt := statecheck.CompareValue(compare.ValuesSame())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/registry_id/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"registry":      config.StringVariable("id"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					sameRecord.AddStateValue(resourceName, tfjsonpath.New("record_arn")),
					updatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			// The ARN of the same registry updates only the state.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/registry_id/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"registry":      config.StringVariable("arn"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					sameRecord.AddStateValue(resourceName, tfjsonpath.New("record_arn")),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("registry_id"), "aws_agentregistry_registry.test", tfjsonpath.New("registry_arn"), compare.ValuesSame()),
					updatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/registry_id/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"registry":      config.StringVariable("other"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("registry_arn"), "aws_agentregistry_registry.other", tfjsonpath.New("registry_arn"), compare.ValuesSame()),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/registry_id/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"registry":      config.StringVariable("other"),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_skillMD(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	// A new path for each check: paths share their underlying slice.
	skillPath := func() tfjsonpath.Path {
		return tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("agent_skills_definition").AtSliceIndex(0)
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_md/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("First version."),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, skillPath().AtMapKey("data"), knownvalue.StringExact(`{"websiteUrl":"https://example.com/docs"}`)),
					statecheck.ExpectKnownValue(resourceName, skillPath().AtMapKey("data_schema_version"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, skillPath().AtMapKey("additional_data").AtSliceIndex(0).AtMapKey("skill_md").AtSliceIndex(0).AtMapKey("data"), knownvalue.StringRegexp(regexache.MustCompile(`description: First version\.`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeSkill)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_md/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("Second version."),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, skillPath().AtMapKey("additional_data").AtSliceIndex(0).AtMapKey("skill_md").AtSliceIndex(0).AtMapKey("data"), knownvalue.StringRegexp(regexache.MustCompile(`description: Second version\.`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_md/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("Second version."),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

// The registry synchronizes a skill from one source, so a switch between skill_md.source and skill_package.source
// removes the other source in the same request.
func TestAccAgentRegistryRegistryRecord_skillSourceSwitch(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	packagePath := testAccSkillPackagePath(t, "skill-v1.zip")
	variables := func(skillSource string) config.Variables {
		return config.Variables{
			acctest.CtRName: config.StringVariable(rName),
			"package":       config.StringVariable(packagePath),
			"skill_source":  config.StringVariable(skillSource),
		}
	}
	// A new path for each block: paths share their underlying slice.
	additionalData := func(block string) tfjsonpath.Path {
		return tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("agent_skills_definition").AtSliceIndex(0).AtMapKey("additional_data").AtSliceIndex(0).AtMapKey(block)
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_switch/"),
				ConfigVariables: variables("skill_md"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("Acceptance test skill, synchronized SKILL.md.")),
					statecheck.ExpectKnownValue(resourceName, additionalData("skill_md"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, additionalData("skill_package"), knownvalue.ListSizeExact(0)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_switch/"),
				ConfigVariables: variables("skill_package"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("Acceptance test skill, version 1.")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					statecheck.ExpectKnownValue(resourceName, additionalData("skill_md"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, additionalData("skill_package"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				ConfigDirectory:                      config.StaticDirectory("testdata/RegistryRecord/skill_source_switch/"),
				ConfigVariables:                      variables("skill_package"),
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_switch/"),
				ConfigVariables: variables("skill_md"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("Acceptance test skill, synchronized SKILL.md.")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					statecheck.ExpectKnownValue(resourceName, additionalData("skill_md"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, additionalData("skill_package"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

// A switch of an a2a_agent_card from data to a source synchronizes the record from the source. The test source
// doesn't exist, so the update fails: an endpoint that serves an agent card would need to be hosted.
func TestAccAgentRegistryRegistryRecord_a2aAgentCardDataToSource(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/a2a_agent_card/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"description":   config.StringVariable("first"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/a2a_agent_card_source/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ExpectError: regexache.MustCompile(`UPDATE_FAILED`),
			},
		},
	})
}

// A failed update leaves the record UPDATE_FAILED. Changing only synchronization_trigger
// retries it once the source is fixed.
func TestAccAgentRegistryRegistryRecord_skillUpdateFailure(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	packagePath := testAccSkillPackagePath(t, "skill-v1.zip")
	variables := func(objectKey, key, trigger string) config.Variables {
		v := config.Variables{
			acctest.CtRName: config.StringVariable(rName),
			"package":       config.StringVariable(packagePath),
			"object_key":    config.StringVariable(objectKey),
			"key":           config.StringVariable(key),
		}
		if trigger != "" {
			v["trigger"] = config.StringVariable(trigger)
		}
		return v
	}

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: variables("skills/skill.zip", "skills/skill.zip", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			// The package doesn't exist.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: variables("skills/skill.zip", "skills/missing.zip", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ExpectError: regexache.MustCompile(`UPDATE_FAILED`),
			},
			// The refreshed record keeps the failed update.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: variables("skills/skill.zip", "skills/missing.zip", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusUpdateFailed)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatusReason), knownvalue.NotNull()),
				},
			},
			// The package is uploaded at the key that the record points to, so only synchronization_trigger changes.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: variables("skills/missing.zip", "skills/missing.zip", "1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("synchronization_trigger"), knownvalue.StringExact("1")),
						plancheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("agent_skills_definition").AtSliceIndex(0).AtMapKey("additional_data").AtSliceIndex(0).AtMapKey("skill_package").AtSliceIndex(0).AtMapKey(names.AttrSource).AtSliceIndex(0).AtMapKey("from_url").AtSliceIndex(0).AtMapKey(names.AttrURL), knownvalue.StringRegexp(regexache.MustCompile(`/skills/missing\.zip$`))),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatusReason), knownvalue.Null()),
				},
			},
			{
				ConfigDirectory:                      config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables:                      variables("skills/missing.zip", "skills/missing.zip", "1"),
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
				ImportStateVerifyIgnore:              []string{"synchronization_trigger"},
			},
		},
	})
}

// A create that fails taints the record, and the next apply replaces it.
func TestAccAgentRegistryRegistryRecord_skillSourceFailure(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	packagePath := testAccSkillPackagePath(t, "skill-v1.zip")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			// The package doesn't exist.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(packagePath),
					"key":           config.StringVariable("skills/missing.zip"),
				},
				ExpectError: regexache.MustCompile(`CREATE_FAILED`),
			},
			// The synchronized SKILL.md sets another description than the configured one.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(packagePath),
					"key":           config.StringVariable("skills/skill.zip"),
					"description":   config.StringVariable("Not the description in SKILL.md."),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ExpectError: regexache.MustCompile(`Value\s+Set\s+by\s+the\s+Record's\s+Source`),
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(packagePath),
					"key":           config.StringVariable("skills/skill.zip"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("Acceptance test skill, version 1.")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_source_failure/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(packagePath),
					"key":           config.StringVariable("skills/skill.zip"),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_skillArtifact(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	sourceHash := statecheck.CompareValue(compare.ValuesDiffer())
	updatedAt := statecheck.CompareValue(compare.ValuesSame())
	renamed := testAccCopySkillPackage(t, "skill-v2.zip", "renamed-skill.zip")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v1.zip")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					sourceHash.AddStateValue(resourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("source_hash")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeSkill)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					sourceHash.AddStateValue(resourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("source_hash")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					updatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			// The same content under another name: no upload, so the record is unchanged.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(renamed),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("filename"), knownvalue.StringExact(renamed)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					updatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			// The local file of the uploaded package isn't read back.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(renamed),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
				ImportStateVerifyIgnore:              []string{"artifact"},
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_skillS3Sync(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	etag := statecheck.CompareValue(compare.ValuesDiffer())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v1.zip")),
					"trigger":       config.StringVariable("1"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("Acceptance test skill, version 1.")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("synchronized_source"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"github": knownvalue.Null(),
						"s3": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"etag":            knownvalue.NotNull(),
							"synchronized_at": knownvalue.NotNull(),
							names.AttrURL:     knownvalue.StringExact("s3://" + rName + "/skills/skill.zip"),
							"version_id":      knownvalue.Null(),
						})}),
					})})),
					etag.AddStateValue(resourceName, tfjsonpath.New("synchronized_source").AtSliceIndex(0).AtMapKey("s3").AtSliceIndex(0).AtMapKey("etag")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
					"trigger":       config.StringVariable("2"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("Acceptance test skill, version 2.")),
					etag.AddStateValue(resourceName, tfjsonpath.New("synchronized_source").AtSliceIndex(0).AtMapKey("s3").AtSliceIndex(0).AtMapKey("etag")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
					"trigger":       config.StringVariable("2"),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
				ImportStateVerifyIgnore:              []string{"synchronization_trigger"},
			},
			// An import of the synchronized record plans no change: nothing the registry filled is removed.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
					"trigger":       config.StringVariable("2"),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
			},
			// An upload of the package the record synced from S3 is sent, and drops the S3 source.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_to_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordServesUpload(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_to_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			// Back to the S3 source: one update removes the upload and sets the source.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("artifact"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("synchronized_source").AtSliceIndex(0).AtMapKey("s3"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecord_skillMDSourceToArtifact(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_agentregistry_registry_record.test"
	status := statecheck.CompareValue(compare.ValuesSame())
	updatedAt := statecheck.CompareValue(compare.ValuesSame())
	renamed := testAccCopySkillPackage(t, "skill-v2.zip", "renamed-skill.zip")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_md_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordExists(ctx, t, resourceName),
					testAccCheckRegistryRecordHasSkillMD(ctx, t, resourceName),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("agent_skills_definition").AtSliceIndex(0).AtMapKey("additional_data").AtSliceIndex(0).AtMapKey("source_configuration"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"s3": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"bucket_owner_account_id": tfknownvalue.AccountID(),
						})}),
					})})),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_md_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
			},
			// The upload removes the SKILL.md source, which the configuration no longer has.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_to_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordServesUpload(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					status.AddStateValue(resourceName, tfjsonpath.New(names.AttrStatus)),
					updatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_s3_to_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v2.zip")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			// The same content under another name: no upload, so the record is unchanged.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(renamed),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckRegistryRecordServesUpload(ctx, t, resourceName),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("filename"), knownvalue.StringExact(renamed)),
					status.AddStateValue(resourceName, tfjsonpath.New(names.AttrStatus)),
					updatedAt.AddStateValue(resourceName, tfjsonpath.New("updated_at")),
				},
			},
			// The local file of the uploaded package isn't read back.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/skill_artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(renamed),
				},
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "record_arn"),
				ImportStateVerifyIdentifierAttribute: "record_arn",
				ImportStateVerifyIgnore:              []string{"artifact"},
			},
		},
	})
}

// The registry drops empty optional blocks and rejects some combinations, so the configurations fail at plan time.
// The registry is never called, so registry_id needn't exist.
func TestAccAgentRegistryRegistryRecord_invalidConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccRegistryRecordConfig_mcpServerEmptyAdditionalData(rName),
				ExpectError: regexache.MustCompile(`additional_data\[0\]\.tools\s+must\s+have\s+a\s+configuration\s+value`),
			},
			{
				Config:      testAccRegistryRecordConfig_signatureAgentCardEmptyAdditionalData(rName),
				ExpectError: regexache.MustCompile(`The\s+argument\s+"category"\s+is\s+required`),
			},
			{
				Config:      testAccRegistryRecordConfig_skillEmptyS3SourceConfiguration(rName),
				ExpectError: regexache.MustCompile(`The\s+argument\s+"bucket_owner_account_id"\s+is\s+required`),
			},
			{
				Config:      testAccRegistryRecordConfig_skillMDDataAndPackageSource(rName),
				ExpectError: regexache.MustCompile(`skill_md\.data\s+can't\s+be\s+combined\s+with\s+skill_package\.source`),
			},
			{
				Config:      testAccRegistryRecordConfig_oauthWithoutGrantType(rName),
				ExpectError: regexache.MustCompile(`The\s+argument\s+"grant_type"\s+is\s+required`),
			},
			{
				Config:      testAccRegistryRecordConfig_twoCredentialProviderConfigurations(rName),
				ExpectError: regexache.MustCompile(`(?s)credential_provider_configuration.+list\s+must\s+contain\s+at\s+most\s+1\s+elements`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `artifact {
    filename = "skill.zip"
  }

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_md {
          data = "---\nname: example\n---\n"
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`artifact\s+can't\s+be\s+combined\s+with\s+descriptors\.agent_skills_definition\.additional_data\.skill_md\.source\s+or\s+skill_md\.data`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `artifact {
    filename = "skill.zip"
  }

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_md {
          source {
            from_url {
              url = "s3://example-bucket/skills/SKILL.md"
            }
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`artifact\s+can't\s+be\s+combined\s+with\s+descriptors\.agent_skills_definition\.additional_data\.skill_md\.source\s+or\s+skill_md\.data`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `artifact {
    filename = "skill.zip"
  }

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_package {
          source {
            from_url {
              url = "s3://example-bucket/skills/skill.zip"
            }
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`artifact\s+can't\s+be\s+combined\s+with\s+descriptors\.agent_skills_definition\.additional_data\.skill_package\.source`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalid(rName, "CUSTOM", `descriptors {}`),
				ExpectError: regexache.MustCompile(`(?s)One\s+\(and\s+only\s+one\)\s+of.+a2a_agent_card.+No\s+attribute\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "AGENT", `descriptors {
    custom {
      data = jsonencode({ key = "value" })
    }

    http {
      source {
        from_url {
          url = "https://example.com/"
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`(?s)One\s+\(and\s+only\s+one\)\s+of.+a2a_agent_card.+2\s+attributes\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `descriptors {
    agent_skills_definition {
      additional_data {
        skill_md {
          source {
            from_url {
              url = "s3://example-bucket/skills/SKILL.md"
            }
          }
        }

        skill_package {
          source {
            from_url {
              url = "s3://example-bucket/skills/skill.zip"
            }
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`(?s)At\s+most\s+one\s+of.+skill_md.+2\s+attributes\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "MCP", `descriptors {
    mcp_server {
      source {}
    }
  }`),
				ExpectError: regexache.MustCompile(`from_url\s+must\s+have\s+a\s+configuration\s+value`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "MCP", `descriptors {
    mcp_server {
      source {
        from_url {
          url = "https://example.com/mcp"

          credential_provider_configuration {
            credential_provider_type = "IAM"
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`credential_provider\s+must\s+have\s+a\s+configuration\s+value`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "MCP", `descriptors {
    mcp_server {
      source {
        from_url {
          url = "https://example.com/mcp"

          credential_provider_configuration {
            credential_provider_type = "IAM"

            credential_provider {}
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`(?s)One\s+\(and\s+only\s+one\)\s+of.+iam_credential_provider.+No\s+attribute\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "MCP", `descriptors {
    mcp_server {
      source {
        from_url {
          url = "https://example.com/mcp"

          credential_provider_configuration {
            credential_provider_type = "IAM"

            credential_provider {
              iam_credential_provider {
                role_arn = "arn:${data.aws_partition.current.partition}:iam::123456789012:role/example"
              }

              oauth_credential_provider {
                grant_type   = "CLIENT_CREDENTIALS"
                provider_arn = "arn:${data.aws_partition.current.partition}:bedrock-agentcore:${data.aws_region.current.region}:123456789012:token-vault/default/oauth2credentialprovider/example"
              }
            }
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`(?s)One\s+\(and\s+only\s+one\)\s+of.+iam_credential_provider.+2\s+attributes\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "MCP", `descriptors {
    mcp_server {
      source {
        from_url {
          url = "https://example.com/mcp"

          credential_provider_configuration {
            credential_provider_type = "OAUTH"

            credential_provider {
              oauth_credential_provider {
                grant_type   = "AUTHORIZATION_CODE"
                provider_arn = "arn:${data.aws_partition.current.partition}:bedrock-agentcore:${data.aws_region.current.region}:123456789012:token-vault/default/oauth2credentialprovider/example"
              }
            }
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`value\s+must\s+be\s+one\s+of`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `descriptors {
    agent_skills_definition {
      additional_data {}
    }
  }`),
				ExpectError: regexache.MustCompile(`(?s)At\s+least\s+one\s+of.+skill_md.+skill_package.+source_configuration.+must\s+be\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `descriptors {
    agent_skills_definition {
      additional_data {
        skill_package {}
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`skill_package\[0\]\.source\s+must\s+have\s+a\s+configuration\s+value`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "AGENT", `descriptors {
    http {}
  }`),
				ExpectError: regexache.MustCompile(`http\[0\]\.source\s+must\s+have\s+a\s+configuration\s+value`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "AGENT", `descriptors {
    agui {}
  }`),
				ExpectError: regexache.MustCompile(`agui\[0\]\.source\s+must\s+have\s+a\s+configuration\s+value`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "AGENT", `descriptors {
    http {
      source {
        from_url {
          url = "https://example.com/http"

          credential_provider_configuration {
            credential_provider_type = "IAM"

            credential_provider {
              iam_credential_provider {
                role_arn = "arn:${data.aws_partition.current.partition}:iam::123456789012:role/example"
              }
            }
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`The\s+http\s+source\s+can't\s+have\s+a\s+credential\s+provider`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "WEB_BOT", `descriptors {
    signature_agent_card {
      data = jsonencode({ client_name = "example" })

      source {
        from_url {
          url = "https://example.com/card"

          credential_provider_configuration {
            credential_provider_type = "IAM"

            credential_provider {
              iam_credential_provider {
                role_arn = "arn:${data.aws_partition.current.partition}:iam::123456789012:role/example"
              }
            }
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`The\s+signature_agent_card\s+source\s+can't\s+have\s+a\s+credential\s+provider`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "CUSTOM", `descriptors {
    custom {}
  }`),
				ExpectError: regexache.MustCompile(`The\s+argument\s+"data"\s+is\s+required`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "AGENT", `descriptors {
    a2a_agent_card {}
  }`),
				ExpectError: regexache.MustCompile(`(?s)At\s+least\s+one\s+of.+data.+source.+must\s+be\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "MCP", `descriptors {
    mcp_server {}
  }`),
				ExpectError: regexache.MustCompile(`(?s)At\s+least\s+one\s+of.+data.+source.+must\s+be\s+configured`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "WEB_BOT", `descriptors {
    signature_agent_card {
      additional_data {
        category = "monitoring"
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`The\s+argument\s+"data"\s+is\s+required`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "MCP", `descriptors {
    mcp_server {
      data = jsonencode({ name = "example" })

      additional_data {
        tools {}
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`The\s+argument\s+"data"\s+is\s+required`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `descriptors {
    agent_skills_definition {
      additional_data {
        skill_md {}
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`(?s)At\s+least\s+one\s+of.+data.+source.+must\s+be\s+configured`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidCustomParameters(rName, `{}`),
				ExpectError: regexache.MustCompile(`map\s+must\s+contain\s+at\s+least\s+1\s+elements`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidCustomParameters(rName, `{ "a:b" = "value" }`),
				ExpectError: regexache.MustCompile(`must\s+contain\s+only\s+letters,\s+digits,\s+periods`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidCustomParameters(rName, fmt.Sprintf(`{ %q = "value" }`, strings.Repeat("k", 257))),
				ExpectError: regexache.MustCompile(`string\s+length\s+must\s+be\s+between\s+1\s+and\s+256`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidCustomParameters(rName, `{ audience = "" }`),
				ExpectError: regexache.MustCompile(`string\s+length\s+must\s+be\s+between\s+1\s+and\s+2048`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidCustomParameters(rName, fmt.Sprintf(`{ audience = %q }`, strings.Repeat("v", 2049))),
				ExpectError: regexache.MustCompile(`string\s+length\s+must\s+be\s+between\s+1\s+and\s+2048`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `artifact {
    filename    = "skill.zip"
    source_hash = "ABC"
  }

  descriptors {
    agent_skills_definition {}
  }`),
				ExpectError: regexache.MustCompile(`must\s+be\s+a\s+lowercase\s+hex\s+SHA-256\s+digest`),
			},
			{
				Config: testAccRegistryRecordConfig_invalid(rName, "SKILL", `descriptors {
    agent_skills_definition {
      additional_data {
        skill_package {
          source {
            from_url {
              url = "s3://example-bucket/skills/skill.zip"
            }
          }
        }

        source_configuration {
          s3 {
            bucket_owner_account_id = "1234"
          }
        }
      }
    }
  }`),
				ExpectError: regexache.MustCompile(`value\s+must\s+be\s+a\s+valid\s+AWS\s+account\s+ID`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidArguments("-invalid", "1.0", "Example", "Example"),
				ExpectError: regexache.MustCompile(`must\s+start\s+with\s+a\s+letter\s+or\s+digit`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidArguments(strings.Repeat("a", 256), "1.0", "Example", "Example"),
				ExpectError: regexache.MustCompile(`(?s)name.+string\s+length\s+must\s+be\s+between\s+1\s+and\s+255`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidArguments(rName, "1 0", "Example", "Example"),
				ExpectError: regexache.MustCompile(`must\s+contain\s+only\s+letters,\s+digits,\s+periods`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidArguments(rName, "1.0", "", "Example"),
				ExpectError: regexache.MustCompile(`(?s)display_name.+string\s+length\s+must\s+be\s+between\s+1\s+and\s+255`),
			},
			{
				Config:      testAccRegistryRecordConfig_invalidArguments(rName, "1.0", "Example", strings.Repeat("a", 4097)),
				ExpectError: regexache.MustCompile(`(?s)description.+string\s+length\s+must\s+be\s+between\s+1\s+and\s+4096`),
			},
		},
	})
}

// testAccCheckRegistryRecordServesUpload checks that the record serves an uploaded package, with no synchronized source.
func testAccCheckRegistryRecordServesUpload(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		output, err := tfagentregistry.FindRegistryRecordByARN(ctx, testAccRegistryRecordClient(ctx, t, rs), rs.Primary.Attributes["record_arn"])
		if err != nil {
			return err
		}

		if output.SynchronizedSource != nil {
			return fmt.Errorf("Agent Registry Registry Record (%s) still has a synchronized source", rs.Primary.Attributes["record_arn"])
		}
		if output.Artifact == nil {
			return fmt.Errorf("Agent Registry Registry Record (%s) has no artifact", rs.Primary.Attributes["record_arn"])
		}
		if v := output.Descriptors; v != nil && v.AgentSkillsDefinition != nil && v.AgentSkillsDefinition.AdditionalData != nil {
			additionalData := v.AgentSkillsDefinition.AdditionalData
			if additionalData.SkillPackage != nil {
				return fmt.Errorf("Agent Registry Registry Record (%s) still has a skill package source", rs.Primary.Attributes["record_arn"])
			}
			if additionalData.SkillMd != nil && additionalData.SkillMd.Source != nil {
				return fmt.Errorf("Agent Registry Registry Record (%s) still has a SKILL.md source", rs.Primary.Attributes["record_arn"])
			}
			if additionalData.SourceConfiguration != nil {
				return fmt.Errorf("Agent Registry Registry Record (%s) still has a source configuration", rs.Primary.Attributes["record_arn"])
			}
		}

		return nil
	}
}

// testAccCheckRegistryRecordHasSkillMD checks that the registry kept the SKILL.md it filled from the skill package.
func testAccCheckRegistryRecordHasSkillMD(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := testAccRegistryRecordClient(ctx, t, rs)

		out, err := tfagentregistry.FindRegistryRecordByARN(ctx, conn, rs.Primary.Attributes["record_arn"])
		if err != nil {
			return err
		}

		if d := out.Descriptors; d == nil || d.AgentSkillsDefinition == nil || d.AgentSkillsDefinition.AdditionalData == nil ||
			d.AgentSkillsDefinition.AdditionalData.SkillMd == nil || aws.ToString(d.AgentSkillsDefinition.AdditionalData.SkillMd.Data) == "" {
			return fmt.Errorf("Agent Registry Registry Record %s has no SKILL.md", rs.Primary.Attributes["record_arn"])
		}

		return nil
	}
}

// testAccSkillPackagePath returns the absolute path of a skill package fixture.
// ConfigDirectory copies only the top-level files of the directory.
func testAccSkillPackagePath(t *testing.T, name string) string {
	t.Helper()

	v, err := filepath.Abs(filepath.Join("testdata", "RegistryRecord", "skill_artifact", "test-fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// testAccCopySkillPackage copies a skill package fixture to a temporary file with another name.
func testAccCopySkillPackage(t *testing.T, name, newName string) string {
	t.Helper()

	b, err := os.ReadFile(testAccSkillPackagePath(t, name))
	if err != nil {
		t.Fatal(err)
	}
	v := filepath.Join(t.TempDir(), newName)
	if err := os.WriteFile(v, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return v
}

// testAccRegistryRecordClient returns a client in the record's Region: the service refuses a record ARN of another Region.
func testAccRegistryRecordClient(ctx context.Context, t *testing.T, rs *terraform.ResourceState) *agentregistrycontrol.Client {
	t.Helper()

	conn := acctest.ProviderMeta(ctx, t).AgentRegistryClient(ctx)
	region := rs.Primary.Attributes[names.AttrRegion]
	if region == "" {
		return conn
	}

	return agentregistrycontrol.New(conn.Options(), func(o *agentregistrycontrol.Options) {
		o.Region = region
	})
}

func testAccCheckRegistryRecordExists(ctx context.Context, t *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := testAccRegistryRecordClient(ctx, t, rs)

		_, err := tfagentregistry.FindRegistryRecordByARN(ctx, conn, rs.Primary.Attributes["record_arn"])

		return err
	}
}

func testAccCheckRegistryRecordDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_agentregistry_registry_record" {
				continue
			}

			conn := testAccRegistryRecordClient(ctx, t, rs)
			_, err := tfagentregistry.FindRegistryRecordByARN(ctx, conn, rs.Primary.Attributes["record_arn"])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Agent Registry Registry Record %s still exists", rs.Primary.Attributes["record_arn"])
		}

		return nil
	}
}

func testAccRegistryRecordConfig_mcpServerEmptyAdditionalData(rName string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry_record" "test" {
  registry_id = "abcdefghijklmnop"
  name        = %[1]q
  record_type = "MCP"

  descriptors {
    mcp_server {
      data = jsonencode({ name = "example" })

      additional_data {}
    }
  }
}
`, rName)
}

func testAccRegistryRecordConfig_signatureAgentCardEmptyAdditionalData(rName string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry_record" "test" {
  registry_id = "abcdefghijklmnop"
  name        = %[1]q
  record_type = "WEB_BOT"

  descriptors {
    signature_agent_card {
      data = jsonencode({ client_name = "example" })

      additional_data {}
    }
  }
}
`, rName)
}

func testAccRegistryRecordConfig_skillEmptyS3SourceConfiguration(rName string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry_record" "test" {
  registry_id = "abcdefghijklmnop"
  name        = %[1]q
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_package {
          source {
            from_url {
              url = "s3://example-bucket/skills/skill.zip"
            }
          }
        }

        source_configuration {
          s3 {}
        }
      }
    }
  }
}
`, rName)
}

func testAccRegistryRecordConfig_skillMDDataAndPackageSource(rName string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry_record" "test" {
  registry_id = "abcdefghijklmnop"
  name        = %[1]q
  record_type = "SKILL"

  descriptors {
    agent_skills_definition {
      additional_data {
        skill_md {
          data = "---\nname: example\n---\n"
        }

        skill_package {
          source {
            from_url {
              url = "s3://example-bucket/skills/skill.zip"
            }
          }
        }
      }
    }
  }
}
`, rName)
}

func testAccRegistryRecordConfig_oauthWithoutGrantType(rName string) string {
	return fmt.Sprintf(`
data "aws_partition" "current" {}

data "aws_region" "current" {}

resource "aws_agentregistry_registry_record" "test" {
  registry_id = "abcdefghijklmnop"
  name        = %[1]q
  record_type = "MCP"

  descriptors {
    mcp_server {
      source {
        from_url {
          url = "https://example.com/mcp"

          credential_provider_configuration {
            credential_provider_type = "OAUTH"

            credential_provider {
              oauth_credential_provider {
                provider_arn = "arn:${data.aws_partition.current.partition}:bedrock-agentcore:${data.aws_region.current.region}:123456789012:token-vault/default/oauth2credentialprovider/example"
              }
            }
          }
        }
      }
    }
  }
}
`, rName)
}

func testAccRegistryRecordConfig_twoCredentialProviderConfigurations(rName string) string {
	return fmt.Sprintf(`
data "aws_partition" "current" {}

resource "aws_agentregistry_registry_record" "test" {
  registry_id = "abcdefghijklmnop"
  name        = %[1]q
  record_type = "MCP"

  descriptors {
    mcp_server {
      source {
        from_url {
          url = "https://example.com/mcp"

          credential_provider_configuration {
            credential_provider_type = "IAM"

            credential_provider {
              iam_credential_provider {
                role_arn = "arn:${data.aws_partition.current.partition}:iam::123456789012:role/example"
              }
            }
          }

          credential_provider_configuration {
            credential_provider_type = "IAM"

            credential_provider {
              iam_credential_provider {
                role_arn = "arn:${data.aws_partition.current.partition}:iam::123456789012:role/other"
              }
            }
          }
        }
      }
    }
  }
}
`, rName)
}

// testAccRegistryRecordConfig_invalid returns a record in a registry that doesn't exist, with the given arguments and blocks.
func testAccRegistryRecordConfig_invalid(rName, recordType, body string) string {
	return fmt.Sprintf(`
data "aws_partition" "current" {}

data "aws_region" "current" {}

resource "aws_agentregistry_registry_record" "test" {
  registry_id = "abcdefghijklmnop"
  name        = %[1]q
  record_type = %[2]q

  %[3]s
}
`, rName, recordType, body)
}

func testAccRegistryRecordConfig_invalidCustomParameters(rName, customParameters string) string {
	return testAccRegistryRecordConfig_invalid(rName, "MCP", fmt.Sprintf(`descriptors {
    mcp_server {
      source {
        from_url {
          url = "https://example.com/mcp"

          credential_provider_configuration {
            credential_provider_type = "OAUTH"

            credential_provider {
              oauth_credential_provider {
                custom_parameters = %[1]s
                grant_type        = "CLIENT_CREDENTIALS"
                provider_arn      = "arn:${data.aws_partition.current.partition}:bedrock-agentcore:${data.aws_region.current.region}:123456789012:token-vault/default/oauth2credentialprovider/example"
              }
            }
          }
        }
      }
    }
  }`, customParameters))
}

func testAccRegistryRecordConfig_invalidArguments(name, recordVersion, displayName, description string) string {
	return fmt.Sprintf(`
resource "aws_agentregistry_registry_record" "test" {
  registry_id    = "abcdefghijklmnop"
  name           = %[1]q
  record_type    = "CUSTOM"
  record_version = %[2]q
  display_name   = %[3]q
  description    = %[4]q

  descriptors {
    custom {
      data = jsonencode({ key = "value" })
    }
  }
}
`, name, recordVersion, displayName, description)
}
