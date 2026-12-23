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
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_chime_voice_connector", name="Voice Connector")
// @Tags(identifierAttribute="arn")
func resourceVoiceConnector() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVoiceConnectorCreate,
		ReadWithoutTimeout:   resourceVoiceConnectorRead,
		UpdateWithoutTimeout: resourceVoiceConnectorUpdate,
		DeleteWithoutTimeout: resourceVoiceConnectorDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"aws_region": {
					Type:             schema.TypeString,
					ForceNew:         true,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.VoiceConnectorAwsRegion](),
				},
				names.AttrName: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.NoZeroValues,
				},
				"outbound_host_name": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"require_encryption": {
					Type:     schema.TypeBool,
					Required: true,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},

		CustomizeDiff: resourceVoiceConnectorDefaultRegion,
	}
}

func resourceVoiceConnectorDefaultRegion(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
	if v, ok := diff.Get("aws_region").(string); !ok || v == "" {
		if err := diff.SetNew("aws_region", meta.(*conns.AWSClient).Region(ctx)); err != nil {
			return err
		}
	}

	return nil
}

func resourceVoiceConnectorCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	name := d.Get(names.AttrName).(string)
	input := chimesdkvoice.CreateVoiceConnectorInput{
		Name:              aws.String(d.Get(names.AttrName).(string)),
		RequireEncryption: aws.Bool(d.Get("require_encryption").(bool)),
		Tags:              getTagsIn(ctx),
	}

	if v, ok := d.GetOk("aws_region"); ok {
		input.AwsRegion = awstypes.VoiceConnectorAwsRegion(v.(string))
	}

	output, err := conn.CreateVoiceConnector(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice Voice Connector (%s): %s", name, err)
	}

	d.SetId(aws.ToString(output.VoiceConnector.VoiceConnectorId))

	return append(diags, resourceVoiceConnectorRead(ctx, d, meta)...)
}

func resourceVoiceConnectorRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	resp, err := findVoiceConnectorResourceWithRetry(ctx, d, conn, findVoiceConnectorByID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice Voice Connector (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice Voice Connector (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, resp.VoiceConnectorArn)
	d.Set("aws_region", resp.AwsRegion)
	d.Set(names.AttrName, resp.Name)
	d.Set("outbound_host_name", resp.OutboundHostName)
	d.Set("require_encryption", resp.RequireEncryption)

	return diags
}

func resourceVoiceConnectorUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if d.HasChanges(names.AttrName, "require_encryption") {
		input := chimesdkvoice.UpdateVoiceConnectorInput{
			Name:              aws.String(d.Get(names.AttrName).(string)),
			RequireEncryption: aws.Bool(d.Get("require_encryption").(bool)),
			VoiceConnectorId:  aws.String(d.Id()),
		}
		_, err := conn.UpdateVoiceConnector(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Voice Connector (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceVoiceConnectorRead(ctx, d, meta)...)
}

func resourceVoiceConnectorDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting ChimeSDKVoice Voice Connector: %s", d.Id())
	input := chimesdkvoice.DeleteVoiceConnectorInput{
		VoiceConnectorId: aws.String(d.Id()),
	}
	_, err := conn.DeleteVoiceConnector(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice Voice Connector (%s): %s", d.Id(), err)
	}

	_, err = tfresource.RetryUntilNotFound(ctx, voiceConnectorResourcePropagationTimeout, func(ctx context.Context) (any, error) {
		return findVoiceConnectorByID(ctx, conn, d.Id())
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ChimeSDKVoice Voice Connector (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func findVoiceConnectorByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.VoiceConnector, error) {
	input := chimesdkvoice.GetVoiceConnectorInput{
		VoiceConnectorId: aws.String(id),
	}

	return findVoiceConnector(ctx, conn, &input)
}

func findVoiceConnector(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetVoiceConnectorInput) (*awstypes.VoiceConnector, error) {
	output, err := conn.GetVoiceConnector(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.VoiceConnector == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.VoiceConnector, nil
}
