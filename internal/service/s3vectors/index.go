// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package s3vectors

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3vectors"
	awstypes "github.com/aws/aws-sdk-go-v2/service/s3vectors/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_s3vectors_index", name="Index")
// @ArnIdentity("index_arn")
// @Tags(identifierAttribute="index_arn")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/s3vectors/types;awstypes;awstypes.Index")
// @Testing(hasNoPreExistingResource=true)
func newIndexResource(context.Context) (resource.ResourceWithConfigure, error) {
	r := &indexResource{}

	r.SetDefaultUpdateTimeout(30 * time.Minute)

	return r, nil
}

type indexResource struct {
	framework.ResourceWithModel[indexResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *indexResource) Schema(ctx context.Context, request resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrCreationTime: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"data_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DataType](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"dimension": schema.Int32Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.RequiresReplace(),
				},
			},
			"distance_metric": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DistanceMetric](),
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrEncryptionConfiguration: framework.ResourceOptionalComputedForceNewSingleNestedObjectAttribute[indexEncryptionConfigurationModel](ctx),
			"index_arn": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"index_mode": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.IndexMode](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"index_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			"vector_bucket_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"metadata_configuration": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[indexMetadataConfigurationModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"non_filterable_metadata_keys": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							PlanModifiers: []planmodifier.Set{
								setplanmodifier.RequiresReplace(),
							},
							Validators: []validator.Set{
								setvalidator.SizeBetween(1, 10),
							},
						},
					},
					Blocks: map[string]schema.Block{
						"text_search_configuration": schema.SetNestedBlock{
							CustomType: fwtypes.NewSetNestedObjectTypeOf[indexTextSearchConfigurationModel](ctx),
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"language": schema.StringAttribute{
										CustomType: fwtypes.StringEnumType[awstypes.LanguageCode](),
										Optional:   true,
									},
									"metadata_key": schema.StringAttribute{
										Required: true,
										Validators: []validator.String{
											stringvalidator.LengthBetween(1, 63),
										},
									},
									names.AttrStatus: schema.StringAttribute{
										CustomType: fwtypes.StringEnumType[awstypes.AnalyzerStatus](),
										Computed:   true,
									},
								},
							},
						},
					},
				},
			},
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Update: true,
			}),
		},
	}
}

func (r *indexResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data indexResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().S3VectorsClient(ctx)

	vectorBucketName, indexName := fwflex.StringValueFromFramework(ctx, data.VectorBucketName), fwflex.StringValueFromFramework(ctx, data.IndexName)
	var input s3vectors.CreateIndexInput
	response.Diagnostics.Append(fwflex.Expand(ctx, data, &input)...)
	if response.Diagnostics.HasError() {
		return
	}

	// Additional fields.
	input.Tags = getTagsIn(ctx)

	_, err := conn.CreateIndex(ctx, &input)

	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("creating S3 Vectors Index (%s)", indexName), err.Error())

		return
	}

	output, err := findIndexByTwoPartKey(ctx, conn, vectorBucketName, indexName)

	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading S3 Vectors Index (%s)", indexName), err.Error())

		return
	}

	arn := aws.ToString(output.IndexArn)

	// CreateIndex has no index mode parameter. The index inherits its vector bucket's default mode.
	if indexMode := data.IndexMode.ValueEnum(); indexMode != "" && indexMode != output.IndexMode {
		if err := updateIndexMode(ctx, conn, arn, indexMode); err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("updating S3 Vectors Index (%s) mode", arn), err.Error())

			return
		}

		output, err = findIndexByARN(ctx, conn, arn)

		if err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("reading S3 Vectors Index (%s)", arn), err.Error())

			return
		}
	}

	// Set values for unknowns.
	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &data)...)
}

func (r *indexResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data indexResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().S3VectorsClient(ctx)

	arn := fwflex.StringValueFromFramework(ctx, data.IndexARN)
	output, err := findIndexByARN(ctx, conn, arn)

	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)

		return
	}

	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading S3 Vectors Index (%s)", arn), err.Error())

		return
	}

	// Set attributes for import.
	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &data)...)
}

