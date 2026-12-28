// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfagentregistry "github.com/hashicorp/terraform-provider-aws/internal/service/agentregistry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccAgentRegistryRegistryRecordDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_agentregistry_registry_record.test"
	resourceName := "aws_agentregistry_registry_record.test"

	checks := append(testAccRegistryRecordDataSourceSameAsResource(dataSourceName, resourceName),
		statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("descriptors"), resourceName, tfjsonpath.New("descriptors"), valuesSameIgnoringAbsentBlocks{}),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("artifact"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("created_by"), tfknownvalue.AccountID()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("custom_metadata"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("custom_metadata_schema_compliance_status"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("descriptors"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
			"mcp_server": knownvalue.ListSizeExact(1),
		})})),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("provenance"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("quarantine_reason"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("quarantine_status"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("quarantined_at"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("quarantined_by"), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New(names.AttrStatusReason), knownvalue.Null()),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("synchronized_source"), knownvalue.Null()),
	)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Look up by IDs.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/data.basic/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ConfigStateChecks: append([]statecheck.StateCheck{
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("record_id"), resourceName, tfjsonpath.New("record_id"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("registry_id"), resourceName, tfjsonpath.New("registry_id"), compare.ValuesSame()),
				}, checks...),
			},
			// Look up by ARNs.
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/data.arn/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
				},
				ConfigStateChecks: append([]statecheck.StateCheck{
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("record_id"), resourceName, tfjsonpath.New("record_arn"), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("registry_id"), resourceName, tfjsonpath.New("registry_arn"), compare.ValuesSame()),
				}, checks...),
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecordDataSource_emptyIdentifiers(t *testing.T) {
	ctx := acctest.Context(t)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccRegistryRecordDataSourceConfig_identifiers("", "abcdefghijkl"),
				ExpectError: regexache.MustCompile(`Attribute registry_id string length must be at least 1`),
			},
			{
				Config:      testAccRegistryRecordDataSourceConfig_identifiers("abcdefghijklmnop", ""),
				ExpectError: regexache.MustCompile(`Attribute record_id string length must be at least 1`),
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecordDataSource_artifact(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_agentregistry_registry_record.test"
	resourceName := "aws_agentregistry_registry_record.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/data.artifact/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v1.zip")),
				},
				ConfigStateChecks: append(testAccRegistryRecordDataSourceSameAsResource(dataSourceName, resourceName),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("sha256"), resourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("source_hash"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("descriptors"), testAccRegistryRecordDataSourceSkillDescriptor(knownvalue.Null())),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("synchronized_source"), knownvalue.Null()),
				),
			},
		},
	})
}

func TestAccAgentRegistryRegistryRecordDataSource_synchronizedSource(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_agentregistry_registry_record.test"
	resourceName := "aws_agentregistry_registry_record.test"
	skillPackage := tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("agent_skills_definition").AtSliceIndex(0).AtMapKey("additional_data").AtSliceIndex(0).AtMapKey("skill_package")

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckRegistryRecordDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.StaticDirectory("testdata/RegistryRecord/data.skill_s3_sync/"),
				ConfigVariables: config.Variables{
					acctest.CtRName: config.StringVariable(rName),
					"package":       config.StringVariable(testAccSkillPackagePath(t, "skill-v1.zip")),
				},
				ConfigStateChecks: append(testAccRegistryRecordDataSourceSameAsResource(dataSourceName, resourceName),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("artifact"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"sha256": knownvalue.StringRegexp(regexache.MustCompile(`(?i)^` + testAccSkillPackageSHA256(t, "skill-v1.zip") + `$`)),
					})})),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("descriptors"), testAccRegistryRecordDataSourceSkillDescriptor(knownvalue.ListSizeExact(1))),
					statecheck.CompareValuePairs(dataSourceName, skillPackage, resourceName, skillPackage, valuesSameIgnoringAbsentBlocks{}),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("Acceptance test skill, version 1.")),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("synchronized_source"), knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
						"github": knownvalue.Null(),
						"s3": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
							"etag":            knownvalue.NotNull(),
							"synchronized_at": knownvalue.NotNull(),
							names.AttrURL:     knownvalue.StringExact("s3://" + rName + "/skills/skill.zip"),
							"version_id":      knownvalue.Null(),
						})}),
					})})),
				),
			},
		},
	})
}

