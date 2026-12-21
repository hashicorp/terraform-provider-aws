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
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_chimesdkvoice_sip_media_application", name="SIP Media Application")
// @Tags(identifierAttribute="arn")
func resourceSIPMediaApplication() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceSipMediaApplicationCreate,
		ReadWithoutTimeout:   resourceSipMediaApplicationRead,
		UpdateWithoutTimeout: resourceSipMediaApplicationUpdate,
		DeleteWithoutTimeout: resourceSipMediaApplicationDelete,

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
					Type:     schema.TypeString,
					ForceNew: true,
					Required: true,
				},
				names.AttrEndpoints: {
					Type:     schema.TypeList,
					MaxItems: 1,
					Required: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"lambda_arn": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: verify.ValidARN,
							},
						},
					},
				},
				names.AttrName: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.NoZeroValues,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},
	}
}

func resourceSipMediaApplicationCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	name := d.Get(names.AttrName).(string)
	input := chimesdkvoice.CreateSipMediaApplicationInput{
		AwsRegion: aws.String(d.Get("aws_region").(string)),
		Endpoints: expandSipMediaApplicationEndpoints(d.Get(names.AttrEndpoints).([]any)),
		Name:      aws.String(name),
		Tags:      getTagsIn(ctx),
	}
	output, err := conn.CreateSipMediaApplication(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice SIP Media Application (%s): %s", name, err)
	}

	d.SetId(aws.ToString(output.SipMediaApplication.SipMediaApplicationId))

	return append(diags, resourceSipMediaApplicationRead(ctx, d, meta)...)
}

func resourceSipMediaApplicationRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	const (
		timeout = 5 * time.Second
	)
	application, err := tfresource.RetryWhenNewResourceNotFound(ctx, timeout, func(ctx context.Context) (*awstypes.SipMediaApplication, error) {
		return findSIPMediaApplicationByID(ctx, conn, d.Id())
	}, d.IsNewResource())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice SIP Media Application (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice SIP Media Application (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, application.SipMediaApplicationArn)
	d.Set("aws_region", application.AwsRegion)
	if err := d.Set(names.AttrEndpoints, flattenSipMediaApplicationEndpoints(application.Endpoints)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting endpoints: %s", err)
	}
	d.Set(names.AttrName, application.Name)

	return diags
}

func resourceSipMediaApplicationUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if d.HasChanges(names.AttrName, names.AttrEndpoints) {
		input := chimesdkvoice.UpdateSipMediaApplicationInput{
			Endpoints:             expandSipMediaApplicationEndpoints(d.Get(names.AttrEndpoints).([]any)),
			Name:                  aws.String(d.Get(names.AttrName).(string)),
			SipMediaApplicationId: aws.String(d.Id()),
		}
		_, err := conn.UpdateSipMediaApplication(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice SIP Media Application (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceSipMediaApplicationRead(ctx, d, meta)...)
}

func resourceSipMediaApplicationDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting ChimeSDKVoice SIP Media Application: %s", d.Id())
	input := chimesdkvoice.DeleteSipMediaApplicationInput{
		SipMediaApplicationId: aws.String(d.Id()),
	}
	_, err := conn.DeleteSipMediaApplication(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ChimeSDKVoice SIP Media Application (%s): %s", d.Id(), err)
	}

	return diags
}

func expandSipMediaApplicationEndpoints(data []any) []awstypes.SipMediaApplicationEndpoint {
	var sipMediaApplicationEndpoint []awstypes.SipMediaApplicationEndpoint

	tfMap, ok := data[0].(map[string]any)
	if !ok {
		return nil
	}

	sipMediaApplicationEndpoint = append(sipMediaApplicationEndpoint, awstypes.SipMediaApplicationEndpoint{
		LambdaArn: aws.String(tfMap["lambda_arn"].(string))})
	return sipMediaApplicationEndpoint
}

func flattenSipMediaApplicationEndpoints(apiObject []awstypes.SipMediaApplicationEndpoint) []any {
	var rawSipMediaApplicationEndpoints []any

	for _, e := range apiObject {
		rawEndpoint := map[string]any{
			"lambda_arn": aws.ToString(e.LambdaArn),
		}
		rawSipMediaApplicationEndpoints = append(rawSipMediaApplicationEndpoints, rawEndpoint)
	}
	return rawSipMediaApplicationEndpoints
}

func findSIPMediaApplicationByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.SipMediaApplication, error) {
	input := chimesdkvoice.GetSipMediaApplicationInput{
		SipMediaApplicationId: aws.String(id),
	}

	return findSIPMediaApplication(ctx, conn, &input)
}

func findSIPMediaApplication(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetSipMediaApplicationInput) (*awstypes.SipMediaApplication, error) {
	output, err := conn.GetSipMediaApplication(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.SipMediaApplication == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.SipMediaApplication, nil
}
