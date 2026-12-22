// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package agentregistry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol"
	"github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/document"
	awstypes "github.com/aws/aws-sdk-go-v2/service/agentregistrycontrol/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	fwvalidators "github.com/hashicorp/terraform-provider-aws/internal/framework/validators"
	tfobjectvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/objectvalidator"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// maxArtifactSize is the largest skill package that UpdateRegistryRecord and CreateRegistryRecord accept (5 MiB).
const maxArtifactSize = 5 * 1024 * 1024

// @FrameworkResource("aws_agentregistry_registry_record", name="Registry Record")
// @ArnIdentity("record_arn")
// @Tags(identifierAttribute="record_arn")
// @Testing(hasNoPreExistingResource=true)
func newRegistryRecordResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &registryRecordResource{}

	r.SetDefaultCreateTimeout(30 * time.Minute)
	r.SetDefaultUpdateTimeout(30 * time.Minute)
	r.SetDefaultDeleteTimeout(30 * time.Minute)

	return r, nil
}

type registryRecordResource struct {
	framework.ResourceWithModel[registryRecordResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func descriptorSourceBlock(ctx context.Context) schema.Block {
	return schema.ListNestedBlock{
		CustomType: fwtypes.NewListNestedObjectTypeOf[descriptorSourceModel](ctx),
		Validators: []validator.List{
			listvalidator.SizeAtMost(1),
		},
		NestedObject: schema.NestedBlockObject{
			Blocks: map[string]schema.Block{
				"from_url": schema.ListNestedBlock{
					CustomType: fwtypes.NewListNestedObjectTypeOf[fromURLSourceModel](ctx),
					Validators: []validator.List{
						listvalidator.IsRequired(),
						listvalidator.SizeAtMost(1),
					},
					NestedObject: schema.NestedBlockObject{
						Attributes: map[string]schema.Attribute{
							names.AttrURL: schema.StringAttribute{
								Required: true,
							},
						},
						Blocks: map[string]schema.Block{
							"credential_provider_configuration": schema.ListNestedBlock{
								CustomType: fwtypes.NewListNestedObjectTypeOf[credentialProviderConfigurationModel](ctx),
								Validators: []validator.List{
									listvalidator.SizeAtMost(1),
								},
								NestedObject: schema.NestedBlockObject{
									Attributes: map[string]schema.Attribute{
										"credential_provider_type": schema.StringAttribute{
											CustomType: fwtypes.StringEnumType[awstypes.RegistryRecordCredentialProviderType](),
											Required:   true,
										},
									},
									Blocks: map[string]schema.Block{
										"credential_provider": schema.ListNestedBlock{
											CustomType: fwtypes.NewListNestedObjectTypeOf[credentialProviderModel](ctx),
											Validators: []validator.List{
												listvalidator.IsRequired(),
												listvalidator.SizeAtMost(1),
											},
											NestedObject: schema.NestedBlockObject{
												Validators: []validator.Object{
													tfobjectvalidator.ExactlyOneOfChildren(
														path.MatchRelative().AtName("iam_credential_provider"),
														path.MatchRelative().AtName("oauth_credential_provider"),
													),
												},
												Blocks: map[string]schema.Block{
													"iam_credential_provider": schema.ListNestedBlock{
														CustomType: fwtypes.NewListNestedObjectTypeOf[iamCredentialProviderModel](ctx),
														Validators: []validator.List{
															listvalidator.SizeAtMost(1),
														},
														NestedObject: schema.NestedBlockObject{
															Attributes: map[string]schema.Attribute{
																names.AttrRegion: schema.StringAttribute{
																	Optional: true,
																},
																names.AttrRoleARN: schema.StringAttribute{
																	CustomType: fwtypes.ARNType,
																	Required:   true,
																},
																"service": schema.StringAttribute{
																	Optional: true,
																},
															},
														},
													},
													"oauth_credential_provider": schema.ListNestedBlock{
														CustomType: fwtypes.NewListNestedObjectTypeOf[oauthCredentialProviderModel](ctx),
														Validators: []validator.List{
															listvalidator.SizeAtMost(1),
														},
														NestedObject: schema.NestedBlockObject{
															Attributes: map[string]schema.Attribute{
																"grant_type": schema.StringAttribute{
																	CustomType: fwtypes.StringEnumType[awstypes.RegistryRecordOAuthGrantType](),
																	Required:   true,
																	Validators: []validator.String{
																		// Authorization code grants need a person's consent in a browser, which Terraform can't complete.
																		stringvalidator.OneOf(string(awstypes.RegistryRecordOAuthGrantTypeClientCredentials)),
																	},
																},
																"provider_arn": schema.StringAttribute{
																	CustomType: fwtypes.ARNType,
																	Required:   true,
																},
																"scopes": schema.ListAttribute{
																	CustomType: fwtypes.ListOfStringType,
																	Optional:   true,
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
						},
					},
				},
			},
		},
	}
}

// descriptorContentAttributes returns the "data" and "data_schema_version" attributes.
// A synchronized source can set both, so they are Optional and Computed.
func descriptorContentAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"data": schema.StringAttribute{
			Optional: true,
			Computed: true,
		},
		"data_schema_version": schema.StringAttribute{
			Optional: true,
			Computed: true,
		},
	}
}

func (r *registryRecordResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_by": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_by_auto_detection": schema.BoolAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"custom_metadata": schema.StringAttribute{
				CustomType: fwtypes.NewSmithyJSONType(ctx, document.NewLazyDocument),
				Optional:   true,
			},
			"custom_metadata_schema_compliance_status": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.CustomMetadataSchemaComplianceStatus](),
				Computed:   true,
			},
			// A synchronized source can set the description, so it is Optional and Computed.
			names.AttrDescription: schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			names.AttrDisplayName: schema.StringAttribute{
				Optional: true,
			},
			names.AttrName: schema.StringAttribute{
				Required: true,
			},
			"record_arn": framework.ARNAttributeComputedOnly(),
			"record_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"record_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.RecordType](),
				Required:   true,
			},
			// A synchronized source can set the record version, so it is Optional and Computed.
			"record_version": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
			"registry_arn": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"registry_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					// The ID and the ARN of the same registry are interchangeable.
					stringplanmodifier.RequiresReplaceIf(func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = registryIDFromIdentifier(req.StateValue.ValueString()) != registryIDFromIdentifier(req.PlanValue.ValueString())
					}, "Replace when the registry changes.", "Replace when the registry changes."),
				},
			},
			names.AttrStatus: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.RegistryRecordStatus](),
				Computed:   true,
			},
			names.AttrStatusReason: schema.StringAttribute{
				Computed: true,
			},
			"synchronization_trigger": schema.StringAttribute{
				Optional: true,
			},
			"synchronized_source": framework.ResourceComputedListOfObjectsAttribute[synchronizedSourceModel](ctx),
			names.AttrTags:        tftags.TagsAttribute(),
			names.AttrTagsAll:     tftags.TagsAttributeComputedOnly(),
			"updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
		},
		Blocks: map[string]schema.Block{
			"artifact": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[artifactModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						"filename": schema.StringAttribute{
							Required: true,
						},
						"source_hash": schema.StringAttribute{
							Optional: true,
							Validators: []validator.String{
								lazystringvalidator.RegexMatches(`^[0-9a-f]{64}$`, "must be a lowercase hex SHA-256 digest"),
							},
						},
					},
				},
			},
			"descriptors": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[descriptorsModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Validators: []validator.Object{
						tfobjectvalidator.ExactlyOneOfChildren(
							path.MatchRelative().AtName("a2a_agent_card"),
							path.MatchRelative().AtName("agent_skills_definition"),
							path.MatchRelative().AtName("agui"),
							path.MatchRelative().AtName("custom"),
							path.MatchRelative().AtName("http"),
							path.MatchRelative().AtName("mcp_server"),
							path.MatchRelative().AtName("signature_agent_card"),
						),
					},
					Blocks: map[string]schema.Block{
						"a2a_agent_card": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[a2aAgentCardDescriptorModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: descriptorContentAttributes(),
								Blocks: map[string]schema.Block{
									names.AttrSource: descriptorSourceBlock(ctx),
								},
							},
						},
						"agent_skills_definition": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[agentSkillsDefinitionDescriptorModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: descriptorContentAttributes(),
								Blocks: map[string]schema.Block{
									"additional_data": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[agentSkillsAdditionalDataModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Validators: []validator.Object{
												tfobjectvalidator.AtMostOneOfChildren(
													path.MatchRelative().AtName("skill_md").AtAnyListIndex().AtName(names.AttrSource),
													path.MatchRelative().AtName("skill_package").AtAnyListIndex().AtName(names.AttrSource),
												),
											},
											Blocks: map[string]schema.Block{
												"skill_md": schema.ListNestedBlock{
													CustomType: fwtypes.NewListNestedObjectTypeOf[agentSkillsMDDescriptorModel](ctx),
													Validators: []validator.List{
														listvalidator.SizeAtMost(1),
													},
													NestedObject: schema.NestedBlockObject{
														Attributes: descriptorContentAttributes(),
														Blocks: map[string]schema.Block{
															names.AttrSource: descriptorSourceBlock(ctx),
														},
													},
												},
												"skill_package": schema.ListNestedBlock{
													CustomType: fwtypes.NewListNestedObjectTypeOf[agentSkillsPackageDescriptorModel](ctx),
													Validators: []validator.List{
														listvalidator.SizeAtMost(1),
													},
													NestedObject: schema.NestedBlockObject{
														Blocks: map[string]schema.Block{
															names.AttrSource: descriptorSourceBlock(ctx),
														},
													},
												},
												"source_configuration": schema.ListNestedBlock{
													CustomType: fwtypes.NewListNestedObjectTypeOf[agentSkillsSourceConfigurationModel](ctx),
													Validators: []validator.List{
														listvalidator.SizeAtMost(1),
													},
													NestedObject: schema.NestedBlockObject{
														Validators: []validator.Object{
															tfobjectvalidator.ExactlyOneOfChildren(
																path.MatchRelative().AtName("s3"),
															),
														},
														Blocks: map[string]schema.Block{
															"s3": schema.ListNestedBlock{
																CustomType: fwtypes.NewListNestedObjectTypeOf[s3SourceConfigurationModel](ctx),
																Validators: []validator.List{
																	listvalidator.SizeAtMost(1),
																},
																NestedObject: schema.NestedBlockObject{
																	Attributes: map[string]schema.Attribute{
																		// The registry drops an empty s3 block.
																		"bucket_owner_account_id": schema.StringAttribute{
																			Required: true,
																			Validators: []validator.String{
																				fwvalidators.AWSAccountID(),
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
									},
								},
							},
						},
						"agui": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[sourceOnlyDescriptorModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									names.AttrSource: descriptorSourceBlock(ctx),
								},
							},
						},
						"custom": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[customDescriptorModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: map[string]schema.Attribute{
									"data": schema.StringAttribute{
										Optional: true,
									},
								},
							},
						},
						"http": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[sourceOnlyDescriptorModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									names.AttrSource: descriptorSourceBlock(ctx),
								},
							},
						},
						"mcp_server": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[mcpServerDescriptorModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: descriptorContentAttributes(),
								Blocks: map[string]schema.Block{
									"additional_data": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[mcpServerAdditionalDataModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Blocks: map[string]schema.Block{
												// The registry drops an empty additional_data block.
												"tools": schema.ListNestedBlock{
													CustomType: fwtypes.NewListNestedObjectTypeOf[mcpToolsDescriptorModel](ctx),
													Validators: []validator.List{
														listvalidator.IsRequired(),
														listvalidator.SizeAtMost(1),
													},
													NestedObject: schema.NestedBlockObject{
														Attributes: descriptorContentAttributes(),
													},
												},
											},
										},
									},
									names.AttrSource: descriptorSourceBlock(ctx),
								},
							},
						},
						"signature_agent_card": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[signatureAgentCardDescriptorModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Attributes: descriptorContentAttributes(),
								Blocks: map[string]schema.Block{
									"additional_data": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[signatureAgentCardAdditionalDataModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												// The registry drops an empty additional_data block.
												"category": schema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.BotCategory](),
													Required:   true,
												},
											},
										},
									},
									names.AttrSource: descriptorSourceBlock(ctx),
								},
							},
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