// The record's registry is owned by the alternate account and shared with the default account through AWS RAM.
func TestAccAgentRegistryRegistryRecordDataSource_crossAccount(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_agentregistry_registry_record.test"
	resourceName := "aws_agentregistry_registry_record.test"
	providers := make(map[string]*schema.Provider)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckAlternateAccount(t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.AgentRegistryServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesNamedAlternate(ctx, t, providers),
		CheckDestroy:             testAccCheckRegistryRecordDestroyWithProvider(ctx, acctest.NamedProviderFunc(acctest.ProviderNameAlternate, providers)),
		Steps: []resource.TestStep{
			// The share takes a while to allow access to the record.
			{
				Config: testAccRegistryRecordDataSourceConfig_crossAccountBase(rName),
				Check:  testAccCheckRegistryRecordSharedWithProvider(ctx, resourceName, acctest.NamedProviderFunc(acctest.ProviderName, providers)),
			},
			{
				Config: testAccRegistryRecordDataSourceConfig_crossAccount(rName),
				ConfigStateChecks: append(testAccRegistryRecordDataSourceSameAsResource(dataSourceName, resourceName),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("descriptors"), resourceName, tfjsonpath.New("descriptors"), valuesSameIgnoringAbsentBlocks{}),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("created_by"), "data.aws_caller_identity.owner", tfjsonpath.New(names.AttrAccountID), compare.ValuesSame()),
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("registry_id"), "aws_agentregistry_registry.test", tfjsonpath.New("registry_arn"), compare.ValuesSame()),
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New(names.AttrStatus), tfknownvalue.StringExact(awstypes.RegistryRecordStatusDraft)),
					// The record's tags are listed with a client of the default account, which the share allows.
					// tags would be empty if the default account weren't allowed to list them.
					statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
					})),
				),
			},
		},
	})
}

func testAccRegistryRecordDataSourceConfig_identifiers(registryID, recordID string) string {
	return fmt.Sprintf(`
data "aws_agentregistry_registry_record" "test" {
  registry_id = %[1]q
  record_id   = %[2]q
}
`, registryID, recordID)
}

// testAccRegistryRecordDataSourceSameAsResource returns checks that the data source exports the resource's values,
// comparing nested blocks whole.
// The descriptors are compared by each test: the resource doesn't hold the SKILL.md file that the registry writes for a skill package.
func testAccRegistryRecordDataSourceSameAsResource(dataSourceName, resourceName string) []statecheck.StateCheck {
	var checks []statecheck.StateCheck
	for _, attribute := range []string{
		names.AttrCreatedAt,
		"created_by",
		"created_by_auto_detection",
		"custom_metadata",
		"custom_metadata_schema_compliance_status",
		names.AttrDescription,
		names.AttrDisplayName,
		names.AttrName,
		"provenance",
		"quarantine_reason",
		"quarantine_status",
		"quarantined_at",
		"quarantined_by",
		"record_arn",
		"record_type",
		"record_version",
		"registry_arn",
		names.AttrStatus,
		names.AttrStatusReason,
		"synchronized_source",
		"updated_at",
	} {
		checks = append(checks, statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(attribute), resourceName, tfjsonpath.New(attribute), compare.ValuesSame()))
	}
	return checks
}

// testAccRegistryRecordDataSourceSkillDescriptor checks a skill descriptor whose SKILL.md file the registry wrote from the skill package.
func testAccRegistryRecordDataSourceSkillDescriptor(skillPackage knownvalue.Check) knownvalue.Check {
	return knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
		"agent_skills_definition": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
			"additional_data": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectExact(map[string]knownvalue.Check{
				"skill_md": knownvalue.ListExact([]knownvalue.Check{knownvalue.ObjectPartial(map[string]knownvalue.Check{
					"data": knownvalue.StringRegexp(regexache.MustCompile(`(?m)^name: tf-acc-test-skill$`)),
				})}),
				"skill_package":        skillPackage,
				"source_configuration": knownvalue.Null(),
			})}),
		})}),
		"mcp_server": knownvalue.Null(),
	})})
}

