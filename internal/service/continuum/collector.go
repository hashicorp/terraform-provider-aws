// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package continuum

import (
	"context"
	"errors"
	"time"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/continuum"
	awstypes "github.com/aws/aws-sdk-go-v2/service/continuum/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-timetypes/timetypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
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
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_continuum_collector", name="Collector")
// @IdentityAttribute("collector_id")
// @Testing(preCheck="testAccPreCheck")
// @Testing(serialize=true)
// @Testing(hasNoPreExistingResource=true)
// @Testing(generator=false)
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/continuum;continuum.GetCollectorOutput")
// @Testing(importStateIdAttribute="collector_id")
// @Testing(importIgnore="kubernetes_cluster_role.0.external_id")
// @Testing(plannableImportAction="NoOp")
func newCollectorResource(_ context.Context) (resource.ResourceWithConfigure, error) {
	r := &collectorResource{}

	r.SetDefaultCreateTimeout(3 * time.Minute)
	r.SetDefaultDeleteTimeout(3 * time.Minute)

	return r, nil
}

type collectorResource struct {
	framework.ResourceWithModel[collectorResourceModel]
	framework.WithTimeouts
	framework.WithImportByIdentity
}

func (r *collectorResource) Schema(ctx context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"collector_arn": framework.ARNAttributeComputedOnly(),
			"collector_id": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"config_recorder_arn": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrCreatedAt: schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			names.AttrStatus: schema.StringAttribute{
				Computed: true,
			},
			names.AttrType: schema.StringAttribute{
				CustomType: fwtypes.StringEnumType[awstypes.CollectorType](),
				Optional:   true,
				Computed:   true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				CustomType: timetypes.RFC3339Type{},
				Computed:   true,
			},
		},
		Blocks: map[string]schema.Block{
			"kubernetes_cluster_role": schema.ListNestedBlock{
				CustomType: fwtypes.NewListNestedObjectTypeOf[kubernetesClusterRoleModel](ctx),
				Validators: []validator.List{
					listvalidator.SizeAtMost(1),
				},
				NestedObject: schema.NestedBlockObject{
					Attributes: map[string]schema.Attribute{
						names.AttrExternalID: schema.StringAttribute{
							Optional:    true,
							Sensitive:   true,
							Description: "External ID that Continuum presents when assuming `role_arn`. The service does not return this value.",
						},
						names.AttrRoleARN: schema.StringAttribute{
							CustomType:  fwtypes.ARNType,
							Required:    true,
							Description: "ARN of the IAM role that Continuum assumes to read Kubernetes cluster context.",
						},
					},
				},
			},
			names.AttrTimeouts: timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *collectorResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan collectorResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &plan))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ContinuumClient(ctx)

	var input continuum.CreateCollectorInput
	smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, plan, &input))
	if response.Diagnostics.HasError() {
		return
	}

	output, err := tfresource.RetryWhen(ctx, iamPropagationTimeout,
		func(ctx context.Context) (*continuum.CreateCollectorOutput, error) {
			// A client token replays the recorded result, including terminal failures, so use a fresh one per attempt.
			input.ClientToken = aws.String(create.UniqueId(ctx))
			return conn.CreateCollector(ctx, &input)
		},
		isKubernetesClusterRoleNotAssumable,
	)
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err)
		return
	}
	if output == nil {
		smerr.AddError(ctx, &response.Diagnostics, errors.New("empty output"))
		return
	}

	collectorID := aws.ToString(output.CollectorId)

	collector, err := waitCollectorActive(ctx, conn, collectorID, r.CreateTimeout(ctx, plan.Timeouts))
	if err != nil {
		// Taint the resource.
		smerr.AddEnrich(ctx, &response.Diagnostics, response.State.SetAttribute(ctx, path.Root("collector_id"), collectorID))
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, collectorID)
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, plan.flatten(ctx, collector, collector.KubernetesClusterRoleArn))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &plan))
}

