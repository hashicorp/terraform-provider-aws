// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package timestreaminfluxdb

import (
	"context"
	"fmt"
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
	"github.com/hashicorp/terraform-plugin-framework/types"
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

// @FrameworkResource("aws_timestreaminfluxdb_db_instance", name="DB Instance")
// @Tags(identifierAttribute="arn")
// @IdentityAttribute("id")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb;timestreaminfluxdb.GetDbInstanceOutput")
// @Testing(importIgnore="bucket;username;organization;password", plannableImportAction="Replace")
// @Testing(preIdentityVersion="v6.43.0")
func newDBInstanceResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &dbInstanceResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type dbInstanceResource struct {
	framework.ResourceWithModel[dbInstanceResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *dbInstanceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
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
					Required unless the restore block is configured, in which case it is inherited from the backup.`,
			},
			names.AttrARN: framework.ARNAttributeComputedOnly(),
			names.AttrAvailabilityZone: schema.StringAttribute{
				Computed:    true,
				Description: `The Availability Zone in which the DB instance resides.`,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrBucket: schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(2, 64),
					lazystringvalidator.RegexMatches("^[^_][^\"]*$", ""),
				},
				Description: `The name of the initial InfluxDB bucket. All InfluxDB data is stored in a bucket. 
					A bucket combines the concept of a database and a retention period (the duration of time 
					that each data point persists). A bucket belongs to an organization.`,
			},
			"db_instance_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DbInstanceType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The Timestream for InfluxDB DB instance type to run InfluxDB on.
					Required unless the restore block is configured, in which case it is inherited from the backup.`,
			},
			"db_parameter_group_identifier": schema.StringAttribute{
				Optional: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIf(
						dbInstanceDBParameterGroupIdentifierReplaceIf, "Replace db_parameter_group_identifier diff", "Replace db_parameter_group_identifier diff",
					),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(3, 64),
					lazystringvalidator.RegexMatches("^[a-zA-Z0-9]+$", ""),
				},
				Description: `The id of the DB parameter group assigned to your DB instance.`,
			},
			"db_storage_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DbStorageType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The Timestream for InfluxDB DB storage type to read and write InfluxDB data. 
					You can choose between 3 different types of provisioned Influx IOPS included storage according 
					to your workloads requirements: Influx IO Included 3000 IOPS, Influx IO Included 12000 IOPS, 
					Influx IO Included 16000 IOPS.`,
			},
			"deployment_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.DeploymentType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `Specifies whether the DB instance will be deployed as a standalone instance or 
					with a Multi-AZ standby for high availability.`,
			},
			names.AttrEndpoint: schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The endpoint used to connect to InfluxDB. The default InfluxDB port is 8086.`,
			},
			names.AttrID: framework.IDAttribute(),
			"influx_auth_parameters_secret_arn": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The Amazon Resource Name (ARN) of the AWS Secrets Manager secret containing the 
					initial InfluxDB authorization parameters. The secret value is a JSON formatted 
					key-value pair holding InfluxDB authorization values: organization, bucket, 
					username, and password.`,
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
				Description: `The name that uniquely identifies the DB instance when interacting with the 
					Amazon Timestream for InfluxDB API and CLI commands. This name will also be a 
					prefix included in the endpoint. DB instance names must be unique per customer 
					and per region.`,
			},
			"network_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.NetworkType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplaceIfConfigured(),
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `Specifies whether the networkType of the Timestream for InfluxDB instance is 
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
				Description: `The name of the initial organization for the initial admin user in InfluxDB. An 
					InfluxDB organization is a workspace for a group of users.`,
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
				Description: `The password of the initial admin user created in InfluxDB. This password will 
					allow you to access the InfluxDB UI to perform various administrative tasks and 
					also use the InfluxDB CLI to create an operator token. These attributes will be 
					stored in a Secret created in AWS SecretManager in your account.`,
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
				Description: `Configures the DB instance with a public IP to facilitate access.`,
			},
			"secondary_availability_zone": schema.StringAttribute{
				Computed: true,
				Description: `The Availability Zone in which the standby instance is located when deploying 
					with a MultiAZ standby instance.`,
			},
			"restored_from_db_backup_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
				Description: `The identifier of the backup that the DB instance was restored from. Retained after the restore block is removed.`,
			},
			"retain_automated_backups": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to retain automated backups when deleting the DB instance.",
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
				Description: `The username of the initial admin user created in InfluxDB. 
					Must start with a letter and can't end with a hyphen or contain two 
					consecutive hyphens. For example, my-user1. This username will allow 
					you to access the InfluxDB UI to perform various administrative tasks 
					and also use the InfluxDB CLI to create an operator token. These 
					attributes will be stored in a Secret created in Amazon Secrets 
					Manager in your account`,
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
				Description: `A list of VPC security group IDs to associate with the DB instance.`,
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
				Description: `A list of VPC subnet IDs to associate with the DB instance. Provide at least 
					two VPC subnet IDs in different availability zones when deploying with a Multi-AZ standby.`,
			},
		},
		Blocks: map[string]schema.Block{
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
				Description: `The maintenance schedule for the DB instance.`,
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						names.AttrPreferredMaintenanceWindow: schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 64),
								lazystringvalidator.RegexMatches(`^$|^(Mon|Tue|Wed|Thu|Fri|Sat|Sun):([01]\d|2[0-3]):[0-5]\d-(Mon|Tue|Wed|Thu|Fri|Sat|Sun):([01]\d|2[0-3]):[0-5]\d$`, ""),
							},
						},
						"timezone": schema.StringAttribute{
							Required: true,
							Validators: []validator.String{
								stringvalidator.LengthBetween(0, 19),
								lazystringvalidator.RegexMatches(`^(UTC|[A-Za-z_]+/[A-Za-z0-9_]+(/[A-Za-z0-9_]+)?)$`, ""),
							},
						},
					},
				},
			},
			"db_backup_configuration": schema.SetNestedBlock{
				CustomType: fwtypes.NewSetNestedObjectTypeOf[dbBackupConfigurationModel](ctx),
				Validators: []validator.Set{
					setvalidator.SizeAtMost(4),
				},
				Description: `Automated backup schedules for the DB instance. Up to four backup configurations are supported.`,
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
				Description: `Restore the DB instance from an existing backup instead of creating a new one. This block can only be set at creation time.`,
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

func dbInstanceDBParameterGroupIdentifierReplaceIf(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state dbInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dbParameterGroupIdentifierRemoved := !state.DBParameterGroupIdentifier.IsNull() && plan.DBParameterGroupIdentifier.IsNull()

	resp.RequiresReplace = dbParameterGroupIdentifierRemoved
}

func (r *dbInstanceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || req.Config.Raw.IsNull() {
		// Resource deletion.
		return
	}

	// Read the configuration, not the plan: Optional+Computed arguments carry state values post-apply.
	var config dbInstanceResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Restore.IsUnknown() {
		return
	}

	isRestore := !config.Restore.IsNull()

	// Arguments that are required for a normal create but are inherited from the backup on restore.
	requiredUnlessRestore := []struct {
		val  attr.Value
		path string
	}{
		{config.AllocatedStorage, names.AttrAllocatedStorage},
		{config.Bucket, names.AttrBucket},
		{config.DBInstanceType, "db_instance_type"},
		{config.Organization, "organization"},
		{config.Password, names.AttrPassword},
		{config.Username, names.AttrUsername},
		{config.VPCSecurityGroupIDs, names.AttrVPCSecurityGroupIDs},
		{config.VPCSubnetIDs, "vpc_subnet_ids"},
	}

	if !isRestore {
		removed, diags := isRestoreRemoved(ctx, req.State, config.Bucket, config.Organization, config.Password, config.Username)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() || removed {
			return
		}

		for _, f := range requiredUnlessRestore {
			// Unknown values (e.g. from other resources' attributes) are resolved before apply.
			if f.val.IsNull() {
				resp.Diagnostics.AddAttributeError(
					path.Root(f.path),
					"Missing Required Argument",
					fmt.Sprintf("%q is required unless the restore block is configured.", f.path),
				)
			}
		}
		return
	}

	creating, diags := isCreatingFromRestore(ctx, req.State, config.Restore)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// When restoring, these arguments are inherited from the backup and must not be set.
	inheritedFromBackup := []struct {
		val  attr.Value
		path string
	}{
		{config.Bucket, names.AttrBucket},
		{config.Organization, "organization"},
		{config.Password, names.AttrPassword},
		{config.Username, names.AttrUsername},
	}
	// These arguments can be updated in place once the restored DB instance exists.
	if creating {
		inheritedFromBackup = append(inheritedFromBackup, []struct {
			val  attr.Value
			path string
		}{
			{config.AllocatedStorage, names.AttrAllocatedStorage},
			{config.DBInstanceType, "db_instance_type"},
			{config.DBStorageType, "db_storage_type"},
		}...)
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
}

func (r *dbInstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dbInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	name := fwflex.StringValueFromFramework(ctx, plan.Name)

	var instanceID string
	if !plan.Restore.IsNull() {
		id, d := r.createFromRestore(ctx, conn, plan)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		instanceID = id
	} else {
		var input timestreaminfluxdb.CreateDbInstanceInput
		resp.Diagnostics.Append(fwflex.Expand(ctx, plan, &input)...)
		if resp.Diagnostics.HasError() {
			return
		}

		input.Tags = getTagsIn(ctx)

		out, err := conn.CreateDbInstance(ctx, &input)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("creating Timestream InfluxDB DB Instance (%s)", name), err.Error())
			return
		}

		instanceID = aws.ToString(out.Id)
	}

	state := plan
	state.ID = fwflex.StringValueToFramework(ctx, instanceID)
	state.RestoredFromDBBackupID = types.StringNull()
	if !plan.Restore.IsNull() {
		restore, d := plan.Restore.ToPtr(ctx)
		resp.Diagnostics.Append(d...)
		if resp.Diagnostics.HasError() {
			return
		}
		state.RestoredFromDBBackupID = restore.SourceDBBackupID
	}

	output, err := waitDBInstanceCreated(ctx, conn, instanceID, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(names.AttrID), instanceID)...)
		resp.Diagnostics.AddError(fmt.Sprintf("waiting for Timestream InfluxDB DB Instance (%s) create", instanceID), err.Error())
		return
	}

	resp.Diagnostics.Append(fwflex.Flatten(ctx, output, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// flatten using legacy since this computed output may be null
	state.SecondaryAvailabilityZone = fwflex.StringToFrameworkLegacy(ctx, output.SecondaryAvailabilityZone)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// createFromRestore restores a DB instance from a backup and returns the restored resource's id.
func (r *dbInstanceResource) createFromRestore(ctx context.Context, conn *timestreaminfluxdb.Client, plan dbInstanceResourceModel) (string, diag.Diagnostics) {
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
			fmt.Sprintf("restoring Timestream InfluxDB DB Instance (%s)", fwflex.StringValueFromFramework(ctx, plan.Name)),
			err.Error(),
		)
		return "", diags
	}

	return aws.ToString(out.RestoredDbResourceId), diags
}

