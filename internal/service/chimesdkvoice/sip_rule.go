// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package chimesdkvoice

import (
	"context"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	awstypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_chimesdkvoice_sip_rule", name="SIP Rule")
func resourceSIPRule() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceSipRuleCreate,
		ReadWithoutTimeout:   resourceSipRuleRead,
		UpdateWithoutTimeout: resourceSipRuleUpdate,
		DeleteWithoutTimeout: resourceSipRuleDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"disabled": {
					Type:     schema.TypeBool,
					Optional: true,
				},
				names.AttrName: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringLenBetween(1, 256),
				},
				"target_applications": {
					Type:     schema.TypeSet,
					Required: true,
					MinItems: 1,
					MaxItems: 25,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"aws_region": {
								Type:     schema.TypeString,
								Required: true,
								ForceNew: true,
							},
							names.AttrPriority: {
								Type:         schema.TypeInt,
								Required:     true,
								ValidateFunc: validation.IntAtLeast(1),
							},
							"sip_media_application_id": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 256),
							},
						},
					},
				},
				"trigger_type": {
					Type:             schema.TypeString,
					Required:         true,
					ValidateDiagFunc: enum.Validate[awstypes.SipRuleTriggerType](),
				},
				"trigger_value": {
					Type:     schema.TypeString,
					Required: true,
				},
			}
		},
	}
}

func resourceSipRuleCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	name := d.Get(names.AttrName).(string)
	input := chimesdkvoice.CreateSipRuleInput{
		Name:               aws.String(name),
		TargetApplications: expandSipRuleTargetApplications(d.Get("target_applications").(*schema.Set).List()),
		TriggerType:        awstypes.SipRuleTriggerType(d.Get("trigger_type").(string)),
		TriggerValue:       aws.String(d.Get("trigger_value").(string)),
	}

	if v, ok := d.GetOk("disabled"); ok {
		input.Disabled = aws.Bool(v.(bool))
	}

	output, err := conn.CreateSipRule(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice SIP Rule (%s): %s", name, err)
	}

	d.SetId(aws.ToString(output.SipRule.SipRuleId))

	return append(diags, resourceSipRuleRead(ctx, d, meta)...)
}

func resourceSipRuleRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	const (
		timeout = 5 * time.Second
	)
	rule, err := tfresource.RetryWhenNewResourceNotFound(ctx, timeout, func(ctx context.Context) (*awstypes.SipRule, error) {
		return findSIPRuleByID(ctx, conn, d.Id())
	}, d.IsNewResource())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice SIP Rule (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice SIP Rule (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrName, rule.Name)
	d.Set("disabled", rule.Disabled)
	if err := d.Set("target_applications", flattenSipRuleTargetApplications(rule.TargetApplications)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting target_applications: %s", err)
	}
	d.Set("trigger_type", rule.TriggerType)
	d.Set("trigger_value", rule.TriggerValue)

	return diags
}

func resourceSipRuleUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	input := chimesdkvoice.UpdateSipRuleInput{
		Name:      aws.String(d.Get(names.AttrName).(string)),
		SipRuleId: aws.String(d.Id()),
	}

	if d.HasChanges("disabled") {
		input.Disabled = aws.Bool(d.Get("disabled").(bool))
	}

	if d.HasChanges("target_applications") {
		input.TargetApplications = expandSipRuleTargetApplications(d.Get("target_applications").(*schema.Set).List())
	}

	_, err := conn.UpdateSipRule(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice SIP Rule (%s): %s", d.Id(), err)
	}

	return append(diags, resourceSipRuleRead(ctx, d, meta)...)
}

func resourceSipRuleDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting ChimeSDKVoice SIP Rule: %s", d.Id())
	input := chimesdkvoice.DeleteSipRuleInput{
		SipRuleId: aws.String(d.Id()),
	}
	_, err := conn.DeleteSipRule(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice SIP Rule (%s)", d.Id())
	}

	return diags
}

func expandSipRuleTargetApplications(data []any) []awstypes.SipRuleTargetApplication {
	var targetApplications []awstypes.SipRuleTargetApplication

	for _, rItem := range data {
		item := rItem.(map[string]any)
		application := awstypes.SipRuleTargetApplication{
			SipMediaApplicationId: aws.String(item["sip_media_application_id"].(string)),
			Priority:              aws.Int32(int32(item[names.AttrPriority].(int))),
			AwsRegion:             aws.String(item["aws_region"].(string)),
		}

		targetApplications = append(targetApplications, application)
	}

	return targetApplications
}

func flattenSipRuleTargetApplications(apiObject []awstypes.SipRuleTargetApplication) []any {
	var rawSipRuleTargetApplications []any

	for _, e := range apiObject {
		rawTargetApplication := map[string]any{
			"sip_media_application_id": aws.ToString(e.SipMediaApplicationId),
			names.AttrPriority:         e.Priority,
			"aws_region":               aws.ToString(e.AwsRegion),
		}

		rawSipRuleTargetApplications = append(rawSipRuleTargetApplications, rawTargetApplication)
	}
	return rawSipRuleTargetApplications
}

func findSIPRuleByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.SipRule, error) {
	input := chimesdkvoice.GetSipRuleInput{
		SipRuleId: aws.String(id),
	}

	return findSIPRule(ctx, conn, &input)
}

func findSIPRule(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetSipRuleInput) (*awstypes.SipRule, error) {
	output, err := conn.GetSipRule(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.SipRule == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.SipRule, nil
}
