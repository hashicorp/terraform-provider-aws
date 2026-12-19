// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package timestreaminfluxdb

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb"
	awstypes "github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int32planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_timestreaminfluxdb_db_cluster", name="DB Cluster")
// @Tags(identifierAttribute="arn")
// @IdentityAttribute("id")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb;timestreaminfluxdb.GetDbClusterOutput")
// @Testing(importIgnore="bucket;username;organization;password", plannableImportAction="Replace")
// @Testing(preIdentityVersion="v6.43.0")
func newDBClusterResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &dbClusterResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type dbClusterResource struct {
	framework.ResourceWithModel[dbClusterResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *dbClusterResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrAllocatedStorage: schema.Int64Attribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int64{
					int64validator.Between(20, 16384),
				},
				Description: `The amount of storage to allocate for your DB storage type in GiB (gibibytes).
					This field is forbidden for InfluxDB V3 clusters (when using an InfluxDB V3 db parameter group).`,
			},
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrBucket: schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(2, 64),
					lazystringvalidator.RegexMatches("^[^_][^\"]*$", ""),
				},
				Description: `Name of the initial InfluxDB bucket. All InfluxDB data is stored in a bucket.
					A bucket combines the concept of a database and a retention period (the duration of time
					that each data point persists). A bucket belongs to an organization. Along with organization,
					username, and password, this argument will be stored in the secret referred to by the
					influx_auth_parameters_secret_arn attribute. This field is forbidden for InfluxDB V3 clusters
					(when using an InfluxDB V3 db parameter group).`,
			},
			"db_instance_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DbInstanceType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The Timestream for InfluxDB DB instance type to run InfluxDB on.
					Required unless the restore block is configured, in which case it is inherited from the backup,
					or deployment_configuration defines the cluster topology, in which case each node group sets
					its own instance type.`,
			},
			"db_parameter_group_identifier": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIf(
						dbClusterDBParameterGroupIdentifierReplaceIf, "Replace db_parameter_group_identifier diff", "Replace db_parameter_group_identifier diff",
					),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(3, 64),
					lazystringvalidator.RegexMatches("^[a-zA-Z0-9]+$", ""),
				},
				Description: `The ID of the DB parameter group to assign to your DB cluster. 
					DB parameter groups specify how the database is configured. For example, DB parameter groups 
					can specify the limit for query concurrency.`,
			},
			"db_storage_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DbStorageType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The Timestream for InfluxDB DB storage type to read and write InfluxDB data. 
					You can choose between 3 different types of provisioned Influx IOPS included storage according 
					to your workloads requirements: Influx IO Included 3000 IOPS, Influx IO Included 12000 IOPS, 
					Influx IO Included 16000 IOPS.`,
			},
			"deployment_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ClusterDeploymentType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `Specifies the type of cluster to create. This field is forbidden for InfluxDB V3 clusters
					(when using an InfluxDB V3 db parameter group).`,
			},
			names.AttrEndpoint: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The endpoint used to connect to InfluxDB. The default InfluxDB port is 8086.`,
			},
			"engine_type": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The database engine type of the DB cluster.`,
			},
			"failover_mode": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.FailoverMode](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `Specifies the behavior of failure recovery when the primary node of the cluster
					fails.`,
			},
			names.AttrID: framework.IDAttribute(),
			"influx_auth_parameters_secret_arn": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The Amazon Resource Name (ARN) of the AWS Secrets Manager secret containing the 
					initial InfluxDB authorization parameters. For InfluxDB V2 clusters, the secret value is a JSON
					formatted key-value pair holding InfluxDB authorization values: organization, bucket,
					username, and password. For InfluxDB V3 clusters, the secret contains the InfluxDB admin token.`,
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(3, 40),
					lazystringvalidator.RegexMatches("^[a-zA-z][a-zA-Z0-9]*(-[a-zA-Z0-9]+)*$", ""),
				},
				Description: `The name that uniquely identifies the DB cluster when interacting with the 
					Amazon Timestream for InfluxDB API and CLI commands. This name will also be a 
					prefix included in the endpoint. DB cluster names must be unique per customer 
					and per region.`,
			},
			"network_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.NetworkType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `Specifies whether the networkType of the Timestream for InfluxDB cluster is 
					IPV4, which can communicate over IPv4 protocol only, or DUAL, which can communicate 
					over both IPv4 and IPv6 protocols.`,
			},
			"organization": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 64),
				},
				Description: `Name of the initial organization for the initial admin user in InfluxDB. An
					InfluxDB organization is a workspace for a group of users. Along with bucket, username,
					and password, this argument will be stored in the secret referred to by the
					influx_auth_parameters_secret_arn attribute. This field is forbidden for InfluxDB V3 clusters
					(when using an InfluxDB V3 db parameter group).`,
			},
			names.AttrPassword: schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(8, 64),
					lazystringvalidator.RegexMatches("^[a-zA-Z0-9]+$", ""),
				},
				Description: `Password of the initial admin user created in InfluxDB. This password will
					allow you to access the InfluxDB UI to perform various administrative tasks and
					also use the InfluxDB CLI to create an operator token. Along with bucket, username,
					and organization, this argument will be stored in the secret referred to by the
					influx_auth_parameters_secret_arn attribute. This field is forbidden for InfluxDB V3 clusters
					(when using an InfluxDB V3 db parameter group) as the AWS API rejects it.`,
			},
			names.AttrPort: schema.Int32Attribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Int32{
					int32planmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Int32{
					int32validator.Between(1024, 65535),
					int32validator.NoneOf(2375, 2376, 7788, 7789, 7790, 7791, 7792, 7793, 7794, 7795, 7796, 7797, 7798, 7799, 8090, 51678, 51679, 51680),
				},
				Description: `The port number on which InfluxDB accepts connections.`,
			},
			names.AttrPubliclyAccessible: schema.BoolAttribute{
				Optional: true,
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
					boolplanmodifier.UseStateForUnknown(),
				},
				Description: `Configures the Timestream for InfluxDB cluster with a public IP to facilitate access.`,
			},
			"reader_endpoint": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The endpoint used to connect to the Timestream for InfluxDB cluster for 
					read-only operations.`,
			},
			"restored_from_db_backup_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The identifier of the backup that the DB cluster was restored from. Retained after the restore block is removed.`,
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
			names.AttrUsername: schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					lazystringvalidator.RegexMatches("^[a-zA-Z]([a-zA-Z0-9]*(-[a-zA-Z0-9]+)*)?$", `Must start with a letter and can't end with a hyphen or contain two consecutive hyphens`),
				},
				Description: `Username of the initial admin user created in InfluxDB. Must start with a letter
					and can't end with a hyphen or contain two consecutive hyphens. This username will allow
					you to access the InfluxDB UI to perform various administrative tasks and also use the
					InfluxDB CLI to create an operator token. Along with bucket, organization, and password,
					this argument will be stored in the secret referred to by the influx_auth_parameters_secret_arn
					attribute. This field is forbidden for InfluxDB V3 clusters (when using an InfluxDB V3 db parameter group).`,
			},
			names.AttrVPCSecurityGroupIDs: schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
					setplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Set{
					setvalidator.SizeBetween(1, 5),
					setvalidator.ValueStringsAre(
						stringvalidator.LengthAtMost(64),
						lazystringvalidator.RegexMatches("^sg-[a-z0-9]+$", ""),
					),
				},
				Description: `A list of VPC security group IDs to associate with the Timestream for InfluxDB cluster.`,
			},
			"vpc_subnet_ids": schema.SetAttribute{
				CustomType: fwtypes.SetOfStringType,
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
					setplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.Set{
					setvalidator.SizeBetween(1, 3),
					setvalidator.ValueStringsAre(
						stringvalidator.LengthAtMost(64),
						lazystringvalidator.RegexMatches("^subnet-[a-z0-9]+$", ""),
					),
				},
				Description: `A list of VPC subnet IDs to associate with the DB cluster. Provide at least 
					two VPC subnet IDs in different availability zones when deploying with a Multi-AZ standby.`,
			},
		},
		Blocks: map[string]schema.Block{
			"deployment_configuration": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[deploymentConfigurationModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				Description: `The compute topology of the cluster, defined as a set of node groups, each with
					its own instance type, node count and set of instance modes. Supersedes the cluster
					topology parameters of a DB parameter group. Only supported for InfluxDB V3 Enterprise
					clusters.`,
				NestedObject: schema.NestedBlockObject{
					Blocks: map[string]schema.Block{
						"influxdb_v3_enterprise": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[influxDBv3EnterpriseDeploymentConfigurationModel](ctx),
							Validators: []validator.List{
								listvalidator.IsRequired(),
								listvalidator.SizeAtMost(1),
							},
							Description: `The compute topology for an InfluxDB V3 Enterprise cluster.`,
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									"node_group": schema.SetNestedBlock{
										CustomType: fwtypes.NewSetNestedObjectTypeOf[nodeGroupModel](ctx),
										Validators: []validator.Set{
											setvalidator.SizeBetween(1, 10),
										},
										Description: `A group of one or more nodes that share the same instance modes
											and instance type.`,
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"count": schema.Int32Attribute{
													Required: true,
													Validators: []validator.Int32{
														int32validator.Between(1, 13),
													},
													Description: `The number of nodes in this group.`,
												},
												"instance_modes": schema.SetAttribute{
													CustomType: fwtypes.SetOfStringEnumType[awstypes.InstanceMode](),
													Required:   true,
													Validators: []validator.Set{
														setvalidator.SizeBetween(1, 4),
													},
													Description: `The functions that the nodes in this group perform. Valid
														values are INGEST, QUERY, PROCESS and COMPACT. A group containing
														PROCESS must also contain QUERY.`,
												},
												names.AttrInstanceType: schema.StringAttribute{
													CustomType:  fwtypes.StringEnumType[awstypes.DbInstanceType](),
													Required:    true,
													Description: `The DB instance type to run InfluxDB on for the nodes in this group.`,
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"log_delivery_configuration": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[logDeliveryConfigurationModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				Description: `Configuration for sending InfluxDB engine logs to a specified S3 bucket.`,
				NestedObject: schema.NestedBlockObject{
					Blocks: map[string]schema.Block{
						"s3_configuration": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[s3ConfigurationModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									names.AttrBucketName: schema.StringAttribute{
										Required: true,
										Validators: []validator.String{
											stringvalidator.LengthBetween(3, 63),
											lazystringvalidator.RegexMatches("^[0-9a-z]+[0-9a-z\\.\\-]*[0-9a-z]+$", ""),
										},
										Description: `The name of the S3 bucket to deliver logs to.`,
									},
									names.AttrEnabled: schema.BoolAttribute{
										Required:    true,
										Description: `Indicates whether log delivery to the S3 bucket is enabled.`,
									},
								},
							},
							Description: `Configuration for S3 bucket log delivery.`,
						},
					},
				},
			},
			"maintenance_schedule": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[maintenanceScheduleModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				Description: `Specifies the maintenance schedule for the DB cluster, including the preferred
					maintenance window and timezone. This field is only supported for InfluxDB V3 clusters
					(when using an InfluxDB V3 db parameter group).`,
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						names.AttrPreferredMaintenanceWindow: schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthAtMost(19),
								lazystringvalidator.RegexMatches(`^$|^(Mon|Tue|Wed|Thu|Fri|Sat|Sun):([01]\d|2[0-3]):[0-5]\d-(Mon|Tue|Wed|Thu|Fri|Sat|Sun):([01]\d|2[0-3]):[0-5]\d$`, "must be in the format ddd:HH:MM-ddd:HH:MM or an empty string"),
							},
							Description: `The preferred maintenance window in the format ddd:HH:MM-ddd:HH:MM.
								Day must be one of Mon, Tue, Wed, Thu, Fri, Sat, or Sun. Provide an empty
								string to let the system choose a window.`,
						},
						"timezone": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthAtLeast(1),
							},
							Description: `The IANA timezone identifier for the maintenance window. For
								example, America/New_York or UTC.`,
						},
					},
				},
			},
			"db_backup_configuration": schema.SetNestedBlock{
				CustomType: fwtypes.NewSetNestedObjectTypeOf[dbBackupConfigurationModel](ctx),
				Validators: []validator.Set{
					setvalidator.SizeAtMost(4),
				},
				Description: `Automated backup schedules for the DB cluster. Up to four backup configurations are supported.`,
				NestedObject: schema.NestedBlockObject{
					Validators: []validator.Object{
						dbBackupConfigurationCustomScheduleValidator{},
					},
					Attributes: map[string]schema.Attribute{
						"custom_schedule": schema.StringAttribute{
							Optional:    true,
							Description: `A cron expression defining the backup schedule. Required when type is CUSTOM_SCHEDULE.`,
						},
						names.AttrEnabled: schema.BoolAttribute{
							Required:    true,
							Description: `Whether this automated backup configuration is enabled.`,
						},
						"retention_days": schema.Int32Attribute{
							Required: true,
							Validators: []validator.Int32{
								int32validator.Between(1, 365),
							},
							Description: `The number of days to retain automated backups. Valid values are 1 to 365.`,
						},
						names.AttrType: schema.StringAttribute{
							CustomType:  fwtypes.StringEnumType[awstypes.AutomatedDbBackupType](),
							Required:    true,
							Description: `The automated backup schedule type. Valid values are HOURLY, DAILY, WEEKLY, MONTHLY, CUSTOM_SCHEDULE, and CONTINUOUS.`,
						},
					},
				},
			},
			"restore": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[restoreModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				Description: `Restore the DB cluster from an existing backup instead of creating a new one. This block can only be set at creation time.`,
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"restore_mode": schema.StringAttribute{
							CustomType: fwtypes.StringEnumType[awstypes.RestoreMode](),
							Optional:   true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
							},
							Description: `Whether to restore to a new resource (NEW_RESOURCE, the default) or replace an existing resource (REPLACE_EXISTING).`,
						},
						"restore_to_time": schema.StringAttribute{
							CustomType: timetypes.RFC3339Type{},
							Optional:   true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
							},
							Description: `The point in time to restore to, in RFC3339 format. Only applies to CONTINUOUS backups.`,
						},
						"source_db_backup_id": schema.StringAttribute{
							Required: true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.RequiresReplace(),
							},
							Description: `The identifier of the backup to restore from.`,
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

