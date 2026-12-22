// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/document"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkDataSource("aws_agentregistry_registry_record", name="Registry Record")
// @Tags(identifierAttribute="record_arn")
func newRegistryRecordDataSource(context.Context) (datasource.DataSourceWithConfigure, error) {
	return &registryRecordDataSource{}, nil
}

type registryRecordDataSource struct {
	framework.DataSourceWithModel[registryRecordDataSourceModel]
}

func (d *registryRecordDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"artifact": framework.DataSourceComputedListOfObjectAttribute[artifactDownloadModel](ctx),
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			"created_by": schema.StringAttribute{
				Computed: true,
			},
			"created_by_auto_detection": schema.BoolAttribute{
				Computed: true,
			},
			"custom_metadata": schema.StringAttribute{
				CustomType: fwtypes.NewSmithyJSONType(ctx, document.NewLazyDocument),
				Computed:   true,
			},
			"custom_metadata_schema_compliance_status": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.CustomMetadataSchemaComplianceStatus](),
				Computed:   true,
			},
			names.AttrDescription: schema.StringAttribute{
				Computed: true,
			},
			"descriptors": framework.DataSourceComputedListOfObjectAttribute[descriptorsModel](ctx),
			names.AttrDisplayName: schema.StringAttribute{
				Computed: true,
			},
			names.AttrName: schema.StringAttribute{
				Computed: true,
			},
			"quarantine_reason": schema.StringAttribute{
				Computed: true,
			},
			"quarantine_status": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.QuarantineStatus](),
				Computed:   true,
			},
			"quarantined_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
			"quarantined_by": schema.StringAttribute{
				Computed: true,
			},
			"record_arn": schema.StringAttribute{
				Computed: true,
			},
			"record_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"record_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.RecordType](),
				Computed:   true,
			},
			"record_version": schema.StringAttribute{
				Computed: true,
			},
			"registry_arn": schema.StringAttribute{
				Computed: true,
			},
			"registry_id": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.RegistryRecordStatus](),
				Computed:   true,
			},
			names.AttrStatusReason: schema.StringAttribute{
				Computed: true,
			},
			"synchronized_source": framework.DataSourceComputedListOfObjectAttribute[synchronizedSourceModel](ctx),
			names.AttrTags:        tftags.TagsAttributeComputedOnly(),
			"updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
		},
	}
}

func (d *registryRecordDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data registryRecordDataSourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := d.Meta().AgentRegistryClient(ctx)

	registryID := fwflex.StringValueFromFramework(ctx, data.RegistryID)
	recordID := fwflex.StringValueFromFramework(ctx, data.RecordID)
	callerAccountID := d.Meta().AccountID(ctx)
	smerr.AddEnrich(ctx, &resp.Diagnostics, validateRegistryRecordIdentifiers(registryID, recordID, callerAccountID))
	if resp.Diagnostics.HasError() {
		return
	}

	input := agentregistrycontrol.GetRegistryRecordInput{
		RecordId:   aws.String(recordID),
		RegistryId: aws.String(registryID),
	}
	out, err := findRegistryRecord(ctx, conn, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordID)
		return
	}

	// registry_id and record_id keep the configured values, which can be IDs or ARNs.
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &data))
	if resp.Diagnostics.HasError() {
		return
	}

	// A caller that reads a record in a registry shared from another account may not be allowed to list its tags.
	// Set the tags here so that the tagging interceptor doesn't fail on AccessDeniedException.
	recordARN := aws.ToString(out.RecordArn)
	if parsed, err := arn.Parse(recordARN); err == nil && parsed.AccountID != callerAccountID {
		tags, err := listTags(ctx, conn, recordARN)
		switch {
		case errs.IsA[*awstypes.AccessDeniedException](err):
			setTagsOut(ctx, nil)
		case err != nil:
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
			return
		default:
			setTagsOut(ctx, svcTags(tags))
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &data))
}

