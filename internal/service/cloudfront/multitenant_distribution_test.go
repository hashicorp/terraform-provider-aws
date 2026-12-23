// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cloudfront_test

import (
	"context"
	"fmt"
	"maps"
	"testing"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfknownvalue "github.com/hashicorp/terraform-provider-aws/internal/acctest/knownvalue"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfcloudfront "github.com/hashicorp/terraform-provider-aws/internal/service/cloudfront"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// TestFlattenMultiTenantDistributionOriginCustomHeaders checks that flattening two API responses
// gives equal origins exactly when they hold the same custom headers, in any order. CloudFront
// returns an origin's custom headers in any order. Terraform reports "Provider produced
// inconsistent result after apply" when the origin read back differs from the planned one.
func TestFlattenMultiTenantDistributionOriginCustomHeaders(t *testing.T) {
	t.Parallel()

	header1 := awstypes.OriginCustomHeader{
		HeaderName:  aws.String("X-Header-1"),
		HeaderValue: aws.String("value-1"),
	}
	header2 := awstypes.OriginCustomHeader{
		HeaderName:  aws.String("X-Header-2"),
		HeaderValue: aws.String("value-2"),
	}
	header2Changed := awstypes.OriginCustomHeader{
		HeaderName:  aws.String("X-Header-2"),
		HeaderValue: aws.String("value-2-changed"),
	}

	testCases := []struct {
		TestName  string
		First     []awstypes.OriginCustomHeader
		Second    []awstypes.OriginCustomHeader
		WantEqual bool
	}{
		{
			TestName:  "no headers",
			First:     []awstypes.OriginCustomHeader{},
			Second:    []awstypes.OriginCustomHeader{},
			WantEqual: true,
		},
		{
			TestName:  "same order",
			First:     []awstypes.OriginCustomHeader{header1, header2},
			Second:    []awstypes.OriginCustomHeader{header1, header2},
			WantEqual: true,
		},
		{
			TestName:  "reversed order",
			First:     []awstypes.OriginCustomHeader{header1, header2},
			Second:    []awstypes.OriginCustomHeader{header2, header1},
			WantEqual: true,
		},
		{
			TestName:  "changed value",
			First:     []awstypes.OriginCustomHeader{header1, header2},
			Second:    []awstypes.OriginCustomHeader{header1, header2Changed},
			WantEqual: false,
		},
		{
			TestName:  "missing header",
			First:     []awstypes.OriginCustomHeader{header1, header2},
			Second:    []awstypes.OriginCustomHeader{header1},
			WantEqual: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.TestName, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			first := testFlattenMultiTenantDistributionOriginCustomHeaders(ctx, t, testCase.First)
			second := testFlattenMultiTenantDistributionOriginCustomHeaders(ctx, t, testCase.Second)

			origins, diags := first.Origin.ToSlice(ctx)
			if diags.HasError() {
				t.Fatalf("Origin.ToSlice: %v", diags)
			}
			if got, want := len(origins), 1; got != want {
				t.Fatalf("origins = %d, want %d", got, want)
			}
			if got, want := origins[0].CustomHeader.Length(fwtypes.CollectionLengthUnhandledAsZero), len(testCase.First); got != want {
				t.Fatalf("custom headers = %d, want %d", got, want)
			}

			if got, want := first.Origin.Equal(second.Origin), testCase.WantEqual; got != want {
				t.Errorf("origins equal = %t, want %t", got, want)
			}
		})
	}
}

// TestExpandMultiTenantDistributionOriginCustomHeaders checks that custom headers read from the API
// expand back into the same API request, with a quantity that matches the items. CloudFront
// rejects a request whose CustomHeaders.Quantity differs from the number of items.
func TestExpandMultiTenantDistributionOriginCustomHeaders(t *testing.T) {
	t.Parallel()

	header1 := awstypes.OriginCustomHeader{
		HeaderName:  aws.String("X-Header-1"),
		HeaderValue: aws.String("value-1"),
	}
	header2 := awstypes.OriginCustomHeader{
		HeaderName:  aws.String("X-Header-2"),
		HeaderValue: aws.String("value-2"),
	}

	testCases := []struct {
		TestName string
		Headers  []awstypes.OriginCustomHeader
	}{
		{
			TestName: "no headers",
			Headers:  []awstypes.OriginCustomHeader{},
		},
		{
			TestName: "one header",
			Headers:  []awstypes.OriginCustomHeader{header1},
		},
		{
			TestName: "two headers",
			Headers:  []awstypes.OriginCustomHeader{header1, header2},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.TestName, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			model := testFlattenMultiTenantDistributionOriginCustomHeaders(ctx, t, testCase.Headers)

			var config awstypes.DistributionConfig
			if diags := fwflex.Expand(ctx, model, &config); diags.HasError() {
				t.Fatalf("Expand: %v", diags)
			}

			if config.Origins == nil {
				t.Fatal("Origins = nil")
			}
			if got, want := len(config.Origins.Items), 1; got != want {
				t.Fatalf("origins = %d, want %d", got, want)
			}
			customHeaders := config.Origins.Items[0].CustomHeaders
			if customHeaders == nil {
				t.Fatal("CustomHeaders = nil")
			}
			if got, want := aws.ToInt32(customHeaders.Quantity), int32(len(testCase.Headers)); got != want {
				t.Errorf("CustomHeaders.Quantity = %d, want %d", got, want)
			}

			got := map[string]string{}
			for _, header := range customHeaders.Items {
				got[aws.ToString(header.HeaderName)] = aws.ToString(header.HeaderValue)
			}
			want := map[string]string{}
			for _, header := range testCase.Headers {
				want[aws.ToString(header.HeaderName)] = aws.ToString(header.HeaderValue)
			}
			if !maps.Equal(got, want) {
				t.Errorf("custom headers = %v, want %v", got, want)
			}
		})
	}
}

// testFlattenMultiTenantDistributionOriginCustomHeaders flattens a distribution config holding one
// origin with the given custom headers, laid out as the CloudFront API returns it.
func testFlattenMultiTenantDistributionOriginCustomHeaders(ctx context.Context, t *testing.T, headers []awstypes.OriginCustomHeader) tfcloudfront.MultiTenantDistributionResourceModel {
	t.Helper()

	source := awstypes.DistributionConfig{
		Origins: &awstypes.Origins{
			Quantity: aws.Int32(1),
			Items: []awstypes.Origin{
				{
					Id:         aws.String("origin-1"),
					DomainName: aws.String("example.com"),
					CustomHeaders: &awstypes.CustomHeaders{
						Quantity: aws.Int32(int32(len(headers))),
						Items:    headers,
					},
				},
			},
		},
	}

	var target tfcloudfront.MultiTenantDistributionResourceModel
	if diags := fwflex.Flatten(ctx, source, &target); diags.HasError() {
		t.Fatalf("Flatten: %v", diags)
	}

	return target
}

