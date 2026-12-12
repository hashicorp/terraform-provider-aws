// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package eventbridgev2_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridgev2"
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

func checkEventSourceARN(name string) knownvalue.Check {
	return tfknownvalue.RegionalARNRegexp("events", regexache.MustCompile(`event-sourcev2/.+/`+name+`/.+`))
}

func checkEventSourceARNAlternateRegion(name string) knownvalue.Check {
	return tfknownvalue.RegionalARNAlternateRegionRegexp("events", regexache.MustCompile(`event-sourcev2/.+/`+name+`/.+`))
}

func TestAccEventBridgeV2EventSource_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var v eventbridgev2.DescribeEventSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_event_source.test"
	busResourceName := "aws_eventbridgev2_event_bus.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckEventSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccEventSourceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), checkEventSourceARN(rName)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"aws_service_events_configuration": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectPartial(map[string]knownvalue.Check{
									"aws_service": knownvalue.StringExact("aws.s3"),
								}),
							}),
							"partner_events_configuration": knownvalue.ListExact([]knownvalue.Check{}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrCreationTime), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrName), knownvalue.StringExact(rName)),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New("event_bus_arn"), busResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
			},
		},
	})
}

func TestAccEventBridgeV2EventSource_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var v eventbridgev2.DescribeEventSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_event_source.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckEventSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccEventSourceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfeventbridgev2.ResourceEventSource, resourceName),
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

func TestAccEventBridgeV2EventSource_update(t *testing.T) {
	ctx := acctest.Context(t)
	var v eventbridgev2.DescribeEventSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_eventbridgev2_event_source.test"
	queueResourceName := "aws_sqs_queue.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckEventSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccEventSourceConfig_full(rName, "description one", "Object Created"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description one")),
					statecheck.CompareValuePairs(resourceName, tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("aws_service_events_configuration").AtSliceIndex(0).AtMapKey("on_failure_configuration").AtSliceIndex(0).AtMapKey(names.AttrARN), queueResourceName, tfjsonpath.New(names.AttrARN), compare.ValuesSame()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
			},
			{
				Config: testAccEventSourceConfig_full(rName, "description two", "Object Deleted"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.StringExact("description two")),
				},
			},
			// Remove the description, pattern, and on-failure configuration, clearing them on the service.
			{
				Config: testAccEventSourceConfig_basic(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrDescription), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"aws_service_events_configuration": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"aws_service":              knownvalue.StringExact("aws.s3"),
									"on_failure_configuration": knownvalue.ListExact([]knownvalue.Check{}),
									"pattern":                  knownvalue.Null(),
								}),
							}),
						}),
					})),
				},
			},
		},
	})
}