func (r *registryRecordResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data registryRecordResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	skillMD, skillPackage, d := skillDescriptors(ctx, data.Descriptors)
	if d.HasError() {
		// Only a block repeated beyond its size limit fails here, which the schema validators already report.
		return
	}

	skillMDData := skillMD != nil && isKnownAndNotNull(skillMD.Data)
	skillPackageSource := skillPackage != nil && hasElements(skillPackage.Source)

	// A synchronized skill package writes the SKILL.md content.
	if skillMDData && skillPackageSource {
		resp.Diagnostics.AddAttributeError(path.Root("descriptors").AtListIndex(0).AtName("agent_skills_definition").AtListIndex(0).AtName("additional_data").AtListIndex(0).AtName("skill_md").AtListIndex(0).AtName("data"), "Conflicting configuration",
			"descriptors.agent_skills_definition.additional_data.skill_md.data can't be combined with skill_package.source.")
	}

	if !hasElements(data.Artifact) {
		return
	}

	// An uploaded skill package can't be combined with a skill source or new SKILL.md content.
	if skillMD != nil && (hasElements(skillMD.Source) || skillMDData) {
		resp.Diagnostics.AddAttributeError(path.Root("artifact"), "Conflicting configuration",
			"artifact can't be combined with descriptors.agent_skills_definition.additional_data.skill_md.source or skill_md.data.")
	}
	if skillPackageSource {
		resp.Diagnostics.AddAttributeError(path.Root("artifact"), "Conflicting configuration",
			"artifact can't be combined with descriptors.agent_skills_definition.additional_data.skill_package.source.")
	}
}

func (r *registryRecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan registryRecordResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().AgentRegistryClient(ctx)

	name := fwflex.StringValueFromFramework(ctx, plan.Name)
	var input agentregistrycontrol.CreateRegistryRecordInput
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	// Additional fields.
	input.ClientToken = aws.String(create.UniqueId(ctx))
	input.RegistryId = fwflex.StringFromFramework(ctx, plan.RegistryID)
	input.Tags = getTagsIn(ctx)

	if hasElements(plan.Artifact) {
		artifact, d := readArtifact(ctx, plan.Artifact)
		smerr.AddEnrich(ctx, &resp.Diagnostics, d)
		if resp.Diagnostics.HasError() {
			return
		}
		input.Artifact = artifact
	}

	createCtx := ctx
	if input.Artifact != nil {
		// The request body carries the skill package.
		createCtx = logging.MaskSensitiveValuesByKey(ctx, logging.HTTPKeyRequestBody)
	}
	out, err := conn.CreateRegistryRecord(createCtx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.Name, name)
		return
	}

	recordARN := aws.ToString(out.RecordArn)

	record, err := waitRegistryRecordCreated(ctx, conn, recordARN, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		// Taint the resource.
		resp.State.SetAttribute(ctx, path.Root("record_arn"), recordARN)
		resp.State.SetAttribute(ctx, path.Root("registry_id"), plan.RegistryID)
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	mismatch := sourceOwnedFieldMismatches(plan, record)

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, record, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(mismatch...)
}

