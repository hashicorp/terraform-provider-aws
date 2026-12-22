// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package chime

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	awstypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
)

// @SDKResource("aws_chime_voice_connector_logging", name="Voice Connector Logging Configuration")
func resourceVoiceConnectorLogging() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVoiceConnectorLoggingCreate,
		ReadWithoutTimeout:   resourceVoiceConnectorLoggingRead,
		UpdateWithoutTimeout: resourceVoiceConnectorLoggingUpdate,
		DeleteWithoutTimeout: resourceVoiceConnectorLoggingDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"enable_media_metric_logs": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
				},
				"enable_sip_logs": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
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

func resourceVoiceConnectorLoggingCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	vcId := d.Get("voice_connector_id").(string)
	input := chimesdkvoice.PutVoiceConnectorLoggingConfigurationInput{
		LoggingConfiguration: &awstypes.LoggingConfiguration{
			EnableMediaMetricLogs: aws.Bool(d.Get("enable_media_metric_logs").(bool)),
			EnableSIPLogs:         aws.Bool(d.Get("enable_sip_logs").(bool)),
		},
		VoiceConnectorId: aws.String(vcId),
	}
	_, err := conn.PutVoiceConnectorLoggingConfiguration(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Chime Voice Connector Logging Configuration (%s): %s", vcId, err)
	}

	d.SetId(vcId)

	return append(diags, resourceVoiceConnectorLoggingRead(ctx, d, meta)...)
}

func resourceVoiceConnectorLoggingRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	resp, err := tfresource.RetryWhenNewResourceNotFound(ctx, voiceConnectorResourcePropagationTimeout, func(ctx context.Context) (*awstypes.LoggingConfiguration, error) {
		return findVoiceConnectorLoggingConfigurationByID(ctx, conn, d.Id())
	}, d.IsNewResource())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Chime Voice Connector Logging Configuration (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Chime Voice Connector Logging Configuration (%s): %s", d.Id(), err)
	}

	d.Set("enable_media_metric_logs", resp.EnableMediaMetricLogs)
	d.Set("enable_sip_logs", resp.EnableSIPLogs)
	d.Set("voice_connector_id", d.Id())

	return diags
}

func resourceVoiceConnectorLoggingUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if d.HasChanges("enable_sip_logs", "enable_media_metric_logs") {
		input := chimesdkvoice.PutVoiceConnectorLoggingConfigurationInput{
			LoggingConfiguration: &awstypes.LoggingConfiguration{
				EnableMediaMetricLogs: aws.Bool(d.Get("enable_media_metric_logs").(bool)),
				EnableSIPLogs:         aws.Bool(d.Get("enable_sip_logs").(bool)),
			},
			VoiceConnectorId: aws.String(d.Id()),
		}
		_, err := conn.PutVoiceConnectorLoggingConfiguration(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Chime Voice Connector Logging Configuration (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceVoiceConnectorLoggingRead(ctx, d, meta)...)
}

func resourceVoiceConnectorLoggingDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting Chime Voice Connector Logging Configuration: %s", d.Id())
	input := chimesdkvoice.PutVoiceConnectorLoggingConfigurationInput{
		LoggingConfiguration: &awstypes.LoggingConfiguration{
			EnableSIPLogs:         aws.Bool(false),
			EnableMediaMetricLogs: aws.Bool(false),
		},
		VoiceConnectorId: aws.String(d.Id()),
	}
	_, err := conn.PutVoiceConnectorLoggingConfiguration(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Chime Voice Connector Logging Configuration (%s): %s", d.Id(), err)
	}

	return diags
}

func findVoiceConnectorLoggingConfigurationByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.LoggingConfiguration, error) {
	input := chimesdkvoice.GetVoiceConnectorLoggingConfigurationInput{
		VoiceConnectorId: aws.String(id),
	}

	return findVoiceConnectorLoggingConfiguration(ctx, conn, &input)
}

func findVoiceConnectorLoggingConfiguration(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetVoiceConnectorLoggingConfigurationInput) (*awstypes.LoggingConfiguration, error) {
	output, err := conn.GetVoiceConnectorLoggingConfiguration(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.LoggingConfiguration == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.LoggingConfiguration, nil
}
