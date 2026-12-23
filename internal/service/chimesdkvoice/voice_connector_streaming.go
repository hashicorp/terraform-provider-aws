// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package chimesdkvoice

import (
	"context"
	"log"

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
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
)

// @SDKResource("aws_chime_voice_connector_streaming", name="Voice Connector Streaming")
func resourceVoiceConnectorStreaming() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVoiceConnectorStreamingCreate,
		ReadWithoutTimeout:   resourceVoiceConnectorStreamingRead,
		UpdateWithoutTimeout: resourceVoiceConnectorStreamingUpdate,
		DeleteWithoutTimeout: resourceVoiceConnectorStreamingDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"data_retention": {
					Type:         schema.TypeInt,
					Required:     true,
					ValidateFunc: validation.IntAtLeast(0),
				},
				"disabled": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
				},
				"media_insights_configuration": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"configuration_arn": {
								Type:         schema.TypeString,
								Optional:     true,
								ValidateFunc: verify.ValidARN,
							},
							"disabled": {
								Type:     schema.TypeBool,
								Optional: true,
								Default:  false,
							},
						},
					},
				},
				"streaming_notification_targets": {
					Type:     schema.TypeSet,
					MinItems: 1,
					MaxItems: 3,
					Optional: true,
					Elem: &schema.Schema{
						Type:             schema.TypeString,
						ValidateDiagFunc: enum.Validate[awstypes.NotificationTarget](),
					},
				},
				"voice_connector_id": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
			}
		},
	}
}

func resourceVoiceConnectorStreamingCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	vcId := d.Get("voice_connector_id").(string)
	input := chimesdkvoice.PutVoiceConnectorStreamingConfigurationInput{
		VoiceConnectorId: aws.String(vcId),
	}

	config := awstypes.StreamingConfiguration{
		DataRetentionInHours: aws.Int32(int32(d.Get("data_retention").(int))),
		Disabled:             aws.Bool(d.Get("disabled").(bool)),
	}

	if v, ok := d.GetOk("streaming_notification_targets"); ok && v.(*schema.Set).Len() > 0 {
		config.StreamingNotificationTargets = expandStreamingNotificationTargets(v.(*schema.Set).List())
	}

	if v, ok := d.GetOk("media_insights_configuration"); ok && len(v.([]any)) > 0 {
		config.MediaInsightsConfiguration = expandMediaInsightsConfiguration(v.([]any))
	}

	input.StreamingConfiguration = &config

	_, err := conn.PutVoiceConnectorStreamingConfiguration(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice Voice Connector Streaming Configuration (%s): %s", vcId, err)
	}

	d.SetId(vcId)

	return append(diags, resourceVoiceConnectorStreamingRead(ctx, d, meta)...)
}

func resourceVoiceConnectorStreamingRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	resp, err := findVoiceConnectorResourceWithRetry(ctx, d, conn, findVoiceConnectorStreamingConfigurationByID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice Voice Connector Streaming Configuration (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice Voice Connector Streaming Configuration (%s): %s", d.Id(), err)
	}

	d.Set("data_retention", resp.DataRetentionInHours)
	d.Set("disabled", resp.Disabled)
	if err := d.Set("media_insights_configuration", flattenMediaInsightsConfiguration(resp.MediaInsightsConfiguration)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting media_insights_configuration: %s", err)
	}
	if err := d.Set("streaming_notification_targets", flattenStreamingNotificationTargets(resp.StreamingNotificationTargets)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting streaming_notification_targets: %s", err)
	}
	d.Set("voice_connector_id", d.Id())

	return diags
}

func resourceVoiceConnectorStreamingUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if d.HasChanges("data_retention", "disabled", "streaming_notification_targets", "media_insights_configuration") {
		input := chimesdkvoice.PutVoiceConnectorStreamingConfigurationInput{
			VoiceConnectorId: aws.String(d.Id()),
		}

		config := awstypes.StreamingConfiguration{
			DataRetentionInHours: aws.Int32(int32(d.Get("data_retention").(int))),
			Disabled:             aws.Bool(d.Get("disabled").(bool)),
		}

		if v, ok := d.GetOk("streaming_notification_targets"); ok && v.(*schema.Set).Len() > 0 {
			config.StreamingNotificationTargets = expandStreamingNotificationTargets(v.(*schema.Set).List())
		}

		if v, ok := d.GetOk("media_insights_configuration"); ok && len(v.([]any)) > 0 {
			config.MediaInsightsConfiguration = expandMediaInsightsConfiguration(v.([]any))
		}

		input.StreamingConfiguration = &config

		_, err := conn.PutVoiceConnectorStreamingConfiguration(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Voice Connector Streaming Configuration (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceVoiceConnectorStreamingRead(ctx, d, meta)...)
}

func resourceVoiceConnectorStreamingDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting ChimeSDKVoice Voice Connector Streaming Configuration: %s", d.Id())
	input := chimesdkvoice.DeleteVoiceConnectorStreamingConfigurationInput{
		VoiceConnectorId: aws.String(d.Id()),
	}
	_, err := conn.DeleteVoiceConnectorStreamingConfiguration(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice Voice Connector Streaming Configuration (%s): %s", d.Id(), err)
	}

	_, err = tfresource.RetryUntilNotFound(ctx, voiceConnectorResourcePropagationTimeout, func(ctx context.Context) (any, error) {
		return findVoiceConnectorStreamingConfigurationByID(ctx, conn, d.Id())
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ChimeSDKVoice Voice Connector Streaming Configuration (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func findVoiceConnectorStreamingConfigurationByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.StreamingConfiguration, error) {
	input := chimesdkvoice.GetVoiceConnectorStreamingConfigurationInput{
		VoiceConnectorId: aws.String(id),
	}

	return findVoiceConnectorStreamingConfiguration(ctx, conn, &input)
}

func findVoiceConnectorStreamingConfiguration(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetVoiceConnectorStreamingConfigurationInput) (*awstypes.StreamingConfiguration, error) {
	output, err := conn.GetVoiceConnectorStreamingConfiguration(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.StreamingConfiguration == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.StreamingConfiguration, nil
}

func expandStreamingNotificationTargets(data []any) []awstypes.StreamingNotificationTarget {
	var streamingTargets []awstypes.StreamingNotificationTarget

	for _, item := range data {
		streamingTargets = append(streamingTargets, awstypes.StreamingNotificationTarget{
			NotificationTarget: awstypes.NotificationTarget(item.(string)),
		})
	}

	return streamingTargets
}

func expandMediaInsightsConfiguration(tfList []any) *awstypes.MediaInsightsConfiguration {
	if len(tfList) == 0 {
		return nil
	}
	tfMap := tfList[0].(map[string]any)

	mediaInsightsConfiguration := &awstypes.MediaInsightsConfiguration{}
	if v, ok := tfMap["disabled"]; ok {
		mediaInsightsConfiguration.Disabled = aws.Bool(v.(bool))
	}
	if v, ok := tfMap["configuration_arn"]; ok {
		mediaInsightsConfiguration.ConfigurationArn = aws.String(v.(string))
	}
	return mediaInsightsConfiguration
}

func flattenStreamingNotificationTargets(targets []awstypes.StreamingNotificationTarget) []*string {
	var rawTargets []*string

	for _, t := range targets {
		rawTargets = append(rawTargets, aws.String(string(t.NotificationTarget)))
	}

	return rawTargets
}

func flattenMediaInsightsConfiguration(mediaInsightsConfiguration *awstypes.MediaInsightsConfiguration) []any {
	if mediaInsightsConfiguration == nil {
		return nil
	}

	tfMap := map[string]any{
		"disabled":          mediaInsightsConfiguration.Disabled,
		"configuration_arn": mediaInsightsConfiguration.ConfigurationArn,
	}

	return []any{tfMap}
}
