// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package s3control

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3control"
	"github.com/aws/aws-sdk-go-v2/service/s3control/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_s3control_storage_lens_configuration", name="Storage Lens Configuration")
// @Tags
func resourceStorageLensConfiguration() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceStorageLensConfigurationCreate,
		ReadWithoutTimeout:   resourceStorageLensConfigurationRead,
		UpdateWithoutTimeout: resourceStorageLensConfigurationUpdate,
		DeleteWithoutTimeout: resourceStorageLensConfigurationDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			s3BucketDestinationSchema := func() *schema.Schema {
				return &schema.Schema{
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrAccountID: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: verify.ValidAccountID,
							},
							names.AttrARN: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: verify.ValidARN,
							},
							"encryption": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"sse_kms": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrKeyID: {
														Type:         schema.TypeString,
														Required:     true,
														ValidateFunc: verify.ValidARN,
													},
												},
											},
										},
										"sse_s3": {
											Type:     schema.TypeList,
											Optional: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{},
											},
										},
									},
								},
							},
							names.AttrFormat: {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[types.Format](),
							},
							"output_schema_version": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[types.OutputSchemaVersion](),
							},
							names.AttrPrefix: {
								Type:     schema.TypeString,
								Optional: true,
							},
						},
					},
				}
			}
			storageLensTableDestinationSchema := func() *schema.Schema {
				return &schema.Schema{
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrEnabled: {
								Type:     schema.TypeBool,
								Required: true,
							},
							"encryption": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"sse_kms": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrKeyID: {
														Type:         schema.TypeString,
														Required:     true,
														ValidateFunc: verify.ValidARN,
													},
												},
											},
										},
										"sse_s3": {
											Type:     schema.TypeList,
											Optional: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{},
											},
										},
									},
								},
							},
						},
					},
				}
			}

			return map[string]*schema.Schema{
				names.AttrAccountID: {
					Type:         schema.TypeString,
					Optional:     true,
					Computed:     true,
					ForceNew:     true,
					ValidateFunc: verify.ValidAccountID,
				},
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"config_id": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"storage_lens_configuration": {
					Type:     schema.TypeList,
					Required: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"account_level": {
								Type:     schema.TypeList,
								Required: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"activity_metrics": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrEnabled: {
														Type:     schema.TypeBool,
														Optional: true,
													},
												},
											},
										},
										"advanced_cost_optimization_metrics": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrEnabled: {
														Type:     schema.TypeBool,
														Optional: true,
													},
												},
											},
										},
										"advanced_data_protection_metrics": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrEnabled: {
														Type:     schema.TypeBool,
														Optional: true,
													},
												},
											},
										},
										"advanced_performance_metrics": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrEnabled: {
														Type:     schema.TypeBool,
														Optional: true,
													},
												},
											},
										},
										"bucket_level": {
											Type:     schema.TypeList,
											Required: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													"activity_metrics": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 1,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																names.AttrEnabled: {
																	Type:     schema.TypeBool,
																	Optional: true,
																},
															},
														},
													},
													"advanced_cost_optimization_metrics": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 1,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																names.AttrEnabled: {
																	Type:     schema.TypeBool,
																	Optional: true,
																},
															},
														},
													},
													"advanced_data_protection_metrics": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 1,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																names.AttrEnabled: {
																	Type:     schema.TypeBool,
																	Optional: true,
																},
															},
														},
													},
													"advanced_performance_metrics": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 1,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																names.AttrEnabled: {
																	Type:     schema.TypeBool,
																	Optional: true,
																},
															},
														},
													},
													"detailed_status_code_metrics": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 1,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																names.AttrEnabled: {
																	Type:     schema.TypeBool,
																	Optional: true,
																},
															},
														},
													},
													"prefix_level": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 1,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																"storage_metrics": {
																	Type:     schema.TypeList,
																	Required: true,
																	MaxItems: 1,
																	Elem: &schema.Resource{
																		Schema: map[string]*schema.Schema{
																			names.AttrEnabled: {
																				Type:     schema.TypeBool,
																				Optional: true,
																			},
																			"selection_criteria": {
																				Type:     schema.TypeList,
																				Optional: true,
																				MaxItems: 1,
																				Elem: &schema.Resource{
																					Schema: map[string]*schema.Schema{
																						"delimiter": {
																							Type:     schema.TypeString,
																							Optional: true,
																						},
																						"max_depth": {
																							Type:     schema.TypeInt,
																							Optional: true,
																						},
																						"min_storage_bytes_percentage": {
																							Type:         schema.TypeFloat,
																							Optional:     true,
																							ValidateFunc: validation.FloatBetween(1.0, 100),
																						},
																					},
																				},
																			},
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
										"detailed_status_code_metrics": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrEnabled: {
														Type:     schema.TypeBool,
														Optional: true,
													},
												},
											},
										},
									},
								},
							},
							"aws_org": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrARN: {
											Type:         schema.TypeString,
											Required:     true,
											ValidateFunc: verify.ValidARN,
										},
									},
								},
							},
							"cost_and_usage_reports_publish": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"prefix_level": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrEnabled: {
														Type:     schema.TypeBool,
														Required: true,
													},
													"selection_criteria": {
														Type:     schema.TypeList,
														Optional: true,
														Computed: true,
														MaxItems: 1,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																"max_depth": {
																	Type:         schema.TypeInt,
																	Optional:     true,
																	Computed:     true,
																	ValidateFunc: validation.IntBetween(1, 15),
																	RequiredWith: []string{
																		"storage_lens_configuration.0.cost_and_usage_reports_publish.0.prefix_level.0.selection_criteria.0.min_depth",
																	},
																},
																"min_depth": {
																	Type:         schema.TypeInt,
																	Optional:     true,
																	Computed:     true,
																	ValidateFunc: validation.IntBetween(1, 15),
																	RequiredWith: []string{
																		"storage_lens_configuration.0.cost_and_usage_reports_publish.0.prefix_level.0.selection_criteria.0.max_depth",
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
							"data_export": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"cloud_watch_metrics": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrEnabled: {
														Type:     schema.TypeBool,
														Required: true,
													},
												},
											},
										},
										"s3_bucket_destination":          s3BucketDestinationSchema(),
										"storage_lens_table_destination": storageLensTableDestinationSchema(),
									},
								},
							},
							"expanded_prefixes_data_export": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"s3_bucket_destination":          s3BucketDestinationSchema(),
										"storage_lens_table_destination": storageLensTableDestinationSchema(),
									},
								},
							},
							names.AttrEnabled: {
								Type:     schema.TypeBool,
								Required: true,
							},
							"exclude": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"buckets": {
											Type:     schema.TypeSet,
											Optional: true,
											Elem: &schema.Schema{
												Type:         schema.TypeString,
												ValidateFunc: verify.ValidARN,
											},
										},
										"regions": {
											Type:     schema.TypeSet,
											Optional: true,
											Elem: &schema.Schema{
												Type:         schema.TypeString,
												ValidateFunc: verify.ValidRegionName,
											},
										},
									},
								},
							},
							"include": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"buckets": {
											Type:     schema.TypeSet,
											Optional: true,
											Elem: &schema.Schema{
												Type:         schema.TypeString,
												ValidateFunc: verify.ValidARN,
											},
										},
										"regions": {
											Type:     schema.TypeSet,
											Optional: true,
											Elem: &schema.Schema{
												Type:         schema.TypeString,
												ValidateFunc: verify.ValidRegionName,
											},
										},
									},
								},
							},
							"prefix_delimiter": {
								Type:     schema.TypeString,
								Optional: true,
							},
						},
					},
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},
	}
}

func resourceStorageLensConfigurationCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3ControlClient(ctx)

	accountID := meta.(*conns.AWSClient).AccountID(ctx)
	if v, ok := d.GetOk(names.AttrAccountID); ok {
		accountID = v.(string)
	}
	configID := d.Get("config_id").(string)
	id := storageLensConfigurationCreateResourceID(accountID, configID)
	input := s3control.PutStorageLensConfigurationInput{
		AccountId: aws.String(accountID),
		ConfigId:  aws.String(configID),
		Tags:      storageLensTags(keyValueTagsFromS3Tags(ctx, getS3TagsIn(ctx))),
	}

	if v, ok := d.GetOk("storage_lens_configuration"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.StorageLensConfiguration = expandStorageLensConfiguration(v.([]any)[0].(map[string]any))
		input.StorageLensConfiguration.Id = aws.String(configID)
	}

	_, err := conn.PutStorageLensConfiguration(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating S3 Storage Lens Configuration (%s): %s", id, err)
	}

	d.SetId(id)

	return append(diags, resourceStorageLensConfigurationRead(ctx, d, meta)...)
}

func resourceStorageLensConfigurationRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3ControlClient(ctx)

	accountID, configID, err := storageLensConfigurationParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	output, err := findStorageLensConfigurationByTwoPartKey(ctx, conn, accountID, configID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] S3 Storage Lens Configuration (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading S3 Storage Lens Configuration (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrAccountID, accountID)
	d.Set(names.AttrARN, output.StorageLensArn)
	d.Set("config_id", configID)
	if err := d.Set("storage_lens_configuration", []any{flattenStorageLensConfiguration(output)}); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting storage_lens_configuration: %s", err)
	}

	tags, err := storageLensConfigurationListTags(ctx, conn, accountID, configID)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "listing tags for S3 Storage Lens Configuration (%s): %s", d.Id(), err)
	}

	setS3TagsOut(ctx, svcS3Tags(tags))

	return diags
}

func resourceStorageLensConfigurationUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3ControlClient(ctx)

	accountID, configID, err := storageLensConfigurationParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	if d.HasChangesExcept(names.AttrTags, names.AttrTagsAll) {
		input := s3control.PutStorageLensConfigurationInput{
			AccountId: aws.String(accountID),
			ConfigId:  aws.String(configID),
		}

		if v, ok := d.GetOk("storage_lens_configuration"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
			input.StorageLensConfiguration = expandStorageLensConfiguration(v.([]any)[0].(map[string]any))
			input.StorageLensConfiguration.Id = aws.String(configID)
		}

		_, err := conn.PutStorageLensConfiguration(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating S3 Storage Lens Configuration (%s): %s", d.Id(), err)
		}
	}

	if d.HasChange(names.AttrTagsAll) {
		o, n := d.GetChange(names.AttrTagsAll)

		if err := storageLensConfigurationUpdateTags(ctx, conn, accountID, configID, o, n); err != nil {
			return sdkdiag.AppendErrorf(diags, "updating S3 Storage Lens Configuration (%s) tags: %s", d.Id(), err)
		}
	}

	return append(diags, resourceStorageLensConfigurationRead(ctx, d, meta)...)
}

func resourceStorageLensConfigurationDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3ControlClient(ctx)

	accountID, configID, err := storageLensConfigurationParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	log.Printf("[DEBUG] Deleting S3 Storage Lens Configuration: %s", d.Id())
	input := s3control.DeleteStorageLensConfigurationInput{
		AccountId: aws.String(accountID),
		ConfigId:  aws.String(configID),
	}
	_, err = conn.DeleteStorageLensConfiguration(ctx, &input)

	if tfawserr.ErrHTTPStatusCodeEquals(err, http.StatusNotFound) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting S3 Storage Lens Configuration (%s): %s", d.Id(), err)
	}

	return diags
}

const storageLensConfigurationResourceIDSeparator = ":"

func storageLensConfigurationCreateResourceID(accountID, configID string) string {
	parts := []string{accountID, configID}
	id := strings.Join(parts, storageLensConfigurationResourceIDSeparator)

	return id
}

func storageLensConfigurationParseResourceID(id string) (string, string, error) {
	parts := strings.Split(id, storageLensConfigurationResourceIDSeparator)

	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return parts[0], parts[1], nil
	}

	return "", "", fmt.Errorf("unexpected format for ID (%[1]s), expected account-id%[2]sconfig-id", id, storageLensConfigurationResourceIDSeparator)
}

func findStorageLensConfigurationByTwoPartKey(ctx context.Context, conn *s3control.Client, accountID, configID string) (*types.StorageLensConfiguration, error) {
	input := s3control.GetStorageLensConfigurationInput{
		AccountId: aws.String(accountID),
		ConfigId:  aws.String(configID),
	}

	return findStorageLensConfiguration(ctx, conn, &input)
}

func findStorageLensConfiguration(ctx context.Context, conn *s3control.Client, input *s3control.GetStorageLensConfigurationInput) (*types.StorageLensConfiguration, error) {
	output, err := conn.GetStorageLensConfiguration(ctx, input)

	if tfawserr.ErrHTTPStatusCodeEquals(err, http.StatusNotFound) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.StorageLensConfiguration == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.StorageLensConfiguration, nil
}

func storageLensTags(tags tftags.KeyValueTags) []types.StorageLensTag {
	result := make([]types.StorageLensTag, 0, len(tags))

	for k, v := range tags.Map() {
		tag := types.StorageLensTag{
			Key:   aws.String(k),
			Value: aws.String(v),
		}

		result = append(result, tag)
	}

	return result
}

func keyValueTagsFromStorageLensTags(ctx context.Context, tags []types.StorageLensTag) tftags.KeyValueTags {
	m := make(map[string]*string, len(tags))

	for _, tag := range tags {
		m[aws.ToString(tag.Key)] = tag.Value
	}

	return tftags.New(ctx, m)
}

