// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventbridgev2_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridgev2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/eventbridgev2/types"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfeventbridgev2 "github.com/hashicorp/terraform-provider-aws/internal/service/eventbridgev2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func checkSubscriberARN(name string) knownvalue.Check {
	return tfknownvalue.RegionalARNRegexp("events", regexache.MustCompile(`.+/`+name+`(/.+)?$`))
}

func checkSubscriberARNAlternateRegion(name string) knownvalue.Check {
	return tfknownvalue.RegionalARNAlternateRegionRegexp("events", regexache.MustCompile(`.+/`+name+`(/.+)?$`))
}

func TestAccEventBridgeV2Subscriber_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v eventbridgev2.DescribeSubscriberOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_subscriber.test"
	busResourceName := "aws_eventbridgev2_event_bus.test"
	queueResourceName := "aws_sqs_queue.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSubscriberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriberConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), checkSubscriberARN(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("batch_configuration"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("bus_name"), busResourceName, tfjsonpath.New(names.AttrName), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrCreationTime), knownvalue.NotNull()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("event_bus_arn"), busResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("invoke_configuration").AtSliceIndex(0).AtMapKey(names.AttrTargetARN), queueResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrState), tfknownvalue.StringExact(awstypes.SubscriberStateRunning)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrType), knownvalue.NotNull()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				// The service returns resolved defaults for these, which are not tracked unless configured.
				ImportStateVerifyIgnore: []string{
					"batch_configuration",
					"log_configuration",
					"retry_policy",
					"transformer",
				},
			},
		},
	})
}

func TestAccEventBridgeV2Subscriber_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v eventbridgev2.DescribeSubscriberOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_subscriber.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSubscriberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriberConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfeventbridgev2.ResourceSubscriber, resourceName),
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

func TestAccEventBridgeV2Subscriber_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v eventbridgev2.DescribeSubscriberOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_subscriber.test"
	queueResourceName := "aws_sqs_queue.dlq"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSubscriberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriberConfig_full(rName, "description one", string(awstypes.SubscriberStateRunning), 10, 3),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("batch_configuration"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"max_batch_size":              knownvalue.Int32Exact(10),
							"max_batch_window_in_seconds": knownvalue.NotNull(),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description one")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("log_configuration"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"include_payload": knownvalue.Null(), // Not returned unless configured.
							"level":           tfknownvalue.StringExact(awstypes.LogLevelError),
						}),
					})),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("on_failure_configuration").AtSliceIndex(0).AtMapKey(names.AttrARN), queueResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("retry_policy"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"max_event_age_in_seconds": knownvalue.NotNull(),
							"max_retry_attempts":       knownvalue.Int32Exact(3),
							"retry_strategy":           knownvalue.NotNull(),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrState), tfknownvalue.StringExact(awstypes.SubscriberStateRunning)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateVerifyIgnore: []string{
					"transformer", // Service default is not tracked unless configured.
				},
			},
			{
				Config: testAccSubscriberConfig_full(rName, "description two", string(awstypes.SubscriberStateStopped), 5, 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("batch_configuration").AtSliceIndex(0).AtMapKey("max_batch_size"), knownvalue.Int32Exact(5)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description two")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("retry_policy").AtSliceIndex(0).AtMapKey("max_retry_attempts"), knownvalue.Int32Exact(5)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrState), tfknownvalue.StringExact(awstypes.SubscriberStateStopped)),
				},
			},
			// Remove the optional configuration, clearing it on the service.
			{
				Config: testAccSubscriberConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v),
					testAccCheckSubscriberServiceDefaults(&v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("batch_configuration"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("filter_configuration"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("invoke_configuration").AtSliceIndex(0).AtMapKey("sqs_parameters"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("log_configuration"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("on_failure_configuration"), knownvalue.ListExact([]knownvalue.Check{})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("retry_policy"), knownvalue.ListExact([]knownvalue.Check{})),
				},
			},
		},
	})
}