func dbClusterDBParameterGroupIdentifierReplaceIf(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state dbClusterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// If the DBParameterGroupIdentifier is being removed, the cluster must be recreated.
	dbParameterGroupIdentifierRemoved := !state.DBParameterGroupIdentifier.IsNull() && plan.DBParameterGroupIdentifier.IsNull()

	resp.RequiresReplace = dbParameterGroupIdentifierRemoved
}

func (r *dbClusterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dbClusterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	name := fwflex.StringValueFromFramework(ctx, plan.Name)

	var clusterID string
	if !plan.Restore.IsNull() {
		id, d := r.createFromRestore(ctx, conn, plan)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		clusterID = id
	} else {
		var input timestreaminfluxdb.CreateDbClusterInput
		resp.Diagnostics.Append(fwflex.Expand(ctx, plan, &input)...)
		if resp.Diagnostics.HasError() {
			return
		}

		input.Tags = getTagsIn(ctx)

		out, err := conn.CreateDbCluster(ctx, &input)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("creating Timestream InfluxDB DB Cluster (%s)", name), err.Error())
			return
		}

		clusterID = aws.ToString(out.DbClusterId)
	}

	state := plan
	state.ID = fwflex.StringValueToFramework(ctx, clusterID)
	state.RestoredFromDBBackupID = types.StringNull()
	if !plan.Restore.IsNull() {
		restore, d := plan.Restore.ToPtr(ctx)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.RestoredFromDBBackupID = restore.SourceDBBackupID
	}

	output, err := waitDBClusterCreated(ctx, conn, clusterID, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(names.AttrID), clusterID)...)
		resp.Diagnostics.AddError(fmt.Sprintf("waiting for Timestream InfluxDB DB Cluster (%s) create", clusterID), err.Error())
		return
	}

	resp.Diagnostics.Append(fwflex.Flatten(ctx, output, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// createFromRestore restores a DB cluster from a backup and returns the restored resource's id.
func (r *dbClusterResource) createFromRestore(ctx context.Context, conn *timestreaminfluxdb.Client, plan dbClusterResourceModel) (string, diag.Diagnostics) {
	var diags diag.Diagnostics

	restore, d := plan.Restore.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return "", diags
	}

	if restore.RestoreMode.ValueEnum() == awstypes.RestoreModeReplaceExisting {
		diags.AddError(
			"Unsupported Restore Mode",
			"restore_mode REPLACE_EXISTING is not yet supported; use NEW_RESOURCE.",
		)
		return "", diags
	}

	var input timestreaminfluxdb.RestoreFromDbBackupInput
	diags.Append(fwflex.Expand(ctx, plan, &input)...)
	if diags.HasError() {
		return "", diags
	}

	input.DbBackupId = restore.SourceDBBackupID.ValueStringPointer()
	if !restore.RestoreMode.IsNull() {
		input.RestoreMode = restore.RestoreMode.ValueEnum()
	}
	if !restore.RestoreToTime.IsNull() {
		t, d := restore.RestoreToTime.ValueRFC3339Time()
		diags.Append(d...)
		if diags.HasError() {
			return "", diags
		}
		input.RestoreToTime = aws.Time(t)
	}
	input.Tags = getTagsIn(ctx)

	out, err := conn.RestoreFromDbBackup(ctx, &input)
	if err != nil {
		diags.AddError(
			fmt.Sprintf("restoring Timestream InfluxDB DB Cluster (%s)", fwflex.StringValueFromFramework(ctx, plan.Name)),
			err.Error(),
		)
		return "", diags
	}

	return aws.ToString(out.RestoredDbResourceId), diags
}

func (r *dbClusterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dbClusterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	clusterID := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findDBClusterByID(ctx, conn, clusterID)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}

	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("reading Timestream InfluxDB DB Cluster (%s)", clusterID), err.Error())
		return
	}

	resp.Diagnostics.Append(fwflex.Flatten(ctx, output, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dbClusterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dbClusterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	// Removing the restore block after creation is a no-op.
	diff, d := fwflex.Diff(ctx, plan, state, fwflex.WithIgnoredField("Restore"), fwflex.WithIgnoredField("RestoredFromDBBackupID"))
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		clusterID := fwflex.StringValueFromFramework(ctx, plan.ID)
		input := timestreaminfluxdb.UpdateDbClusterInput{
			DbClusterId: aws.String(clusterID),
		}
		opts := diff.IgnoredFieldNamesOpts()
		if slices.Contains(diff.ChangedFieldNames(), "DeploymentConfiguration") {
			// AWS rejects dbInstanceType and deploymentConfiguration in the same request, and
			// ModifyPlan deliberately plans db_instance_type as unknown during a reshape / update.
			opts = append(opts, fwflex.WithIgnoredFieldNamesAppend("DBInstanceType"))
		}

		resp.Diagnostics.Append(fwflex.Expand(ctx, plan, &input, opts...)...)
		if resp.Diagnostics.HasError() {
			return
		}

		_, err := conn.UpdateDbCluster(ctx, &input)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("updating Timestream InfluxDB DB Cluster (%s)", clusterID), err.Error())
			return
		}

		output, err := waitDBClusterUpdated(ctx, conn, plan.ID.ValueString(), r.UpdateTimeout(ctx, plan.Timeouts))
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("waiting for Timestream InfluxDB DB Cluster (%s) update", clusterID), err.Error())
			return
		}

		resp.Diagnostics.Append(fwflex.Flatten(ctx, output, &plan)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dbClusterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dbClusterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	clusterID := fwflex.StringValueFromFramework(ctx, state.ID)
	input := timestreaminfluxdb.DeleteDbClusterInput{
		DbClusterId: aws.String(clusterID),
	}

	// Applying db_backup_configuration starts a background update action that outlives the AVAILABLE
	// status, and the service rejects deletion with a ValidationException until it finishes.
	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	_, err := tfresource.RetryWhenAWSErrMessageContains(ctx, deleteTimeout, func(ctx context.Context) (*timestreaminfluxdb.DeleteDbClusterOutput, error) {
		return conn.DeleteDbCluster(ctx, &input)
	}, "ValidationException", "in progress")

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("deleting Timestream InfluxDB DB Cluster (%s)", clusterID), err.Error())
		return
	}

	if _, err := waitDBClusterDeleted(ctx, conn, state.ID.ValueString(), deleteTimeout); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("waiting for Timestream InfluxDB DB Cluster (%s) delete", clusterID), err.Error())
		return
	}
}

