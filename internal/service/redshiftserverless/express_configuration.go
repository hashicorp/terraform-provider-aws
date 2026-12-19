// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package redshiftserverless

import (
	"context"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/redshiftserverless"
	awstypes "github.com/aws/aws-sdk-go-v2/service/redshiftserverless/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Singleton: one express configuration per account/region (express-default)
// @FrameworkResource("aws_redshiftserverless_express_configuration", name="Express Configuration")
// @SingletonIdentity(identityDuplicateAttributes="id")
// @Testing(checkDestroyNoop=true)
// @Testing(preCheck="testAccPreCheck")
// @Testing(generator=false)
// @Testing(hasNoPreExistingResource=true)
func newExpressConfigurationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &expressConfigurationResource{}

	r.SetDefaultCreateTimeout(10 * time.Minute)
	r.SetDefaultUpdateTimeout(10 * time.Minute)
	r.SetDefaultDeleteTimeout(10 * time.Minute)

	return r, nil
}

const (
	ResNameExpressConfiguration = "Express Configuration"
)

type expressConfigurationResource struct {
	framework.ResourceWithModel[expressConfigurationResourceModel]
	framework.WithImportByIdentity
	framework.WithTimeouts
}

func (r *expressConfigurationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			"db_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrEndpoint: schema.ListAttribute{
				CustomType: fwtypes.NewListNestedObjectTypeOf[endpointModel](ctx),
				Computed:   true,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrID: framework.IDAttributeDeprecatedWithAlternate(path.Root(names.AttrRegion)),
			names.AttrMaxCapacity: schema.Int64Attribute{
				Optional: true,
				Computed: true,
			},
			"workgroup_name": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
		Blocks: map[string]schema.Block{
			"config_parameter": schema.SetNestedBlock{
				CustomType: fwtypes.NewSetNestedObjectTypeOf[configParameterModel](ctx),
				NestedObject: schema.NestedBlockObject{
					CustomType: fwtypes.NewObjectTypeOf[configParameterModel](ctx),
					Attributes: map[string]schema.Attribute{
						"parameter_key": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(0, 255),
							},
						},
						"parameter_value": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(0, 15000),
							},
						},
					},
				},
			},
			names.AttrLoggingConfiguration: schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[loggingConfigurationModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"log_destination_type": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								enum.FrameworkValidate[awstypes.LogDestinationType](),
							},
						},
						"log_exports": schema.SetAttribute{
							CustomType: fwtypes.SetOfStringType,
							Optional:   true,
							Computed:   true,
							Validators: []validator.Set{
								setvalidator.SizeAtMost(16),
								setvalidator.ValueStringsAre(
									enum.FrameworkValidate[awstypes.LogExport](),
								),
							},
						},
						"s3_table_action": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								enum.FrameworkValidate[awstypes.S3TableAction](),
							},
						},
						"s3_table_granularity": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								enum.FrameworkValidate[awstypes.ExpressS3TableGranularity](),
							},
						},
						"s3_table_kms_key_id": schema.StringAttribute{
							Optional: true,
						},
						"s3_table_names": schema.SetAttribute{
							CustomType: fwtypes.SetOfStringType,
							Optional:   true,
							Validators: []validator.Set{
								setvalidator.SizeAtMost(256),
								setvalidator.ValueStringsAre(
									stringvalidator.LengthBetween(1, 128),
									lazystringvalidator.RegexMatches(`^(all|sys_[a-z0-9_]+)$`, `must be "all" or a system table name beginning with "sys_"`),
								),
							},
						},
						"s3_table_publish_status": schema.ListAttribute{
							CustomType: fwtypes.NewListNestedObjectTypeOf[s3TablePublishStatusModel](ctx),
							Computed:   true,
						},
					},
				},
			},
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *expressConfigurationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().RedshiftServerlessClient(ctx)

	var plan expressConfigurationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	var input redshiftserverless.UpdateExpressConfigurationInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	// Attribute-less call materializes the singleton (no Create API; adopt with update).
	createTimeout := r.CreateTimeout(ctx, plan.Timeouts)
	if err := putExpressConfiguration(ctx, conn, &redshiftserverless.UpdateExpressConfigurationInput{}, createTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	if err := applyExpressConfigurationAttributes(ctx, conn, &input, &plan, nil, createTimeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	out, err := findExpressConfiguration(ctx, conn)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, out, &plan))
	if resp.Diagnostics.HasError() {
		return
	}
	plan.ID = flex.StringValueToFramework(ctx, r.Meta().Region(ctx))

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *expressConfigurationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().RedshiftServerlessClient(ctx)

	var state expressConfigurationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := findExpressConfiguration(ctx, conn)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *expressConfigurationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().RedshiftServerlessClient(ctx)

	var plan, state expressConfigurationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	var input redshiftserverless.UpdateExpressConfigurationInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, flex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	if err := applyExpressConfigurationAttributes(ctx, conn, &input, &plan, &state, r.UpdateTimeout(ctx, plan.Timeouts)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}

	out, err := findExpressConfiguration(ctx, conn)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err)
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, out, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *expressConfigurationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().RedshiftServerlessClient(ctx)

	var state expressConfigurationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	// No delete API; "delete" resets the singleton to service defaults
	resets := []redshiftserverless.UpdateExpressConfigurationInput{
		{ConfigParameters: expressConfigurationDefaultConfigParameters()},
		{MaxCapacity: aws.Int32(-1)},
		{LoggingConfiguration: &awstypes.LoggingConfiguration{LogExports: []awstypes.LogExport{}}},
		{LoggingConfiguration: &awstypes.LoggingConfiguration{
			LogDestinationType: awstypes.LogDestinationTypeS3table,
			S3TableAction:      awstypes.S3TableActionDisable,
		}},
	}

	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	for i := range resets {
		if err := putExpressConfiguration(ctx, conn, &resets[i], deleteTimeout); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err)
			return
		}
	}
}

