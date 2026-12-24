// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package amp_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/amp/types"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfamp "github.com/hashicorp/terraform-provider-aws/internal/service/amp"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestWorkspaceConfigurationOutOfOrderTimeWindowValidation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	var resp fwresource.SchemaResponse
	r, err := tfamp.ResourceWorkspaceConfiguration(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r.Schema(ctx, fwresource.SchemaRequest{}, &resp)
	attribute := resp.Schema.Attributes["out_of_order_time_window_in_seconds"].(schema.Int32Attribute)

	testCases := map[string]struct {
		value    int32
		expected bool
	}{
		"negative":            {value: -1, expected: true},
		"zero":                {value: 0},
		"default quota":       {value: 600},
		"above default quota": {value: 3600},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := validator.Int32Request{Path: path.Root("out_of_order_time_window_in_seconds"), ConfigValue: types.Int32Value(testCase.value)}
			var diags validator.Int32Response
			for _, v := range attribute.Validators {
				v.ValidateInt32(ctx, req, &diags)
			}
			if got := diags.Diagnostics.HasError(); got != testCase.expected {
				t.Fatalf("value %d: expected error = %t, got %t", testCase.value, testCase.expected, got)
			}
		})
	}
}

func TestAccAMPWorkspaceConfiguration_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.WorkspaceConfigurationDescription
	resourceName := "aws_prometheus_workspace_configuration.test"
	workspaceResourceName := "aws_prometheus_workspace.test"
	retentionPeriod := 30
	retentionPeriodUpdated := 15

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AMPServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfigurationConfig_basic(retentionPeriod),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWorkspaceConfigurationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "workspace_id", workspaceResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "retention_period_in_days", strconv.Itoa(retentionPeriod)),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "workspace_id"),
				ImportStateVerifyIdentifierAttribute: "workspace_id",
			},
			{
				Config: testAccWorkspaceConfigurationConfig_basic(retentionPeriodUpdated),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWorkspaceConfigurationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "workspace_id", workspaceResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "retention_period_in_days", strconv.Itoa(retentionPeriodUpdated)),
				),
			},
		},
	})
}

func TestAccAMPWorkspaceConfiguration_defaultBucket(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.WorkspaceConfigurationDescription
	resourceName := "aws_prometheus_workspace_configuration.test"
	workspaceResourceName := "aws_prometheus_workspace.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AMPServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfigurationConfig_defaultBucket(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWorkspaceConfigurationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "workspace_id", workspaceResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.#", "1"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "workspace_id"),
				ImportStateVerifyIdentifierAttribute: "workspace_id",
			},
		},
	})
}
func TestAccAMPWorkspaceConfiguration_limitPerLabelSet(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.WorkspaceConfigurationDescription
	resourceName := "aws_prometheus_workspace_configuration.test"
	workspaceResourceName := "aws_prometheus_workspace.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AMPServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfigurationConfig_limitPerLabelSet(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWorkspaceConfigurationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "workspace_id", workspaceResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.0.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.0.label_set.__name__", "rest_client_request_duration_seconds_bucket"),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.1.%", "2"),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.1.label_set.%", "1"),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.1.limits.0.max_series", "10000"),
					resource.TestCheckResourceAttr(resourceName, "limits_per_label_set.2.limits.0.max_series", "60000"),
					resource.TestCheckResourceAttr(resourceName, "retention_period_in_days", "30"),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "workspace_id"),
				ImportStateVerifyIdentifierAttribute: "workspace_id",
			},
		},
	})
}

func TestAccAMPWorkspaceConfiguration_timeWindowAndQueryOffset(t *testing.T) {
	ctx := acctest.Context(t)
	var v awstypes.WorkspaceConfigurationDescription
	resourceName := "aws_prometheus_workspace_configuration.test"
	workspaceResourceName := "aws_prometheus_workspace.test"
	timeWindow := 120
	queryOffset := 300
	timeWindowUpdated := 300
	queryOffsetUpdated := 600

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.AMPServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             acctest.CheckDestroyNoop,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfigurationConfig_timeWindowAndQueryOffset(timeWindow, queryOffset),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWorkspaceConfigurationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "workspace_id", workspaceResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "out_of_order_time_window_in_seconds", strconv.Itoa(timeWindow)),
					resource.TestCheckResourceAttr(resourceName, "rule_query_offset_in_seconds", strconv.Itoa(queryOffset)),
				),
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "workspace_id"),
				ImportStateVerifyIdentifierAttribute: "workspace_id",
			},
			{
				Config: testAccWorkspaceConfigurationConfig_timeWindowAndQueryOffset(timeWindowUpdated, queryOffsetUpdated),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckWorkspaceConfigurationExists(ctx, t, resourceName, &v),
					resource.TestCheckResourceAttrPair(resourceName, "workspace_id", workspaceResourceName, names.AttrID),
					resource.TestCheckResourceAttr(resourceName, "out_of_order_time_window_in_seconds", strconv.Itoa(timeWindowUpdated)),
					resource.TestCheckResourceAttr(resourceName, "rule_query_offset_in_seconds", strconv.Itoa(queryOffsetUpdated)),
				),
			},
		},
	})
}

func testAccCheckWorkspaceConfigurationExists(ctx context.Context, t *testing.T, n string, v *awstypes.WorkspaceConfigurationDescription) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).AMPClient(ctx)

		output, err := tfamp.FindWorkspaceConfigurationByID(ctx, conn, rs.Primary.Attributes["workspace_id"])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccWorkspaceConfigurationConfig_basic(retentionPeriod int) string {
	return fmt.Sprintf(`
resource "aws_prometheus_workspace" "test" {}

resource "aws_prometheus_workspace_configuration" "test" {
  workspace_id             = aws_prometheus_workspace.test.id
  retention_period_in_days = %[1]d
}
`, retentionPeriod)
}

func testAccWorkspaceConfigurationConfig_defaultBucket() string {
	return `
resource "aws_prometheus_workspace" "test" {}

resource "aws_prometheus_workspace_configuration" "test" {
  workspace_id = aws_prometheus_workspace.test.id

  limits_per_label_set {
    label_set = {}
    limits {
      max_series = 100000
    }
  }
}
`
}

func testAccWorkspaceConfigurationConfig_limitPerLabelSet() string {
	return `
resource "aws_prometheus_workspace" "test" {}

resource "aws_prometheus_workspace_configuration" "test" {
  workspace_id             = aws_prometheus_workspace.test.id
  retention_period_in_days = 30

  limits_per_label_set {
    label_set = {
      "__name__" = "rest_client_request_duration_seconds_bucket"
      "cluster"  = "services"
    }
    limits {
      max_series = 1000
    }
  }

  limits_per_label_set {
    label_set = {
      "env" = "dev"
    }
    limits {
      max_series = 10000
    }
  }

  limits_per_label_set {
    label_set = {
      "env" = "prod"
    }
    limits {
      max_series = 60000
    }
  }
}
`
}

func testAccWorkspaceConfigurationConfig_timeWindowAndQueryOffset(timeWindow, queryOffset int) string {
	return fmt.Sprintf(`
resource "aws_prometheus_workspace" "test" {}

resource "aws_prometheus_workspace_configuration" "test" {
  workspace_id                        = aws_prometheus_workspace.test.id
  out_of_order_time_window_in_seconds = %[1]d
  rule_query_offset_in_seconds        = %[2]d
}
`, timeWindow, queryOffset)
}