func (r *dbInstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dbInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	instanceID := fwflex.StringValueFromFramework(ctx, state.ID)
	output, err := findDBInstanceByID(ctx, conn, instanceID)
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}

	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("reading Timestream InfluxDB DB Instance (%s)", instanceID), err.Error())
		return
	}

	resp.Diagnostics.Append(fwflex.Flatten(ctx, output, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// flatten using legacy since this computed output may be null
	state.SecondaryAvailabilityZone = fwflex.StringToFrameworkLegacy(ctx, output.SecondaryAvailabilityZone)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dbInstanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dbInstanceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	diff, d := fwflex.Diff(ctx, plan, state,
		fwflex.WithIgnoredField("SecondaryAvailabilityZone"),
		fwflex.WithIgnoredField("Restore"),
		fwflex.WithIgnoredField("RestoredFromDBBackupID"),
		fwflex.WithIgnoredField("RetainAutomatedBackups"),
	)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		instanceID := fwflex.StringValueFromFramework(ctx, plan.ID)
		input := timestreaminfluxdb.UpdateDbInstanceInput{
			Identifier: aws.String(instanceID),
		}
		resp.Diagnostics.Append(fwflex.Expand(ctx, plan, &input, diff.IgnoredFieldNamesOpts()...)...)
		if resp.Diagnostics.HasError() {
			return
		}

		_, err := conn.UpdateDbInstance(ctx, &input)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("updating Timestream InfluxDB DB Instance (%s)", instanceID), err.Error())
			return
		}

		output, err := waitDBInstanceUpdated(ctx, conn, plan.ID.ValueString(), r.UpdateTimeout(ctx, plan.Timeouts))
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("waiting for Timestream InfluxDB DB Instance (%s) update", instanceID), err.Error())
			return
		}

		resp.Diagnostics.Append(fwflex.Flatten(ctx, output, &plan)...)
		if resp.Diagnostics.HasError() {
			return
		}

		plan.SecondaryAvailabilityZone = fwflex.StringToFrameworkLegacy(ctx, output.SecondaryAvailabilityZone)
	} else {
		plan.NetworkType = state.NetworkType
		plan.Port = state.Port
		plan.SecondaryAvailabilityZone = state.SecondaryAvailabilityZone
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (m dbInstanceResourceModel) deleteInput(ctx context.Context) *timestreaminfluxdb.DeleteDbInstanceInput {
	return &timestreaminfluxdb.DeleteDbInstanceInput{
		Identifier:             aws.String(m.ID.ValueString()),
		RetainAutomatedBackups: fwflex.BoolFromFramework(ctx, m.RetainAutomatedBackups),
	}
}

func (r *dbInstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dbInstanceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().TimestreamInfluxDBClient(ctx)

	instanceID := fwflex.StringValueFromFramework(ctx, state.ID)
	input := state.deleteInput(ctx)

	// Applying db_backup_configuration starts a background update action that outlives the AVAILABLE
	// status, and the service rejects deletion with a ValidationException until it finishes.
	deleteTimeout := r.DeleteTimeout(ctx, state.Timeouts)
	_, err := tfresource.RetryWhenAWSErrMessageContains(ctx, deleteTimeout, func(ctx context.Context) (*timestreaminfluxdb.DeleteDbInstanceOutput, error) {
		return conn.DeleteDbInstance(ctx, input)
	}, "ValidationException", "in progress")

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("deleting Timestream InfluxDB DB Instance (%s)", instanceID), err.Error())
		return
	}

	if _, err := waitDBInstanceDeleted(ctx, conn, state.ID.ValueString(), deleteTimeout); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("waiting for Timestream InfluxDB DB Instance (%s) delete", instanceID), err.Error())
		return
	}
}