func (r *expressConfigurationResource) flatten(ctx context.Context, expressConfiguration *awstypes.ExpressConfiguration, data *expressConfigurationResourceModel) (diags diag.Diagnostics) {
	// Snapshot the managed config-parameter keys and the write-only logging inputs
	// before Flatten overwrites them; both are re-applied afterward.
	managedKeys, d := configParameterKeys(ctx, data.ConfigParameters)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	priorLogging, d := data.LoggingConfiguration.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	diags.Append(flex.Flatten(ctx, expressConfiguration, data)...)
	if diags.HasError() {
		return diags
	}

	// The API returns all config parameters with server defaults; keep only the keys
	// Terraform manages so the defaults don't show as a perpetual diff
	if len(managedKeys) == 0 {
		data.ConfigParameters = fwtypes.NewSetNestedObjectValueOfNull[configParameterModel](ctx)
	} else {
		all, d := data.ConfigParameters.ToSlice(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return diags
		}

		managed := make([]*configParameterModel, 0, len(managedKeys))
		for _, p := range all {
			if _, ok := managedKeys[p.ParameterKey.ValueString()]; ok {
				managed = append(managed, p)
			}
		}

		data.ConfigParameters, d = fwtypes.NewSetNestedObjectValueOfSlice(ctx, managed, nil)
		diags.Append(d...)
		if diags.HasError() {
			return diags
		}
	}

	// The write-only logging inputs aren't returned by the API, so Flatten nulls
	// them; restore them from prior state to avoid a perpetual diff.
	if priorLogging != nil {
		current, d := data.LoggingConfiguration.ToPtr(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return diags
		}

		if current != nil {
			current.LogDestinationType = priorLogging.LogDestinationType
			current.S3TableAction = priorLogging.S3TableAction
			current.S3TableGranularity = priorLogging.S3TableGranularity
			current.S3TableKMSKeyID = priorLogging.S3TableKMSKeyID
			current.S3TableNames = priorLogging.S3TableNames

			data.LoggingConfiguration, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, current)
			diags.Append(d...)
		}
	} else {
		// The service always returns a logging configuration; keep it out of state
		// when the block wasn't configured to avoid a phantom block diff.
		data.LoggingConfiguration = fwtypes.NewListNestedObjectValueOfNull[loggingConfigurationModel](ctx)
	}

	return diags
}