func isParameterGroupV3(ctx context.Context, conn *timestreaminfluxdb.Client, parameterGroupID string) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics

	out, err := findDBParameterGroupByID(ctx, conn, parameterGroupID)

	if retry.NotFound(err) {
		return false, diags
	}

	if err != nil {
		diags.AddWarning(
			"Unable to query parameter group",
			"Could not determine parameter group type. Validation will be skipped.",
		)
		return false, diags
	}

	switch out.Parameters.(type) {
	case *awstypes.ParametersMemberInfluxDBv3Core:
		return true, diags
	case *awstypes.ParametersMemberInfluxDBv3Enterprise:
		return true, diags
	default:
		return false, diags
	}
}

// validateNodeGroupsAreDistinct rejects node groups that share both an instance mode set and
// an instance type. AWS accepts such a request but reconstructs the cluster's shape from its
// live nodes, reporting those groups merged into one, which Terraform could never reconcile
// with the configuration.
func validateNodeGroupsAreDistinct(ctx context.Context, deploymentConfiguration fwtypes.ListNestedObjectValueOf[deploymentConfigurationModel]) diag.Diagnostics {
	var diags diag.Diagnostics

	deployment, d := deploymentConfiguration.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || deployment == nil || deployment.InfluxDBv3Enterprise.IsNull() {
		return diags
	}

	enterprise, d := deployment.InfluxDBv3Enterprise.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || enterprise == nil {
		return diags
	}

	nodeGroups, d := enterprise.NodeGroups.ToSlice(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	seen := make(map[string]struct{}, len(nodeGroups))
	for _, nodeGroup := range nodeGroups {
		if isNullOrUnknownValue(nodeGroup.InstanceType) || isNullOrUnknownValue(nodeGroup.InstanceModes) {
			continue
		}

		instanceModes := enum.Slice(fwflex.ExpandFrameworkStringyValueSet[awstypes.InstanceMode](ctx, nodeGroup.InstanceModes)...)
		slices.Sort(instanceModes)
		instanceType := nodeGroup.InstanceType.ValueString()

		key := instanceType + " " + strings.Join(instanceModes, ",")
		if _, ok := seen[key]; ok {
			diags.AddAttributeError(
				path.Root("deployment_configuration"),
				"Duplicate Node Group",
				fmt.Sprintf("More than one node_group has instance_type %q and instance_modes [%s]. "+
					"AWS reports such node groups as a single merged group, so Terraform would detect a "+
					"difference on every plan. Use one node_group with the combined count instead.",
					instanceType, strings.Join(instanceModes, ", ")),
			)
			return diags
		}
		seen[key] = struct{}{}
	}

	return diags
}

func (r *dbClusterResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.Config.Raw.IsNull() {
		// Resource deletion.
		return
	}

	// Read the configuration, not the plan: Optional+Computed arguments carry state values post-apply.
	var data dbClusterResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Restore.IsUnknown() {
		return
	}

	// When restoring, configuration is inherited from the backup, so skip the V2/V3 enforcement.
	if !data.Restore.IsNull() {
		creating, diags := isCreatingFromRestore(ctx, req.State, data.Restore)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		inheritedFromBackup := []struct {
			val  attr.Value
			path string
		}{
			{data.AllocatedStorage, names.AttrAllocatedStorage},
			{data.Bucket, names.AttrBucket},
			{data.DBStorageType, "db_storage_type"},
			{data.Organization, "organization"},
			{data.Password, names.AttrPassword},
			{data.Username, names.AttrUsername},
		}
		// db_instance_type can be updated in place once the restored DB cluster exists.
		if creating {
			inheritedFromBackup = append(inheritedFromBackup, struct {
				val  attr.Value
				path string
			}{data.DBInstanceType, "db_instance_type"})
		}
		for _, f := range inheritedFromBackup {
			if !isNullOrUnknownValue(f.val) {
				resp.Diagnostics.AddAttributeError(
					path.Root(f.path),
					"Invalid Argument Combination",
					fmt.Sprintf("%q must not be set when the restore block is configured; it is inherited from the backup.", f.path),
				)
			}
		}
		// RestoreFromDbBackup has no deployment configuration input.
		if creating && !isNullOrUnknownValue(data.DeploymentConfiguration) {
			resp.Diagnostics.AddAttributeError(
				path.Root("deployment_configuration"),
				"Invalid Argument Combination",
				`"deployment_configuration" must not be set when creating a DB cluster from a backup; the restore API doesn't accept it.`,
			)
		}
		return
	}

	removed, diags := isRestoreRemoved(ctx, req.State, data.Bucket, data.Organization, data.Password, data.Username)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() || removed {
		return
	}

	// The VPC id sets are always required for a normal (non-restore) create.
	alwaysRequired := []struct {
		val  attr.Value
		path string
	}{
		{data.VPCSecurityGroupIDs, names.AttrVPCSecurityGroupIDs},
		{data.VPCSubnetIDs, "vpc_subnet_ids"},
	}
	for _, f := range alwaysRequired {
		// Unknown values (e.g. from other resources' attributes) are resolved before apply.
		if f.val.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root(f.path),
				"Missing Required Argument",
				fmt.Sprintf("%q is required unless the restore block is configured.", f.path),
			)
		}
	}

	isCreate := req.State.Raw.IsNull()
	hasDeploymentConfiguration := !isNullOrUnknownValue(data.DeploymentConfiguration)

	switch {
	case data.DBInstanceType.IsNull() && data.DeploymentConfiguration.IsNull():
		resp.Diagnostics.AddAttributeError(
			path.Root("db_instance_type"),
			"Missing Required Argument",
			`"db_instance_type" is required unless the restore block or deployment_configuration is configured.`,
		)
	case !isCreate && hasDeploymentConfiguration && !isNullOrUnknownValue(data.DBInstanceType):
		// CreateDbCluster accepts both, but UpdateDbCluster rejects the combination.
		resp.Diagnostics.AddAttributeError(
			path.Root("db_instance_type"),
			"Invalid Configuration for a Deployment Configuration",
			"db_instance_type cannot be updated together with deployment_configuration. "+
				"Specify per-node-group instance types within deployment_configuration instead.",
		)
	}

	// A deployment configuration is only valid for InfluxDB V3 Enterprise clusters, so it
	// identifies the engine by itself. AWS's documented configuration has no parameter group.
	isV3Cluster := hasDeploymentConfiguration
	if !isV3Cluster && !isNullOrUnknownValue(data.DBParameterGroupIdentifier) {
		conn := r.Meta().TimestreamInfluxDBClient(ctx)

		paramGroupID := fwflex.StringValueFromFramework(ctx, data.DBParameterGroupIdentifier)
		isV3, diags := isParameterGroupV3(ctx, conn, paramGroupID)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		isV3Cluster = isV3
	}

	v2Fields := []struct {
		val  attr.Value
		path string
	}{
		{data.AllocatedStorage, names.AttrAllocatedStorage},
		{data.Bucket, names.AttrBucket},
		{data.DeploymentType, "deployment_type"},
		{data.Organization, "organization"},
		{data.Password, names.AttrPassword},
		{data.Username, names.AttrUsername},
	}

	// Validate V3-specific field restrictions
	if isV3Cluster {
		v3Reason := "when using an InfluxDB V3 db parameter group"
		if hasDeploymentConfiguration {
			v3Reason = "when deployment_configuration is configured"
		}

		for _, v := range v2Fields {
			if !isNullOrUnknownValue(v.val) {
				resp.Diagnostics.AddAttributeError(
					path.Root(v.path),
					"Invalid Configuration for InfluxDB V3",
					v.path+" must not be set "+v3Reason,
				)
			}
		}
	} else {
		for _, v := range v2Fields {
			if v.val.IsNull() {
				if rootAttributeName := v.path; rootAttributeName == "deployment_type" {
					resp.Plan.SetAttribute(ctx, path.Root(rootAttributeName), fwtypes.StringEnumValue(awstypes.ClusterDeploymentTypeMultiNodeReadReplicas))
				} else {
					resp.Diagnostics.AddAttributeError(
						path.Root(v.path),
						"Missing Required Configuration for InfluxDB V2",
						rootAttributeName+" is required for InfluxDB V2 clusters",
					)
				}
			}
		}

		if !isNullOrUnknownValue(data.MaintenanceSchedule) {
			resp.Diagnostics.AddAttributeError(
				path.Root("maintenance_schedule"),
				"Invalid Configuration for InfluxDB V2",
				"maintenance_schedule is only supported for InfluxDB V3 clusters (when using an InfluxDB V3 db parameter group)",
			)
		}
	}

	if !hasDeploymentConfiguration || resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(validateNodeGroupsAreDistinct(ctx, data.DeploymentConfiguration)...)
	if resp.Diagnostics.HasError() || isCreate {
		return
	}

	var state dbClusterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// GetDbCluster reports one cluster-wide instance type for a cluster whose nodes can differ,
	// and a reshape / update may change it. Planning it as unknown lets whatever AWS returns
	// land in state instead of failing the apply.
	if !data.DeploymentConfiguration.Equal(state.DeploymentConfiguration) {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("db_instance_type"), fwtypes.StringEnumUnknown[awstypes.DbInstanceType]())...)
	}
}

