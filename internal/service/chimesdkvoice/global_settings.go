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
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
)

// @SDKResource("aws_chimesdkvoice_global_settings", name="Global Settings")
// @Region(global=true)
func resourceGlobalSettings() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceGlobalSettingsUpdate,
		ReadWithoutTimeout:   resourceGlobalSettingsRead,
		UpdateWithoutTimeout: resourceGlobalSettingsUpdate,
		DeleteWithoutTimeout: resourceGlobalSettingsDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"voice_connector": {
					Type:     schema.TypeList,
					MaxItems: 1,
					Required: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"cdr_bucket": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringIsNotEmpty,
							},
						},
					},
				},
			}
		},
	}
}

func resourceGlobalSettingsRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	const (
		timeout = 20 * time.Second
	)
	out, err := tfresource.RetryWhenNewResourceNotFound(ctx, timeout, func(ctx context.Context) (*chimesdkvoice.GetGlobalSettingsOutput, error) {
		return findGlobalSettings(ctx, conn)
	}, d.IsNewResource())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice Global Settings (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice Global Settings: %s", err)
	}

	if err := d.Set("voice_connector", flattenVoiceConnectorSettings(out.VoiceConnector)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting voice_connector: %s", err)
	}

	return diags
}

func resourceGlobalSettingsUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	input := chimesdkvoice.UpdateGlobalSettingsInput{
		VoiceConnector: expandVoiceConnectorSettings(d.Get("voice_connector").([]any)),
	}
	_, err := conn.UpdateGlobalSettings(ctx, &input)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Global Settings: %s", err)
	}

	if d.IsNewResource() {
		d.SetId(meta.(*conns.AWSClient).AccountID(ctx))
	}

	return append(diags, resourceGlobalSettingsRead(ctx, d, meta)...)
}

func resourceGlobalSettingsDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	input := chimesdkvoice.UpdateGlobalSettingsInput{
		VoiceConnector: &awstypes.VoiceConnectorSettings{},
	}
	_, err := conn.UpdateGlobalSettings(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice Global Settings: %s", err)
	}

	const (
		timeout = 10 * time.Second
	)
	_, err = tfresource.RetryUntilNotFound(ctx, timeout, func(ctx context.Context) (any, error) {
		return findGlobalSettings(ctx, conn)
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ChimeSDKVoice Global Settings delete: %s", err)
	}

	return diags
}

func expandVoiceConnectorSettings(tfList []any) *awstypes.VoiceConnectorSettings {
	if len(tfList) == 0 {
		return nil
	}

	tfMap, ok := tfList[0].(map[string]any)
	if !ok {
		return nil
	}

	return &awstypes.VoiceConnectorSettings{
		CdrBucket: aws.String(tfMap["cdr_bucket"].(string)),
	}
}

func flattenVoiceConnectorSettings(apiObject *awstypes.VoiceConnectorSettings) []any {
	m := map[string]any{
		"cdr_bucket": aws.ToString(apiObject.CdrBucket),
	}
	return []any{m}
}

func findGlobalSettings(ctx context.Context, conn *chimesdkvoice.Client) (*chimesdkvoice.GetGlobalSettingsOutput, error) {
	var input chimesdkvoice.GetGlobalSettingsInput
	output, err := conn.GetGlobalSettings(ctx, &input)

	if err != nil {
		return nil, err
	}

	if output == nil || output.VoiceConnector == nil || aws.ToString(output.VoiceConnector.CdrBucket) == "" {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}
