// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ecs_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ecs/types"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfecs "github.com/hashicorp/terraform-provider-aws/internal/service/ecs"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// NOTE: When running these tests, the Express-Mode Service may get stuck while tearing down.
// This is most likely due to a permissions issue, as most of the default permissions on the
// policy "AmazonECSInfrastructureRoleforExpressGatewayServices" are gated on the condition key
// "aws:ResourceTag/AmazonECSManaged = true".
// To unblock deletion, add the policy "AdministratorAccess" to the IAM Role for the running Service.
// Alternatively, destroy the ECS Cluster which contains the Service, which will also delete the Service.

func TestAccECSExpressGatewayService_basic(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_basic(rName, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cluster"), knownvalue.StringExact("default")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("current_deployment"), knownvalue.Null()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("health_check_path"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("ingress_paths"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"access_type":      tfknownvalue.StringExact(awstypes.AccessTypePublic),
							names.AttrEndpoint: tfknownvalue.RegionalHostnameOnDotAWSRegexp("ecs", regexache.MustCompile(`https://ng-\w+`)),
						},
						),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("memory"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrNetworkConfiguration), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("scaling_target"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_arn"), tfknownvalue.RegionalARNRegexp("ecs", regexache.MustCompile(`service/.+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("service_revision_arn"), tfknownvalue.RegionalARNRegexp("ecs", regexache.MustCompile(`service-revision/.+`))),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.Null()),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportStateVerifyIdentifierAttribute: "service_arn",
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "service_arn"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore: []string{
					"wait_for_steady_state",
					"current_deployment", // not returned immediately in Create response, so will show as diff in Import
				},
			},
		},
	})
}

func TestAccECSExpressGatewayService_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t) },
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_basic(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfecs.ResourceExpressGatewayService, resourceName),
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

func TestAccECSExpressGatewayService_tags(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_tags1(rName, acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1),
					})),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportStateVerifyIdentifierAttribute: "service_arn",
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "service_arn"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore: []string{
					"wait_for_steady_state",
					"current_deployment",
				},
			},
			{
				Config: testAccExpressGatewayServiceConfig_tags2(rName, acctest.CtKey1, acctest.CtValue1Updated, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey1: knownvalue.StringExact(acctest.CtValue1Updated),
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
			{
				Config: testAccExpressGatewayServiceConfig_tags1(rName, acctest.CtKey2, acctest.CtValue2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrTags), knownvalue.MapExact(map[string]knownvalue.Check{
						acctest.CtKey2: knownvalue.StringExact(acctest.CtValue2),
					})),
				},
			},
		},
	})
}

func TestAccECSExpressGatewayService_update(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service1, service2 awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_basic(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service1),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.image", "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"),
				),
			},
			{
				Config: testAccExpressGatewayServiceConfig_updated(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service2),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.image", "public.ecr.aws/nginx/nginx:latest"),
				),
			},
		},
	})
}

func TestAccECSExpressGatewayService_cpuArchitecture(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_cpuArchitecture(rName, string(awstypes.ExpressCpuArchitectureArm64)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_architecture"), tfknownvalue.StringExact(awstypes.ExpressCpuArchitectureArm64)),
				},
			},
			{
				ResourceName:                         resourceName,
				ImportStateVerifyIdentifierAttribute: "service_arn",
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "service_arn"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore: []string{
					"wait_for_steady_state",
					"current_deployment",
				},
			},
			{
				Config: testAccExpressGatewayServiceConfig_cpuArchitecture(rName, string(awstypes.ExpressCpuArchitectureX8664)),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cpu_architecture"), tfknownvalue.StringExact(awstypes.ExpressCpuArchitectureX8664)),
				},
			},
		},
	})
}

func TestAccECSExpressGatewayService_waitForSteadyState(t *testing.T) {
	acctest.Skip(t, "Times out when running with full suite")
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_basic(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					resource.TestCheckResourceAttr(resourceName, "wait_for_steady_state", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.image", "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"),
				),
			},
			{
				Config: testAccExpressGatewayServiceConfig_updated(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.image", "public.ecr.aws/nginx/nginx:latest"),
				),
			},
		},
	})
}

