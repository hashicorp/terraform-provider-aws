// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package datapipeline

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/datapipeline"
	awstypes "github.com/aws/aws-sdk-go-v2/service/datapipeline/types"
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

// @SDKResource("aws_datapipeline_pipeline_definition", name="Pipeline Definition")
func resourcePipelineDefinition() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourcePipelineDefinitionPut,
		ReadWithoutTimeout:   resourcePipelineDefinitionRead,
		UpdateWithoutTimeout: resourcePipelineDefinitionPut,
		DeleteWithoutTimeout: schema.NoopContext,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"parameter_object": {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"attribute": {
								Type:     schema.TypeSet,
								Optional: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrKey: {
											Type:         schema.TypeString,
											Required:     true,
											ValidateFunc: validation.StringLenBetween(1, 256),
										},
										"string_value": {
											Type:         schema.TypeString,
											Required:     true,
											ValidateFunc: validation.StringLenBetween(0, 10240),
										},
									},
								},
							},
							names.AttrID: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 256),
							},
						},
					},
				},
				"parameter_value": {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrID: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 256),
							},
							"string_value": {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(0, 10240),
							},
						},
					},
				},
				"pipeline_id": {
					Type:         schema.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: validation.StringLenBetween(1, 1024),
				},
				"pipeline_object": {
					Type:     schema.TypeSet,
					Required: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrField: {
								Type:     schema.TypeSet,
								Optional: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrKey: {
											Type:         schema.TypeString,
											Required:     true,
											ValidateFunc: validation.StringLenBetween(1, 256),
										},
										"ref_value": {
											Type:         schema.TypeString,
											Optional:     true,
											ValidateFunc: validation.StringLenBetween(1, 256),
										},
										"string_value": {
											Type:         schema.TypeString,
											Optional:     true,
											ValidateFunc: validation.StringLenBetween(0, 10240),
										},
									},
								},
							},
							names.AttrID: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 1024),
							},
							names.AttrName: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 1024),
							},
						},
					},
				},
			}
		},
	}
}

func resourcePipelineDefinitionPut(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).DataPipelineClient(ctx)

	pipelineID := d.Get("pipeline_id").(string)
	input := &datapipeline.PutPipelineDefinitionInput{
		PipelineId:      aws.String(pipelineID),
		PipelineObjects: expandPipelineDefinitionObjects(d.Get("pipeline_object").(*schema.Set).List()),
	}

	if v, ok := d.GetOk("parameter_object"); ok {
		input.ParameterObjects = expandPipelineDefinitionParameterObjects(v.(*schema.Set).List())
	}

	if v, ok := d.GetOk("parameter_value"); ok {
		input.ParameterValues = expandPipelineDefinitionParameterValues(v.(*schema.Set).List())
	}

	var err error
	var output *datapipeline.PutPipelineDefinitionOutput
	err = tfresource.Retry(ctx, d.Timeout(schema.TimeoutCreate), func(ctx context.Context) *tfresource.RetryError {
		output, err = conn.PutPipelineDefinition(ctx, input)
		if err != nil {
			if errs.IsA[*awstypes.InternalServiceError](err) {
				return tfresource.RetryableError(err)
			}

			return tfresource.NonRetryableError(err)
		}
		if output.Errored {
			errors := getValidationError(output.ValidationErrors)
			if strings.Contains(errors.Error(), names.AttrRole) {
				return tfresource.RetryableError(fmt.Errorf("validating after creation DataPipeline Pipeline Definition (%s): %w", pipelineID, errors))
			}
		}

		return nil
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating DataPipeline Pipeline Definition (%s): %s", pipelineID, err)
	}

	if output.Errored {
		return sdkdiag.AppendErrorf(diags, "validating after creation DataPipeline Pipeline Definition (%s): %s", pipelineID, getValidationError(output.ValidationErrors))
	}

	// Activate pipeline if enabled
	input2 := &datapipeline.ActivatePipelineInput{
		PipelineId: aws.String(pipelineID),
	}

	_, err = conn.ActivatePipeline(ctx, input2)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "activating DataPipeline Pipeline Definition (%s): %s", pipelineID, err)
	}

	d.SetId(pipelineID)

	return append(diags, resourcePipelineDefinitionRead(ctx, d, meta)...)
}

func resourcePipelineDefinitionRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).DataPipelineClient(ctx)
	input := &datapipeline.GetPipelineDefinitionInput{
		PipelineId: aws.String(d.Id()),
	}

	resp, err := conn.GetPipelineDefinition(ctx, input)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] DataPipeline Pipeline Definition (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading DataPipeline Pipeline Definition (%s): %s", d.Id(), err)
	}

	if err = d.Set("parameter_object", flattenPipelineDefinitionParameterObjects(resp.ParameterObjects)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting parameter_object: %s", err)
	}
	if err = d.Set("parameter_value", flattenPipelineDefinitionParameterValues(resp.ParameterValues)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting parameter_value: %s", err)
	}
	if err = d.Set("pipeline_object", flattenPipelineDefinitionObjects(resp.PipelineObjects)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting pipeline_object: %s", err)
	}
	d.Set("pipeline_id", d.Id())

	return diags
}

func findPipelineDefinitionByID(ctx context.Context, conn *datapipeline.Client, id string) (*datapipeline.GetPipelineDefinitionOutput, error) {
	input := datapipeline.GetPipelineDefinitionInput{
		PipelineId: aws.String(id),
	}

	return findPipelineDefinition(ctx, conn, &input)
}

func findPipelineDefinition(ctx context.Context, conn *datapipeline.Client, input *datapipeline.GetPipelineDefinitionInput) (*datapipeline.GetPipelineDefinitionOutput, error) {
	output, err := conn.GetPipelineDefinition(ctx, input)

	if errs.IsA[*awstypes.PipelineNotFoundException](err) || errs.IsA[*awstypes.PipelineDeletedException](err) {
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

func expandPipelineDefinitionParameterObject(tfMap map[string]any) awstypes.ParameterObject {
	if tfMap == nil {
		return awstypes.ParameterObject{}
	}

	apiObject := awstypes.ParameterObject{
		Attributes: expandPipelineDefinitionParameterAttributes(tfMap["attribute"].(*schema.Set).List()),
		Id:         aws.String(tfMap[names.AttrID].(string)),
	}

	return apiObject
}

func expandPipelineDefinitionParameterAttribute(tfMap map[string]any) awstypes.ParameterAttribute {
	if tfMap == nil {
		return awstypes.ParameterAttribute{}
	}

	apiObject := awstypes.ParameterAttribute{
		Key:         aws.String(tfMap[names.AttrKey].(string)),
		StringValue: aws.String(tfMap["string_value"].(string)),
	}

	return apiObject
}

func expandPipelineDefinitionParameterAttributes(tfList []any) []awstypes.ParameterAttribute {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []awstypes.ParameterAttribute

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandPipelineDefinitionParameterAttribute(tfMap)

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func expandPipelineDefinitionParameterObjects(tfList []any) []awstypes.ParameterObject {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []awstypes.ParameterObject

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandPipelineDefinitionParameterObject(tfMap)

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func flattenPipelineDefinitionParameterObject(apiObject awstypes.ParameterObject) map[string]any {
	tfMap := map[string]any{}
	tfMap["attribute"] = flattenPipelineDefinitionParameterAttributes(apiObject.Attributes)
	tfMap[names.AttrID] = aws.ToString(apiObject.Id)

	return tfMap
}

func flattenPipelineDefinitionParameterAttribute(apiObject awstypes.ParameterAttribute) map[string]any {
	tfMap := map[string]any{}
	tfMap[names.AttrKey] = aws.ToString(apiObject.Key)
	tfMap["string_value"] = aws.ToString(apiObject.StringValue)

	return tfMap
}

func flattenPipelineDefinitionParameterAttributes(apiObjects []awstypes.ParameterAttribute) []map[string]any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []map[string]any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenPipelineDefinitionParameterAttribute(apiObject))
	}

	return tfList
}

func flattenPipelineDefinitionParameterObjects(apiObjects []awstypes.ParameterObject) []map[string]any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []map[string]any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenPipelineDefinitionParameterObject(apiObject))
	}

	return tfList
}

