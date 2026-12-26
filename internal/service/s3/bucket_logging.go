// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package s3

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_s3_bucket_logging", name="Bucket Logging")
// @IdentityAttribute("bucket")
// @IdentityVersion(1)
// @Testing(preIdentityVersion="v6.9.0")
// @Testing(identityVersion="0;v6.10.0")
// @Testing(identityVersion="1;v6.31.0")
func resourceBucketLogging() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceBucketLoggingCreate,
		ReadWithoutTimeout:   resourceBucketLoggingRead,
		UpdateWithoutTimeout: resourceBucketLoggingUpdate,
		DeleteWithoutTimeout: resourceBucketLoggingDelete,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrBucket: {
					Type:         schema.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: validation.StringLenBetween(1, 63),
				},
				names.AttrExpectedBucketOwner: {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: verify.ValidAccountID,
					Deprecated:   "expected_bucket_owner is deprecated. It will be removed in a future verion of the provider.",
				},
				"target_bucket": {
					Type:     schema.TypeString,
					Required: true,
				},
				"target_grant": {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"grantee": {
								Type:     schema.TypeList,
								Required: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrDisplayName: {
											Type:     schema.TypeString,
											Computed: true,
											Deprecated: "display_name is deprecated. This attribute is no longer returned by " +
												"AWS and will be removed in a future major version.",
										},
										"email_address": {
											Type:     schema.TypeString,
											Optional: true,
										},
										names.AttrID: {
											Type:     schema.TypeString,
											Optional: true,
										},
										names.AttrType: {
											Type:             schema.TypeString,
											Required:         true,
											ValidateDiagFunc: enum.Validate[types.Type](),
										},
										names.AttrURI: {
											Type:     schema.TypeString,
											Optional: true,
										},
									},
								},
							},
							"permission": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[types.BucketLogsPermission](),
							},
						},
					},
				},
				"target_object_key_format": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"partitioned_prefix": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"partition_date_source": {
											Type:             schema.TypeString,
											Required:         true,
											ValidateDiagFunc: enum.Validate[types.PartitionDateSource](),
										},
									},
								},
								ExactlyOneOf: []string{"target_object_key_format.0.partitioned_prefix", "target_object_key_format.0.simple_prefix"},
							},
							"simple_prefix": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{},
								},
								ExactlyOneOf: []string{"target_object_key_format.0.partitioned_prefix", "target_object_key_format.0.simple_prefix"},
							},
						},
					},
				},
				"target_prefix": {
					Type:     schema.TypeString,
					Required: true,
				},
			}
		},

		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, meta any) error {
			if d.Id() == "" {
				return nil
			}
			if d.HasChange(names.AttrExpectedBucketOwner) {
				o, n := d.GetChange(names.AttrExpectedBucketOwner)
				os, ns := o.(string), n.(string)
				if os == ns {
					return nil
				}
				if os == "" && ns == meta.(*conns.AWSClient).AccountID(ctx) {
					return nil
				}
				return d.ForceNew(names.AttrExpectedBucketOwner)
			}
			return nil
		},
	}
}

func resourceBucketLoggingCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3Client(ctx)

	bucket := d.Get(names.AttrBucket).(string)
	if isDirectoryBucket(bucket) {
		conn = meta.(*conns.AWSClient).S3ExpressClient(ctx)
	}
	expectedBucketOwner := d.Get(names.AttrExpectedBucketOwner).(string)
	input := s3.PutBucketLoggingInput{
		Bucket: aws.String(bucket),
		BucketLoggingStatus: &types.BucketLoggingStatus{
			LoggingEnabled: &types.LoggingEnabled{
				TargetBucket: aws.String(d.Get("target_bucket").(string)),
				TargetPrefix: aws.String(d.Get("target_prefix").(string)),
			},
		},
	}
	if expectedBucketOwner != "" {
		input.ExpectedBucketOwner = aws.String(expectedBucketOwner)
	}

	if v, ok := d.GetOk("target_grant"); ok && v.(*schema.Set).Len() > 0 {
		input.BucketLoggingStatus.LoggingEnabled.TargetGrants = expandTargetGrants(v.(*schema.Set).List())
	}

	if v, ok := d.GetOk("target_object_key_format"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.BucketLoggingStatus.LoggingEnabled.TargetObjectKeyFormat = expandTargetObjectKeyFormat(v.([]any)[0].(map[string]any))
	}

	_, err := tfresource.RetryWhenAWSErrCodeEquals(ctx, bucketPropagationTimeout, func(ctx context.Context) (any, error) {
		return conn.PutBucketLogging(ctx, &input)
	}, errCodeNoSuchBucket)

	if tfawserr.ErrMessageContains(err, errCodeInvalidArgument, "BucketLoggingStatus is not valid, expected CreateBucketConfiguration") ||
		tfawserr.ErrMessageContains(err, errCodeNotImplemented, "The information you provided implies functionality that is not implemented") {
		err = errDirectoryBucket(err)
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating S3 Bucket (%s) Logging: %s", bucket, err)
	}

	d.SetId(createResourceID(bucket, expectedBucketOwner))

	_, err = tfresource.RetryWhenNotFound(ctx, bucketPropagationTimeout, func(ctx context.Context) (any, error) {
		return findLoggingEnabled(ctx, conn, bucket, expectedBucketOwner)
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for S3 Bucket Logging (%s) create: %s", d.Id(), err)
	}

	return append(diags, resourceBucketLoggingRead(ctx, d, meta)...)
}

func resourceBucketLoggingRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3Client(ctx)

	bucket, expectedBucketOwner, err := parseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	if isDirectoryBucket(bucket) {
		conn = meta.(*conns.AWSClient).S3ExpressClient(ctx)
	}

	loggingEnabled, err := findLoggingEnabled(ctx, conn, bucket, expectedBucketOwner)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] S3 Bucket Logging (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading S3 Bucket Logging (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrBucket, bucket)
	d.Set(names.AttrExpectedBucketOwner, expectedBucketOwner)
	if err := resourceBucketLoggingFlatten(loggingEnabled, d); err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	return diags
}

func resourceBucketLoggingFlatten(loggingEnabled *types.LoggingEnabled, d *schema.ResourceData) error {
	d.Set("target_bucket", loggingEnabled.TargetBucket)
	if err := d.Set("target_grant", flattenTargetGrants(loggingEnabled.TargetGrants)); err != nil {
		return fmt.Errorf("setting target_grant: %w", err)
	}
	// Amazon S3 only returns TargetObjectKeyFormat when it was explicitly set. S3-compatible
	// backends (e.g. Ceph RADOS Gateway, OVHcloud Object Storage) always return it, with its
	// default SimplePrefix. Keep that default out of state unless target_object_key_format is
	// configured, otherwise a configuration without the block has a perpetual diff.
	if v := loggingEnabled.TargetObjectKeyFormat; v != nil && (v.SimplePrefix == nil || targetObjectKeyFormatConfigured(d)) {
		if err := d.Set("target_object_key_format", []any{flattenTargetObjectKeyFormat(v)}); err != nil {
			return fmt.Errorf("setting target_object_key_format: %w", err)
		}
	} else {
		d.Set("target_object_key_format", nil)
	}
	d.Set("target_prefix", loggingEnabled.TargetPrefix)

	return nil
}

func resourceBucketLoggingUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3Client(ctx)

	bucket, expectedBucketOwner, err := parseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	if isDirectoryBucket(bucket) {
		conn = meta.(*conns.AWSClient).S3ExpressClient(ctx)
	}

	input := s3.PutBucketLoggingInput{
		Bucket: aws.String(bucket),
		BucketLoggingStatus: &types.BucketLoggingStatus{
			LoggingEnabled: &types.LoggingEnabled{
				TargetBucket: aws.String(d.Get("target_bucket").(string)),
				TargetPrefix: aws.String(d.Get("target_prefix").(string)),
			},
		},
	}
	if expectedBucketOwner != "" {
		input.ExpectedBucketOwner = aws.String(expectedBucketOwner)
	}

	if v, ok := d.GetOk("target_grant"); ok && v.(*schema.Set).Len() > 0 {
		input.BucketLoggingStatus.LoggingEnabled.TargetGrants = expandTargetGrants(v.(*schema.Set).List())
	}

	if v, ok := d.GetOk("target_object_key_format"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.BucketLoggingStatus.LoggingEnabled.TargetObjectKeyFormat = expandTargetObjectKeyFormat(v.([]any)[0].(map[string]any))
	}

	_, err = conn.PutBucketLogging(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating S3 Bucket Logging (%s): %s", d.Id(), err)
	}

	return append(diags, resourceBucketLoggingRead(ctx, d, meta)...)
}

func resourceBucketLoggingDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).S3Client(ctx)

	bucket, expectedBucketOwner, err := parseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	if isDirectoryBucket(bucket) {
		conn = meta.(*conns.AWSClient).S3ExpressClient(ctx)
	}

	input := s3.PutBucketLoggingInput{
		Bucket:              aws.String(bucket),
		BucketLoggingStatus: &types.BucketLoggingStatus{},
	}
	if expectedBucketOwner != "" {
		input.ExpectedBucketOwner = aws.String(expectedBucketOwner)
	}

	_, err = conn.PutBucketLogging(ctx, &input)

	if tfawserr.ErrCodeEquals(err, errCodeNoSuchBucket) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting S3 Bucket Logging (%s): %s", d.Id(), err)
	}

	// Don't wait for the logging to disappear as it still exists after update.

	return diags
}

