// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package ec2

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_ebs_volume", name="EBS Volume")
// @Tags(identifierAttribute="id")
// @IdentityAttribute("id")
// @Testing(tagsTest=false)
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/ec2/types;awstypes;awstypes.Volume")
// @Testing(preIdentityVersion="v6.41.0")
// @Testing(importIgnore="final_snapshot")
// @Testing(plannableImportAction="NoOp")
// @Testing(name="Volume")
// @Testing(generator=false)
func resourceEBSVolume() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceEBSVolumeCreate,
		ReadWithoutTimeout:   resourceEBSVolumeRead,
		UpdateWithoutTimeout: resourceEBSVolumeUpdate,
		DeleteWithoutTimeout: resourceEBSVolumeDelete,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(5 * time.Minute),
			Update: schema.DefaultTimeout(5 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},

		CustomizeDiff:                  resourceEBSVolumeCustomizeDiff,
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{validateEBSVolumeMultiAvailabilityZoneConfig},

		SchemaFunc: func() map[string]*schema.Schema {
			multiAZSchema := multiAvailabilityZoneConfigurationSchema(false)
			multiAZSchema.ForceNew = true
			multiAZAttributes := multiAZSchema.Elem.(*schema.Resource).Schema
			multiAZAttributes[multiAvailabilityZoneStandbyAvailabilityZone].DiffSuppressFunc = ebsVolumeStandbyDiffSuppress
			multiAZAttributes[multiAvailabilityZoneStandbyAvailabilityZoneID].DiffSuppressFunc = ebsVolumeStandbyDiffSuppress

			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrAvailabilityZone: {
					Type:             schema.TypeString,
					Required:         true,
					ForceNew:         true,
					DiffSuppressFunc: ebsVolumeAvailabilityZoneDiffSuppress,
				},
				names.AttrCreateTime: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrEncrypted: {
					Type:     schema.TypeBool,
					Optional: true,
					Computed: true,
					ForceNew: true,
				},
				"final_snapshot": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
				},
				names.AttrIOPS: {
					Type:     schema.TypeInt,
					Optional: true,
					Computed: true,
				},
				names.AttrKMSKeyID: {
					Type:         schema.TypeString,
					Optional:     true,
					Computed:     true,
					ForceNew:     true,
					ValidateFunc: verify.ValidARN,
				},
				"multi_attach_enabled": {
					Type:     schema.TypeBool,
					Optional: true,
					ForceNew: true,
				},
				multiAvailabilityZoneConfiguration: multiAZSchema,
				names.AttrOutpostARN: {
					Type:         schema.TypeString,
					Optional:     true,
					ForceNew:     true,
					ValidateFunc: verify.ValidARN,
				},
				names.AttrSize: {
					Type:         schema.TypeInt,
					Optional:     true,
					Computed:     true,
					AtLeastOneOf: []string{names.AttrSize, names.AttrSnapshotID},
				},
				names.AttrSnapshotID: {
					Type:         schema.TypeString,
					Optional:     true,
					Computed:     true,
					ForceNew:     true,
					AtLeastOneOf: []string{names.AttrSize, names.AttrSnapshotID},
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				names.AttrThroughput: {
					Type:         schema.TypeInt,
					Optional:     true,
					Computed:     true,
					ValidateFunc: validation.IntBetween(125, 2000),
				},
				names.AttrType: {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
				},
				"volume_initialization_rate": {
					Type:         schema.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(100, 300),
				},
			}
		},
	}
}

func resourceEBSVolumeCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	input := ec2.CreateVolumeInput{
		AvailabilityZone:  aws.String(d.Get(names.AttrAvailabilityZone).(string)),
		ClientToken:       aws.String(create.UniqueId(ctx)),
		TagSpecifications: getTagSpecificationsIn(ctx, awstypes.ResourceTypeVolume),
	}

	if value, ok := d.GetOk(names.AttrEncrypted); ok {
		input.Encrypted = aws.Bool(value.(bool))
	}

	if value, ok := d.GetOk(names.AttrIOPS); ok {
		input.Iops = aws.Int32(int32(value.(int)))
	}

	if value, ok := d.GetOk(names.AttrKMSKeyID); ok {
		input.KmsKeyId = aws.String(value.(string))
	}

	if value, ok := d.GetOk("multi_attach_enabled"); ok {
		input.MultiAttachEnabled = aws.Bool(value.(bool))
	}

	if value, ok := d.GetOk(multiAvailabilityZoneConfiguration); ok {
		standbySelector := configuredMultiAvailabilityZoneStandbySelector(d.GetRawConfig().GetAttr(multiAvailabilityZoneConfiguration))
		input.MultiAvailabilityZoneConfiguration = expandMultiAvailabilityZoneConfiguration(value.([]any), standbySelector)
	}

	if value, ok := d.GetOk(names.AttrOutpostARN); ok {
		input.OutpostArn = aws.String(value.(string))
	}

	if value, ok := d.GetOk(names.AttrSize); ok {
		input.Size = aws.Int32(int32(value.(int)))
	}

	if value, ok := d.GetOk(names.AttrSnapshotID); ok {
		input.SnapshotId = aws.String(value.(string))
	}

	if value, ok := d.GetOk(names.AttrThroughput); ok {
		input.Throughput = aws.Int32(int32(value.(int)))
	}

	if value, ok := d.GetOk(names.AttrType); ok {
		input.VolumeType = awstypes.VolumeType(value.(string))
	}

	if value, ok := d.GetOk("volume_initialization_rate"); ok {
		input.VolumeInitializationRate = aws.Int32(int32(value.(int)))
	}

	output, err := conn.CreateVolume(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating EBS Volume: %s", err)
	}

	d.SetId(aws.ToString(output.VolumeId))

	if _, err := waitVolumeCreated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutCreate)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for EBS Volume (%s) create: %s", d.Id(), err)
	}

	return append(diags, resourceEBSVolumeRead(ctx, d, meta)...)
}

func resourceEBSVolumeRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	c := meta.(*conns.AWSClient)
	conn := c.EC2Client(ctx)

	volume, err := findEBSVolumeByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] EBS Volume %s not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading EBS Volume (%s): %s", d.Id(), err)
	}

	if err := resourceEBSVolumeFlatten(ctx, c, volume, d); err != nil {
		return sdkdiag.AppendErrorf(diags, "reading EBS Volume (%s): %s", d.Id(), err)
	}

	return diags
}

func resourceEBSVolumeFlatten(ctx context.Context, awsClient *conns.AWSClient, volume *awstypes.Volume, d *schema.ResourceData) error {
	if err := d.Set(names.AttrARN, ebsVolumeARN(ctx, awsClient, aws.ToString(volume.VolumeId))); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrARN, err)
	}
	if err := d.Set(names.AttrAvailabilityZone, volume.AvailabilityZone); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrAvailabilityZone, err)
	}
	if err := d.Set(names.AttrCreateTime, volume.CreateTime.Format(time.RFC3339)); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrCreateTime, err)
	}
	if err := d.Set(names.AttrEncrypted, volume.Encrypted); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrEncrypted, err)
	}
	if err := d.Set(names.AttrIOPS, volume.Iops); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrIOPS, err)
	}
	if err := d.Set(names.AttrKMSKeyID, volume.KmsKeyId); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrKMSKeyID, err)
	}
	if err := d.Set("multi_attach_enabled", volume.MultiAttachEnabled); err != nil {
		return fmt.Errorf("setting multi_attach_enabled: %w", err)
	}
	if err := d.Set(multiAvailabilityZoneConfiguration, flattenMultiAvailabilityZoneConfiguration(volume)); err != nil {
		return fmt.Errorf("setting %s: %w", multiAvailabilityZoneConfiguration, err)
	}
	if err := d.Set(names.AttrOutpostARN, volume.OutpostArn); err != nil {
		return fmt.Errorf("setting outpost_arn: %w", err)
	}
	if err := d.Set(names.AttrSize, volume.Size); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrSize, err)
	}
	if err := d.Set(names.AttrSnapshotID, volume.SnapshotId); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrSnapshotID, err)
	}
	if err := d.Set(names.AttrThroughput, volume.Throughput); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrThroughput, err)
	}
	if err := d.Set(names.AttrType, volume.VolumeType); err != nil {
		return fmt.Errorf("setting %s: %w", names.AttrType, err)
	}
	if err := d.Set("volume_initialization_rate", volume.VolumeInitializationRate); err != nil {
		return fmt.Errorf("setting volume_initialization_rate: %w", err)
	}

	setTagsOut(ctx, volume.Tags)

	return nil
}

func resourceEBSVolumeUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	if d.HasChangesExcept(names.AttrTags, names.AttrTagsAll) {
		input := ec2.ModifyVolumeInput{
			VolumeId: aws.String(d.Id()),
		}
		var standbySelector, standbyValue string

		if d.HasChange(names.AttrIOPS) {
			input.Iops = aws.Int32(int32(d.Get(names.AttrIOPS).(int)))
		}

		if d.HasChange(names.AttrSize) {
			input.Size = aws.Int32(int32(d.Get(names.AttrSize).(int)))
		}

		if d.HasChange(multiAvailabilityZoneConfiguration) {
			rawConfiguration := d.GetRawConfig().GetAttr(multiAvailabilityZoneConfiguration)
			standbySelector = configuredMultiAvailabilityZoneStandbySelector(rawConfiguration)
			standbyValue = configuredMultiAvailabilityZoneStandbyValue(rawConfiguration, standbySelector)
			if standbySelector == "" || standbyValue == "" {
				return sdkdiag.AppendErrorf(diags, "modifying EBS Volume (%s): could not determine the configured standby Availability Zone", d.Id())
			}
			input.MultiAvailabilityZoneConfiguration = expandMultiAvailabilityZoneConfigurationForModify(d.Get(multiAvailabilityZoneConfiguration).([]any), standbySelector)
		}

		// "If no throughput value is specified, the existing value is retained."
		// Not currently correct, so always specify any non-zero throughput value.
		// Throughput is valid only for gp3 volumes.
		if v := d.Get(names.AttrThroughput).(int); v > 0 && d.Get(names.AttrType).(string) == string(awstypes.VolumeTypeGp3) {
			input.Throughput = aws.Int32(int32(v))
		}

		if d.HasChange(names.AttrType) {
			volumeType := awstypes.VolumeType(d.Get(names.AttrType).(string))
			input.VolumeType = volumeType

			// Get Iops value because in the ec2.ModifyVolumeInput API,
			// if you change the volume type to io1, io2, or gp3, the default is 3,000.
			// https://docs.aws.amazon.com/AWSEC2/latest/APIReference/API_ModifyVolume.html
			if volumeType == awstypes.VolumeTypeIo1 || volumeType == awstypes.VolumeTypeIo2 || volumeType == awstypes.VolumeTypeGp3 {
				input.Iops = aws.Int32(int32(d.Get(names.AttrIOPS).(int)))
			}
		}

		var previousModification *awstypes.VolumeModification
		if d.HasChange(multiAvailabilityZoneConfiguration) {
			var err error
			previousModification, err = findVolumeModificationByID(ctx, conn, d.Id())
			if err != nil && !retry.NotFound(err) {
				return sdkdiag.AppendErrorf(diags, "reading EBS Volume (%s) modification before update: %s", d.Id(), err)
			}
		}

		output, err := conn.ModifyVolume(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "modifying EBS Volume (%s): %s", d.Id(), err)
		}

		if d.HasChange(multiAvailabilityZoneConfiguration) {
			var modification *awstypes.VolumeModification
			if output != nil {
				modification = output.VolumeModification
			}
			if _, err := waitEBSVolumeMultiAvailabilityZoneConfigurationUpdated(ctx, conn, d.Id(), standbySelector, standbyValue, modification, previousModification, d.Timeout(schema.TimeoutUpdate)); err != nil {
				return sdkdiag.AppendErrorf(diags, "waiting for EBS Volume (%s) Multi-AZ configuration update: %s", d.Id(), err)
			}
		} else if _, err := waitVolumeUpdated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for EBS Volume (%s) update: %s", d.Id(), err)
		}
	}

	return append(diags, resourceEBSVolumeRead(ctx, d, meta)...)
}

func resourceEBSVolumeDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	if d.Get("final_snapshot").(bool) {
		input := ec2.CreateSnapshotInput{
			TagSpecifications: tagSpecificationsFromMap(ctx, d.Get(names.AttrTagsAll).(map[string]any), awstypes.ResourceTypeSnapshot),
			VolumeId:          aws.String(d.Id()),
		}

		outputRaw, err := tfresource.RetryWhenAWSErrMessageContains(ctx, 1*time.Minute,
			func(ctx context.Context) (any, error) {
				return conn.CreateSnapshot(ctx, &input)
			},
			errCodeSnapshotCreationPerVolumeRateExceeded, "The maximum per volume CreateSnapshot request rate has been exceeded")

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "creating EBS Snapshot (%s): %s", d.Id(), err)
		}

		snapshotID := aws.ToString(outputRaw.(*ec2.CreateSnapshotOutput).SnapshotId)

		_, err = tfresource.RetryWhenAWSErrCodeEquals(ctx, d.Timeout(schema.TimeoutDelete),
			func(ctx context.Context) (any, error) {
				return waitSnapshotCompleted(ctx, conn, snapshotID, d.Timeout(schema.TimeoutDelete))
			},
			errCodeResourceNotReady)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for EBS Snapshot (%s) create: %s", snapshotID, err)
		}
	}

	log.Printf("[DEBUG] Deleting EBS Volume: %s", d.Id())
	input := ec2.DeleteVolumeInput{
		VolumeId: aws.String(d.Id()),
	}
	_, err := tfresource.RetryWhenAWSErrCodeEquals(ctx, d.Timeout(schema.TimeoutDelete),
		func(ctx context.Context) (any, error) {
			return conn.DeleteVolume(ctx, &input)
		},
		errCodeVolumeInUse)

	if tfawserr.ErrCodeEquals(err, errCodeInvalidVolumeNotFound) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting EBS Volume (%s): %s", d.Id(), err)
	}

	if _, err := waitVolumeDeleted(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for EBS Volume (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func resourceEBSVolumeCustomizeDiff(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
	iops := diff.Get(names.AttrIOPS).(int)
	multiAttachEnabled := diff.Get("multi_attach_enabled").(bool)
	multiAZConfiguration := diff.Get(multiAvailabilityZoneConfiguration).([]any)
	outpostARN := diff.Get(names.AttrOutpostARN).(string)
	throughput := diff.Get(names.AttrThroughput).(int)
	volumeType := awstypes.VolumeType(diff.Get(names.AttrType).(string))
	rawConfig := diff.GetRawConfig()

	if err := validateEBSVolumeMultiAvailabilityZoneTopology(ctx, diff, meta); err != nil {
		return err
	}

	if !rawConfig.IsNull() {
		fallbackVolumeType := awstypes.VolumeType("")
		if diff.Id() != "" {
			fallbackVolumeType = volumeType
		}
		if err := validateRawMultiAvailabilityZoneVolumeType(rawConfig.GetAttr(names.AttrType), rawConfig.GetAttr(multiAvailabilityZoneConfiguration), fallbackVolumeType); err != nil {
			return err
		}
	}

	if err := validateMultiAvailabilityZoneConfiguration(
		multiAttachEnabled,
		outpostARN,
		multiAZConfiguration,
	); err != nil {
		return err
	}

	if diff.Id() == "" {
		// Create.

		// Iops is required for io1 and io2 volumes.
		// The default for gp3 volumes is 3,000 IOPS.
		// This parameter is not supported for gp2, st1, sc1, or standard volumes.
		// Hard validation in place to return an error if IOPs are provided
		// for an unsupported storage type.
		// Reference: https://github.com/hashicorp/terraform-provider-aws/issues/12667
		switch volumeType {
		case awstypes.VolumeTypeIo1, awstypes.VolumeTypeIo2:
			if iops == 0 {
				return fmt.Errorf("'iops' must be set when 'type' is '%s'", volumeType)
			}

		case awstypes.VolumeTypeGp3:

		default:
			if iops != 0 {
				return fmt.Errorf("'iops' must not be set when 'type' is '%s'", volumeType)
			}
		}

		// MultiAttachEnabled is supported with io1 & io2 volumes only.
		if multiAttachEnabled && volumeType != awstypes.VolumeTypeIo1 && volumeType != awstypes.VolumeTypeIo2 {
			return fmt.Errorf("'multi_attach_enabled' must not be set when 'type' is '%s'", volumeType)
		}

		// Throughput is valid only for gp3 volumes.
		if throughput > 0 && volumeType != awstypes.VolumeTypeGp3 {
			return fmt.Errorf("'throughput' must not be set when 'type' is '%s'", volumeType)
		}

		if !rawConfig.IsNull() {
			if v := rawConfig.GetAttr(names.AttrSnapshotID); v.IsKnown() && v.IsNull() {
				if v := rawConfig.GetAttr("volume_initialization_rate"); v.IsKnown() && !v.IsNull() {
					return fmt.Errorf("'volume_initialization_rate' must not be set unless 'snapshot_id' is set")
				}
			}
		}
	} else {
		// Update.

		// Setting 'iops = 0' is a no-op if the volume type does not require Iops to be specified.
		if diff.HasChange(names.AttrIOPS) && volumeType != awstypes.VolumeTypeIo1 && volumeType != awstypes.VolumeTypeIo2 && volumeType != awstypes.VolumeTypeGp3 && iops == 0 {
			return diff.Clear(names.AttrIOPS)
		}
	}

	return nil
}

func waitEBSVolumeMultiAvailabilityZoneConfigurationUpdated(ctx context.Context, conn *ec2.Client, id, standbySelector, standbyValue string, expectedModification, previousModification *awstypes.VolumeModification, timeout time.Duration) (*awstypes.Volume, error) {
	stateConf := &retry.StateChangeConf{
		Pending:    []string{"pending"},
		Target:     []string{"updated"},
		Timeout:    timeout,
		Delay:      10 * time.Second,
		MinTimeout: 3 * time.Second,
		Refresh: func(ctx context.Context) (any, string, error) {
			modification, err := findVolumeModificationByID(ctx, conn, id)
			if retry.NotFound(err) {
				return nil, "pending", nil
			}
			if err != nil {
				return nil, "", err
			}
			if !ebsVolumeMultiAvailabilityZoneModificationMatches(modification, expectedModification, previousModification, standbySelector, standbyValue) {
				if expectedModification != nil && expectedModification.StartTime != nil {
					return modification, "pending", nil
				}
				if previousModification != nil && previousModification.StartTime != nil && modification.StartTime != nil {
					return modification, "pending", nil
				}
				if !multiAvailabilityZoneConfigurationMatches(modification.TargetMultiAvailabilityZoneConfiguration, standbySelector, standbyValue) ||
					(modification.ModificationState != awstypes.VolumeModificationStateCompleted && modification.ModificationState != awstypes.VolumeModificationStateOptimizing) {
					return modification, "pending", nil
				}
			}
			switch modification.ModificationState {
			case awstypes.VolumeModificationStateModifying:
				return modification, "pending", nil
			case awstypes.VolumeModificationStateFailed:
				return modification, "", fmt.Errorf("volume modification failed: %s", aws.ToString(modification.StatusMessage))
			case awstypes.VolumeModificationStateCompleted, awstypes.VolumeModificationStateOptimizing:
			default:
				return modification, string(modification.ModificationState), nil
			}

			output, err := findEBSVolumeByID(ctx, conn, id)
			if err != nil {
				return nil, "", err
			}
			if multiAvailabilityZoneConfigurationMatches(output.MultiAvailabilityZoneConfiguration, standbySelector, standbyValue) {
				return output, "updated", nil
			}

			return output, "pending", nil
		},
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)
	if output, ok := outputRaw.(*awstypes.Volume); ok {
		return output, err
	}

	return nil, err
}

func ebsVolumeMultiAvailabilityZoneModificationMatches(modification, expectedModification, previousModification *awstypes.VolumeModification, standbySelector, standbyValue string) bool {
	if modification == nil {
		return false
	}
	if expectedModification != nil && expectedModification.StartTime != nil {
		return modification.StartTime != nil && modification.StartTime.Equal(*expectedModification.StartTime)
	}
	if previousModification == nil || previousModification.StartTime == nil || modification.StartTime == nil {
		return false
	}

	// A state change alone cannot identify a new operation without service timestamps.
	return modification.StartTime.After(*previousModification.StartTime) &&
		multiAvailabilityZoneConfigurationMatches(modification.TargetMultiAvailabilityZoneConfiguration, standbySelector, standbyValue)
}

func ebsVolumeARN(ctx context.Context, c *conns.AWSClient, volumeID string) string {
	return c.RegionalARN(ctx, names.EC2, "volume/"+volumeID)
}
