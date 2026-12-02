// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package redshift

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/redshift"
	awstypes "github.com/aws/aws-sdk-go-v2/service/redshift/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	tfobjectvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/objectvalidator"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	idcApplicationRetryTimeout        = 5 * time.Minute
	idcApplicationRateExceededMessage = "Rate exceeded"
)

// @FrameworkResource("aws_redshift_idc_application", name="IDC Application")
// @Tags(identifierAttribute="redshift_idc_application_arn")
// @Testing(tagsTest=false)
func newIDCApplicationResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &idcApplicationResource{}

	return r, nil
}

type idcApplicationResource struct {
	framework.ResourceWithModel[idcApplicationResourceModel]
}

func (r *idcApplicationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"application_type": schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.ApplicationType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			names.AttrIAMRoleARN: schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
			},
			"idc_display_name": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 127),
					lazystringvalidator.RegexMatches(`[\w+=,.@-]+`, "must match [\\w+=,.@-]"),
				},
			},
			"idc_instance_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Required:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"idc_managed_application_arn": schema.StringAttribute{
				CustomType: fwtypes.ARNType,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"identity_namespace": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 127),
					lazystringvalidator.RegexMatches(`^[a-zA-Z0-9_+.#@$-]+$`, "must match ^[a-zA-Z0-9_+.#@$-]+$"),
				},
			},
			"redshift_idc_application_arn": framework.ARNAttributeComputedOnly(),
			"redshift_idc_application_name": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 63),
					lazystringvalidator.RegexMatches(`[a-z][a-z0-9]*(-[a-z0-9]+)*`, "must match [a-z][a-z0-9]*(-[a-z0-9]+)*"),
				},
			},
			names.AttrTags:    tftags.TagsAttribute(),
			names.AttrTagsAll: tftags.TagsAttributeComputedOnly(),
		},
		Blocks: map[string]schema.Block{
			"authorized_token_issuer": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[authorizedTokenIssuerModel](ctx),
				NestedObject: schema.NestedBlockObject{
					CustomType: fwtypes.NewObjectTypeOf[authorizedTokenIssuerModel](ctx),
					Attributes: map[string]schema.Attribute{
						"authorized_audiences_list": schema.ListAttribute{
							ElementType: types.StringType,
							Optional:    true,
						},
						"trusted_token_issuer_arn": schema.StringAttribute{
							CustomType: fwtypes.ARNType,
							Optional:   true,
						},
					},
				},
			},
			"service_integration": schema.SetNestedBlock{
				CustomType: fwtypes.NewSetNestedObjectTypeOf[serviceIntegrationsModel](ctx),
				NestedObject: schema.NestedBlockObject{
					CustomType: fwtypes.NewObjectTypeOf[serviceIntegrationsModel](ctx),
					Validators: []validator.Object{
						tfobjectvalidator.ExactlyOneOfChildren(
							path.MatchRelative().AtName("lake_formation"),
							path.MatchRelative().AtName("redshift"),
							path.MatchRelative().AtName("s3_access_grants"),
						),
					},
					Blocks: map[string]schema.Block{
						"lake_formation": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[lakeFormationModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									"lake_formation_query": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[lakeFormationQueryModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"authorization": schema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.ServiceAuthorization](),
													Required:   true,
												},
											},
										},
									},
								},
							},
						},
						"redshift": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[redshiftModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									"connect": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[connectModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"authorization": schema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.ServiceAuthorization](),
													Required:   true,
												},
											},
										},
									},
								},
							},
						},
						"s3_access_grants": schema.ListNestedBlock{
							CustomType: fwtypes.NewListNestedObjectTypeOf[s3AccessGrantsModel](ctx),
							Validators: []validator.List{
								listvalidator.SizeAtMost(1),
							},
							NestedObject: schema.NestedBlockObject{
								Blocks: map[string]schema.Block{
									"read_write_access": schema.ListNestedBlock{
										CustomType: fwtypes.NewListNestedObjectTypeOf[readWriteAccessModel](ctx),
										Validators: []validator.List{
											listvalidator.SizeAtMost(1),
										},
										NestedObject: schema.NestedBlockObject{
											Attributes: map[string]schema.Attribute{
												"authorization": schema.StringAttribute{
													CustomType: fwtypes.StringEnumType[awstypes.ServiceAuthorization](),
													Required:   true,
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

func (r *idcApplicationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().RedshiftClient(ctx)

	var plan idcApplicationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	var input redshift.CreateRedshiftIdcApplicationInput
	input.Tags = getTagsIn(ctx)

	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if resp.Diagnostics.HasError() {
		return
	}

	app, err := createIDCApplication(ctx, conn, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.RedshiftIDCApplicationName.String())
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, retainDisabledServiceIntegrations(ctx, plan.ServiceIntegrations, app))
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, app, &plan))
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan))
}

func (r *idcApplicationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().RedshiftClient(ctx)

	var state idcApplicationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := findRedshiftIDCApplicationByARN(ctx, conn, state.RedshiftIDCApplicationARN.ValueString())
	if retry.NotFound(err) {
		resp.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, state.RedshiftIDCApplicationName.String())
		return
	}

	setTagsOut(ctx, out.Tags)

	smerr.AddEnrich(ctx, &resp.Diagnostics, retainDisabledServiceIntegrations(ctx, state.ServiceIntegrations, out))
	if resp.Diagnostics.HasError() {
		return
	}
	smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, out, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state))
}