func storageLensConfigurationListTags(ctx context.Context, conn *s3control.Client, accountID, configID string, optFns ...func(*s3control.Options)) (tftags.KeyValueTags, error) {
	input := s3control.GetStorageLensConfigurationTaggingInput{
		AccountId: aws.String(accountID),
		ConfigId:  aws.String(configID),
	}

	output, err := conn.GetStorageLensConfigurationTagging(ctx, &input, optFns...)

	if err != nil {
		return tftags.New(ctx, nil), err
	}

	return keyValueTagsFromStorageLensTags(ctx, output.Tags), nil
}

func storageLensConfigurationUpdateTags(ctx context.Context, conn *s3control.Client, accountID, configID string, oldTagsMap, newTagsMap any, optFns ...func(*s3control.Options)) error {
	oldTags := tftags.New(ctx, oldTagsMap)
	newTags := tftags.New(ctx, newTagsMap)

	// We need to also consider any existing ignored tags.
	allTags, err := storageLensConfigurationListTags(ctx, conn, accountID, configID, optFns...)

	if err != nil {
		return fmt.Errorf("listing tags: %w", err)
	}

	ignoredTags := allTags.Ignore(oldTags).Ignore(newTags)

	if len(newTags)+len(ignoredTags) > 0 {
		input := s3control.PutStorageLensConfigurationTaggingInput{
			AccountId: aws.String(accountID),
			ConfigId:  aws.String(configID),
			Tags:      storageLensTags(newTags.Merge(ignoredTags)),
		}

		_, err := conn.PutStorageLensConfigurationTagging(ctx, &input, optFns...)

		if err != nil {
			return fmt.Errorf("setting tags: %w", err)
		}
	} else if len(oldTags) > 0 && len(ignoredTags) == 0 {
		input := s3control.DeleteStorageLensConfigurationTaggingInput{
			AccountId: aws.String(accountID),
			ConfigId:  aws.String(configID),
		}

		_, err := conn.DeleteStorageLensConfigurationTagging(ctx, &input, optFns...)

		if err != nil {
			return fmt.Errorf("deleting tags: %w", err)
		}
	}

	return nil
}

func expandStorageLensConfiguration(tfMap map[string]any) *types.StorageLensConfiguration {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensConfiguration{}

	if v, ok := tfMap["account_level"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AccountLevel = expandAccountLevel(v[0].(map[string]any))
	}

	if v, ok := tfMap["aws_org"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AwsOrg = expandStorageLensAwsOrg(v[0].(map[string]any))
	}

	if v, ok := tfMap["cost_and_usage_reports_publish"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.CostAndUsageReportsPublish = expandStorageLensCostAndUsageReportsPublish(v[0].(map[string]any))
	}

	if v, ok := tfMap["data_export"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.DataExport = expandStorageLensDataExport(v[0].(map[string]any))
	}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	if v, ok := tfMap["exclude"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.Exclude = expandExclude(v[0].(map[string]any))
	}

	if v, ok := tfMap["expanded_prefixes_data_export"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.ExpandedPrefixesDataExport = expandStorageLensExpandedPrefixesDataExport(v[0].(map[string]any))
	}

	if v, ok := tfMap["include"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.Include = expandInclude(v[0].(map[string]any))
	}

	if v, ok := tfMap["prefix_delimiter"].(string); ok && v != "" {
		apiObject.PrefixDelimiter = aws.String(v)
	}

	return apiObject
}