// configParameterKeys returns the set of parameter keys present in params, used
// to keep server-filled defaults out of state.
func configParameterKeys(ctx context.Context, params fwtypes.SetNestedObjectValueOf[configParameterModel]) (map[string]struct{}, diag.Diagnostics) {
	var diags diag.Diagnostics
	keys := make(map[string]struct{})
	if params.IsNull() || params.IsUnknown() {
		return keys, diags
	}

	slice, d := params.ToSlice(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return keys, diags
	}

	for _, p := range slice {
		keys[p.ParameterKey.ValueString()] = struct{}{}
	}

	return keys, diags
}

func findExpressConfiguration(ctx context.Context, conn *redshiftserverless.Client) (*awstypes.ExpressConfiguration, error) {
	// express-default is a per-account/region singleton; the API takes no input.
	input := redshiftserverless.GetExpressConfigurationInput{}

	out, err := conn.GetExpressConfiguration(ctx, &input)
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil || out.ExpressConfiguration == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return out.ExpressConfiguration, nil
}

// putExpressConfiguration sends one UpdateExpressConfiguration, retrying
// ConflictException until timeout
func putExpressConfiguration(ctx context.Context, conn *redshiftserverless.Client, input *redshiftserverless.UpdateExpressConfigurationInput, timeout time.Duration) error {
	_, err := tfresource.RetryWhenIsA[*redshiftserverless.UpdateExpressConfigurationOutput, *awstypes.ConflictException](ctx, timeout, func(ctx context.Context) (*redshiftserverless.UpdateExpressConfigurationOutput, error) {
		return conn.UpdateExpressConfiguration(ctx, input)
	})
	return err
}

// applyExpressConfigurationAttributes sends one UpdateExpressConfiguration per changed
// attribute (service rejects multi-attribute changes in a single call).
// prior == nil sends every attribute (create);
// a non-nil prior sends only those that differ (update).
func applyExpressConfigurationAttributes(ctx context.Context, conn *redshiftserverless.Client, input *redshiftserverless.UpdateExpressConfigurationInput, plan, prior *expressConfigurationResourceModel, timeout time.Duration) error {
	if len(input.ConfigParameters) > 0 && (prior == nil || !plan.ConfigParameters.Equal(prior.ConfigParameters)) {
		if err := putExpressConfiguration(ctx, conn, &redshiftserverless.UpdateExpressConfigurationInput{
			ConfigParameters: input.ConfigParameters,
		}, timeout); err != nil {
			return err
		}
	}

	if input.MaxCapacity != nil && (prior == nil || !plan.MaxCapacity.Equal(prior.MaxCapacity)) {
		if err := putExpressConfiguration(ctx, conn, &redshiftserverless.UpdateExpressConfigurationInput{
			MaxCapacity: input.MaxCapacity,
		}, timeout); err != nil {
			return err
		}
	}

	if lc := input.LoggingConfiguration; lc != nil && (prior == nil || !plan.LoggingConfiguration.Equal(prior.LoggingConfiguration)) {
		if lc.LogExports != nil {
			if err := putExpressConfiguration(ctx, conn, &redshiftserverless.UpdateExpressConfigurationInput{
				LoggingConfiguration: &awstypes.LoggingConfiguration{LogExports: lc.LogExports},
			}, timeout); err != nil {
				return err
			}
		}

		// S3 Tables publishing requires LogDestinationType: s3table. Re-sending the
		// plan's S3 values is idempotent, so a single changed-block check suffices.
		if lc.LogDestinationType == awstypes.LogDestinationTypeS3table || lc.S3TableAction != "" || len(lc.S3TableNames) > 0 || lc.S3TableKmsKeyId != nil || lc.S3TableGranularity != "" {
			if err := putExpressConfiguration(ctx, conn, &redshiftserverless.UpdateExpressConfigurationInput{
				LoggingConfiguration: &awstypes.LoggingConfiguration{
					LogDestinationType: lc.LogDestinationType,
					S3TableAction:      lc.S3TableAction,
					S3TableNames:       lc.S3TableNames,
					S3TableKmsKeyId:    lc.S3TableKmsKeyId,
					S3TableGranularity: lc.S3TableGranularity,
				},
			}, timeout); err != nil {
				return err
			}
		}
	}

	return nil
}