func (r *idcApplicationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	conn := r.Meta().RedshiftClient(ctx)

	var plan, state idcApplicationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &resp.Diagnostics, d)
	if resp.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() {
		var input redshift.ModifyRedshiftIdcApplicationInput
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, plan, &input))
		if resp.Diagnostics.HasError() {
			return
		}

		if slices.Contains(diff.ChangedFieldNames(), "AuthorizedTokenIssuerList") && plan.AuthorizedTokenIssuerList.IsNull() {
			input.AuthorizedTokenIssuerList = []awstypes.AuthorizedTokenIssuer{}
		}

		if slices.Contains(diff.ChangedFieldNames(), "ServiceIntegrations") {
			var previous []awstypes.ServiceIntegrationsUnion
			smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Expand(ctx, state.ServiceIntegrations, &previous))
			if resp.Diagnostics.HasError() {
				return
			}

			// Redshift treats this collection as a patch: omitted integrations remain enabled.
			for _, integration := range previous {
				if !hasServiceIntegration(input.ServiceIntegrations, integration) {
					if disabled := disableServiceIntegration(integration); disabled != nil {
						input.ServiceIntegrations = append(input.ServiceIntegrations, disabled)
					}
				}
			}
		}

		app, err := modifyIDCApplication(ctx, conn, &input)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, plan.RedshiftIDCApplicationName.String())
			return
		}

		smerr.AddEnrich(ctx, &resp.Diagnostics, retainDisabledServiceIntegrations(ctx, plan.ServiceIntegrations, app))
		if resp.Diagnostics.HasError() {
			return
		}
		smerr.AddEnrich(ctx, &resp.Diagnostics, fwflex.Flatten(ctx, app, &plan))
		if resp.Diagnostics.HasError() {
			return
		}
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &plan))
}

func (r *idcApplicationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().RedshiftClient(ctx)

	var state idcApplicationResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	err := deleteIDCApplication(ctx, conn, state.RedshiftIDCApplicationARN.ValueString())
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, state.RedshiftIDCApplicationName.String())
		return
	}
}

func (r *idcApplicationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("redshift_idc_application_arn"), req, resp)
}

func isIDCApplicationRateExceededError(err error) bool {
	return tfawserr.ErrMessageContains(err, errCodeInvalidParameterValue, idcApplicationRateExceededMessage)
}

// idcApplicationRetryable retries requests that fail because the underlying SSO Admin service was throttled.
// Redshift surfaces SSO Admin throttling as `InvalidParameterValue` with a "Rate exceeded" message.
func idcApplicationRetryable(err error) (bool, error) {
	return isIDCApplicationRateExceededError(err), err
}

