// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package lambda

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	awstypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	tfio "github.com/hashicorp/terraform-provider-aws/internal/io"
	"github.com/hashicorp/terraform-provider-aws/internal/provider/sdkv2/importer"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	FunctionVersionLatest = "$LATEST"
	mutexKey              = `aws_lambda_function`
	listVersionsMaxItems  = 10000
)

// @SDKResource("aws_lambda_function", name="Function")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/lambda;lambda.GetFunctionOutput")
// @Testing(importIgnore="filename;last_modified;publish")
// @IdentityAttribute("function_name")
// @Testing(idAttrDuplicates="function_name")
// @Testing(preIdentityVersion="v6.7.0")
// @CustomImport
func resourceFunction() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceFunctionCreate,
		ReadWithoutTimeout:   resourceFunctionRead,
		UpdateWithoutTimeout: resourceFunctionUpdate,
		DeleteWithoutTimeout: resourceFunctionDelete,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(10 * time.Minute),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},

		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
				if err := importer.Import(ctx, d, meta); err != nil {
					return nil, err
				}
				d.Set("function_name", d.Id())
				return []*schema.ResourceData{d}, nil
			},
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"accelerator_config": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"accelerator_memory_size": {
								Type:         schema.TypeInt,
								Required:     true,
								ValidateFunc: validation.IntInSlice([]int{3, 6, 12, 16, 24, 48}),
							},
						},
					},
				},
				"architectures": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					MaxItems: 1,
					Elem: &schema.Schema{
						Type:             schema.TypeString,
						ValidateDiagFunc: enum.Validate[awstypes.Architecture](),
					},
				},
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"capacity_provider_config": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"lambda_managed_instances_capacity_provider_config": {
								Type:     schema.TypeList,
								Required: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"capacity_provider_arn": {
											Type:             schema.TypeString,
											Required:         true,
											ValidateDiagFunc: validation.ToDiagFunc(verify.ValidARN),
										},
										"execution_environment_memory_gib_per_vcpu": {
											Type:     schema.TypeFloat,
											Optional: true,
											Computed: true,
										},
										"per_execution_environment_max_concurrency": {
											Type:     schema.TypeInt,
											Optional: true,
											Computed: true,
										},
									},
								},
							},
						},
					},
				},
				"code_sha256": {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
				},
				"code_signing_config_arn": {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: verify.ValidARN,
				},
				"dead_letter_config": {
					Type:     schema.TypeList,
					Optional: true,
					MinItems: 0,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrTargetARN: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: verify.ValidARN,
							},
						},
					},
				},
				names.AttrDescription: {
					Type:     schema.TypeString,
					Optional: true,
				},
				"durable_config": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"execution_timeout": {
								Type:         schema.TypeInt,
								Required:     true,
								ValidateFunc: validation.IntBetween(1, 31622400),
							},
							names.AttrKMSKeyARN: {
								Type:         schema.TypeString,
								Optional:     true,
								Computed:     true,
								ValidateFunc: verify.ValidARN,
							},
							names.AttrRetentionPeriod: {
								Type:         schema.TypeInt,
								Optional:     true,
								Default:      14,
								ValidateFunc: validation.IntBetween(1, 90),
							},
						},
					},
				},
				names.AttrEnvironment: {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"variables": {
								Type:     schema.TypeMap,
								Optional: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
						},
					},
					// Suppress diff if change is to an empty list
					DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
						if old == "0" && new == "1" {
							_, n := d.GetChange("environment.0.variables")
							newn, ok := n.(map[string]any)
							if ok && len(newn) == 0 {
								return true
							}
						}
						return false
					},
				},
				"ephemeral_storage": {
					Type:     schema.TypeList,
					MaxItems: 1,
					Optional: true,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrSize: {
								Type:         schema.TypeInt,
								Optional:     true,
								Computed:     true,
								ValidateFunc: validation.IntBetween(512, 10240),
							},
						},
					},
				},
				"file_system_config": {
					Type:     schema.TypeList,
					Optional: true,
					MinItems: 0,
					// Lambda file system supports 1 EFS file system per lambda function. This might increase in future.
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							// EFS access point arn
							names.AttrARN: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: verify.ValidARN,
							},
							// Local mount path inside a lambda function. Must start with "/mnt/".
							"local_mount_path": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: lazyvalidation.StringMatch(`^/mnt/[0-9A-Za-z_.-]+$`, "must start with '/mnt/'"),
							},
						},
					},
				},
				"filename": {
					Type:         schema.TypeString,
					Optional:     true,
					ExactlyOneOf: []string{"filename", "image_uri", names.AttrS3Bucket},
				},
				"function_name": {
					Type:         schema.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: validFunctionName(),
				},
				"handler": {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(1, 128),
				},
				"image_config": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"command": {
								Type:     schema.TypeList,
								Optional: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							"entry_point": {
								Type:     schema.TypeList,
								Optional: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							"working_directory": {
								Type:     schema.TypeString,
								Optional: true,
							},
						},
					},
					DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
						if old == "0" && new == "1" {
							imageConfigPlan := d.GetRawPlan().GetAttr("image_config")
							if !imageConfigPlan.IsNull() {
								icSlice := imageConfigPlan.AsValueSlice()[0]
								if !icSlice.IsNull() {
									var suppressCommand, suppressEntryPoint, suppressWorkingDirectory bool
									icMap := icSlice.AsValueMap()
									if v, ok := icMap["command"]; ok && (v.IsNull() || len(v.AsValueSlice()) == 0) {
										suppressCommand = true
									}
									if v, ok := icMap["entry_point"]; ok && (v.IsNull() || len(v.AsValueSlice()) == 0) {
										suppressEntryPoint = true
									}
									if v, ok := icMap["working_directory"]; ok && (v.IsNull() || len(v.AsString()) == 0) {
										suppressWorkingDirectory = true
									}

									return suppressCommand && suppressEntryPoint && suppressWorkingDirectory
								}
							}
						}
						return false
					},
				},
				"image_uri": {
					Type:         schema.TypeString,
					Optional:     true,
					ExactlyOneOf: []string{"filename", "image_uri", names.AttrS3Bucket},
				},
				"invoke_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrKMSKeyARN: {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: verify.ValidARN,
				},
				"last_modified": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"layers": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 5,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: verify.ValidARN,
					},
				},
				"logging_config": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"application_log_level": {
								Type:             schema.TypeString,
								Optional:         true,
								Default:          "",
								ValidateDiagFunc: enum.Validate[awstypes.ApplicationLogLevel](),
								DiffSuppressFunc: suppressLoggingConfigUnspecifiedLogLevels,
							},
							"log_format": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[awstypes.LogFormat](),
							},
							"log_group": {
								Type:         schema.TypeString,
								Optional:     true,
								Computed:     true,
								ValidateFunc: validLogGroupName(),
							},
							"system_log_level": {
								Type:             schema.TypeString,
								Optional:         true,
								Default:          "",
								ValidateDiagFunc: enum.Validate[awstypes.SystemLogLevel](),
								DiffSuppressFunc: suppressLoggingConfigUnspecifiedLogLevels,
							},
						},
					},
				},
				"memory_size": {
					Type:         schema.TypeInt,
					Optional:     true,
					Default:      128,
					ValidateFunc: validation.IntBetween(128, 32768),
				},
				"package_type": {
					Type:             schema.TypeString,
					Optional:         true,
					ForceNew:         true,
					Default:          awstypes.PackageTypeZip,
					ValidateDiagFunc: enum.Validate[awstypes.PackageType](),
				},
				"publish": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
				},
				"publish_to": {
					Type:             schema.TypeString,
					Optional:         true,
					ValidateDiagFunc: enum.Validate[awstypes.FunctionVersionLatestPublished](),
				},
				"qualified_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"qualified_invoke_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"replace_security_groups_on_destroy": {
					Type:     schema.TypeBool,
					Optional: true,
				},
				"replacement_security_group_ids": {
					Type:         schema.TypeSet,
					Optional:     true,
					Elem:         &schema.Schema{Type: schema.TypeString},
					RequiredWith: []string{"replace_security_groups_on_destroy"},
				},
				"reserved_concurrent_executions": {
					Type:         schema.TypeInt,
					Optional:     true,
					Default:      -1,
					ValidateFunc: validation.IntAtLeast(-1),
				},
				"response_streaming_invoke_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrRole: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: verify.ValidARN,
				},
				"runtime": {
					Type:             schema.TypeString,
					Optional:         true,
					ValidateDiagFunc: enum.Validate[awstypes.Runtime](),
				},
				"runtime_config": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"runtime_alias": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 128),
							},
							"runtime_arn": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 2048),
							},
						},
					},
				},
				names.AttrS3Bucket: {
					Type:         schema.TypeString,
					Optional:     true,
					ExactlyOneOf: []string{"filename", "image_uri", names.AttrS3Bucket},
					RequiredWith: []string{"s3_key"},
				},
				"s3_key": {
					Type:         schema.TypeString,
					Optional:     true,
					RequiredWith: []string{names.AttrS3Bucket},
				},
				"s3_object_version": {
					Type:          schema.TypeString,
					Optional:      true,
					ConflictsWith: []string{"filename", "image_uri"},
				},
				"signing_job_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"signing_profile_version_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrSkipDestroy: {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
				},
				"snap_start": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"apply_on": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[awstypes.SnapStartApplyOn](),
							},
							"optimization_status": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"source_code_hash": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					DiffSuppressFunc: verify.SuppressMissingOptionalConfigurationBlock,
				},
				"source_code_size": {
					Type:     schema.TypeInt,
					Computed: true,
				},
				"source_kms_key_arn": {
					Type:          schema.TypeString,
					Optional:      true,
					ValidateFunc:  verify.ValidARN,
					ConflictsWith: []string{"image_uri"},
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"tenancy_config": {
					Type:     schema.TypeList,
					MaxItems: 1,
					Optional: true,
					ForceNew: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"tenant_isolation_mode": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[awstypes.TenantIsolationMode](),
							},
						},
					},
				},
				names.AttrTimeout: {
					Type:         schema.TypeInt,
					Optional:     true,
					Default:      3,
					ValidateFunc: validation.IntBetween(1, 5400),
				},
				"tracing_config": {
					Type:     schema.TypeList,
					MaxItems: 1,
					Optional: true,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrMode: {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[awstypes.TracingMode](),
							},
						},
					},
				},
				"use_resource_timeout_for_propagation": {
					Type:     schema.TypeBool,
					Optional: true,
				},
				names.AttrVersion: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrVPCConfig: {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"ipv6_allowed_for_dual_stack": {
								Type:     schema.TypeBool,
								Optional: true,
								Default:  false,
							},
							names.AttrSecurityGroupIDs: {
								Type:     schema.TypeSet,
								Required: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							names.AttrSubnetIDs: {
								Type:     schema.TypeSet,
								Required: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							names.AttrVPCID: {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},

					// Suppress diffs if the VPC configuration is provided, but empty
					// which is a valid Lambda function configuration. e.g.
					//   vpc_config {
					//     ipv6_allowed_for_dual_stack = false
					//     security_group_ids          = []
					//     subnet_ids                  = []
					//   }
					DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
						if d.Id() == "" || old == "1" || new == "0" {
							return false
						}

						if d.HasChanges("vpc_config.0.security_group_ids", "vpc_config.0.subnet_ids", "vpc_config.0.ipv6_allowed_for_dual_stack") {
							return false
						}

						return true
					},
				},
			}
		},

		CustomizeDiff: customdiff.Sequence(
			checkHandlerRuntimeForZipFunction,
			checkRuntimeConfig,
			updateComputedAttributesOnPublish,
			customdiff.ForceNewIfChange("durable_config", func(_ context.Context, old, new, meta any) bool {
				// Force new when durable_config is being added (from empty to non-empty) or removed (from non-empty to empty)
				// Allow updates to execution_timeout and retention_period when durable_config already exists
				oldLen := len(old.([]any))
				newLen := len(new.([]any))
				return (oldLen == 0 && newLen > 0) || (oldLen > 0 && newLen == 0)
			}),
			customdiff.ForceNewIfChange("accelerator_config", func(_ context.Context, old, new, meta any) bool {
				// The accelerator/non-accelerator designation of a function is immutable:
				// force new when accelerator_config is added (empty to non-empty) or removed
				// (non-empty to empty). Changes to accelerator_memory_size on an existing
				// accelerator function are updated in place via UpdateFunctionConfiguration.
				oldLen := len(old.([]any))
				newLen := len(new.([]any))
				return (oldLen == 0 && newLen > 0) || (oldLen > 0 && newLen == 0)
			}),
		),
	}
}

func resourceFunctionCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).LambdaClient(ctx)

	functionName := d.Get("function_name").(string)
	packageType := awstypes.PackageType(d.Get("package_type").(string))
	input := lambda.CreateFunctionInput{
		Code:         &awstypes.FunctionCode{},
		Description:  aws.String(d.Get(names.AttrDescription).(string)),
		FunctionName: aws.String(functionName),
		MemorySize:   aws.Int32(int32(d.Get("memory_size").(int))),
		PackageType:  packageType,
		Publish:      d.Get("publish").(bool),
		Role:         aws.String(d.Get(names.AttrRole).(string)),
		Tags:         getTagsIn(ctx),
		Timeout:      aws.Int32(int32(d.Get(names.AttrTimeout).(int))),
	}

	if v, ok := d.GetOk("accelerator_config"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.AcceleratorConfig = &awstypes.AcceleratorConfig{
			AcceleratorMemorySize: awstypes.AcceleratorMemoryGB(v.([]any)[0].(map[string]any)["accelerator_memory_size"].(int)),
		}
	}

	if v, ok := d.GetOk("capacity_provider_config"); ok {
		input.CapacityProviderConfig = expandCapacityProviderConfig(v.([]any))
	}

	if v, ok := d.GetOk("filename"); ok {
		// Grab an exclusive lock so that we're only reading one function into memory at a time.
		// See https://github.com/hashicorp/terraform/issues/9364.
		conns.GlobalMutexKV.Lock(mutexKey)
		defer conns.GlobalMutexKV.Unlock(mutexKey)

		zipFile, err := tfio.ReadFileContents(v.(string))

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading ZIP file (%s): %s", v, err)
		}

		input.Code.ZipFile = zipFile
	} else if v, ok := d.GetOk("image_uri"); ok {
		input.Code.ImageUri = aws.String(v.(string))
	} else {
		input.Code.S3Bucket = aws.String(d.Get(names.AttrS3Bucket).(string))
		input.Code.S3Key = aws.String(d.Get("s3_key").(string))
		if v, ok := d.GetOk("s3_object_version"); ok {
			input.Code.S3ObjectVersion = aws.String(v.(string))
		}
	}

	if v, ok := d.GetOk("architectures"); ok && len(v.([]any)) > 0 {
		input.Architectures = flex.ExpandStringyValueList[awstypes.Architecture](v.([]any))
	}

	if v, ok := d.GetOk("code_signing_config_arn"); ok {
		input.CodeSigningConfigArn = aws.String(v.(string))
	}

	if v, ok := d.GetOk("dead_letter_config"); ok && len(v.([]any)) > 0 {
		if v.([]any)[0] == nil {
			return sdkdiag.AppendErrorf(diags, "nil dead_letter_config supplied for function: %s", functionName)
		}

		input.DeadLetterConfig = &awstypes.DeadLetterConfig{
			TargetArn: aws.String(v.([]any)[0].(map[string]any)[names.AttrTargetARN].(string)),
		}
	}

	if v, ok := d.GetOk("durable_config"); ok && len(v.([]any)) > 0 {
		input.DurableConfig = expandDurableConfigs(v.([]any))
	}

	if v, ok := d.GetOk(names.AttrEnvironment); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		if v, ok := v.([]any)[0].(map[string]any)["variables"].(map[string]any); ok && len(v) > 0 {
			input.Environment = &awstypes.Environment{
				Variables: flex.ExpandStringValueMap(v),
			}
		}
	}

	if v, ok := d.GetOk("ephemeral_storage"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.EphemeralStorage = &awstypes.EphemeralStorage{
			Size: aws.Int32(int32(v.([]any)[0].(map[string]any)[names.AttrSize].(int))),
		}
	}

	if v, ok := d.GetOk("file_system_config"); ok && len(v.([]any)) > 0 {
		input.FileSystemConfigs = expandFileSystemConfigs(v.([]any))
	}

	if packageType == awstypes.PackageTypeZip {
		input.Handler = aws.String(d.Get("handler").(string))
		input.Runtime = awstypes.Runtime(d.Get("runtime").(string))

		if v, ok := d.GetOk("runtime_config"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
			input.RuntimeConfig = expandFunctionRuntimeConfig(v.([]any))
		}
	}

	if v, ok := d.GetOk("publish_to"); ok {
		input.PublishTo = awstypes.FunctionVersionLatestPublished(v.(string))
	}

	if v, ok := d.GetOk("image_config"); ok && len(v.([]any)) > 0 {
		input.ImageConfig = expandImageConfigs(v.([]any))
	}

	if v, ok := d.GetOk("logging_config"); ok && len(v.([]any)) > 0 {
		input.LoggingConfig = expandLoggingConfig(v.([]any))
	}

	if v, ok := d.GetOk(names.AttrKMSKeyARN); ok {
		input.KMSKeyArn = aws.String(v.(string))
	}

	if v, ok := d.GetOk("layers"); ok && len(v.([]any)) > 0 {
		input.Layers = flex.ExpandStringValueList(v.([]any))
	}

	if v, ok := d.GetOk("snap_start"); ok {
		input.SnapStart = expandSnapStart(v.([]any))
	}

	if v, ok := d.GetOk("source_kms_key_arn"); ok {
		input.Code.SourceKMSKeyArn = aws.String(v.(string))
	}

	if v, ok := d.GetOk("tenancy_config"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.TenancyConfig = &awstypes.TenancyConfig{
			TenantIsolationMode: awstypes.TenantIsolationMode(v.([]any)[0].(map[string]any)["tenant_isolation_mode"].(string)),
		}
	}

	if v, ok := d.GetOk("tracing_config"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.TracingConfig = &awstypes.TracingConfig{
			Mode: awstypes.TracingMode(v.([]any)[0].(map[string]any)[names.AttrMode].(string)),
		}
	}

	if v, ok := d.GetOk(names.AttrVPCConfig); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		tfMap := v.([]any)[0].(map[string]any)
		input.VpcConfig = &awstypes.VpcConfig{
			Ipv6AllowedForDualStack: aws.Bool(tfMap["ipv6_allowed_for_dual_stack"].(bool)),
			SecurityGroupIds:        flex.ExpandStringValueSet(tfMap[names.AttrSecurityGroupIDs].(*schema.Set)),
			SubnetIds:               flex.ExpandStringValueSet(tfMap[names.AttrSubnetIDs].(*schema.Set)),
		}
	}

	createTimeout := d.Timeout(schema.TimeoutCreate)
	propagationTimeout := functionPropagationTimeout
	if d.Get("use_resource_timeout_for_propagation").(bool) {
		propagationTimeout = createTimeout
	}

	_, err := retryFunctionOp(ctx, propagationTimeout, func() (*lambda.CreateFunctionOutput, error) {
		return conn.CreateFunction(ctx, &input)
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Lambda Function (%s): %s", functionName, err)
	}

	d.SetId(functionName)

	_, err = tfresource.RetryWhenNotFound(ctx, propagationTimeout, func(ctx context.Context) (any, error) {
		return findFunctionByName(ctx, conn, d.Id())
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Lambda Function (%s) create: %s", d.Id(), err)
	}

	if _, err := waitFunctionCreated(ctx, conn, d.Id(), createTimeout); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Lambda Function (%s) create: %s", d.Id(), err)
	}

	if v, ok := d.Get("reserved_concurrent_executions").(int); ok && v >= 0 {
		input := lambda.PutFunctionConcurrencyInput{
			FunctionName:                 aws.String(d.Id()),
			ReservedConcurrentExecutions: aws.Int32(int32(v)),
		}

		_, err := conn.PutFunctionConcurrency(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "setting Lambda Function (%s) concurrency: %s", d.Id(), err)
		}
	}

	return append(diags, resourceFunctionRead(ctx, d, meta)...)
}

func resourceFunctionRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).LambdaClient(ctx)

	input := lambda.GetFunctionInput{
		FunctionName: aws.String(d.Id()),
	}

	var hasQualifier bool
	if v, ok := d.GetOk("qualifier"); ok {
		hasQualifier = true
		input.Qualifier = aws.String(v.(string))
	}

	output, err := findFunction(ctx, conn, &input)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Lambda Function %s not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Lambda Function (%s): %s", d.Id(), err)
	}

	return append(diags, resourceFunctionFlatten(ctx, meta.(*conns.AWSClient), d, output, input, hasQualifier)...)
}

func resourceFunctionUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).LambdaClient(ctx)

	codeUpdateCompleted := false
	defer func() {
		if !codeUpdateCompleted {
			// If an error occurs before completing the code update,
			// reset non-refreshable attributes to pre-apply state.
			resetNonRefreshableAttributes(d)
		}
	}()

	updateTimeout := d.Timeout(schema.TimeoutUpdate)
	propagationTimeout := functionPropagationTimeout
	if d.Get("use_resource_timeout_for_propagation").(bool) {
		propagationTimeout = updateTimeout
	}

	if d.HasChange("code_signing_config_arn") {
		if v, ok := d.GetOk("code_signing_config_arn"); ok {
			input := lambda.PutFunctionCodeSigningConfigInput{
				CodeSigningConfigArn: aws.String(v.(string)),
				FunctionName:         aws.String(d.Id()),
			}

			_, err := conn.PutFunctionCodeSigningConfig(ctx, &input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "setting Lambda Function (%s) code signing config: %s", d.Id(), err)
			}
		} else {
			input := lambda.DeleteFunctionCodeSigningConfigInput{
				FunctionName: aws.String(d.Id()),
			}

			_, err := conn.DeleteFunctionCodeSigningConfig(ctx, &input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "deleting Lambda Function (%s) code signing config: %s", d.Id(), err)
			}
		}
	}

	configUpdate := needsFunctionConfigUpdate(d)
	if configUpdate {
		input := lambda.UpdateFunctionConfigurationInput{
			FunctionName: aws.String(d.Id()),
		}

		if d.HasChange("accelerator_config") {
			// Adding or removing accelerator_config forces a new resource (see CustomizeDiff),
			// so a change reaching Update is always an in-place accelerator_memory_size update
			// on an existing accelerator function. Omitting AcceleratorConfig would preserve
			// the existing value unchanged, so only send it when present.
			if v, ok := d.GetOk("accelerator_config"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
				input.AcceleratorConfig = &awstypes.AcceleratorConfig{
					AcceleratorMemorySize: awstypes.AcceleratorMemoryGB(v.([]any)[0].(map[string]any)["accelerator_memory_size"].(int)),
				}
			}
		}

		if d.HasChange("capacity_provider_config") {
			if v, ok := d.GetOk("capacity_provider_config"); ok {
				input.CapacityProviderConfig = expandCapacityProviderConfig(v.([]any))
			}
		}

		if d.HasChange("dead_letter_config") {
			if v, ok := d.GetOk("dead_letter_config"); ok && len(v.([]any)) > 0 {
				if v.([]any)[0] == nil {
					return sdkdiag.AppendErrorf(diags, "nil dead_letter_config supplied for function: %s", d.Id())
				}

				input.DeadLetterConfig = &awstypes.DeadLetterConfig{
					TargetArn: aws.String(v.([]any)[0].(map[string]any)[names.AttrTargetARN].(string)),
				}
			} else {
				input.DeadLetterConfig = &awstypes.DeadLetterConfig{
					TargetArn: aws.String(""),
				}
			}
		}

		if d.HasChange("durable_config") {
			if v, ok := d.GetOk("durable_config"); ok && len(v.([]any)) > 0 {
				input.DurableConfig = expandDurableConfigs(v.([]any))
			}
		}

		if d.HasChange(names.AttrDescription) {
			input.Description = aws.String(d.Get(names.AttrDescription).(string))
		}

		if d.HasChanges(names.AttrEnvironment, names.AttrKMSKeyARN) {
			input.Environment = &awstypes.Environment{
				Variables: map[string]string{},
			}

			if v, ok := d.GetOk(names.AttrEnvironment); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
				if v, ok := v.([]any)[0].(map[string]any)["variables"].(map[string]any); ok && len(v) > 0 {
					input.Environment = &awstypes.Environment{
						Variables: flex.ExpandStringValueMap(v),
					}
				}
			}
		}

		if d.HasChange("ephemeral_storage") {
			if v, ok := d.GetOk("ephemeral_storage"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
				input.EphemeralStorage = &awstypes.EphemeralStorage{
					Size: aws.Int32(int32(v.([]any)[0].(map[string]any)[names.AttrSize].(int))),
				}
			}
		}

		if d.HasChange("file_system_config") {
			if v, ok := d.GetOk("file_system_config"); ok && len(v.([]any)) > 0 {
				input.FileSystemConfigs = expandFileSystemConfigs(v.([]any))
			} else {
				input.FileSystemConfigs = []awstypes.FileSystemConfig{}
			}
		}

		if d.HasChange("handler") {
			input.Handler = aws.String(d.Get("handler").(string))
		}

		if d.HasChange("image_config") {
			if v, ok := d.GetOk("image_config"); ok && len(v.([]any)) > 0 {
				input.ImageConfig = expandImageConfigs(v.([]any))
			} else {
				input.ImageConfig = &awstypes.ImageConfig{}
			}
		}

		if d.HasChange(names.AttrKMSKeyARN) {
			input.KMSKeyArn = aws.String(d.Get(names.AttrKMSKeyARN).(string))
		}

		if d.HasChange("layers") {
			input.Layers = flex.ExpandStringValueList(d.Get("layers").([]any))
		}

		if d.HasChange("logging_config") {
			input.LoggingConfig = expandLoggingConfig(d.Get("logging_config").([]any))
		}

		if d.HasChange("memory_size") {
			input.MemorySize = aws.Int32(int32(d.Get("memory_size").(int)))
		}

		if d.HasChange(names.AttrRole) {
			input.Role = aws.String(d.Get(names.AttrRole).(string))
		}

		if d.HasChange("runtime") {
			input.Runtime = awstypes.Runtime(d.Get("runtime").(string))
		}

		// A customer-managed runtime is selected with runtime = "custom" plus a RuntimeConfig.
		// Send both together whenever either changes. There is no way to clear RuntimeConfig:
		// Lambda ignores it once runtime is set back to a Lambda-managed runtime identifier.
		if d.HasChanges("runtime", "runtime_config") {
			if v, ok := d.GetOk("runtime_config"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
				input.Runtime = awstypes.Runtime(d.Get("runtime").(string))
				input.RuntimeConfig = expandFunctionRuntimeConfig(v.([]any))
			}
		}

		if d.HasChange("snap_start") {
			input.SnapStart = expandSnapStart(d.Get("snap_start").([]any))
		}

		if d.HasChange(names.AttrTimeout) {
			input.Timeout = aws.Int32(int32(d.Get(names.AttrTimeout).(int)))
		}

		if d.HasChange("tracing_config") {
			if v, ok := d.GetOk("tracing_config"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
				input.TracingConfig = &awstypes.TracingConfig{
					Mode: awstypes.TracingMode(v.([]any)[0].(map[string]any)[names.AttrMode].(string)),
				}
			}
		}

		if d.HasChanges("vpc_config.0.security_group_ids", "vpc_config.0.subnet_ids", "vpc_config.0.ipv6_allowed_for_dual_stack") {
			if v, ok := d.GetOk(names.AttrVPCConfig); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
				tfMap := v.([]any)[0].(map[string]any)
				input.VpcConfig = &awstypes.VpcConfig{
					Ipv6AllowedForDualStack: aws.Bool(tfMap["ipv6_allowed_for_dual_stack"].(bool)),
					SecurityGroupIds:        flex.ExpandStringValueSet(tfMap[names.AttrSecurityGroupIDs].(*schema.Set)),
					SubnetIds:               flex.ExpandStringValueSet(tfMap[names.AttrSubnetIDs].(*schema.Set)),
				}
			} else {
				input.VpcConfig = &awstypes.VpcConfig{
					Ipv6AllowedForDualStack: aws.Bool(false),
					SecurityGroupIds:        []string{},
					SubnetIds:               []string{},
				}
			}
		}

		_, err := retryFunctionOp(ctx, propagationTimeout, func() (*lambda.UpdateFunctionConfigurationOutput, error) {
			return conn.UpdateFunctionConfiguration(ctx, &input)
		})

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Lambda Function (%s) configuration: %s", d.Id(), err)
		}

		if _, err := waitFunctionUpdated(ctx, conn, d.Id(), updateTimeout); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Lambda Function (%s) configuration update: %s", d.Id(), err)
		}
	}

	codeUpdate := needsFunctionCodeUpdate(d)
	if codeUpdate {
		input := lambda.UpdateFunctionCodeInput{
			FunctionName: aws.String(d.Id()),
		}

		if d.HasChange("architectures") {
			if v, ok := d.GetOk("architectures"); ok && len(v.([]any)) > 0 {
				input.Architectures = flex.ExpandStringyValueList[awstypes.Architecture](v.([]any))
			}
		}

		if v, ok := d.GetOk("filename"); ok {
			// Grab an exclusive lock so that we're only reading one function into memory at a time.
			// See https://github.com/hashicorp/terraform/issues/9364
			conns.GlobalMutexKV.Lock(mutexKey)
			defer conns.GlobalMutexKV.Unlock(mutexKey)

			zipFile, err := tfio.ReadFileContents(v.(string))

			if err != nil {
				// As filename isn't set in resourceFunctionRead(), don't ovewrite the last known good value.
				old, _ := d.GetChange("filename")
				d.Set("filename", old)

				return sdkdiag.AppendErrorf(diags, "reading ZIP file (%s): %s", v, err)
			}

			input.ZipFile = zipFile
		} else if v, ok := d.GetOk("image_uri"); ok {
			input.ImageUri = aws.String(v.(string))
		} else {
			input.S3Bucket = aws.String(d.Get(names.AttrS3Bucket).(string))
			input.S3Key = aws.String(d.Get("s3_key").(string))
			if v, ok := d.GetOk("s3_object_version"); ok {
				input.S3ObjectVersion = aws.String(v.(string))
			}
		}

		// If source_kms_key_arn is set, it should be always included in the update
		if v, ok := d.GetOk("source_kms_key_arn"); ok {
			input.SourceKMSKeyArn = aws.String(v.(string))
		}

		_, err := conn.UpdateFunctionCode(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Lambda Function (%s) code: %s", d.Id(), err)
		}

		if _, err := waitFunctionUpdated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Lambda Function (%s) code update: %s", d.Id(), err)
		}
	}
	codeUpdateCompleted = true

	if d.HasChange("reserved_concurrent_executions") {
		if v, ok := d.Get("reserved_concurrent_executions").(int); ok && v >= 0 {
			input := lambda.PutFunctionConcurrencyInput{
				FunctionName:                 aws.String(d.Id()),
				ReservedConcurrentExecutions: aws.Int32(int32(v)),
			}

			_, err := conn.PutFunctionConcurrency(ctx, &input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "setting Lambda Function (%s) concurrency: %s", d.Id(), err)
			}
		} else {
			input := lambda.DeleteFunctionConcurrencyInput{
				FunctionName: aws.String(d.Id()),
			}

			_, err := conn.DeleteFunctionConcurrency(ctx, &input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "deleting Lambda Function (%s) concurrency: %s", d.Id(), err)
			}
		}
	}

	if d.Get("publish").(bool) && (codeUpdate || configUpdate || d.HasChange("publish")) {
		input := lambda.PublishVersionInput{
			FunctionName: aws.String(d.Id()),
		}

		if v, ok := d.GetOk("publish_to"); ok {
			input.PublishTo = awstypes.FunctionVersionLatestPublished(v.(string))
		}

		outputRaw, err := tfresource.RetryWhenIsA[any, *awstypes.ResourceConflictException](ctx, propagationTimeout, func(ctx context.Context) (any, error) {
			return conn.PublishVersion(ctx, &input)
		})

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "publishing Lambda Function (%s) version: %s", d.Id(), err)
		}

		output := outputRaw.(*lambda.PublishVersionOutput)

		if _, err := waitFunctionConfigurationUpdated(ctx, conn, aws.ToString(output.FunctionArn), aws.ToString(output.Version), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Lambda Function (%s) version publish: %s", d.Id(), err)
		}
	}

	return append(diags, resourceFunctionRead(ctx, d, meta)...)
}

func resourceFunctionDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).LambdaClient(ctx)

	if v, ok := d.GetOk(names.AttrSkipDestroy); ok && v.(bool) {
		log.Printf("[DEBUG] Retaining Lambda Function: %s", d.Id())
		return diags
	}

	if _, ok := d.GetOk("replace_security_groups_on_destroy"); ok {
		if err := replaceSecurityGroupsOnDestroy(ctx, d, meta); err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}
	}

	// Stop any running durable executions before deleting the function
	if v, ok := d.GetOk("durable_config"); ok && len(v.([]any)) > 0 {
		if err := stopDurableExecutions(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
			return sdkdiag.AppendErrorf(diags, "stopping durable executions for Lambda Function (%s): %s", d.Id(), err)
		}
	}

	log.Printf("[INFO] Deleting Lambda Function: %s", d.Id())
	input := lambda.DeleteFunctionInput{
		FunctionName: aws.String(d.Id()),
	}
	_, err := tfresource.RetryWhenIsAErrorMessageContains[any, *awstypes.InvalidParameterValueException](ctx, d.Timeout(schema.TimeoutDelete), func(ctx context.Context) (any, error) {
		return conn.DeleteFunction(ctx, &input)
	}, "because it is a replicated function")

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Lambda Function (%s): %s", d.Id(), err)
	}

	if _, err := waitFunctionDeleted(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Lambda Function (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func stopDurableExecutions(ctx context.Context, conn *lambda.Client, functionName string, timeout time.Duration) error {
	input := &lambda.ListDurableExecutionsByFunctionInput{
		FunctionName: aws.String(functionName),
		Statuses:     []awstypes.ExecutionStatus{awstypes.ExecutionStatusRunning},
	}

	paginator := lambda.NewListDurableExecutionsByFunctionPaginator(conn, input)
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return err
		}

		for _, execution := range page.DurableExecutions {
			_, err := conn.StopDurableExecution(ctx, &lambda.StopDurableExecutionInput{
				DurableExecutionArn: execution.DurableExecutionArn,
			})
			if err != nil {
				return err
			}

			if _, err := waitDurableExecutionStopped(ctx, conn, aws.ToString(execution.DurableExecutionArn), timeout); err != nil {
				return fmt.Errorf("waiting for durable execution (%s) to stop: %w", aws.ToString(execution.DurableExecutionArn), err)
			}
		}
	}

	return nil
}

func findDurableExecution(ctx context.Context, conn *lambda.Client, arn string) (*lambda.GetDurableExecutionOutput, error) {
	input := &lambda.GetDurableExecutionInput{
		DurableExecutionArn: aws.String(arn),
	}

	output, err := conn.GetDurableExecution(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func statusDurableExecution(conn *lambda.Client, arn string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findDurableExecution(ctx, conn, arn)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, string(output.Status), nil
	}
}

func waitDurableExecutionStopped(ctx context.Context, conn *lambda.Client, arn string, timeout time.Duration) (*lambda.GetDurableExecutionOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ExecutionStatusRunning),
		Target:  enum.Slice(awstypes.ExecutionStatusStopped),
		Refresh: statusDurableExecution(conn, arn),
		Timeout: timeout,
		Delay:   2 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*lambda.GetDurableExecutionOutput); ok {
		return output, err
	}

	return nil, err
}