// testAccCheckSubscriberServiceDefaults checks that removed filter, batch, and log configurations were reverted to the service defaults.
// Batch and log configurations are not tracked in state when unconfigured, so they must be checked against the API response.
func TestAccEventBridgeV2Subscriber_mskPrivate(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var v1, v2 eventbridgev2.DescribeSubscriberOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_subscriber.test"
	clusterResourceName := "aws_msk_cluster.test"
	mskPath := tfjsonpath.New("invoke_configuration").AtSliceIndex(0).AtMapKey("msk_parameters").AtSliceIndex(0)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckSubscriberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriberConfig_mskPrivate(rName, "orders", "NONE", "ALL", names.AttrSource),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("invoke_configuration").AtSliceIndex(0).AtMapKey(names.AttrTargetARN), clusterResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, mskPath, knownvalue.ObjectExact(map[string]knownvalue.Check{
						"acks":             tfknownvalue.StringExact(awstypes.MskAcksAll),
						names.AttrClientID: knownvalue.Null(),
						"compression":      tfknownvalue.StringExact(awstypes.MskCompressionNone),
						"connectivity":     tfknownvalue.StringExact(awstypes.MskConnectivityPrivate),
						names.AttrHeader: knownvalue.ListExact([]knownvalue.Check{
							knownvalue.ObjectExact(map[string]knownvalue.Check{
								names.AttrKey:   knownvalue.StringExact(names.AttrSource),
								names.AttrValue: knownvalue.StringExact("eventbridge"),
							}),
						}),
						"partition_key": knownvalue.StringExact("{% $events.data.customerId %}"),
						"topic_name":    knownvalue.StringExact("orders"),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("msk_details"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"connectivity_state": tfknownvalue.StringExact(awstypes.ConnectivityStateActive),
							"state_reason":       knownvalue.Null(),
							"vpc_connection_arn": knownvalue.NotNull(),
						}),
					})),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				// The service returns resolved defaults for these, which are not tracked unless configured.
				ImportStateVerifyIgnore: []string{
					"batch_configuration",
					"log_configuration",
					"retry_policy",
					"transformer",
				},
			},
			{
				Config: testAccSubscriberConfig_mskPrivate(rName, "payments", "ZSTD", "LEADER", "origin"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v2),
					testAccCheckSubscriberNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, mskPath.AtMapKey("acks"), tfknownvalue.StringExact(awstypes.MskAcksLeader)),
					statecheck.ExpectKnownValue(resourceName, mskPath.AtMapKey("compression"), tfknownvalue.StringExact(awstypes.MskCompressionZstd)),
					statecheck.ExpectKnownValue(resourceName, mskPath.AtMapKey(names.AttrHeader).AtSliceIndex(0).AtMapKey(names.AttrKey), knownvalue.StringExact("origin")),
					statecheck.ExpectKnownValue(resourceName, mskPath.AtMapKey("topic_name"), knownvalue.StringExact("payments")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("msk_details").AtSliceIndex(0).AtMapKey("connectivity_state"), tfknownvalue.StringExact(awstypes.ConnectivityStateActive)),
				},
			},
		},
	})
}

func testAccCheckSubscriberNotRecreated(before, after *eventbridgev2.DescribeSubscriberOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.SubscriberArn), aws.ToString(after.SubscriberArn); before != after {
			return fmt.Errorf("EventBridge V2 Subscriber (%s) recreated", before)
		}

		return nil
	}
}

func testAccCheckSubscriberServiceDefaults(v *eventbridgev2.DescribeSubscriberOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if c := v.FilterConfiguration; c != nil && len(c.Filters) > 0 {
			return fmt.Errorf("filter_configuration has %d filters, want none", len(c.Filters))
		}

		if c := v.BatchConfiguration; c != nil && aws.ToInt32(c.MaxBatchSize) == 5 {
			return fmt.Errorf("batch_configuration.max_batch_size = %d, want service default", aws.ToInt32(c.MaxBatchSize))
		}

		if c := v.LogConfiguration; c != nil && c.Level != "" && c.Level != awstypes.LogLevelOff {
			return fmt.Errorf("log_configuration.level = %s, want %s", c.Level, awstypes.LogLevelOff)
		}

		return nil
	}
}