func (r *registryRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state registryRecordResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().AgentRegistryClient(ctx)

	recordARN := fwflex.StringValueFromFramework(ctx, state.RecordARN)
	out, err := findRegistryRecordByARN(ctx, conn, recordARN)
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	// On import only the record ARN is known.
	if state.RegistryID.IsNull() {
		registryID, err := registryIdentifierFromRecordARN(recordARN, r.Meta().AccountID(ctx))
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
			return
		}
		state.RegistryID = fwflex.StringValueToFramework(ctx, registryID)
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	if isFailedRegistryRecordStatus(out.Status) {
		resp.Diagnostics.AddWarning("Registry record failed",
			fmt.Sprintf("Agent Registry Registry Record (%s) has status %s: %s. To retry, change a value, synchronize the record again, upload a changed package, or replace the resource.",
				recordARN, out.Status, aws.ToString(out.StatusReason)))
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func isFailedRegistryRecordStatus(v awstypes.RegistryRecordStatus) bool {
	return v == awstypes.RegistryRecordStatusCreateFailed || v == awstypes.RegistryRecordStatusUpdateFailed
}

func (r *registryRecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state registryRecordResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().AgentRegistryClient(ctx)

	recordARN := fwflex.StringValueFromFramework(ctx, state.RecordARN)
	registryARN, err := registryARNFromRecordARN(recordARN)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	// UpdateRegistryRecord returns ConflictException while the record is CREATING or UPDATING, for example during a sync.
	current, err := waitRegistryRecordIdle(ctx, conn, recordARN, r.UpdateTimeout(ctx, plan.Timeouts))
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	input := agentregistrycontrol.UpdateRegistryRecordInput{
		RecordId:   aws.String(recordARN),
		RegistryId: aws.String(registryARN),
	}
	var changed bool

	if !plan.Name.Equal(state.Name) {
		input.Name = fwflex.StringFromFramework(ctx, plan.Name)
		changed = true
	}

	if !plan.RecordType.Equal(state.RecordType) {
		input.RecordType = plan.RecordType.ValueEnum()
		changed = true
	}

	// The record version can't be unset.
	if isKnownAndNotNull(plan.RecordVersion) && !plan.RecordVersion.Equal(state.RecordVersion) {
		input.RecordVersion = fwflex.StringFromFramework(ctx, plan.RecordVersion)
		changed = true
	}

	if v, ok := updatedString(ctx, plan.Description, state.Description); ok {
		input.Description = &awstypes.UpdatedDescription{OptionalValue: v}
		changed = true
	}

	if v, ok := updatedString(ctx, plan.DisplayName, state.DisplayName); ok {
		input.DisplayName = &awstypes.UpdatedDisplayName{OptionalValue: v}
		changed = true
	}

	if !plan.CustomMetadata.Equal(state.CustomMetadata) {
		input.CustomMetadata = &awstypes.UpdatedCustomMetadataMap{}
		if isKnownAndNotNull(plan.CustomMetadata) {
			doc, d := plan.CustomMetadata.ToSmithyDocument(ctx)
			smerr.AddEnrich(ctx, &resp.Diagnostics, d)
			if resp.Diagnostics.HasError() {
				return
			}
			input.CustomMetadata.OptionalValue = doc
		}
		changed = true
	}

	if !plan.Descriptors.Equal(state.Descriptors) {
		v, d := updatedDescriptors(ctx, plan.Descriptors, state.Descriptors, hasElements(plan.Artifact) || hasElements(state.Artifact))
		smerr.AddEnrich(ctx, &resp.Diagnostics, d)
		if resp.Diagnostics.HasError() {
			return
		}
		if v != nil {
			input.Descriptors = v
			changed = true
		}
	}

	if !plan.Artifact.Equal(state.Artifact) {
		if !hasElements(plan.Artifact) {
			input.Artifact = &awstypes.UpdatedRegistryRecordArtifact{}
			changed = true
		} else {
			artifact, d := readArtifact(ctx, plan.Artifact)
			smerr.AddEnrich(ctx, &resp.Diagnostics, d)
			if resp.Diagnostics.HasError() {
				return
			}
			// An upload counts as a content change, which returns an approved record to DRAFT.
			// Skip it when the record already serves this package as an upload, for example after an import or a renamed file.
			digest := sha256Hex(artifact.Content)
			if v := aws.ToString(artifact.Sha256); v != "" && !strings.EqualFold(v, digest) {
				resp.Diagnostics.AddAttributeError(path.Root("artifact").AtListIndex(0).AtName("source_hash"), "Skill package digest mismatch",
					fmt.Sprintf("source_hash is %s, but the SHA-256 of the file is %s.", v, digest))
				return
			}
			if !servesUploadedPackage(current, digest) {
				input.Artifact = &awstypes.UpdatedRegistryRecordArtifact{OptionalValue: artifact}
				// An uploaded package replaces the skill sources that the record has, including any set outside Terraform.
				input.Descriptors = removeSkillSources(input.Descriptors, current)
				changed = true
			}
		}
	}

	if !plan.SynchronizationTrigger.IsNull() && !plan.SynchronizationTrigger.Equal(state.SynchronizationTrigger) {
		input.TriggerSynchronization = aws.Bool(true)
		changed = true
	}

	if changed {
		updateCtx := ctx
		if input.Artifact != nil && input.Artifact.OptionalValue != nil {
			// The request body carries the skill package.
			updateCtx = logging.MaskSensitiveValuesByKey(ctx, logging.HTTPKeyRequestBody)
		}
		if _, err := conn.UpdateRegistryRecord(updateCtx, &input); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
			return
		}
	}

	// Refresh even when only Terraform-side or tag values changed, so that computed values are known.
	var record *agentregistrycontrol.GetRegistryRecordOutput
	if changed {
		record, err = waitRegistryRecordUpdated(ctx, conn, recordARN, r.UpdateTimeout(ctx, plan.Timeouts))
	} else {
		record, err = findRegistryRecordByARN(ctx, conn, recordARN)
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	mismatch := sourceOwnedFieldMismatches(plan, record)

	smerr.AddEnrich(ctx, &resp.Diagnostics, r.flatten(ctx, record, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	resp.Diagnostics.Append(mismatch...)
}

func (r *registryRecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state registryRecordResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().AgentRegistryClient(ctx)

	recordARN := fwflex.StringValueFromFramework(ctx, state.RecordARN)
	registryARN, err := registryARNFromRecordARN(recordARN)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	input := agentregistrycontrol.DeleteRegistryRecordInput{
		RecordId:   aws.String(recordARN),
		RegistryId: aws.String(registryARN),
	}
	timeout := r.DeleteTimeout(ctx, state.Timeouts)
	// DeleteRegistryRecord returns ConflictException while the record is CREATING or UPDATING.
	// Its other conflicts don't clear by waiting, so the call isn't retried.
	_, err = waitRegistryRecordIdle(ctx, conn, recordARN, timeout)
	if retry.NotFound(err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	_, err = conn.DeleteRegistryRecord(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}

	if _, err := waitRegistryRecordDeleted(ctx, conn, recordARN, timeout); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, recordARN)
		return
	}
}

// flatten sets data from a GetRegistryRecord response.
// Nested descriptor blocks that the configuration doesn't have are left out,
// because the registry fills some of them from a source or an uploaded skill package.
func (r *registryRecordResource) flatten(ctx context.Context, out *agentregistrycontrol.GetRegistryRecordOutput, data *registryRecordResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	// A null name means an import: there is no configuration to compare with.
	imported := data.Name.IsNull()
	priorDescriptors := data.Descriptors
	priorArtifact := data.Artifact

	diags.Append(fwflex.Flatten(ctx, out, data)...)
	if diags.HasError() {
		return diags
	}

	if imported {
		diags.Append(pruneServiceFilledDescriptors(ctx, data, out.Artifact != nil)...)
	} else {
		diags.Append(pruneDescriptors(ctx, data, priorDescriptors)...)
	}
	if diags.HasError() {
		return diags
	}

	// Detect a changed skill package by its SHA-256 digest. The presigned download URL is never stored.
	data.Artifact = priorArtifact
	if hasElements(priorArtifact) {
		artifact, d := priorArtifact.ToPtr(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return diags
		}
		if !artifact.SourceHash.IsNull() {
			var sha256 string
			if out.Artifact != nil {
				sha256 = aws.ToString(out.Artifact.Sha256)
			}
			if !strings.EqualFold(sha256, artifact.SourceHash.ValueString()) {
				artifact.SourceHash = fwflex.StringValueToFramework(ctx, sha256)
				data.Artifact, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, artifact)
				diags.Append(d...)
			}
		}
	}

	return diags
}

// sourceOwnedFieldMismatches returns errors for configured values that a synchronized source overwrote.
// Terraform can't accept a value that differs from the configuration, so the user has to change it.
func sourceOwnedFieldMismatches(plan registryRecordResourceModel, out *agentregistrycontrol.GetRegistryRecordOutput) diag.Diagnostics {
	var diags diag.Diagnostics

	for _, v := range []struct {
		attribute  string
		configured types.String
		actual     *string
	}{
		{names.AttrName, plan.Name, out.Name},
		{names.AttrDescription, plan.Description, out.Description},
		{"record_version", plan.RecordVersion, out.RecordVersion},
	} {
		if !isKnownAndNotNull(v.configured) {
			continue
		}
		if actual := aws.ToString(v.actual); actual != v.configured.ValueString() {
			diags.AddAttributeError(path.Root(v.attribute), "Value set by the record's source",
				fmt.Sprintf("The registry set %s to %q from the record's source, which differs from the configured value %q. Set %s to %q, or remove it from the configuration where the source owns it.",
					v.attribute, actual, v.configured.ValueString(), v.attribute, actual))
		}
	}

	return diags
}

func readArtifact(ctx context.Context, v fwtypes.ListNestedObjectValueOf[artifactModel]) (*awstypes.RegistryRecordArtifactUpload, diag.Diagnostics) {
	var diags diag.Diagnostics

	artifact, d := v.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || artifact == nil {
		return nil, diags
	}

	filename := artifact.Filename.ValueString()
	info, err := os.Stat(filename)
	if err != nil {
		diags.AddAttributeError(path.Root("artifact").AtListIndex(0).AtName("filename"), "Reading skill package", err.Error())
		return nil, diags
	}
	if info.Size() > maxArtifactSize {
		diags.AddAttributeError(path.Root("artifact").AtListIndex(0).AtName("filename"), "Skill package too large",
			fmt.Sprintf("%s is %d bytes; the maximum is %d bytes (5 MiB).", filename, info.Size(), maxArtifactSize))
		return nil, diags
	}

	content, err := os.ReadFile(filename)
	if err != nil {
		diags.AddAttributeError(path.Root("artifact").AtListIndex(0).AtName("filename"), "Reading skill package", err.Error())
		return nil, diags
	}

	return &awstypes.RegistryRecordArtifactUpload{
		Content: content,
		Sha256:  fwflex.StringFromFramework(ctx, artifact.SourceHash),
	}, diags
}

// servesUploadedPackage reports whether the record serves an uploaded skill package with the digest.
// A package that a sync of a source gave the record doesn't count: uploading the same file switches it to an upload.
func servesUploadedPackage(out *agentregistrycontrol.GetRegistryRecordOutput, digest string) bool {
	if out.Artifact == nil || !strings.EqualFold(aws.ToString(out.Artifact.Sha256), digest) || out.SynchronizedSource != nil {
		return false
	}
	if out.Descriptors != nil && out.Descriptors.AgentSkillsDefinition != nil {
		if v := out.Descriptors.AgentSkillsDefinition.AdditionalData; v != nil {
			if (v.SkillPackage != nil && v.SkillPackage.Source != nil) || (v.SkillMd != nil && v.SkillMd.Source != nil) {
				return false
			}
		}
	}

	return true
}

func sha256Hex(v []byte) string {
	sum := sha256.Sum256(v)
	return hex.EncodeToString(sum[:])
}

func findRegistryRecordByARN(ctx context.Context, conn *agentregistrycontrol.Client, recordARN string) (*agentregistrycontrol.GetRegistryRecordOutput, error) {
	registryARN, err := registryARNFromRecordARN(recordARN)
	if err != nil {
		return nil, smarterr.NewError(err)
	}

	// ARNs, not IDs, so that the registry owner's account is used for a record in a shared registry.
	input := agentregistrycontrol.GetRegistryRecordInput{
		RecordId:   aws.String(recordARN),
		RegistryId: aws.String(registryARN),
	}

	return findRegistryRecord(ctx, conn, &input)
}

func findRegistryRecord(ctx context.Context, conn *agentregistrycontrol.Client, input *agentregistrycontrol.GetRegistryRecordInput) (*agentregistrycontrol.GetRegistryRecordOutput, error) {
	// The response of a record with an uploaded skill package has a presigned download URL.
	out, err := conn.GetRegistryRecord(logging.MaskSensitiveValuesByKey(ctx, logging.HTTPKeyResponseBody), input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, smarterr.NewError(err)
	}

	if out == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return out, nil
}

// registryRecordSettledStatuses are the statuses in which no operation is in progress.
var registryRecordSettledStatuses = enum.Slice(
	awstypes.RegistryRecordStatusDraft,
	awstypes.RegistryRecordStatusPendingApproval,
	awstypes.RegistryRecordStatusApproved,
	awstypes.RegistryRecordStatusRejected,
	awstypes.RegistryRecordStatusDeprecated,
)

func waitRegistryRecordCreated(ctx context.Context, conn *agentregistrycontrol.Client, recordARN string, timeout time.Duration) (*agentregistrycontrol.GetRegistryRecordOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending:                   enum.Slice(awstypes.RegistryRecordStatusCreating),
		Target:                    registryRecordSettledStatuses,
		Refresh:                   statusRegistryRecord(conn, recordARN),
		Timeout:                   timeout,
		ContinuousTargetOccurence: 2,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*agentregistrycontrol.GetRegistryRecordOutput); ok {
		// A create that fails right away leaves no workflow to wait for.
		if isFailedRegistryRecordStatus(out.Status) {
			return out, smarterr.NewError(fmt.Errorf("registry record has status %s: %s", out.Status, aws.ToString(out.StatusReason)))
		}
		setRegistryRecordLastError(err, out)
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitRegistryRecordUpdated(ctx context.Context, conn *agentregistrycontrol.Client, recordARN string, timeout time.Duration) (*agentregistrycontrol.GetRegistryRecordOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending:                   enum.Slice(awstypes.RegistryRecordStatusUpdating),
		Target:                    registryRecordSettledStatuses,
		Refresh:                   statusRegistryRecord(conn, recordARN),
		Timeout:                   timeout,
		ContinuousTargetOccurence: 2,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*agentregistrycontrol.GetRegistryRecordOutput); ok {
		// A request that the registry treats as unchanged leaves a failed record failed, without a workflow.
		if isFailedRegistryRecordStatus(out.Status) {
			return out, smarterr.NewError(fmt.Errorf("registry record has status %s: %s", out.Status, aws.ToString(out.StatusReason)))
		}
		setRegistryRecordLastError(err, out)
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

// waitRegistryRecordIdle waits until no workflow runs on the record.
func waitRegistryRecordIdle(ctx context.Context, conn *agentregistrycontrol.Client, recordARN string, timeout time.Duration) (*agentregistrycontrol.GetRegistryRecordOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.RegistryRecordStatusCreating, awstypes.RegistryRecordStatusUpdating),
		Target: append(slices.Clone(registryRecordSettledStatuses), enum.Slice(
			awstypes.RegistryRecordStatusCreateFailed,
			awstypes.RegistryRecordStatusUpdateFailed,
			awstypes.RegistryRecordStatusCreatePendingAuth,
			awstypes.RegistryRecordStatusUpdatePendingAuth,
		)...),
		Refresh: statusRegistryRecord(conn, recordARN),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*agentregistrycontrol.GetRegistryRecordOutput); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func waitRegistryRecordDeleted(ctx context.Context, conn *agentregistrycontrol.Client, recordARN string, timeout time.Duration) (*agentregistrycontrol.GetRegistryRecordOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Values[awstypes.RegistryRecordStatus](),
		Target:  []string{},
		Refresh: statusRegistryRecord(conn, recordARN),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if out, ok := outputRaw.(*agentregistrycontrol.GetRegistryRecordOutput); ok {
		return out, smarterr.NewError(err)
	}

	return nil, smarterr.NewError(err)
}

func setRegistryRecordLastError(err error, out *agentregistrycontrol.GetRegistryRecordOutput) {
	switch out.Status {
	case awstypes.RegistryRecordStatusCreateFailed, awstypes.RegistryRecordStatusUpdateFailed:
		retry.SetLastError(err, errors.New(aws.ToString(out.StatusReason)))
	case awstypes.RegistryRecordStatusCreatePendingAuth, awstypes.RegistryRecordStatusUpdatePendingAuth:
		retry.SetLastError(err, errors.New("the record's source needs a person to authorize access in a browser, which this resource doesn't support"))
	}
}

func statusRegistryRecord(conn *agentregistrycontrol.Client, recordARN string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		out, err := findRegistryRecordByARN(ctx, conn, recordARN)
		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", smarterr.NewError(err)
		}

		return out, string(out.Status), nil
	}
}

// parseRecordARN returns the registry ID and the record ID from a record ARN of the form
// arn:<partition>:agent-registry:<region>:<account>:registry/<registryId>/record/<recordId>.
func parseRecordARN(recordARN string) (arn.ARN, string, string, error) {
	parsed, err := arn.Parse(recordARN)
	if err != nil {
		return arn.ARN{}, "", "", fmt.Errorf("parsing registry record ARN (%s): %w", recordARN, err)
	}

	parts := strings.Split(parsed.Resource, "/")
	if len(parts) != 4 || parts[0] != "registry" || parts[2] != "record" || parts[1] == "" || parts[3] == "" {
		return arn.ARN{}, "", "", fmt.Errorf("unexpected format for registry record ARN (%s), expected arn:<partition>:agent-registry:<region>:<account>:registry/<registry-id>/record/<record-id>", recordARN)
	}

	return parsed, parts[1], parts[3], nil
}

func registryARNFromRecordARN(recordARN string) (string, error) {
	parsed, registryID, _, err := parseRecordARN(recordARN)
	if err != nil {
		return "", err
	}

	parsed.Resource = "registry/" + registryID
	return parsed.String(), nil
}

// registryIdentifierFromRecordARN returns the value to store in registry_id after an import:
// the registry ID for a registry in the caller's account, else the registry ARN.
func registryIdentifierFromRecordARN(recordARN, accountID string) (string, error) {
	parsed, registryID, _, err := parseRecordARN(recordARN)
	if err != nil {
		return "", err
	}

	if parsed.AccountID == accountID {
		return registryID, nil
	}

	parsed.Resource = "registry/" + registryID
	return parsed.String(), nil
}

// registryIDFromIdentifier returns the registry ID from a registry ID or ARN.
func registryIDFromIdentifier(v string) string {
	if !arn.IsARN(v) {
		return v
	}

	parsed, err := arn.Parse(v)
	if err != nil {
		return v
	}

	return strings.TrimPrefix(parsed.Resource, "registry/")
}

func hasElements[T any](v fwtypes.ListNestedObjectValueOf[T]) bool {
	return !v.IsNull() && !v.IsUnknown() && v.Length(fwtypes.CollectionLengthUnhandledAsZero) > 0
}

func isKnownAndNotNull(v attr.Value) bool {
	return !v.IsNull() && !v.IsUnknown()
}

// updatedString reports whether a PATCH-style update must send a string, and the value to send (nil removes it).
// An unknown planned value is never sent: it is Computed and the registry keeps its value.
func updatedString(ctx context.Context, plan, state types.String) (*string, bool) {
	if plan.IsUnknown() || plan.Equal(state) {
		return nil, false
	}

	return fwflex.StringFromFramework(ctx, plan), true
}

func skillDescriptors(ctx context.Context, descriptors fwtypes.ListNestedObjectValueOf[descriptorsModel]) (*agentSkillsMDDescriptorModel, *agentSkillsPackageDescriptorModel, diag.Diagnostics) {
	d, diags := descriptors.ToPtr(ctx)
	if diags.HasError() || d == nil {
		return nil, nil, diags
	}
	skills, diags := d.AgentSkillsDefinition.ToPtr(ctx)
	if diags.HasError() || skills == nil {
		return nil, nil, diags
	}
	additionalData, diags := skills.AdditionalData.ToPtr(ctx)
	if diags.HasError() || additionalData == nil {
		return nil, nil, diags
	}
	skillMD, diags := additionalData.SkillMD.ToPtr(ctx)
	if diags.HasError() {
		return nil, nil, diags
	}
	skillPackage, diags := additionalData.SkillPackage.ToPtr(ctx)

	return skillMD, skillPackage, diags
}

type registryRecordResourceModel struct {
	framework.WithRegionModel
	Artifact                             fwtypes.ListNestedObjectValueOf[artifactModel]                    `tfsdk:"artifact" autoflex:"-"`
	CreatedAt                            timetypes.RFC3339                                                 `tfsdk:"created_at"`
	CreatedBy                            types.String                                                      `tfsdk:"created_by"`
	CreatedByAutoDetection               types.Bool                                                        `tfsdk:"created_by_auto_detection"`
	CustomMetadata                       fwtypes.SmithyJSON[document.Interface]                            `tfsdk:"custom_metadata"`
	CustomMetadataSchemaComplianceStatus fwtypes.StringEnum[awstypes.CustomMetadataSchemaComplianceStatus] `tfsdk:"custom_metadata_schema_compliance_status"`
	Description                          types.String                                                      `tfsdk:"description"`
	Descriptors                          fwtypes.ListNestedObjectValueOf[descriptorsModel]                 `tfsdk:"descriptors"`
	DisplayName                          types.String                                                      `tfsdk:"display_name"`
	Name                                 types.String                                                      `tfsdk:"name"`
	RecordARN                            types.String                                                      `tfsdk:"record_arn"`
	RecordID                             types.String                                                      `tfsdk:"record_id"`
	RecordType                           fwtypes.StringEnum[awstypes.RecordType]                           `tfsdk:"record_type"`
	RecordVersion                        types.String                                                      `tfsdk:"record_version"`
	RegistryARN                          types.String                                                      `tfsdk:"registry_arn"`
	RegistryID                           types.String                                                      `tfsdk:"registry_id" autoflex:"-"`
	Status                               fwtypes.StringEnum[awstypes.RegistryRecordStatus]                 `tfsdk:"status"`
	StatusReason                         types.String                                                      `tfsdk:"status_reason"`
	SynchronizationTrigger               types.String                                                      `tfsdk:"synchronization_trigger" autoflex:"-"`
	SynchronizedSource                   fwtypes.ListNestedObjectValueOf[synchronizedSourceModel]          `tfsdk:"synchronized_source"`
	Tags                                 tftags.Map                                                        `tfsdk:"tags"`
	TagsAll                              tftags.Map                                                        `tfsdk:"tags_all"`
	Timeouts                             timeouts.Value                                                    `tfsdk:"timeouts"`
	UpdatedAt                            timetypes.RFC3339                                                 `tfsdk:"updated_at"`
}

type artifactModel struct {
	Filename   types.String `tfsdk:"filename"`
	SourceHash types.String `tfsdk:"source_hash"`
}

type descriptorsModel struct {
	A2AAgentCard          fwtypes.ListNestedObjectValueOf[a2aAgentCardDescriptorModel]          `tfsdk:"a2a_agent_card"`
	AgentSkillsDefinition fwtypes.ListNestedObjectValueOf[agentSkillsDefinitionDescriptorModel] `tfsdk:"agent_skills_definition"`
	AGUI                  fwtypes.ListNestedObjectValueOf[sourceOnlyDescriptorModel]            `tfsdk:"agui"`
	Custom                fwtypes.ListNestedObjectValueOf[customDescriptorModel]                `tfsdk:"custom"`
	HTTP                  fwtypes.ListNestedObjectValueOf[sourceOnlyDescriptorModel]            `tfsdk:"http"`
	MCPServer             fwtypes.ListNestedObjectValueOf[mcpServerDescriptorModel]             `tfsdk:"mcp_server"`
	SignatureAgentCard    fwtypes.ListNestedObjectValueOf[signatureAgentCardDescriptorModel]    `tfsdk:"signature_agent_card"`
}

type a2aAgentCardDescriptorModel struct {
	Data              types.String                                           `tfsdk:"data"`
	DataSchemaVersion types.String                                           `tfsdk:"data_schema_version"`
	Source            fwtypes.ListNestedObjectValueOf[descriptorSourceModel] `tfsdk:"source"`
}

type agentSkillsDefinitionDescriptorModel struct {
	AdditionalData    fwtypes.ListNestedObjectValueOf[agentSkillsAdditionalDataModel] `tfsdk:"additional_data"`
	Data              types.String                                                    `tfsdk:"data"`
	DataSchemaVersion types.String                                                    `tfsdk:"data_schema_version"`
}

type agentSkillsAdditionalDataModel struct {
	SkillMD             fwtypes.ListNestedObjectValueOf[agentSkillsMDDescriptorModel]        `tfsdk:"skill_md"`
	SkillPackage        fwtypes.ListNestedObjectValueOf[agentSkillsPackageDescriptorModel]   `tfsdk:"skill_package"`
	SourceConfiguration fwtypes.ListNestedObjectValueOf[agentSkillsSourceConfigurationModel] `tfsdk:"source_configuration"`
}

type agentSkillsMDDescriptorModel struct {
	Data              types.String                                           `tfsdk:"data"`
	DataSchemaVersion types.String                                           `tfsdk:"data_schema_version"`
	Source            fwtypes.ListNestedObjectValueOf[descriptorSourceModel] `tfsdk:"source"`
}

type agentSkillsPackageDescriptorModel struct {
	Source fwtypes.ListNestedObjectValueOf[descriptorSourceModel] `tfsdk:"source"`
}

type agentSkillsSourceConfigurationModel struct {
	S3 fwtypes.ListNestedObjectValueOf[s3SourceConfigurationModel] `tfsdk:"s3"`
}

var (
	_ fwflex.Expander  = agentSkillsSourceConfigurationModel{}
	_ fwflex.Flattener = &agentSkillsSourceConfigurationModel{}
)

func (m *agentSkillsSourceConfigurationModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics
	m.S3 = fwtypes.NewListNestedObjectValueOfNull[s3SourceConfigurationModel](ctx)

	switch t := v.(type) {
	case awstypes.AgentSkillsSourceConfigurationMemberS3:
		var model s3SourceConfigurationModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}
		var d diag.Diagnostics
		m.S3, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)

	default:
		// A member that this provider version doesn't know about is left null.
	}

	return diags
}

func (m agentSkillsSourceConfigurationModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics
	switch {
	case !m.S3.IsNull():
		model, d := m.S3.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() || model == nil {
			return nil, diags
		}
		var r awstypes.AgentSkillsSourceConfigurationMemberS3
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, model, &r.Value))
		return &r, diags
	}

	return nil, diags
}

type s3SourceConfigurationModel struct {
	BucketOwnerAccountID types.String `tfsdk:"bucket_owner_account_id"`
}

type customDescriptorModel struct {
	Data types.String `tfsdk:"data"`
}

type sourceOnlyDescriptorModel struct {
	Source fwtypes.ListNestedObjectValueOf[descriptorSourceModel] `tfsdk:"source"`
}

type mcpServerDescriptorModel struct {
	AdditionalData    fwtypes.ListNestedObjectValueOf[mcpServerAdditionalDataModel] `tfsdk:"additional_data"`
	Data              types.String                                                  `tfsdk:"data"`
	DataSchemaVersion types.String                                                  `tfsdk:"data_schema_version"`
	Source            fwtypes.ListNestedObjectValueOf[descriptorSourceModel]        `tfsdk:"source"`
}

type mcpServerAdditionalDataModel struct {
	Tools fwtypes.ListNestedObjectValueOf[mcpToolsDescriptorModel] `tfsdk:"tools"`
}