func waitDBInstanceCreated(ctx context.Context, conn *timestreaminfluxdb.Client, id string, timeout time.Duration) (*timestreaminfluxdb.GetDbInstanceOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending:                   enum.Slice(awstypes.StatusCreating, awstypes.StatusRestoring),
		Target:                    enum.Slice(awstypes.StatusAvailable),
		Refresh:                   statusDBInstance(conn, id),
		Timeout:                   timeout,
		ContinuousTargetOccurence: 2,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*timestreaminfluxdb.GetDbInstanceOutput); ok {
		return out, err
	}

	return nil, err
}

func waitDBInstanceUpdated(ctx context.Context, conn *timestreaminfluxdb.Client, id string, timeout time.Duration) (*timestreaminfluxdb.GetDbInstanceOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending:                   enum.Slice(awstypes.StatusModifying, awstypes.StatusUpdating, awstypes.StatusUpdatingInstanceType, awstypes.StatusUpdatingDeploymentType),
		Target:                    enum.Slice(awstypes.StatusAvailable),
		Refresh:                   statusDBInstance(conn, id),
		Timeout:                   timeout,
		ContinuousTargetOccurence: 2,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*timestreaminfluxdb.GetDbInstanceOutput); ok {
		return out, err
	}

	return nil, err
}