func findFunctionByName(ctx context.Context, conn *lambda.Client, name string) (*lambda.GetFunctionOutput, error) {
	input := lambda.GetFunctionInput{
		FunctionName: aws.String(name),
	}

	return findFunction(ctx, conn, &input)
}

func findFunction(ctx context.Context, conn *lambda.Client, input *lambda.GetFunctionInput) (*lambda.GetFunctionOutput, error) {
	output, err := conn.GetFunction(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.Code == nil || output.Configuration == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func findFunctionConfigurationByTwoPartKey(ctx context.Context, conn *lambda.Client, name, qualifier string) (*lambda.GetFunctionConfigurationOutput, error) {
	input := lambda.GetFunctionConfigurationInput{
		FunctionName: aws.String(name),
	}
	if qualifier != "" {
		input.Qualifier = aws.String(qualifier)
	}

	return findFunctionConfiguration(ctx, conn, &input)
}

func findFunctionConfiguration(ctx context.Context, conn *lambda.Client, input *lambda.GetFunctionConfigurationInput) (*lambda.GetFunctionConfigurationOutput, error) {
	output, err := conn.GetFunctionConfiguration(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func findLatestFunctionVersionByName(ctx context.Context, conn *lambda.Client, name string) (*awstypes.FunctionConfiguration, error) {
	input := lambda.ListVersionsByFunctionInput{
		FunctionName: aws.String(name),
		MaxItems:     aws.Int32(listVersionsMaxItems),
	}
	var output *awstypes.FunctionConfiguration

	pages := lambda.NewListVersionsByFunctionPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if err != nil {
			return output, err
		}

		if len(page.Versions) > 0 && page.NextMarker == nil {
			// List is sorted from oldest to latest.
			output = &page.Versions[len(page.Versions)-1]
		}
	}

	if output == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func findFunctionConcurrencyByName(ctx context.Context, conn *lambda.Client, name string) (*lambda.GetFunctionConcurrencyOutput, error) {
	input := lambda.GetFunctionConcurrencyInput{
		FunctionName: aws.String(name),
	}

	return findFunctionConcurrency(ctx, conn, &input)
}

func findFunctionConcurrency(ctx context.Context, conn *lambda.Client, input *lambda.GetFunctionConcurrencyInput) (*lambda.GetFunctionConcurrencyOutput, error) {
	output, err := conn.GetFunctionConcurrency(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

// replaceSecurityGroupsOnDestroy sets the VPC configuration security groups
// prior to resource destruction
//
// This function is called when the replace_security_groups_on_destroy
// argument is set. If the replacement_security_group_ids attribute is set,
// those values will be used as replacements. Otherwise, the default
// security group is used.
//
// Configuring this option can decrease destroy times for the security
// groups included in the VPC configuration block during normal operation
// by freeing them from association with ENI's left behind after destruction
// of the function.
func replaceSecurityGroupsOnDestroy(ctx context.Context, d *schema.ResourceData, meta any) error {
	conn := meta.(*conns.AWSClient).LambdaClient(ctx)
	ec2Conn := meta.(*conns.AWSClient).EC2Client(ctx)

	var sgIDs []string
	var vpcID string
	if v, ok := d.GetOk(names.AttrVPCConfig); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		tfMap := v.([]any)[0].(map[string]any)
		sgIDs = flex.ExpandStringValueSet(tfMap[names.AttrSecurityGroupIDs].(*schema.Set))
		vpcID = tfMap[names.AttrVPCID].(string)
	} else { // empty VPC config, nothing to do
		return nil
	}

	if len(sgIDs) == 0 { // no security groups, nothing to do
		return nil
	}

	var replacementSGIDs []string
	if v, ok := d.GetOk("replacement_security_group_ids"); ok {
		replacementSGIDs = flex.ExpandStringValueSet(v.(*schema.Set))
	} else {
		defaultSG, err := tfec2.FindSecurityGroupByNameAndVPCID(ctx, ec2Conn, "default", vpcID)
		if err != nil || defaultSG == nil {
			return fmt.Errorf("finding VPC (%s) default security group: %w", vpcID, err)
		}
		replacementSGIDs = []string{aws.ToString(defaultSG.GroupId)}
	}

	input := &lambda.UpdateFunctionConfigurationInput{
		FunctionName: aws.String(d.Id()),
		VpcConfig: &awstypes.VpcConfig{
			SecurityGroupIds: replacementSGIDs,
		},
	}

	deleteTimeout := d.Timeout(schema.TimeoutDelete)
	propagationTimeout := functionPropagationTimeout
	if d.Get("use_resource_timeout_for_propagation").(bool) {
		propagationTimeout = deleteTimeout
	}

	if _, err := retryFunctionOp(ctx, propagationTimeout, func() (*lambda.UpdateFunctionConfigurationOutput, error) {
		return conn.UpdateFunctionConfiguration(ctx, input)
	}); err != nil {
		return fmt.Errorf("updating Lambda Function (%s) configuration: %w", d.Id(), err)
	}

	if _, err := waitFunctionUpdated(ctx, conn, d.Id(), deleteTimeout); err != nil {
		return fmt.Errorf("waiting for Lambda Function (%s) configuration update: %w", d.Id(), err)
	}

	return nil
}

func statusFunctionLastUpdateStatus(conn *lambda.Client, name string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findFunctionByName(ctx, conn, name)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output.Configuration, string(output.Configuration.LastUpdateStatus), nil
	}
}

func statusFunctionState(conn *lambda.Client, name string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findFunctionByName(ctx, conn, name)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output.Configuration, string(output.Configuration.State), nil
	}
}

func statusFunctionConfigurationLastUpdateStatus(conn *lambda.Client, name, qualifier string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findFunctionConfigurationByTwoPartKey(ctx, conn, name, qualifier)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		// "LastUpdateStatus":null can be returned (when SnapStart is enabled?).
		// lambda.NewFunctionUpdatedWaiter handles this as a retryable status.
		status := output.LastUpdateStatus
		if status == "" {
			status = awstypes.LastUpdateStatusInProgress
		}

		return output, string(status), nil
	}
}

func waitFunctionCreated(ctx context.Context, conn *lambda.Client, name string, timeout time.Duration) (*awstypes.FunctionConfiguration, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.StatePending),
		Target:  enum.Slice(awstypes.StateActive, awstypes.StateActiveNonInvocable),
		Refresh: statusFunctionState(conn, name),
		Timeout: timeout,
		Delay:   5 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.FunctionConfiguration); ok {
		retry.SetLastError(err, fmt.Errorf("%s: %s", string(output.StateReasonCode), aws.ToString(output.StateReason)))

		return output, err
	}

	return nil, err
}

func waitFunctionUpdated(ctx context.Context, conn *lambda.Client, name string, timeout time.Duration) (*awstypes.FunctionConfiguration, error) { //nolint:unparam
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.LastUpdateStatusInProgress),
		Target:  enum.Slice(awstypes.LastUpdateStatusSuccessful),
		Refresh: statusFunctionLastUpdateStatus(conn, name),
		Timeout: timeout,
		Delay:   5 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.FunctionConfiguration); ok {
		retry.SetLastError(err, fmt.Errorf("%s: %s", string(output.LastUpdateStatusReasonCode), aws.ToString(output.LastUpdateStatusReason)))

		return output, err
	}

	return nil, err
}

func waitFunctionConfigurationUpdated(ctx context.Context, conn *lambda.Client, name, qualifier string, timeout time.Duration) (*lambda.GetFunctionConfigurationOutput, error) { //nolint:unparam
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.LastUpdateStatusInProgress),
		Target:  enum.Slice(awstypes.LastUpdateStatusSuccessful),
		Refresh: statusFunctionConfigurationLastUpdateStatus(conn, name, qualifier),
		Timeout: timeout,
		Delay:   5 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*lambda.GetFunctionConfigurationOutput); ok {
		retry.SetLastError(err, fmt.Errorf("%s: %s", string(output.LastUpdateStatusReasonCode), aws.ToString(output.LastUpdateStatusReason)))

		return output, err
	}

	return nil, err
}

func waitFunctionDeleted(ctx context.Context, conn *lambda.Client, name string, timeout time.Duration) (*lambda.GetFunctionOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.StateActive, awstypes.StateActiveNonInvocable, awstypes.StatePending, awstypes.StateInactive, awstypes.StateFailed, awstypes.StateDeleting),
		Target:  []string{},
		Refresh: statusFunctionState(conn, name),
		Timeout: timeout,
		Delay:   5 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.FunctionConfiguration); ok {
		return &lambda.GetFunctionOutput{Configuration: output}, err
	}

	return nil, err
}

// retryFunctionOp retries a Lambda Function Create or Update operation.
// It handles IAM eventual consistency and EC2 throttling.
type functionCU interface {
	lambda.CreateFunctionOutput | lambda.UpdateFunctionConfigurationOutput
}