func (r *collectorResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state collectorResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ContinuumClient(ctx)

	output, err := findCollectorByID(ctx, conn, state.CollectorID.ValueString())
	if retry.NotFound(err) {
		response.Diagnostics.Append(fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, state.CollectorID.String())
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, state.flatten(ctx, output, output.KubernetesClusterRoleArn))
	if response.Diagnostics.HasError() {
		return
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &state))
}

func (r *collectorResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state collectorResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.Plan.Get(ctx, &plan))
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ContinuumClient(ctx)

	diff, d := fwflex.Diff(ctx, plan, state)
	smerr.AddEnrich(ctx, &response.Diagnostics, d)
	if response.Diagnostics.HasError() {
		return
	}

	// An unconfigured block is an empty list in the plan but null in state, so compare the elements.
	planRole, d := plan.KubernetesClusterRole.ToPtr(ctx)
	smerr.AddEnrich(ctx, &response.Diagnostics, d)
	stateRole, d := state.KubernetesClusterRole.ToPtr(ctx)
	smerr.AddEnrich(ctx, &response.Diagnostics, d)
	if response.Diagnostics.HasError() {
		return
	}

	if diff.HasChanges() && (planRole != nil || stateRole != nil) {
		input := continuum.UpdateCollectorInput{
			CollectorId: plan.CollectorID.ValueStringPointer(),
		}
		// KubernetesClusterRole is a union (set or remove), which AutoFlex cannot expand directly.
		if planRole == nil {
			input.KubernetesClusterRole = &awstypes.KubernetesClusterRoleUpdateMemberRemove{}
		} else {
			var role awstypes.KubernetesClusterRoleConfiguration
			smerr.AddEnrich(ctx, &response.Diagnostics, fwflex.Expand(ctx, planRole, &role))
			if response.Diagnostics.HasError() {
				return
			}
			input.KubernetesClusterRole = &awstypes.KubernetesClusterRoleUpdateMemberSet{
				Value: role,
			}
		}

		output, err := tfresource.RetryWhen(ctx, iamPropagationTimeout,
			func(ctx context.Context) (*continuum.UpdateCollectorOutput, error) {
				return conn.UpdateCollector(ctx, &input)
			},
			isKubernetesClusterRoleNotAssumable,
		)
		if err != nil {
			smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, plan.CollectorID.ValueString())
			return
		}

		smerr.AddEnrich(ctx, &response.Diagnostics, plan.flatten(ctx, output, output.KubernetesClusterRoleArn))
		if response.Diagnostics.HasError() {
			return
		}
	} else {
		// Nothing to send to AWS (e.g. only timeouts changed); keep the computed values that are unknown in the plan.
		plan.Status = state.Status
		plan.UpdatedAt = state.UpdatedAt
	}

	smerr.AddEnrich(ctx, &response.Diagnostics, response.State.Set(ctx, &plan))
}

func (r *collectorResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state collectorResourceModel
	smerr.AddEnrich(ctx, &response.Diagnostics, request.State.Get(ctx, &state))
	if response.Diagnostics.HasError() {
		return
	}

	conn := r.Meta().ContinuumClient(ctx)

	input := continuum.DeleteCollectorInput{
		CollectorId: state.CollectorID.ValueStringPointer(),
	}
	_, err := conn.DeleteCollector(ctx, &input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, state.CollectorID.String())
		return
	}

	if _, err := waitCollectorDeleted(ctx, conn, state.CollectorID.ValueString(), r.DeleteTimeout(ctx, state.Timeouts)); err != nil {
		smerr.AddError(ctx, &response.Diagnostics, err, smerr.ID, state.CollectorID.String())
		return
	}
}

func findCollectorByID(ctx context.Context, conn *continuum.Client, id string) (*continuum.GetCollectorOutput, error) {
	input := continuum.GetCollectorInput{
		CollectorId: aws.String(id),
	}

	return findCollector(ctx, conn, &input)
}

func findCollector(ctx context.Context, conn *continuum.Client, input *continuum.GetCollectorInput) (*continuum.GetCollectorOutput, error) {
	output, err := conn.GetCollector(ctx, input)
	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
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

	return output, nil
}

