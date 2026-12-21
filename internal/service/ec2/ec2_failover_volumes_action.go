// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsretry "github.com/aws/aws-sdk-go-v2/aws/retry"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/actionvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/actionwait"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	failoverVolumesDefaultTimeout = 10 * time.Minute
	failoverVolumesPollInterval   = 5 * time.Second
)

var errNoEligibleFailoverVolumes = errors.New("no eligible volumes")

// @Action(aws_ec2_failover_volumes, name="Failover Volumes")
func newFailoverVolumesAction(_ context.Context) (action.ActionWithConfigure, error) {
	var a failoverVolumesAction
	a.SetDefaultInvokeTimeout(failoverVolumesDefaultTimeout)

	return &a, nil
}

var (
	_ action.Action                     = (*failoverVolumesAction)(nil)
	_ action.ActionWithConfigValidators = (*failoverVolumesAction)(nil)
)

type failoverVolumesAction struct {
	framework.ActionWithModel[failoverVolumesModel]
	framework.ActionWithTimeouts
}

type failoverVolumesModel struct {
	framework.WithRegionModel
	InstanceID                     types.String   `tfsdk:"instance_id"`
	SourceActiveAvailabilityZone   types.String   `tfsdk:"source_active_availability_zone"`
	SourceActiveAvailabilityZoneID types.String   `tfsdk:"source_active_availability_zone_id"`
	Timeouts                       timeouts.Value `tfsdk:"timeouts"`
	VolumeID                       types.String   `tfsdk:"volume_id"`
}

type failoverVolumeTarget struct {
	activeAvailabilityZone   failoverAvailabilityZone
	standbyAvailabilityZones []failoverAvailabilityZone
}

type failoverAvailabilityZone struct {
	availabilityZone   string
	availabilityZoneID string
}

type failoverVolumesProgress struct {
	matchedVolumeCount int
	pendingVolumeIDs   []string
}

