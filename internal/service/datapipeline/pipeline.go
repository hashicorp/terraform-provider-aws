// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package datapipeline

import (
	"context"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/datapipeline"
	awstypes "github.com/aws/aws-sdk-go-v2/service/datapipeline/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_datapipeline_pipeline", name="Pipeline")
// @Tags(identifierAttribute="id", resourceType="Pipeline")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/datapipeline/types;awstypes;awstypes.PipelineDescription")
func resourcePipeline() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourcePipelineCreate,
		ReadWithoutTimeout:   resourcePipelineRead,
		UpdateWithoutTimeout: resourcePipelineUpdate,
		DeleteWithoutTimeout: resourcePipelineDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrDescription: {
					Type:     schema.TypeString,
					Optional: true,
					ForceNew: true,
				},
				names.AttrName: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},
	}
}

func resourcePipelineCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).DataPipelineClient(ctx)

	name := d.Get(names.AttrName).(string)
	input := datapipeline.CreatePipelineInput{
		Name:     aws.String(name),
		Tags:     getTagsIn(ctx),
		UniqueId: aws.String(create.UniqueId(ctx)),
	}

	if v, ok := d.GetOk(names.AttrDescription); ok {
		input.Description = aws.String(v.(string))
	}

	resp, err := conn.CreatePipeline(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating DataPipeline Pipeline (%s): %s", name, err)
	}

	d.SetId(aws.ToString(resp.PipelineId))

	return append(diags, resourcePipelineRead(ctx, d, meta)...)
}

func resourcePipelineRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).DataPipelineClient(ctx)

	v, err := findPipelineByID(ctx, conn, d.Id())
	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] DataPipeline Pipeline (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading DataPipeline Pipeline (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrDescription, v.Description)
	d.Set(names.AttrName, v.Name)

	setTagsOut(ctx, v.Tags)

	return diags
}

func resourcePipelineUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	// Tags only.

	return append(diags, resourcePipelineRead(ctx, d, meta)...)
}

func resourcePipelineDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).DataPipelineClient(ctx)

	log.Printf("[DEBUG] Deleting DataPipeline Pipeline: %s", d.Id())
	input := datapipeline.DeletePipelineInput{
		PipelineId: aws.String(d.Id()),
	}
	_, err := conn.DeletePipeline(ctx, &input)
	if errs.IsA[*awstypes.PipelineNotFoundException](err) || errs.IsA[*awstypes.PipelineDeletedException](err) {
		return diags
	}
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting DataPipeline Pipeline (%s): %s", d.Id(), err)
	}

	_, err = tfresource.RetryUntilNotFound(ctx, 10*time.Minute, func(ctx context.Context) (any, error) {
		return findPipelineByID(ctx, conn, d.Id())
	})
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for DataPipeline Pipeline (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func findPipelineByID(ctx context.Context, conn *datapipeline.Client, id string) (*awstypes.PipelineDescription, error) {
	input := datapipeline.DescribePipelinesInput{
		PipelineIds: []string{id},
	}

	return findPipeline(ctx, conn, &input)
}

func findPipelines(ctx context.Context, conn *datapipeline.Client, input *datapipeline.DescribePipelinesInput) ([]awstypes.PipelineDescription, error) {
	output, err := conn.DescribePipelines(ctx, input)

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

	return output.PipelineDescriptionList, nil
}

func findPipeline(ctx context.Context, conn *datapipeline.Client, input *datapipeline.DescribePipelinesInput) (*awstypes.PipelineDescription, error) {
	output, err := findPipelines(ctx, conn, input)

	if err != nil {
		return nil, err
	}

	return tfresource.AssertSingleValueResult(output)
}
