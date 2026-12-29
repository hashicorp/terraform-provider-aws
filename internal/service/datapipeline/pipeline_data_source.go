// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package datapipeline

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKDataSource("aws_datapipeline_pipeline", name="Pipeline")
// @Tags
// @Testing(tagsIdentifierAttribute="id", tagsResourceType="Pipeline")
func dataSourcePipeline() *schema.Resource {
	return &schema.Resource{
		ReadWithoutTimeout: dataSourcePipelineRead,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrDescription: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrName: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"pipeline_id": {
					Type:     schema.TypeString,
					Required: true,
				},
				names.AttrTags: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},
	}
}

func dataSourcePipelineRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).DataPipelineClient(ctx)

	pipelineId := d.Get("pipeline_id").(string)
	v, err := findPipelineByID(ctx, conn, pipelineId)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Data Pipeline Pipeline (%s): %s", pipelineId, err)
	}

	d.SetId(pipelineId)
	d.Set(names.AttrDescription, v.Description)
	d.Set(names.AttrName, v.Name)

	setTagsOut(ctx, v.Tags)

	return diags
}