func waitDBInstanceDeleted(ctx context.Context, conn *timestreaminfluxdb.Client, id string, timeout time.Duration) (*timestreaminfluxdb.GetDbInstanceOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.StatusDeleting, awstypes.StatusDeleted),
		Target:  []string{},
		Refresh: statusDBInstance(conn, id),
		Timeout: timeout,
		Delay:   30 * time.Second,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*timestreaminfluxdb.GetDbInstanceOutput); ok {
		return out, err
	}

	return nil, err
}

func statusDBInstance(conn *timestreaminfluxdb.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findDBInstanceByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}
		return out, string(out.Status), nil
	}
}

func findDBInstanceByID(ctx context.Context, conn *timestreaminfluxdb.Client, id string) (*timestreaminfluxdb.GetDbInstanceOutput, error) {
	in := timestreaminfluxdb.GetDbInstanceInput{
		Identifier: aws.String(id),
	}

	return findDBInstance(ctx, conn, &in)
}

func findDBInstance(ctx context.Context, conn *timestreaminfluxdb.Client, in *timestreaminfluxdb.GetDbInstanceInput) (*timestreaminfluxdb.GetDbInstanceOutput, error) {
	out, err := conn.GetDbInstance(ctx, in)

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

type dbInstanceResourceModel struct {
	framework.WithRegionModel
	AllocatedStorage              types.Int64                                                    `tfsdk:"allocated_storage"`
	ARN                           types.String                                                   `tfsdk:"arn"`
	AvailabilityZone              types.String                                                   `tfsdk:"availability_zone"`
	Bucket                        types.String                                                   `tfsdk:"bucket"`
	DBBackupConfigurations        fwtypes.SetNestedObjectValueOf[dbBackupConfigurationModel]     `tfsdk:"db_backup_configuration"`
	DBInstanceType                fwtypes.StringEnum[awstypes.DbInstanceType]                    `tfsdk:"db_instance_type"`
	DBParameterGroupIdentifier    types.String                                                   `tfsdk:"db_parameter_group_identifier"`
	DBStorageType                 fwtypes.StringEnum[awstypes.DbStorageType]                     `tfsdk:"db_storage_type"`
	DeploymentType                fwtypes.StringEnum[awstypes.DeploymentType]                    `tfsdk:"deployment_type"`
	Endpoint                      types.String                                                   `tfsdk:"endpoint"`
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
	Restore                       fwtypes.ListNestedObjectValueOf[restoreModel]                  `tfsdk:"restore"`
	RestoredFromDBBackupID        types.String                                                   `tfsdk:"restored_from_db_backup_id"`
	RetainAutomatedBackups        types.Bool                                                     `tfsdk:"retain_automated_backups"`
	SecondaryAvailabilityZone     types.String                                                   `tfsdk:"secondary_availability_zone"`
	Tags                          tftags.Map                                                     `tfsdk:"tags"`
	TagsAll                       tftags.Map                                                     `tfsdk:"tags_all"`
	Timeouts                      timeouts.Value                                                 `tfsdk:"timeouts"`
	Username                      types.String                                                   `tfsdk:"username"`
	VPCSecurityGroupIDs           fwtypes.SetOfString                                            `tfsdk:"vpc_security_group_ids"`
	VPCSubnetIDs                  fwtypes.SetOfString                                            `tfsdk:"vpc_subnet_ids"`
}
