// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package comprehend

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/comprehend"
	"github.com/aws/aws-sdk-go-v2/service/comprehend/types"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	tfiter "github.com/hashicorp/terraform-provider-aws/internal/iter"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfec2 "github.com/hashicorp/terraform-provider-aws/internal/service/ec2"
	tfkms "github.com/hashicorp/terraform-provider-aws/internal/service/kms"
	tfsync "github.com/hashicorp/terraform-provider-aws/internal/sync"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
	"golang.org/x/time/rate"
)

const (
	entityRecognizerTagKey = "tf-aws_comprehend_entity_recognizer"
)

// @SDKResource("aws_comprehend_entity_recognizer", name="Entity Recognizer")
// @Tags(identifierAttribute="arn")
// @ArnIdentity
// @V60SDKv2Fix
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/comprehend/types;awstypes;awstypes.EntityRecognizerProperties")
// @Testing(preCheck="testAccPreCheck")
func resourceEntityRecognizer() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceEntityRecognizerCreate,
		ReadWithoutTimeout:   resourceEntityRecognizerRead,
		UpdateWithoutTimeout: resourceEntityRecognizerUpdate,
		DeleteWithoutTimeout: resourceEntityRecognizerDelete,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(60 * time.Minute),
			Update: schema.DefaultTimeout(60 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"data_access_role_arn": {
					Type:     schema.TypeString,
					Required: true,
				},
				"input_data_config": {
					Type:     schema.TypeList,
					Required: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"annotations": {
								Type:         schema.TypeList,
								Optional:     true,
								MaxItems:     1,
								ExactlyOneOf: []string{"input_data_config.0.annotations", "input_data_config.0.entity_list"},
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"s3_uri": {
											Type:     schema.TypeString,
											Required: true,
										},
										"test_s3_uri": {
											Type:     schema.TypeString,
											Optional: true,
										},
									},
								},
							},
							"augmented_manifests": {
								Type:         schema.TypeSet,
								Optional:     true,
								ExactlyOneOf: []string{"input_data_config.0.augmented_manifests", "input_data_config.0.documents"},
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"annotation_data_s3_uri": {
											Type:     schema.TypeString,
											Optional: true,
										},
										"attribute_names": {
											Type:     schema.TypeList,
											Required: true,
											Elem:     &schema.Schema{Type: schema.TypeString},
										},
										"document_type": {
											Type:             schema.TypeString,
											Optional:         true,
											ValidateDiagFunc: enum.Validate[types.AugmentedManifestsDocumentTypeFormat](),
											Default:          types.AugmentedManifestsDocumentTypeFormatPlainTextDocument,
										},
										"s3_uri": {
											Type:     schema.TypeString,
											Required: true,
										},
										"source_documents_s3_uri": {
											Type:     schema.TypeString,
											Optional: true,
										},
										"split": {
											Type:             schema.TypeString,
											Optional:         true,
											ValidateDiagFunc: enum.Validate[types.Split](),
											Default:          types.SplitTrain,
										},
									},
								},
							},
							"data_format": {
								Type:             schema.TypeString,
								Optional:         true,
								ValidateDiagFunc: enum.Validate[types.EntityRecognizerDataFormat](),
								Default:          types.EntityRecognizerDataFormatComprehendCsv,
							},
							"documents": {
								Type:         schema.TypeList,
								Optional:     true,
								MaxItems:     1,
								ExactlyOneOf: []string{"input_data_config.0.documents", "input_data_config.0.augmented_manifests"},
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"input_format": {
											Type:             schema.TypeString,
											Optional:         true,
											ValidateDiagFunc: enum.Validate[types.InputFormat](),
											Default:          types.InputFormatOneDocPerLine,
										},
										"s3_uri": {
											Type:     schema.TypeString,
											Required: true,
										},
										"test_s3_uri": {
											Type:     schema.TypeString,
											Optional: true,
										},
									},
								},
							},
							"entity_list": {
								Type:         schema.TypeList,
								Optional:     true,
								MaxItems:     1,
								ExactlyOneOf: []string{"input_data_config.0.entity_list", "input_data_config.0.annotations"},
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"s3_uri": {
											Type:     schema.TypeString,
											Required: true,
										},
									},
								},
							},
							"entity_types": {
								Type:     schema.TypeSet,
								Required: true,
								MaxItems: 25,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrType: {
											Type:     schema.TypeString,
											Required: true,
											ValidateFunc: validation.All(
												validation.StringIsNotEmpty,
												validation.StringDoesNotContainAny("\n\r\t,"),
											),
										},
									},
								},
							},
						},
					},
				},
				names.AttrLanguageCode: {
					Type:             schema.TypeString,
					Required:         true,
					ValidateDiagFunc: enum.Validate[types.SyntaxLanguageCode](),
				},
				"model_kms_key_id": {
					Type:             schema.TypeString,
					Optional:         true,
					DiffSuppressFunc: tfkms.DiffSuppressKey,
					ValidateFunc:     tfkms.ValidateKey,
				},
				names.AttrName: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validModelName,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"version_name": {
					Type:          schema.TypeString,
					Optional:      true,
					Computed:      true,
					ValidateFunc:  validModelVersionName,
					ConflictsWith: []string{"version_name_prefix"},
				},
				"version_name_prefix": {
					Type:          schema.TypeString,
					Optional:      true,
					Computed:      true,
					ValidateFunc:  validModelVersionNamePrefix,
					ConflictsWith: []string{"version_name"},
				},
				"volume_kms_key_id": {
					Type:             schema.TypeString,
					Optional:         true,
					DiffSuppressFunc: tfkms.DiffSuppressKey,
					ValidateFunc:     tfkms.ValidateKey,
				},
				names.AttrVPCConfig: {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrSecurityGroupIDs: {
								Type:     schema.TypeSet,
								Required: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							names.AttrSubnets: {
								Type:     schema.TypeSet,
								Required: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
						},
					},
				},
			}
		},

		CustomizeDiff: customdiff.All(
			func(_ context.Context, diff *schema.ResourceDiff, _ any) error {
				tfMap := getEntityRecognizerInputDataConfig(diff)
				if tfMap == nil {
					return nil
				}

				if format := types.EntityRecognizerDataFormat(tfMap["data_format"].(string)); format == types.EntityRecognizerDataFormatComprehendCsv {
					if tfMap["documents"] == nil {
						return fmt.Errorf("documents must be set when data_format is %s", format)
					}
				} else {
					if tfMap["augmented_manifests"] == nil {
						return fmt.Errorf("augmented_manifests must be set when data_format is %s", format)
					}
				}

				return nil
			},
			func(_ context.Context, diff *schema.ResourceDiff, _ any) error {
				tfMap := getEntityRecognizerInputDataConfig(diff)
				if tfMap == nil {
					return nil
				}

				documents := expandDocuments(tfMap["documents"].([]any))
				if documents == nil {
					return nil
				}

				annotations := expandAnnotations(tfMap["annotations"].([]any))
				if annotations == nil {
					return nil
				}

				if documents.TestS3Uri != nil {
					if annotations.TestS3Uri == nil {
						return errors.New("input_data_config.annotations.test_s3_uri must be set when input_data_config.documents.test_s3_uri is set")
					}
				} else {
					if annotations.TestS3Uri != nil {
						return errors.New("input_data_config.documents.test_s3_uri must be set when input_data_config.annotations.test_s3_uri is set")
					}
				}

				return nil
			},
		),
	}
}

func resourceEntityRecognizerCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	awsClient := meta.(*conns.AWSClient)
	conn := awsClient.ComprehendClient(ctx)

	var versionName *string
	raw := d.GetRawConfig().GetAttr("version_name")
	if raw.IsNull() {
		versionName = aws.String(create.Name(ctx, "", d.Get("version_name_prefix").(string)))
	} else if v := raw.AsString(); v != "" {
		versionName = aws.String(v)
	}

	diags := entityRecognizerPublishVersion(ctx, conn, d, versionName, create.ErrActionCreating, d.Timeout(schema.TimeoutCreate), awsClient)
	if diags.HasError() {
		return diags
	}

	return append(diags, resourceEntityRecognizerRead(ctx, d, meta)...)
}

func resourceEntityRecognizerRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ComprehendClient(ctx)

	out, err := findEntityRecognizerByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Comprehend Entity Recognizer (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Comprehend Entity Recognizer (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, out.EntityRecognizerArn)
	d.Set("data_access_role_arn", out.DataAccessRoleArn)
	d.Set(names.AttrLanguageCode, out.LanguageCode)
	d.Set("model_kms_key_id", out.ModelKmsKeyId)
	d.Set("version_name", out.VersionName)
	d.Set("version_name_prefix", create.NamePrefixFromName(aws.ToString(out.VersionName)))
	d.Set("volume_kms_key_id", out.VolumeKmsKeyId)

	// DescribeEntityRecognizer() doesn't return the model name
	name, err := entityRecognizerParseARN(aws.ToString(out.EntityRecognizerArn))
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Comprehend Entity Recognizer (%s): %s", d.Id(), err)
	}
	d.Set(names.AttrName, name)

	if err := d.Set("input_data_config", flattenEntityRecognizerInputDataConfig(out.InputDataConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting input_data_config: %s", err)
	}

	if err := d.Set(names.AttrVPCConfig, flattenVPCConfig(out.VpcConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting vpc_config: %s", err)
	}

	return diags
}

func resourceEntityRecognizerUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	awsClient := meta.(*conns.AWSClient)
	conn := awsClient.ComprehendClient(ctx)

	var diags diag.Diagnostics

	if d.HasChangesExcept(names.AttrTags, names.AttrTagsAll) {
		var versionName *string
		if d.HasChange("version_name") {
			versionName = aws.String(d.Get("version_name").(string))
		} else if v := d.Get("version_name_prefix").(string); v != "" {
			versionName = aws.String(create.Name(ctx, "", d.Get("version_name_prefix").(string)))
		}

		diags := entityRecognizerPublishVersion(ctx, conn, d, versionName, create.ErrActionUpdating, d.Timeout(schema.TimeoutUpdate), awsClient)
		if diags.HasError() {
			return diags
		}
	}

	return append(diags, resourceEntityRecognizerRead(ctx, d, meta)...)
}

func resourceEntityRecognizerDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ComprehendClient(ctx)

	log.Printf("[INFO] Stopping Comprehend Entity Recognizer (%s)", d.Id())

	err := stopTrainingEntityRecognizer(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete))
	if err != nil {
		if errs.IsA[*types.ResourceNotFoundException](err) {
			return diags
		}

		return sdkdiag.AppendErrorf(diags, "stopping Comprehend Entity Recognizer (%s): %s", d.Id(), err)
	}

	if _, err := waitEntityRecognizerStopped(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
		if errs.IsA[*types.ResourceNotFoundException](err) {
			return diags
		}

		return sdkdiag.AppendErrorf(diags, "waiting for Comprehend Entity Recognizer (%s) to be stopped: %s", d.Id(), err)
	}

	name, err := entityRecognizerParseARN(d.Id())
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Comprehend Entity Recognizer (%s): %s", d.Id(), err)
	}

	log.Printf("[INFO] Deleting Comprehend Entity Recognizer (%s)", name)

	versions, err := findEntityRecognizerVersionsByName(ctx, conn, name)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Comprehend Entity Recognizer (%s): %s", name, err)
	}

	var g tfsync.Group
	for _, v := range versions {
		g.Go(ctx, func(ctx context.Context) error {
			err := deleteEntityRecognizer(ctx, conn, aws.ToString(v.EntityRecognizerArn), d.Timeout(schema.TimeoutDelete))
			if err != nil {
				if !errs.IsA[*types.ResourceNotFoundException](err) {
					return fmt.Errorf("deleting version (%s): %w", aws.ToString(v.VersionName), err)
				}
			}

			if _, err := waitEntityRecognizerDeleted(ctx, conn, aws.ToString(v.EntityRecognizerArn), d.Timeout(schema.TimeoutDelete)); err != nil {
				return fmt.Errorf("waiting for version (%s) to be deleted: %w", aws.ToString(v.VersionName), err)
			}

			ec2Conn := meta.(*conns.AWSClient).EC2Client(ctx)
			networkInterfaces, err := tfec2.FindNetworkInterfaces(ctx, ec2Conn, &ec2.DescribeNetworkInterfacesInput{
				Filters: []ec2types.Filter{
					tfec2.NewFilter("tag:"+entityRecognizerTagKey, []string{aws.ToString(v.EntityRecognizerArn)}),
				},
			})
			if err != nil {
				return fmt.Errorf("finding ENIs for version (%s): %w", aws.ToString(v.VersionName), err)
			}

			for i := range networkInterfaces {
				v := &networkInterfaces[i]
				g.Go(ctx, func(ctx context.Context) error {
					networkInterfaceID := aws.ToString(v.NetworkInterfaceId)

					if v.Attachment != nil {
						err := tfec2.DetachNetworkInterface(ctx, ec2Conn, networkInterfaceID, aws.ToString(v.Attachment.AttachmentId), d.Timeout(schema.TimeoutDelete))

						if err != nil {
							return fmt.Errorf("detaching ENI (%s): %w", networkInterfaceID, err)
						}
					}

					err := tfec2.DeleteNetworkInterface(ctx, ec2Conn, networkInterfaceID)
					if err != nil {
						return fmt.Errorf("deleting ENI (%s): %w", networkInterfaceID, err)
					}

					return nil
				})
			}

			return nil
		})
	}

	if err := g.Wait(ctx); err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Comprehend Entity Recognizer (%s): %s", name, err)
	}

	return diags
}

