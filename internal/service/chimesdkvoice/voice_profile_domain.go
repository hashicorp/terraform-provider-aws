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
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_chimesdkvoice_voice_profile_domain", name="Voice Profile Domain")
// @Tags(identifierAttribute="arn")
func resourceVoiceProfileDomain() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVoiceProfileDomainCreate,
		ReadWithoutTimeout:   resourceVoiceProfileDomainRead,
		UpdateWithoutTimeout: resourceVoiceProfileDomainUpdate,
		DeleteWithoutTimeout: resourceVoiceProfileDomainDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Second),
			Update: schema.DefaultTimeout(30 * time.Second),
			Delete: schema.DefaultTimeout(30 * time.Second),
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrDescription: {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(0, 1024),
				},
				names.AttrID: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrName: {
					Type:     schema.TypeString,
					Required: true,
					ValidateFunc: validation.All(
						validation.StringLenBetween(1, 200),
						lazyvalidation.StringMatch(`[0-9A-Za-z_ .-]+`, "Name must match expression: ^[0-9A-Za-z_ .-]+"),
					),
				},
				"server_side_encryption_configuration": {
					Type:     schema.TypeList,
					Required: true,
					MaxItems: 1,
					MinItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrKMSKeyARN: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: verify.ValidARN,
							},
						},
					},
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},
	}
}

func resourceVoiceProfileDomainCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	name := d.Get(names.AttrName).(string)
	input := chimesdkvoice.CreateVoiceProfileDomainInput{
		Name:                              aws.String(name),
		ServerSideEncryptionConfiguration: expandServerSideEncryptionConfiguration(d.Get("server_side_encryption_configuration").([]any)),
		Tags:                              getTagsIn(ctx),
	}

	if v, ok := d.GetOk(names.AttrDescription); ok {
		input.Description = aws.String(v.(string))
	}

	output, err := conn.CreateVoiceProfileDomain(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating ChimeSDKVoice Voice Profile Domain (%s): %s", name, err)
	}

	d.SetId(aws.ToString(output.VoiceProfileDomain.VoiceProfileDomainId))

	return append(diags, resourceVoiceProfileDomainRead(ctx, d, meta)...)
}

func resourceVoiceProfileDomainRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	domain, err := findVoiceProfileDomainByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ChimeSDKVoice Voice Profile Domain (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ChimeSDKVoice Voice Profile Domain (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrARN, domain.VoiceProfileDomainArn)
	d.Set(names.AttrDescription, domain.Description)
	d.Set(names.AttrName, domain.Name)
	if err := d.Set("server_side_encryption_configuration", flattenServerSideEncryptionConfiguration(domain.ServerSideEncryptionConfiguration)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting server_side_encryption_configuration: %s", err)
	}

	return diags
}

func resourceVoiceProfileDomainUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	if d.HasChanges(names.AttrName, names.AttrDescription) {
		input := chimesdkvoice.UpdateVoiceProfileDomainInput{
			Name:                 aws.String(d.Get(names.AttrName).(string)),
			VoiceProfileDomainId: aws.String(d.Id()),
		}

		if v, ok := d.GetOk(names.AttrDescription); ok {
			input.Description = aws.String(v.(string))
		}

		_, err := conn.UpdateVoiceProfileDomain(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Voice Profile Domain (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceVoiceProfileDomainRead(ctx, d, meta)...)
}

func resourceVoiceProfileDomainDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).ChimeSDKVoiceClient(ctx)

	log.Printf("[INFO] Deleting ChimeSDKVoice Voice Profile Domain: %s", d.Id())
	input := chimesdkvoice.DeleteVoiceProfileDomainInput{
		VoiceProfileDomainId: aws.String(d.Id()),
	}
	_, err := conn.DeleteVoiceProfileDomain(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating ChimeSDKVoice Voice Profile Domain (%s): %s", d.Id(), err)
	}

	return diags
}

func findVoiceProfileDomainByID(ctx context.Context, conn *chimesdkvoice.Client, id string) (*awstypes.VoiceProfileDomain, error) {
	input := chimesdkvoice.GetVoiceProfileDomainInput{
		VoiceProfileDomainId: aws.String(id),
	}

	return findVoiceProfileDomain(ctx, conn, &input)
}

func findVoiceProfileDomain(ctx context.Context, conn *chimesdkvoice.Client, input *chimesdkvoice.GetVoiceProfileDomainInput) (*awstypes.VoiceProfileDomain, error) {
	output, err := conn.GetVoiceProfileDomain(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.VoiceProfileDomain == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.VoiceProfileDomain, nil
}

func flattenServerSideEncryptionConfiguration(apiObject *awstypes.ServerSideEncryptionConfiguration) []any {
	if apiObject == nil {
		return nil
	}

	return []any{map[string]any{
		names.AttrKMSKeyARN: apiObject.KmsKeyArn,
	}}
}

func expandServerSideEncryptionConfiguration(tfList []any) *awstypes.ServerSideEncryptionConfiguration {
	if len(tfList) != 1 {
		return nil
	}
	return &awstypes.ServerSideEncryptionConfiguration{
		KmsKeyArn: aws.String(tfList[0].(map[string]any)[names.AttrKMSKeyARN].(string)),
	}
}