func (r *indexResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var new, old indexResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &new)...)
	response.Diagnostics.Append(request.State.Get(ctx, &old)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().S3VectorsClient(ctx)

	arn := fwflex.StringValueFromFramework(ctx, new.IndexARN)

	oldTextSearch, diags := textSearchConfigurations(ctx, old.MetadataConfiguration)
	response.Diagnostics.Append(diags...)
	newTextSearch, diags := textSearchConfigurations(ctx, new.MetadataConfiguration)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() {
		return
	}

	var add []awstypes.TextSearchConfiguration
	var del []awstypes.TextSearchConfigurationKey
	for key, n := range newTextSearch {
		if o, ok := oldTextSearch[key]; ok {
			if o.Language.Equal(n.Language) {
				continue
			}
			// A configuration can't be modified in place, so it is deleted and added back.
			del = append(del, awstypes.TextSearchConfigurationKey{MetadataKey: aws.String(key)})
		}
		add = append(add, awstypes.TextSearchConfiguration{
			Language:    n.Language.ValueEnum(),
			MetadataKey: aws.String(key),
		})
	}
	for key := range oldTextSearch {
		if _, ok := newTextSearch[key]; !ok {
			del = append(del, awstypes.TextSearchConfigurationKey{MetadataKey: aws.String(key)})
		}
	}

	indexMode := new.IndexMode.ValueEnum()
	updateMode := !new.IndexMode.IsUnknown() && indexMode != "" && !new.IndexMode.Equal(old.IndexMode)

	// Text search configurations can only be changed on an ENHANCED index, so switch to ENHANCED first
	// and to CLASSIC last.
	if updateMode && indexMode == awstypes.IndexModeEnhanced {
		if err := updateIndexMode(ctx, conn, arn, indexMode); err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("updating S3 Vectors Index (%s) mode", arn), err.Error())

			return
		}
	}

	// UpdateMetadataConfiguration accepts either additions or deletions, not both.
	timeout := r.UpdateTimeout(ctx, new.Timeouts)
	if len(del) > 0 {
		input := s3vectors.UpdateMetadataConfigurationInput{
			Delete: &awstypes.MetadataConfigurationDelete{
				TextSearchConfigurations: del,
			},
			IndexArn: aws.String(arn),
		}
		if err := updateMetadataConfiguration(ctx, conn, &input, timeout); err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("deleting S3 Vectors Index (%s) text search configurations", arn), err.Error())

			return
		}
	}

	if len(add) > 0 {
		input := s3vectors.UpdateMetadataConfigurationInput{
			Add: &awstypes.MetadataConfigurationAdd{
				TextSearchConfigurations: add,
			},
			IndexArn: aws.String(arn),
		}
		if err := updateMetadataConfiguration(ctx, conn, &input, timeout); err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("adding S3 Vectors Index (%s) text search configurations", arn), err.Error())

			return
		}
	}

	if updateMode && indexMode != awstypes.IndexModeEnhanced {
		if err := updateIndexMode(ctx, conn, arn, indexMode); err != nil {
			response.Diagnostics.AddError(fmt.Sprintf("updating S3 Vectors Index (%s) mode", arn), err.Error())

			return
		}
	}

	// Always refresh: computed values in set elements can't be carried over from state.
	// Text search backfill is asynchronous and can take a long time, so status isn't waited on.
	output, err := findIndexByARN(ctx, conn, arn)

	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("reading S3 Vectors Index (%s)", arn), err.Error())

		return
	}

	response.Diagnostics.Append(fwflex.Flatten(ctx, output, &new)...)
	if response.Diagnostics.HasError() {
		return
	}

	response.Diagnostics.Append(response.State.Set(ctx, &new)...)
}

// ModifyPlan marks text search configuration statuses unknown on update. Status is carried over from
// state for unchanged set elements, but an asynchronous backfill can change it during apply.
func (r *indexResource) ModifyPlan(ctx context.Context, request resource.ModifyPlanRequest, response *resource.ModifyPlanResponse) {
	if request.State.Raw.IsNull() || request.Plan.Raw.IsNull() || request.Plan.Raw.Equal(request.State.Raw) {
		return
	}

	var plan indexResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	if response.Diagnostics.HasError() {
		return
	}

	metadataConfiguration, diags := plan.MetadataConfiguration.ToPtr(ctx)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() || metadataConfiguration == nil {
		return
	}

	configs, diags := metadataConfiguration.TextSearchConfigurations.ToSlice(ctx)
	response.Diagnostics.Append(diags...)
	if response.Diagnostics.HasError() || len(configs) == 0 {
		return
	}

	for _, c := range configs {
		c.Status = fwtypes.StringEnumUnknown[awstypes.AnalyzerStatus]()
	}
	metadataConfiguration.TextSearchConfigurations = fwtypes.NewSetNestedObjectValueOfSliceMust(ctx, configs)

	response.Diagnostics.Append(response.Plan.SetAttribute(ctx, path.Root("metadata_configuration"), fwtypes.NewListNestedObjectValueOfPtrMust(ctx, metadataConfiguration))...)
}

func (r *indexResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data indexResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().S3VectorsClient(ctx)

	arn := fwflex.StringValueFromFramework(ctx, data.IndexARN)
	err := deleteIndex(ctx, conn, arn)

	if err != nil {
		response.Diagnostics.AddError(fmt.Sprintf("deleting S3 Vectors Index (%s)", arn), err.Error())

		return
	}
}

func deleteIndex(ctx context.Context, conn *s3vectors.Client, arn string) error {
	input := s3vectors.DeleteIndexInput{
		IndexArn: aws.String(arn),
	}
	_, err := conn.DeleteIndex(ctx, &input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		err = nil
	}

	return err
}