type mcpToolsDescriptorModel struct {
	Data              types.String `tfsdk:"data"`
	DataSchemaVersion types.String `tfsdk:"data_schema_version"`
}

type signatureAgentCardDescriptorModel struct {
	AdditionalData    fwtypes.ListNestedObjectValueOf[signatureAgentCardAdditionalDataModel] `tfsdk:"additional_data"`
	Data              types.String                                                           `tfsdk:"data"`
	DataSchemaVersion types.String                                                           `tfsdk:"data_schema_version"`
	Source            fwtypes.ListNestedObjectValueOf[descriptorSourceModel]                 `tfsdk:"source"`
}

type signatureAgentCardAdditionalDataModel struct {
	Category fwtypes.StringEnum[awstypes.BotCategory] `tfsdk:"category"`
}

type descriptorSourceModel struct {
	FromURL fwtypes.ListNestedObjectValueOf[fromURLSourceModel] `tfsdk:"from_url"`
}

type fromURLSourceModel struct {
	CredentialProviderConfigurations fwtypes.ListNestedObjectValueOf[credentialProviderConfigurationModel] `tfsdk:"credential_provider_configuration"`
	URL                              types.String                                                          `tfsdk:"url"`
}

type credentialProviderConfigurationModel struct {
	CredentialProvider     fwtypes.ListNestedObjectValueOf[credentialProviderModel]          `tfsdk:"credential_provider"`
	CredentialProviderType fwtypes.StringEnum[awstypes.RegistryRecordCredentialProviderType] `tfsdk:"credential_provider_type"`
}