func waitDBClusterCreated(ctx context.Context, conn *timestreaminfluxdb.Client, id string, timeout time.Duration) (*timestreaminfluxdb.GetDbClusterOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending:                   enum.Slice(awstypes.ClusterStatusCreating, awstypes.ClusterStatusRestoring, awstypes.ClusterStatusPartiallyAvailable),
		Target:                    enum.Slice(awstypes.ClusterStatusAvailable),
		Refresh:                   statusDBCluster(conn, id),
		Timeout:                   timeout,
		ContinuousTargetOccurence: 2,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*timestreaminfluxdb.GetDbClusterOutput); ok {
		return out, err
	}

	return nil, err
}

func waitDBClusterUpdated(ctx context.Context, conn *timestreaminfluxdb.Client, id string, timeout time.Duration) (*timestreaminfluxdb.GetDbClusterOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending:                   enum.Slice(string(awstypes.ClusterStatusUpdating), string(awstypes.StatusUpdatingInstanceType), string(awstypes.ClusterStatusPartiallyAvailable)),
		Target:                    enum.Slice(awstypes.ClusterStatusAvailable),
		Refresh:                   statusDBCluster(conn, id),
		Timeout:                   timeout,
		ContinuousTargetOccurence: 2,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*timestreaminfluxdb.GetDbClusterOutput); ok {
		return out, err
	}

	return nil, err
}

