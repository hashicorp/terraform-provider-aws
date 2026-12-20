// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanager

import (
	"context"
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
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @Action(aws_networkmanager_execute_core_network_change_set, name="Execute Core Network Change Set")
func newExecuteCoreNetworkChangeSetAction(context.Context) (action.ActionWithConfigure, error) {
	var a executeCoreNetworkChangeSetAction
	a.SetDefaultInvokeTimeout(30 * time.Minute)

	return &a, nil
}

type executeCoreNetworkChangeSetAction struct {
	framework.ActionWithModel[executeCoreNetworkChangeSetActionModel]
	framework.ActionWithTimeouts
}

func (a *executeCoreNetworkChangeSetAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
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

func (a *executeCoreNetworkChangeSetAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config executeCoreNetworkChangeSetActionModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := a.Meta().NetworkManagerClient(ctx)
	coreNetworkID := config.CoreNetworkID.ValueString()
	policyVersionID := config.PolicyVersionID.ValueInt32()
	// All waits share one invoke timeout.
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

	switch policy.ChangeSetState {
	case awstypes.ChangeSetStatePendingGeneration:
		cb(ctx, "Waiting for the change set of policy version %d on core network %s to be generated...", policyVersionID, coreNetworkID)

		policy, err = waitCoreNetworkPolicyCreated(ctx, conn, coreNetworkID, policyVersionID, time.Until(deadline))
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
			return
		}
	case awstypes.ChangeSetStateExecutionSucceeded:
		live, err := findCoreNetworkLivePolicy(ctx, conn, coreNetworkID)
		if err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
			return
		}

		// Invoking the action again on the live version is a no-op.
		if aws.ToInt32(live.PolicyVersionId) == policyVersionID {
			cb(ctx, "Policy version %d is already the live policy of core network %s", policyVersionID, coreNetworkID)
			return
		}
	}

	if policy.ChangeSetState == awstypes.ChangeSetStateExecuting {
		cb(ctx, "The change set of policy version %d on core network %s is already being executed", policyVersionID, coreNetworkID)
	} else {
		cb(ctx, "Executing the change set of policy version %d on core network %s...", policyVersionID, coreNetworkID)

		input := networkmanager.ExecuteCoreNetworkChangeSetInput{
			CoreNetworkId:   aws.String(coreNetworkID),
			PolicyVersionId: aws.Int32(policyVersionID),
		}
		if _, err := conn.ExecuteCoreNetworkChangeSet(ctx, &input); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("executing the change set of policy version %d (change set state %s): %w", policyVersionID, policy.ChangeSetState, err), smerr.ID, coreNetworkID)
			return
		}
	}

	cb(ctx, "Waiting for the change set of policy version %d on core network %s to be executed...", policyVersionID, coreNetworkID)

	if _, err := waitCoreNetworkPolicyExecuted(ctx, conn, coreNetworkID, policyVersionID, time.Until(deadline)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
		return
	}

	cb(ctx, "Waiting for core network %s to finish updating...", coreNetworkID)

	if _, err := waitCoreNetworkUpdated(ctx, conn, coreNetworkID, time.Until(deadline)); err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, coreNetworkID)
		return
	}

	cb(ctx, "Policy version %d is now the live policy of core network %s", policyVersionID, coreNetworkID)
}

func findCoreNetworkLivePolicy(ctx context.Context, conn *networkmanager.Client, coreNetworkID string) (*awstypes.CoreNetworkPolicy, error) {
	input := networkmanager.GetCoreNetworkPolicyInput{
		Alias:         awstypes.CoreNetworkPolicyAliasLive,
		CoreNetworkId: aws.String(coreNetworkID),
	}

	return findCoreNetworkPolicy(ctx, conn, &input)
}

func waitCoreNetworkPolicyExecuted(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, policyVersionID int32, timeout time.Duration) (*awstypes.CoreNetworkPolicy, error) {
	stateConf := &retry.StateChangeConf{
		// The change set can still read READY_TO_EXECUTE right after the execution starts.
		Pending: enum.Slice(awstypes.ChangeSetStateReadyToExecute, awstypes.ChangeSetStateExecuting),
		Target:  enum.Slice(awstypes.ChangeSetStateExecutionSucceeded),
		Timeout: timeout,
		Refresh: statusCoreNetworkPolicyState(conn, coreNetworkID, policyVersionID),
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.CoreNetworkPolicy); ok {
		return output, err
	}

	return nil, err
}

type executeCoreNetworkChangeSetActionModel struct {
	CoreNetworkID   types.String   `tfsdk:"core_network_id"`
	PolicyVersionID types.Int32    `tfsdk:"policy_version_id"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
}