func TestAccECSExpressGatewayService_networkConfiguration(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service1 awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_networkConfiguration(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service1),
					resource.TestCheckResourceAttr(resourceName, "network_configuration.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "network_configuration.0.subnets.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "network_configuration.0.security_groups.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "network_configuration.0.subnets.0"),
					resource.TestCheckResourceAttrSet(resourceName, "network_configuration.0.subnets.1"),
					resource.TestCheckResourceAttrSet(resourceName, "network_configuration.0.security_groups.0"),
					// Verify additional attributes are set correctly
					resource.TestCheckResourceAttr(resourceName, names.AttrServiceName, rName+"-service"),
					resource.TestCheckResourceAttr(resourceName, "cpu", "512"),
					resource.TestCheckResourceAttr(resourceName, "memory", "1024"),
					resource.TestCheckResourceAttr(resourceName, "health_check_path", "/"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.container_port", "80"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.0.name", "ENV"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.0.value", "test"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.aws_logs_configuration.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "primary_container.0.aws_logs_configuration.0.log_group"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.aws_logs_configuration.0.log_stream_prefix", "test"),
				),
			},
		},
	})
}

func TestAccECSExpressGatewayService_checkIdempotency(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_basic(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &awstypes.ECSExpressGatewayService{}),
				),
			},
			{
				Config:      testAccExpressGatewayServiceConfig_duplicate(rName),
				ExpectError: regexache.MustCompile("Express Gateway Service .* already exists in cluster"),
			},
		},
	})
}

func TestExpressGatewayServiceClusterPlanModifiers(t *testing.T) {
	t.Parallel()

	const (
		arnA             = "arn:aws:ecs:us-west-2:123456789012:cluster/a" //lintignore:AWSAT003,AWSAT005
		arnB             = "arn:aws:ecs:us-west-2:123456789012:cluster/b" //lintignore:AWSAT003,AWSAT005
		arnAOtherAccount = "arn:aws:ecs:us-west-2:210987654321:cluster/a" //lintignore:AWSAT003,AWSAT005
	)

	testCases := map[string]struct {
		state       types.String
		config      types.String
		wantReplace bool
	}{
		"same name":                {state: types.StringValue("a"), config: types.StringValue("a")},
		"different name":           {state: types.StringValue("a"), config: types.StringValue("b"), wantReplace: true},
		"name to ARN, same":        {state: types.StringValue("a"), config: types.StringValue(arnA)},
		"name to ARN, different":   {state: types.StringValue("a"), config: types.StringValue(arnB), wantReplace: true},
		"ARN to name, same":        {state: types.StringValue(arnA), config: types.StringValue("a")},
		"ARN to name, different":   {state: types.StringValue(arnA), config: types.StringValue("b"), wantReplace: true},
		"different ARN":            {state: types.StringValue(arnA), config: types.StringValue(arnB), wantReplace: true},
		"same name, other account": {state: types.StringValue(arnA), config: types.StringValue(arnAOtherAccount), wantReplace: true},
		"not configured":           {state: types.StringValue("a"), config: types.StringNull()},
		"configured but not known": {state: types.StringValue("a"), config: types.StringUnknown(), wantReplace: true},
	}

	ctx := t.Context()
	r, err := tfecs.ResourceExpressGatewayService(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var schemaResp fwresource.SchemaResponse
	r.Schema(ctx, fwresource.SchemaRequest{}, &schemaResp)
	attr, ok := schemaResp.Schema.Attributes["cluster"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("unexpected cluster attribute type: %T", schemaResp.Schema.Attributes["cluster"])
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			// Any non-null value marks the operation as an update.
			raw := tftypes.NewValue(tftypes.String, "update")
			plan := testCase.config
			if plan.IsNull() {
				// Terraform plans unknown for computed attributes that aren't configured.
				plan = types.StringUnknown()
			}
			req := planmodifier.StringRequest{
				ConfigValue: testCase.config,
				Plan:        tfsdk.Plan{Raw: raw},
				PlanValue:   plan,
				State:       tfsdk.State{Raw: raw},
				StateValue:  testCase.state,
			}

			var replace bool
			for _, m := range attr.PlanModifiers {
				resp := planmodifier.StringResponse{PlanValue: req.PlanValue}
				m.PlanModifyString(ctx, req, &resp)
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
				}
				req.PlanValue = resp.PlanValue
				replace = replace || resp.RequiresReplace
			}

			if got, want := replace, testCase.wantReplace; got != want {
				t.Errorf("requires replace = %t, want %t", got, want)
			}
		})
	}
}