type credentialProviderModel struct {
	IAMCredentialProvider   fwtypes.ListNestedObjectValueOf[iamCredentialProviderModel]   `tfsdk:"iam_credential_provider"`
	OAuthCredentialProvider fwtypes.ListNestedObjectValueOf[oauthCredentialProviderModel] `tfsdk:"oauth_credential_provider"`
}

var (
	_ fwflex.Expander  = credentialProviderModel{}
	_ fwflex.Flattener = &credentialProviderModel{}
)

func (m *credentialProviderModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics
	m.IAMCredentialProvider = fwtypes.NewListNestedObjectValueOfNull[iamCredentialProviderModel](ctx)
	m.OAuthCredentialProvider = fwtypes.NewListNestedObjectValueOfNull[oauthCredentialProviderModel](ctx)

	switch t := v.(type) {
	case awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider:
		var model iamCredentialProviderModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}
		var d diag.Diagnostics
		m.IAMCredentialProvider, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)

	case awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider:
		var model oauthCredentialProviderModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}
		var d diag.Diagnostics
		m.OAuthCredentialProvider, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)

	default:
		// A member that this provider version doesn't know about is left null.
	}

	return diags
}

func (m credentialProviderModel) Expand(ctx context.Context) (any, diag.Diagnostics) {
	var diags diag.Diagnostics
	switch {
	case hasElements(m.IAMCredentialProvider):
		model, d := m.IAMCredentialProvider.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}
		var r awstypes.RegistryRecordCredentialProviderUnionMemberIamCredentialProvider
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, model, &r.Value))
		return &r, diags

	case hasElements(m.OAuthCredentialProvider):
		model, d := m.OAuthCredentialProvider.ToPtr(ctx)
		smerr.AddEnrich(ctx, &diags, d)
		if diags.HasError() {
			return nil, diags
		}
		var r awstypes.RegistryRecordCredentialProviderUnionMemberOauthCredentialProvider
		smerr.AddEnrich(ctx, &diags, fwflex.Expand(ctx, model, &r.Value))
		return &r, diags
	}

	return nil, diags
}

type iamCredentialProviderModel struct {
	Region  types.String `tfsdk:"region"`
	RoleARN fwtypes.ARN  `tfsdk:"role_arn"`
	Service types.String `tfsdk:"service"`
}

type oauthCredentialProviderModel struct {
	GrantType   fwtypes.StringEnum[awstypes.RegistryRecordOAuthGrantType] `tfsdk:"grant_type"`
	ProviderARN fwtypes.ARN                                               `tfsdk:"provider_arn"`
	Scopes      fwtypes.ListOfString                                      `tfsdk:"scopes"`
}

type synchronizedSourceModel struct {
	GitHub fwtypes.ListNestedObjectValueOf[gitHubSynchronizedSourceModel] `tfsdk:"github"`
	S3     fwtypes.ListNestedObjectValueOf[s3SynchronizedSourceModel]     `tfsdk:"s3"`
}

var _ fwflex.Flattener = &synchronizedSourceModel{}

func (m *synchronizedSourceModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics
	m.GitHub = fwtypes.NewListNestedObjectValueOfNull[gitHubSynchronizedSourceModel](ctx)
	m.S3 = fwtypes.NewListNestedObjectValueOfNull[s3SynchronizedSourceModel](ctx)

	switch t := v.(type) {
	case awstypes.RegistryRecordSynchronizedSourceMemberGitHub:
		var model gitHubSynchronizedSourceModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}
		var d diag.Diagnostics
		m.GitHub, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)

	case awstypes.RegistryRecordSynchronizedSourceMemberS3:
		var model s3SynchronizedSourceModel
		smerr.AddEnrich(ctx, &diags, fwflex.Flatten(ctx, t.Value, &model))
		if diags.HasError() {
			return diags
		}
		var d diag.Diagnostics
		m.S3, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, &model)
		smerr.AddEnrich(ctx, &diags, d)

	default:
		// A member that this provider version doesn't know about is left null.
	}

	return diags
}

type gitHubSynchronizedSourceModel struct {
	CommitID       types.String      `tfsdk:"commit_id"`
	SynchronizedAt timetypes.RFC3339 `tfsdk:"synchronized_at"`
	URL            types.String      `tfsdk:"url"`
}

type s3SynchronizedSourceModel struct {
	ETag           types.String      `tfsdk:"etag"`
	SynchronizedAt timetypes.RFC3339 `tfsdk:"synchronized_at"`
	URL            types.String      `tfsdk:"url"`
	VersionID      types.String      `tfsdk:"version_id"`
}

// updatedBlock reports whether a PATCH-style update must send a nested block.
// It returns send=false to keep the block, send=true with nil fields to remove it,
// and send=true with fields to change it. fields builds the changed members from the
// planned and prior values; for a new block the prior value is the zero value.
func updatedBlock[M, F any](ctx context.Context, diags *diag.Diagnostics, plan, state fwtypes.ListNestedObjectValueOf[M], fields func(p, s *M) (*F, bool)) (*F, bool) {
	p, d := plan.ToPtr(ctx)
	diags.Append(d...)
	s, d := state.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return nil, false
	}

	if p == nil {
		return nil, s != nil
	}

	created := s == nil
	if created {
		s = new(M)
	}

	f, changed := fields(p, s)
	if !changed && !created {
		return nil, false
	}

	return f, true
}

// updatedOwnedBlock is updatedBlock for a nested block that the registry fills from a source or an uploaded skill
// package when owned is true. The configuration doesn't set such a block, so its absence from the plan keeps it.
func updatedOwnedBlock[M, F any](ctx context.Context, diags *diag.Diagnostics, owned bool, plan, state fwtypes.ListNestedObjectValueOf[M], fields func(p, s *M) (*F, bool)) (*F, bool) {
	if owned && !hasElements(plan) {
		return nil, false
	}

	return updatedBlock(ctx, diags, plan, state, fields)
}

// updatedSource returns the wrapper for a changed descriptor source, or nil when it is unchanged.
func updatedSource(ctx context.Context, diags *diag.Diagnostics, plan, state fwtypes.ListNestedObjectValueOf[descriptorSourceModel]) *awstypes.UpdatedDescriptorSource {
	if plan.IsUnknown() || (!hasElements(plan) && !hasElements(state)) || plan.Equal(state) {
		return nil
	}

	out := &awstypes.UpdatedDescriptorSource{}
	if hasElements(plan) {
		var source awstypes.DescriptorSource
		diags.Append(fwflex.Expand(ctx, plan, &source)...)
		out.OptionalValue = &source
	}

	return out
}

// updatedContent sets the PATCH wrappers for changed "data" and "data_schema_version" values.
func updatedContent(ctx context.Context, planData, stateData, planVersion, stateVersion types.String) (*awstypes.UpdatedDescriptorData, *awstypes.UpdatedDataSchemaVersion, bool) {
	var data *awstypes.UpdatedDescriptorData
	var version *awstypes.UpdatedDataSchemaVersion

	if v, ok := updatedString(ctx, planData, stateData); ok {
		data = &awstypes.UpdatedDescriptorData{OptionalValue: v}
	}
	if v, ok := updatedString(ctx, planVersion, stateVersion); ok {
		version = &awstypes.UpdatedDataSchemaVersion{OptionalValue: v}
	}

	return data, version, data != nil || version != nil
}