// validateRegistryRecordIdentifiers checks that a record ARN names a record in the configured registry,
// and that a record in another account's registry is addressed by the registry ARN.
func validateRegistryRecordIdentifiers(registryID, recordID, callerAccountID string) diag.Diagnostics {
	var diags diag.Diagnostics

	if !arn.IsARN(recordID) {
		return diags
	}

	parsed, recordRegistryID, _, err := parseRecordARN(recordID)
	if err != nil {
		diags.AddAttributeError(path.Root("record_id"), "Invalid record ARN", err.Error())
		return diags
	}

	if arn.IsARN(registryID) {
		registryARN, err := registryARNFromRecordARN(recordID)
		if err != nil {
			diags.AddAttributeError(path.Root("record_id"), "Invalid record ARN", err.Error())
			return diags
		}
		if registryARN != registryID {
			diags.AddAttributeError(path.Root("record_id"), "Record not in registry",
				fmt.Sprintf("The record ARN %s names a record in registry %s, not in the configured registry %s.", recordID, registryARN, registryID))
		}
		return diags
	}

	if recordRegistryID != registryID {
		diags.AddAttributeError(path.Root("record_id"), "Record not in registry",
			fmt.Sprintf("The record ARN %s names a record in registry %s, not in the configured registry %s.", recordID, recordRegistryID, registryID))
		return diags
	}

	if parsed.AccountID != callerAccountID {
		diags.AddAttributeError(path.Root("registry_id"), "Registry ARN required",
			fmt.Sprintf("The record is in a registry owned by account %s. Set registry_id to the registry ARN.", parsed.AccountID))
	}

	return diags
}

type registryRecordDataSourceModel struct {
	framework.WithRegionModel
	Artifact                             fwtypes.ListNestedObjectValueOf[artifactDownloadModel]            `tfsdk:"artifact"`
	CreatedAt                            timetypes.RFC3339                                                 `tfsdk:"created_at"`
	CreatedBy                            types.String                                                      `tfsdk:"created_by"`
	CreatedByAutoDetection               types.Bool                                                        `tfsdk:"created_by_auto_detection"`
	CustomMetadata                       fwtypes.SmithyJSON[document.Interface]                            `tfsdk:"custom_metadata"`
	CustomMetadataSchemaComplianceStatus fwtypes.StringEnum[awstypes.CustomMetadataSchemaComplianceStatus] `tfsdk:"custom_metadata_schema_compliance_status"`
	Description                          types.String                                                      `tfsdk:"description"`
	Descriptors                          fwtypes.ListNestedObjectValueOf[descriptorsModel]                 `tfsdk:"descriptors"`
	DisplayName                          types.String                                                      `tfsdk:"display_name"`
	Name                                 types.String                                                      `tfsdk:"name"`
	QuarantineReason                     types.String                                                      `tfsdk:"quarantine_reason"`
	QuarantineStatus                     fwtypes.StringEnum[awstypes.QuarantineStatus]                     `tfsdk:"quarantine_status"`
	QuarantinedAt                        timetypes.RFC3339                                                 `tfsdk:"quarantined_at"`
	QuarantinedBy                        types.String                                                      `tfsdk:"quarantined_by"`
	RecordARN                            types.String                                                      `tfsdk:"record_arn"`
	RecordID                             types.String                                                      `tfsdk:"record_id" autoflex:"-"`
	RecordType                           fwtypes.StringEnum[awstypes.RecordType]                           `tfsdk:"record_type"`
	RecordVersion                        types.String                                                      `tfsdk:"record_version"`
	RegistryARN                          types.String                                                      `tfsdk:"registry_arn"`
	RegistryID                           types.String                                                      `tfsdk:"registry_id" autoflex:"-"`
	Status                               fwtypes.StringEnum[awstypes.RegistryRecordStatus]                 `tfsdk:"status"`
	StatusReason                         types.String                                                      `tfsdk:"status_reason"`
	SynchronizedSource                   fwtypes.ListNestedObjectValueOf[synchronizedSourceModel]          `tfsdk:"synchronized_source"`
	Tags                                 tftags.Map                                                        `tfsdk:"tags"`
	UpdatedAt                            timetypes.RFC3339                                                 `tfsdk:"updated_at"`
}

// artifactDownloadModel holds the digest of the skill package of the record's latest revision,
// uploaded or synchronized from a skill_package source. There is none while the record is
// being created or while its package is being switched.
// The download URL isn't stored: it is a bearer URL that the API says not to log or store.
type artifactDownloadModel struct {
	SHA256 types.String `tfsdk:"sha256"`
}
