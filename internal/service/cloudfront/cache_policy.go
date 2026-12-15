// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package cloudfront

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_cloudfront_cache_policy", name="Cache Policy")
func resourceCachePolicy() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceCachePolicyCreate,
		ReadWithoutTimeout:   resourceCachePolicyRead,
		UpdateWithoutTimeout: resourceCachePolicyUpdate,
		DeleteWithoutTimeout: resourceCachePolicyDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		CustomizeDiff: resourceCachePolicyCustomizeDiff,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrComment: {
					Type:     schema.TypeString,
					Optional: true,
				},
				"default_ttl": {
					Type:     schema.TypeInt,
					Optional: true,
					Default:  86400,
				},
				"etag": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"max_ttl": {
					Type:     schema.TypeInt,
					Optional: true,
					Default:  31536000,
				},
				"min_ttl": {
					Type:     schema.TypeInt,
					Optional: true,
				},
				names.AttrName: {
					Type:     schema.TypeString,
					Required: true,
				},
				"parameters_in_cache_key_and_forwarded_to_origin": {
					Type:     schema.TypeList,
					MaxItems: 1,
					Required: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"cookies_config": {
								Type:     schema.TypeList,
								MaxItems: 1,
								Required: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"cookie_behavior": {
											Type:             schema.TypeString,
											Required:         true,
											ValidateDiagFunc: enum.Validate[awstypes.CachePolicyCookieBehavior](),
										},
										"cookies": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													attrItems: {
														Type:     schema.TypeSet,
														Optional: true,
														Elem:     &schema.Schema{Type: schema.TypeString},
													},
												},
											},
										},
									},
								},
							},
							"enable_accept_encoding_brotli": {
								Type:     schema.TypeBool,
								Optional: true,
							},
							"enable_accept_encoding_gzip": {
								Type:     schema.TypeBool,
								Optional: true,
							},
							"headers_config": {
								Type:     schema.TypeList,
								MaxItems: 1,
								Required: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"header_behavior": {
											Type:             schema.TypeString,
											Optional:         true,
											ValidateDiagFunc: enum.Validate[awstypes.CachePolicyHeaderBehavior](),
										},
										"headers": {
											Type:     schema.TypeList,
											Optional: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													attrItems: {
														Type:     schema.TypeSet,
														Optional: true,
														Elem:     &schema.Schema{Type: schema.TypeString},
													},
												},
											},
										},
									},
								},
							},
							"query_strings_config": {
								Type:     schema.TypeList,
								MaxItems: 1,
								Required: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"query_string_behavior": {
											Type:             schema.TypeString,
											Required:         true,
											ValidateDiagFunc: enum.Validate[awstypes.CachePolicyQueryStringBehavior](),
										},
										"query_strings": {
											Type:     schema.TypeList,
											MaxItems: 1,
											Optional: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													attrItems: {
														Type:     schema.TypeSet,
														Optional: true,
														Elem:     &schema.Schema{Type: schema.TypeString},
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
			}
		},
	}
}

func resourceCachePolicyCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).CloudFrontClient(ctx)

	name := d.Get(names.AttrName).(string)
	apiObject := &awstypes.CachePolicyConfig{
		DefaultTTL: aws.Int64(int64(d.Get("default_ttl").(int))),
		MaxTTL:     aws.Int64(int64(d.Get("max_ttl").(int))),
		MinTTL:     aws.Int64(int64(d.Get("min_ttl").(int))),
		Name:       aws.String(name),
	}

	if v, ok := d.GetOk(names.AttrComment); ok {
		apiObject.Comment = aws.String(v.(string))
	}

	if v, ok := d.GetOk("parameters_in_cache_key_and_forwarded_to_origin"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		apiObject.ParametersInCacheKeyAndForwardedToOrigin = expandParametersInCacheKeyAndForwardedToOrigin(v.([]any)[0].(map[string]any))
	}

	input := &cloudfront.CreateCachePolicyInput{
		CachePolicyConfig: apiObject,
	}

	output, err := conn.CreateCachePolicy(ctx, input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating CloudFront Cache Policy (%s): %s", name, err)
	}

	d.SetId(aws.ToString(output.CachePolicy.Id))

	return append(diags, resourceCachePolicyRead(ctx, d, meta)...)
}

func resourceCachePolicyRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).CloudFrontClient(ctx)

	output, err := findCachePolicyByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] CloudFront Cache Policy (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading CloudFront Cache Policy (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, cachePolicyARN(ctx, meta.(*conns.AWSClient), d.Id()))
	apiObject := output.CachePolicy.CachePolicyConfig
	d.Set(names.AttrComment, apiObject.Comment)
	d.Set("default_ttl", apiObject.DefaultTTL)
	d.Set("etag", output.ETag)
	d.Set("max_ttl", apiObject.MaxTTL)
	d.Set("min_ttl", apiObject.MinTTL)
	d.Set(names.AttrName, apiObject.Name)
	if apiObject.ParametersInCacheKeyAndForwardedToOrigin != nil {
		if err := d.Set("parameters_in_cache_key_and_forwarded_to_origin", []any{flattenParametersInCacheKeyAndForwardedToOrigin(apiObject.ParametersInCacheKeyAndForwardedToOrigin)}); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting parameters_in_cache_key_and_forwarded_to_origin: %s", err)
		}
	} else {
		d.Set("parameters_in_cache_key_and_forwarded_to_origin", nil)
	}

	return diags
}

func resourceCachePolicyUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).CloudFrontClient(ctx)

	//
	// https://docs.aws.amazon.com/cloudfront/latest/APIReference/API_UpdateCachePolicy.html:
	// "When you update a cache policy configuration, all the fields are updated with the values provided in the request. You cannot update some fields independent of others."
	//
	apiObject := &awstypes.CachePolicyConfig{
		DefaultTTL: aws.Int64(int64(d.Get("default_ttl").(int))),
		MaxTTL:     aws.Int64(int64(d.Get("max_ttl").(int))),
		MinTTL:     aws.Int64(int64(d.Get("min_ttl").(int))),
		Name:       aws.String(d.Get(names.AttrName).(string)),
	}

	if v, ok := d.GetOk(names.AttrComment); ok {
		apiObject.Comment = aws.String(v.(string))
	}

	if v, ok := d.GetOk("parameters_in_cache_key_and_forwarded_to_origin"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		apiObject.ParametersInCacheKeyAndForwardedToOrigin = expandParametersInCacheKeyAndForwardedToOrigin(v.([]any)[0].(map[string]any))
	}

	input := &cloudfront.UpdateCachePolicyInput{
		CachePolicyConfig: apiObject,
		Id:                aws.String(d.Id()),
		IfMatch:           aws.String(d.Get("etag").(string)),
	}

	_, err := conn.UpdateCachePolicy(ctx, input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating CloudFront Cache Policy (%s): %s", d.Id(), err)
	}

	return append(diags, resourceCachePolicyRead(ctx, d, meta)...)
}

func resourceCachePolicyDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).CloudFrontClient(ctx)

	log.Printf("[DEBUG] Deleting CloudFront Cache Policy: (%s)", d.Id())
	input := cloudfront.DeleteCachePolicyInput{
		Id:      aws.String(d.Id()),
		IfMatch: aws.String(d.Get("etag").(string)),
	}
	_, err := conn.DeleteCachePolicy(ctx, &input)

	if errs.IsA[*awstypes.NoSuchCachePolicy](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting CloudFront Cache Policy (%s): %s", d.Id(), err)
	}

	return diags
}