// updatedDescriptors returns the descriptors patch. artifactBacked reports whether the record has an uploaded skill package.
func updatedDescriptors(ctx context.Context, plan, state fwtypes.ListNestedObjectValueOf[descriptorsModel], artifactBacked bool) (*awstypes.UpdatedDescriptors, diag.Diagnostics) {
	var diags diag.Diagnostics

	f, send := updatedBlock(ctx, &diags, plan, state, func(p, s *descriptorsModel) (*awstypes.UpdatedDescriptorsFields, bool) {
		var changed bool
		out := &awstypes.UpdatedDescriptorsFields{}

		if f, send := updatedBlock(ctx, &diags, p.A2AAgentCard, s.A2AAgentCard, func(p, s *a2aAgentCardDescriptorModel) (*awstypes.UpdatedA2aAgentCardDescriptorFields, bool) {
			out := &awstypes.UpdatedA2aAgentCardDescriptorFields{}
			var changed bool
			out.Data, out.DataSchemaVersion, changed = updatedContent(ctx, p.Data, s.Data, p.DataSchemaVersion, s.DataSchemaVersion)
			if out.Source = updatedSource(ctx, &diags, p.Source, s.Source); out.Source != nil {
				changed = true
			}
			return out, changed
		}); send {
			out.A2aAgentCard, changed = &awstypes.UpdatedA2aAgentCardDescriptor{OptionalValue: f}, true
		}

		if f, send := updatedBlock(ctx, &diags, p.AgentSkillsDefinition, s.AgentSkillsDefinition, func(p, s *agentSkillsDefinitionDescriptorModel) (*awstypes.UpdatedAgentSkillsDefinitionDescriptorFields, bool) {
			out := &awstypes.UpdatedAgentSkillsDefinitionDescriptorFields{}
			var changed bool
			out.Data, out.DataSchemaVersion, changed = updatedContent(ctx, p.Data, s.Data, p.DataSchemaVersion, s.DataSchemaVersion)
			// An uploaded package writes only skill_md, so without additional_data in the plan the removal of
			// the other blocks that state holds is still sent.
			planAdditionalData := p.AdditionalData
			if artifactBacked && !hasElements(planAdditionalData) && hasElements(s.AdditionalData) {
				planAdditionalData = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &agentSkillsAdditionalDataModel{
					SkillMD:             fwtypes.NewListNestedObjectValueOfNull[agentSkillsMDDescriptorModel](ctx),
					SkillPackage:        fwtypes.NewListNestedObjectValueOfNull[agentSkillsPackageDescriptorModel](ctx),
					SourceConfiguration: fwtypes.NewListNestedObjectValueOfNull[agentSkillsSourceConfigurationModel](ctx),
				})
			}
			if f, send := updatedBlock(ctx, &diags, planAdditionalData, s.AdditionalData, func(p, s *agentSkillsAdditionalDataModel) (*awstypes.UpdatedAgentSkillsAdditionalDataFields, bool) {
				return updatedAgentSkillsAdditionalDataFields(ctx, &diags, p, s, artifactBacked)
			}); send {
				out.AdditionalData, changed = &awstypes.UpdatedAgentSkillsAdditionalData{OptionalValue: f}, true
			}
			return out, changed
		}); send {
			out.AgentSkillsDefinition, changed = &awstypes.UpdatedAgentSkillsDefinitionDescriptor{OptionalValue: f}, true
		}

		if f, send := updatedBlock(ctx, &diags, p.AGUI, s.AGUI, func(p, s *sourceOnlyDescriptorModel) (*awstypes.UpdatedAgUiDescriptorFields, bool) {
			source := updatedSource(ctx, &diags, p.Source, s.Source)
			return &awstypes.UpdatedAgUiDescriptorFields{Source: source}, source != nil
		}); send {
			out.Agui, changed = &awstypes.UpdatedAgUiDescriptor{OptionalValue: f}, true
		}

		if f, send := updatedBlock(ctx, &diags, p.Custom, s.Custom, func(p, s *customDescriptorModel) (*awstypes.UpdatedCustomDescriptorFields, bool) {
			v, ok := updatedString(ctx, p.Data, s.Data)
			if !ok {
				return &awstypes.UpdatedCustomDescriptorFields{}, false
			}
			return &awstypes.UpdatedCustomDescriptorFields{Data: &awstypes.UpdatedDescriptorData{OptionalValue: v}}, true
		}); send {
			out.Custom, changed = &awstypes.UpdatedCustomDescriptor{OptionalValue: f}, true
		}

		if f, send := updatedBlock(ctx, &diags, p.HTTP, s.HTTP, func(p, s *sourceOnlyDescriptorModel) (*awstypes.UpdatedHttpDescriptorFields, bool) {
			source := updatedSource(ctx, &diags, p.Source, s.Source)
			return &awstypes.UpdatedHttpDescriptorFields{Source: source}, source != nil
		}); send {
			out.Http, changed = &awstypes.UpdatedHttpDescriptor{OptionalValue: f}, true
		}

		if f, send := updatedBlock(ctx, &diags, p.MCPServer, s.MCPServer, func(p, s *mcpServerDescriptorModel) (*awstypes.UpdatedMcpServerDescriptorFields, bool) {
			out := &awstypes.UpdatedMcpServerDescriptorFields{}
			var changed bool
			out.Data, out.DataSchemaVersion, changed = updatedContent(ctx, p.Data, s.Data, p.DataSchemaVersion, s.DataSchemaVersion)
			if out.Source = updatedSource(ctx, &diags, p.Source, s.Source); out.Source != nil {
				changed = true
			}
			// A sync from the source writes additional_data, which state holds only when the configuration has it,
			// so a block in state that the plan doesn't have is removed.
			if f, send := updatedBlock(ctx, &diags, p.AdditionalData, s.AdditionalData, func(p, s *mcpServerAdditionalDataModel) (*awstypes.UpdatedMcpServerAdditionalDataFields, bool) {
				f, send := updatedBlock(ctx, &diags, p.Tools, s.Tools, func(p, s *mcpToolsDescriptorModel) (*awstypes.UpdatedMcpToolsDescriptorFields, bool) {
					out := &awstypes.UpdatedMcpToolsDescriptorFields{}
					var changed bool
					out.Data, out.DataSchemaVersion, changed = updatedContent(ctx, p.Data, s.Data, p.DataSchemaVersion, s.DataSchemaVersion)
					return out, changed
				})
				if !send {
					return &awstypes.UpdatedMcpServerAdditionalDataFields{}, false
				}
				return &awstypes.UpdatedMcpServerAdditionalDataFields{Tools: &awstypes.UpdatedMcpToolsDescriptor{OptionalValue: f}}, true
			}); send {
				out.AdditionalData, changed = &awstypes.UpdatedMcpServerAdditionalData{OptionalValue: f}, true
			}
			return out, changed
		}); send {
			out.McpServer, changed = &awstypes.UpdatedMcpServerDescriptor{OptionalValue: f}, true
		}

		if f, send := updatedBlock(ctx, &diags, p.SignatureAgentCard, s.SignatureAgentCard, func(p, s *signatureAgentCardDescriptorModel) (*awstypes.UpdatedSignatureAgentCardDescriptorFields, bool) {
			out := &awstypes.UpdatedSignatureAgentCardDescriptorFields{}
			var changed bool
			out.Data, out.DataSchemaVersion, changed = updatedContent(ctx, p.Data, s.Data, p.DataSchemaVersion, s.DataSchemaVersion)
			if out.Source = updatedSource(ctx, &diags, p.Source, s.Source); out.Source != nil {
				changed = true
			}
			if f, send := updatedBlock(ctx, &diags, p.AdditionalData, s.AdditionalData, func(p, s *signatureAgentCardAdditionalDataModel) (*awstypes.UpdatedSignatureAgentCardAdditionalDataFields, bool) {
				if p.Category.IsUnknown() || p.Category.Equal(s.Category) {
					return &awstypes.UpdatedSignatureAgentCardAdditionalDataFields{}, false
				}
				return &awstypes.UpdatedSignatureAgentCardAdditionalDataFields{
					Category: &awstypes.UpdatedBotCategory{OptionalValue: p.Category.ValueEnum()},
				}, true
			}); send {
				out.AdditionalData, changed = &awstypes.UpdatedSignatureAgentCardAdditionalData{OptionalValue: f}, true
			}
			return out, changed
		}); send {
			out.SignatureAgentCard, changed = &awstypes.UpdatedSignatureAgentCardDescriptor{OptionalValue: f}, true
		}

		return out, changed
	})
	if diags.HasError() || !send {
		return nil, diags
	}

	return &awstypes.UpdatedDescriptors{OptionalValue: f}, diags
}

func updatedAgentSkillsAdditionalDataFields(ctx context.Context, diags *diag.Diagnostics, p, s *agentSkillsAdditionalDataModel, artifactBacked bool) (*awstypes.UpdatedAgentSkillsAdditionalDataFields, bool) {
	var changed bool
	out := &awstypes.UpdatedAgentSkillsAdditionalDataFields{}

	// A sync of the skill package, or an uploaded package, writes skill_md.
	if f, send := updatedOwnedBlock(ctx, diags, artifactBacked || hasElements(p.SkillPackage), p.SkillMD, s.SkillMD, func(p, s *agentSkillsMDDescriptorModel) (*awstypes.UpdatedAgentSkillsMdDescriptorFields, bool) {
		out := &awstypes.UpdatedAgentSkillsMdDescriptorFields{}
		var changed bool
		out.Data, out.DataSchemaVersion, changed = updatedContent(ctx, p.Data, s.Data, p.DataSchemaVersion, s.DataSchemaVersion)
		if out.Source = updatedSource(ctx, diags, p.Source, s.Source); out.Source != nil {
			changed = true
		}
		return out, changed
	}); send {
		out.SkillMd, changed = &awstypes.UpdatedAgentSkillsMdDescriptor{OptionalValue: f}, true
	}

	// The skill package and the source configuration are replaced as a whole.
	if (hasElements(p.SkillPackage) || hasElements(s.SkillPackage)) && !p.SkillPackage.Equal(s.SkillPackage) {
		out.SkillPackage, changed = &awstypes.UpdatedAgentSkillsPackageDescriptor{}, true
		if hasElements(p.SkillPackage) {
			var v awstypes.AgentSkillsPackageDescriptor
			diags.Append(fwflex.Expand(ctx, p.SkillPackage, &v)...)
			out.SkillPackage.OptionalValue = &v
		}
	}

	if (hasElements(p.SourceConfiguration) || hasElements(s.SourceConfiguration)) && !p.SourceConfiguration.Equal(s.SourceConfiguration) {
		out.SourceConfiguration, changed = &awstypes.UpdatedAgentSkillsSourceConfiguration{}, true
		if hasElements(p.SourceConfiguration) {
			m, d := p.SourceConfiguration.ToPtr(ctx)
			diags.Append(d...)
			if m != nil {
				v, d := m.Expand(ctx)
				diags.Append(d...)
				if v, ok := v.(awstypes.AgentSkillsSourceConfiguration); ok {
					out.SourceConfiguration.OptionalValue = v
				}
			}
		}
	}

	return out, changed
}