func expandAccountLevel(tfMap map[string]any) *types.AccountLevel {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.AccountLevel{}

	if v, ok := tfMap["activity_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.ActivityMetrics = expandActivityMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["advanced_cost_optimization_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AdvancedCostOptimizationMetrics = expandAdvancedCostOptimizationMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["advanced_data_protection_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AdvancedDataProtectionMetrics = expandAdvancedDataProtectionMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["advanced_performance_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AdvancedPerformanceMetrics = expandAdvancedPerformanceMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["bucket_level"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.BucketLevel = expandBucketLevel(v[0].(map[string]any))
	} else {
		apiObject.BucketLevel = &types.BucketLevel{}
	}

	if v, ok := tfMap["detailed_status_code_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.DetailedStatusCodesMetrics = expandDetailedStatusCodesMetrics(v[0].(map[string]any))
	}

	return apiObject
}

func expandActivityMetrics(tfMap map[string]any) *types.ActivityMetrics {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.ActivityMetrics{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	return apiObject
}

func expandBucketLevel(tfMap map[string]any) *types.BucketLevel {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.BucketLevel{}

	if v, ok := tfMap["activity_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.ActivityMetrics = expandActivityMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["advanced_cost_optimization_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AdvancedCostOptimizationMetrics = expandAdvancedCostOptimizationMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["advanced_data_protection_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AdvancedDataProtectionMetrics = expandAdvancedDataProtectionMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["advanced_performance_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AdvancedPerformanceMetrics = expandAdvancedPerformanceMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["detailed_status_code_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.DetailedStatusCodesMetrics = expandDetailedStatusCodesMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["prefix_level"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.PrefixLevel = expandPrefixLevel(v[0].(map[string]any))
	}

	return apiObject
}

func expandAdvancedCostOptimizationMetrics(tfMap map[string]any) *types.AdvancedCostOptimizationMetrics {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.AdvancedCostOptimizationMetrics{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	return apiObject
}

func expandAdvancedDataProtectionMetrics(tfMap map[string]any) *types.AdvancedDataProtectionMetrics {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.AdvancedDataProtectionMetrics{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	return apiObject
}

func expandAdvancedPerformanceMetrics(tfMap map[string]any) *types.AdvancedPerformanceMetrics {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.AdvancedPerformanceMetrics{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	return apiObject
}

func expandDetailedStatusCodesMetrics(tfMap map[string]any) *types.DetailedStatusCodesMetrics {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.DetailedStatusCodesMetrics{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	return apiObject
}

func expandPrefixLevel(tfMap map[string]any) *types.PrefixLevel {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.PrefixLevel{}

	if v, ok := tfMap["storage_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.StorageMetrics = expandPrefixLevelStorageMetrics(v[0].(map[string]any))
	}

	return apiObject
}

func expandPrefixLevelStorageMetrics(tfMap map[string]any) *types.PrefixLevelStorageMetrics {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.PrefixLevelStorageMetrics{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	if v, ok := tfMap["selection_criteria"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.SelectionCriteria = expandSelectionCriteria(v[0].(map[string]any))
	}

	return apiObject
}

func expandSelectionCriteria(tfMap map[string]any) *types.SelectionCriteria {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.SelectionCriteria{}

	if v, ok := tfMap["delimiter"].(string); ok && v != "" {
		apiObject.Delimiter = aws.String(v)
	}

	if v, ok := tfMap["max_depth"].(int); ok && v != 0 {
		apiObject.MaxDepth = aws.Int32(int32(v))
	}

	if v, ok := tfMap["min_storage_bytes_percentage"].(float64); ok && v != 0.0 {
		apiObject.MinStorageBytesPercentage = aws.Float64(v)
	}

	return apiObject
}

func expandStorageLensAwsOrg(tfMap map[string]any) *types.StorageLensAwsOrg { // nosemgrep:ci.aws-in-func-name
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensAwsOrg{}

	if v, ok := tfMap[names.AttrARN].(string); ok && v != "" {
		apiObject.Arn = aws.String(v)
	}

	return apiObject
}

func expandStorageLensCostAndUsageReportsPublish(tfMap map[string]any) *types.StorageLensCostAndUsageReportsPublish {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensCostAndUsageReportsPublish{}

	if v, ok := tfMap["prefix_level"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.PrefixLevel = expandStorageLensCostAndUsageReportsPrefixLevel(v[0].(map[string]any))
	}

	return apiObject
}

func expandStorageLensCostAndUsageReportsPrefixLevel(tfMap map[string]any) *types.StorageLensCostAndUsageReportsPrefixLevel {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensCostAndUsageReportsPrefixLevel{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	if v, ok := tfMap["selection_criteria"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.SelectionCriteria = expandStorageLensCostAndUsageReportsSelectionCriteria(v[0].(map[string]any))
	}

	return apiObject
}

func expandStorageLensCostAndUsageReportsSelectionCriteria(tfMap map[string]any) *types.StorageLensCostAndUsageReportsSelectionCriteria {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensCostAndUsageReportsSelectionCriteria{}

	if v, ok := tfMap["max_depth"].(int); ok && v != 0 {
		apiObject.MaxDepth = aws.Int32(int32(v))
	}

	if v, ok := tfMap["min_depth"].(int); ok && v != 0 {
		apiObject.MinDepth = aws.Int32(int32(v))
	}

	return apiObject
}

func expandStorageLensDataExport(tfMap map[string]any) *types.StorageLensDataExport {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensDataExport{}

	if v, ok := tfMap["cloud_watch_metrics"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.CloudWatchMetrics = expandCloudWatchMetrics(v[0].(map[string]any))
	}

	if v, ok := tfMap["s3_bucket_destination"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.S3BucketDestination = expandS3BucketDestination(v[0].(map[string]any))
	}

	if v, ok := tfMap["storage_lens_table_destination"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.StorageLensTableDestination = expandStorageLensTableDestination(v[0].(map[string]any))
	}

	return apiObject
}

func expandStorageLensExpandedPrefixesDataExport(tfMap map[string]any) *types.StorageLensExpandedPrefixesDataExport {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensExpandedPrefixesDataExport{}

	if v, ok := tfMap["s3_bucket_destination"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.S3BucketDestination = expandS3BucketDestination(v[0].(map[string]any))
	}

	if v, ok := tfMap["storage_lens_table_destination"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.StorageLensTableDestination = expandStorageLensTableDestination(v[0].(map[string]any))
	}

	return apiObject
}

func expandCloudWatchMetrics(tfMap map[string]any) *types.CloudWatchMetrics {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.CloudWatchMetrics{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	return apiObject
}

func expandS3BucketDestination(tfMap map[string]any) *types.S3BucketDestination {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.S3BucketDestination{}

	if v, ok := tfMap[names.AttrAccountID].(string); ok && v != "" {
		apiObject.AccountId = aws.String(v)
	}

	if v, ok := tfMap[names.AttrARN].(string); ok && v != "" {
		apiObject.Arn = aws.String(v)
	}

	if v, ok := tfMap["encryption"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.Encryption = expandStorageLensDataExportEncryption(v[0].(map[string]any))
	}

	if v, ok := tfMap[names.AttrFormat].(string); ok && v != "" {
		apiObject.Format = types.Format(v)
	}

	if v, ok := tfMap["output_schema_version"].(string); ok && v != "" {
		apiObject.OutputSchemaVersion = types.OutputSchemaVersion(v)
	}

	if v, ok := tfMap[names.AttrPrefix].(string); ok && v != "" {
		apiObject.Prefix = aws.String(v)
	}

	return apiObject
}

func expandStorageLensTableDestination(tfMap map[string]any) *types.StorageLensTableDestination {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensTableDestination{}

	if v, ok := tfMap[names.AttrEnabled].(bool); ok {
		apiObject.IsEnabled = v
	}

	if v, ok := tfMap["encryption"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.Encryption = expandStorageLensDataExportEncryption(v[0].(map[string]any))
	}

	return apiObject
}

func expandStorageLensDataExportEncryption(tfMap map[string]any) *types.StorageLensDataExportEncryption {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.StorageLensDataExportEncryption{}

	if v, ok := tfMap["sse_kms"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.SSEKMS = expandSSEKMS(v[0].(map[string]any))
	}

	if v, ok := tfMap["sse_s3"].([]any); ok && len(v) > 0 {
		apiObject.SSES3 = &types.SSES3{}
	}

	return apiObject
}

func expandSSEKMS(tfMap map[string]any) *types.SSEKMS {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.SSEKMS{}

	if v, ok := tfMap[names.AttrKeyID].(string); ok && v != "" {
		apiObject.KeyId = aws.String(v)
	}

	return apiObject
}

func expandExclude(tfMap map[string]any) *types.Exclude {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.Exclude{}

	if v, ok := tfMap["buckets"].(*schema.Set); ok && v.Len() > 0 {
		apiObject.Buckets = flex.ExpandStringValueSet(v)
	}

	if v, ok := tfMap["regions"].(*schema.Set); ok && v.Len() > 0 {
		apiObject.Regions = flex.ExpandStringValueSet(v)
	}

	return apiObject
}

func expandInclude(tfMap map[string]any) *types.Include {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.Include{}

	if v, ok := tfMap["buckets"].(*schema.Set); ok && v.Len() > 0 {
		apiObject.Buckets = flex.ExpandStringValueSet(v)
	}

	if v, ok := tfMap["regions"].(*schema.Set); ok && v.Len() > 0 {
		apiObject.Regions = flex.ExpandStringValueSet(v)
	}

	return apiObject
}

func flattenStorageLensConfiguration(apiObject *types.StorageLensConfiguration) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.AccountLevel; v != nil {
		tfMap["account_level"] = []any{flattenAccountLevel(v)}
	}

	if v := apiObject.AwsOrg; v != nil {
		tfMap["aws_org"] = []any{flattenStorageLensAwsOrg(v)}
	}

	if v := apiObject.CostAndUsageReportsPublish; v != nil {
		tfMap["cost_and_usage_reports_publish"] = []any{flattenStorageLensCostAndUsageReportsPublish(v)}
	}

	if v := apiObject.DataExport; v != nil {
		tfMap["data_export"] = []any{flattenStorageLensDataExport(v)}
	}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	if v := apiObject.Exclude; v != nil {
		tfMap["exclude"] = []any{flattenExclude(v)}
	}

	if v := apiObject.ExpandedPrefixesDataExport; v != nil {
		tfMap["expanded_prefixes_data_export"] = []any{flattenStorageLensExpandedPrefixesDataExport(v)}
	}

	if v := apiObject.Include; v != nil {
		tfMap["include"] = []any{flattenInclude(v)}
	}

	if v := apiObject.PrefixDelimiter; v != nil {
		tfMap["prefix_delimiter"] = aws.ToString(v)
	}

	return tfMap
}

func flattenAccountLevel(apiObject *types.AccountLevel) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.ActivityMetrics; v != nil {
		tfMap["activity_metrics"] = []any{flattenActivityMetrics(v)}
	}

	if v := apiObject.AdvancedCostOptimizationMetrics; v != nil {
		tfMap["advanced_cost_optimization_metrics"] = []any{flattenAdvancedCostOptimizationMetrics(v)}
	}

	if v := apiObject.AdvancedDataProtectionMetrics; v != nil {
		tfMap["advanced_data_protection_metrics"] = []any{flattenAdvancedDataProtectionMetrics(v)}
	}

	if v := apiObject.AdvancedPerformanceMetrics; v != nil {
		tfMap["advanced_performance_metrics"] = []any{flattenAdvancedPerformanceMetrics(v)}
	}

	if v := apiObject.BucketLevel; v != nil {
		tfMap["bucket_level"] = []any{flattenBucketLevel(v)}
	}

	if v := apiObject.DetailedStatusCodesMetrics; v != nil {
		tfMap["detailed_status_code_metrics"] = []any{flattenDetailedStatusCodesMetrics(v)}
	}

	return tfMap
}

func flattenActivityMetrics(apiObject *types.ActivityMetrics) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	return tfMap
}

func flattenBucketLevel(apiObject *types.BucketLevel) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.ActivityMetrics; v != nil {
		tfMap["activity_metrics"] = []any{flattenActivityMetrics(v)}
	}

	if v := apiObject.AdvancedCostOptimizationMetrics; v != nil {
		tfMap["advanced_cost_optimization_metrics"] = []any{flattenAdvancedCostOptimizationMetrics(v)}
	}

	if v := apiObject.AdvancedDataProtectionMetrics; v != nil {
		tfMap["advanced_data_protection_metrics"] = []any{flattenAdvancedDataProtectionMetrics(v)}
	}

	if v := apiObject.AdvancedPerformanceMetrics; v != nil {
		tfMap["advanced_performance_metrics"] = []any{flattenAdvancedPerformanceMetrics(v)}
	}

	if v := apiObject.DetailedStatusCodesMetrics; v != nil {
		tfMap["detailed_status_code_metrics"] = []any{flattenDetailedStatusCodesMetrics(v)}
	}

	if v := apiObject.PrefixLevel; v != nil {
		tfMap["prefix_level"] = []any{flattenPrefixLevel(v)}
	}

	return tfMap
}

func flattenAdvancedCostOptimizationMetrics(apiObject *types.AdvancedCostOptimizationMetrics) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	return tfMap
}

func flattenAdvancedDataProtectionMetrics(apiObject *types.AdvancedDataProtectionMetrics) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	return tfMap
}

func flattenAdvancedPerformanceMetrics(apiObject *types.AdvancedPerformanceMetrics) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	return tfMap
}

func flattenDetailedStatusCodesMetrics(apiObject *types.DetailedStatusCodesMetrics) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	return tfMap
}

func flattenPrefixLevel(apiObject *types.PrefixLevel) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.StorageMetrics; v != nil {
		tfMap["storage_metrics"] = []any{flattenPrefixLevelStorageMetrics(v)}
	}

	return tfMap
}

func flattenPrefixLevelStorageMetrics(apiObject *types.PrefixLevelStorageMetrics) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	if v := apiObject.SelectionCriteria; v != nil {
		tfMap["selection_criteria"] = []any{flattenSelectionCriteria(v)}
	}

	return tfMap
}

func flattenSelectionCriteria(apiObject *types.SelectionCriteria) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.Delimiter; v != nil {
		tfMap["delimiter"] = aws.ToString(v)
	}

	tfMap["max_depth"] = aws.ToInt32(apiObject.MaxDepth)
	tfMap["min_storage_bytes_percentage"] = aws.ToFloat64(apiObject.MinStorageBytesPercentage)

	return tfMap
}

func flattenStorageLensAwsOrg(apiObject *types.StorageLensAwsOrg) map[string]any { // nosemgrep:ci.aws-in-func-name
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.Arn; v != nil {
		tfMap[names.AttrARN] = aws.ToString(v)
	}

	return tfMap
}

func flattenStorageLensCostAndUsageReportsPublish(apiObject *types.StorageLensCostAndUsageReportsPublish) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.PrefixLevel; v != nil {
		tfMap["prefix_level"] = []any{flattenStorageLensCostAndUsageReportsPrefixLevel(v)}
	}

	return tfMap
}