func findCachePolicyByID(ctx context.Context, conn *cloudfront.Client, id string) (*cloudfront.GetCachePolicyOutput, error) {
	input := &cloudfront.GetCachePolicyInput{
		Id: aws.String(id),
	}

	output, err := conn.GetCachePolicy(ctx, input)

	if errs.IsA[*awstypes.NoSuchCachePolicy](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.CachePolicy == nil || output.CachePolicy.CachePolicyConfig == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func expandParametersInCacheKeyAndForwardedToOrigin(tfMap map[string]any) *awstypes.ParametersInCacheKeyAndForwardedToOrigin {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.ParametersInCacheKeyAndForwardedToOrigin{}

	if v, ok := tfMap["cookies_config"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.CookiesConfig = expandCachePolicyCookiesConfig(v[0].(map[string]any))
	}

	if v, ok := tfMap["enable_accept_encoding_brotli"].(bool); ok {
		apiObject.EnableAcceptEncodingBrotli = aws.Bool(v)
	}

	if v, ok := tfMap["enable_accept_encoding_gzip"].(bool); ok {
		apiObject.EnableAcceptEncodingGzip = aws.Bool(v)
	}

	if v, ok := tfMap["headers_config"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.HeadersConfig = expandCachePolicyHeadersConfig(v[0].(map[string]any))
	}

	if v, ok := tfMap["query_strings_config"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.QueryStringsConfig = expandCachePolicyQueryStringsConfig(v[0].(map[string]any))
	}

	return apiObject
}

func expandCachePolicyCookiesConfig(tfMap map[string]any) *awstypes.CachePolicyCookiesConfig {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.CachePolicyCookiesConfig{}

	if v, ok := tfMap["cookie_behavior"].(string); ok && v != "" {
		apiObject.CookieBehavior = awstypes.CachePolicyCookieBehavior(v)
	}

	if v, ok := tfMap["cookies"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.Cookies = expandCookieNames(v[0].(map[string]any))
	}

	return apiObject
}

func expandCookieNames(tfMap map[string]any) *awstypes.CookieNames {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.CookieNames{}

	if v, ok := tfMap[attrItems].(*schema.Set); ok && v.Len() > 0 {
		items := flex.ExpandStringValueSet(v)
		apiObject.Items = items
		apiObject.Quantity = aws.Int32(int32(len(items)))
	}

	return apiObject
}

func expandCachePolicyHeadersConfig(tfMap map[string]any) *awstypes.CachePolicyHeadersConfig {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.CachePolicyHeadersConfig{}

	if v, ok := tfMap["header_behavior"].(string); ok && v != "" {
		apiObject.HeaderBehavior = awstypes.CachePolicyHeaderBehavior(v)
	}

	if v, ok := tfMap["headers"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.Headers = expandHeaders(v[0].(map[string]any))
	}

	return apiObject
}

func expandHeaders(tfMap map[string]any) *awstypes.Headers {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.Headers{}

	if v, ok := tfMap[attrItems].(*schema.Set); ok && v.Len() > 0 {
		items := flex.ExpandStringValueSet(v)
		apiObject.Items = items
		apiObject.Quantity = aws.Int32(int32(len(items)))
	}

	return apiObject
}

func expandCachePolicyQueryStringsConfig(tfMap map[string]any) *awstypes.CachePolicyQueryStringsConfig {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.CachePolicyQueryStringsConfig{}

	if v, ok := tfMap["query_string_behavior"].(string); ok && v != "" {
		apiObject.QueryStringBehavior = awstypes.CachePolicyQueryStringBehavior(v)
	}

	if v, ok := tfMap["query_strings"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.QueryStrings = expandQueryStringNames(v[0].(map[string]any))
	}

	return apiObject
}

func expandQueryStringNames(tfMap map[string]any) *awstypes.QueryStringNames {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.QueryStringNames{}

	if v, ok := tfMap[attrItems].(*schema.Set); ok && v.Len() > 0 {
		items := flex.ExpandStringValueSet(v)
		apiObject.Items = items
		apiObject.Quantity = aws.Int32(int32(len(items)))
	}

	return apiObject
}

func flattenParametersInCacheKeyAndForwardedToOrigin(apiObject *awstypes.ParametersInCacheKeyAndForwardedToOrigin) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := flattenCachePolicyCookiesConfig(apiObject.CookiesConfig); len(v) > 0 {
		tfMap["cookies_config"] = []any{v}
	}

	if v := apiObject.EnableAcceptEncodingBrotli; v != nil {
		tfMap["enable_accept_encoding_brotli"] = aws.ToBool(v)
	}

	if v := apiObject.EnableAcceptEncodingGzip; v != nil {
		tfMap["enable_accept_encoding_gzip"] = aws.ToBool(v)
	}

	if v := flattenCachePolicyHeadersConfig(apiObject.HeadersConfig); len(v) > 0 {
		tfMap["headers_config"] = []any{v}
	}

	if v := flattenCachePolicyQueryStringsConfig(apiObject.QueryStringsConfig); len(v) > 0 {
		tfMap["query_strings_config"] = []any{v}
	}

	return tfMap
}

func flattenCachePolicyCookiesConfig(apiObject *awstypes.CachePolicyCookiesConfig) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"cookie_behavior": apiObject.CookieBehavior,
	}

	if v := flattenCookieNames(apiObject.Cookies); len(v) > 0 {
		tfMap["cookies"] = []any{v}
	}

	return tfMap
}

func flattenCookieNames(apiObject *awstypes.CookieNames) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.Items; len(v) > 0 {
		tfMap[attrItems] = v
	}

	return tfMap
}

func flattenCachePolicyHeadersConfig(apiObject *awstypes.CachePolicyHeadersConfig) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"header_behavior": apiObject.HeaderBehavior,
	}

	if v := flattenHeaders(apiObject.Headers); len(v) > 0 {
		tfMap["headers"] = []any{v}
	}

	return tfMap
}