func waitDBClusterDeleted(ctx context.Context, conn *timestreaminfluxdb.Client, id string, timeout time.Duration) (*timestreaminfluxdb.GetDbClusterOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ClusterStatusDeleting, awstypes.ClusterStatusDeleted),
		Target:  []string{},
		Refresh: statusDBCluster(conn, id),
		Timeout: timeout,
		Delay:   30 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*timestreaminfluxdb.GetDbClusterOutput); ok {
		return out, err
	}

	return nil, err
}

func statusDBCluster(conn *timestreaminfluxdb.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findDBClusterByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}
		return out, string(out.Status), nil
	}
}

func findDBClusterByID(ctx context.Context, conn *timestreaminfluxdb.Client, id string) (*timestreaminfluxdb.GetDbClusterOutput, error) {
	in := timestreaminfluxdb.GetDbClusterInput{
		DbClusterId: aws.String(id),
	}

	return findDBCluster(ctx, conn, &in)
}

func findDBCluster(ctx context.Context, conn *timestreaminfluxdb.Client, in *timestreaminfluxdb.GetDbClusterInput) (*timestreaminfluxdb.GetDbClusterOutput, error) {
	out, err := conn.GetDbCluster(ctx, in)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if out == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return out, nil
}

func findDBParameterGroupByID(ctx context.Context, conn *timestreaminfluxdb.Client, id string) (*timestreaminfluxdb.GetDbParameterGroupOutput, error) {
	in := timestreaminfluxdb.GetDbParameterGroupInput{
		Identifier: aws.String(id),
	}

	return findDBParameterGroup(ctx, conn, &in)
}

