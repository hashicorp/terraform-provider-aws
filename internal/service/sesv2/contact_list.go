// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package sesv2

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_sesv2_contact_list", name="Contact List")
// @Tags(identifierAttribute="arn")
// @Testing(serialize=true)
func resourceContactList() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceContactListCreate,
		ReadWithoutTimeout:   resourceContactListRead,
		UpdateWithoutTimeout: resourceContactListUpdate,
		DeleteWithoutTimeout: resourceContactListDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"attributes_schema": {
					Type:             schema.TypeMap,
					Optional:         true,
					Elem:             &schema.Schema{Type: schema.TypeString},
					ValidateDiagFunc: validateContactAttributesSchema,
				},
				"contact_list_name": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"created_timestamp": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrDescription: {
					Type:     schema.TypeString,
					Optional: true,
				},
				"last_updated_timestamp": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"topic": {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"default_subscription_status": {
								Type:             schema.TypeString,
								Required:         true,
								ValidateDiagFunc: enum.Validate[types.SubscriptionStatus](),
							},
							names.AttrDescription: {
								Type:     schema.TypeString,
								Optional: true,
							},
							names.AttrDisplayName: {
								Type:     schema.TypeString,
								Required: true,
							},
							"topic_name": {
								Type:     schema.TypeString,
								Required: true,
							},
						},
					},
				},
			}
		},
	}
}

const (
	resNameContactList = "Contact List"
)

func resourceContactListCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SESV2Client(ctx)

	in := &sesv2.CreateContactListInput{
		ContactListName: aws.String(d.Get("contact_list_name").(string)),
		Tags:            getTagsIn(ctx),
	}

	if v, ok := d.GetOk("attributes_schema"); ok {
		in.AttributesSchema = expandContactAttributesSchema(v.(map[string]any))
	}

	if v, ok := d.GetOk(names.AttrDescription); ok {
		in.Description = aws.String(v.(string))
	}

	if v, ok := d.GetOk("topic"); ok && v.(*schema.Set).Len() > 0 {
		in.Topics = expandTopics(v.(*schema.Set).List())
	}

	out, err := conn.CreateContactList(ctx, in)
	if err != nil {
		return create.AppendDiagError(diags, names.SESV2, create.ErrActionCreating, resNameContactList, d.Get("contact_list_name").(string), err)
	}

	if out == nil {
		return create.AppendDiagError(diags, names.SESV2, create.ErrActionCreating, resNameContactList, d.Get("contact_list_name").(string), errors.New("empty output"))
	}

	d.SetId(d.Get("contact_list_name").(string))

	return append(diags, resourceContactListRead(ctx, d, meta)...)
}

func resourceContactListRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SESV2Client(ctx)

	out, err := findContactListByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] SESV2 ContactList (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return create.AppendDiagError(diags, names.SESV2, create.ErrActionReading, resNameContactList, d.Id(), err)
	}

	arn := arn.ARN{
		Partition: meta.(*conns.AWSClient).Partition(ctx),
		Service:   "ses",
		Region:    meta.(*conns.AWSClient).Region(ctx),
		AccountID: meta.(*conns.AWSClient).AccountID(ctx),
		Resource:  fmt.Sprintf("contact-list/%s", d.Id()),
	}.String()

	d.Set(names.AttrARN, arn)
	if err := d.Set("attributes_schema", flattenContactAttributesSchema(out.AttributesSchemaDetails)); err != nil {
		return create.AppendDiagError(diags, names.SESV2, create.ErrActionSetting, resNameContactList, d.Id(), err)
	}
	d.Set("contact_list_name", out.ContactListName)
	d.Set("created_timestamp", aws.ToTime(out.CreatedTimestamp).Format(time.RFC3339))
	d.Set(names.AttrDescription, out.Description)
	d.Set("last_updated_timestamp", aws.ToTime(out.LastUpdatedTimestamp).Format(time.RFC3339))

	if err := d.Set("topic", flattenTopics(out.Topics)); err != nil {
		return create.AppendDiagError(diags, names.SESV2, create.ErrActionSetting, resNameContactList, d.Id(), err)
	}

	return diags
}

func resourceContactListUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SESV2Client(ctx)

	in := &sesv2.UpdateContactListInput{
		ContactListName: aws.String(d.Id()),
	}

	if d.HasChanges("attributes_schema", names.AttrDescription, "topic") {
		if d.HasChange("attributes_schema") {
			in.AttributesSchema = expandContactAttributesSchema(d.Get("attributes_schema").(map[string]any))
		}

		in.Description = aws.String(d.Get(names.AttrDescription).(string))
		in.Topics = expandTopics(d.Get("topic").(*schema.Set).List())

		log.Printf("[DEBUG] Updating SESV2 ContactList (%s): %#v", d.Id(), in)
		_, err := tfresource.RetryWhenIsA[*sesv2.UpdateContactListOutput, *types.ConcurrentModificationException](ctx, 2*time.Minute, func(ctx context.Context) (*sesv2.UpdateContactListOutput, error) {
			return conn.UpdateContactList(ctx, in)
		})
		if err != nil {
			return create.AppendDiagError(diags, names.SESV2, create.ErrActionUpdating, resNameContactList, d.Id(), err)
		}
	}

	return append(diags, resourceContactListRead(ctx, d, meta)...)
}

func resourceContactListDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SESV2Client(ctx)

	log.Printf("[INFO] Deleting SESV2 ContactList %s", d.Id())

	_, err := conn.DeleteContactList(ctx, &sesv2.DeleteContactListInput{
		ContactListName: aws.String(d.Id()),
	})

	if errs.IsA[*types.NotFoundException](err) {
		return diags
	}

	if err != nil {
		return create.AppendDiagError(diags, names.SESV2, create.ErrActionDeleting, resNameContactList, d.Id(), err)
	}

	return diags
}

func findContactListByID(ctx context.Context, conn *sesv2.Client, id string) (*sesv2.GetContactListOutput, error) {
	input := &sesv2.GetContactListInput{
		ContactListName: aws.String(id),
	}

	return findContactList(ctx, conn, input)
}

func findContactList(ctx context.Context, conn *sesv2.Client, input *sesv2.GetContactListInput) (*sesv2.GetContactListOutput, error) {
	output, err := conn.GetContactList(ctx, input)

	if errs.IsA[*types.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func validateContactAttributesSchema(v any, path cty.Path) diag.Diagnostics {
	var diags diag.Diagnostics
	validate := enum.Validate[types.ContactAttributeType]()
	for name, value := range v.(map[string]any) {
		diags = append(diags, validate(value, path.IndexString(name))...)
	}
	return diags
}

func expandContactAttributesSchema(tfMap map[string]any) map[string]types.ContactAttributeType {
	apiObject := make(map[string]types.ContactAttributeType, len(tfMap))
	for name, value := range tfMap {
		apiObject[name] = types.ContactAttributeType(value.(string))
	}
	return apiObject
}

func flattenContactAttributesSchema(apiObject map[string]types.ContactAttributesSchemaDetail) map[string]string {
	tfMap := make(map[string]string, len(apiObject))
	for name, detail := range apiObject {
		tfMap[name] = string(detail.Type)
	}
	return tfMap
}

func expandTopics(tfList []any) []types.Topic {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []types.Topic

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandTopic(tfMap)

		if apiObject == nil {
			continue
		}

		apiObjects = append(apiObjects, *apiObject)
	}

	return apiObjects
}

func expandTopic(tfMap map[string]any) *types.Topic {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.Topic{}

	if v, ok := tfMap["default_subscription_status"].(string); ok && v != "" {
		apiObject.DefaultSubscriptionStatus = types.SubscriptionStatus(v)
	}

	if v, ok := tfMap[names.AttrDescription].(string); ok && v != "" {
		apiObject.Description = aws.String(v)
	}

	if v, ok := tfMap[names.AttrDisplayName].(string); ok && v != "" {
		apiObject.DisplayName = aws.String(v)
	}

	if v, ok := tfMap["topic_name"].(string); ok && v != "" {
		apiObject.TopicName = aws.String(v)
	}

	return apiObject
}

func flattenTopics(apiObjects []types.Topic) []any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenTopic(&apiObject))
	}

	return tfList
}

func flattenTopic(apiObject *types.Topic) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"default_subscription_status": string(apiObject.DefaultSubscriptionStatus),
	}

	if v := apiObject.Description; v != nil {
		tfMap[names.AttrDescription] = aws.ToString(v)
	}

	if v := apiObject.DisplayName; v != nil {
		tfMap[names.AttrDisplayName] = aws.ToString(v)
	}

	if v := apiObject.TopicName; v != nil {
		tfMap["topic_name"] = aws.ToString(v)
	}

	return tfMap
}