func flattenHeaders(apiObject *awstypes.Headers) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.Items; len(v) > 0 {
		tfMap[attrItems] = v
	}

	return tfMap
}

func flattenCachePolicyQueryStringsConfig(apiObject *awstypes.CachePolicyQueryStringsConfig) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"query_string_behavior": apiObject.QueryStringBehavior,
	}

	if v := flattenQueryStringNames(apiObject.QueryStrings); len(v) > 0 {
		tfMap["query_strings"] = []any{v}
	}

	return tfMap
}

func flattenQueryStringNames(apiObject *awstypes.QueryStringNames) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.Items; len(v) > 0 {
		tfMap[attrItems] = v
	}

	return tfMap
}

// See https://docs.aws.amazon.com/service-authorization/latest/reference/list_amazoncloudfront.html#amazoncloudfront-resources-for-iam-policies.
func cachePolicyARN(ctx context.Context, c *conns.AWSClient, id string) string {
	return c.GlobalARN(ctx, "cloudfront", "cache-policy/"+id)
}

// cachePolicyDiffer is the subset of *schema.ResourceDiff used by validateCachePolicyZeroTTLs.
type cachePolicyDiffer interface {
	Get(key string) any
	GetOk(key string) (any, bool)
	NewValueKnown(key string) bool
}

func resourceCachePolicyCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	return validateCachePolicyZeroTTLs(d)
}

func validateCachePolicyZeroTTLs(d cachePolicyDiffer) error {
	if !d.NewValueKnown("min_ttl") || !d.NewValueKnown("default_ttl") || !d.NewValueKnown("max_ttl") {
		return nil
	}

	if d.Get("min_ttl").(int) != 0 || d.Get("default_ttl").(int) != 0 || d.Get("max_ttl").(int) != 0 {
		return nil
	}

	v, ok := d.GetOk("parameters_in_cache_key_and_forwarded_to_origin")
	if !ok {
		return nil
	}

	tfList, ok := v.([]any)
	if !ok || len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap, ok := tfList[0].(map[string]any)
	if !ok {
		return nil
	}

	params := expandParametersInCacheKeyAndForwardedToOrigin(tfMap)

	const (
		paramsPrefix = "parameters_in_cache_key_and_forwarded_to_origin.0."
		zeroTTLs     = "min_ttl, default_ttl, and max_ttl are all 0"
	)
	var errs []error

	if key := paramsPrefix + "enable_accept_encoding_brotli"; d.NewValueKnown(key) && aws.ToBool(params.EnableAcceptEncodingBrotli) {
		errs = append(errs, fmt.Errorf("%s cannot be true when %s", key, zeroTTLs))
	}

	if key := paramsPrefix + "enable_accept_encoding_gzip"; d.NewValueKnown(key) && aws.ToBool(params.EnableAcceptEncodingGzip) {
		errs = append(errs, fmt.Errorf("%s cannot be true when %s", key, zeroTTLs))
	}

	if key := paramsPrefix + "cookies_config.0.cookie_behavior"; d.NewValueKnown(key) && params.CookiesConfig != nil {
		if behavior := params.CookiesConfig.CookieBehavior; behavior != "" && behavior != awstypes.CachePolicyCookieBehaviorNone {
			errs = append(errs, fmt.Errorf("%s must be %q when %s, got %q", key, awstypes.CachePolicyCookieBehaviorNone, zeroTTLs, behavior))
		}
	}

	if key := paramsPrefix + "headers_config.0.header_behavior"; d.NewValueKnown(key) && params.HeadersConfig != nil {
		if behavior := params.HeadersConfig.HeaderBehavior; behavior != "" && behavior != awstypes.CachePolicyHeaderBehaviorNone {
			errs = append(errs, fmt.Errorf("%s must be %q when %s, got %q", key, awstypes.CachePolicyHeaderBehaviorNone, zeroTTLs, behavior))
		}
	}

	if key := paramsPrefix + "query_strings_config.0.query_string_behavior"; d.NewValueKnown(key) && params.QueryStringsConfig != nil {
		if behavior := params.QueryStringsConfig.QueryStringBehavior; behavior != "" && behavior != awstypes.CachePolicyQueryStringBehaviorNone {
			errs = append(errs, fmt.Errorf("%s must be %q when %s, got %q", key, awstypes.CachePolicyQueryStringBehaviorNone, zeroTTLs, behavior))
		}
	}

	return errors.Join(errs...)
}