// See https://github.com/hashicorp/terraform-provider-aws/issues/47280.
func TestAccECSExpressGatewayService_clusterForceNew(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"
	clusterResourceName := "aws_ecs_cluster.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_cluster(rName, rName+"-1", names.AttrName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					resource.TestCheckResourceAttr(resourceName, "cluster", rName+"-1"),
				),
			},
			{
				// Same cluster, identified by ARN.
				Config: testAccExpressGatewayServiceConfig_cluster(rName, rName+"-1", names.AttrARN),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					resource.TestCheckResourceAttrPair(resourceName, "cluster", clusterResourceName, names.AttrARN),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			{
				Config: testAccExpressGatewayServiceConfig_cluster(rName, rName+"-2", names.AttrName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					resource.TestCheckResourceAttr(resourceName, "cluster", rName+"-2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
			},
		},
	})
}

// TestAccECSExpressGatewayService_environmentVariableOrdering verifies that
// non-alphabetical environment variables don't cause inconsistent apply errors.
// See: https://github.com/hashicorp/terraform-provider-aws/issues/45792
func TestAccECSExpressGatewayService_environmentVariableOrdering(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// Create with env vars in non-alphabetical order.
				Config: testAccExpressGatewayServiceConfig_environmentVariableOrdering(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.0.name", "ZULU"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.0.value", "third"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.1.name", "BETA"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.1.value", "second"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.2.name", "ALPHA"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.2.value", "first"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			// Re-apply same config to verify no diff.
			{
				Config: testAccExpressGatewayServiceConfig_environmentVariableOrdering(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			// Import (env var ordering may differ due to alphabetical default).
			{
				ResourceName:                         resourceName,
				ImportStateVerifyIdentifierAttribute: "service_arn",
				ImportStateIdFunc:                    acctest.AttrImportStateIdFunc(resourceName, "service_arn"),
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore: []string{
					"wait_for_steady_state",
					"current_deployment",
					// Import uses alphabetical ordering (no prior state to preserve).
					"primary_container.0.environment.0.name",
					"primary_container.0.environment.0.value",
					"primary_container.0.environment.1.name",
					"primary_container.0.environment.1.value",
					"primary_container.0.environment.2.name",
					"primary_container.0.environment.2.value",
					"ingress_paths.0.endpoint",
					"network_configuration.0.security_groups.#",
					"network_configuration.0.security_groups.0",
				},
			},
			{
				// Update env vars.
				Config: testAccExpressGatewayServiceConfig_environmentVariableUpdated(rName),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.0.name", "ZULU"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.0.value", "third"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.1.name", "GAMMA"),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.environment.1.value", "fourth"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
			// Re-apply updated config to verify no diff.
			{
				Config: testAccExpressGatewayServiceConfig_environmentVariableUpdated(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccECSExpressGatewayService_recreateAfterDeleting(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service1, service2 awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			// Step 1: Initial creation
			{
				Config: testAccExpressGatewayServiceConfig_basic(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service1),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.image", "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"),
				),
			},
			// Step 2: Remove Service
			{
				Config: testAccExpressGatewayServiceConfig_base(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceNotInState(ctx, t, resourceName),
				),
			},
			// Step 3: Re-Create Service with same name
			{
				Config: testAccExpressGatewayServiceConfig_basic(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service2),
					resource.TestCheckResourceAttr(resourceName, "primary_container.0.image", "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"),
				),
			},
		},
	})
}

// TestAccECSExpressGatewayService_inactiveServiceDoesNotBlockCreate verifies that
// an INACTIVE service returned by DescribeServices does not block recreation.
// Regression test for https://github.com/hashicorp/terraform-provider-aws/issues/47438
func TestAccECSExpressGatewayService_inactiveServiceDoesNotBlockCreate(t *testing.T) {
	ctx := acctest.Context(t)
	if testing.Short() {
		t.Skip("skipping long-running test in short mode")
	}

	var service1, service2 awstypes.ECSExpressGatewayService
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)
	resourceName := "aws_ecs_express_gateway_service.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.ECSEndpointID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.ECSServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckExpressGatewayServiceDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccExpressGatewayServiceConfig_named(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service1),
				),
			},
			{
				Config: testAccExpressGatewayServiceConfig_base(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceNotInState(ctx, t, resourceName),
					testAccCheckServiceInactiveViaDescribeServices(ctx, t, rName, "default"),
				),
			},
			{
				Config: testAccExpressGatewayServiceConfig_named(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExpressGatewayServiceExists(ctx, t, resourceName, &service2),
				),
			},
		},
	})
}