func entityRecognizerPublishVersion(ctx context.Context, conn *comprehend.Client, d *schema.ResourceData, versionName *string, action string, timeout time.Duration, awsClient *conns.AWSClient) diag.Diagnostics {
	var diags diag.Diagnostics

	in := &comprehend.CreateEntityRecognizerInput{
		DataAccessRoleArn:  aws.String(d.Get("data_access_role_arn").(string)),
		InputDataConfig:    expandEntityRecognizerInputDataConfig(getEntityRecognizerInputDataConfig(d)),
		LanguageCode:       types.LanguageCode(d.Get(names.AttrLanguageCode).(string)),
		RecognizerName:     aws.String(d.Get(names.AttrName).(string)),
		VersionName:        versionName,
		VpcConfig:          expandVPCConfig(d.Get(names.AttrVPCConfig).([]any)),
		ClientRequestToken: aws.String(create.UniqueId(ctx)),
		Tags:               getTagsIn(ctx),
	}

	if v, ok := d.Get("model_kms_key_id").(string); ok && v != "" {
		in.ModelKmsKeyId = aws.String(v)
	}

	if v, ok := d.Get("volume_kms_key_id").(string); ok && v != "" {
		in.VolumeKmsKeyId = aws.String(v)
	}

	// Because the IAM credentials aren't evaluated until training time, we need to ensure we wait for the IAM propagation delay
	time.Sleep(iamPropagationTimeout)

	if in.VpcConfig != nil {
		modelVPCENILock.Lock()
		defer modelVPCENILock.Unlock()
	}

	out, err := createEntityRecognizer(ctx, conn, in, timeout)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "%s Amazon Comprehend Entity Recognizer (%s): %s", action, d.Get(names.AttrName).(string), err)
	}

	if out == nil || out.EntityRecognizerArn == nil {
		return sdkdiag.AppendErrorf(diags, "%s Amazon Comprehend Entity Recognizer (%s): empty output", action, d.Get(names.AttrName).(string))
	}

	d.SetId(aws.ToString(out.EntityRecognizerArn))

	var g tfsync.Group
	waitCtx, cancel := context.WithCancel(ctx)

	g.Go(ctx, func(context.Context) error {
		_, err := waitEntityRecognizerCreated(waitCtx, conn, d.Id(), timeout)
		cancel()
		return err
	})

	var tobe string
	switch action {
	case create.ErrActionCreating:
		tobe = "to be created"
	case create.ErrActionUpdating:
		tobe = "to be updated"
	default:
		tobe = "to complete action"
	}

	if in.VpcConfig != nil {
		g.Go(ctx, func(ctx context.Context) error {
			ec2Conn := awsClient.EC2Client(ctx)
			enis, err := findNetworkInterfaces(waitCtx, ec2Conn, in.VpcConfig.SecurityGroupIds, in.VpcConfig.Subnets)
			if err != nil {
				diags = sdkdiag.AppendWarningf(diags, "waiting for Amazon Comprehend Entity Recognizer (%s) %s: %s", d.Id(), tobe, err)
				return nil
			}
			initialENIIds := make(map[string]bool, len(enis))
			for _, v := range enis {
				initialENIIds[aws.ToString(v.NetworkInterfaceId)] = true
			}

			newENI, err := waitNetworkInterfaceCreated(waitCtx, ec2Conn, initialENIIds, in.VpcConfig.SecurityGroupIds, in.VpcConfig.Subnets, d.Timeout(schema.TimeoutCreate))
			if errors.Is(err, context.Canceled) {
				diags = sdkdiag.AppendWarningf(diags, "waiting for Amazon Comprehend Entity Recognizer (%s) %s: %s", d.Id(), tobe, "ENI not found")
				return nil
			}
			if err != nil {
				diags = sdkdiag.AppendWarningf(diags, "waiting for Amazon Comprehend Entity Recognizer (%s) %s: %s", d.Id(), tobe, err)
				return nil
			}

			modelVPCENILock.Unlock()

			_, err = ec2Conn.CreateTags(waitCtx, &ec2.CreateTagsInput{ // nosemgrep:ci.semgrep.migrate.aws-api-context
				Resources: []string{aws.ToString(newENI.NetworkInterfaceId)},
				Tags: []ec2types.Tag{
					{
						Key:   aws.String(entityRecognizerTagKey),
						Value: aws.String(d.Id()),
					},
				},
			})
			if err != nil {
				diags = sdkdiag.AppendWarningf(diags, "waiting for Amazon Comprehend Entity Recognizer (%s) %s: %s", d.Id(), tobe, err)
				return nil
			}

			return nil
		})
	}

	if err := g.Wait(ctx); err != nil {
		diags = sdkdiag.AppendErrorf(diags, "waiting for Amazon Comprehend Entity Recognizer (%s) %s: %s", d.Id(), tobe, err)
	}

	return diags
}