func flattenStorageLensCostAndUsageReportsPrefixLevel(apiObject *types.StorageLensCostAndUsageReportsPrefixLevel) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	if v := apiObject.SelectionCriteria; v != nil {
		tfMap["selection_criteria"] = []any{flattenStorageLensCostAndUsageReportsSelectionCriteria(v)}
	}

	return tfMap
}

func flattenStorageLensCostAndUsageReportsSelectionCriteria(apiObject *types.StorageLensCostAndUsageReportsSelectionCriteria) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.MaxDepth; v != nil {
		tfMap["max_depth"] = aws.ToInt32(v)
	}

	if v := apiObject.MinDepth; v != nil {
		tfMap["min_depth"] = aws.ToInt32(v)
	}

	return tfMap
}

func flattenStorageLensDataExport(apiObject *types.StorageLensDataExport) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.CloudWatchMetrics; v != nil {
		tfMap["cloud_watch_metrics"] = []any{flattenCloudWatchMetrics(v)}
	}

	if v := apiObject.S3BucketDestination; v != nil {
		tfMap["s3_bucket_destination"] = []any{flattenS3BucketDestination(v)}
	}

	if v := apiObject.StorageLensTableDestination; v != nil {
		tfMap["storage_lens_table_destination"] = []any{flattenStorageLensTableDestination(v)}
	}

	return tfMap
}

