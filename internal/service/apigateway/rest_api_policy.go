// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package apigateway

import (
	"context"
	"log"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/apigateway"
	"github.com/aws/aws-sdk-go-v2/service/apigateway/types"
	awspolicy "github.com/hashicorp/awspolicyequivalence"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_api_gateway_rest_api_policy", name="REST API Policy")
func resourceRestAPIPolicy() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceRestAPIPolicyPut,
		ReadWithoutTimeout:   resourceRestAPIPolicyRead,
		UpdateWithoutTimeout: resourceRestAPIPolicyPut,
		DeleteWithoutTimeout: resourceRestAPIPolicyDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrPolicy: {
					Type:                  schema.TypeString,
					Required:              true,
					ValidateFunc:          validation.StringIsJSON,
					DiffSuppressFunc:      verify.SuppressEquivalentPolicyDiffs,
					DiffSuppressOnRefresh: true,
					StateFunc: func(v any) string {
						json, _ := structure.NormalizeJsonString(v)
						return json
					},
				},
				attrRestAPIID: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
			}
		},
	}
}

func resourceRestAPIPolicyPut(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).APIGatewayClient(ctx)

	apiID := d.Get(attrRestAPIID).(string)

	policy, err := structure.NormalizeJsonString(d.Get(names.AttrPolicy).(string))
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	operations := []types.PatchOperation{
		{
			Op:    types.OpReplace,
			Path:  aws.String("/policy"),
			Value: aws.String(policy),
		},
	}
	input := apigateway.UpdateRestApiInput{
		PatchOperations: operations,
		RestApiId:       aws.String(apiID),
	}
	output, err := conn.UpdateRestApi(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating API Gateway REST API Policy (%s): %s", apiID, err)
	}

	if d.IsNewResource() {
		d.SetId(aws.ToString(output.Id))
	}

	return append(diags, resourceRestAPIPolicyRead(ctx, d, meta)...)
}

func resourceRestAPIPolicyRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).APIGatewayClient(ctx)

	api, err := findRestAPIByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] API Gateway REST API (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading API Gateway REST API (%s): %s", d.Id(), err)
	}

	policy, err := flattenAPIPolicy(api.Policy)
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	policyToSet, err := restAPIPolicyToSet(d.Get(names.AttrPolicy).(string), policy, apiInvokeARN(ctx, meta.(*conns.AWSClient), d.Id()))
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	d.Set(names.AttrPolicy, policyToSet)
	d.Set(attrRestAPIID, api.Id)

	return diags
}

// restAPIPolicyToSet returns the configured policy if it is equivalent to the policy
// returned by API Gateway, otherwise the returned policy. Either policy is normalized.
// API Gateway expands "execute-api:/" resources to full ARNs, which is not recognized
// as an equivalence by awspolicy, so the configured policy is expanded before comparing.
func restAPIPolicyToSet(configured, remote, invokeARN string) (string, error) {
	expanded := strings.ReplaceAll(configured, `"execute-api:/`, `"`+invokeARN+`/`)

	if equivalent, err := awspolicy.PoliciesAreEquivalent(expanded, remote); err == nil && equivalent {
		return structure.NormalizeJsonString(configured)
	}

	return structure.NormalizeJsonString(remote)
}

func resourceRestAPIPolicyDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).APIGatewayClient(ctx)

	log.Printf("[DEBUG] Deleting API Gateway REST API Policy: %s", d.Id())
	operations := []types.PatchOperation{
		{
			Op:    types.OpReplace,
			Path:  aws.String("/policy"),
			Value: aws.String(""),
		},
	}
	input := apigateway.UpdateRestApiInput{
		PatchOperations: operations,
		RestApiId:       aws.String(d.Id()),
	}
	_, err := conn.UpdateRestApi(ctx, &input)

	if errs.IsA[*types.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting API Gateway REST API Policy (%s): %s", d.Id(), err)
	}

	return diags
}
