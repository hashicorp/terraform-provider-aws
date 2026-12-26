// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package redshift_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	awstypes "github.com/aws/aws-sdk-go-v2/service/redshift/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfredshift "github.com/hashicorp/terraform-provider-aws/internal/service/redshift"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestAccRedshiftParameterGroup_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ClusterParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_redshift_parameter_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckParameterGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccParameterGroupConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckParameterGroupExists(ctx, t, resourceName, &v),
					acctest.CheckResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "redshift", fmt.Sprintf("parametergroup:%s", rName)),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Managed by Terraform"),
					resource.TestCheckResourceAttr(resourceName, names.AttrFamily, "redshift-1.0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "parameter.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "require_ssl",
						names.AttrValue: acctest.CtTrue,
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "query_group",
						names.AttrValue: "example",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "enable_user_activity_logging",
						names.AttrValue: acctest.CtTrue,
					}),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccRedshiftParameterGroup_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ClusterParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_redshift_parameter_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckParameterGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccParameterGroupConfig_basic(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckParameterGroupExists(ctx, t, resourceName, &v),
					acctest.CheckSDKResourceDisappears(ctx, t, tfredshift.ResourceParameterGroup(), resourceName),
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

func TestAccRedshiftParameterGroup_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ClusterParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_redshift_parameter_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckParameterGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccParameterGroupConfig_noParameters(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckParameterGroupExists(ctx, t, resourceName, &v),
					acctest.CheckResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "redshift", fmt.Sprintf("parametergroup:%s", rName)),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Managed by Terraform"),
					resource.TestCheckResourceAttr(resourceName, names.AttrFamily, "redshift-1.0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "parameter.#", "0"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccParameterGroupConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckParameterGroupExists(ctx, t, resourceName, &v),
					acctest.CheckResourceAttrRegionalARN(ctx, resourceName, names.AttrARN, "redshift", fmt.Sprintf("parametergroup:%s", rName)),
					resource.TestCheckResourceAttr(resourceName, names.AttrDescription, "Managed by Terraform"),
					resource.TestCheckResourceAttr(resourceName, names.AttrFamily, "redshift-1.0"),
					resource.TestCheckResourceAttr(resourceName, names.AttrName, rName),
					resource.TestCheckResourceAttr(resourceName, "parameter.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "require_ssl",
						names.AttrValue: acctest.CtTrue,
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "query_group",
						names.AttrValue: "example",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "enable_user_activity_logging",
						names.AttrValue: acctest.CtTrue,
					}),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "0"),
				),
			},
		},
	})
}

func TestAccRedshiftParameterGroup_wlmJSONConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ClusterParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_redshift_parameter_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckParameterGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccParameterGroupConfig_wlmJSONConfiguration(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckParameterGroupExists(ctx, t, resourceName, &v),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "wlm_json_configuration",
						names.AttrValue: `[{"auto_wlm":true,"concurrency_scaling":"auto","query_concurrency":15,"query_group":[],"query_group_wild_card":0,"rules":[{"action":"abort","predicate":[{"metric_name":"query_execution_time","operator":">","value":10000}],"rule_name":"rule_query_execution"}],"user_group":[],"user_group_wild_card":0},{"short_query_queue":true}]`,
					}),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccRedshiftParameterGroup_wlmJSONFormatting(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.ClusterParameterGroup
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_redshift_parameter_group.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckParameterGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccParameterGroupConfig_wlmJSONValue(rName, `not JSON`),
				ExpectError: regexache.MustCompile(`parameter "wlm_json_configuration" value must be a valid JSON document`),
			},
			{
				Config: testAccParameterGroupConfig_noParameters(rName),
			},
			{
				Config: testAccParameterGroupConfig_wlmJSONValue(rName, `[{ "query_concurrency": 5 }]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckParameterGroupExists(ctx, t, resourceName, &v),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
						names.AttrName:  "wlm_json_configuration",
						names.AttrValue: `[{"query_concurrency":5}]`,
					}),
				),
			},
			{
				Config: testAccParameterGroupConfig_wlmJSONValue(rName, `[{"query_concurrency":5}]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config:      testAccParameterGroupConfig_wlmJSONValue(rName, `not JSON`),
				ExpectError: regexache.MustCompile(`parameter "wlm_json_configuration" value must be a valid JSON document`),
			},
			{
				Config: testAccParameterGroupConfig_wlmJSONValue(rName, `[{ "query_concurrency": 7 }]`),
				Check: resource.TestCheckTypeSetElemNestedAttrs(resourceName, "parameter.*", map[string]string{
					names.AttrName:  "wlm_json_configuration",
					names.AttrValue: `[{"query_concurrency":7}]`,
				}),
			},
		},
	})
}

func TestAccRedshiftParameterGroup_wlmJSONInvalid(t *testing.T) {
	ctx := acctest.Context(t)
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.RedshiftServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckParameterGroupDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config:      testAccParameterGroupConfig_wlmJSONValue(rName, `not JSON`),
				ExpectError: regexache.MustCompile(`parameter "wlm_json_configuration" value must be a valid JSON document`),
			},
		},
	})
}

func testAccCheckParameterGroupDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).RedshiftClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_redshift_parameter_group" {
				continue
			}

			_, err := tfredshift.FindParameterGroupByName(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("Redshift Parameter Group %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckParameterGroupExists(ctx context.Context, t *testing.T, n string, v *awstypes.ClusterParameterGroup) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No Redshift Parameter Group ID is set")
		}

		conn := acctest.ProviderMeta(ctx, t).RedshiftClient(ctx)

		output, err := tfredshift.FindParameterGroupByName(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccParameterGroupConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_redshift_parameter_group" "test" {
  name   = %[1]q
  family = "redshift-1.0"

  parameter {
    name  = "require_ssl"
    value = "true"
  }

  parameter {
    name  = "query_group"
    value = "example"
  }

  parameter {
    name  = "enable_user_activity_logging"
    value = "true"
  }
}
`, rName)
}

func testAccParameterGroupConfig_noParameters(rName string) string {
	return fmt.Sprintf(`
resource "aws_redshift_parameter_group" "test" {
  name   = %[1]q
  family = "redshift-1.0"
}
`, rName)
}

func testAccParameterGroupConfig_wlmJSONConfiguration(rName string) string {
	return fmt.Sprintf(`
resource "aws_redshift_parameter_group" "test" {
  name   = %[1]q
  family = "redshift-1.0"

  parameter {
    name = "wlm_json_configuration"
    value = jsonencode([
      {
        query_concurrency     = 15
        query_group           = []
        query_group_wild_card = 0
        user_group            = []
        user_group_wild_card  = 0
        auto_wlm              = true
        concurrency_scaling   = "auto"
        rules = [
          {
            rule_name = "rule_query_execution"
            predicate = [
              {
                metric_name = "query_execution_time"
                operator    = ">"
                value       = 10000
              }
            ]
            action = "abort"
          }
        ]
      },
      {
        short_query_queue = true
      }
    ])
  }
}
`, rName)
}

func testAccParameterGroupConfig_wlmJSONValue(rName, value string) string {
	return fmt.Sprintf(`
resource "aws_redshift_parameter_group" "test" {
  name   = %[1]q
  family = "redshift-1.0"

  parameter {
    name  = "wlm_json_configuration"
    value = %[2]q
  }
}
`, rName, value)
}