func (a *failoverVolumesAction) Schema(ctx context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fails over one EC2 volume or all eligible EC2 volumes attached to an instance from the specified active Availability Zone, then waits for every volume to report its complete target topology in a usable state.",
		Attributes: map[string]schema.Attribute{
			names.AttrInstanceID: schema.StringAttribute{
				Description: "ID of the EC2 instance whose eligible volumes will fail over",
				Optional:    true,
				Validators: []validator.String{
					lazystringvalidator.RegexMatches(
						`^i-[0-9a-f]{8,17}$`,
						"must be a valid EC2 instance ID (for example, i-1234567890abcdef0)",
					),
				},
			},
			"source_active_availability_zone": schema.StringAttribute{
				Description: "Name of the source active Availability Zone",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"source_active_availability_zone_id": schema.StringAttribute{
				Description: "ID of the source active Availability Zone",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"volume_id": schema.StringAttribute{
				Description: "ID of the EC2 volume to fail over",
				Optional:    true,
				Validators: []validator.String{
					lazystringvalidator.RegexMatches(
						`^vol-[0-9a-f]{8,17}$`,
						"must be a valid EC2 volume ID (for example, vol-1234567890abcdef0)",
					),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx),
		},
	}
}

func (a *failoverVolumesAction) ConfigValidators(context.Context) []action.ConfigValidator {
	return []action.ConfigValidator{
		actionvalidator.ExactlyOneOf(
			path.MatchRoot("volume_id"),
			path.MatchRoot(names.AttrInstanceID),
		),
		actionvalidator.ExactlyOneOf(
			path.MatchRoot("source_active_availability_zone"),
			path.MatchRoot("source_active_availability_zone_id"),
		),
	}
}

func (a *failoverVolumesAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	if req.Config.Raw.IsNull() || !req.Config.Raw.IsKnown() {
		smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
			"Invalid Volume Failover Configuration",
			"The volume failover configuration must be non-null and known when the action is invoked.",
		))
		return
	}
	var config failoverVolumesModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}
	if config.VolumeID.IsUnknown() || config.InstanceID.IsUnknown() ||
		config.SourceActiveAvailabilityZone.IsUnknown() || config.SourceActiveAvailabilityZoneID.IsUnknown() {
		smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
			"Unknown Volume Failover Configuration",
			"Volume and source active Availability Zone selectors must be known when the action is invoked.",
		))
		return
	}

	for _, v := range a.ConfigValidators(ctx) {
		var validationResponse action.ValidateConfigResponse
		v.ValidateAction(ctx, action.ValidateConfigRequest(req), &validationResponse)
		smerr.AddEnrich(ctx, &resp.Diagnostics, validationResponse.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	var schemaResponse action.SchemaResponse
	a.Schema(ctx, action.SchemaRequest{}, &schemaResponse)
	for name, attribute := range schemaResponse.Schema.Attributes {
		stringAttribute, ok := attribute.(schema.StringAttribute)
		if !ok {
			continue
		}
		var value types.String
		smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.GetAttribute(ctx, path.Root(name), &value))
		if resp.Diagnostics.HasError() {
			return
		}
		for _, v := range stringAttribute.Validators {
			var validationResponse validator.StringResponse
			v.ValidateString(ctx, validator.StringRequest{
				Config:         req.Config,
				ConfigValue:    value,
				Path:           path.Root(name),
				PathExpression: path.MatchRoot(name),
			}, &validationResponse)
			smerr.AddEnrich(ctx, &resp.Diagnostics, validationResponse.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
		}
	}

	invokeTimeout, timeoutConfigured := config.Timeouts.Attributes()["invoke"]
	if config.Timeouts.IsUnknown() || (timeoutConfigured && invokeTimeout.IsUnknown()) {
		smerr.AddOne(ctx, &resp.Diagnostics, diag.NewAttributeErrorDiagnostic(
			path.Root(names.AttrTimeouts).AtName("invoke"),
			"Unknown Volume Failover Timeout",
			"The invoke timeout must be known when the action is invoked.",
		))
		return
	}
	timeout, timeoutDiagnostics := config.Timeouts.Invoke(ctx, a.InvokeTimeout(ctx, timeouts.Value{}))
	smerr.AddEnrich(ctx, &resp.Diagnostics, timeoutDiagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if timeout <= 0 {
		smerr.AddOne(ctx, &resp.Diagnostics, diag.NewAttributeErrorDiagnostic(
			path.Root(names.AttrTimeouts).AtName("invoke"),
			"Invalid Volume Failover Timeout",
			"The invoke timeout must be greater than zero.",
		))
		return
	}

	input := ec2.FailoverVolumesInput{}
	var selection string
	if !config.VolumeID.IsNull() {
		input.VolumeId = config.VolumeID.ValueStringPointer()
		selection = fmt.Sprintf("volume %q", config.VolumeID.ValueString())
	} else {
		input.InstanceId = config.InstanceID.ValueStringPointer()
		selection = fmt.Sprintf("eligible volumes attached to instance %q", config.InstanceID.ValueString())
	}

	var sourceActiveAvailabilityZone string
	if !config.SourceActiveAvailabilityZone.IsNull() {
		input.SourceActiveAvailabilityZone = config.SourceActiveAvailabilityZone.ValueStringPointer()
		sourceActiveAvailabilityZone = config.SourceActiveAvailabilityZone.ValueString()
	} else {
		input.SourceActiveAvailabilityZoneId = config.SourceActiveAvailabilityZoneID.ValueStringPointer()
		sourceActiveAvailabilityZone = config.SourceActiveAvailabilityZoneID.ValueString()
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline, _ := ctx.Deadline()

	ctx = tflog.SetField(ctx, "source_active_availability_zone", sourceActiveAvailabilityZone)
	ctx = tflog.SetField(ctx, names.AttrTimeouts, timeout.String())
	if input.VolumeId != nil {
		ctx = tflog.SetField(ctx, "volume_id", aws.ToString(input.VolumeId))
	} else {
		ctx = tflog.SetField(ctx, names.AttrInstanceID, aws.ToString(input.InstanceId))
	}

	cb := fwactions.NewSendProgressFunc(resp)
	conn := a.Meta().EC2Client(ctx)

	cb(ctx, "Starting failover for %s from active Availability Zone %q...", selection, sourceActiveAvailabilityZone)
	tflog.Info(ctx, "Starting EC2 volume failover")

	output, err := startFailoverVolumes(ctx, conn, &input)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
				"Timeout Starting Volume Failover",
				fmt.Sprintf("EC2 did not respond to the volume failover request within %s. The operation might have started.", timeout),
			))
			return
		}
		if errors.Is(err, context.Canceled) {
			smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
				"Volume Failover Invocation Canceled",
				fmt.Sprintf("The volume failover request for %s was canceled. The operation might have started.", selection),
			))
			return
		}
		detail := fmt.Sprintf("Could not confirm that EC2 started volume failover for %s from active Availability Zone %q: %s. The operation might have started.", selection, sourceActiveAvailabilityZone, err)
		if failoverVolumesRequestRejected(err) {
			if tfawserr.ErrCodeEquals(err, errCodeIncorrectState) {
				if complete, inspectErr := inspectFailoverSelection(ctx, conn, &input); inspectErr == nil && complete {
					cb(ctx, "Volume failover is already complete. The source Availability Zone %q is now a standby for %s.", sourceActiveAvailabilityZone, selection)
					return
				}
			}
			detail = fmt.Sprintf("EC2 rejected the volume failover request for %s from active Availability Zone %q: %s", selection, sourceActiveAvailabilityZone, err)
		}
		smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
			"Failed to Start Volume Failover",
			detail,
		))
		return
	}

	targets, err := failoverVolumeTargets(
		output,
		aws.ToString(input.VolumeId),
		aws.ToString(input.SourceActiveAvailabilityZone),
		aws.ToString(input.SourceActiveAvailabilityZoneId),
	)
	if err != nil {
		if errors.Is(err, errNoEligibleFailoverVolumes) {
			alreadyCompleted, inspectErr := inspectFailoverSelection(ctx, conn, &input)
			if inspectErr == nil && alreadyCompleted {
				cb(ctx, "Volume failover completed before EC2 returned the response. The source Availability Zone %q is now a standby for %s.", sourceActiveAvailabilityZone, selection)
				return
			}
			if inspectErr != nil {
				err = fmt.Errorf("%w; inspecting current topology: %w", err, inspectErr)
			}
			smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
				"No Eligible Volumes to Fail Over",
				fmt.Sprintf("EC2 did not find eligible volumes for %s in active Availability Zone %q: %s", selection, sourceActiveAvailabilityZone, err),
			))
			return
		}
		smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
			"Invalid Volume Failover Response",
			fmt.Sprintf("EC2 returned an invalid response after it accepted the volume failover for %s: %s", selection, err),
		))
		return
	}

	volumeIDs := slices.Sorted(maps.Keys(targets))
	cb(ctx, "EC2 accepted failover for %d volume(s). Waiting for the complete target topology...", len(volumeIDs))

	latestProgress := failoverVolumesProgress{
		pendingVolumeIDs: slices.Clone(volumeIDs),
	}
	var lastVerificationError error
	waitTimeout := time.Until(deadline)
	if waitTimeout <= 0 {
		smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
			"Timeout Waiting for Volume Failover",
			fmt.Sprintf("EC2 accepted the volume failover, but the configured timeout of %s expired before verification started.", timeout),
		))
		return
	}
	_, err = actionwait.WaitForStatus(ctx, func(ctx context.Context) (actionwait.FetchResult[failoverVolumesProgress], error) {
		volumes, err := findEBSVolumes(ctx, conn, &ec2.DescribeVolumesInput{
			VolumeIds: volumeIDs,
		})
		if err != nil {
			if failoverVolumesVerificationErrorRetryable(err) {
				lastVerificationError = err
				return actionwait.FetchResult[failoverVolumesProgress]{
					Status: "pending",
					Value:  latestProgress,
				}, nil
			}
			return actionwait.FetchResult[failoverVolumesProgress]{}, fmt.Errorf("describing EC2 volumes: %w", err)
		}
		lastVerificationError = nil

		latestProgress = failoverVolumesProgressFor(volumes, targets)
		status := actionwait.Status("pending")
		if len(latestProgress.pendingVolumeIDs) == 0 {
			status = "complete"
		}

		return actionwait.FetchResult[failoverVolumesProgress]{
			Status: status,
			Value:  latestProgress,
		}, nil
	}, actionwait.Options[failoverVolumesProgress]{
		Timeout:            waitTimeout,
		Interval:           actionwait.FixedInterval(failoverVolumesPollInterval),
		ProgressInterval:   actionwait.DefaultPollInterval,
		SuccessStates:      []actionwait.Status{"complete"},
		TransitionalStates: []actionwait.Status{"pending"},
		ProgressSink: func(fr actionwait.FetchResult[any], _ actionwait.ProgressMeta) {
			progress, ok := fr.Value.(failoverVolumesProgress)
			if !ok {
				return
			}

			cb(ctx, "EC2 volume failover is in progress. %d of %d volume(s) report the target active Availability Zone. Pending volume IDs: %s",
				progress.matchedVolumeCount,
				len(volumeIDs),
				strings.Join(progress.pendingVolumeIDs, ", "),
			)
		},
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
				"Volume Failover Verification Canceled",
				fmt.Sprintf("Verification was canceled while EC2 volume failover was in progress. The operation might continue. Pending volume IDs: %s", strings.Join(latestProgress.pendingVolumeIDs, ", ")),
			))
		} else if errs.IsA[*actionwait.TimeoutError](err) || errors.Is(err, context.DeadlineExceeded) {
			detail := fmt.Sprintf("EC2 volume failover did not report the complete target topology for every volume within %s. Pending volume IDs: %s", timeout, strings.Join(latestProgress.pendingVolumeIDs, ", "))
			if lastVerificationError != nil {
				detail += fmt.Sprintf(". Last verification error: %s", lastVerificationError)
			}
			smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
				"Timeout Waiting for Volume Failover",
				detail,
			))
		} else {
			smerr.AddOne(ctx, &resp.Diagnostics, diag.NewErrorDiagnostic(
				"Failed to Verify Volume Failover",
				fmt.Sprintf("Could not verify the target active Availability Zone for EC2 volume failover: %s", err),
			))
		}
		return
	}

	cb(ctx, "EC2 volume failover completed. All %d volume(s) report the complete target topology.", len(volumeIDs))
	tflog.Info(ctx, "EC2 volume failover completed", map[string]any{
		"volume_ids": volumeIDs,
	})
}