func retryFunctionOp[T functionCU](ctx context.Context, timeout time.Duration, f func() (*T, error)) (*T, error) {
	output, err := tfresource.RetryWhen(ctx, timeout,
		func(ctx context.Context) (any, error) {
			return f()
		},
		func(err error) (bool, error) {
			if errs.IsAErrorMessageContains[*awstypes.InvalidParameterValueException](err, "The role defined for the function cannot be assumed by Lambda") {
				return true, err
			}

			if errs.IsAErrorMessageContains[*awstypes.InvalidParameterValueException](err, "The provided execution role does not have permissions") {
				return true, err
			}
			if errs.IsAErrorMessageContains[*awstypes.InvalidParameterValueException](err, "throttled by EC2") {
				return true, err
			}
			if errs.IsAErrorMessageContains[*awstypes.InvalidParameterValueException](err, "Lambda was unable to configure access to your environment variables because the KMS key is invalid for CreateGrant") {
				return true, err
			}

			if errs.IsA[*awstypes.ResourceConflictException](err) {
				return true, err
			}

			return false, err
		},
	)

	// Additional retries when throttled.
	if errs.IsAErrorMessageContains[*awstypes.InvalidParameterValueException](err, "throttled by EC2") {
		const (
			functionExtraThrottlingTimeout = 9 * time.Minute
		)
		output, err = tfresource.RetryWhen(ctx, functionExtraThrottlingTimeout,
			func(ctx context.Context) (any, error) {
				return f()
			},
			func(err error) (bool, error) {
				if errs.IsAErrorMessageContains[*awstypes.InvalidParameterValueException](err, "throttled by EC2") {
					return true, err
				}

				return false, err
			},
		)
	}

	if err != nil {
		return nil, err
	}

	return output.(*T), err
}

func checkHandlerRuntimeForZipFunction(_ context.Context, d *schema.ResourceDiff, meta any) error {
	packageType := d.Get("package_type").(string)
	_, handlerOk := d.GetOk("handler")
	_, runtimeOk := d.GetOk("runtime")

	if packageType == string(awstypes.PackageTypeZip) && (!handlerOk || !runtimeOk) {
		return fmt.Errorf("handler and runtime must be set when PackageType is Zip")
	}
	return nil
}

// checkRuntimeConfig requires runtime_config when runtime is "custom", and a Zip package with runtime = "custom"
// when runtime_config is set.
// Lambda needs RuntimeConfig for a customer-managed runtime and has no way to remove it, and it ignores
// RuntimeConfig for any other runtime, so other combinations can't converge.
func checkRuntimeConfig(_ context.Context, d *schema.ResourceDiff, meta any) error {
	if !d.NewValueKnown("runtime_config") {
		return nil
	}

	_, runtimeConfigOk := d.GetOk("runtime_config")

	// Customer-managed runtimes are only supported for .zip file archives.
	if runtimeConfigOk && d.NewValueKnown("package_type") && awstypes.PackageType(d.Get("package_type").(string)) != awstypes.PackageTypeZip {
		return fmt.Errorf("runtime_config can only be set when package_type is %q", awstypes.PackageTypeZip)
	}

	if !d.NewValueKnown("runtime") {
		return nil
	}

	runtime := awstypes.Runtime(d.Get("runtime").(string))

	if runtime == awstypes.RuntimeCustom && !runtimeConfigOk {
		return fmt.Errorf("runtime_config must be set when runtime is %q", awstypes.RuntimeCustom)
	}

	if runtime != awstypes.RuntimeCustom && runtimeConfigOk {
		return fmt.Errorf("runtime_config can only be set when runtime is %q", awstypes.RuntimeCustom)
	}

	return nil
}

func updateComputedAttributesOnPublish(_ context.Context, d *schema.ResourceDiff, meta any) error {
	configChanged := needsFunctionConfigUpdate(d)
	codeChanged := needsFunctionCodeUpdate(d)
	if codeChanged {
		d.SetNewComputed("last_modified")
	}

	publish := d.Get("publish").(bool)
	publishChanged := d.HasChange("publish")
	if publish && (configChanged || codeChanged || publishChanged) {
		d.SetNewComputed(names.AttrVersion)
		d.SetNewComputed("qualified_arn")
		d.SetNewComputed("qualified_invoke_arn")
	}
	return nil
}

func needsFunctionCodeUpdate(d sdkv2.ResourceDiffer) bool {
	return d.HasChange("filename") ||
		d.HasChange("code_sha256") ||
		d.HasChange("source_code_hash") ||
		d.HasChange(names.AttrS3Bucket) ||
		d.HasChange("s3_key") ||
		d.HasChange("s3_object_version") ||
		d.HasChange("source_kms_key_arn") ||
		d.HasChange("image_uri") ||
		d.HasChange("architectures")
}

func hasChangeForLoggingConfigLogLevel(d sdkv2.ResourceDiffer, key string, logFormatHasChange bool) bool {
	if d.HasChange(key) {
		oldValue, newValue := d.GetChange(key)
		suppressed := suppressLoggingConfigUnspecifiedLogLevelsPrimitive(key, oldValue.(string), newValue.(string), logFormatHasChange)
		return !suppressed
	} else {
		return false
	}
}

func needsFunctionConfigUpdate(d sdkv2.ResourceDiffer) bool {
	return d.HasChange("accelerator_config") ||
		d.HasChange(names.AttrDescription) ||
		d.HasChange("handler") ||
		d.HasChange("file_system_config") ||
		d.HasChange("image_config") ||
		d.HasChange("logging_config.0.log_format") ||
		d.HasChange("logging_config.0.log_group") ||
		hasChangeForLoggingConfigLogLevel(d, "logging_config.0.application_log_level", d.HasChange("logging_config.0.log_format")) ||
		hasChangeForLoggingConfigLogLevel(d, "logging_config.0.system_log_level", d.HasChange("logging_config.0.log_format")) ||
		d.HasChange("memory_size") ||
		d.HasChange(names.AttrRole) ||
		d.HasChange(names.AttrTimeout) ||
		d.HasChange(names.AttrKMSKeyARN) ||
		d.HasChange("layers") ||
		d.HasChange("dead_letter_config") ||
		d.HasChange("durable_config") ||
		d.HasChange("snap_start") ||
		d.HasChange("tracing_config") ||
		d.HasChange("vpc_config.0.ipv6_allowed_for_dual_stack") ||
		d.HasChange("vpc_config.0.security_group_ids") ||
		d.HasChange("vpc_config.0.subnet_ids") ||
		d.HasChange("runtime") ||
		d.HasChange("runtime_config") ||
		d.HasChange(names.AttrEnvironment) ||
		d.HasChange("ephemeral_storage") ||
		d.HasChange("capacity_provider_config") ||
		d.HasChange("publish_to")
}

// See https://docs.aws.amazon.com/apigateway/latest/developerguide/set-up-lambda-custom-integrations.html.
func invokeARN(ctx context.Context, c *conns.AWSClient, functionOrAliasARN string) string {
	return c.RegionalARNWithAccount(ctx, "apigateway", "lambda", "path/2015-03-31/functions/"+functionOrAliasARN+"/invocations")
}

// See https://aws.amazon.com/blogs/compute/building-responsive-apis-with-amazon-api-gateway-response-streaming/
func responseStreamingInvokeARN(ctx context.Context, c *conns.AWSClient, functionOrAliasARN string) string {
	return c.RegionalARNWithAccount(ctx, "apigateway", "lambda", "path/2021-11-15/functions/"+functionOrAliasARN+"/response-streaming-invocations")
}

// SignerServiceIsAvailable returns whether the AWS Signer service is available in the specified AWS Region.
// The AWS SDK endpoints package does not support Signer.
// See https://docs.aws.amazon.com/general/latest/gr/signer.html#signer_lambda_region.
func signerServiceIsAvailable(region string) bool {
	availableRegions := map[string]struct{}{
		endpoints.UsEast1RegionID:      {},
		endpoints.UsEast2RegionID:      {},
		endpoints.UsWest1RegionID:      {},
		endpoints.UsWest2RegionID:      {},
		endpoints.AfSouth1RegionID:     {},
		endpoints.ApEast1RegionID:      {},
		endpoints.ApSouth1RegionID:     {},
		endpoints.ApNortheast2RegionID: {},
		endpoints.ApSoutheast1RegionID: {},
		endpoints.ApSoutheast2RegionID: {},
		endpoints.ApNortheast1RegionID: {},
		endpoints.CaCentral1RegionID:   {},
		endpoints.EuCentral1RegionID:   {},
		endpoints.EuWest1RegionID:      {},
		endpoints.EuWest2RegionID:      {},
		endpoints.EuSouth1RegionID:     {},
		endpoints.EuWest3RegionID:      {},
		endpoints.EuNorth1RegionID:     {},
		endpoints.MeSouth1RegionID:     {},
		endpoints.SaEast1RegionID:      {},
		endpoints.UsGovEast1RegionID:   {},
		endpoints.UsGovWest1RegionID:   {},
	}
	_, ok := availableRegions[region]

	return ok
}