func testAccCheckServiceInactiveViaDescribeServices(ctx context.Context, t *testing.T, serviceName, cluster string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ECSClient(ctx)

		svc, err := tfecs.FindServiceNoTagsByTwoPartKey(ctx, conn, serviceName, cluster)
		if err != nil {
			t.Logf("Service %s not found via DescribeServices (may have been fully removed): %s", serviceName, err)
			return nil
		}

		status := aws.ToString(svc.Status)
		if status != "INACTIVE" {
			return fmt.Errorf("expected service %s to be INACTIVE via DescribeServices, got %s", serviceName, status)
		}

		t.Logf("Service %s is INACTIVE but still discoverable via DescribeServices", serviceName)
		return nil
	}
}

func testAccExpressGatewayServiceConfig_named(rName string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), fmt.Sprintf(`
resource "aws_ecs_express_gateway_service" "test" {
  service_name            = %[1]q
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`, rName))
}

func testAccCheckExpressGatewayServiceDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).ECSClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_ecs_express_gateway_service" {
				continue
			}

			output, err := tfecs.FindExpressGatewayServiceByARN(ctx, conn, rs.Primary.Attributes["service_arn"])

			if retry.NotFound(err) {
				return nil
			}

			if err != nil {
				return err
			}

			if string(output.Status.StatusCode) == string(awstypes.ExpressGatewayServiceStatusCodeInactive) {
				return nil
			}

			return fmt.Errorf("ECS Express Gateway Service %s still exists", rs.Primary.Attributes["service_arn"])
		}

		return nil
	}
}

func testAccCheckExpressGatewayServiceExists(ctx context.Context, t *testing.T, n string, v *awstypes.ECSExpressGatewayService) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).ECSClient(ctx)

		output, err := tfecs.FindExpressGatewayServiceByARN(ctx, conn, rs.Primary.Attributes["service_arn"])

		if err != nil {
			return err
		}

		*v = *output

		return nil
	}
}

func testAccCheckExpressGatewayServiceNotInState(_ context.Context, _ *testing.T, n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if ok {
			return fmt.Errorf("ECS Express Gateway Service %q found", rs.Primary.Attributes["service_arn"])
		}

		return nil
	}
}