// createIDCApplication creates an IDC application.
// When SSO Admin is throttled, Redshift may already have created a partially-configured application
// that cannot be modified, so it is deleted before the create is retried.
func createIDCApplication(ctx context.Context, conn *redshift.Client, input *redshift.CreateRedshiftIdcApplicationInput) (*awstypes.RedshiftIdcApplication, error) {
	return tfresource.RetryWhen(ctx, idcApplicationRetryTimeout,
		func(ctx context.Context) (*awstypes.RedshiftIdcApplication, error) {
			out, err := conn.CreateRedshiftIdcApplication(ctx, input)
			if isIDCApplicationRateExceededError(err) {
				if deleteErr := deletePartialIDCApplication(ctx, conn, aws.ToString(input.RedshiftIdcApplicationName), aws.ToString(input.IdcInstanceArn)); deleteErr != nil {
					return nil, deleteErr
				}
				return nil, err
			}
			if err != nil {
				return nil, err
			}
			if out == nil || out.RedshiftIdcApplication == nil {
				return nil, errors.New("empty output")
			}
			return out.RedshiftIdcApplication, nil
		},
		idcApplicationRetryable,
	)
}

func modifyIDCApplication(ctx context.Context, conn *redshift.Client, input *redshift.ModifyRedshiftIdcApplicationInput) (*awstypes.RedshiftIdcApplication, error) {
	return tfresource.RetryWhen(ctx, idcApplicationRetryTimeout,
		func(ctx context.Context) (*awstypes.RedshiftIdcApplication, error) {
			out, err := conn.ModifyRedshiftIdcApplication(ctx, input)
			if err != nil {
				return nil, err
			}
			if out == nil || out.RedshiftIdcApplication == nil {
				return nil, errors.New("empty output")
			}
			return out.RedshiftIdcApplication, nil
		},
		idcApplicationRetryable,
	)
}

// deleteIDCApplication deletes an IDC application. A missing application is not an error.
func deleteIDCApplication(ctx context.Context, conn *redshift.Client, arn string) error {
	_, err := tfresource.RetryWhen(ctx, idcApplicationRetryTimeout,
		func(ctx context.Context) (any, error) {
			input := redshift.DeleteRedshiftIdcApplicationInput{
				RedshiftIdcApplicationArn: aws.String(arn),
			}
			_, err := conn.DeleteRedshiftIdcApplication(ctx, &input)
			if errs.IsA[*awstypes.RedshiftIdcApplicationNotExistsFault](err) {
				return nil, nil
			}
			return nil, err
		},
		idcApplicationRetryable,
	)

	return err
}

// deletePartialIDCApplication deletes an IDC application left behind by a create request
// that failed because the underlying SSO Admin service was throttled.
// The create cannot succeed until the partial application is removed.
func deletePartialIDCApplication(ctx context.Context, conn *redshift.Client, name, idcInstanceARN string) error {
	partial, err := tfresource.RetryWhen(ctx, idcApplicationRetryTimeout,
		func(ctx context.Context) (*awstypes.RedshiftIdcApplication, error) {
			return findRedshiftIDCApplicationByNameAndInstanceARN(ctx, conn, name, idcInstanceARN)
		},
		idcApplicationRetryable,
	)
	if retry.NotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return deleteIDCApplication(ctx, conn, aws.ToString(partial.RedshiftIdcApplicationArn))
}

type idcApplicationResourceModel struct {
	framework.WithRegionModel
	ApplicationType            fwtypes.StringEnum[awstypes.ApplicationType]                `tfsdk:"application_type"`
	AuthorizedTokenIssuerList  fwtypes.ListNestedObjectValueOf[authorizedTokenIssuerModel] `tfsdk:"authorized_token_issuer"`
	IAMRoleARN                 fwtypes.ARN                                                 `tfsdk:"iam_role_arn"`
	IDCDisplayName             types.String                                                `tfsdk:"idc_display_name"`
	IDCInstanceARN             fwtypes.ARN                                                 `tfsdk:"idc_instance_arn"`
	IDCManagedApplicationARN   fwtypes.ARN                                                 `tfsdk:"idc_managed_application_arn"`
	IdentityNamespace          types.String                                                `tfsdk:"identity_namespace"`
	RedshiftIDCApplicationARN  types.String                                                `tfsdk:"redshift_idc_application_arn"`
	RedshiftIDCApplicationName types.String                                                `tfsdk:"redshift_idc_application_name"`
	ServiceIntegrations        fwtypes.SetNestedObjectValueOf[serviceIntegrationsModel]    `tfsdk:"service_integration"`
	Tags                       tftags.Map                                                  `tfsdk:"tags"`
	TagsAll                    tftags.Map                                                  `tfsdk:"tags_all"`
}

