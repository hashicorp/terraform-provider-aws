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
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_chime_voice_connector_group", name="Voice Connector Group")
func resourceVoiceConnectorGroup() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVoiceConnectorGroupCreate,
		ReadWithoutTimeout:   resourceVoiceConnectorGroupRead,
		UpdateWithoutTimeout: resourceVoiceConnectorGroupUpdate,
		DeleteWithoutTimeout: resourceVoiceConnectorGroupDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"connector": {
					Type:     schema.TypeSet,
					Optional: true,
					MaxItems: 3,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"voice_connector_id": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 256),
							},
							names.AttrPriority: {
								Type:         schema.TypeInt,
								Required:     true,
								ValidateFunc: validation.IntBetween(1, 99),
							},
						},
					},
				},
				names.AttrName: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringLenBetween(1, 256),
				},
			}
		},
	}
}

func resourceVoiceConnectorGroupCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	name := d.Get(names.AttrName).(string)
	input := chimesdkvoice.CreateVoiceConnectorGroupInput{
		Name: aws.String(name),
	}

	if v, ok := d.GetOk("connector"); ok && v.(*schema.Set).Len() > 0 {
		input.VoiceConnectorItems = expandVoiceConnectorItems(v.(*schema.Set).List())
	}

	resp, err := conn.CreateVoiceConnectorGroup(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice Voice Connector Group (%s): %s", name, err)
	}

	d.SetId(aws.ToString(resp.VoiceConnectorGroup.VoiceConnectorGroupId))

	return append(diags, resourceVoiceConnectorGroupRead(ctx, d, meta)...)
}

func resourceVoiceConnectorGroupRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	resp, err := findVoiceConnectorResourceWithRetry(ctx, d, conn, findVoiceConnectorGroupByID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice Voice Connector Group (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice Voice Connector Group (%s): %s", d.Id(), err)
	}

	if err := d.Set("connector", flattenVoiceConnectorItems(resp.VoiceConnectorItems)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting connector: %s", err)
	}
	d.Set(names.AttrName, resp.Name)

	return diags
}

func resourceVoiceConnectorGroupUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	input := chimesdkvoice.UpdateVoiceConnectorGroupInput{
		Name:                  aws.String(d.Get(names.AttrName).(string)),
		VoiceConnectorGroupId: aws.String(d.Id()),
	}

	if d.HasChange("connector") {
		if v, ok := d.GetOk("connector"); ok {
			input.VoiceConnectorItems = expandVoiceConnectorItems(v.(*schema.Set).List())
		}
	} else if !d.IsNewResource() {
		input.VoiceConnectorItems = make([]awstypes.VoiceConnectorItem, 0)
	}

	_, err := conn.UpdateVoiceConnectorGroup(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Voice Connector Group (%s): %s", d.Id(), err)
	}

	return append(diags, resourceVoiceConnectorGroupRead(ctx, d, meta)...)
}

func resourceVoiceConnectorGroupDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if v, ok := d.GetOk("connector"); ok && v.(*schema.Set).Len() > 0 {
		// Exit before attempting connector updates if the group does not exist
		_, err := findVoiceConnectorGroupByID(ctx, conn, d.Id())

		if retry.NotFound(err) {
			return diags
		}

		if err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}

		diags = append(diags, resourceVoiceConnectorGroupUpdate(ctx, d, meta)...)

		if diags.HasError() {
			return diags
		}
	}

	log.Printf("[INFO] Deleting ChimeSDKVoice Voice Connector Group: %s", d.Id())
	input := chimesdkvoice.DeleteVoiceConnectorGroupInput{
		VoiceConnectorGroupId: aws.String(d.Id()),
	}
	_, err := conn.DeleteVoiceConnectorGroup(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice Voice Connector Group (%s): %s", d.Id(), err)
	}

	_, err = tfresource.RetryUntilNotFound(ctx, voiceConnectorResourcePropagationTimeout, func(ctx context.Context) (any, error) {
		return findVoiceConnectorGroupByID(ctx, conn, d.Id())
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ChimeSDKVoice Voice Connector Group (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func expandVoiceConnectorItems(data []any) []awstypes.VoiceConnectorItem {
	var connectorsItems []awstypes.VoiceConnectorItem

	for _, rItem := range data {
		item := rItem.(map[string]any)
		connectorsItems = append(connectorsItems, awstypes.VoiceConnectorItem{
			VoiceConnectorId: aws.String(item["voice_connector_id"].(string)),
			Priority:         aws.Int32(int32(item[names.AttrPriority].(int))),
		})
	}

	return connectorsItems
}

func flattenVoiceConnectorItems(connectors []awstypes.VoiceConnectorItem) []any {
	var rawConnectors []any

	for _, c := range connectors {
		rawC := map[string]any{
			names.AttrPriority:   c.Priority,
			"voice_connector_id": aws.ToString(c.VoiceConnectorId),
		}
		rawConnectors = append(rawConnectors, rawC)
	}
	return rawConnectors
}

func findVoiceConnectorGroupByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.VoiceConnectorGroup, error) {
	input := chimesdkvoice.GetVoiceConnectorGroupInput{
		VoiceConnectorGroupId: aws.String(id),
	}

	return findVoiceConnectorGroup(ctx, conn, &input)
}

func findVoiceConnectorGroup(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetVoiceConnectorGroupInput) (*awstypes.VoiceConnectorGroup, error) {
	output, err := conn.GetVoiceConnectorGroup(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.VoiceConnectorGroup == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.VoiceConnectorGroup, nil
}
