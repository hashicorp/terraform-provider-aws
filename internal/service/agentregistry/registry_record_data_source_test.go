// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry_test

import (
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccAgentRegistryRegistryRecordDataSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	dataSourceName := "data.aws_agentregistry_registry_record.test"
	resourceName := "aws_agentregistry_registry_record.test"

	sameAsResource := func(attribute string) statecheck.StateCheck {
		return statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New(attribute), resourceName, tfjsonpath.New(attribute), compare.ValuesSame())
	}
	mcpServer := tfjsonpath.New("descriptors").AtSliceIndex(0).AtMapKey("mcp_server").AtSliceIndex(0)
	checks := []statecheck.StateCheck{
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("artifact"), knownvalue.Null()),
		sameAsResource(names.AttrCreatedAt),
		sameAsResource("created_by"),
		sameAsResource("created_by_auto_detection"),
		sameAsResource(names.AttrDescription),
		statecheck.CompareValuePairs(dataSourceName, mcpServer.AtMapKey("data"), resourceName, mcpServer.AtMapKey("data"), compare.ValuesSame()),
		statecheck.CompareValuePairs(dataSourceName, mcpServer.AtMapKey("data_schema_version"), resourceName, mcpServer.AtMapKey("data_schema_version"), compare.ValuesSame()),
		sameAsResource(names.AttrDisplayName),
		sameAsResource(names.AttrName),
		statecheck.ExpectKnownValue(dataSourceName, tfjsonpath.New("quarantine_status"), knownvalue.Null()),
		sameAsResource("record_arn"),
		sameAsResource("record_type"),
		sameAsResource("record_version"),
		sameAsResource("registry_arn"),
		sameAsResource(names.AttrStatus),
		sameAsResource("updated_at"),
	}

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
					sameAsResource("record_id"),
					sameAsResource("registry_id"),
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
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(dataSourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("sha256"), resourceName, tfjsonpath.New("artifact").AtSliceIndex(0).AtMapKey("source_hash"), compare.ValuesSame()),
				},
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
