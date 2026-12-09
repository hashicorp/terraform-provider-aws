// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package iam

import (
	"context"
	"fmt"
	"log"
	"maps"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	awstypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_iam_openid_connect_provider", name="OIDC Provider")
// @Tags(identifierAttribute="arn", resourceType="OIDCProvider")
// @Testing(name="OpenIDConnectProvider")
// @ArnIdentity
// @Testing(preIdentityVersion="v6.4.0")
func resourceOpenIDConnectProvider() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceOpenIDConnectProviderCreate,
		ReadWithoutTimeout:   resourceOpenIDConnectProviderRead,
		UpdateWithoutTimeout: resourceOpenIDConnectProviderUpdate,
		DeleteWithoutTimeout: resourceOpenIDConnectProviderDelete,

		SchemaFunc: func() map[string]*schema.Schema {
			keyDefinition := &schema.Resource{SchemaFunc: func() map[string]*schema.Schema {
				return map[string]*schema.Schema{
					"source_key": {
						Type:         schema.TypeString,
						Required:     true,
						ValidateFunc: validateOIDCContextProviderKey,
					},
					"target_key": {
						Type:         schema.TypeString,
						Optional:     true,
						Computed:     true,
						ValidateFunc: validateOIDCContextProviderKey,
					},
				}
			}}
			hashKeyDefinition := schema.HashResource(keyDefinition)

			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"context_provider": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{Schema: map[string]*schema.Schema{
						"subject_source_key": {
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validateOIDCContextProviderKey,
						},
						"subject_type_value": {
							Type:          schema.TypeString,
							Optional:      true,
							ConflictsWith: []string{"context_provider.0.subject_type_source_key"},
							ValidateFunc:  validation.StringLenBetween(0, 128),
						},
						"subject_type_source_key": {
							Type:          schema.TypeString,
							Optional:      true,
							ConflictsWith: []string{"context_provider.0.subject_type_value"},
							ValidateFunc:  validateOIDCContextProviderKey,
						},
						"key_definition": {
							Type:     schema.TypeSet,
							Optional: true,
							MaxItems: 10,
							Elem:     keyDefinition,
							Set: func(v any) int {
								m := v.(map[string]any)
								// IAM returns the source key as the target when the request omits it.
								if m["target_key"] == nil || m["target_key"] == "" {
									m = maps.Clone(m)
									m["target_key"] = m["source_key"]
								}
								return hashKeyDefinition(m)
							},
						},
					}},
				},
				"client_id_list": {
					Type:     schema.TypeSet,
					Required: true,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: validation.StringLenBetween(1, 255),
					},
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"thumbprint_list": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: validation.StringLenBetween(40, 40),
					},
				},
				names.AttrURL: {
					Type:             schema.TypeString,
					Required:         true,
					ForceNew:         true,
					ValidateFunc:     validOpenIDURL,
					DiffSuppressFunc: suppressOpenIDURL,
				},
			}
		},
	}
}

func resourceOpenIDConnectProviderCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)

	input := &iam.CreateOpenIDConnectProviderInput{
		ClientIDList: flex.ExpandStringValueSet(d.Get("client_id_list").(*schema.Set)),
		Tags:         getTagsIn(ctx),
		Url:          aws.String(d.Get(names.AttrURL).(string)),
	}

	if v, ok := d.GetOk("thumbprint_list"); ok {
		input.ThumbprintList = flex.ExpandStringValueList(v.([]any))
	}

	if v, ok := d.GetOk("context_provider"); ok {
		input.ContextProvider = expandOIDCContextProvider(v.([]any))
	}

	output, err := conn.CreateOpenIDConnectProvider(ctx, input)

	// Some partitions (e.g. ISO) may not support tag-on-create.
	partition := meta.(*conns.AWSClient).Partition(ctx)
	if input.Tags != nil && errs.IsUnsupportedOperationInPartitionError(partition, err) {
		input.Tags = nil

		output, err = conn.CreateOpenIDConnectProvider(ctx, input)
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating IAM OIDC Provider: %s", err)
	}

	d.SetId(aws.ToString(output.OpenIDConnectProviderArn))

	// For partitions not supporting tag-on-create, attempt tag after create.
	if tags := getTagsIn(ctx); input.Tags == nil && len(tags) > 0 {
		err := openIDConnectProviderCreateTags(ctx, conn, d.Id(), tags)

		// If default tags only, continue. Otherwise, error.
		if v, ok := d.GetOk(names.AttrTags); (!ok || len(v.(map[string]any)) == 0) && errs.IsUnsupportedOperationInPartitionError(partition, err) {
			return append(diags, resourceOpenIDConnectProviderRead(ctx, d, meta)...)
		}

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "setting IAM OIDC Provider (%s) tags: %s", d.Id(), err)
		}
	}

	return append(diags, resourceOpenIDConnectProviderRead(ctx, d, meta)...)
}

func resourceOpenIDConnectProviderRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)

	output, err := findOpenIDConnectProviderByARN(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] IAM OIDC Provider (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading IAM OIDC Provider (%s): %s", d.Id(), err)
	}

	if err := resourceOpenIDConnectProviderFlatten(ctx, output, d); err != nil {
		return sdkdiag.AppendErrorf(diags, "flattening IAM OIDC Provider (%s): %s", d.Id(), err)
	}

	return diags
}

func resourceOpenIDConnectProviderFlatten(ctx context.Context, provider *iam.GetOpenIDConnectProviderOutput, d *schema.ResourceData) error {
	d.Set(names.AttrARN, d.Id())
	if err := d.Set("context_provider", flattenOIDCContextProvider(provider.ContextProvider)); err != nil {
		return fmt.Errorf("setting context_provider: %w", err)
	}
	d.Set("client_id_list", provider.ClientIDList)
	d.Set("thumbprint_list", provider.ThumbprintList)
	d.Set(names.AttrURL, provider.Url)

	setTagsOut(ctx, provider.Tags)
	return nil
}

func resourceOpenIDConnectProviderUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)

	if d.HasChange("context_provider") {
		input := &iam.UpdateOpenIDConnectProviderInput{OpenIDConnectProviderArn: aws.String(d.Id())}
		if v, ok := d.GetOk("context_provider"); ok {
			input.ContextProvider = expandOIDCContextProvider(v.([]any))
		} else {
			input.RemoveContextProvider = true
		}
		if _, err := conn.UpdateOpenIDConnectProvider(ctx, input); err != nil {
			return sdkdiag.AppendErrorf(diags, "updating IAM OIDC Provider (%s) context provider: %s", d.Id(), err)
		}
	}

	if d.HasChange("thumbprint_list") {
		if v := d.Get("thumbprint_list").([]any); len(v) > 0 {
			// Issues with an update to clear the thumbprint_list:
			// - A cleared thumbprint_list will have a length of 0, and not enter this block.
			// - Setting it to empty triggers an API error (the API requires either no thumbprints at
			//   **creation** or at least one thumbprint on update).
			// - Removing the thumbprint_list attribute entirely doesn’t work because it won’t register as
			//   a change (no diff is detected).
			// See https://github.com/hashicorp/terraform-provider-aws/issues/40509
			input := &iam.UpdateOpenIDConnectProviderThumbprintInput{
				OpenIDConnectProviderArn: aws.String(d.Id()),
				ThumbprintList:           flex.ExpandStringValueList(v),
			}

			if _, err := conn.UpdateOpenIDConnectProviderThumbprint(ctx, input); err != nil {
				return sdkdiag.AppendErrorf(diags, "updating IAM OIDC Provider (%s) thumbprint: %s", d.Id(), err)
			}
		}
	}

	if d.HasChange("client_id_list") {
		o, n := d.GetChange("client_id_list")
		os, ns := o.(*schema.Set), n.(*schema.Set)

		for _, v := range ns.Difference(os).List() {
			v := v.(string)
			input := &iam.AddClientIDToOpenIDConnectProviderInput{
				ClientID:                 aws.String(v),
				OpenIDConnectProviderArn: aws.String(d.Id()),
			}

			_, err := conn.AddClientIDToOpenIDConnectProvider(ctx, input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "adding IAM OIDC Provider (%s) client ID (%s): %s", d.Id(), v, err)
			}
		}

		for _, v := range os.Difference(ns).List() {
			v := v.(string)
			input := &iam.RemoveClientIDFromOpenIDConnectProviderInput{
				ClientID:                 aws.String(v),
				OpenIDConnectProviderArn: aws.String(d.Id()),
			}

			_, err := conn.RemoveClientIDFromOpenIDConnectProvider(ctx, input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "removing IAM OIDC Provider (%s) client ID (%s): %s", d.Id(), v, err)
			}
		}
	}

	return append(diags, resourceOpenIDConnectProviderRead(ctx, d, meta)...)
}

func resourceOpenIDConnectProviderDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)

	log.Printf("[INFO] Deleting IAM OIDC Provider: %s", d.Id())
	_, err := conn.DeleteOpenIDConnectProvider(ctx, &iam.DeleteOpenIDConnectProviderInput{
		OpenIDConnectProviderArn: aws.String(d.Id()),
	})

	if errs.IsA[*awstypes.NoSuchEntityException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting IAM OIDC Provider (%s): %s", d.Id(), err)
	}

	return diags
}

func findOpenIDConnectProviderByARN(ctx context.Context, conn *iam.Client, arn string) (*iam.GetOpenIDConnectProviderOutput, error) {
	input := iam.GetOpenIDConnectProviderInput{
		OpenIDConnectProviderArn: aws.String(arn),
	}

	return findOpenIDConnectProvider(ctx, conn, &input)
}

func findOpenIDConnectProvider(ctx context.Context, conn *iam.Client, input *iam.GetOpenIDConnectProviderInput) (*iam.GetOpenIDConnectProviderOutput, error) {
	output, err := conn.GetOpenIDConnectProvider(ctx, input)

	if errs.IsA[*awstypes.NoSuchEntityException](err) {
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

func openIDConnectProviderTags(ctx context.Context, conn *iam.Client, identifier string, optFns ...func(*iam.Options)) ([]awstypes.Tag, error) {
	input := iam.ListOpenIDConnectProviderTagsInput{
		OpenIDConnectProviderArn: aws.String(identifier),
	}
	var output []awstypes.Tag

	pages := iam.NewListOpenIDConnectProviderTagsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx, optFns...)

		if err != nil {
			return nil, err
		}

		output = append(output, page.Tags...)
	}

	return output, nil
}

var validateOIDCContextProviderKey = validation.All(
	validation.StringLenBetween(1, 128),
	lazyvalidation.StringMatch(`^[a-zA-Z0-9_.:/=+@#-]+( [a-zA-Z0-9_.:/=+@#-]+)*$`, "must contain only ASCII letters, digits, and _ . : / = + - @ #, with only single interior spaces"),
)

func expandOIDCContextProvider(raw []any) *awstypes.ContextProvider {
	if len(raw) == 0 || raw[0] == nil {
		return nil
	}
	m := raw[0].(map[string]any)
	result := &awstypes.ContextProvider{SubjectSourceKey: aws.String(m["subject_source_key"].(string))}
	if v := m["subject_type_value"].(string); v != "" {
		result.SubjectTypeValue = aws.String(v)
	}
	if v := m["subject_type_source_key"].(string); v != "" {
		result.SubjectTypeSourceKey = aws.String(v)
	}
	for _, item := range m["key_definition"].(*schema.Set).List() {
		k := item.(map[string]any)
		definition := awstypes.ContextProviderKeyDefinition{
			SourceKey: aws.String(k["source_key"].(string)),
		}
		if v := k["target_key"].(string); v != "" {
			definition.TargetKey = aws.String(v)
		}
		result.KeyDefinitionList = append(result.KeyDefinitionList, definition)
	}
	return result
}

func flattenOIDCContextProvider(v *awstypes.ContextProvider) []any {
	if v == nil {
		return nil
	}
	keys := make([]any, 0, len(v.KeyDefinitionList))
	for _, k := range v.KeyDefinitionList {
		keys = append(keys, map[string]any{"source_key": aws.ToString(k.SourceKey), "target_key": aws.ToString(k.TargetKey)})
	}
	return []any{map[string]any{
		"subject_source_key":      aws.ToString(v.SubjectSourceKey),
		"subject_type_value":      aws.ToString(v.SubjectTypeValue),
		"subject_type_source_key": aws.ToString(v.SubjectTypeSourceKey),
		"key_definition":          keys,
	}}
}