func findEntityRecognizerByID(ctx context.Context, conn *comprehend.Client, id string) (*types.EntityRecognizerProperties, error) {
	in := comprehend.DescribeEntityRecognizerInput{
		EntityRecognizerArn: aws.String(id),
	}

	return findEntityRecognizer(ctx, conn, &in)
}

func findEntityRecognizer(ctx context.Context, conn *comprehend.Client, in *comprehend.DescribeEntityRecognizerInput) (*types.EntityRecognizerProperties, error) {
	out, err := conn.DescribeEntityRecognizer(ctx, in)
	if errs.IsA[*types.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}
	if err != nil {
		return nil, err
	}

	if out == nil || out.EntityRecognizerProperties == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return out.EntityRecognizerProperties, nil
}

func findEntityRecognizerVersionsByName(ctx context.Context, conn *comprehend.Client, name string) ([]*types.EntityRecognizerProperties, error) {
	input := comprehend.ListEntityRecognizersInput{
		Filter: &types.EntityRecognizerFilter{
			RecognizerName: aws.String(name),
		},
	}

	return findEntityRecognizerVersions(ctx, conn, &input)
}

func findEntityRecognizerVersions(ctx context.Context, conn *comprehend.Client, input *comprehend.ListEntityRecognizersInput) ([]*types.EntityRecognizerProperties, error) {
	output := []*types.EntityRecognizerProperties{}

	pages := comprehend.NewListEntityRecognizersPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if err != nil {
			return nil, err
		}

		for i := range page.EntityRecognizerPropertiesList {
			output = append(output, &page.EntityRecognizerPropertiesList[i])
		}
	}

	return output, nil
}