func startFailoverVolumes(ctx context.Context, conn *ec2.Client, input *ec2.FailoverVolumesInput) (*ec2.FailoverVolumesOutput, error) {
	return conn.FailoverVolumes(ctx, input, func(options *ec2.Options) {
		options.Retryer = aws.NopRetryer{}
	})
}

func failoverVolumesRequestRejected(err error) bool {
	responseError, ok := errors.AsType[*smithyhttp.ResponseError](err)
	return ok && responseError.HTTPStatusCode() == http.StatusBadRequest &&
		tfawserr.ErrCodeEquals(err, errCodeIncorrectState, "FailoverNotReady", "FailoverNotAllowed")
}

func failoverVolumeTargets(output *ec2.FailoverVolumesOutput, requestedVolumeID, sourceAvailabilityZone, sourceAvailabilityZoneID string) (map[string]failoverVolumeTarget, error) {
	if output == nil {
		return nil, errors.New("empty FailoverVolumes output")
	}
	if len(output.VolumeFailovers) == 0 {
		return nil, errNoEligibleFailoverVolumes
	}
	if requestedVolumeID != "" && len(output.VolumeFailovers) != 1 {
		return nil, fmt.Errorf("volume-level response contains %d volumes", len(output.VolumeFailovers))
	}

	targets := make(map[string]failoverVolumeTarget, len(output.VolumeFailovers))
	for i, failover := range output.VolumeFailovers {
		volumeID := aws.ToString(failover.VolumeId)
		if volumeID == "" {
			return nil, fmt.Errorf("failover item %d has no volume ID", i)
		}
		if _, ok := targets[volumeID]; ok {
			return nil, fmt.Errorf("volume %q appears more than once", volumeID)
		}
		if requestedVolumeID != "" && volumeID != requestedVolumeID {
			return nil, fmt.Errorf("response contains volume %q instead of requested volume %q", volumeID, requestedVolumeID)
		}

		source := failoverAvailabilityZone{
			availabilityZone:   aws.ToString(failover.SourceActiveAvailabilityZone),
			availabilityZoneID: aws.ToString(failover.SourceActiveAvailabilityZoneId),
		}
		if (sourceAvailabilityZone != "" && source.availabilityZone != "" && source.availabilityZone != sourceAvailabilityZone) ||
			(sourceAvailabilityZoneID != "" && source.availabilityZoneID != "" && source.availabilityZoneID != sourceAvailabilityZoneID) {
			return nil, fmt.Errorf("volume %q reports an unexpected source active Availability Zone", volumeID)
		}

		target := failoverVolumeTarget{
			activeAvailabilityZone: failoverAvailabilityZone{
				availabilityZone:   aws.ToString(failover.TargetActiveAvailabilityZone),
				availabilityZoneID: aws.ToString(failover.TargetActiveAvailabilityZoneId),
			},
		}
		if target.activeAvailabilityZone.isEmpty() {
			return nil, fmt.Errorf("volume %q has no target active Availability Zone", volumeID)
		}
		if target.activeAvailabilityZone.matchesSelector(sourceAvailabilityZone, sourceAvailabilityZoneID) {
			return nil, fmt.Errorf("volume %q reports the source as the target active Availability Zone", volumeID)
		}

		sourceStandbyAvailabilityZones := make([]failoverAvailabilityZone, 0, len(failover.SourceStandbyAvailabilityZones))
		for _, availabilityZone := range failover.SourceStandbyAvailabilityZones {
			sourceStandbyAvailabilityZones = append(sourceStandbyAvailabilityZones, failoverAvailabilityZone{
				availabilityZone:   aws.ToString(availabilityZone.AvailabilityZone),
				availabilityZoneID: aws.ToString(availabilityZone.AvailabilityZoneId),
			})
		}
		if len(sourceStandbyAvailabilityZones) > 0 && !slices.ContainsFunc(sourceStandbyAvailabilityZones, target.activeAvailabilityZone.same) {
			return nil, fmt.Errorf("volume %q does not report the target active Availability Zone as a source standby", volumeID)
		}

		for _, availabilityZone := range failover.TargetStandbyAvailabilityZones {
			target.standbyAvailabilityZones = append(target.standbyAvailabilityZones, failoverAvailabilityZone{
				availabilityZone:   aws.ToString(availabilityZone.AvailabilityZone),
				availabilityZoneID: aws.ToString(availabilityZone.AvailabilityZoneId),
			})
		}
		if len(target.standbyAvailabilityZones) == 0 {
			return nil, fmt.Errorf("volume %q has no target standby Availability Zone", volumeID)
		}
		if !slices.ContainsFunc(target.standbyAvailabilityZones, func(availabilityZone failoverAvailabilityZone) bool {
			return availabilityZone.matchesSelector(sourceAvailabilityZone, sourceAvailabilityZoneID)
		}) {
			return nil, fmt.Errorf("volume %q does not report the source as a target standby Availability Zone", volumeID)
		}

		targets[volumeID] = target
	}

	return targets, nil
}