func expandPipelineDefinitionParameterValue(tfMap map[string]any) awstypes.ParameterValue {
	if tfMap == nil {
		return awstypes.ParameterValue{}
	}

	apiObject := awstypes.ParameterValue{
		Id:          aws.String(tfMap[names.AttrID].(string)),
		StringValue: aws.String(tfMap["string_value"].(string)),
	}

	return apiObject
}

func expandPipelineDefinitionParameterValues(tfList []any) []awstypes.ParameterValue {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []awstypes.ParameterValue

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandPipelineDefinitionParameterValue(tfMap)

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func flattenPipelineDefinitionParameterValue(apiObject awstypes.ParameterValue) map[string]any {
	tfMap := map[string]any{}
	tfMap[names.AttrID] = aws.ToString(apiObject.Id)
	tfMap["string_value"] = aws.ToString(apiObject.StringValue)

	return tfMap
}

func flattenPipelineDefinitionParameterValues(apiObjects []awstypes.ParameterValue) []map[string]any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []map[string]any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenPipelineDefinitionParameterValue(apiObject))
	}

	return tfList
}

func expandPipelineDefinitionObject(tfMap map[string]any) awstypes.PipelineObject {
	if tfMap == nil {
		return awstypes.PipelineObject{}
	}

	apiObject := awstypes.PipelineObject{
		Fields: expandPipelineDefinitionPipelineFields(tfMap[names.AttrField].(*schema.Set).List()),
		Id:     aws.String(tfMap[names.AttrID].(string)),
		Name:   aws.String(tfMap[names.AttrName].(string)),
	}

	return apiObject
}

func expandPipelineDefinitionPipelineField(tfMap map[string]any) awstypes.Field {
	if tfMap == nil {
		return awstypes.Field{}
	}

	apiObject := awstypes.Field{
		Key: aws.String(tfMap[names.AttrKey].(string)),
	}

	if v, ok := tfMap["ref_value"]; ok && v.(string) != "" {
		apiObject.RefValue = aws.String(v.(string))
	}
	if v, ok := tfMap["string_value"]; ok && v.(string) != "" {
		apiObject.StringValue = aws.String(v.(string))
	}

	return apiObject
}

func expandPipelineDefinitionPipelineFields(tfList []any) []awstypes.Field {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []awstypes.Field

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandPipelineDefinitionPipelineField(tfMap)

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func expandPipelineDefinitionObjects(tfList []any) []awstypes.PipelineObject {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []awstypes.PipelineObject

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandPipelineDefinitionObject(tfMap)

		apiObjects = append(apiObjects, apiObject)
	}

	return apiObjects
}

func flattenPipelineDefinitionObject(apiObject awstypes.PipelineObject) map[string]any {
	tfMap := map[string]any{}
	tfMap[names.AttrField] = flattenPipelineDefinitionParameterFields(apiObject.Fields)
	tfMap[names.AttrID] = aws.ToString(apiObject.Id)
	tfMap[names.AttrName] = aws.ToString(apiObject.Name)

	return tfMap
}

func flattenPipelineDefinitionParameterField(apiObject awstypes.Field) map[string]any {
	tfMap := map[string]any{}
	tfMap[names.AttrKey] = aws.ToString(apiObject.Key)
	tfMap["ref_value"] = aws.ToString(apiObject.RefValue)
	tfMap["string_value"] = aws.ToString(apiObject.StringValue)

	return tfMap
}

func flattenPipelineDefinitionParameterFields(apiObjects []awstypes.Field) []map[string]any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []map[string]any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenPipelineDefinitionParameterField(apiObject))
	}

	return tfList
}

func flattenPipelineDefinitionObjects(apiObjects []awstypes.PipelineObject) []map[string]any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []map[string]any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenPipelineDefinitionObject(apiObject))
	}

	return tfList
}

func getValidationError(validationErrors []awstypes.ValidationError) error {
	var errs []error

	for _, err := range validationErrors {
		errs = append(errs, fmt.Errorf("id: %s, error: %v", aws.ToString(err.Id), err.Errors))
	}

	return errors.Join(errs...)
}