func findLoggingEnabled(ctx context.Context, conn *s3.Client, bucketName, expectedBucketOwner string) (*types.LoggingEnabled, error) {
	input := s3.GetBucketLoggingInput{
		Bucket: aws.String(bucketName),
	}
	if expectedBucketOwner != "" {
		input.ExpectedBucketOwner = aws.String(expectedBucketOwner)
	}

	output, err := conn.GetBucketLogging(ctx, &input)

	if tfawserr.ErrCodeEquals(err, errCodeNoSuchBucket) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.LoggingEnabled == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.LoggingEnabled, nil
}

func expandTargetGrants(l []any) []types.TargetGrant {
	var grants []types.TargetGrant

	for _, tfMapRaw := range l {
		tfMap, ok := tfMapRaw.(map[string]any)
		if !ok {
			continue
		}

		grant := types.TargetGrant{}

		if v, ok := tfMap["grantee"].([]any); ok && len(v) > 0 && v[0] != nil {
			grant.Grantee = expandLoggingGrantee(v)
		}

		if v, ok := tfMap["permission"].(string); ok && v != "" {
			grant.Permission = types.BucketLogsPermission(v)
		}

		grants = append(grants, grant)
	}

	return grants
}

func expandLoggingGrantee(l []any) *types.Grantee {
	if len(l) == 0 || l[0] == nil {
		return nil
	}

	tfMap, ok := l[0].(map[string]any)
	if !ok {
		return nil
	}

	grantee := &types.Grantee{}

	if v, ok := tfMap[names.AttrDisplayName].(string); ok && v != "" {
		grantee.DisplayName = aws.String(v)
	}

	if v, ok := tfMap["email_address"].(string); ok && v != "" {
		grantee.EmailAddress = aws.String(v)
	}

	if v, ok := tfMap[names.AttrID].(string); ok && v != "" {
		grantee.ID = aws.String(v)
	}

	if v, ok := tfMap[names.AttrType].(string); ok && v != "" {
		grantee.Type = types.Type(v)
	}

	if v, ok := tfMap[names.AttrURI].(string); ok && v != "" {
		grantee.URI = aws.String(v)
	}

	return grantee
}

func flattenTargetGrants(grants []types.TargetGrant) []any {
	var results []any

	for _, grant := range grants {
		m := map[string]any{
			"permission": grant.Permission,
		}

		if grant.Grantee != nil {
			m["grantee"] = flattenLoggingGrantee(grant.Grantee)
		}

		results = append(results, m)
	}

	return results
}

func flattenLoggingGrantee(g *types.Grantee) []any {
	if g == nil {
		return []any{}
	}

	m := map[string]any{
		names.AttrType: g.Type,
	}

	if g.DisplayName != nil {
		m[names.AttrDisplayName] = aws.ToString(g.DisplayName)
	}

	if g.EmailAddress != nil {
		m["email_address"] = aws.ToString(g.EmailAddress)
	}

	if g.ID != nil {
		m[names.AttrID] = aws.ToString(g.ID)
	}

	if g.URI != nil {
		m[names.AttrURI] = aws.ToString(g.URI)
	}

	return []any{m}
}

func targetObjectKeyFormatConfigured(d *schema.ResourceData) bool {
	v, ok := d.GetOk("target_object_key_format")

	return ok && len(v.([]any)) > 0 && v.([]any)[0] != nil
}

func expandTargetObjectKeyFormat(tfMap map[string]any) *types.TargetObjectKeyFormat {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.TargetObjectKeyFormat{}

	if v, ok := tfMap["partitioned_prefix"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.PartitionedPrefix = expandPartitionedPrefix(v[0].(map[string]any))
	}

	if v, ok := tfMap["simple_prefix"]; ok && len(v.([]any)) > 0 {
		apiObject.SimplePrefix = &types.SimplePrefix{}
	}

	return apiObject
}

func expandPartitionedPrefix(tfMap map[string]any) *types.PartitionedPrefix {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.PartitionedPrefix{}

	if v, ok := tfMap["partition_date_source"].(string); ok && v != "" {
		apiObject.PartitionDateSource = types.PartitionDateSource(v)
	}

	return apiObject
}

func flattenTargetObjectKeyFormat(apiObject *types.TargetObjectKeyFormat) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.PartitionedPrefix; v != nil {
		tfMap["partitioned_prefix"] = []any{flattenPartitionedPrefix(v)}
	}

	if apiObject.SimplePrefix != nil {
		tfMap["simple_prefix"] = make([]map[string]any, 1)
	}

	return tfMap
}

func flattenPartitionedPrefix(apiObject *types.PartitionedPrefix) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"partition_date_source": apiObject.PartitionDateSource,
	}

	return tfMap
}