func failoverVolumesProgressFor(volumes []awstypes.Volume, targets map[string]failoverVolumeTarget) failoverVolumesProgress {
	volumesByID := make(map[string]awstypes.Volume, len(volumes))
	for _, volume := range volumes {
		volumeID := aws.ToString(volume.VolumeId)
		if volumeID != "" {
			volumesByID[volumeID] = volume
		}
	}

	var progress failoverVolumesProgress
	for _, volumeID := range slices.Sorted(maps.Keys(targets)) {
		volume, ok := volumesByID[volumeID]
		if !ok {
			progress.pendingVolumeIDs = append(progress.pendingVolumeIDs, volumeID)
			continue
		}

		switch volume.State {
		case awstypes.VolumeStateAvailable, awstypes.VolumeStateInUse:
		default:
			progress.pendingVolumeIDs = append(progress.pendingVolumeIDs, volumeID)
			continue
		}

		if targets[volumeID].matches(volume) {
			progress.matchedVolumeCount++
			continue
		}

		progress.pendingVolumeIDs = append(progress.pendingVolumeIDs, volumeID)
	}

	return progress
}

func inspectFailoverSelection(ctx context.Context, conn *ec2.Client, input *ec2.FailoverVolumesInput) (bool, error) {
	describeInput := ec2.DescribeVolumesInput{}
	if input.VolumeId != nil {
		describeInput.VolumeIds = []string{aws.ToString(input.VolumeId)}
	} else {
		describeInput.Filters = newAttributeFilterList(map[string]string{
			"attachment.instance-id": aws.ToString(input.InstanceId),
		})
	}

	volumes, err := findEBSVolumes(ctx, conn, &describeInput)
	if err != nil {
		return false, err
	}

	alreadyCompleted := failoverSelectionAlreadyCompletedForVolumes(
		volumes,
		aws.ToString(input.SourceActiveAvailabilityZone),
		aws.ToString(input.SourceActiveAvailabilityZoneId),
	)
	if !alreadyCompleted || input.InstanceId == nil {
		return alreadyCompleted, nil
	}

	instance, err := findInstanceByID(ctx, conn, aws.ToString(input.InstanceId))
	if err != nil {
		return false, err
	}
	if instance.Placement == nil {
		return false, nil
	}

	return (failoverAvailabilityZone{
		availabilityZone:   aws.ToString(instance.Placement.AvailabilityZone),
		availabilityZoneID: aws.ToString(instance.Placement.AvailabilityZoneId),
	}).matchesSelector(
		aws.ToString(input.SourceActiveAvailabilityZone),
		aws.ToString(input.SourceActiveAvailabilityZoneId),
	), nil
}