func flattenCapacityProviderConfig(apiObject *awstypes.CapacityProviderConfig) []any {
	if apiObject == nil {
		return nil
	}

	innerMap := make(map[string]any)
	if apiObject.LambdaManagedInstancesCapacityProviderConfig != nil {
		innerMap["capacity_provider_arn"] = apiObject.LambdaManagedInstancesCapacityProviderConfig.CapacityProviderArn

		if apiObject.LambdaManagedInstancesCapacityProviderConfig.ExecutionEnvironmentMemoryGiBPerVCpu != nil {
			innerMap["execution_environment_memory_gib_per_vcpu"] = apiObject.LambdaManagedInstancesCapacityProviderConfig.ExecutionEnvironmentMemoryGiBPerVCpu
		}

		if apiObject.LambdaManagedInstancesCapacityProviderConfig.PerExecutionEnvironmentMaxConcurrency != nil {
			innerMap["per_execution_environment_max_concurrency"] = apiObject.LambdaManagedInstancesCapacityProviderConfig.PerExecutionEnvironmentMaxConcurrency
		}
	}

	out := map[string]any{
		"lambda_managed_instances_capacity_provider_config": []any{innerMap},
	}

	return []any{out}
}

func expandCapacityProviderConfig(tfList []any) *awstypes.CapacityProviderConfig {
	if len(tfList) == 0 {
		return nil
	}

	var out awstypes.CapacityProviderConfig
	m := tfList[0].(map[string]any)
	if v, ok := m["lambda_managed_instances_capacity_provider_config"]; ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		im := v.([]any)[0].(map[string]any)
		var lmic awstypes.LambdaManagedInstancesCapacityProviderConfig
		if val, ok := im["capacity_provider_arn"].(string); ok && v != "" {
			lmic.CapacityProviderArn = aws.String(val)
		}

		if val, ok := im["execution_environment_memory_gib_per_vcpu"].(float64); ok && val != 0 {
			lmic.ExecutionEnvironmentMemoryGiBPerVCpu = aws.Float64(val)
		}

		if val, ok := im["per_execution_environment_max_concurrency"].(int); ok && val != 0 {
			lmic.PerExecutionEnvironmentMaxConcurrency = aws.Int32(int32(val))
		}

		out.LambdaManagedInstancesCapacityProviderConfig = &lmic
	}

	return &out
}

func flattenEnvironment(apiObject *awstypes.EnvironmentResponse) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.Variables; v != nil {
		tfMap["variables"] = aws.StringMap(v)
	}

	return []any{tfMap}
}

func flattenFileSystemConfigs(apiObjects []awstypes.FileSystemConfig) []any {
	tfList := make([]any, 0, len(apiObjects))

	for _, apiObject := range apiObjects {
		tfMap := make(map[string]any)
		tfMap[names.AttrARN] = aws.ToString(apiObject.Arn)
		tfMap["local_mount_path"] = aws.ToString(apiObject.LocalMountPath)

		tfList = append(tfList, tfMap)
	}

	return tfList
}

func expandFileSystemConfigs(tfList []any) []awstypes.FileSystemConfig {
	apiObjects := make([]awstypes.FileSystemConfig, 0, len(tfList))

	for _, tfMapRaw := range tfList {
		tfMap := tfMapRaw.(map[string]any)
		apiObjects = append(apiObjects, awstypes.FileSystemConfig{
			Arn:            aws.String(tfMap[names.AttrARN].(string)),
			LocalMountPath: aws.String(tfMap["local_mount_path"].(string)),
		})
	}

	return apiObjects
}

func expandDurableConfigs(tfList []any) *awstypes.DurableConfig {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap := tfList[0].(map[string]any)
	apiObject := &awstypes.DurableConfig{
		ExecutionTimeout:      aws.Int32(int32(tfMap["execution_timeout"].(int))),
		RetentionPeriodInDays: aws.Int32(int32(tfMap[names.AttrRetentionPeriod].(int))),
	}

	if v, ok := tfMap[names.AttrKMSKeyARN].(string); ok && v != "" {
		apiObject.KMSKeyArn = aws.String(v)
	}

	return apiObject
}

func flattenDurableConfig(apiObject *awstypes.DurableConfig) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.ExecutionTimeout; v != nil {
		tfMap["execution_timeout"] = aws.ToInt32(v)
	}

	if v := apiObject.KMSKeyArn; v != nil {
		tfMap[names.AttrKMSKeyARN] = aws.ToString(v)
	}

	if v := apiObject.RetentionPeriodInDays; v != nil {
		tfMap[names.AttrRetentionPeriod] = aws.ToInt32(v)
	}

	if len(tfMap) == 0 {
		return nil
	}

	return []any{tfMap}
}

func flattenImageConfig(apiObject *awstypes.ImageConfigResponse) []any {
	tfMap := make(map[string]any)

	if apiObject == nil || apiObject.Error != nil || apiObject.ImageConfig == nil {
		return nil
	}

	tfMap["command"] = apiObject.ImageConfig.Command
	tfMap["entry_point"] = apiObject.ImageConfig.EntryPoint
	tfMap["working_directory"] = apiObject.ImageConfig.WorkingDirectory

	return []any{tfMap}
}

func expandImageConfigs(tfList []any) *awstypes.ImageConfig {
	apiObject := &awstypes.ImageConfig{}

	// only one image_config block is allowed
	if len(tfList) == 1 && tfList[0] != nil {
		tfMap := tfList[0].(map[string]any)

		if len(tfMap["entry_point"].([]any)) > 0 {
			apiObject.EntryPoint = flex.ExpandStringValueList(tfMap["entry_point"].([]any))
		}

		if len(tfMap["command"].([]any)) > 0 {
			apiObject.Command = flex.ExpandStringValueList(tfMap["command"].([]any))
		}

		apiObject.WorkingDirectory = aws.String(tfMap["working_directory"].(string))
	}

	return apiObject
}

func expandLoggingConfig(tfList []any) *awstypes.LoggingConfig {
	apiObject := &awstypes.LoggingConfig{}

	if len(tfList) == 1 && tfList[0] != nil {
		tfMap := tfList[0].(map[string]any)

		if v := tfMap["application_log_level"].(string); len(v) > 0 {
			apiObject.ApplicationLogLevel = awstypes.ApplicationLogLevel(v)
		}

		if v := tfMap["log_format"].(string); len(v) > 0 {
			apiObject.LogFormat = awstypes.LogFormat(v)
		}

		if v := tfMap["log_group"].(string); len(v) > 0 {
			apiObject.LogGroup = aws.String(v)
		}

		if v := tfMap["system_log_level"].(string); len(v) > 0 {
			apiObject.SystemLogLevel = awstypes.SystemLogLevel(v)
		}
	}

	return apiObject
}

func flattenLoggingConfig(apiObject *awstypes.LoggingConfig) []map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"application_log_level": apiObject.ApplicationLogLevel,
		"log_format":            apiObject.LogFormat,
		"log_group":             aws.ToString(apiObject.LogGroup),
		"system_log_level":      apiObject.SystemLogLevel,
	}

	return []map[string]any{tfMap}
}

// Suppress diff if log levels have not been specified, unless log_format has changed
func suppressLoggingConfigUnspecifiedLogLevels(k, old, new string, d *schema.ResourceData) bool {
	return suppressLoggingConfigUnspecifiedLogLevelsPrimitive(k, old, new, d.HasChanges("logging_config.0.log_format"))
}

func suppressLoggingConfigUnspecifiedLogLevelsPrimitive(_, old, new string, logFormatHasChanges bool) bool { //nolint:unparam
	if logFormatHasChanges {
		return false
	}
	if old != "" && new == "" {
		return true
	}
	return false
}

func flattenAcceleratorConfig(apiObject *awstypes.AcceleratorConfig) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"accelerator_memory_size": int(apiObject.AcceleratorMemorySize),
	}

	return []any{tfMap}
}

func flattenEphemeralStorage(apiObject *awstypes.EphemeralStorage) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := make(map[string]any)
	tfMap[names.AttrSize] = aws.ToInt32(apiObject.Size)

	return []any{tfMap}
}

func expandFunctionRuntimeConfig(tfList []any) *awstypes.FunctionRuntimeConfig {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap := tfList[0].(map[string]any)

	return &awstypes.FunctionRuntimeConfig{
		RuntimeAlias: aws.String(tfMap["runtime_alias"].(string)),
		RuntimeArn:   aws.String(tfMap["runtime_arn"].(string)),
	}
}

func flattenFunctionRuntimeConfig(apiObject *awstypes.FunctionRuntimeConfig) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"runtime_alias": aws.ToString(apiObject.RuntimeAlias),
		"runtime_arn":   aws.ToString(apiObject.RuntimeArn),
	}

	return []any{tfMap}
}

// runtimeNameMatchesARN returns whether name is the name of the runtime with the specified ARN
// in the specified account and Region. Lambda accepts a runtime name for a runtime in the caller's
// account and Region, and returns the runtime ARN.
func runtimeNameMatchesARN(name, runtimeARN, accountID, region string) bool {
	if name == "" || arn.IsARN(name) {
		return false
	}

	v, err := arn.Parse(runtimeARN)
	if err != nil {
		return false
	}

	return v.Service == names.LambdaEndpointID && v.AccountID == accountID && v.Region == region && v.Resource == "runtime/"+name
}