func testAccExpressGatewayServiceConfig_base(rName string, waitForSteadyState bool) string {
	config := fmt.Sprintf(`
data "aws_partition" "current" {}

data "aws_vpc" "default" {
  default = true
}

data "aws_subnets" "default" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.default.id]
  }
}

data "aws_security_group" "default" {
  filter {
    name   = "vpc-id"
    values = [data.aws_vpc.default.id]
  }
  filter {
    name   = "group-name"
    values = ["default"]
  }
}

resource "aws_iam_role" "execution" {
  name               = "%[1]s-execution"
  assume_role_policy = <<POLICY
{
  "Version": "2008-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ecs-tasks.amazonaws.com"
        ]
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
POLICY
}

resource "aws_iam_role_policy_attachment" "execution" {
  role       = aws_iam_role.execution.name
  policy_arn = data.aws_iam_policy.AmazonECSTaskExecutionRolePolicy.arn
}

data "aws_iam_policy" "AmazonECSTaskExecutionRolePolicy" {
  name = "AmazonECSTaskExecutionRolePolicy"
}

resource "aws_iam_role_policy" "execution_logs" {
  name = "CreateLogGroupPolicy"
  role = aws_iam_role.execution.id
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Allow"
      Action   = "logs:CreateLogGroup"
      Resource = "*"
    }]
  })
}

resource "aws_iam_role" "infrastructure" {
  name               = "%[1]s-infra"
  assume_role_policy = <<POLICY
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": [
          "ecs.amazonaws.com"
        ]
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
POLICY
}
`, rName)

	// Many of the permissions in `AmazonECSInfrastructureRoleforExpressGatewayServices` are
	// gated on the condition key "aws:ResourceTag/AmazonECSManaged = true".
	// If we are not waiting for steady state, the resource may be deleted before those tags are applied,
	// causing permission errors in teardown.
	if waitForSteadyState {
		return acctest.ConfigCompose(config, `
resource "aws_iam_role_policy_attachment" "infrastructure" {
  role       = aws_iam_role.infrastructure.name
  policy_arn = data.aws_iam_policy.AmazonECSInfrastructureRoleforExpressGatewayServices.arn
}

data "aws_iam_policy" "AmazonECSInfrastructureRoleforExpressGatewayServices" {
  name = "AmazonECSInfrastructureRoleforExpressGatewayServices"
}
`)
	} else {
		return acctest.ConfigCompose(config, `
resource "aws_iam_role_policy_attachment" "infrastructure" {
  role       = aws_iam_role.infrastructure.name
  policy_arn = data.aws_iam_policy.AdministratorAccess.arn
}

data "aws_iam_policy" "AdministratorAccess" {
  name = "AdministratorAccess"
}
`)
	}
}

func testAccExpressGatewayServiceConfig_basic(rName string, waitForSteadyState bool) string {
	waitForSteadyStateConfig := ""
	if waitForSteadyState {
		waitForSteadyStateConfig = "wait_for_steady_state = true"
	}

	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, waitForSteadyState), fmt.Sprintf(`
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn
  %[2]s

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`, rName, waitForSteadyStateConfig))
}

func testAccExpressGatewayServiceConfig_updated(rName string, waitForSteadyState bool) string {
	waitForSteadyStateConfig := ""
	if waitForSteadyState {
		waitForSteadyStateConfig = "wait_for_steady_state = true"
	}

	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, waitForSteadyState), fmt.Sprintf(`
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn
  %[2]s

  primary_container {
    image = "public.ecr.aws/nginx/nginx:latest"
  }

  scaling_target {
    min_task_count            = 0
    max_task_count            = 1
    auto_scaling_metric       = "AVERAGE_CPU"
    auto_scaling_target_value = 60
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`, rName, waitForSteadyStateConfig))
}

func testAccExpressGatewayServiceConfig_cpuArchitecture(rName, cpuArchitecture string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), fmt.Sprintf(`
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn
  cpu_architecture        = %[2]q

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`, rName, cpuArchitecture))
}

func testAccExpressGatewayServiceConfig_tags1(rName, tagKey1, tagValue1 string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), fmt.Sprintf(`
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  tags = {
    %[2]q = %[3]q
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`, rName, tagKey1, tagValue1))
}

func testAccExpressGatewayServiceConfig_tags2(rName, tagKey1, tagValue1, tagKey2, tagValue2 string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), fmt.Sprintf(`
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  tags = {
    %[2]q = %[3]q
    %[4]q = %[5]q
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`, rName, tagKey1, tagValue1, tagKey2, tagValue2))
}

