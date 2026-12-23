// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"custom": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"data": knownvalue.StringExact(`{"key":"value"}`),
						})}),
						"mcp_server": knownvalue.ListSizeExact(0),
					})})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_arn"), checkRegistryRecordARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_type"), tfknownvalue.StringExact(awstypes.RecordTypeCustom)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("registry_arn"), checkRegistryARN),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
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
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("record_version"), knownvalue.StringExact("2.0")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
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
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("mcp_server"), knownvalue.ListSizeExact(1)),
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