func expandSnapStart(tfList []any) *awstypes.SnapStart {
	apiObject := &awstypes.SnapStart{
		ApplyOn: awstypes.SnapStartApplyOnNone,
	}

	if len(tfList) == 1 && tfList[0] != nil {
		tfMap := tfList[0].(map[string]any)
		apiObject.ApplyOn = awstypes.SnapStartApplyOn(tfMap["apply_on"].(string))
	}

	return apiObject
}

func flattenSnapStart(apiObject *awstypes.SnapStartResponse) []any {
	if apiObject == nil {
		return nil
	}

	if apiObject.ApplyOn == awstypes.SnapStartApplyOnNone {
		return nil
	}

	tfMap := map[string]any{
		"apply_on":            apiObject.ApplyOn,
		"optimization_status": apiObject.OptimizationStatus,
	}

	return []any{tfMap}
}

// Non-API attributes (which cannot be refreshed via AWS API calls) in the state are updated even if the update fails.
// Therefore, reset them to the previous value when the update fails.
// https://developer.hashicorp.com/terraform/plugin/framework/diagnostics#how-errors-affect-state
func resetNonRefreshableAttributes(d *schema.ResourceData) {
	for _, key := range []string{names.AttrS3Bucket, "s3_key", "s3_object_version", "source_code_hash", "filename"} {
		if d.HasChange(key) {
			old, _ := d.GetChange(key)
			d.Set(key, old)
		}
	}
}

func resourceFunctionFlatten(ctx context.Context, awsClient *conns.AWSClient, d *schema.ResourceData, output *lambda.GetFunctionOutput, input lambda.GetFunctionInput, hasQualifier bool) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := awsClient.LambdaClient(ctx)
	// If Qualifier is specified, GetFunction will return nil for Concurrency.
	// Need to fetch it separately using GetFunctionConcurrency.
	if output.Concurrency == nil && input.Qualifier != nil {
		outputGFC, err := findFunctionConcurrencyByName(ctx, conn, d.Id())

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading Lambda Function (%s) concurrency: %s", d.Id(), err)
		}

		output.Concurrency = &awstypes.Concurrency{
			ReservedConcurrentExecutions: outputGFC.ReservedConcurrentExecutions,
		}
	}

	function := output.Configuration
	functionCode := output.Code
	if err := d.Set("accelerator_config", flattenAcceleratorConfig(function.AcceleratorConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting accelerator_config: %s", err)
	}

	d.Set("architectures", function.Architectures)
	functionARN := aws.ToString(function.FunctionArn)
	d.Set(names.AttrARN, functionARN)
	if err := d.Set("capacity_provider_config", flattenCapacityProviderConfig(function.CapacityProviderConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting capacity_provider_config: %s", err)
	}
	d.Set("code_sha256", function.CodeSha256)
	if function.DeadLetterConfig != nil && function.DeadLetterConfig.TargetArn != nil {
		if err := d.Set("dead_letter_config", []any{
			map[string]any{
				names.AttrTargetARN: aws.ToString(function.DeadLetterConfig.TargetArn),
			},
		}); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting dead_letter_config: %s", err)
		}
	} else {
		d.Set("dead_letter_config", []any{})
	}
	if function.DurableConfig != nil {
		if err := d.Set("durable_config", flattenDurableConfig(function.DurableConfig)); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting durable_config: %s", err)
		}
	} else {
		d.Set("durable_config", []any{})
	}
	d.Set(names.AttrDescription, function.Description)
	if err := d.Set(names.AttrEnvironment, flattenEnvironment(function.Environment)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting environment: %s", err)
	}
	if err := d.Set("ephemeral_storage", flattenEphemeralStorage(function.EphemeralStorage)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting ephemeral_storage: %s", err)
	}
	if err := d.Set("file_system_config", flattenFileSystemConfigs(function.FileSystemConfigs)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting file_system_config: %s", err)
	}
	d.Set("handler", function.Handler)
	if err := d.Set("image_config", flattenImageConfig(function.ImageConfigResponse)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting image_config: %s", err)
	}
	if output.Code != nil {
		d.Set("image_uri", output.Code.ImageUri)
	}
	d.Set("invoke_arn", invokeARN(ctx, awsClient, functionARN))
	d.Set(names.AttrKMSKeyARN, function.KMSKeyArn)
	d.Set("last_modified", function.LastModified)
	if err := d.Set("layers", flattenLayers(function.Layers)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting layers: %s", err)
	}
	if err := d.Set("logging_config", flattenLoggingConfig(function.LoggingConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting logging_config: %s", err)
	}
	d.Set("memory_size", function.MemorySize)
	d.Set("package_type", function.PackageType)
	if output.Concurrency != nil {
		d.Set("reserved_concurrent_executions", output.Concurrency.ReservedConcurrentExecutions)
	} else {
		d.Set("reserved_concurrent_executions", -1)
	}
	d.Set("response_streaming_invoke_arn", responseStreamingInvokeARN(ctx, awsClient, functionARN))
	d.Set(names.AttrRole, function.Role)
	d.Set("runtime", function.Runtime)
	// Lambda only uses RuntimeConfig when runtime is "custom".
	if function.Runtime == awstypes.RuntimeCustom {
		runtimeConfig := flattenFunctionRuntimeConfig(function.RuntimeConfig)
		// Keep a configured runtime name instead of the ARN that Lambda returns for it.
		if len(runtimeConfig) > 0 {
			tfMap := runtimeConfig[0].(map[string]any)
			if v := d.Get("runtime_config.0.runtime_arn").(string); runtimeNameMatchesARN(v, tfMap["runtime_arn"].(string), awsClient.AccountID(ctx), awsClient.Region(ctx)) {
				tfMap["runtime_arn"] = v
			}
		}
		if err := d.Set("runtime_config", runtimeConfig); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting runtime_config: %s", err)
		}
	} else {
		d.Set("runtime_config", nil)
	}
	d.Set("signing_job_arn", function.SigningJobArn)
	d.Set("signing_profile_version_arn", function.SigningProfileVersionArn)
	// Support in-place update of non-refreshable attribute.
	d.Set(names.AttrSkipDestroy, d.Get(names.AttrSkipDestroy))
	if err := d.Set("snap_start", flattenSnapStart(function.SnapStart)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting snap_start: %s", err)
	}
	d.Set("source_code_hash", d.Get("source_code_hash"))
	d.Set("source_code_size", function.CodeSize)
	d.Set("source_kms_key_arn", functionCode.SourceKMSKeyArn)
	d.Set(names.AttrTimeout, function.Timeout)
	tracingConfigMode := awstypes.TracingModePassThrough
	if function.TracingConfig != nil {
		tracingConfigMode = function.TracingConfig.Mode
	}
	if err := d.Set("tracing_config", []any{
		map[string]any{
			names.AttrMode: string(tracingConfigMode),
		},
	}); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting tracing_config: %s", err)
	}
	if function.TenancyConfig != nil {
		if err := d.Set("tenancy_config", []any{
			map[string]any{
				"tenant_isolation_mode": string(function.TenancyConfig.TenantIsolationMode),
			},
		}); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting tenancy_config: %s", err)
		}
	}
	if err := d.Set(names.AttrVPCConfig, flattenVPCConfigResponse(function.VpcConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting vpc_config: %s", err)
	}

	if hasQualifier {
		d.Set("qualified_arn", functionARN)
		d.Set("qualified_invoke_arn", invokeARN(ctx, awsClient, functionARN))
		d.Set(names.AttrVersion, function.Version)
	} else {
		latest, err := findLatestFunctionVersionByName(ctx, conn, d.Id())

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading Lambda Function (%s) latest version: %s", d.Id(), err)
		}

		qualifiedARN := aws.ToString(latest.FunctionArn)
		d.Set("qualified_arn", qualifiedARN)
		d.Set("qualified_invoke_arn", invokeARN(ctx, awsClient, qualifiedARN))
		d.Set(names.AttrVersion, latest.Version)

		setTagsOut(ctx, output.Tags)
	}

	// Currently, this functionality is only enabled in AWS Commercial & AWS GovCloud (US)
	// partitions and other partitions return ambiguous error codes.
	// Currently this functionality is not enabled in all Regions and returns ambiguous error codes
	// (e.g. AccessDeniedException), so we cannot just ignore the error as we would typically.
	if partition, region := awsClient.Partition(ctx), awsClient.Region(ctx); (partition == endpoints.AwsPartitionID || partition == endpoints.AwsUsGovPartitionID) && signerServiceIsAvailable(region) {
		var codeSigningConfigARN string

		// Code Signing is only supported on zip packaged lambda functions.
		if function.PackageType == awstypes.PackageTypeZip {
			input := lambda.GetFunctionCodeSigningConfigInput{
				FunctionName: aws.String(d.Id()),
			}

			output, err := conn.GetFunctionCodeSigningConfig(ctx, &input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "reading Lambda Function (%s) code signing config: %s", d.Id(), err)
			}

			if output != nil {
				codeSigningConfigARN = aws.ToString(output.CodeSigningConfigArn)
			}
		}

		d.Set("code_signing_config_arn", codeSigningConfigARN)
	}

	return diags
}