func waitEntityRecognizerCreated(ctx context.Context, conn *comprehend.Client, id string, timeout time.Duration) (*types.EntityRecognizerProperties, error) {
	stateConf := &retry.StateChangeConf{
		Pending:      enum.Slice(types.ModelStatusSubmitted, types.ModelStatusTraining),
		Target:       enum.Slice(types.ModelStatusTrained),
		Refresh:      statusEntityRecognizer(conn, id),
		Delay:        entityRegcognizerCreatedDelay,
		PollInterval: entityRegcognizerPollInterval,
		Timeout:      timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*types.EntityRecognizerProperties); ok {
		if output.Status == types.ModelStatusInError {
			retry.SetLastError(err, errors.New(aws.ToString(output.Message)))
		}
		return output, err
	}

	return nil, err
}

func waitEntityRecognizerStopped(ctx context.Context, conn *comprehend.Client, id string, timeout time.Duration) (*types.EntityRecognizerProperties, error) {
	stateConf := &retry.StateChangeConf{
		Pending:      enum.Slice(types.ModelStatusSubmitted, types.ModelStatusTraining, types.ModelStatusStopRequested),
		Target:       enum.Slice(types.ModelStatusTrained, types.ModelStatusStopped, types.ModelStatusInError, types.ModelStatusDeleting),
		Refresh:      statusEntityRecognizer(conn, id),
		Delay:        entityRegcognizerStoppedDelay,
		PollInterval: entityRegcognizerPollInterval,
		Timeout:      timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*types.EntityRecognizerProperties); ok {
		return out, err
	}

	return nil, err
}

func waitEntityRecognizerDeleted(ctx context.Context, conn *comprehend.Client, id string, timeout time.Duration) (*types.EntityRecognizerProperties, error) {
	stateConf := &retry.StateChangeConf{
		Pending:        enum.Slice(types.ModelStatusSubmitted, types.ModelStatusTraining, types.ModelStatusDeleting, types.ModelStatusInError, types.ModelStatusStopRequested),
		Target:         []string{},
		Refresh:        statusEntityRecognizer(conn, id),
		Delay:          entityRegcognizerDeletedDelay,
		PollInterval:   entityRegcognizerPollInterval,
		NotFoundChecks: 3,
		Timeout:        timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*types.EntityRecognizerProperties); ok {
		return out, err
	}

	return nil, err
}

func statusEntityRecognizer(conn *comprehend.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findEntityRecognizerByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return out, string(out.Status), nil
	}
}

func flattenEntityRecognizerInputDataConfig(apiObject *types.EntityRecognizerInputDataConfig) []any {
	if apiObject == nil {
		return nil
	}

	m := map[string]any{
		"entity_types":        flattenEntityTypes(apiObject.EntityTypes),
		"annotations":         flattenAnnotations(apiObject.Annotations),
		"augmented_manifests": flattenAugmentedManifests(apiObject.AugmentedManifests),
		"data_format":         apiObject.DataFormat,
		"documents":           flattenDocuments(apiObject.Documents),
		"entity_list":         flattenEntityList(apiObject.EntityList),
	}

	return []any{m}
}

func flattenEntityTypes(apiObjects []types.EntityTypesListItem) []any {
	if len(apiObjects) == 0 {
		return nil
	}

	var l []any

	for _, apiObject := range apiObjects {
		l = append(l, flattenEntityTypesListItem(&apiObject))
	}

	return l
}