func findDBParameterGroup(ctx context.Context, conn *timestreaminfluxdb.Client, in *timestreaminfluxdb.GetDbParameterGroupInput) (*timestreaminfluxdb.GetDbParameterGroupOutput, error) {
	out, err := conn.GetDbParameterGroup(ctx, in)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if out == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return out, nil
}

type dbClusterResourceModel struct {
	framework.WithRegionModel
	AllocatedStorage              types.Int64                                                    `tfsdk:"allocated_storage"`
	ARN                           types.String                                                   `tfsdk:"arn"`
	Bucket                        types.String                                                   `tfsdk:"bucket"`
	DBBackupConfigurations        fwtypes.SetNestedObjectValueOf[dbBackupConfigurationModel]     `tfsdk:"db_backup_configuration"`
	DBInstanceType                fwtypes.StringEnum[awstypes.DbInstanceType]                    `tfsdk:"db_instance_type"`
	DBParameterGroupIdentifier    types.String                                                   `tfsdk:"db_parameter_group_identifier"`
	DBStorageType                 fwtypes.StringEnum[awstypes.DbStorageType]                     `tfsdk:"db_storage_type"`
	DeploymentConfiguration       fwtypes.ListNestedObjectValueOf[deploymentConfigurationModel]  `tfsdk:"deployment_configuration"`
	DeploymentType                fwtypes.StringEnum[awstypes.ClusterDeploymentType]             `tfsdk:"deployment_type"`
	EngineType                    types.String                                                   `tfsdk:"engine_type"`
	Endpoint                      types.String                                                   `tfsdk:"endpoint"`
	FailoverMode                  fwtypes.StringEnum[awstypes.FailoverMode]                      `tfsdk:"failover_mode"`
	ID                            types.String                                                   `tfsdk:"id"`
	InfluxAuthParametersSecretARN types.String                                                   `tfsdk:"influx_auth_parameters_secret_arn"`
	LogDeliveryConfiguration      fwtypes.ListNestedObjectValueOf[logDeliveryConfigurationModel] `tfsdk:"log_delivery_configuration"`
	MaintenanceSchedule           fwtypes.ListNestedObjectValueOf[maintenanceScheduleModel]      `tfsdk:"maintenance_schedule"`
	Name                          types.String                                                   `tfsdk:"name"`
	NetworkType                   fwtypes.StringEnum[awstypes.NetworkType]                       `tfsdk:"network_type"`
	Organization                  types.String                                                   `tfsdk:"organization"`
	Password                      types.String                                                   `tfsdk:"password"`
	Port                          types.Int32                                                    `tfsdk:"port"`
	PubliclyAccessible            types.Bool                                                     `tfsdk:"publicly_accessible"`
	ReaderEndpoint                types.String                                                   `tfsdk:"reader_endpoint"`
	Restore                       fwtypes.ListNestedObjectValueOf[restoreModel]                  `tfsdk:"restore"`
	RestoredFromDBBackupID        types.String                                                   `tfsdk:"restored_from_db_backup_id"`
	Tags                          tftags.Map                                                     `tfsdk:"tags"`
	TagsAll                       tftags.Map                                                     `tfsdk:"tags_all"`
	Timeouts                      timeouts.Value                                                 `tfsdk:"timeouts"`
	Username                      types.String                                                   `tfsdk:"username"`
	VPCSecurityGroupIDs           fwtypes.SetOfString                                            `tfsdk:"vpc_security_group_ids"`
	VPCSubnetIDs                  fwtypes.SetOfString                                            `tfsdk:"vpc_subnet_ids"`
}