func TestAccEventBridgeV2EventSource_webhookStaticToken(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 eventbridgev2.DescribeEventSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	token1 := acctest.RandString(t, 32)
	token2 := acctest.RandString(t, 32)
	resourceName := "aws_eventbridgev2_event_source.test"
	authPath := tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("webhook_events_configuration").AtSliceIndex(0).AtMapKey("auth_configuration").AtSliceIndex(0)
	compareWebhookURL := statecheck.CompareValue(compare.ValuesSame())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckEventSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			// The service generates the token.
			{
				Config: testAccEventSourceConfig_webhookStaticToken(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrARN), tfknownvalue.RegionalARNRegexp("events", regexache.MustCompile(`event-sourcev2/webhook/`+rName+`/.+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"aws_service_events_configuration": knownvalue.ListExact([]knownvalue.Check{}),
							"partner_events_configuration":     knownvalue.ListExact([]knownvalue.Check{}),
							"webhook_events_configuration": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"auth_configuration": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"basic_http_auth_configuration": knownvalue.ListExact([]knownvalue.Check{}),
											"hmac_auth_configuration":       knownvalue.ListExact([]knownvalue.Check{}),
											"static_token_auth_configuration": knownvalue.ListExact([]knownvalue.Check{
												knownvalue.ObjectExact(map[string]knownvalue.Check{
													"secret_value_wo":         knownvalue.Null(),
													"secret_value_wo_version": knownvalue.Null(),
													"token_http_header":       knownvalue.StringExact("X-Webhook-Token"),
												}),
											}),
										}),
									}),
									"deduplication_configuration": knownvalue.ListExact([]knownvalue.Check{}),
									"kms_key_identifier":          knownvalue.Null(),
									"log_configuration":           knownvalue.ListExact([]knownvalue.Check{}),
									"metadata_http_headers":       knownvalue.Null(),
									names.AttrRoleARN:             knownvalue.NotNull(),
								}),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("webhook_secret_arn"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("webhook_url"), knownvalue.StringRegexp(regexache.MustCompile(`^https://`))),
					compareWebhookURL.AddStateValue(resourceName, tfjsonpath.New("webhook_url")),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
			},
			// Supply a token and set the optional fields, updating in place.
			{
				Config: testAccEventSourceConfig_webhookStaticTokenFull(rName, token1, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v2),
					testAccCheckEventSourceNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"webhook_events_configuration": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectPartial(map[string]knownvalue.Check{
									"deduplication_configuration": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"deduplication_type": knownvalue.StringExact("CONTENT_BASED"),
										}),
									}),
									"log_configuration": knownvalue.ListExact([]knownvalue.Check{
										knownvalue.ObjectExact(map[string]knownvalue.Check{
											"include_payload": knownvalue.StringExact("FULL"),
											"level":           knownvalue.StringExact("INFO"),
										}),
									}),
									"metadata_http_headers": knownvalue.SetExact([]knownvalue.Check{
										knownvalue.StringExact("X-Delivery-Id"),
										knownvalue.StringExact("X-Event-Type"),
									}),
								}),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, authPath.AtMapKey("static_token_auth_configuration").AtSliceIndex(0).AtMapKey("secret_value_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, authPath.AtMapKey("static_token_auth_configuration").AtSliceIndex(0).AtMapKey("secret_value_wo_version"), knownvalue.Int64Exact(1)),
					compareWebhookURL.AddStateValue(resourceName, tfjsonpath.New("webhook_url")),
				},
			},
			// Rotate the token.
			{
				Config: testAccEventSourceConfig_webhookStaticTokenFull(rName, token2, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v2),
					testAccCheckEventSourceNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, authPath.AtMapKey("static_token_auth_configuration").AtSliceIndex(0).AtMapKey("secret_value_wo_version"), knownvalue.Int64Exact(2)),
				},
			},
			// Remove the optional fields, clearing them on the service.
			{
				Config: testAccEventSourceConfig_webhookStaticToken(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v2),
					testAccCheckEventSourceNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrConfiguration), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"webhook_events_configuration": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectPartial(map[string]knownvalue.Check{
									"deduplication_configuration": knownvalue.ListExact([]knownvalue.Check{}),
									"log_configuration":           knownvalue.ListExact([]knownvalue.Check{}),
									"metadata_http_headers":       knownvalue.Null(),
								}),
							}),
						}),
					})),
				},
			},
		},
	})
}