func testAccExpressGatewayServiceConfig_networkConfiguration(rName string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), fmt.Sprintf(`
data "aws_availability_zones" "available" {
  state = "available"
}

resource "aws_vpc" "test" {
  cidr_block           = "10.0.0.0/16"
  enable_dns_hostnames = true
  enable_dns_support   = true
  tags = {
    Name = "%[1]s-vpc"
  }
}

resource "aws_subnet" "test_subnet1" {
  vpc_id                  = aws_vpc.test.id
  cidr_block              = "10.0.1.0/24"
  availability_zone       = data.aws_availability_zones.available.names[0]
  map_public_ip_on_launch = false
  tags = {
    Name = "%[1]s-subnet-1"
  }
}

resource "aws_subnet" "test_subnet2" {
  vpc_id                  = aws_vpc.test.id
  cidr_block              = "10.0.2.0/24"
  availability_zone       = data.aws_availability_zones.available.names[1]
  map_public_ip_on_launch = false
  tags = {
    Name = "%[1]s-subnet-2"
  }
}

resource "aws_security_group" "test" {
  name        = "%[1]s-sg"
  description = "Security group for ECS Express Gateway Service test"
  vpc_id      = aws_vpc.test.id
  tags = {
    Name = "%[1]s-sg"
  }
}

resource "aws_cloudwatch_log_group" "test" {
  name              = "/ecs/%[1]s-log-group"
  retention_in_days = 30
}

resource "aws_iam_role" "task_role" {
  name = "%[1]s-task-role"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Service = "ecs-tasks.amazonaws.com"
        }
        Action = "sts:AssumeRole"
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "task_role" {
  role       = aws_iam_role.task_role.name
  policy_arn = "arn:${data.aws_partition.current.partition}:iam::aws:policy/CloudWatchFullAccess"
}

resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn
  service_name            = "%[1]s-service"
  cluster                 = "default"
  cpu                     = "512"
  memory                  = "1024"
  task_role_arn           = aws_iam_role.task_role.arn
  health_check_path       = "/"

  primary_container {
    image          = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
    container_port = 80
    command        = ["CMD-SHELL"]

    environment {
      name  = "ENV"
      value = "test"
    }

    aws_logs_configuration {
      log_group         = aws_cloudwatch_log_group.test.name
      log_stream_prefix = "test"
    }
  }

  network_configuration {
    subnets         = [aws_subnet.test_subnet1.id, aws_subnet.test_subnet2.id]
    security_groups = [aws_security_group.test.id]
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
    aws_iam_role_policy_attachment.task_role,
  ]
}
`, rName))
}

func testAccExpressGatewayServiceConfig_duplicate(rName string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), `
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}

resource "aws_ecs_express_gateway_service" "duplicate" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn
  service_name            = aws_ecs_express_gateway_service.test.service_name

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  depends_on = [
    aws_ecs_express_gateway_service.test
  ]
}
`)
}

// testAccExpressGatewayServiceConfig_environmentVariableOrdering creates a service
// with env vars in non-alphabetical order.
func testAccExpressGatewayServiceConfig_environmentVariableOrdering(rName string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), `
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"

    environment {
      name  = "ZULU"
      value = "third"
    }

    environment {
      name  = "BETA"
      value = "second"
    }

    environment {
      name  = "ALPHA"
      value = "first"
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`)
}

// testAccExpressGatewayServiceConfig_environmentVariableUpdated creates a service
// with updated env vars to test ordering after add/remove.
func testAccExpressGatewayServiceConfig_environmentVariableUpdated(rName string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), `
resource "aws_ecs_express_gateway_service" "test" {
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"

    environment {
      name  = "ZULU"
      value = "third"
    }

    environment {
      name  = "GAMMA"
      value = "fourth"
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`)
}

func testAccExpressGatewayServiceConfig_cluster(rName, clusterName, clusterAttribute string) string {
	return acctest.ConfigCompose(testAccExpressGatewayServiceConfig_base(rName, false), fmt.Sprintf(`
resource "aws_ecs_cluster" "test" {
  name = %[1]q
}

resource "aws_ecs_express_gateway_service" "test" {
  cluster                 = aws_ecs_cluster.test.%[2]s
  execution_role_arn      = aws_iam_role.execution.arn
  infrastructure_role_arn = aws_iam_role.infrastructure.arn

  primary_container {
    image = "public.ecr.aws/nginx/nginx:1.28-alpine3.21-slim"
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy_attachment.infrastructure,
  ]
}
`, clusterName, clusterAttribute))
}