func testAccSkillPackageSHA256(t *testing.T, name string) string {
	t.Helper()

	b, err := os.ReadFile(testAccSkillPackagePath(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// valuesSameIgnoringAbsentBlocks compares values as compare.ValuesSame does, except that a null and an empty list are the same.
// The resource holds an absent block as an empty list, the data source as a null.
type valuesSameIgnoringAbsentBlocks struct{}

func (valuesSameIgnoringAbsentBlocks) CompareValues(values ...any) error {
	for i := 1; i < len(values); i++ {
		if a, b := withoutAbsentBlocks(values[i-1]), withoutAbsentBlocks(values[i]); !reflect.DeepEqual(a, b) {
			return fmt.Errorf("expected values to be the same, but they differ: %v != %v", a, b)
		}
	}

	return nil
}

// withoutAbsentBlocks returns v without the nulls and empty lists in its objects.
func withoutAbsentBlocks(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			if e = withoutAbsentBlocks(e); e != nil {
				out[k] = e
			}
		}
		return out
	case []any:
		if len(v) == 0 {
			return nil
		}
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = withoutAbsentBlocks(e)
		}
		return out
	default:
		return v
	}
}

func testAccCheckRegistryRecordDestroyWithProvider(ctx context.Context, providerF func() *schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := providerF().Meta().(*conns.AWSClient).AgentRegistryClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_agentregistry_registry_record" {
				continue
			}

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

// testAccCheckRegistryRecordSharedWithProvider waits until the provider's account can read the record and list its tags.
// Access is granted gradually, so several reads in a row must succeed.
func testAccCheckRegistryRecordSharedWithProvider(ctx context.Context, n string, providerF func() *schema.Provider) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := providerF().Meta().(*conns.AWSClient).AgentRegistryClient(ctx)
		recordARN := rs.Primary.Attributes["record_arn"]
		read := func() error {
			if _, err := tfagentregistry.FindRegistryRecordByARN(ctx, conn, recordARN); err != nil {
				return err
			}
			input := agentregistrycontrol.ListTagsForResourceInput{
				ResourceArn: aws.String(recordARN),
			}
			_, err := conn.ListTagsForResource(ctx, &input)
			return err
		}

		const successesNeeded = 6
		deadline := time.Now().Add(10 * time.Minute)
		for successes := 0; successes < successesNeeded; {
			switch err := read(); {
			case err == nil:
				successes++
			case errs.IsA[*awstypes.AccessDeniedException](err):
				successes = 0
				if time.Now().After(deadline) {
					return fmt.Errorf("Agent Registry Registry Record %s not readable through the share: %w", recordARN, err)
				}
			default:
				return err
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(10 * time.Second):
			}
		}

		return nil
	}
}

func testAccRegistryRecordDataSourceConfig_crossAccount(rName string) string {
	return acctest.ConfigCompose(testAccRegistryRecordDataSourceConfig_crossAccountBase(rName), `
data "aws_agentregistry_registry_record" "test" {
  registry_id = aws_agentregistry_registry.test.registry_arn
  record_id   = aws_agentregistry_registry_record.test.record_id

  depends_on = [aws_ram_resource_share_accepter.test]
}
`)
}

func testAccRegistryRecordDataSourceConfig_crossAccountBase(rName string) string {
	return acctest.ConfigCompose(acctest.ConfigAlternateAccountProvider(), fmt.Sprintf(`
data "aws_caller_identity" "current" {}

data "aws_caller_identity" "owner" {
  provider = "awsalternate"
}

resource "aws_agentregistry_registry" "test" {
  provider = "awsalternate"

  name = %[1]q

  discovery_configuration {
    authorizer_type = "AWS_IAM"
  }
}

resource "aws_agentregistry_registry_record" "test" {
  provider = "awsalternate"

  registry_id = aws_agentregistry_registry.test.registry_id
  name        = %[1]q
  record_type = "CUSTOM"

  descriptors {
    custom {
      data = jsonencode({ key = "value" })
    }
  }

  tags = {
    %[2]q = %[3]q
  }
}

resource "aws_ram_resource_share" "test" {
  provider = "awsalternate"

  name                      = %[1]q
  allow_external_principals = true
}

resource "aws_ram_resource_association" "test" {
  provider = "awsalternate"

  resource_arn       = aws_agentregistry_registry.test.registry_arn
  resource_share_arn = aws_ram_resource_share.test.arn
}

resource "aws_ram_principal_association" "test" {
  provider = "awsalternate"

  principal          = data.aws_caller_identity.current.account_id
  resource_share_arn = aws_ram_resource_share.test.arn
}

resource "aws_ram_resource_share_accepter" "test" {
  share_arn = aws_ram_principal_association.test.resource_share_arn

  depends_on = [aws_ram_resource_association.test]
}
`, rName, acctest.CtKey1, acctest.CtValue1))
}