// expressConfigurationDefaultConfigParameters returns the service-default config
// parameters Delete uses to reset the singleton (-1 unsets query-monitor rules).
func expressConfigurationDefaultConfigParameters() []awstypes.ConfigParameter {
	defaults := map[string]string{
		"datestyle":                        "ISO, MDY",
		"enable_case_sensitive_identifier": "false",
		"enable_user_activity_logging":     "true",
		"query_group":                      "default",
		"search_path":                      "$user, public",
		"use_fips_ssl":                     "false",
		"max_query_execution_time":         "14400",
		"max_io_skew":                      "-1",
		"max_join_row_count":               "-1",
		"max_nested_loop_join_row_count":   "-1",
		"max_query_blocks_read":            "-1",
		"max_query_queue_time":             "-1",
		"max_query_temp_blocks_to_disk":    "-1",
		"max_return_row_count":             "-1",
		"max_scan_row_count":               "-1",
	}

	out := make([]awstypes.ConfigParameter, 0, len(defaults))
	for k, v := range defaults {
		out = append(out, awstypes.ConfigParameter{
			ParameterKey:   aws.String(k),
			ParameterValue: aws.String(v),
		})
	}
	return out
}

type expressConfigurationResourceModel struct {
	framework.WithRegionModel
	ConfigParameters     fwtypes.SetNestedObjectValueOf[configParameterModel]       `tfsdk:"config_parameter"`
	DBName               types.String                                               `tfsdk:"db_name"`
	ID                   types.String                                               `tfsdk:"id" autoflex:"-"`
	Endpoint             fwtypes.ListNestedObjectValueOf[endpointModel]             `tfsdk:"endpoint"`
	LoggingConfiguration fwtypes.ListNestedObjectValueOf[loggingConfigurationModel] `tfsdk:"logging_configuration"`
	MaxCapacity          types.Int64                                                `tfsdk:"max_capacity"`
	WorkgroupARN         types.String                                               `tfsdk:"arn"`
	WorkgroupName        types.String                                               `tfsdk:"workgroup_name"`
	Timeouts             timeouts.Value                                             `tfsdk:"timeouts"`
}

type configParameterModel struct {
	ParameterKey   types.String `tfsdk:"parameter_key"`
	ParameterValue types.String `tfsdk:"parameter_value"`
}

type endpointModel struct {
	Address types.String `tfsdk:"address"`
	Port    types.Int64  `tfsdk:"port"`
}

// loggingConfigurationModel covers both SDK shapes: input LoggingConfiguration (expand)
// and output LoggingConfigurationStatus (flatten). The S3 Table* inputs are write-only
// (expand only); S3TablePublishStatus is read-only (flatten only).
type loggingConfigurationModel struct {
	LogExports           fwtypes.SetOfString                                        `tfsdk:"log_exports"`
	LogDestinationType   types.String                                               `tfsdk:"log_destination_type"`
	S3TableAction        types.String                                               `tfsdk:"s3_table_action"`
	S3TableGranularity   types.String                                               `tfsdk:"s3_table_granularity"`
	S3TableKMSKeyID      types.String                                               `tfsdk:"s3_table_kms_key_id"`
	S3TableNames         fwtypes.SetOfString                                        `tfsdk:"s3_table_names"`
	S3TablePublishStatus fwtypes.ListNestedObjectValueOf[s3TablePublishStatusModel] `tfsdk:"s3_table_publish_status"`
}

type s3TablePublishStatusModel struct {
	S3Tables           fwtypes.SetOfString `tfsdk:"s3_tables"`
	S3TableNamespace   types.String        `tfsdk:"s3_table_namespace"`
	EnabledAll         types.Bool          `tfsdk:"enabled_all"`
	LastIngestionTimes fwtypes.MapOfString `tfsdk:"last_ingestion_times"`
}