type logDeliveryConfigurationModel struct {
	S3Configuration fwtypes.ListNestedObjectValueOf[s3ConfigurationModel] `tfsdk:"s3_configuration"`
}

type s3ConfigurationModel struct {
	BucketName types.String `tfsdk:"bucket_name"`
	Enabled    types.Bool   `tfsdk:"enabled"`
}

type maintenanceScheduleModel struct {
	PreferredMaintenanceWindow types.String `tfsdk:"preferred_maintenance_window"`
	Timezone                   types.String `tfsdk:"timezone"`
}

// dbBackupConfigurationModel is shared by the DB instance and DB cluster resources; the output-only NextAutomatedBackupTime field is omitted to avoid set plan churn.
type dbBackupConfigurationModel struct {
	CustomSchedule types.String                                       `tfsdk:"custom_schedule"`
	Enabled        types.Bool                                         `tfsdk:"enabled"`
	RetentionDays  types.Int32                                        `tfsdk:"retention_days"`
	Type           fwtypes.StringEnum[awstypes.AutomatedDbBackupType] `tfsdk:"type"`
}

// restoreModel is shared by the DB instance and DB cluster resources and maps a subset of RestoreFromDbBackupInput.
type restoreModel struct {
	RestoreMode      fwtypes.StringEnum[awstypes.RestoreMode] `tfsdk:"restore_mode"`
	RestoreToTime    timetypes.RFC3339                        `tfsdk:"restore_to_time"`
	SourceDBBackupID types.String                             `tfsdk:"source_db_backup_id"`
}

