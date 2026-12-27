// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mwaa

import (
	"context"

	awstypes "github.com/aws/aws-sdk-go-v2/service/mwaa/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkDataSource("aws_mwaa_environment", name="Environment")
// @Tags
func newEnvironmentDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &environmentDataSource{}, nil
}

type environmentDataSource struct {
	framework.DataSourceWithModel[environmentDataSourceModel]
}

func (d *environmentDataSource) Schema(ctx context.Context, request datasource.SchemaRequest, response *datasource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"airflow_configuration_options": schema.MapAttribute{
				CustomType:  fwtypes.MapOfStringType,
				ElementType: types.StringType,
				Computed:    true,
				Sensitive:   true,
			},
			"airflow_version": schema.StringAttribute{
				Computed: true,
			},
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			"dag_s3_path": schema.StringAttribute{
				Computed: true,
			},
			"database_vpc_endpoint_service": schema.StringAttribute{
				Computed: true,
			},
			"endpoint_management": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.EndpointManagement](),
				Computed:   true,
			},
			"environment_class": schema.StringAttribute{
				Computed: true,
			},
			names.AttrExecutionRoleARN: schema.StringAttribute{
				Computed: true,
			},
			names.AttrKMSKey: schema.StringAttribute{
				Computed: true,
			},
			"last_updated":                 framework.DataSourceComputedListOfObjectAttribute[environmentLastUpdateModel](ctx),
			names.AttrLoggingConfiguration: framework.DataSourceComputedListOfObjectAttribute[environmentLoggingConfigurationModel](ctx),
			"max_webservers": schema.Int32Attribute{
				Computed: true,
			},
			"max_workers": schema.Int32Attribute{
				Computed: true,
			},
			"min_webservers": schema.Int32Attribute{
				Computed: true,
			},
			"min_workers": schema.Int32Attribute{
				Computed: true,
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
			},
			names.AttrNetworkConfiguration: framework.DataSourceComputedListOfObjectAttribute[environmentNetworkConfigurationModel](ctx),
			"plugins_s3_object_version": schema.StringAttribute{
				Computed: true,
			},
			"plugins_s3_path": schema.StringAttribute{
				Computed: true,
			},
			"requirements_s3_object_version": schema.StringAttribute{
				Computed: true,
			},
			"requirements_s3_path": schema.StringAttribute{
				Computed: true,
			},
			"schedulers": schema.Int32Attribute{
				Computed: true,
			},
			names.AttrServiceRoleARN: schema.StringAttribute{
				Computed: true,
			},
			"source_bucket_arn": schema.StringAttribute{
				Computed: true,
			},
			"startup_script_s3_object_version": schema.StringAttribute{
				Computed: true,
			},
			"startup_script_s3_path": schema.StringAttribute{
				Computed: true,
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.EnvironmentStatus](),
				Computed:   true,
			},
			names.AttrTags: tftags.TagsAttributeComputedOnly(),
			"webserver_access_mode": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.WebserverAccessMode](),
				Computed:   true,
			},
			"webserver_url": schema.StringAttribute{
				Computed: true,
			},
			"webserver_vpc_endpoint_service": schema.StringAttribute{
				Computed: true,
			},
			"weekly_maintenance_window_start": schema.StringAttribute{
				Computed: true,
			},
			"worker_replacement_strategy": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.WorkerReplacementStrategy](),
				Computed:   true,
			},
		},
	}
}

func (d *environmentDataSource) Read(ctx context.Context, request datasource.ReadRequest, response *datasource.ReadResponse) {
	var data environmentDataSourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Config.Get(ctx, &data))
	if response.Diagnostics.HasError() {
		return
	}

	conn := d.Meta().MWAAClient(ctx)

	name := data.Name.ValueString()
	environment, err := findEnvironmentByName(ctx, conn, name)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, name)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Flatten(ctx, environment, &data), smerr.ID, name)
	if response.Diagnostics.HasError() {
		return
	}

	// As in the resource, worker_replacement_strategy is a top-level attribute.
	if v := environment.LastUpdate; v != nil && v.WorkerReplacementStrategy != "" {
		data.WorkerReplacementStrategy = fwtypes.StringEnumValue(v.WorkerReplacementStrategy)
	}

	setTagsOut(ctx, environment.Tags)

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &data), smerr.ID, name)
}