func flattenEntityTypesListItem(apiObject *types.EntityTypesListItem) map[string]any {
	if apiObject == nil {
		return nil
	}

	m := map[string]any{
		names.AttrType: aws.ToString(apiObject.Type),
	}

	return m
}

func flattenAnnotations(apiObject *types.EntityRecognizerAnnotations) []any {
	if apiObject == nil {
		return nil
	}

	m := map[string]any{
		"s3_uri": aws.ToString(apiObject.S3Uri),
	}

	if v := apiObject.TestS3Uri; v != nil {
		m["test_s3_uri"] = aws.ToString(v)
	}

	return []any{m}
}

func flattenDocuments(apiObject *types.EntityRecognizerDocuments) []any {
	if apiObject == nil {
		return nil
	}

	m := map[string]any{
		"s3_uri":       aws.ToString(apiObject.S3Uri),
		"input_format": apiObject.InputFormat,
	}

	if v := apiObject.TestS3Uri; v != nil {
		m["test_s3_uri"] = aws.ToString(v)
	}

	return []any{m}
}

func flattenEntityList(apiObject *types.EntityRecognizerEntityList) []any {
	if apiObject == nil {
		return nil
	}

	m := map[string]any{
		"s3_uri": aws.ToString(apiObject.S3Uri),
	}

	return []any{m}
}

func getEntityRecognizerInputDataConfig(d resourceGetter) map[string]any {
	v := d.Get("input_data_config").([]any)
	if len(v) == 0 {
		return nil
	}

	return v[0].(map[string]any)
}

func expandEntityRecognizerInputDataConfig(tfMap map[string]any) *types.EntityRecognizerInputDataConfig {
	if len(tfMap) == 0 {
		return nil
	}

	a := &types.EntityRecognizerInputDataConfig{
		EntityTypes:        expandEntityTypes(tfMap["entity_types"].(*schema.Set)),
		Annotations:        expandAnnotations(tfMap["annotations"].([]any)),
		AugmentedManifests: expandAugmentedManifests(tfMap["augmented_manifests"].(*schema.Set)),
		DataFormat:         types.EntityRecognizerDataFormat(tfMap["data_format"].(string)),
		Documents:          expandDocuments(tfMap["documents"].([]any)),
		EntityList:         expandEntityList(tfMap["entity_list"].([]any)),
	}

	return a
}

func expandEntityTypes(tfSet *schema.Set) []types.EntityTypesListItem {
	if tfSet.Len() == 0 {
		return nil
	}

	var s []types.EntityTypesListItem

	for _, r := range tfSet.List() {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}

		a := expandEntityTypesListItem(m)
		if a == nil {
			continue
		}

		s = append(s, *a)
	}

	return s
}

func expandEntityTypesListItem(tfMap map[string]any) *types.EntityTypesListItem {
	if tfMap == nil {
		return nil
	}

	a := &types.EntityTypesListItem{}

	if v, ok := tfMap[names.AttrType].(string); ok && v != "" {
		a.Type = aws.String(v)
	}

	return a
}

func expandAnnotations(tfList []any) *types.EntityRecognizerAnnotations {
	if len(tfList) == 0 {
		return nil
	}

	tfMap := tfList[0].(map[string]any)

	a := &types.EntityRecognizerAnnotations{
		S3Uri: aws.String(tfMap["s3_uri"].(string)),
	}

	if v, ok := tfMap["test_s3_uri"].(string); ok && v != "" {
		a.TestS3Uri = aws.String(v)
	}

	return a
}

func expandDocuments(tfList []any) *types.EntityRecognizerDocuments {
	if len(tfList) == 0 {
		return nil
	}

	tfMap := tfList[0].(map[string]any)

	a := &types.EntityRecognizerDocuments{
		S3Uri:       aws.String(tfMap["s3_uri"].(string)),
		InputFormat: types.InputFormat(tfMap["input_format"].(string)),
	}

	if v, ok := tfMap["test_s3_uri"].(string); ok && v != "" {
		a.TestS3Uri = aws.String(v)
	}

	return a
}