// TestMultiTenantDistributionUpgradeResourceStateCustomHeaderList checks that state written by
// provider 6.75.0, which holds origin.custom_header as a list, reads back as a set holding the
// same headers. It sends that state through UpgradeResourceState and reads the headers from the
// result. Distributions created by 6.75.0 then keep their headers after the provider upgrade.
func TestMultiTenantDistributionUpgradeResourceStateCustomHeaderList(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	const typeName = "aws_cloudfront_multitenant_distribution"

	server, err := acctest.ProtoV5ProviderFactories[acctest.ProviderName]()
	if err != nil {
		t.Fatal(err)
	}

	schemaResp, err := server.GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	schema, ok := schemaResp.ResourceSchemas[typeName]
	if !ok {
		t.Fatalf("no schema for %s", typeName)
	}
	stateType := schema.ValueType()

	resp, err := server.UpgradeResourceState(ctx, &tfprotov5.UpgradeResourceStateRequest{
		TypeName: typeName,
		Version:  schema.Version,
		RawState: &tfprotov5.RawState{JSON: []byte(testAccMultiTenantDistributionStateJSONCustomHeaderList)},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov5.DiagnosticSeverityError {
			t.Fatalf("UpgradeResourceState: %s: %s", d.Summary, d.Detail)
		}
	}

	state, err := resp.UpgradedState.Unmarshal(stateType)
	if err != nil {
		t.Fatal(err)
	}

	var attrs map[string]tftypes.Value
	if err := state.As(&attrs); err != nil {
		t.Fatal(err)
	}
	var origins []tftypes.Value
	if err := attrs["origin"].As(&origins); err != nil {
		t.Fatal(err)
	}
	if got, want := len(origins), 1; got != want {
		t.Fatalf("origins = %d, want %d", got, want)
	}
	var origin map[string]tftypes.Value
	if err := origins[0].As(&origin); err != nil {
		t.Fatal(err)
	}
	if !origin["custom_header"].Type().Is(tftypes.Set{}) {
		t.Fatalf("custom_header type = %s, want a set", origin["custom_header"].Type())
	}
	var headers []tftypes.Value
	if err := origin["custom_header"].As(&headers); err != nil {
		t.Fatal(err)
	}

	got := map[string]string{}
	for _, header := range headers {
		var fields map[string]tftypes.Value
		if err := header.As(&fields); err != nil {
			t.Fatal(err)
		}
		var name, value string
		if err := fields["header_name"].As(&name); err != nil {
			t.Fatal(err)
		}
		if err := fields["header_value"].As(&value); err != nil {
			t.Fatal(err)
		}
		got[name] = value
	}
	want := map[string]string{
		"X-Header-1": "value-1",
		"X-Header-2": "value-2",
	}
	if !maps.Equal(got, want) {
		t.Errorf("custom headers = %v, want %v", got, want)
	}
}

// testAccMultiTenantDistributionStateJSONCustomHeaderList holds an origin with custom headers, laid
// out as provider 6.75.0 writes it to state, with origin.custom_header as a list.
const testAccMultiTenantDistributionStateJSONCustomHeaderList = `{
  "origin": [
    {
      "id": "origin-1",
      "domain_name": "example.com",
      "custom_header": [
        {
          "header_name": "X-Header-1",
          "header_value": "value-1"
        },
        {
          "header_name": "X-Header-2",
          "header_value": "value-2"
        }
      ]
    }
  ]
}`

func TestAccCloudFrontMultiTenantDistribution_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					acctest.CheckResourceAttrGlobalARNFormat(ctx, resourceName, names.AttrARN, "cloudfront", "distribution/{id}"),
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtFalse),
					resource.TestMatchResourceAttr(resourceName, "etag", regexache.MustCompile(`^\S+$`)),
					resource.TestCheckResourceAttr(resourceName, "tenant_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tenant_config.0.parameter_definition.0.definition.0.string_schema.0.required", acctest.CtTrue),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cache_behavior"), knownvalue.ListSizeExact(0)),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("default_cache_behavior"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"allowed_methods": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"items": knownvalue.SetExact([]knownvalue.Check{
										tfknownvalue.StringExact(awstypes.MethodGet),
										tfknownvalue.StringExact(awstypes.MethodHead),
										tfknownvalue.StringExact(awstypes.MethodPost),
										tfknownvalue.StringExact(awstypes.MethodPut),
										tfknownvalue.StringExact(awstypes.MethodPatch),
										tfknownvalue.StringExact(awstypes.MethodOptions),
										tfknownvalue.StringExact(awstypes.MethodDelete),
									}),
									"cached_methods": knownvalue.SetExact([]knownvalue.Check{
										tfknownvalue.StringExact(awstypes.MethodGet),
										tfknownvalue.StringExact(awstypes.MethodHead),
										tfknownvalue.StringExact(awstypes.MethodOptions),
									}),
								}),
							}),
							"cache_policy_id":             knownvalue.StringExact("4135ea2d-6df8-44a3-9df3-4b5a84be39ad"),
							"compress":                    knownvalue.Bool(false),
							"field_level_encryption_id":   knownvalue.StringExact(""),
							"function_association":        knownvalue.SetSizeExact(0),
							"lambda_function_association": knownvalue.SetSizeExact(0),
							"origin_request_policy_id":    knownvalue.Null(),
							"realtime_log_config_arn":     knownvalue.Null(),
							"response_headers_policy_id":  knownvalue.Null(),
							"target_origin_id":            knownvalue.StringExact("example"),
							"trusted_key_groups":          knownvalue.ListSizeExact(0),
							"viewer_protocol_policy":      knownvalue.StringExact("redirect-to-https"),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("origin"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectExact(map[string]knownvalue.Check{
							"connection_attempts": knownvalue.Int32Exact(tfcloudfront.DefaultConnectionAttempts),
							"connection_timeout":  knownvalue.Int32Exact(tfcloudfront.DefaultConnectionTimeout),
							"custom_header":       knownvalue.SetSizeExact(0),
							"custom_origin_config": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"http_port":                knownvalue.Int32Exact(80),
									"https_port":               knownvalue.Int32Exact(443),
									names.AttrIPAddressType:    knownvalue.Null(),
									"origin_keepalive_timeout": knownvalue.Int32Exact(tfcloudfront.DefaultOriginKeepaliveTimeout),
									"origin_mtls_config":       knownvalue.ListSizeExact(0),
									"origin_read_timeout":      knownvalue.Int32Exact(tfcloudfront.DefaultOriginReadTimeout),
									"origin_protocol_policy":   tfknownvalue.StringExact(awstypes.OriginProtocolPolicyHttpsOnly),
									"origin_ssl_protocols": knownvalue.SetExact([]knownvalue.Check{
										tfknownvalue.StringExact(awstypes.SslProtocolTLSv12),
									}),
								}),
							}),
							names.AttrDomainName:          knownvalue.StringExact("example.com"),
							names.AttrID:                  knownvalue.StringExact("example"),
							"origin_access_control_id":    knownvalue.Null(),
							"origin_path":                 knownvalue.Null(),
							"origin_shield":               knownvalue.ListSizeExact(0),
							"response_completion_timeout": knownvalue.Null(),
							"vpc_origin_config":           knownvalue.ListSizeExact(0),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("web_acl_id"), knownvalue.Null()),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccCloudFrontMultiTenantDistribution_disappears(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					acctest.CheckFrameworkResourceDisappears(ctx, t, tfcloudfront.ResourceMultiTenantDistribution, resourceName),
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

func TestAccCloudFrontMultiTenantDistribution_comprehensive(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_comprehensive(rName, "Comprehensive multi-tenant distribution test", "index.html", false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "Comprehensive multi-tenant distribution test"),
					resource.TestCheckResourceAttr(resourceName, "default_root_object", "index.html"),
					resource.TestCheckResourceAttr(resourceName, "http_version", "http2"),

					// Check connection_mode is computed
					resource.TestCheckResourceAttrSet(resourceName, "connection_mode"),

					// Check multiple origins
					resource.TestCheckResourceAttr(resourceName, "origin.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.id", "custom-origin"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.domain_name", "example.com"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.origin_path", "/api"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_header.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "origin.0.custom_header.*", map[string]string{
						"header_name":  "X-Custom-Header",
						"header_value": "test-value",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "origin.0.custom_header.*", map[string]string{
						"header_name":  "X-Another-Header",
						"header_value": "another-value",
					}),

					// Check ResponseCompletionTimeout is enabled with value set
					resource.TestCheckResourceAttr(resourceName, "origin.0.response_completion_timeout", "30"),

					// Check cache behaviors
					resource.TestCheckResourceAttr(resourceName, "cache_behavior.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "cache_behavior.0.path_pattern", "/api/*"),
					resource.TestCheckResourceAttr(resourceName, "cache_behavior.0.target_origin_id", "custom-origin"),
					resource.TestCheckResourceAttr(resourceName, "cache_behavior.0.compress", acctest.CtFalse),

					// Check custom error responses
					resource.TestCheckResourceAttr(resourceName, "custom_error_response.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "custom_error_response.0.error_code", "404"),
					resource.TestCheckResourceAttr(resourceName, "custom_error_response.0.response_code", "200"),
					resource.TestCheckResourceAttr(resourceName, "custom_error_response.0.response_page_path", "/404.html"),

					// Check tags
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "2"),
					resource.TestCheckResourceAttr(resourceName, "tags.Environment", "test"),
					resource.TestCheckResourceAttr(resourceName, "tags.Name", rName),

					// Check tenant config with single parameter
					resource.TestCheckResourceAttr(resourceName, "tenant_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tenant_config.0.parameter_definition.#", "1"),
				),
			},
			{
				Config: testAccMultiTenantDistributionConfig_comprehensive(rName, "Updated comprehensive test", "updated.html", true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "Updated comprehensive test"),
					resource.TestCheckResourceAttr(resourceName, "default_root_object", "updated.html"),
					resource.TestCheckResourceAttr(resourceName, "cache_behavior.0.compress", acctest.CtTrue),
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

func TestAccCloudFrontMultiTenantDistribution_CustomOrigin_basic(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_CustomOrigin_basic(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("origin"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"custom_origin_config": knownvalue.ListExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"http_port":                knownvalue.Int32Exact(80),
									"https_port":               knownvalue.Int32Exact(443),
									names.AttrIPAddressType:    knownvalue.Null(),
									"origin_keepalive_timeout": knownvalue.Int32Exact(tfcloudfront.DefaultOriginKeepaliveTimeout),
									"origin_mtls_config":       knownvalue.ListSizeExact(0),
									"origin_read_timeout":      knownvalue.Int32Exact(tfcloudfront.DefaultOriginReadTimeout),
									"origin_protocol_policy":   tfknownvalue.StringExact(awstypes.OriginProtocolPolicyHttpsOnly),
									"origin_ssl_protocols": knownvalue.SetExact([]knownvalue.Check{
										tfknownvalue.StringExact(awstypes.SslProtocolTLSv12),
									}),
								}),
							}),
						}),
					})),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("web_acl_id"), knownvalue.Null()),
				},
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccCloudFrontMultiTenantDistribution_s3OriginWithOAC(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_s3OriginWithOAC(rName),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "origin.#", "1"),
					resource.TestCheckResourceAttrSet(resourceName, "origin.0.origin_access_control_id"),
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

// Ref: https://github.com/hashicorp/terraform-provider-aws/issues/46302
func TestAccCloudFrontMultiTenantDistribution_customErrorResponseWithoutResponsePagePath(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_customErrorResponseWithoutResponsePagePath(),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, "tenant_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "tenant_config.0.parameter_definition.0.definition.0.string_schema.0.required", acctest.CtTrue),
					resource.TestCheckResourceAttr(resourceName, "custom_error_response.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "custom_error_response.0.error_code", "404"),
					resource.TestCheckNoResourceAttr(resourceName, "custom_error_response.0.response_code"),
					resource.TestCheckNoResourceAttr(resourceName, "custom_error_response.0.response_page_path"),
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

func TestAccCloudFrontMultiTenantDistribution_Tags_concurrentUpdate(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_tags_concurrentUpdate("initial comment", acctest.CtKey1, acctest.CtValue1),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "initial comment"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1),
				),
			},
			{
				Config: testAccMultiTenantDistributionConfig_tags_concurrentUpdate("updated comment", acctest.CtKey1, acctest.CtValue1Updated),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "updated comment"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsPercent, "1"),
					resource.TestCheckResourceAttr(resourceName, acctest.CtTagsKey1, acctest.CtValue1Updated),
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

func TestAccCloudFrontMultiTenantDistribution_originMtlsConfig(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	certificateResourceName := "aws_acm_certificate.test"
	certificateResourceName2 := "aws_acm_certificate.test2"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_originMtlsConfig(t, rName, 0),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, "origin.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_origin_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_origin_config.0.origin_mtls_config.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "origin.0.custom_origin_config.0.origin_mtls_config.0.client_certificate_arn", certificateResourceName, names.AttrARN),
				),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccMultiTenantDistributionConfig_originMtlsConfig(t, rName, 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, "origin.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_origin_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_origin_config.0.origin_mtls_config.#", "1"),
					resource.TestCheckResourceAttrPair(resourceName, "origin.0.custom_origin_config.0.origin_mtls_config.0.client_certificate_arn", certificateResourceName2, names.AttrARN),
				),
			},
		},
	})
}

// Ref: https://github.com/hashicorp/terraform-provider-aws/issues/46045
func TestAccCloudFrontMultiTenantDistribution_originSwapOrder(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_originOrder(false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, "origin.#", "2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_originOrder(true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, "origin.#", "2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_originOrder(false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, "origin.#", "2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

// TestAccCloudFrontMultiTenantDistribution_customHeaderSwapOrder checks that swapping the order of an
// origin's custom_header blocks plans no changes. It also checks that the plan after creating the
// distribution is empty whatever order CloudFront returns the headers in.
func TestAccCloudFrontMultiTenantDistribution_customHeaderSwapOrder(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccConfigMultiTenantDistribution_customHeaders(testAccMultiTenantDistributionCustomHeader1 + testAccMultiTenantDistributionCustomHeader2),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_header.#", "2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				Config: testAccConfigMultiTenantDistribution_customHeaders(testAccMultiTenantDistributionCustomHeader2 + testAccMultiTenantDistributionCustomHeader1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_header.#", "2"),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

// TestAccCloudFrontMultiTenantDistribution_customHeaderUpgradeFromList checks that a distribution
// created by provider 6.75.0, which holds custom_header as a list, plans no changes after
// upgrading to this provider.
func TestAccCloudFrontMultiTenantDistribution_customHeaderUpgradeFromList(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:     func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:   acctest.ErrorCheck(t, names.CloudFrontServiceID),
		CheckDestroy: testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				// A single header, so 6.75.0 reads it back in the planned order and its apply succeeds.
				ExternalProviders: map[string]resource.ExternalProvider{
					"aws": {
						Source:            "hashicorp/aws",
						VersionConstraint: "6.75.0",
					},
				},
				Config: testAccConfigMultiTenantDistribution_customHeaders(testAccMultiTenantDistributionCustomHeader1),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
			},
			{
				ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
				Config:                   testAccConfigMultiTenantDistribution_customHeaders(testAccMultiTenantDistributionCustomHeader1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "origin.0.custom_header.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(resourceName, "origin.0.custom_header.*", map[string]string{
						"header_name":  "X-Header-1",
						"header_value": "value-1",
					}),
				),
			},
		},
	})
}

func TestAccCloudFrontMultiTenantDistribution_updateCommentHTTPVersionAndDefaultRootObject(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_updateCommentHTTPVersionAndDefaultRootObject("Initial comment", "http1.1", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "Initial comment"),
					resource.TestCheckResourceAttr(resourceName, "http_version", "http1.1"),
				),
			},
			{
				Config: testAccMultiTenantDistributionConfig_updateCommentHTTPVersionAndDefaultRootObject("Updated comment", "http2", "updated.html"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
					resource.TestCheckResourceAttr(resourceName, names.AttrEnabled, acctest.CtFalse),
					resource.TestCheckResourceAttr(resourceName, names.AttrComment, "Updated comment"),
					resource.TestCheckResourceAttr(resourceName, "http_version", "http2"),
					resource.TestCheckResourceAttr(resourceName, "default_root_object", "updated.html"),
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

func TestAccCloudFrontMultiTenantDistribution_DefaultCacheBehavior_functionAssociationSwapBlocks(t *testing.T) {
	// Ref: https://github.com/hashicorp/terraform-provider-aws/issues/46377

	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_functionAssociation(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("default_cache_behavior"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"function_association": knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerRequest),
									names.AttrFunctionARN: tfknownvalue.GlobalARNExact("cloudfront", "function/viewer-request-"+rName),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerResponse),
									names.AttrFunctionARN: tfknownvalue.GlobalARNExact("cloudfront", "function/viewer-response-"+rName),
								}),
							}),
						}),
					})),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_functionAssociation(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

// Verifies update of other attributes when function assocaitations are configured
func TestAccCloudFrontMultiTenantDistribution_DefaultCacheBehavior_functionAssociation_updateComment(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	defaultCacheBehaviorNoChange := statecheck.CompareValue(compare.ValuesSame())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_functionAssociation_updateComment(rName, "original"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("original")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("default_cache_behavior"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"function_association": knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerRequest),
									names.AttrFunctionARN: tfknownvalue.GlobalARNExact("cloudfront", "function/viewer-request-"+rName),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerResponse),
									names.AttrFunctionARN: tfknownvalue.GlobalARNExact("cloudfront", "function/viewer-response-"+rName),
								}),
							}),
						}),
					})),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("default_cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_functionAssociation_updateComment(rName, "updated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("updated")),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("default_cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func TestAccCloudFrontMultiTenantDistribution_DefaultCacheBehavior_lambdaFunctionAssociationSwapBlocks(t *testing.T) {
	// Ref: https://github.com/hashicorp/terraform-provider-aws/issues/46377

	// This test requires creating Lambda@Edge functions which may hang around for hours after distribution
	// if they're destroyed at all, requiring sweeping.
	_ = acctest.SkipIfEnvVarNotSet(t, "CLOUDFRONT_LAMBDA_EDGE_TEST")

	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID)
			acctest.PreCheckPartition(t, endpoints.AwsPartitionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_lambdaFunctionAssociation(rName, false),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("default_cache_behavior"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"lambda_function_association": knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerRequest),
									"include_body":        knownvalue.Bool(true),
									"lambda_function_arn": tfknownvalue.RegionalARNRegexpRegion("lambda", endpoints.UsEast1RegionID, regexache.MustCompile(`function:viewer-request-`+rName+`:\d+`)),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerResponse),
									"include_body":        knownvalue.Bool(false),
									"lambda_function_arn": tfknownvalue.RegionalARNRegexpRegion("lambda", endpoints.UsEast1RegionID, regexache.MustCompile(`function:viewer-response-`+rName+`:\d+`)),
								}),
							}),
						}),
					})),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_lambdaFunctionAssociation(rName, true),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionNoop),
					},
				},
			},
		},
	})
}

// Verifies update of other attributes when lambda function assocaitations are configured
func TestAccCloudFrontMultiTenantDistribution_DefaultCacheBehavior_lambdaFunctionAssociation_updateComment(t *testing.T) {
	// This test requires creating Lambda@Edge functions which may hang around for hours after distribution
	// if they're destroyed at all, requiring sweeping.
	_ = acctest.SkipIfEnvVarNotSet(t, "CLOUDFRONT_LAMBDA_EDGE_TEST")

	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	defaultCacheBehaviorNoChange := statecheck.CompareValue(compare.ValuesSame())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(ctx, t)
			acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID)
			acctest.PreCheckPartition(t, endpoints.AwsPartitionID)
		},
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_lambdaFunctionAssociation_updateComment(rName, "original"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("original")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("default_cache_behavior"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"lambda_function_association": knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerRequest),
									"include_body":        knownvalue.Bool(true),
									"lambda_function_arn": tfknownvalue.RegionalARNRegexpRegion("lambda", endpoints.UsEast1RegionID, regexache.MustCompile(`function:viewer-request-`+rName+`:\d+`)),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerResponse),
									"include_body":        knownvalue.Bool(false),
									"lambda_function_arn": tfknownvalue.RegionalARNRegexpRegion("lambda", endpoints.UsEast1RegionID, regexache.MustCompile(`function:viewer-response-`+rName+`:\d+`)),
								}),
							}),
						}),
					})),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("default_cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_DefaultCacheBehavior_lambdaFunctionAssociation_updateComment(rName, "updated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("updated")),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("default_cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// Verifies update of other attributes when function assocaitations are configured
func TestAccCloudFrontMultiTenantDistribution_CacheBehavior_functionAssociation_updateComment(t *testing.T) {
	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	defaultCacheBehaviorNoChange := statecheck.CompareValue(compare.ValuesSame())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_CacheBehavior_functionAssociation_updateComment(rName, "original"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("original")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cache_behavior"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"function_association": knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerRequest),
									names.AttrFunctionARN: tfknownvalue.GlobalARNExact("cloudfront", "function/viewer-request-"+rName),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerResponse),
									names.AttrFunctionARN: tfknownvalue.GlobalARNExact("cloudfront", "function/viewer-response-"+rName),
								}),
							}),
						}),
					})),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_CacheBehavior_functionAssociation_updateComment(rName, "updated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("updated")),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

// Verifies update of other attributes when lambda function assocaitations are configured
func TestAccCloudFrontMultiTenantDistribution_CacheBehavior_lambdaFunctionAssociation_updateComment(t *testing.T) {
	// This test requires creating Lambda@Edge functions which may hang around for hours after distribution
	// if they're destroyed at all, requiring sweeping.
	_ = acctest.SkipIfEnvVarNotSet(t, "CLOUDFRONT_LAMBDA_EDGE_TEST")

	ctx := acctest.Context(t)
	var distribution awstypes.Distribution
	resourceName := "aws_cloudfront_multitenant_distribution.test"
	rName := acctest.RandomWithPrefix(t, acctest.ResourcePrefix)

	defaultCacheBehaviorNoChange := statecheck.CompareValue(compare.ValuesSame())

	acctest.ParallelTest(ctx, t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(ctx, t); acctest.PreCheckPartitionHasService(t, names.CloudFrontEndpointID) },
		ErrorCheck:               acctest.ErrorCheck(t, names.CloudFrontServiceID),
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckMultiTenantDistributionDestroy(ctx, t),
		Steps: []resource.TestStep{
			{
				Config: testAccMultiTenantDistributionConfig_CacheBehavior_lambdaFunctionAssociation_updateComment(rName, "original"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("original")),
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("cache_behavior"), knownvalue.ListExact([]knownvalue.Check{
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"lambda_function_association": knownvalue.SetExact([]knownvalue.Check{
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerRequest),
									"include_body":        knownvalue.Bool(true),
									"lambda_function_arn": tfknownvalue.RegionalARNRegexpRegion("lambda", endpoints.UsEast1RegionID, regexache.MustCompile(`function:viewer-request-`+rName+`:\d+`)),
								}),
								knownvalue.ObjectExact(map[string]knownvalue.Check{
									"event_type":          tfknownvalue.StringExact(awstypes.EventTypeViewerResponse),
									"include_body":        knownvalue.Bool(false),
									"lambda_function_arn": tfknownvalue.RegionalARNRegexpRegion("lambda", endpoints.UsEast1RegionID, regexache.MustCompile(`function:viewer-response-`+rName+`:\d+`)),
								}),
							}),
						}),
					})),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					},
				},
			},
			{
				Config: testAccMultiTenantDistributionConfig_CacheBehavior_lambdaFunctionAssociation_updateComment(rName, "updated"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckMultiTenantDistributionExists(ctx, t, resourceName, &distribution),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New(names.AttrComment), knownvalue.StringExact("updated")),
					defaultCacheBehaviorNoChange.AddStateValue(resourceName, tfjsonpath.New("cache_behavior")),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate),
					},
				},
			},
		},
	})
}

func testAccCheckMultiTenantDistributionDestroy(ctx context.Context, t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		conn := acctest.ProviderMeta(ctx, t).CloudFrontClient(ctx)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != "aws_cloudfront_multitenant_distribution" {
				continue
			}

			_, err := tfcloudfront.FindDistributionByID(ctx, conn, rs.Primary.ID)

			if retry.NotFound(err) {
				continue
			}

			if err != nil {
				return err
			}

			return fmt.Errorf("CloudFront Multi-tenant Distribution %s still exists", rs.Primary.ID)
		}

		return nil
	}
}

func testAccCheckMultiTenantDistributionExists(ctx context.Context, t *testing.T, n string, v *awstypes.Distribution) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]
		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		conn := acctest.ProviderMeta(ctx, t).CloudFrontClient(ctx)

		output, err := tfcloudfront.FindDistributionByID(ctx, conn, rs.Primary.ID)

		if err != nil {
			return err
		}

		*v = *output.Distribution

		return nil
	}
}

func testAccMultiTenantDistributionConfig_basic() string {
	return `
resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = false
  comment = "Test multi-tenant distribution"

  origin {
    domain_name = "example.com"
    id          = "example"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD", "OPTIONS"]
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }
}
`
}

// testAccMultiTenantDistributionCustomHeader1 is a custom_header block for
// testAccConfigMultiTenantDistribution_customHeaders.
const testAccMultiTenantDistributionCustomHeader1 = `
    custom_header {
      header_name  = "X-Header-1"
      header_value = "value-1"
    }
`

// testAccMultiTenantDistributionCustomHeader2 is a custom_header block with a second header.
const testAccMultiTenantDistributionCustomHeader2 = `
    custom_header {
      header_name  = "X-Header-2"
      header_value = "value-2"
    }
`

// testAccConfigMultiTenantDistribution_customHeaders returns a distribution whose one origin holds
// the given custom_header blocks, so tests can change the headers and their order.
func testAccConfigMultiTenantDistribution_customHeaders(customHeaders string) string {
	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = false
  comment = "Test multi-tenant distribution custom headers"

  origin {
    domain_name = "example.com"
    id          = "example"
%[1]s
    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD", "OPTIONS"]
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }
}
`, customHeaders)
}

func testAccMultiTenantDistributionConfig_comprehensive(rName, comment, defaultRootObject string, compress bool) string {
	return fmt.Sprintf(`
resource "aws_s3_bucket" "test" {
  bucket        = %[1]q
  force_destroy = true
}

resource "aws_cloudfront_origin_access_control" "test" {
  name                              = %[1]q
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled             = false
  comment             = %[2]q
  default_root_object = %[3]q

  origin {
    domain_name                 = "example.com"
    id                          = "custom-origin"
    origin_path                 = "/api"
    response_completion_timeout = 30

    custom_header {
      header_name  = "X-Custom-Header"
      header_value = "test-value"
    }

    custom_header {
      header_name  = "X-Another-Header"
      header_value = "another-value"
    }

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "custom-origin"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }
  }

  # Single cache behavior
  cache_behavior {
    path_pattern           = "/api/*"
    target_origin_id       = "custom-origin"
    viewer_protocol_policy = "https-only"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"
    compress               = %[4]t

    allowed_methods {
      items          = ["GET", "HEAD", "OPTIONS"]
      cached_methods = ["GET", "HEAD"]
    }
  }

  # Custom error response
  custom_error_response {
    error_code         = 404
    response_code      = "200"
    response_page_path = "/404.html"
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  # Simplified tenant config
  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }

  tags = {
    Environment = "test"
    Name        = %[1]q
  }
}
`, rName, comment, defaultRootObject, compress)
}

func testAccMultiTenantDistributionConfig_CustomOrigin_basic() string {
	return `
resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = false
  comment = "Test multi-tenant distribution"

  origin {
    domain_name = "example.com"
    id          = "example"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_disabled.id

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD", "OPTIONS"]
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }
}

data "aws_cloudfront_cache_policy" "caching_disabled" {
  name = "Managed-CachingDisabled"
}
`
}

func testAccMultiTenantDistributionConfig_customErrorResponseWithoutResponsePagePath() string {
	return `
resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = false
  comment = "Test multi-tenant distribution"

  origin {
    domain_name = "example.com"
    id          = "example"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD", "OPTIONS"]
    }
  }

  custom_error_response {
    error_code = 404
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }
}
`
}

func testAccMultiTenantDistributionConfig_tags_concurrentUpdate(comment, tagKey1, tagValue1 string) string {
	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = false
  comment = %[1]q

  origin {
    domain_name = "example.com"
    id          = "example"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD", "OPTIONS"]
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }

  tags = {
    %[2]q = %[3]q
  }
}
`, comment, tagKey1, tagValue1)
}

func testAccMultiTenantDistributionConfig_updateCommentHTTPVersionAndDefaultRootObject(comment, httpVersion, defaultRootObject string) string {
	defaultRootObjectConfig := ""
	if defaultRootObject != "" {
		defaultRootObjectConfig = fmt.Sprintf("default_root_object = %q", defaultRootObject)
	}

	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled      = false
  comment      = %[1]q
  http_version = %[2]q
  %[3]s

  origin {
    domain_name = "example.com"
    id          = "example"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Updated origin domain parameter for tenants"
        }
      }
    }
  }
}
`, comment, httpVersion, defaultRootObjectConfig)
}
func testAccMultiTenantDistributionConfig_originMtlsConfig(t *testing.T, rName string, certIndex int) string {
	key := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate := acctest.TLSRSAX509SelfSignedClientCertificatePEM(t, key, rName+".example.com")
	key2 := acctest.TLSRSAPrivateKeyPEM(t, 2048)
	certificate2 := acctest.TLSRSAX509SelfSignedClientCertificatePEM(t, key2, rName+"-updated.example.com")

	return acctest.ConfigCompose(testAccRegionProviderConfig(), fmt.Sprintf(`
resource "aws_acm_certificate" "test" {
  certificate_body = "%[1]s"
  private_key      = "%[2]s"
}

resource "aws_acm_certificate" "test2" {
  certificate_body = "%[3]s"
  private_key      = "%[4]s"
}

resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = false
  comment = "Test distribution with origin mTLS config"

  origin {
    domain_name = "www.example.com"
    id          = "test"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]

      origin_mtls_config {
        client_certificate_arn = %[5]s
      }
    }
  }

  default_cache_behavior {
    target_origin_id       = "test"
    viewer_protocol_policy = "allow-all"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["GET", "HEAD"]
      cached_methods = ["GET", "HEAD"]
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }
}
`, acctest.TLSPEMEscapeNewlines(certificate), acctest.TLSPEMEscapeNewlines(key),
		acctest.TLSPEMEscapeNewlines(certificate2), acctest.TLSPEMEscapeNewlines(key2),
		[]string{"aws_acm_certificate.test.arn", "aws_acm_certificate.test2.arn"}[certIndex]))
}
func testAccMultiTenantDistributionConfig_s3OriginWithOAC(rName string) string {
	return fmt.Sprintf(`
resource "aws_s3_bucket" "test" {
  bucket        = %[1]q
  force_destroy = true
}

resource "aws_cloudfront_origin_access_control" "test" {
  name                              = %[1]q
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = true
  comment = "Test Distribution with S3 OAC"

  tenant_config {}

  origin {
    id                       = aws_s3_bucket.test.bucket_regional_domain_name
    domain_name              = aws_s3_bucket.test.bucket_regional_domain_name
    origin_access_control_id = aws_cloudfront_origin_access_control.test.id

    connection_attempts         = 3
    connection_timeout          = 10
    response_completion_timeout = 30
  }

  default_cache_behavior {
    target_origin_id       = aws_s3_bucket.test.bucket_regional_domain_name
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"
    compress               = true

    allowed_methods {
      items          = ["GET", "HEAD"]
      cached_methods = ["GET", "HEAD"]
    }
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}
`, rName)
}

func testAccMultiTenantDistributionConfig_DefaultCacheBehavior_functionAssociation(rName string, swapBlocks bool) string {
	functionAssociationBlocks := `
    function_association {
      event_type   = "viewer-response"
      function_arn = aws_cloudfront_function.viewer_response.arn
    }

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.viewer_request.arn
    }
`
	if swapBlocks == true {
		functionAssociationBlocks = `
    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.viewer_request.arn
    }
    
    function_association {
      event_type   = "viewer-response"
      function_arn = aws_cloudfront_function.viewer_response.arn
    }
`
	}

	return fmt.Sprintf(`
resource "aws_cloudfront_function" "viewer_request" {
  name    = "viewer-request-%[1]s"
  runtime = "cloudfront-js-2.0"
  code    = <<-EOT
function handler(event) {
    var response = {
        statusCode: 200,
        statusDescription: 'OK',
        body: 'Example body generated by CloudFront function.'
    };
    return response;
}
EOT
}

resource "aws_cloudfront_function" "viewer_response" {
  name    = "viewer-response-%[1]s"
  runtime = "cloudfront-js-2.0"
  code    = <<-EOT
function handler(event) {
    var response = {
        statusCode: 200,
        statusDescription: 'OK',
        body: 'Example body generated by CloudFront function.'
    };
    return response;
}
EOT
}

data "aws_cloudfront_cache_policy" "caching_optimized" {
  name = "Managed-CachingOptimized"
}

resource "aws_cloudfront_multitenant_distribution" "test" {
  comment = "Test distribution with function associations"
  enabled = false

  origin {
    domain_name = "example.com"
    id          = "example-origin"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
      ip_address_type        = "ipv4"
      origin_read_timeout    = 30
    }
  }

  default_cache_behavior {
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_optimized.id

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }

    %[2]s
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {}

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  tags = {
    Name = %[1]q
  }
}
`, rName, functionAssociationBlocks)
}

func testAccMultiTenantDistributionConfig_DefaultCacheBehavior_functionAssociation_updateComment(rName, comment string) string {
	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  comment = %[2]q
  enabled = false

  origin {
    domain_name = "example.com"
    id          = "example-origin"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
      ip_address_type        = "ipv4"
      origin_read_timeout    = 30
    }
  }

  default_cache_behavior {
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_optimized.id

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }

    function_association {
      event_type   = "viewer-response"
      function_arn = aws_cloudfront_function.viewer_response.arn
    }

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.viewer_request.arn
    }
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {}

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}

resource "aws_cloudfront_function" "viewer_request" {
  name    = "viewer-request-%[1]s"
  runtime = "cloudfront-js-2.0"
  code    = <<-EOT
function handler(event) {
    var response = {
        statusCode: 200,
        statusDescription: 'OK',
        body: 'Example body generated by CloudFront function.'
    };
    return response;
}
EOT
}

resource "aws_cloudfront_function" "viewer_response" {
  name    = "viewer-response-%[1]s"
  runtime = "cloudfront-js-2.0"
  code    = <<-EOT
function handler(event) {
    var response = {
        statusCode: 200,
        statusDescription: 'OK',
        body: 'Example body generated by CloudFront function.'
    };
    return response;
}
EOT
}

data "aws_cloudfront_cache_policy" "caching_optimized" {
  name = "Managed-CachingOptimized"
}
`, rName, comment)
}

func testAccMultiTenantDistributionConfig_originOrder(swapped bool) string {
	origin1 := `
  origin {
    domain_name = "origin-a.example.com"
    id          = "origin-a"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }`

	origin2 := `
  origin {
    domain_name = "origin-b.example.com"
    id          = "origin-b"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }`

	origins := origin1 + origin2
	if swapped {
		origins = origin2 + origin1
	}

	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  enabled = false
  comment = "Test multi-tenant distribution origin ordering"
%s

  default_cache_behavior {
    target_origin_id       = "origin-a"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad" # AWS Managed CachingDisabled policy

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD", "OPTIONS"]
    }
  }

  cache_behavior {
    path_pattern           = "/api/*"
    target_origin_id       = "origin-b"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD", "OPTIONS"]
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {
    parameter_definition {
      name = "origin_domain"
      definition {
        string_schema {
          required = true
          comment  = "Origin domain parameter for tenants"
        }
      }
    }
  }
}
`, origins)
}

func testAccMultiTenantDistributionConfig_DefaultCacheBehavior_lambdaFunctionAssociation(rName string, swapBlocks bool) string {
	lambdaFunctionAssociationBlocks := `
    lambda_function_association {
      event_type          = "viewer-response"
      lambda_function_arn = aws_lambda_function.viewer_response.qualified_arn
    }

    lambda_function_association {
      event_type          = "viewer-request"
      lambda_function_arn = aws_lambda_function.viewer_request.qualified_arn
      include_body        = true
    }
`
	if swapBlocks {
		lambdaFunctionAssociationBlocks = `
    lambda_function_association {
      event_type          = "viewer-request"
      lambda_function_arn = aws_lambda_function.viewer_request.qualified_arn
      include_body        = true
    }

    lambda_function_association {
      event_type          = "viewer-response"
      lambda_function_arn = aws_lambda_function.viewer_response.qualified_arn
    }
`
	}

	// CloudFront requires us-east-1
	// lintignore:AWSAT003
	return fmt.Sprintf(`
data "aws_partition" "current" {}

resource "aws_iam_role" "lambda" {
  name = %[1]q
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action = "sts:AssumeRole"
      Effect = "Allow"
      Principal = {
        Service = [
          "lambda.amazonaws.com",
          "edgelambda.amazonaws.com"
        ]
      }
    }]
  })
}

resource "aws_lambda_function" "viewer_request" {
  region        = "us-east-1"
  filename      = "test-fixtures/lambdatest.zip"
  function_name = "viewer-request-%[1]s"
  role          = aws_iam_role.lambda.arn
  handler       = "index.handler"
  runtime       = "nodejs24.x"
  publish       = true
  skip_destroy  = true
}

resource "aws_lambda_function" "viewer_response" {
  region        = "us-east-1"
  filename      = "test-fixtures/lambdatest.zip"
  function_name = "viewer-response-%[1]s"
  role          = aws_iam_role.lambda.arn
  handler       = "index.handler"
  runtime       = "nodejs24.x"
  publish       = true
  skip_destroy  = true
}

data "aws_cloudfront_cache_policy" "caching_optimized" {
  name = "Managed-CachingOptimized"
}

resource "aws_cloudfront_multitenant_distribution" "test" {
  comment = "Test distribution with lambda function associations"
  enabled = false

  origin {
    domain_name = "example.com"
    id          = "example-origin"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_optimized.id

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }

    %[2]s
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {}

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}
`, rName, lambdaFunctionAssociationBlocks)
}

func testAccMultiTenantDistributionConfig_DefaultCacheBehavior_lambdaFunctionAssociation_updateComment(rName, comment string) string {
	// CloudFront requires us-east-1
	// lintignore:AWSAT003
	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  comment = %[2]q
  enabled = false

  origin {
    domain_name = "example.com"
    id          = "example-origin"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_optimized.id

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }

    lambda_function_association {
      event_type          = "viewer-response"
      lambda_function_arn = aws_lambda_function.viewer_response.qualified_arn
    }

    lambda_function_association {
      event_type          = "viewer-request"
      lambda_function_arn = aws_lambda_function.viewer_request.qualified_arn
      include_body        = true
    }
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {}

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}

resource "aws_lambda_function" "viewer_request" {
  region        = "us-east-1"
  filename      = "test-fixtures/lambdatest.zip"
  function_name = "viewer-request-%[1]s"
  role          = aws_iam_role.lambda.arn
  handler       = "index.handler"
  runtime       = "nodejs24.x"
  publish       = true
  skip_destroy  = true
}

resource "aws_lambda_function" "viewer_response" {
  region        = "us-east-1"
  filename      = "test-fixtures/lambdatest.zip"
  function_name = "viewer-response-%[1]s"
  role          = aws_iam_role.lambda.arn
  handler       = "index.handler"
  runtime       = "nodejs24.x"
  publish       = true
  skip_destroy  = true
}

data "aws_cloudfront_cache_policy" "caching_optimized" {
  name = "Managed-CachingOptimized"
}

resource "aws_iam_role" "lambda" {
  name = %[1]q
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action = "sts:AssumeRole"
      Effect = "Allow"
      Principal = {
        Service = [
          "lambda.amazonaws.com",
          "edgelambda.amazonaws.com"
        ]
      }
    }]
  })
}

data "aws_partition" "current" {}
`, rName, comment)
}

func testAccMultiTenantDistributionConfig_CacheBehavior_functionAssociation_updateComment(rName, comment string) string {
	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  comment = %[2]q
  enabled = false

  origin {
    domain_name = "example.com"
    id          = "example-origin"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
      ip_address_type        = "ipv4"
      origin_read_timeout    = 30
    }
  }

  default_cache_behavior {
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_disabled.id

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }
  }

  cache_behavior {
    path_pattern           = "/api/*"
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "https-only"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_optimized.id

    allowed_methods {
      items          = ["GET", "HEAD", "OPTIONS"]
      cached_methods = ["GET", "HEAD"]
    }

    function_association {
      event_type   = "viewer-response"
      function_arn = aws_cloudfront_function.viewer_response.arn
    }

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.viewer_request.arn
    }
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {}

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}

resource "aws_cloudfront_function" "viewer_request" {
  name    = "viewer-request-%[1]s"
  runtime = "cloudfront-js-2.0"
  code    = <<-EOT
function handler(event) {
    var response = {
        statusCode: 200,
        statusDescription: 'OK',
        body: 'Example body generated by CloudFront function.'
    };
    return response;
}
EOT
}

resource "aws_cloudfront_function" "viewer_response" {
  name    = "viewer-response-%[1]s"
  runtime = "cloudfront-js-2.0"
  code    = <<-EOT
function handler(event) {
    var response = {
        statusCode: 200,
        statusDescription: 'OK',
        body: 'Example body generated by CloudFront function.'
    };
    return response;
}
EOT
}

data "aws_cloudfront_cache_policy" "caching_optimized" {
  name = "Managed-CachingOptimized"
}

data "aws_cloudfront_cache_policy" "caching_disabled" {
  name = "Managed-CachingDisabled"
}
`, rName, comment)
}

func testAccMultiTenantDistributionConfig_CacheBehavior_lambdaFunctionAssociation_updateComment(rName, comment string) string {
	// CloudFront requires us-east-1
	// lintignore:AWSAT003
	return fmt.Sprintf(`
resource "aws_cloudfront_multitenant_distribution" "test" {
  comment = %[2]q
  enabled = false

  origin {
    domain_name = "example.com"
    id          = "example-origin"

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "redirect-to-https"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_disabled.id

    allowed_methods {
      items          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
      cached_methods = ["GET", "HEAD"]
    }
  }

  cache_behavior {
    path_pattern           = "/api/*"
    target_origin_id       = "example-origin"
    viewer_protocol_policy = "https-only"
    cache_policy_id        = data.aws_cloudfront_cache_policy.caching_optimized.id

    allowed_methods {
      items          = ["GET", "HEAD", "OPTIONS"]
      cached_methods = ["GET", "HEAD"]
    }

    lambda_function_association {
      event_type          = "viewer-response"
      lambda_function_arn = aws_lambda_function.viewer_response.qualified_arn
    }

    lambda_function_association {
      event_type          = "viewer-request"
      lambda_function_arn = aws_lambda_function.viewer_request.qualified_arn
      include_body        = true
    }
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  tenant_config {}

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}

resource "aws_lambda_function" "viewer_request" {
  region        = "us-east-1"
  filename      = "test-fixtures/lambdatest.zip"
  function_name = "viewer-request-%[1]s"
  role          = aws_iam_role.lambda.arn
  handler       = "index.handler"
  runtime       = "nodejs24.x"
  publish       = true
  skip_destroy  = true
}

resource "aws_lambda_function" "viewer_response" {
  region        = "us-east-1"
  filename      = "test-fixtures/lambdatest.zip"
  function_name = "viewer-response-%[1]s"
  role          = aws_iam_role.lambda.arn
  handler       = "index.handler"
  runtime       = "nodejs24.x"
  publish       = true
  skip_destroy  = true
}

data "aws_cloudfront_cache_policy" "caching_optimized" {
  name = "Managed-CachingOptimized"
}

data "aws_cloudfront_cache_policy" "caching_disabled" {
  name = "Managed-CachingDisabled"
}

resource "aws_iam_role" "lambda" {
  name = %[1]q
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action = "sts:AssumeRole"
      Effect = "Allow"
      Principal = {
        Service = [
          "lambda.amazonaws.com",
          "edgelambda.amazonaws.com"
        ]
      }
    }]
  })
}

data "aws_partition" "current" {}
`, rName, comment)
}