func TestAccEventBridgeV2EventSource_webhookHMAC(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 eventbridgev2.DescribeEventSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	secret1 := base64.StdEncoding.EncodeToString([]byte(acctest.RandString(t, 32)))
	secret2 := base64.StdEncoding.EncodeToString([]byte(acctest.RandString(t, 32)))
	resourceName := "aws_eventbridgev2_event_source.test"
	hmacPath := tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("webhook_events_configuration").AtSliceIndex(0).AtMapKey("auth_configuration").AtSliceIndex(0).AtMapKey("hmac_auth_configuration").AtSliceIndex(0)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckEventSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccEventSourceConfig_webhookHMAC(rName, secret1, 1, 300),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, hmacPath, knownvalue.ObjectExact(map[string]knownvalue.Check{
						"algorithm":                      knownvalue.StringExact("SHA256"),
						"delimiter":                      knownvalue.StringExact(" "),
						"encoding":                       knownvalue.StringExact("BASE64"),
						"message_id_http_header":         knownvalue.StringExact("webhook-id"),
						"secret_encoding":                knownvalue.StringExact("BASE64"),
						"secret_value_wo":                knownvalue.Null(),
						"secret_value_wo_version":        knownvalue.Int64Exact(1),
						"signature_http_header":          knownvalue.StringExact("webhook-signature"),
						"signature_prefix":               knownvalue.StringExact("v1,"),
						"signed_message_composition":     knownvalue.StringExact("MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY"),
						"timestamp_http_header":          knownvalue.StringExact("webhook-timestamp"),
						"timestamp_prefix":               knownvalue.Null(),
						"timestamp_tolerance_in_seconds": knownvalue.Int32Exact(300),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("webhook_secret_arn"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("webhook_url"), knownvalue.NotNull()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateVerifyIgnore: []string{
					"configuration.0.webhook_events_configuration.0.auth_configuration.0.hmac_auth_configuration.0.secret_value_wo_version",
				},
			},
			// Change the signature settings and rotate the secret, updating in place.
			{
				Config: testAccEventSourceConfig_webhookHMAC(rName, secret2, 2, 600),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v2),
					testAccCheckEventSourceNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, hmacPath.AtMapKey("secret_value_wo_version"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue(resourceName, hmacPath.AtMapKey("timestamp_tolerance_in_seconds"), knownvalue.Int32Exact(600)),
				},
			},
			// Sign the body alone, clearing the timestamp and message ID settings.
			{
				Config: testAccEventSourceConfig_webhookHMACBody(rName, secret2, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v2),
					testAccCheckEventSourceNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, hmacPath, knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"delimiter":                  knownvalue.Null(),
						"message_id_http_header":     knownvalue.Null(),
						"signature_prefix":           knownvalue.StringExact("sha256="),
						"signed_message_composition": knownvalue.StringExact("BODY"),
						"timestamp_http_header":      knownvalue.Null(),
					})),
				},
			},
		},
	})
}

func TestAccEventBridgeV2EventSource_webhookBasicAuth(t *testing.T) {
	ctx := acctest.Context(t)
	var v1, v2 eventbridgev2.DescribeEventSourceOutput
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	password1 := acctest.RandString(t, 24)
	password2 := acctest.RandString(t, 24)
	resourceName := "aws_eventbridgev2_event_source.test"
	basicPath := tfjsonpath.New(names.AttrConfiguration).AtSliceIndex(0).AtMapKey("webhook_events_configuration").AtSliceIndex(0).AtMapKey("auth_configuration").AtSliceIndex(0).AtMapKey("basic_http_auth_configuration").AtSliceIndex(0)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			testAccEventBusPreCheck(ctx, t)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.EventBridgeV2ServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckEventSourceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccEventSourceConfig_webhookBasicAuth(rName, password1, 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v1),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, basicPath, knownvalue.ObjectExact(map[string]knownvalue.Check{
						"password_wo":         knownvalue.Null(),
						"password_wo_version": knownvalue.Int64Exact(1),
						names.AttrUsername:    knownvalue.StringExact("webhook-user"),
					})),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, names.AttrARN),
				ImportStateVerifyIdentifierAttribute: names.AttrARN,
				ImportStateVerifyIgnore: []string{
					"configuration.0.webhook_events_configuration.0.auth_configuration.0.basic_http_auth_configuration.0.password_wo_version",
					// The service doesn't return the username.
					"configuration.0.webhook_events_configuration.0.auth_configuration.0.basic_http_auth_configuration.0.username",
				},
			},
			// Rotate the password.
			{
				Config: testAccEventSourceConfig_webhookBasicAuth(rName, password2, 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v2),
					testAccCheckEventSourceNotRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, basicPath.AtMapKey("password_wo_version"), knownvalue.Int64Exact(2)),
				},
			},
			// The authentication type can't be changed in place.
			{
				Config: testAccEventSourceConfig_webhookStaticToken(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckEventSourceExists(ctx, t, resourceName, &v2),
					testAccCheckEventSourceRecreated(&v1, &v2),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionReplace),
					},
				},
			},
		},
	})
}

