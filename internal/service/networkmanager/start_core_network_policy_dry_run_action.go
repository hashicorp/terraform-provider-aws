// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// dryRunStateRunning is returned by the API between PENDING and AVAILABLE, but it is missing from the SDK's DryRunState enum.
const dryRunStateRunning awstypes.DryRunState = "RUNNING"

// @Action(aws_networkmanager_start_core_network_policy_dry_run, name="Start Core Network Policy Dry Run")
func newStartCoreNetworkPolicyDryRunAction(context.Context) (action.ActionWithConfigure, error) {
	var a startCoreNetworkPolicyDryRunAction
	a.SetDefaultInvokeTimeout(30 * time.Minute)

	return &a, nil
}

type startCoreNetworkPolicyDryRunAction struct {
	framework.ActionWithModel[startCoreNetworkPolicyDryRunActionModel]
	framework.ActionWithTimeouts
}

func (a *startCoreNetworkPolicyDryRunAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"core_network_id": schema.StringAttribute{
				Required: true,
			},
			"policy_version_id": schema.Int32Attribute{
				Required: true,
				Validators: []validator.Int32{
					int32validator.AtLeast(minimumValidPolicyVersionID),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx),
		},
	}
}

func (a *startCoreNetworkPolicyDryRunAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config startCoreNetworkPolicyDryRunActionModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := a.Meta().NetworkManagerClient(ctx)
	coreNetworkID := config.CoreNetworkID.ValueString()
	policyVersionID := config.PolicyVersionID.ValueInt32()
	// Both waits share one invoke timeout.
	deadline := time.Now().Add(a.InvokeTimeout(ctx, config.Timeouts))

	ctx = tflog.SetField(ctx, "core_network_id", coreNetworkID)
	ctx = tflog.SetField(ctx, "policy_version_id", policyVersionID)
	cb := fwactions.NewSendProgressFunc(resp)

	policy, err := findCoreNetworkPolicyByTwoPartKey(ctx, conn, coreNetworkID, policyVersionID)
	if retry.NotFound(err) {
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("policy version %d not found on core network %s", policyVersionID, coreNetworkID), smerr.ID, coreNetworkID)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
		return
	}

	if policy.ChangeSetState == awstypes.ChangeSetStatePendingGeneration {
		cb(ctx, "Waiting for the change set of policy version %d on core network %s to be generated...", policyVersionID, coreNetworkID)

		policy, err = waitCoreNetworkPolicyCreated(ctx, conn, coreNetworkID, policyVersionID, time.Until(deadline))
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
			return
		}
	}

	// The API rejects any other state with "Change set state for policy is invalid".
	if policy.ChangeSetState != awstypes.ChangeSetStateReadyToExecute {
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("policy version %d of core network %s has change set state %s: a dry run needs %s", policyVersionID, coreNetworkID, policy.ChangeSetState, awstypes.ChangeSetStateReadyToExecute), smerr.ID, coreNetworkID)
		return
	}

	previousRun := policy.DryRunUpdatedAt

	switch policy.DryRunState {
	case awstypes.DryRunStatePending, dryRunStateRunning:
		cb(ctx, "A dry run of policy version %d on core network %s is already in progress", policyVersionID, coreNetworkID)
	default:
		cb(ctx, "Starting a dry run of policy version %d on core network %s...", policyVersionID, coreNetworkID)

		input := networkmanager.StartCoreNetworkPolicyDryRunInput{
			ClientToken:     aws.String(create.UniqueId(ctx)),
			CoreNetworkId:   aws.String(coreNetworkID),
			PolicyVersionId: aws.Int32(policyVersionID),
		}
		if _, err := conn.StartCoreNetworkPolicyDryRun(ctx, &input); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
			return
		}
	}

	cb(ctx, "Waiting for the dry run of policy version %d on core network %s to finish...", policyVersionID, coreNetworkID)

	if _, err := waitCoreNetworkPolicyDryRunAvailable(ctx, conn, coreNetworkID, policyVersionID, previousRun, time.Until(deadline)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
		return
	}

	cb(ctx, "Dry run of policy version %d on core network %s complete", policyVersionID, coreNetworkID)
}

// statusCoreNetworkPolicyDryRun reports PENDING until the policy version shows a dry run newer than previousRun,
// so that the result of an earlier run isn't mistaken for the result of the run just started.
func statusCoreNetworkPolicyDryRun(conn *networkmanager.Client, coreNetworkID string, policyVersionID int32, previousRun *time.Time) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findCoreNetworkPolicyByTwoPartKey(ctx, conn, coreNetworkID, policyVersionID)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		if output.DryRunState == "" || (previousRun != nil && output.DryRunUpdatedAt != nil && !output.DryRunUpdatedAt.After(*previousRun)) {
			return output, string(awstypes.DryRunStatePending), nil
		}

		return output, string(output.DryRunState), nil
	}
}

func waitCoreNetworkPolicyDryRunAvailable(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, policyVersionID int32, previousRun *time.Time, timeout time.Duration) (*awstypes.CoreNetworkPolicy, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.DryRunStatePending, dryRunStateRunning),
		Target:  enum.Slice(awstypes.DryRunStateAvailable),
		Timeout: timeout,
		Refresh: statusCoreNetworkPolicyDryRun(conn, coreNetworkID, policyVersionID, previousRun),
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.CoreNetworkPolicy); ok {
		switch output.DryRunState {
		case awstypes.DryRunStateFailed:
			retry.SetLastError(err, errors.New(aws.ToString(output.DryRunFailureReason)))
		case awstypes.DryRunStateStale:
			// An attachment or the live policy changed while the dry run ran.
			retry.SetLastError(err, errors.New("dry run results are stale: the routes or the live policy of the core network changed during the dry run, start it again"))
		}

		return output, err
	}

	return nil, err
}

type startCoreNetworkPolicyDryRunActionModel struct {
	CoreNetworkID   types.String   `tfsdk:"core_network_id"`
	PolicyVersionID types.Int32    `tfsdk:"policy_version_id"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
}