// updateMetadataConfiguration retries while an earlier metadata configuration update, including its
// asynchronous text search backfill, is still in progress.
func updateMetadataConfiguration(ctx context.Context, conn *s3vectors.Client, input *s3vectors.UpdateMetadataConfigurationInput, timeout time.Duration) error {
	_, err := tfresource.RetryWhenIsA[*s3vectors.UpdateMetadataConfigurationOutput, *awstypes.ConflictException](ctx, timeout, func(ctx context.Context) (*s3vectors.UpdateMetadataConfigurationOutput, error) {
		return conn.UpdateMetadataConfiguration(ctx, input)
	})

	return err
}

func updateIndexMode(ctx context.Context, conn *s3vectors.Client, arn string, indexMode awstypes.IndexMode) error {
	input := s3vectors.UpdateIndexModeInput{
		IndexArn:  aws.String(arn),
		IndexMode: indexMode,
	}
	_, err := conn.UpdateIndexMode(ctx, &input)

	return err
}

// textSearchConfigurations returns the text search configurations in a metadata configuration, keyed by metadata key.
func textSearchConfigurations(ctx context.Context, v fwtypes.ListNestedObjectValueOf[indexMetadataConfigurationModel]) (map[string]*indexTextSearchConfigurationModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	metadataConfiguration, d := v.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || metadataConfiguration == nil {
		return nil, diags
	}

	configs, d := metadataConfiguration.TextSearchConfigurations.ToSlice(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	m := make(map[string]*indexTextSearchConfigurationModel, len(configs))
	for _, c := range configs {
		m[c.MetadataKey.ValueString()] = c
	}

	return m, diags
}

func findIndexByARN(ctx context.Context, conn *s3vectors.Client, arn string) (*awstypes.Index, error) {
	input := s3vectors.GetIndexInput{
		IndexArn: aws.String(arn),
	}

	return findIndex(ctx, conn, &input)
}

func findIndexByTwoPartKey(ctx context.Context, conn *s3vectors.Client, vectorBucketName, indexName string) (*awstypes.Index, error) {
	input := s3vectors.GetIndexInput{
		IndexName:        aws.String(indexName),
		VectorBucketName: aws.String(vectorBucketName),
	}

	return findIndex(ctx, conn, &input)
}

func findIndex(ctx context.Context, conn *s3vectors.Client, input *s3vectors.GetIndexInput) (*awstypes.Index, error) {
	output, err := conn.GetIndex(ctx, input)

	if errs.IsA[*awstypes.NotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.Index == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.Index, nil
}

type indexResourceModel struct {
	framework.WithRegionModel
	CreationTime            timetypes.RFC3339                                                  `tfsdk:"creation_time"`
	DataType                fwtypes.StringEnum[awstypes.DataType]                              `tfsdk:"data_type"`
	Dimension               types.Int32                                                        `tfsdk:"dimension"`
	DistanceMetric          fwtypes.StringEnum[awstypes.DistanceMetric]                        `tfsdk:"distance_metric"`
	EncryptionConfiguration fwtypes.ListNestedObjectValueOf[indexEncryptionConfigurationModel] `tfsdk:"encryption_configuration"`
	IndexARN                types.String                                                       `tfsdk:"index_arn"`
	IndexMode               fwtypes.StringEnum[awstypes.IndexMode]                             `tfsdk:"index_mode"`
	IndexName               types.String                                                       `tfsdk:"index_name"`
	MetadataConfiguration   fwtypes.ListNestedObjectValueOf[indexMetadataConfigurationModel]   `tfsdk:"metadata_configuration"`
	Tags                    tftags.Map                                                         `tfsdk:"tags"`
	TagsAll                 tftags.Map                                                         `tfsdk:"tags_all"`
	Timeouts                timeouts.Value                                                     `tfsdk:"timeouts"`
	VectorBucketName        types.String                                                       `tfsdk:"vector_bucket_name"`
}

type indexEncryptionConfigurationModel struct {
	KMSKeyARN fwtypes.ARN                          `tfsdk:"kms_key_arn"`
	SseType   fwtypes.StringEnum[awstypes.SseType] `tfsdk:"sse_type"`
}

type indexMetadataConfigurationModel struct {
	NonFilterableMetadataKeys fwtypes.SetOfString                                               `tfsdk:"non_filterable_metadata_keys" autoflex:",omitempty"`
	TextSearchConfigurations  fwtypes.SetNestedObjectValueOf[indexTextSearchConfigurationModel] `tfsdk:"text_search_configuration"`
}

type indexTextSearchConfigurationModel struct {
	Language    fwtypes.StringEnum[awstypes.LanguageCode]   `tfsdk:"language"`
	MetadataKey types.String                                `tfsdk:"metadata_key"`
	Status      fwtypes.StringEnum[awstypes.AnalyzerStatus] `tfsdk:"status"`
}
