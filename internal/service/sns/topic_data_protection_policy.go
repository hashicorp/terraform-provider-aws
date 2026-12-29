// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package sns

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_sns_topic_data_protection_policy", name="Topic Data Protection Policy")
// @ArnIdentity
// @Testing(preIdentityVersion="v6.8.0")
func resourceTopicDataProtectionPolicy() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceTopicDataProtectionPolicyUpsert,
		ReadWithoutTimeout:   resourceTopicDataProtectionPolicyRead,
		UpdateWithoutTimeout: resourceTopicDataProtectionPolicyUpsert,
		DeleteWithoutTimeout: resourceTopicDataProtectionPolicyDelete,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:         schema.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: verify.ValidARN,
				},
				names.AttrPolicy: sdkv2.IAMPolicyDocumentSchemaRequired(),
			}
		},
	}
}

func resourceTopicDataProtectionPolicyUpsert(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SNSClient(ctx)

	topicARN := d.Get(names.AttrARN).(string)
	policy, err := structure.NormalizeJsonString(d.Get(names.AttrPolicy).(string))
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "policy (%s) is invalid JSON: %s", d.Get(names.AttrPolicy).(string), err)
	}

	input := &sns.PutDataProtectionPolicyInput{
		DataProtectionPolicy: aws.String(policy),
		ResourceArn:          aws.String(topicARN),
	}

	_, err = conn.PutDataProtectionPolicy(ctx, input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating SNS Data Protection Policy (%s): %s", topicARN, err)
	}

	if d.IsNewResource() {
		d.SetId(topicARN)
	}

	return append(diags, resourceTopicDataProtectionPolicyRead(ctx, d, meta)...)
}

func resourceTopicDataProtectionPolicyRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SNSClient(ctx)

	output, err := findDataProtectionPolicyByARN(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] SNS Data Protection Policy (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading SNS Data Protection Policy (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, d.Id())
	d.Set(names.AttrPolicy, output)

	return diags
}

func resourceTopicDataProtectionPolicyDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SNSClient(ctx)

	_, err := conn.PutDataProtectionPolicy(ctx, &sns.PutDataProtectionPolicyInput{
		DataProtectionPolicy: aws.String(""),
		ResourceArn:          aws.String(d.Get(names.AttrARN).(string)),
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting SNS Data Protection Policy (%s): %s", d.Id(), err)
	}

	return diags
}

func findDataProtectionPolicyByARN(ctx context.Context, conn *sns.Client, arn string) (*string, error) {
	input := sns.GetDataProtectionPolicyInput{
		ResourceArn: aws.String(arn),
	}

	return findDataProtectionPolicy(ctx, conn, &input)
}

func findDataProtectionPolicy(ctx context.Context, conn *sns.Client, input *sns.GetDataProtectionPolicyInput) (*string, error) {
	output, err := conn.GetDataProtectionPolicy(ctx, input)

	if errs.IsA[*types.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || aws.ToString(output.DataProtectionPolicy) == "" {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.DataProtectionPolicy, nil
}