func failoverSelectionAlreadyCompletedForVolumes(volumes []awstypes.Volume, sourceAvailabilityZone, sourceAvailabilityZoneID string) bool {
	var sourceActive, sourceStandby int
	for _, volume := range volumes {
		if volume.MultiAvailabilityZoneConfiguration == nil {
			continue
		}
		if (failoverAvailabilityZone{
			availabilityZone:   aws.ToString(volume.AvailabilityZone),
			availabilityZoneID: aws.ToString(volume.AvailabilityZoneId),
		}).matchesSelector(sourceAvailabilityZone, sourceAvailabilityZoneID) {
			sourceActive++
		}
		if slices.ContainsFunc(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones, func(availabilityZone awstypes.StandbyVolumeAvailabilityZone) bool {
			return (failoverAvailabilityZone{
				availabilityZone:   aws.ToString(availabilityZone.AvailabilityZone),
				availabilityZoneID: aws.ToString(availabilityZone.AvailabilityZoneId),
			}).matchesSelector(sourceAvailabilityZone, sourceAvailabilityZoneID)
		}) {
			if volume.State != awstypes.VolumeStateAvailable && volume.State != awstypes.VolumeStateInUse {
				return false
			}
			sourceStandby++
		}
	}

	return sourceActive == 0 && sourceStandby > 0
}