// removeSkillSources adds to a descriptors patch the removal of the skill package source, the SKILL.md source and the
// source configuration that the record has. SKILL.md content is left to the uploaded package.
// A block that the patch already sets or removes is left as it is.
func removeSkillSources(v *awstypes.UpdatedDescriptors, out *agentregistrycontrol.GetRegistryRecordOutput) *awstypes.UpdatedDescriptors {
	if out == nil || out.Descriptors == nil || out.Descriptors.AgentSkillsDefinition == nil || out.Descriptors.AgentSkillsDefinition.AdditionalData == nil {
		return v
	}
	current := out.Descriptors.AgentSkillsDefinition.AdditionalData
	hasSkillMDSource := current.SkillMd != nil && current.SkillMd.Source != nil
	if current.SkillPackage == nil && !hasSkillMDSource && current.SourceConfiguration == nil {
		return v
	}

	// A nil OptionalValue in a present wrapper removes the block, so there is nothing to add below it.
	if v == nil {
		v = &awstypes.UpdatedDescriptors{OptionalValue: &awstypes.UpdatedDescriptorsFields{}}
	}
	if v.OptionalValue == nil {
		return v
	}
	if v.OptionalValue.AgentSkillsDefinition == nil {
		v.OptionalValue.AgentSkillsDefinition = &awstypes.UpdatedAgentSkillsDefinitionDescriptor{OptionalValue: &awstypes.UpdatedAgentSkillsDefinitionDescriptorFields{}}
	}
	skills := v.OptionalValue.AgentSkillsDefinition.OptionalValue
	if skills == nil {
		return v
	}
	if skills.AdditionalData == nil {
		skills.AdditionalData = &awstypes.UpdatedAgentSkillsAdditionalData{OptionalValue: &awstypes.UpdatedAgentSkillsAdditionalDataFields{}}
	}
	additionalData := skills.AdditionalData.OptionalValue
	if additionalData == nil {
		return v
	}

	if current.SkillPackage != nil && additionalData.SkillPackage == nil {
		additionalData.SkillPackage = &awstypes.UpdatedAgentSkillsPackageDescriptor{}
	}
	if current.SourceConfiguration != nil && additionalData.SourceConfiguration == nil {
		additionalData.SourceConfiguration = &awstypes.UpdatedAgentSkillsSourceConfiguration{}
	}
	if hasSkillMDSource {
		if additionalData.SkillMd == nil {
			additionalData.SkillMd = &awstypes.UpdatedAgentSkillsMdDescriptor{OptionalValue: &awstypes.UpdatedAgentSkillsMdDescriptorFields{}}
		}
		if f := additionalData.SkillMd.OptionalValue; f != nil && f.Source == nil {
			f.Source = &awstypes.UpdatedDescriptorSource{}
		}
	}

	return v
}

// pruneList returns null when the prior value has no element, else the current value.
func pruneList[T any](ctx context.Context, current, prior fwtypes.ListNestedObjectValueOf[T]) fwtypes.ListNestedObjectValueOf[T] {
	if !hasElements(prior) {
		return fwtypes.NewListNestedObjectValueOfNull[T](ctx)
	}

	return current
}

// pruneNested applies prune to the single elements of current and prior, when both have one.
func pruneNested[T any](ctx context.Context, diags *diag.Diagnostics, current, prior fwtypes.ListNestedObjectValueOf[T], prune func(c, p *T)) fwtypes.ListNestedObjectValueOf[T] {
	current = pruneList(ctx, current, prior)
	c, d := current.ToPtr(ctx)
	diags.Append(d...)
	p, d := prior.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || c == nil || p == nil {
		return current
	}

	prune(c, p)

	current, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, c)
	diags.Append(d...)

	return current
}

// pruneServiceFilledDescriptors removes, after an import, the nested descriptor blocks that the registry fills itself:
// an MCP server's additional_data, which a sync from its source writes, and a skill's skill_md, which a sync of its
// skill package or an uploaded package writes. A configuration doesn't set them, so keeping them would plan their removal.
func pruneServiceFilledDescriptors(ctx context.Context, data *registryRecordResourceModel, hasArtifact bool) diag.Diagnostics {
	var diags diag.Diagnostics

	descriptors, d := data.Descriptors.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() || descriptors == nil {
		return diags
	}

	mcp, d := descriptors.MCPServer.ToPtr(ctx)
	diags.Append(d...)
	if mcp != nil && hasElements(mcp.Source) {
		mcp.AdditionalData = fwtypes.NewListNestedObjectValueOfNull[mcpServerAdditionalDataModel](ctx)
		descriptors.MCPServer, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, mcp)
		diags.Append(d...)
	}

	skills, d := descriptors.AgentSkillsDefinition.ToPtr(ctx)
	diags.Append(d...)
	if skills != nil {
		additionalData, d := skills.AdditionalData.ToPtr(ctx)
		diags.Append(d...)
		if additionalData != nil {
			skillMD, d := additionalData.SkillMD.ToPtr(ctx)
			diags.Append(d...)
			if (hasArtifact || hasElements(additionalData.SkillPackage)) && (skillMD == nil || !hasElements(skillMD.Source)) {
				additionalData.SkillMD = fwtypes.NewListNestedObjectValueOfNull[agentSkillsMDDescriptorModel](ctx)
			}
			if !hasElements(additionalData.SkillMD) && !hasElements(additionalData.SkillPackage) && !hasElements(additionalData.SourceConfiguration) {
				skills.AdditionalData = fwtypes.NewListNestedObjectValueOfNull[agentSkillsAdditionalDataModel](ctx)
			} else {
				skills.AdditionalData, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, additionalData)
				diags.Append(d...)
			}
			descriptors.AgentSkillsDefinition, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, skills)
			diags.Append(d...)
		}
	}
	if diags.HasError() {
		return diags
	}

	data.Descriptors, d = fwtypes.NewListNestedObjectValueOfPtr(ctx, descriptors)
	diags.Append(d...)

	return diags
}

// pruneDescriptors removes the descriptor blocks that the prior value doesn't have.
// The registry fills some blocks itself, for example skill_md from an uploaded skill package,
// and Terraform can't hold a block that the configuration doesn't have.
func pruneDescriptors(ctx context.Context, data *registryRecordResourceModel, prior fwtypes.ListNestedObjectValueOf[descriptorsModel]) diag.Diagnostics {
	var diags diag.Diagnostics

	data.Descriptors = pruneNested(ctx, &diags, data.Descriptors, prior, func(c, p *descriptorsModel) {
		c.A2AAgentCard = pruneNested(ctx, &diags, c.A2AAgentCard, p.A2AAgentCard, func(c, p *a2aAgentCardDescriptorModel) {
			c.Source = pruneList(ctx, c.Source, p.Source)
		})
		c.AgentSkillsDefinition = pruneNested(ctx, &diags, c.AgentSkillsDefinition, p.AgentSkillsDefinition, func(c, p *agentSkillsDefinitionDescriptorModel) {
			c.AdditionalData = pruneNested(ctx, &diags, c.AdditionalData, p.AdditionalData, func(c, p *agentSkillsAdditionalDataModel) {
				c.SkillMD = pruneNested(ctx, &diags, c.SkillMD, p.SkillMD, func(c, p *agentSkillsMDDescriptorModel) {
					c.Source = pruneList(ctx, c.Source, p.Source)
				})
				c.SkillPackage = pruneList(ctx, c.SkillPackage, p.SkillPackage)
				c.SourceConfiguration = pruneList(ctx, c.SourceConfiguration, p.SourceConfiguration)
			})
		})
		c.AGUI = pruneNested(ctx, &diags, c.AGUI, p.AGUI, func(c, p *sourceOnlyDescriptorModel) {
			c.Source = pruneList(ctx, c.Source, p.Source)
		})
		c.Custom = pruneList(ctx, c.Custom, p.Custom)
		c.HTTP = pruneNested(ctx, &diags, c.HTTP, p.HTTP, func(c, p *sourceOnlyDescriptorModel) {
			c.Source = pruneList(ctx, c.Source, p.Source)
		})
		c.MCPServer = pruneNested(ctx, &diags, c.MCPServer, p.MCPServer, func(c, p *mcpServerDescriptorModel) {
			c.AdditionalData = pruneNested(ctx, &diags, c.AdditionalData, p.AdditionalData, func(c, p *mcpServerAdditionalDataModel) {
				c.Tools = pruneList(ctx, c.Tools, p.Tools)
			})
			c.Source = pruneList(ctx, c.Source, p.Source)
		})
		c.SignatureAgentCard = pruneNested(ctx, &diags, c.SignatureAgentCard, p.SignatureAgentCard, func(c, p *signatureAgentCardDescriptorModel) {
			c.AdditionalData = pruneList(ctx, c.AdditionalData, p.AdditionalData)
			c.Source = pruneList(ctx, c.Source, p.Source)
		})
	})

	return diags
}