func testAccCheckEventSourceNotRecreated(before, after *eventbridgev2.DescribeEventSourceOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.EventSourceArn), aws.ToString(after.EventSourceArn); before != after {
			return fmt.Errorf("EventBridge V2 Event Source (%s) recreated", before)
		}

		return nil
	}
}

func testAccCheckEventSourceRecreated(before, after *eventbridgev2.DescribeEventSourceOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if before, after := aws.ToString(before.EventSourceArn), aws.ToString(after.EventSourceArn); before == after {
			return fmt.Errorf("EventBridge V2 Event Source (%s) not recreated", before)
		}

		return nil
	}
}

func testAccCheckEventSourceDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_eventbridgev2_event_source" {
				continue
			}

			ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
			conn := acctest.ProviderMeta(ctx, t).EventBridgeV2Client(ctx)

			_, err := tfeventbridgev2.FindEventSourceByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("EventBridge V2 Event Source %s still exists", rs.Primary.Attributes[names.AttrARN])
		}

		return nil
	}
}

func testAccCheckEventSourceExists(ctx context.Context, t *testing.T, n string, v *eventbridgev2.DescribeEventSourceOutput) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		ctx := conns.NewResourceContext(ctx, "", "", "", rs.Primary.Attributes[names.AttrRegion])
		conn := acctest.ProviderMeta(ctx, t).EventBridgeV2Client(ctx)

		output, err := tfeventbridgev2.FindEventSourceByARN(ctx, conn, rs.Primary.Attributes[names.AttrARN])
		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccEventSourceConfig_basic(rName string) string {
	return fmt.Sprintf(`
resource "aws_eventbridgev2_event_bus" "test" {
  name = %[1]q
}

resource "aws_eventbridgev2_event_source" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  configuration {
    aws_service_events_configuration {
      aws_service = "aws.s3"
    }
  }
}
`, rName)
}

func testAccEventSourceConfig_full(rName, description, detailType string) string {
	return fmt.Sprintf(`
resource "aws_eventbridgev2_event_bus" "test" {
  name = %[1]q
}

resource "aws_sqs_queue" "test" {
  name = %[1]q
}

resource "aws_eventbridgev2_event_source" "test" {
  name          = %[1]q
  description   = %[2]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  configuration {
    aws_service_events_configuration {
      aws_service = "aws.s3"
      pattern     = jsonencode({ "detail-type" = [%[3]q] })

      on_failure_configuration {
        arn = aws_sqs_queue.test.arn
      }
    }
  }
}
`, rName, description, detailType)
}

func testAccEventSourceConfig_webhookBase(rName string) string {
	return fmt.Sprintf(`
data "aws_caller_identity" "current" {}
data "aws_partition" "current" {}
data "aws_region" "current" {}

resource "aws_eventbridgev2_event_bus" "test" {
  name = %[1]q
}

resource "aws_iam_role" "test" {
  name = %[1]q

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "events.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy" "test" {
  role = aws_iam_role.test.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = "events:PutWebhookEvents"
        Resource = aws_eventbridgev2_event_bus.test.arn
      },
      {
        Effect   = "Allow"
        Action   = "secretsmanager:GetSecretValue"
        Resource = "arn:${data.aws_partition.current.partition}:secretsmanager:${data.aws_region.current.region}:${data.aws_caller_identity.current.account_id}:secret:*"
      },
    ]
  })
}
`, rName)
}

func testAccEventSourceConfig_webhookStaticToken(rName string) string {
	return acctest.ConfigCompose(testAccEventSourceConfig_webhookBase(rName), fmt.Sprintf(`
resource "aws_eventbridgev2_event_source" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  configuration {
    webhook_events_configuration {
      role_arn = aws_iam_role.test.arn

      auth_configuration {
        static_token_auth_configuration {
          token_http_header = "X-Webhook-Token"
        }
      }
    }
  }

  depends_on = [aws_iam_role_policy.test]
}
`, rName))
}