func TestAccEventBridgeV2Subscriber_sharedEventBus(t *testing.T) {
	ctx := acctest.Context(t)
	var v eventbridgev2.DescribeSubscriberOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_subscriber.test"
	busResourceName := "aws_eventbridgev2_event_bus.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckAlternateAccount(t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5FactoriesAlternate(ctx, t),
		CheckDestroy:             testAccCheckSubscriberDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccSubscriberConfig_sharedEventBus(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckSubscriberExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("event_bus_arn"), busResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrState), tfknownvalue.StringExact(awstypes.SubscriberStateRunning)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateVerifyIgnore: []string{
					"batch_configuration",
					"log_configuration",
					"retry_policy",
					"transformer",
				},
			},
		},
	})
}

func testAccCheckSubscriberDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_eventbridgev2_subscriber" {
				continue
			}

			ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
			conn := acctest.ProviderMeta(ctx, t).EventBridgeV2Client(ctx)

			_, err := tfeventbridgev2.FindSubscriberByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EventBridge V2 Subscriber %s still exists", rs.Primary.Attributes[names.AttrARN])
		}

		return nil
	}
}

func testAccCheckSubscriberExists(ctx context.Context, t *testing.T, n string, v *eventbridgev2.DescribeSubscriberOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
		conn := acctest.ProviderMeta(ctx, t).EventBridgeV2Client(ctx)

		output, err := tfeventbridgev2.FindSubscriberByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccSubscriberConfig_base(rName string) string {
	return fmt.Sprintf(`
resource "aws_eventbridgev2_event_bus" "test" {
  name = %[1]q
}

resource "aws_sqs_queue" "test" {
  name = %[1]q
}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action = "sts:AssumeRole"
      Effect = "Allow"
      Principal = {
        Service = "events.amazonaws.com"
      }
    }]
  })
}

resource "aws_iam_role_policy" "test" {
  name = %[1]q
  role = aws_iam_role.test.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action   = "sqs:SendMessage"
      Effect   = "Allow"
      Resource = aws_sqs_queue.test.arn
    }]
  })
}
`, rName)
}

func testAccSubscriberConfig_basic(rName string) string {
	return acctest.ConfigCompose(testAccSubscriberConfig_base(rName), fmt.Sprintf(`
resource "aws_eventbridgev2_subscriber" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  invoke_configuration {
    role_arn   = aws_iam_role.test.arn
    target_arn = aws_sqs_queue.test.arn
  }

  depends_on = [aws_iam_role_policy.test]
}
`, rName))
}

func testAccSubscriberConfig_sharedEventBus(rName string) string {
	return acctest.ConfigCompose(testAccEventBusConfig_shared(rName), fmt.Sprintf(`
resource "aws_sqs_queue" "test" {
  name = %[1]q
}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action = "sts:AssumeRole"
      Effect = "Allow"
      Principal = {
        Service = "events.amazonaws.com"
      }
    }]
  })
}

resource "aws_iam_role_policy" "test" {
  name = %[1]q
  role = aws_iam_role.test.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action   = "sqs:SendMessage"
      Effect   = "Allow"
      Resource = aws_sqs_queue.test.arn
    }]
  })
}

resource "aws_eventbridgev2_subscriber" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  filter_configuration {
    filter {
      scope   = "METADATA"
      pattern = jsonencode({ source = ["example"] })
    }
  }

  invoke_configuration {
    role_arn   = aws_iam_role.test.arn
    target_arn = aws_sqs_queue.test.arn
  }

  depends_on = [aws_iam_role_policy.test, aws_ram_resource_association.test, aws_ram_principal_association.test]
}
`, rName))
}

func testAccSubscriberConfig_full(rName, description, state string, maxBatchSize, maxRetryAttempts int) string {
	return acctest.ConfigCompose(testAccSubscriberConfig_base(rName), fmt.Sprintf(`
resource "aws_sqs_queue" "dlq" {
  name = "%[1]s-dlq"
}

resource "aws_eventbridgev2_subscriber" "test" {
  name          = %[1]q
  description   = %[2]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn
  state         = %[3]q

  batch_configuration {
    max_batch_size = %[4]d
  }

  filter_configuration {
    filter {
      scope   = "METADATA"
      pattern = jsonencode({ source = ["example"] })
    }
  }

  invoke_configuration {
    role_arn   = aws_iam_role.test.arn
    target_arn = aws_sqs_queue.test.arn

    sqs_parameters {
      message_attributes {
        name         = "origin"
        data_type    = "String"
        string_value = "eventbridge"
      }
    }
  }

  log_configuration {
    level = "ERROR"
  }

  on_failure_configuration {
    arn = aws_sqs_queue.dlq.arn
  }

  retry_policy {
    max_retry_attempts = %[5]d
  }

  depends_on = [aws_iam_role_policy.test]
}
`, rName, description, state, maxBatchSize, maxRetryAttempts))
}

func testAccSubscriberConfig_mskPrivate(rName, topicName, compression, acks, headerKey string) string {
	return acctest.ConfigCompose(acctest.ConfigVPCWithSubnets(rName, 3), fmt.Sprintf(`
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}
data "aws_region" "current" {}

resource "aws_security_group" "test" {
  name   = %[1]q
  vpc_id = aws_vpc.test.id

  tags = {
    Name = %[1]q
  }
}

resource "aws_msk_configuration" "test" {
  kafka_versions = ["3.8.x"]
  name           = %[1]q

  server_properties = <<-PROPERTIES
    allow.everyone.if.no.acl.found = false
  PROPERTIES
}

resource "aws_msk_cluster" "test" {
  cluster_name           = %[1]q
  kafka_version          = "3.8.x"
  number_of_broker_nodes = 3

  broker_node_group_info {
    client_subnets  = aws_subnet.test[*].id
    instance_type   = "kafka.m5.large"
    security_groups = [aws_security_group.test.id]

    connectivity_info {
      vpc_connectivity {
        client_authentication {
          sasl {
            iam = true
          }
        }
      }
    }

    storage_info {
      ebs_storage_info {
        volume_size = 10
      }
    }
  }

  configuration_info {
    arn      = aws_msk_configuration.test.arn
    revision = aws_msk_configuration.test.latest_revision
  }

  client_authentication {
    sasl {
      iam = true
    }
  }
}

resource "aws_msk_cluster_policy" "test" {
  cluster_arn = aws_msk_cluster.test.arn

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "events.amazonaws.com" }
      Action = [
        "kafka:CreateVpcConnection",
        "kafka:DescribeClusterV2",
        "kafka:GetBootstrapBrokers",
      ]
      Resource = aws_msk_cluster.test.arn
      Condition = {
        StringEquals = {
          "aws:SourceAccount" = data.aws_caller_identity.current.account_id
        }
        ArnLike = {
          "aws:SourceArn" = "arn:${data.aws_partition.current.partition}:events:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:subscriber/*"
        }
      }
    }]
  })
}

resource "aws_eventbridgev2_event_bus" "test" {
  name = %[1]q
}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action    = "sts:AssumeRole"
      Effect    = "Allow"
      Principal = { Service = "events.amazonaws.com" }
    }]
  })
}

resource "aws_iam_role_policy" "test" {
  name = %[1]q
  role = aws_iam_role.test.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "kafka:GetBootstrapBrokers",
          "kafka-cluster:Connect",
        ]
        Resource = aws_msk_cluster.test.arn
      },
      {
        Effect = "Allow"
        Action = [
          "kafka-cluster:DescribeTopic",
          "kafka-cluster:WriteData",
        ]
        Resource = "${replace(aws_msk_cluster.test.arn, ":cluster/", ":topic/")}/*"
      },
    ]
  })
}

resource "aws_eventbridgev2_subscriber" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  invoke_configuration {
    role_arn   = aws_iam_role.test.arn
    target_arn = aws_msk_cluster.test.arn

    msk_parameters {
      connectivity  = "PRIVATE"
      topic_name    = %[2]q
      compression   = %[3]q
      acks          = %[4]q
      partition_key = "{%% $events.data.customerId %%}"

      header {
        key   = %[5]q
        value = "eventbridge"
      }
    }
  }

  depends_on = [aws_iam_role_policy.test, aws_msk_cluster_policy.test]
}
`, rName, topicName, compression, acks, headerKey))
}