func expandEntityList(tfList []any) *types.EntityRecognizerEntityList {
	if len(tfList) == 0 {
		return nil
	}

	tfMap := tfList[0].(map[string]any)

	a := &types.EntityRecognizerEntityList{
		S3Uri: aws.String(tfMap["s3_uri"].(string)),
	}

	return a
}

func entityRecognizerParseARN(arnString string) (string, error) {
	arn, err := arn.Parse(arnString)
	if err != nil {
		return "", err
	}
	re := regexache.MustCompile(`^entity-recognizer/([[:alnum:]-]+)`)
	matches := re.FindStringSubmatch(arn.Resource)
	if len(matches) != 2 {
		return "", fmt.Errorf("unable to parse %q", arnString)
	}
	name := matches[1]

	return name, nil
}

func listEntityRecognizers(ctx context.Context, conn *comprehend.Client, input *comprehend.ListEntityRecognizersInput) iter.Seq2[*types.EntityRecognizerProperties, error] {
	return tfiter.ConcatValuePointersWithError(listEntityRecognizerPages(ctx, conn, input))
}

func listEntityRecognizerPages(ctx context.Context, conn *comprehend.Client, input *comprehend.ListEntityRecognizersInput) iter.Seq2[[]types.EntityRecognizerProperties, error] {
	return func(yield func([]types.EntityRecognizerProperties, error) bool) {
		pages := comprehend.NewListEntityRecognizersPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(nil, fmt.Errorf("listing Comprehend Entity Recognizers: %w", err))
				return
			}

			if !yield(page.EntityRecognizerPropertiesList, nil) {
				return
			}
		}
	}
}

var createEntityRecognizerRateLimiters tfsync.Map[string, *rate.Limiter]

func createEntityRecognizer(ctx context.Context, conn *comprehend.Client, input *comprehend.CreateEntityRecognizerInput, timeout time.Duration) (*comprehend.CreateEntityRecognizerOutput, error) {
	limiter, _ := createEntityRecognizerRateLimiters.LoadOrStore(conn.Options().Region, rate.NewLimiter(rate.Every(time.Second), 1))
	var output *comprehend.CreateEntityRecognizerOutput
	err := retryRateLimitedOperation(ctx, conn, timeout, limiter, func(ctx context.Context, optFn func(*comprehend.Options)) error {
		var err error
		output, err = conn.CreateEntityRecognizer(ctx, input, optFn)
		return err
	})
	return output, err
}

var stopTrainingEntityRecognizerRateLimiters tfsync.Map[string, *rate.Limiter]

func stopTrainingEntityRecognizer(ctx context.Context, conn *comprehend.Client, id string, timeout time.Duration) error {
	limiter, _ := stopTrainingEntityRecognizerRateLimiters.LoadOrStore(conn.Options().Region, rate.NewLimiter(rate.Every(time.Second), 1))
	input := comprehend.StopTrainingEntityRecognizerInput{
		EntityRecognizerArn: aws.String(id),
	}
	return retryRateLimitedOperation(ctx, conn, timeout, limiter, func(ctx context.Context, optFn func(*comprehend.Options)) error {
		_, err := conn.StopTrainingEntityRecognizer(ctx, &input, optFn)
		return err
	})
}

var deleteEntityRecognizerRateLimiters tfsync.Map[string, *rate.Limiter]

func deleteEntityRecognizer(ctx context.Context, conn *comprehend.Client, id string, timeout time.Duration) error {
	limiter, _ := deleteEntityRecognizerRateLimiters.LoadOrStore(conn.Options().Region, rate.NewLimiter(rate.Every(time.Second), 1))
	input := comprehend.DeleteEntityRecognizerInput{
		EntityRecognizerArn: aws.String(id),
	}
	return retryRateLimitedOperation(ctx, conn, timeout, limiter, func(ctx context.Context, optFn func(*comprehend.Options)) error {
		_, err := conn.DeleteEntityRecognizer(ctx, &input, optFn)
		return err
	})
}