type environmentDataSourceModel struct {
	framework.WithRegionModel
	AirflowConfigurationOptions  fwtypes.MapOfString                                                   `tfsdk:"airflow_configuration_options"`
	AirflowVersion               types.String                                                          `tfsdk:"airflow_version"`
	ARN                          types.String                                                          `tfsdk:"arn"`
	CreatedAt                    timetypes.RFC3339                                                     `tfsdk:"created_at"`
	DagS3Path                    types.String                                                          `tfsdk:"dag_s3_path"`
	DatabaseVPCEndpointService   types.String                                                          `tfsdk:"database_vpc_endpoint_service"`
	EndpointManagement           fwtypes.StringEnum[awstypes.EndpointManagement]                       `tfsdk:"endpoint_management"`
	EnvironmentClass             types.String                                                          `tfsdk:"environment_class"`
	ExecutionRoleARN             types.String                                                          `tfsdk:"execution_role_arn"`
	KMSKey                       types.String                                                          `tfsdk:"kms_key"`
	LastUpdate                   fwtypes.ListNestedObjectValueOf[environmentLastUpdateModel]           `tfsdk:"last_updated"`
	LoggingConfiguration         fwtypes.ListNestedObjectValueOf[environmentLoggingConfigurationModel] `tfsdk:"logging_configuration"`
	MaxWebservers                types.Int32                                                           `tfsdk:"max_webservers"`
	MaxWorkers                   types.Int32                                                           `tfsdk:"max_workers"`
	MinWebservers                types.Int32                                                           `tfsdk:"min_webservers"`
	MinWorkers                   types.Int32                                                           `tfsdk:"min_workers"`
	Name                         types.String                                                          `tfsdk:"name"`
	NetworkConfiguration         fwtypes.ListNestedObjectValueOf[environmentNetworkConfigurationModel] `tfsdk:"network_configuration"`
	PluginsS3ObjectVersion       types.String                                                          `tfsdk:"plugins_s3_object_version"`
	PluginsS3Path                types.String                                                          `tfsdk:"plugins_s3_path"`
	RequirementsS3ObjectVersion  types.String                                                          `tfsdk:"requirements_s3_object_version"`
	RequirementsS3Path           types.String                                                          `tfsdk:"requirements_s3_path"`
	Schedulers                   types.Int32                                                           `tfsdk:"schedulers"`
	ServiceRoleARN               types.String                                                          `tfsdk:"service_role_arn"`
	SourceBucketARN              types.String                                                          `tfsdk:"source_bucket_arn"`
	StartupScriptS3ObjectVersion types.String                                                          `tfsdk:"startup_script_s3_object_version"`
	StartupScriptS3Path          types.String                                                          `tfsdk:"startup_script_s3_path"`
	Status                       fwtypes.StringEnum[awstypes.EnvironmentStatus]                        `tfsdk:"status"`
	Tags                         tftags.Map                                                            `tfsdk:"tags"`
	WebserverAccessMode          fwtypes.StringEnum[awstypes.WebserverAccessMode]                      `tfsdk:"webserver_access_mode"`
	WebserverURL                 types.String                                                          `tfsdk:"webserver_url"`
	WebserverVPCEndpointService  types.String                                                          `tfsdk:"webserver_vpc_endpoint_service"`
	WeeklyMaintenanceWindowStart types.String                                                          `tfsdk:"weekly_maintenance_window_start"`
	WorkerReplacementStrategy    fwtypes.StringEnum[awstypes.WorkerReplacementStrategy]                `tfsdk:"worker_replacement_strategy" autoflex:"-"`
}

type environmentLastUpdateModel struct {
	CreatedAt timetypes.RFC3339                                            `tfsdk:"created_at"`
	Error     fwtypes.ListNestedObjectValueOf[environmentUpdateErrorModel] `tfsdk:"error"`
	Status    fwtypes.StringEnum[awstypes.UpdateStatus]                    `tfsdk:"status"`
}

type environmentUpdateErrorModel struct {
	ErrorCode    types.String `tfsdk:"error_code"`
	ErrorMessage types.String `tfsdk:"error_message"`
}

type environmentLoggingConfigurationModel struct {
	DagProcessingLogs fwtypes.ListNestedObjectValueOf[environmentModuleLoggingConfigurationModel] `tfsdk:"dag_processing_logs"`
	SchedulerLogs     fwtypes.ListNestedObjectValueOf[environmentModuleLoggingConfigurationModel] `tfsdk:"scheduler_logs"`
	TaskLogs          fwtypes.ListNestedObjectValueOf[environmentModuleLoggingConfigurationModel] `tfsdk:"task_logs"`
	WebserverLogs     fwtypes.ListNestedObjectValueOf[environmentModuleLoggingConfigurationModel] `tfsdk:"webserver_logs"`
	WorkerLogs        fwtypes.ListNestedObjectValueOf[environmentModuleLoggingConfigurationModel] `tfsdk:"worker_logs"`
}

type environmentModuleLoggingConfigurationModel struct {
	CloudWatchLogGroupARN types.String                              `tfsdk:"cloud_watch_log_group_arn"`
	Enabled               types.Bool                                `tfsdk:"enabled"`
	LogLevel              fwtypes.StringEnum[awstypes.LoggingLevel] `tfsdk:"log_level"`
}

type environmentNetworkConfigurationModel struct {
	SecurityGroupIDs fwtypes.SetOfString `tfsdk:"security_group_ids"`
	SubnetIDs        fwtypes.SetOfString `tfsdk:"subnet_ids"`
}
