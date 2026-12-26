// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package redshift

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/redshift"
	awstypes "github.com/aws/aws-sdk-go-v2/service/redshift/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const paramNameWLMJSONConfiguration = "wlm_json_configuration"

// @SDKResource("aws_redshift_parameter_group", name="Parameter Group")
// @Tags(identifierAttribute="arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/redshift/types;awstypes;awstypes.ClusterParameterGroup")
func resourceParameterGroup() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceParameterGroupCreate,
		ReadWithoutTimeout:   resourceParameterGroupRead,
		UpdateWithoutTimeout: resourceParameterGroupUpdate,
		DeleteWithoutTimeout: resourceParameterGroupDelete,
		CustomizeDiff:        resourceParameterGroupCustomizeDiff,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrDescription: {
					Type:     schema.TypeString,
					Optional: true,
					ForceNew: true,
					Default:  "Managed by Terraform",
				},
				names.AttrFamily: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				names.AttrName: {
					Type:     schema.TypeString,
					ForceNew: true,
					Required: true,
					ValidateFunc: validation.All(
						validation.StringLenBetween(1, 255),
						lazyvalidation.StringMatch(`^[0-9a-z-]+$`, "must contain only lowercase alphanumeric characters and hyphens"),
						lazyvalidation.StringMatch(`(?i)^[a-z]`, "first character must be a letter"),
						lazyvalidation.StringDoesNotMatch(`--`, "cannot contain two consecutive hyphens"),
						lazyvalidation.StringDoesNotMatch(`-$`, "cannot end with a hyphen"),
					),
				},
				names.AttrParameter: {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrName: {
								Type:     schema.TypeString,
								Required: true,
							},
							names.AttrValue: {
								Type:     schema.TypeString,
								Required: true,
								StateFunc: func(v any) string {
									value := v.(string)
									if !jsontext.Value(value).IsValid() {
										return value
									}
									normalized, _ := normalizeWLMJSON(value)
									return normalized
								},
							},
						},
					},
					Set: resourceParameterHash,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},
	}
}

func resourceParameterGroupCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	config := d.GetRawConfig()
	if !config.IsKnown() || config.IsNull() {
		return nil
	}
	parameters := config.GetAttr(names.AttrParameter)
	if !parameters.IsKnown() || parameters.IsNull() {
		return nil
	}

	for it := parameters.ElementIterator(); it.Next(); {
		_, parameter := it.Element()
		if !parameter.IsKnown() || parameter.IsNull() {
			continue
		}
		name, value := parameter.GetAttr(names.AttrName), parameter.GetAttr(names.AttrValue)
		if name.IsKnown() && !name.IsNull() && name.AsString() == paramNameWLMJSONConfiguration {
			if value.IsKnown() && !value.IsNull() && !jsontext.Value(value.AsString()).IsValid() {
				return fmt.Errorf("parameter %q value must be a valid JSON document", paramNameWLMJSONConfiguration)
			}
		}
	}
	return nil
}

func resourceParameterGroupCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).RedshiftClient(ctx)

	name := d.Get(names.AttrName).(string)

	parameters, err := expandParameters(d.Get(names.AttrParameter).(*schema.Set).List())
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "setting Redshift Parameter Group (%s) parameters: %s", name, err)
	}

	input := redshift.CreateClusterParameterGroupInput{
		Description:          aws.String(d.Get(names.AttrDescription).(string)),
		ParameterGroupFamily: aws.String(d.Get(names.AttrFamily).(string)),
		ParameterGroupName:   aws.String(name),
		Tags:                 getTagsIn(ctx),
	}

	_, err = conn.CreateClusterParameterGroup(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Redshift Parameter Group (%s): %s", name, err)
	}

	d.SetId(name)

	if len(parameters) > 0 {
		input := redshift.ModifyClusterParameterGroupInput{
			ParameterGroupName: aws.String(d.Id()),
			Parameters:         parameters,
		}

		_, err = conn.ModifyClusterParameterGroup(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "setting Redshift Parameter Group (%s) parameters: %s", d.Id(), err)
		}
	}

	return append(diags, resourceParameterGroupRead(ctx, d, meta)...)
}

func resourceParameterGroupRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	c := meta.(*conns.AWSClient)
	conn := c.RedshiftClient(ctx)

	parameterGroup, err := findParameterGroupByName(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Redshift Parameter Group (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Redshift Parameter Group (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, parameterGroupARN(ctx, c, d.Id()))
	d.Set(names.AttrDescription, parameterGroup.Description)
	d.Set(names.AttrFamily, parameterGroup.ParameterGroupFamily)
	d.Set(names.AttrName, parameterGroup.ParameterGroupName)

	setTagsOut(ctx, parameterGroup.Tags)

	input := redshift.DescribeClusterParametersInput{
		ParameterGroupName: aws.String(d.Id()),
		Source:             aws.String("user"),
	}
	parameters, err := findClusterParameters(ctx, conn, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Redshift Parameter Group (%s) parameters: %s", d.Id(), err)
	}

	flattened, err := flattenParameters(parameters)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Redshift Parameter Group (%s) parameters: %s", d.Id(), err)
	}
	if err := d.Set(names.AttrParameter, flattened); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting Redshift Parameter Group (%s) parameters in state: %s", d.Id(), err)
	}

	return diags
}

func resourceParameterGroupUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).RedshiftClient(ctx)

	if d.HasChange(names.AttrParameter) {
		o, n := d.GetChange(names.AttrParameter)
		os, ns := o.(*schema.Set), n.(*schema.Set)

		parameters, err := expandParameters(ns.Difference(os).List())
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "setting Redshift Parameter Group (%s) parameters: %s", d.Id(), err)
		}
		if len(parameters) > 0 {
			input := redshift.ModifyClusterParameterGroupInput{
				ParameterGroupName: aws.String(d.Id()),
				Parameters:         parameters,
			}

			_, err := conn.ModifyClusterParameterGroup(ctx, &input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "setting Redshift Parameter Group (%s) parameters: %s", d.Id(), err)
			}
		}
	}

	return append(diags, resourceParameterGroupRead(ctx, d, meta)...)
}

func resourceParameterGroupDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).RedshiftClient(ctx)

	log.Printf("[DEBUG] Deleting Redshift Parameter Group: %s", d.Id())
	input := redshift.DeleteClusterParameterGroupInput{
		ParameterGroupName: aws.String(d.Id()),
	}
	_, err := conn.DeleteClusterParameterGroup(ctx, &input)

	if errs.IsA[*awstypes.ClusterParameterGroupNotFoundFault](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Redshift Parameter Group (%s): %s", d.Id(), err)
	}

	return diags
}

func resourceParameterHash(v any) int {
	var buf bytes.Buffer
	m := v.(map[string]any)
	fmt.Fprintf(&buf, "%s-", m[names.AttrName].(string))
	value := m[names.AttrValue].(string)
	if m[names.AttrName].(string) == paramNameWLMJSONConfiguration {
		if normalized, err := normalizeWLMJSON(value); err == nil {
			value = normalized
		}
	}
	// Store the value as a lower case string, to match how we store them in FlattenParameters
	fmt.Fprintf(&buf, "%s-", strings.ToLower(value))

	return create.StringHashcode(buf.String())
}

func expandParameters(tfList []any) ([]awstypes.Parameter, error) {
	var apiObjects []awstypes.Parameter

	// Loop over our configured parameters and create
	// an array of aws-sdk-go compatible objects
	for _, tfMapRaw := range tfList {
		tfMap := tfMapRaw.(map[string]any)

		if tfMap[names.AttrName].(string) == "" {
			continue
		}

		value := tfMap[names.AttrValue].(string)
		if tfMap[names.AttrName].(string) == paramNameWLMJSONConfiguration {
			var err error
			value, err = normalizeWLMJSON(value)
			if err != nil {
				return nil, err
			}
		}
		apiObject := awstypes.Parameter{
			ParameterName:  aws.String(tfMap[names.AttrName].(string)),
			ParameterValue: aws.String(value),
		}

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects, nil
}

func flattenParameters(apiObjects []awstypes.Parameter) ([]any, error) {
	tfList := make([]any, 0, len(apiObjects))

	for _, apiObject := range apiObjects {
		value := aws.ToString(apiObject.ParameterValue)
		if aws.ToString(apiObject.ParameterName) == paramNameWLMJSONConfiguration {
			var err error
			value, err = normalizeWLMJSON(value)
			if err != nil {
				return nil, err
			}
		}
		tfList = append(tfList, map[string]any{
			names.AttrName:  aws.ToString(apiObject.ParameterName),
			names.AttrValue: value,
		})
	}

	return tfList, nil
}

func normalizeWLMJSON(value string) (string, error) {
	result := jsontext.Value(value)
	if err := result.Canonicalize(); err != nil {
		return value, fmt.Errorf("parameter %q value must be a valid JSON document: %w", paramNameWLMJSONConfiguration, err)
	}
	return string(result), nil
}

func parameterGroupARN(ctx context.Context, c *conns.AWSClient, id string) string {
	return c.RegionalARN(ctx, names.Redshift, "parametergroup:"+id)
}