// dbBackupConfigurationCustomScheduleValidator requires custom_schedule exactly when type is CUSTOM_SCHEDULE.
type dbBackupConfigurationCustomScheduleValidator struct{}

func (dbBackupConfigurationCustomScheduleValidator) Description(_ context.Context) string {
	return "custom_schedule must be set when type is CUSTOM_SCHEDULE, and must not be set otherwise"
}

func (v dbBackupConfigurationCustomScheduleValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (dbBackupConfigurationCustomScheduleValidator) ValidateObject(ctx context.Context, req validator.ObjectRequest, resp *validator.ObjectResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	var data dbBackupConfigurationModel
	resp.Diagnostics.Append(req.ConfigValue.As(ctx, &data, basetypes.ObjectAsOptions{})...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Type.IsUnknown() || data.CustomSchedule.IsUnknown() {
		return
	}

	isCustomSchedule := data.Type.ValueEnum() == awstypes.AutomatedDbBackupTypeCustomSchedule
	hasCustomSchedule := !data.CustomSchedule.IsNull() && data.CustomSchedule.ValueString() != ""

	switch {
	case isCustomSchedule && !hasCustomSchedule:
		resp.Diagnostics.AddAttributeError(
			req.Path.AtName("custom_schedule"),
			"Missing Required Configuration",
			"custom_schedule is required when type is CUSTOM_SCHEDULE",
		)
	case !isCustomSchedule && hasCustomSchedule:
		resp.Diagnostics.AddAttributeError(
			req.Path.AtName("custom_schedule"),
			"Invalid Configuration",
			"custom_schedule can only be set when type is CUSTOM_SCHEDULE",
		)
	}
}

// isCreatingFromRestore reports whether the plan creates the resource from its restore block.
// That is the case for a new resource, or when the restore block differs from state, which forces replacement.
func isCreatingFromRestore(ctx context.Context, state tfsdk.State, configRestore fwtypes.ListNestedObjectValueOf[restoreModel]) (bool, diag.Diagnostics) {
	if state.Raw.IsNull() {
		return true, nil
	}

	var stateRestore fwtypes.ListNestedObjectValueOf[restoreModel]
	diags := state.GetAttribute(ctx, path.Root("restore"), &stateRestore)
	if diags.HasError() {
		return false, diags
	}

	return !configRestore.Equal(stateRestore), diags
}

// isRestoreRemoved reports whether the resource was restored from a backup and its restore block has since been removed.
// Removing the block is a no-op, unless any of the initial InfluxDB arguments are now set: that means a normal create
// (they force replacement), so the usual required-argument checks apply.
func isRestoreRemoved(ctx context.Context, state tfsdk.State, initialArgs ...attr.Value) (bool, diag.Diagnostics) {
	if state.Raw.IsNull() {
		return false, nil
	}

	var restoredFrom types.String
	diags := state.GetAttribute(ctx, path.Root("restored_from_db_backup_id"), &restoredFrom)
	if diags.HasError() || restoredFrom.IsNull() {
		return false, diags
	}

	return !slices.ContainsFunc(initialArgs, func(v attr.Value) bool { return !v.IsNull() }), diags
}

type deploymentConfigurationModel struct {
	InfluxDBv3Enterprise fwtypes.ListNestedObjectValueOf[influxDBv3EnterpriseDeploymentConfigurationModel] `tfsdk:"influxdb_v3_enterprise"`
}

type influxDBv3EnterpriseDeploymentConfigurationModel struct {
	NodeGroups fwtypes.SetNestedObjectValueOf[nodeGroupModel] `tfsdk:"node_group"`
}

type nodeGroupModel struct {
	Count         types.Int32                                                   `tfsdk:"count"`
	InstanceModes fwtypes.SetValueOf[fwtypes.StringEnum[awstypes.InstanceMode]] `tfsdk:"instance_modes"`
	InstanceType  fwtypes.StringEnum[awstypes.DbInstanceType]                   `tfsdk:"instance_type"`
}

var (
	_ fwflex.Expander  = deploymentConfigurationModel{}
	_ fwflex.Flattener = &deploymentConfigurationModel{}
)

func (m deploymentConfigurationModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics

	if m.InfluxDBv3Enterprise.IsNull() {
		return nil, diags
	}

	model, d := m.InfluxDBv3Enterprise.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return nil, diags
	}

	var r awstypes.DeploymentConfigurationMemberInfluxDBv3Enterprise
	diags.Append(fwflex.Expand(ctx, model, &r.Value)...)
	if diags.HasError() {
		return nil, diags
	}

	return &r, diags
}

func (m *deploymentConfigurationModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	switch t := v.(type) {
	case awstypes.DeploymentConfigurationMemberInfluxDBv3Enterprise:
		var model influxDBv3EnterpriseDeploymentConfigurationModel
		diags.Append(fwflex.Flatten(ctx, t.Value, &model)...)
		if diags.HasError() {
			return diags
		}

		v, d := fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		diags.Append(d...)
		if diags.HasError() {
			return diags
		}
		m.InfluxDBv3Enterprise = v

	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("deploymentConfigurationModel.Flatten: %T", v),
		)
	}

	return diags
}

func isNullOrUnknownValue(val attr.Value) bool {
	return val.IsNull() || val.IsUnknown()
}