type authorizedTokenIssuerModel struct {
	AuthorizedAudiencesList fwtypes.ListOfString `tfsdk:"authorized_audiences_list"`
	TrustedTokenIssuerARN   fwtypes.ARN          `tfsdk:"trusted_token_issuer_arn"`
}

func hasServiceIntegration(integrations []awstypes.ServiceIntegrationsUnion, target awstypes.ServiceIntegrationsUnion) bool {
	for _, integration := range integrations {
		switch target.(type) {
		case *awstypes.ServiceIntegrationsUnionMemberLakeFormation:
			if _, ok := integration.(*awstypes.ServiceIntegrationsUnionMemberLakeFormation); ok {
				return true
			}
		case *awstypes.ServiceIntegrationsUnionMemberRedshift:
			if _, ok := integration.(*awstypes.ServiceIntegrationsUnionMemberRedshift); ok {
				return true
			}
		case *awstypes.ServiceIntegrationsUnionMemberS3AccessGrants:
			if _, ok := integration.(*awstypes.ServiceIntegrationsUnionMemberS3AccessGrants); ok {
				return true
			}
		}
	}
	return false
}

func disableServiceIntegration(integration awstypes.ServiceIntegrationsUnion) awstypes.ServiceIntegrationsUnion {
	switch integration.(type) {
	case *awstypes.ServiceIntegrationsUnionMemberLakeFormation:
		return &awstypes.ServiceIntegrationsUnionMemberLakeFormation{
			Value: []awstypes.LakeFormationScopeUnion{&awstypes.LakeFormationScopeUnionMemberLakeFormationQuery{
				Value: awstypes.LakeFormationQuery{Authorization: awstypes.ServiceAuthorizationDisabled},
			}},
		}
	case *awstypes.ServiceIntegrationsUnionMemberRedshift:
		return &awstypes.ServiceIntegrationsUnionMemberRedshift{
			Value: []awstypes.RedshiftScopeUnion{&awstypes.RedshiftScopeUnionMemberConnect{
				Value: awstypes.Connect{Authorization: awstypes.ServiceAuthorizationDisabled},
			}},
		}
	case *awstypes.ServiceIntegrationsUnionMemberS3AccessGrants:
		return &awstypes.ServiceIntegrationsUnionMemberS3AccessGrants{
			Value: []awstypes.S3AccessGrantsScopeUnion{&awstypes.S3AccessGrantsScopeUnionMemberReadWriteAccess{
				Value: awstypes.ReadWriteAccess{Authorization: awstypes.ServiceAuthorizationDisabled},
			}},
		}
	}
	return nil
}

func retainDisabledServiceIntegrations(ctx context.Context, configured fwtypes.SetNestedObjectValueOf[serviceIntegrationsModel], app *awstypes.RedshiftIdcApplication) diag.Diagnostics {
	var integrations []awstypes.ServiceIntegrationsUnion
	diags := fwflex.Expand(ctx, configured, &integrations)
	if diags.HasError() {
		return diags
	}

	// Redshift omits disabled integrations even though Terraform must retain configured values.
	for _, integration := range integrations {
		if hasServiceIntegration(app.ServiceIntegrations, integration) {
			continue
		}
		switch integration := integration.(type) {
		case *awstypes.ServiceIntegrationsUnionMemberLakeFormation:
			if len(integration.Value) == 1 {
				if scope, ok := integration.Value[0].(*awstypes.LakeFormationScopeUnionMemberLakeFormationQuery); ok && scope.Value.Authorization == awstypes.ServiceAuthorizationDisabled {
					app.ServiceIntegrations = append(app.ServiceIntegrations, integration)
				}
			}
		case *awstypes.ServiceIntegrationsUnionMemberRedshift:
			if len(integration.Value) == 1 {
				if scope, ok := integration.Value[0].(*awstypes.RedshiftScopeUnionMemberConnect); ok && scope.Value.Authorization == awstypes.ServiceAuthorizationDisabled {
					app.ServiceIntegrations = append(app.ServiceIntegrations, integration)
				}
			}
		case *awstypes.ServiceIntegrationsUnionMemberS3AccessGrants:
			if len(integration.Value) == 1 {
				if scope, ok := integration.Value[0].(*awstypes.S3AccessGrantsScopeUnionMemberReadWriteAccess); ok && scope.Value.Authorization == awstypes.ServiceAuthorizationDisabled {
					app.ServiceIntegrations = append(app.ServiceIntegrations, integration)
				}
			}
		}
	}
	return diags
}