func testAccEventSourceConfig_webhookStaticTokenFull(rName, token string, tokenVersion int) string {
	return acctest.ConfigCompose(testAccEventSourceConfig_webhookBase(rName), fmt.Sprintf(`
resource "aws_eventbridgev2_event_source" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  configuration {
    webhook_events_configuration {
      role_arn              = aws_iam_role.test.arn
      metadata_http_headers = ["X-Delivery-Id", "X-Event-Type"]

      auth_configuration {
        static_token_auth_configuration {
          token_http_header       = "X-Webhook-Token"
          secret_value_wo         = %[2]q
          secret_value_wo_version = %[3]d
        }
      }

      deduplication_configuration {
        deduplication_type = "CONTENT_BASED"
      }

      log_configuration {
        include_payload = "FULL"
        level           = "INFO"
      }
    }
  }

  depends_on = [aws_iam_role_policy.test]
}
`, rName, token, tokenVersion))
}

func testAccEventSourceConfig_webhookHMAC(rName, secret string, secretVersion, tolerance int) string {
	return acctest.ConfigCompose(testAccEventSourceConfig_webhookBase(rName), fmt.Sprintf(`
resource "aws_eventbridgev2_event_source" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  configuration {
    webhook_events_configuration {
      role_arn = aws_iam_role.test.arn

      auth_configuration {
        hmac_auth_configuration {
          algorithm                      = "SHA256"
          encoding                       = "BASE64"
          signed_message_composition     = "MESSAGE_ID_DOT_TIMESTAMP_DOT_BODY"
          signature_http_header          = "webhook-signature"
          signature_prefix               = "v1,"
          delimiter                      = " "
          timestamp_http_header          = "webhook-timestamp"
          timestamp_tolerance_in_seconds = %[4]d
          message_id_http_header         = "webhook-id"
          secret_encoding                = "BASE64"
          secret_value_wo                = %[2]q
          secret_value_wo_version        = %[3]d
        }
      }
    }
  }

  depends_on = [aws_iam_role_policy.test]
}
`, rName, secret, secretVersion, tolerance))
}

func testAccEventSourceConfig_webhookHMACBody(rName, secret string, secretVersion int) string {
	return acctest.ConfigCompose(testAccEventSourceConfig_webhookBase(rName), fmt.Sprintf(`
resource "aws_eventbridgev2_event_source" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  configuration {
    webhook_events_configuration {
      role_arn = aws_iam_role.test.arn

      auth_configuration {
        hmac_auth_configuration {
          algorithm                  = "SHA256"
          encoding                   = "BASE64"
          signed_message_composition = "BODY"
          signature_http_header      = "webhook-signature"
          signature_prefix           = "sha256="
          secret_encoding            = "BASE64"
          secret_value_wo            = %[2]q
          secret_value_wo_version    = %[3]d
        }
      }
    }
  }

  depends_on = [aws_iam_role_policy.test]
}
`, rName, secret, secretVersion))
}

func testAccEventSourceConfig_webhookBasicAuth(rName, password string, passwordVersion int) string {
	return acctest.ConfigCompose(testAccEventSourceConfig_webhookBase(rName), fmt.Sprintf(`
resource "aws_eventbridgev2_event_source" "test" {
  name          = %[1]q
  event_bus_arn = aws_eventbridgev2_event_bus.test.arn

  configuration {
    webhook_events_configuration {
      role_arn = aws_iam_role.test.arn

      auth_configuration {
        basic_http_auth_configuration {
          username            = "webhook-user"
          password_wo         = %[2]q
          password_wo_version = %[3]d
        }
      }
    }
  }

  depends_on = [aws_iam_role_policy.test]
}
`, rName, password, passwordVersion))
}