func (target failoverVolumeTarget) matches(volume awstypes.Volume) bool {
	if !target.activeAvailabilityZone.matches(aws.ToString(volume.AvailabilityZone), aws.ToString(volume.AvailabilityZoneId)) {
		return false
	}

	if volume.MultiAvailabilityZoneConfiguration == nil ||
		len(target.standbyAvailabilityZones) != len(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones) {
		return false
	}

	for _, targetStandby := range target.standbyAvailabilityZones {
		if !slices.ContainsFunc(volume.MultiAvailabilityZoneConfiguration.StandbyAvailabilityZones, func(actual awstypes.StandbyVolumeAvailabilityZone) bool {
			return targetStandby.matches(aws.ToString(actual.AvailabilityZone), aws.ToString(actual.AvailabilityZoneId))
		}) {
			return false
		}
	}

	return true
}

func (availabilityZone failoverAvailabilityZone) isEmpty() bool {
	return availabilityZone.availabilityZone == "" && availabilityZone.availabilityZoneID == ""
}

func (availabilityZone failoverAvailabilityZone) matches(actualAvailabilityZone, actualAvailabilityZoneID string) bool {
	if availabilityZone.availabilityZone != "" && availabilityZone.availabilityZone != actualAvailabilityZone {
		return false
	}
	if availabilityZone.availabilityZoneID != "" && availabilityZone.availabilityZoneID != actualAvailabilityZoneID {
		return false
	}

	return !availabilityZone.isEmpty()
}

func (availabilityZone failoverAvailabilityZone) same(other failoverAvailabilityZone) bool {
	matched := false
	if availabilityZone.availabilityZone != "" && other.availabilityZone != "" {
		if availabilityZone.availabilityZone != other.availabilityZone {
			return false
		}
		matched = true
	}
	if availabilityZone.availabilityZoneID != "" && other.availabilityZoneID != "" {
		if availabilityZone.availabilityZoneID != other.availabilityZoneID {
			return false
		}
		matched = true
	}

	return matched
}

func (availabilityZone failoverAvailabilityZone) matchesSelector(selectorAvailabilityZone, selectorAvailabilityZoneID string) bool {
	if selectorAvailabilityZone != "" {
		return availabilityZone.availabilityZone == selectorAvailabilityZone
	}

	return selectorAvailabilityZoneID != "" && availabilityZone.availabilityZoneID == selectorAvailabilityZoneID
}

func failoverVolumesVerificationErrorRetryable(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	return awsretry.NewStandard().IsErrorRetryable(err)
}
