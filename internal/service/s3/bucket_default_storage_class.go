// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package s3

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	awstypes "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_s3_bucket_default_storage_class", name="Bucket Default Storage Class")
// @IdentityAttribute("bucket")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/s3/types;awstypes;awstypes.DefaultStorageClassConfiguration")
// @Testing(importStateIdAttribute="bucket")
// @Testing(hasNoPreExistingResource=true)
func newBucketDefaultStorageClassResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	return &bucketDefaultStorageClassResource{}, nil
}

type bucketDefaultStorageClassResource struct {
	framework.ResourceWithModel[bucketDefaultStorageClassResourceModel]
	framework.WithImportByIdentity
}

type bucketDefaultStorageClassResourceModel struct {
	framework.WithRegionModel
	Bucket              types.String                                           `tfsdk:"bucket"`
	DefaultStorageClass fwtypes.StringEnum[awstypes.BucketDefaultStorageClass] `tfsdk:"default_storage_class"`
}

func (r *bucketDefaultStorageClassResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		names.AttrBucket: schema.StringAttribute{
			Required:      true,
			Validators:    []validator.String{stringvalidator.LengthBetween(3, 63)},
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		"default_storage_class": schema.StringAttribute{
			Required:   true,
			Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			CustomType: fwtypes.StringEnumType[awstypes.BucketDefaultStorageClass](),
		},
	}}
}

func (r *bucketDefaultStorageClassResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.apply(ctx, req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *bucketDefaultStorageClassResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.apply(ctx, req.Plan, &resp.State, &resp.Diagnostics)
}

func (r *bucketDefaultStorageClassResource) apply(ctx context.Context, plan tfsdk.Plan, state *tfsdk.State, diags *diag.Diagnostics) {
	var data bucketDefaultStorageClassResourceModel
	smerr.AddEnrich(ctx, diags, plan.Get(ctx, &data))
	if diags.HasError() {
		return
	}

	bucket := data.Bucket.ValueString()
	conn := r.Meta().S3Client(ctx)
	_, err := tfresource.RetryWhenAWSErrCodeEquals(ctx, bucketPropagationTimeout, func(ctx context.Context) (any, error) {
		return conn.PutBucketDefaultStorageClass(ctx, defaultStorageClassInput(bucket, data.DefaultStorageClass.ValueEnum()))
	}, errCodeNoSuchBucket)
	if err != nil {
		smerr.AddError(ctx, diags, err, smerr.ID, bucket)
		return
	}
	smerr.AddEnrich(ctx, diags, state.Set(ctx, &data))
}

func (r *bucketDefaultStorageClassResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data bucketDefaultStorageClassResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	bucket := data.Bucket.ValueString()
	config, err := findBucketDefaultStorageClass(ctx, r.Meta().S3Client(ctx), bucket)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, bucket)
		return
	}
	data.DefaultStorageClass = fwtypes.StringEnumValue(config.DefaultStorageClass)
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

func (r *bucketDefaultStorageClassResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data bucketDefaultStorageClassResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	// S3 has no delete operation for this setting. Restore the original bucket default.
	bucket := data.Bucket.ValueString()
	_, err := r.Meta().S3Client(ctx).PutBucketDefaultStorageClass(ctx, defaultStorageClassInput(bucket, awstypes.BucketDefaultStorageClassStandard))
	if err != nil && !tfawserr.ErrCodeEquals(err, errCodeNoSuchBucket) {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, bucket)
	}
}

func defaultStorageClassInput(bucket string, class awstypes.BucketDefaultStorageClass) *s3.PutBucketDefaultStorageClassInput {
	return &s3.PutBucketDefaultStorageClassInput{
		Bucket:                           aws.String(bucket),
		DefaultStorageClassConfiguration: &awstypes.DefaultStorageClassConfiguration{DefaultStorageClass: class},
	}
}

func findBucketDefaultStorageClass(ctx context.Context, conn *s3.Client, bucket string) (*awstypes.DefaultStorageClassConfiguration, error) {
	out, err := conn.GetBucketDefaultStorageClass(ctx, &s3.GetBucketDefaultStorageClassInput{Bucket: aws.String(bucket)})
	if tfawserr.ErrCodeEquals(err, errCodeNoSuchBucket) {
		return nil, &retry.NotFoundError{LastError: err}
	}
	if err != nil {
		return nil, smarterr.NewError(err)
	}
	if out == nil || out.DefaultStorageClassConfiguration == nil || out.DefaultStorageClassConfiguration.DefaultStorageClass == "" {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}
	return out.DefaultStorageClassConfiguration, nil
}
