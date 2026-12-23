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
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
)

// @SDKResource("aws_chime_voice_connector_termination", name="Voice Connector Termination")
func resourceVoiceConnectorTermination() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVoiceConnectorTerminationCreate,
		ReadWithoutTimeout:   resourceVoiceConnectorTerminationRead,
		UpdateWithoutTimeout: resourceVoiceConnectorTerminationUpdate,
		DeleteWithoutTimeout: resourceVoiceConnectorTerminationDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"calling_regions": {
					Type:     schema.TypeSet,
					Required: true,
					MinItems: 1,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: validation.StringLenBetween(2, 2),
					},
				},
				"cidr_allow_list": {
					Type:     schema.TypeSet,
					Required: true,
					MinItems: 1,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: validation.IsCIDRNetwork(27, 32),
					},
				},
				"cps_limit": {
					Type:         schema.TypeInt,
					Optional:     true,
					Default:      1,
					ValidateFunc: validation.IntAtLeast(1),
				},
				"default_phone_number": {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: lazyvalidation.StringMatch(`^\+?[1-9]\d{1,14}$`, "must match ^\\+?[1-9]\\d{1,14}$"),
				},
				"disabled": {
					Type:     schema.TypeBool,
					Optional: true,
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

func resourceVoiceConnectorTerminationCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	termination := awstypes.Termination{
		CidrAllowedList: flex.ExpandStringValueSet(d.Get("cidr_allow_list").(*schema.Set)),
		CallingRegions:  flex.ExpandStringValueSet(d.Get("calling_regions").(*schema.Set)),
	}

	if v, ok := d.GetOk("disabled"); ok {
		termination.Disabled = aws.Bool(v.(bool))
	}

	if v, ok := d.GetOk("cps_limit"); ok {
		termination.CpsLimit = aws.Int32(int32(v.(int)))
	}

	if v, ok := d.GetOk("default_phone_number"); ok {
		termination.DefaultPhoneNumber = aws.String(v.(string))
	}

	vcId := d.Get("voice_connector_id").(string)
	input := chimesdkvoice.PutVoiceConnectorTerminationInput{
		Termination:      &termination,
		VoiceConnectorId: aws.String(vcId),
	}

	_, err := conn.PutVoiceConnectorTermination(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice Voice Connector Termination (%s): %s", vcId, err)
	}

	d.SetId(vcId)

	return append(diags, resourceVoiceConnectorTerminationRead(ctx, d, meta)...)
}

func resourceVoiceConnectorTerminationRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	resp, err := findVoiceConnectorResourceWithRetry(ctx, d, conn, findVoiceConnectorTerminationByID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice Voice Connector Termination (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice Voice Connector Termination (%s): %s", d.Id(), err)
	}

	d.Set("calling_regions", resp.CallingRegions)
	d.Set("cidr_allow_list", resp.CidrAllowedList)
	d.Set("cps_limit", resp.CpsLimit)
	d.Set("default_phone_number", resp.DefaultPhoneNumber)
	d.Set("disabled", resp.Disabled)
	d.Set("voice_connector_id", d.Id())

	return diags
}

func resourceVoiceConnectorTerminationUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if d.HasChanges("calling_regions", "cidr_allow_list", "disabled", "cps_limit", "default_phone_number") {
		termination := awstypes.Termination{
			CallingRegions:  flex.ExpandStringValueSet(d.Get("calling_regions").(*schema.Set)),
			CidrAllowedList: flex.ExpandStringValueSet(d.Get("cidr_allow_list").(*schema.Set)),
			CpsLimit:        aws.Int32(int32(d.Get("cps_limit").(int))),
		}

		if v, ok := d.GetOk("default_phone_number"); ok {
			termination.DefaultPhoneNumber = aws.String(v.(string))
		}

		if v, ok := d.GetOk("disabled"); ok {
			termination.Disabled = aws.Bool(v.(bool))
		}

		input := chimesdkvoice.PutVoiceConnectorTerminationInput{
			Termination:      &termination,
			VoiceConnectorId: aws.String(d.Id()),
		}

		_, err := conn.PutVoiceConnectorTermination(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Voice Connector Termination (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceVoiceConnectorTerminationRead(ctx, d, meta)...)
}

func resourceVoiceConnectorTerminationDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting ChimeSDKVoice Voice Connector Termination: %s", d.Id())
	input := chimesdkvoice.DeleteVoiceConnectorTerminationInput{
		VoiceConnectorId: aws.String(d.Id()),
	}
	_, err := conn.DeleteVoiceConnectorTermination(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice Voice Connector Termination (%s): %s", d.Id(), err)
	}

	_, err = tfresource.RetryUntilNotFound(ctx, voiceConnectorResourcePropagationTimeout, func(ctx context.Context) (any, error) {
		return findVoiceConnectorTerminationByID(ctx, conn, d.Id())
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ChimeSDKVoice Voice Connector Termination (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func findVoiceConnectorTerminationByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.Termination, error) {
	input := chimesdkvoice.GetVoiceConnectorTerminationInput{
		VoiceConnectorId: aws.String(id),
	}

	return findVoiceConnectorTermination(ctx, conn, &input)
}

func findVoiceConnectorTermination(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetVoiceConnectorTerminationInput) (*awstypes.Termination, error) {
	output, err := conn.GetVoiceConnectorTermination(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.Termination == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.Termination, nil
}