func flattenStorageLensExpandedPrefixesDataExport(apiObject *types.StorageLensExpandedPrefixesDataExport) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.S3BucketDestination; v != nil {
		tfMap["s3_bucket_destination"] = []any{flattenS3BucketDestination(v)}
	}

	if v := apiObject.StorageLensTableDestination; v != nil {
		tfMap["storage_lens_table_destination"] = []any{flattenStorageLensTableDestination(v)}
	}

	return tfMap
}

func flattenCloudWatchMetrics(apiObject *types.CloudWatchMetrics) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	return tfMap
}

func flattenS3BucketDestination(apiObject *types.S3BucketDestination) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.AccountId; v != nil {
		tfMap[names.AttrAccountID] = aws.ToString(v)
	}

	if v := apiObject.Arn; v != nil {
		tfMap[names.AttrARN] = aws.ToString(v)
	}

	if v := apiObject.Encryption; v != nil {
		tfMap["encryption"] = []any{flattenStorageLensDataExportEncryption(v)}
	}

	tfMap[names.AttrFormat] = apiObject.Format
	tfMap["output_schema_version"] = apiObject.OutputSchemaVersion

	if v := apiObject.Prefix; v != nil {
		tfMap[names.AttrPrefix] = aws.ToString(v)
	}

	return tfMap
}

