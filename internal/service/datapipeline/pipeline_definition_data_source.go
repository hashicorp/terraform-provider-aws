// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package datapipeline

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKDataSource("aws_datapipeline_pipeline_definition", name="Pipeline Definition")
func dataSourcePipelineDefinition() *schema.Resource {
	return &schema.Resource{
		ReadWithoutTimeout: dataSourcePipelineDefinitionRead,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"parameter_object": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"attribute": {
								Type:     schema.TypeSet,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrKey: {
											Type:     schema.TypeString,
											Computed: true,
										},
										"string_value": {
											Type:     schema.TypeString,
											Computed: true,
										},
									},
								},
							},
							names.AttrID: {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"parameter_value": {
					Type:     schema.TypeSet,
					Optional: true,
					ForceNew: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrID: {
								Type:     schema.TypeString,
								Computed: true,
							},
							"string_value": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"pipeline_id": {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringLenBetween(1, 1024),
				},
				"pipeline_object": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrField: {
								Type:     schema.TypeSet,
								Optional: true,
								ForceNew: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrKey: {
											Type:     schema.TypeString,
											Computed: true,
										},
										"ref_value": {
											Type:     schema.TypeString,
											Computed: true,
										},
										"string_value": {
											Type:     schema.TypeString,
											Computed: true,
										},
									},
								},
							},
							names.AttrID: {
								Type:     schema.TypeString,
								Computed: true,
							},
							names.AttrName: {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
			}
		},
	}
}

func dataSourcePipelineDefinitionRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).DataPipelineClient(ctx)

	pipelineID := d.Get("pipeline_id").(string)
	resp, err := findPipelineDefinitionByID(ctx, conn, pipelineID)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading DataPipeline Pipeline Definition (%s): %s", pipelineID, err)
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
	d.SetId(pipelineID)

	return diags
}
