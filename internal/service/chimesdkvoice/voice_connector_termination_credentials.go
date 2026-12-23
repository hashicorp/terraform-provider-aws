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

// @SDKResource("aws_chime_voice_connector_termination_credentials", name="Voice Connector Termination Credentials")
func resourceVoiceConnectorTerminationCredentials() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVoiceConnectorTerminationCredentialsCreate,
		ReadWithoutTimeout:   resourceVoiceConnectorTerminationCredentialsRead,
		UpdateWithoutTimeout: resourceVoiceConnectorTerminationCredentialsUpdate,
		DeleteWithoutTimeout: resourceVoiceConnectorTerminationCredentialsDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"credentials": {
					Type:     schema.TypeSet,
					Required: true,
					MinItems: 1,
					MaxItems: 10,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrUsername: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringIsNotEmpty,
							},
							names.AttrPassword: {
								Type:         schema.TypeString,
								Required:     true,
								Sensitive:    true,
								ValidateFunc: validation.StringIsNotEmpty,
							},
						},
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

func resourceVoiceConnectorTerminationCredentialsCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	vcId := d.Get("voice_connector_id").(string)
	input := chimesdkvoice.PutVoiceConnectorTerminationCredentialsInput{
		Credentials:      expandCredentials(d.Get("credentials").(*schema.Set).List()),
		VoiceConnectorId: aws.String(vcId),
	}
	_, err := conn.PutVoiceConnectorTerminationCredentials(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice Voice Connector Termination Credentials (%s): %s", vcId, err)
	}

	d.SetId(vcId)

	return append(diags, resourceVoiceConnectorTerminationCredentialsRead(ctx, d, meta)...)
}

func resourceVoiceConnectorTerminationCredentialsRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	_, err := findVoiceConnectorResourceWithRetry(ctx, d, conn, findVoiceConnectorTerminationCredentialsByID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice Voice Connector Termination Credentials (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice Voice Connector Termination Credentials (%s): %s", d.Id(), err)
	}

	d.Set("voice_connector_id", d.Id())

	return diags
}

func resourceVoiceConnectorTerminationCredentialsUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if d.HasChanges("credentials") {
		input := chimesdkvoice.PutVoiceConnectorTerminationCredentialsInput{
			Credentials:      expandCredentials(d.Get("credentials").(*schema.Set).List()),
			VoiceConnectorId: aws.String(d.Id()),
		}
		_, err := conn.PutVoiceConnectorTerminationCredentials(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Voice Connector Termination Credentials (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceVoiceConnectorTerminationCredentialsRead(ctx, d, meta)...)
}

func resourceVoiceConnectorTerminationCredentialsDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting ChimeSDKVoice Voice Connector Termination Credentials: %s", d.Id())
	input := chimesdkvoice.DeleteVoiceConnectorTerminationCredentialsInput{
		Usernames:        expandCredentialsUsernames(d.Get("credentials").(*schema.Set).List()),
		VoiceConnectorId: aws.String(d.Id()),
	}
	_, err := conn.DeleteVoiceConnectorTerminationCredentials(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice Voice Connector Termination Credentials (%s): %s", d.Id(), err)
	}

	_, err = tfresource.RetryUntilNotFound(ctx, voiceConnectorResourcePropagationTimeout, func(ctx context.Context) (any, error) {
		return findVoiceConnectorTerminationCredentialsByID(ctx, conn, d.Id())
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ChimeSDKVoice Voice Connector Termination Credentials (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func expandCredentialsUsernames(data []any) []string {
	var rawNames []string

	for _, rData := range data {
		item := rData.(map[string]any)
		rawNames = append(rawNames, item[names.AttrUsername].(string))
	}

	return rawNames
}

func expandCredentials(data []any) []awstypes.Credential {
	var credentials []awstypes.Credential

	for _, rItem := range data {
		item := rItem.(map[string]any)
		credentials = append(credentials, awstypes.Credential{
			Username: aws.String(item[names.AttrUsername].(string)),
			Password: aws.String(item[names.AttrPassword].(string)),
		})
	}

	return credentials
}

func findVoiceConnectorTerminationCredentialsByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*chimesdkvoice.ListVoiceConnectorTerminationCredentialsOutput, error) {
	input := chimesdkvoice.ListVoiceConnectorTerminationCredentialsInput{
		VoiceConnectorId: aws.String(id),
	}

	return findVoiceConnectorTerminationCredentials(ctx, conn, &input)
}

func findVoiceConnectorTerminationCredentials(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.ListVoiceConnectorTerminationCredentialsInput) (*chimesdkvoice.ListVoiceConnectorTerminationCredentialsOutput, error) {
	output, err := conn.ListVoiceConnectorTerminationCredentials(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || len(output.Usernames) == 0 {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}