func flattenStorageLensTableDestination(apiObject *types.StorageLensTableDestination) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap[names.AttrEnabled] = apiObject.IsEnabled

	if v := apiObject.Encryption; v != nil {
		tfMap["encryption"] = []any{flattenStorageLensDataExportEncryption(v)}
	}

	return tfMap
}

func flattenStorageLensDataExportEncryption(apiObject *types.StorageLensDataExportEncryption) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.SSEKMS; v != nil {
		tfMap["sse_kms"] = []any{flattenSSEKMS(v)}
	}

	if v := apiObject.SSES3; v != nil {
		tfMap["sse_s3"] = []any{flattenSSES3(v)}
	}

	return tfMap
}

func flattenSSEKMS(apiObject *types.SSEKMS) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.KeyId; v != nil {
		tfMap[names.AttrKeyID] = aws.ToString(v)
	}

	return tfMap
}

func flattenSSES3(apiObject *types.SSES3) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	return tfMap
}

func flattenExclude(apiObject *types.Exclude) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap["buckets"] = apiObject.Buckets
	tfMap["regions"] = apiObject.Regions

	return tfMap
}

func flattenInclude(apiObject *types.Include) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap["buckets"] = apiObject.Buckets
	tfMap["regions"] = apiObject.Regions

	return tfMap
}