// findCollectorSummary returns the Region's collector. Collectors are per-Region singletons,
// so ListCollectors returns at most one item and is not paginated.
func findCollectorSummary(ctx context.Context, conn *continuum.Client) (*awstypes.CollectorSummary, error) {
	var input continuum.ListCollectorsInput
	output, err := conn.ListCollectors(ctx, &input)
	if err != nil {
		return nil, smarterr.NewError(err)
	}
	if output == nil {
		return nil, smarterr.NewError(tfresource.NewEmptyResultError())
	}

	return smarterr.Assert(tfresource.AssertSingleValueResult(output.Items))
}

// isKubernetesClusterRoleNotAssumable reports whether Continuum could not yet assume a freshly created
// Kubernetes cluster role. IAM changes are eventually consistent, so the call is retried.
func isKubernetesClusterRoleNotAssumable(err error) (bool, error) {
	return errs.IsAErrorMessageContains[*awstypes.ValidationException](err, "could not be assumed"), err
}

func statusCollector(conn *continuum.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findCollectorByID(ctx, conn, id)
		if retry.NotFound(err) {
			return nil, "", nil
		}
		if err != nil {
			return nil, "", err
		}

		return output, string(output.Status), nil
	}
}

func waitCollectorActive(ctx context.Context, conn *continuum.Client, id string, timeout time.Duration) (*continuum.GetCollectorOutput, error) {
	stateConf := &retry.StateChangeConf{
		Target:  enum.Slice(awstypes.CollectorStatusActive),
		Refresh: statusCollector(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*continuum.GetCollectorOutput); ok {
		return output, err
	}

	return nil, err
}

func waitCollectorDeleted(ctx context.Context, conn *continuum.Client, id string, timeout time.Duration) (*continuum.GetCollectorOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CollectorStatusPendingDeletion, awstypes.CollectorStatusActive),
		Target:  []string{},
		Refresh: statusCollector(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*continuum.GetCollectorOutput); ok {
		return output, err
	}

	return nil, err
}

type collectorResourceModel struct {
	framework.WithRegionModel
	CollectorARN          types.String                                                `tfsdk:"collector_arn"`
	CollectorID           types.String                                                `tfsdk:"collector_id"`
	ConfigRecorderARN     types.String                                                `tfsdk:"config_recorder_arn"`
	CreatedAt             timetypes.RFC3339                                           `tfsdk:"created_at"`
	KubernetesClusterRole fwtypes.ListNestedObjectValueOf[kubernetesClusterRoleModel] `tfsdk:"kubernetes_cluster_role"`
	Status                types.String                                                `tfsdk:"status"`
	Timeouts              timeouts.Value                                              `tfsdk:"timeouts"`
	Type                  fwtypes.StringEnum[awstypes.CollectorType]                  `tfsdk:"type"`
	UpdatedAt             timetypes.RFC3339                                           `tfsdk:"updated_at"`
}

type kubernetesClusterRoleModel struct {
	ExternalID types.String `tfsdk:"external_id"`
	RoleARN    fwtypes.ARN  `tfsdk:"role_arn"`
}

// flatten copies a GetCollector or UpdateCollector response into the model.
func (m *collectorResourceModel) flatten(ctx context.Context, output any, kubernetesClusterRoleARN *string) diag.Diagnostics {
	diags := fwflex.Flatten(ctx, output, m)
	if diags.HasError() {
		return diags
	}

	if kubernetesClusterRoleARN == nil {
		m.KubernetesClusterRole = fwtypes.NewListNestedObjectValueOfNull[kubernetesClusterRoleModel](ctx)
		return diags
	}

	// GetCollector returns only the role ARN, so keep the configured external ID.
	externalID := types.StringNull()
	role, d := m.KubernetesClusterRole.ToPtr(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}
	if role != nil {
		externalID = role.ExternalID
	}

	m.KubernetesClusterRole = fwtypes.NewListNestedObjectValueOfPtrMust(ctx, &kubernetesClusterRoleModel{
		ExternalID: externalID,
		RoleARN:    fwtypes.ARNValue(aws.ToString(kubernetesClusterRoleARN)),
	})

	return diags
}