type serviceIntegrationsModel struct {
	LakeFormation  fwtypes.ListNestedObjectValueOf[lakeFormationModel]  `tfsdk:"lake_formation"`
	Redshift       fwtypes.ListNestedObjectValueOf[redshiftModel]       `tfsdk:"redshift"`
	S3AccessGrants fwtypes.ListNestedObjectValueOf[s3AccessGrantsModel] `tfsdk:"s3_access_grants"`
}

var (
	_ fwflex.Expander  = serviceIntegrationsModel{}
	_ fwflex.Flattener = &serviceIntegrationsModel{}
)

func (m serviceIntegrationsModel) Expand(ctx context.Context) (result any, diags diag.Diagnostics) {
	switch {
	case !m.LakeFormation.IsNull():
		var r awstypes.ServiceIntegrationsUnionMemberLakeFormation
		diags.Append(fwflex.Expand(ctx, m.LakeFormation, &r.Value)...)
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags

	case !m.Redshift.IsNull():
		var r awstypes.ServiceIntegrationsUnionMemberRedshift
		diags.Append(fwflex.Expand(ctx, m.Redshift, &r.Value)...)
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags

	case !m.S3AccessGrants.IsNull():
		var r awstypes.ServiceIntegrationsUnionMemberS3AccessGrants
		diags.Append(fwflex.Expand(ctx, m.S3AccessGrants, &r.Value)...)
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

func (m *serviceIntegrationsModel) Flatten(ctx context.Context, v any) diag.Diagnostics {
	var diags diag.Diagnostics

	switch t := v.(type) {
	case awstypes.ServiceIntegrationsUnionMemberLakeFormation:
		diags.Append(fwflex.Flatten(ctx, t.Value, &m.LakeFormation)...)
		if diags.HasError() {
			return diags
		}

	case awstypes.ServiceIntegrationsUnionMemberRedshift:
		diags.Append(fwflex.Flatten(ctx, t.Value, &m.Redshift)...)
		if diags.HasError() {
			return diags
		}

	case awstypes.ServiceIntegrationsUnionMemberS3AccessGrants:
		diags.Append(fwflex.Flatten(ctx, t.Value, &m.S3AccessGrants)...)
		if diags.HasError() {
			return diags
		}

	case awstypes.UnknownUnionMember:
		fwflex.HandleFlattenUnknownUnionMember(ctx, t.Tag, &diags)

	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("serviceIntegrationsModel.Flatten: %T", v),
		)
	}

	return diags
}

type lakeFormationModel struct {
	LakeFormationQuery fwtypes.ListNestedObjectValueOf[lakeFormationQueryModel] `tfsdk:"lake_formation_query"`
}

var (
	_ fwflex.Expander  = lakeFormationModel{}
	_ fwflex.Flattener = &lakeFormationModel{}
)

func (m lakeFormationModel) Expand(ctx context.Context) (result any, diags diag.Diagnostics) {
	switch {
	case !m.LakeFormationQuery.IsNull():
		lakeFormationQueryData, d := m.LakeFormationQuery.ToPtr(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.LakeFormationScopeUnionMemberLakeFormationQuery
		diags.Append(fwflex.Expand(ctx, lakeFormationQueryData, &r.Value)...)
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

func (m *lakeFormationModel) Flatten(ctx context.Context, v any) (diags diag.Diagnostics) {
	switch t := v.(type) {
	case awstypes.LakeFormationScopeUnionMemberLakeFormationQuery:
		var model lakeFormationQueryModel
		diags.Append(fwflex.Flatten(ctx, t.Value, &model)...)
		if diags.HasError() {
			return diags
		}

		m.LakeFormationQuery = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &model)

	case awstypes.UnknownUnionMember:
		fwflex.HandleFlattenUnknownUnionMember(ctx, t.Tag, &diags)

	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("lakeFormationModel.Flatten: %T", v),
		)
	}

	return diags
}

type lakeFormationQueryModel struct {
	Authorization fwtypes.StringEnum[awstypes.ServiceAuthorization] `tfsdk:"authorization"`
}

type redshiftModel struct {
	Connect fwtypes.ListNestedObjectValueOf[connectModel] `tfsdk:"connect"`
}

var (
	_ fwflex.Expander  = redshiftModel{}
	_ fwflex.Flattener = &redshiftModel{}
)

func (m redshiftModel) Expand(ctx context.Context) (result any, diags diag.Diagnostics) {
	switch {
	case !m.Connect.IsNull():
		connectData, d := m.Connect.ToPtr(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.RedshiftScopeUnionMemberConnect
		diags.Append(fwflex.Expand(ctx, connectData, &r.Value)...)
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

func (m *redshiftModel) Flatten(ctx context.Context, v any) (diags diag.Diagnostics) {
	switch t := v.(type) {
	case awstypes.RedshiftScopeUnionMemberConnect:
		var model connectModel
		diags.Append(fwflex.Flatten(ctx, t.Value, &model)...)
		if diags.HasError() {
			return diags
		}

		m.Connect = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &model)

	case awstypes.UnknownUnionMember:
		fwflex.HandleFlattenUnknownUnionMember(ctx, t.Tag, &diags)

	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("redshiftModel.Flatten: %T", v),
		)
	}

	return diags
}

type connectModel struct {
	Authorization fwtypes.StringEnum[awstypes.ServiceAuthorization] `tfsdk:"authorization"`
}

type s3AccessGrantsModel struct {
	ReadWriteAccess fwtypes.ListNestedObjectValueOf[readWriteAccessModel] `tfsdk:"read_write_access"`
}

var (
	_ fwflex.Expander  = s3AccessGrantsModel{}
	_ fwflex.Flattener = &s3AccessGrantsModel{}
)

func (m s3AccessGrantsModel) Expand(ctx context.Context) (result any, diags diag.Diagnostics) {
	switch {
	case !m.ReadWriteAccess.IsNull():
		readWriteAccessData, d := m.ReadWriteAccess.ToPtr(ctx)
		diags.Append(d...)
		if diags.HasError() {
			return nil, diags
		}

		var r awstypes.S3AccessGrantsScopeUnionMemberReadWriteAccess
		diags.Append(fwflex.Expand(ctx, readWriteAccessData, &r.Value)...)
		if diags.HasError() {
			return nil, diags
		}

		return &r, diags
	}

	return nil, diags
}

func (m *s3AccessGrantsModel) Flatten(ctx context.Context, v any) (diags diag.Diagnostics) {
	switch t := v.(type) {
	case awstypes.S3AccessGrantsScopeUnionMemberReadWriteAccess:
		var model readWriteAccessModel
		diags.Append(fwflex.Flatten(ctx, t.Value, &model)...)
		if diags.HasError() {
			return diags
		}

		m.ReadWriteAccess = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &model)

	case awstypes.UnknownUnionMember:
		fwflex.HandleFlattenUnknownUnionMember(ctx, t.Tag, &diags)

	default:
		diags.AddError(
			"Unsupported Type",
			fmt.Sprintf("s3AccessGrantsModel.Flatten: %T", v),
		)
	}

	return diags
}

type readWriteAccessModel struct {
	Authorization fwtypes.StringEnum[awstypes.ServiceAuthorization] `tfsdk:"authorization"`
}
