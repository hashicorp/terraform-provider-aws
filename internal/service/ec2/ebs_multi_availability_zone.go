// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	multiAvailabilityZoneConfiguration             = "multi_availability_zone_configuration"
	multiAvailabilityZoneActiveAvailabilityZone    = "active_availability_zone"
	multiAvailabilityZoneActiveAvailabilityZoneID  = "active_availability_zone_id"
	multiAvailabilityZoneConfigurationType         = "configuration_type"
	multiAvailabilityZoneStandbyAvailabilityZone   = "standby_availability_zone"
	multiAvailabilityZoneStandbyAvailabilityZoneID = "standby_availability_zone_id"
)

func multiAvailabilityZoneConfigurationSchema(forceNew bool) *schema.Schema {
	configuration := &schema.Schema{
		Type:     schema.TypeList,
		Optional: true,
		MaxItems: 1,
		ForceNew: forceNew,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				multiAvailabilityZoneActiveAvailabilityZone: {
					Type:     schema.TypeString,
					Computed: true,
				},
				multiAvailabilityZoneActiveAvailabilityZoneID: {
					Type:     schema.TypeString,
					Computed: true,
				},
				multiAvailabilityZoneConfigurationType: {
					Type:             schema.TypeString,
					Required:         true,
					ForceNew:         forceNew,
					ValidateDiagFunc: enum.Validate[awstypes.MultiAzConfigurationType](),
				},
				multiAvailabilityZoneStandbyAvailabilityZone: {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ForceNew:         forceNew,
					ValidateFunc:     validation.StringIsNotEmpty,
					DiffSuppressFunc: multiAvailabilityZoneStandbyDiffSuppressFunc,
				},
				multiAvailabilityZoneStandbyAvailabilityZoneID: {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ForceNew:         forceNew,
					ValidateFunc:     validation.StringIsNotEmpty,
					DiffSuppressFunc: multiAvailabilityZoneStandbyDiffSuppressFunc,
				},
			},
		},
	}
	if forceNew {
		// Instance block devices can inherit their topology from a launch template.
		configuration.Computed = true
		configuration.ConfigMode = schema.SchemaConfigModeAttr
	}

	return configuration
}

func multiAvailabilityZoneConfigurationComputedSchema() *schema.Schema {
	return &schema.Schema{
		Type:     schema.TypeList,
		Computed: true,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				multiAvailabilityZoneActiveAvailabilityZone: {
					Type:     schema.TypeString,
					Computed: true,
				},
				multiAvailabilityZoneActiveAvailabilityZoneID: {
					Type:     schema.TypeString,
					Computed: true,
				},
				multiAvailabilityZoneConfigurationType: {
					Type:     schema.TypeString,
					Computed: true,
				},
				multiAvailabilityZoneStandbyAvailabilityZone: {
					Type:     schema.TypeString,
					Computed: true,
				},
				multiAvailabilityZoneStandbyAvailabilityZoneID: {
					Type:     schema.TypeString,
					Computed: true,
				},
			},
		},
	}
}

func expandMultiAvailabilityZoneConfiguration(tfList []any, standbySelector string) *awstypes.MultiAvailabilityZoneVolumeConfigurationRequest {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap := tfList[0].(map[string]any)
	apiObject := &awstypes.MultiAvailabilityZoneVolumeConfigurationRequest{
		ConfigurationType: awstypes.MultiAzConfigurationType(tfMap[multiAvailabilityZoneConfigurationType].(string)),
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZoneRequest{
			expandStandbyVolumeAvailabilityZone(tfMap, standbySelector),
		},
	}

	return apiObject
}

func expandMultiAvailabilityZoneConfigurationForModify(tfList []any, standbySelector string) *awstypes.MultiAvailabilityZoneVolumeConfigurationModifyRequest {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap := tfList[0].(map[string]any)
	apiObject := &awstypes.MultiAvailabilityZoneVolumeConfigurationModifyRequest{
		ConfigurationType: awstypes.MultiAzConfigurationType(tfMap[multiAvailabilityZoneConfigurationType].(string)),
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZoneRequest{
			expandStandbyVolumeAvailabilityZone(tfMap, standbySelector),
		},
	}

	return apiObject
}

func expandMultiAvailabilityZoneConfigurationForBlockDevice(tfList []any, standbySelector string) *awstypes.MultiAvailabilityZoneVolumeConfiguration {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	tfMap := tfList[0].(map[string]any)
	standbyAvailabilityZone := expandStandbyVolumeAvailabilityZone(tfMap, standbySelector)
	apiObject := &awstypes.MultiAvailabilityZoneVolumeConfiguration{
		ConfigurationType: awstypes.MultiAzConfigurationType(tfMap[multiAvailabilityZoneConfigurationType].(string)),
		StandbyAvailabilityZones: []awstypes.StandbyVolumeAvailabilityZone{
			{
				AvailabilityZone:   standbyAvailabilityZone.AvailabilityZone,
				AvailabilityZoneId: standbyAvailabilityZone.AvailabilityZoneId,
			},
		},
	}

	return apiObject
}

func expandStandbyVolumeAvailabilityZone(tfMap map[string]any, standbySelector string) awstypes.StandbyVolumeAvailabilityZoneRequest {
	apiObject := awstypes.StandbyVolumeAvailabilityZoneRequest{}

	switch standbySelector {
	case multiAvailabilityZoneStandbyAvailabilityZone:
		if v, ok := tfMap[multiAvailabilityZoneStandbyAvailabilityZone].(string); ok && v != "" {
			apiObject.AvailabilityZone = aws.String(v)
		}
	case multiAvailabilityZoneStandbyAvailabilityZoneID:
		if v, ok := tfMap[multiAvailabilityZoneStandbyAvailabilityZoneID].(string); ok && v != "" {
			apiObject.AvailabilityZoneId = aws.String(v)
		}
	}

	return apiObject
}

func flattenMultiAvailabilityZoneConfiguration(volume *awstypes.Volume) []any {
	if volume.MultiAvailabilityZoneConfiguration == nil {
		return nil
	}

	apiObject := volume.MultiAvailabilityZoneConfiguration
	tfMap := map[string]any{
		multiAvailabilityZoneActiveAvailabilityZone:   aws.ToString(volume.AvailabilityZone),
		multiAvailabilityZoneActiveAvailabilityZoneID: aws.ToString(volume.AvailabilityZoneId),
		multiAvailabilityZoneConfigurationType:        string(apiObject.ConfigurationType),
	}

	if len(apiObject.StandbyAvailabilityZones) > 0 {
		tfMap[multiAvailabilityZoneStandbyAvailabilityZone] = aws.ToString(apiObject.StandbyAvailabilityZones[0].AvailabilityZone)
		tfMap[multiAvailabilityZoneStandbyAvailabilityZoneID] = aws.ToString(apiObject.StandbyAvailabilityZones[0].AvailabilityZoneId)
	}

	return []any{tfMap}
}

func validateMultiAvailabilityZoneConfiguration(multiAttachEnabled bool, outpostARN string, tfList []any) error {
	if len(tfList) == 0 || tfList[0] == nil {
		return nil
	}

	if multiAttachEnabled {
		return fmt.Errorf("%q cannot be used with %q", multiAvailabilityZoneConfiguration, "multi_attach_enabled")
	}

	if outpostARN != "" {
		return fmt.Errorf("%q cannot be used with %q", multiAvailabilityZoneConfiguration, names.AttrOutpostARN)
	}

	return nil
}

func validateRawMultiAvailabilityZoneVolumeType(volumeType, tfList cty.Value, fallbackVolumeType awstypes.VolumeType) error {
	if !tfList.IsKnown() || tfList.IsNull() || tfList.LengthInt() == 0 || !volumeType.IsKnown() {
		return nil
	}
	if volumeType.IsNull() {
		return validateMultiAvailabilityZoneVolumeType(fallbackVolumeType)
	}

	return validateMultiAvailabilityZoneVolumeType(awstypes.VolumeType(volumeType.AsString()))
}

func validateMultiAvailabilityZoneVolumeType(volumeType awstypes.VolumeType) error {
	if volumeType != awstypes.VolumeTypeGp3 && volumeType != awstypes.VolumeTypeIo2 {
		return fmt.Errorf("%q requires volume type %q or %q", multiAvailabilityZoneConfiguration, awstypes.VolumeTypeGp3, awstypes.VolumeTypeIo2)
	}

	return nil
}

func validateRawMultiAvailabilityZoneConfiguration(tfList cty.Value) error {
	if !tfList.IsKnown() || tfList.IsNull() {
		return nil
	}

	for it := tfList.ElementIterator(); it.Next(); {
		_, tfMap := it.Element()
		if !tfMap.IsKnown() || tfMap.IsNull() {
			continue
		}

		standbyAvailabilityZone := tfMap.GetAttr(multiAvailabilityZoneStandbyAvailabilityZone)
		standbyAvailabilityZoneID := tfMap.GetAttr(multiAvailabilityZoneStandbyAvailabilityZoneID)
		if !standbyAvailabilityZone.IsKnown() || !standbyAvailabilityZoneID.IsKnown() {
			continue
		}
		if standbyAvailabilityZone.IsNull() == standbyAvailabilityZoneID.IsNull() {
			return fmt.Errorf("exactly one of %q or %q must be configured", multiAvailabilityZoneStandbyAvailabilityZone, multiAvailabilityZoneStandbyAvailabilityZoneID)
		}
	}

	return nil
}

func validateEBSVolumeMultiAvailabilityZoneConfig(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
	if req.RawConfig.IsNull() {
		return
	}
	if err := validateRawMultiAvailabilityZoneConfiguration(req.RawConfig.GetAttr(multiAvailabilityZoneConfiguration)); err != nil {
		resp.Diagnostics = sdkdiag.AppendFromErr(resp.Diagnostics, err)
	}
}

func validateInstanceMultiAvailabilityZoneConfig(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
	if req.RawConfig.IsNull() {
		return
	}
	for _, attribute := range []string{"ebs_block_device", "root_block_device"} {
		blockDevices := req.RawConfig.GetAttr(attribute)
		if !blockDevices.IsKnown() || blockDevices.IsNull() {
			continue
		}
		for it := blockDevices.ElementIterator(); it.Next(); {
			_, device := it.Element()
			if !device.IsKnown() || device.IsNull() {
				continue
			}
			if err := validateRawMultiAvailabilityZoneConfiguration(device.GetAttr(multiAvailabilityZoneConfiguration)); err != nil {
				resp.Diagnostics = sdkdiag.AppendErrorf(resp.Diagnostics, "%s: %s", attribute, err)
				return
			}
		}
	}
}

// Terraform copies ignored selectors from state into the configuration passed to CustomizeDiff.
func plannedMultiAvailabilityZoneConfiguration(configuration cty.Value, prior []any) (cty.Value, error) {
	if !configuration.IsKnown() || configuration.IsNull() || configuration.LengthInt() != 1 || len(prior) != 1 || prior[0] == nil {
		return configuration, nil
	}
	block := configuration.Index(cty.NumberIntVal(0))
	if !block.IsKnown() || block.IsNull() {
		return configuration, nil
	}
	name := block.GetAttr(multiAvailabilityZoneStandbyAvailabilityZone)
	id := block.GetAttr(multiAvailabilityZoneStandbyAvailabilityZoneID)
	if name.IsNull() || id.IsNull() {
		return configuration, nil
	}
	previous := prior[0].(map[string]any)
	nameMatches := name.IsKnown() && name.AsString() == previous[multiAvailabilityZoneStandbyAvailabilityZone]
	idMatches := id.IsKnown() && id.AsString() == previous[multiAvailabilityZoneStandbyAvailabilityZoneID]
	var ignoredSelector string
	switch {
	case nameMatches && idMatches:
		return cty.NullVal(configuration.Type()), nil
	case nameMatches:
		ignoredSelector = multiAvailabilityZoneStandbyAvailabilityZone
	case idMatches:
		ignoredSelector = multiAvailabilityZoneStandbyAvailabilityZoneID
	case !name.IsKnown() || !id.IsKnown():
		return configuration, nil
	default:
		return configuration, fmt.Errorf("could not determine the planned standby Availability Zone")
	}

	values := block.AsValueMap()
	values[ignoredSelector] = cty.NullVal(cty.String)
	return cty.ListVal([]cty.Value{cty.ObjectVal(values)}), nil
}

func configuredMultiAvailabilityZoneStandbySelector(tfList cty.Value) string {
	if !tfList.IsKnown() || tfList.IsNull() {
		return ""
	}

	for it := tfList.ElementIterator(); it.Next(); {
		_, tfMap := it.Element()
		if !tfMap.IsKnown() || tfMap.IsNull() {
			continue
		}

		for _, attribute := range []string{
			multiAvailabilityZoneStandbyAvailabilityZone,
			multiAvailabilityZoneStandbyAvailabilityZoneID,
		} {
			value := tfMap.GetAttr(attribute)
			if value.IsKnown() && !value.IsNull() {
				return attribute
			}
		}
	}

	return ""
}

func configuredMultiAvailabilityZoneStandbyValue(tfList cty.Value, selector string) string {
	if selector == "" || !tfList.IsKnown() || tfList.IsNull() {
		return ""
	}

	for it := tfList.ElementIterator(); it.Next(); {
		_, tfMap := it.Element()
		if !tfMap.IsKnown() || tfMap.IsNull() {
			continue
		}

		value := tfMap.GetAttr(selector)
		if value.IsKnown() && !value.IsNull() {
			return value.AsString()
		}
	}

	return ""
}

func configuredBlockDeviceMultiAvailabilityZoneStandbySelector(tfList cty.Value, deviceName string) string {
	if !tfList.IsKnown() || tfList.IsNull() {
		return ""
	}

	for it := tfList.ElementIterator(); it.Next(); {
		_, tfMap := it.Element()
		if !tfMap.IsKnown() || tfMap.IsNull() {
			continue
		}
		if deviceName != "" {
			configuredDeviceName := tfMap.GetAttr(names.AttrDeviceName)
			if !configuredDeviceName.IsKnown() || configuredDeviceName.IsNull() || configuredDeviceName.AsString() != deviceName {
				continue
			}
		}

		return configuredMultiAvailabilityZoneStandbySelector(tfMap.GetAttr(multiAvailabilityZoneConfiguration))
	}

	return ""
}

func multiAvailabilityZoneConfigurationMatches(apiObject *awstypes.MultiAvailabilityZoneVolumeConfiguration, selector, value string) bool {
	if apiObject == nil || len(apiObject.StandbyAvailabilityZones) != 1 {
		return false
	}

	switch selector {
	case multiAvailabilityZoneStandbyAvailabilityZone:
		return aws.ToString(apiObject.StandbyAvailabilityZones[0].AvailabilityZone) == value
	case multiAvailabilityZoneStandbyAvailabilityZoneID:
		return aws.ToString(apiObject.StandbyAvailabilityZones[0].AvailabilityZoneId) == value
	default:
		return false
	}
}

func ebsVolumeAvailabilityZoneDiffSuppress(_, old, _ string, d *schema.ResourceData) bool {
	if old == "" || oldResourceDataString(d, multiAvailabilityZoneConfiguration+".0."+multiAvailabilityZoneActiveAvailabilityZone) == "" {
		return false
	}
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() {
		return false
	}
	configuration := rawConfig.GetAttr(multiAvailabilityZoneConfiguration)

	// A Multi-AZ volume's active AZ can change without replacing the volume.
	return configuration.IsKnown() && !configuration.IsNull() && configuration.LengthInt() == 1
}

func ebsVolumeStandbyDiffSuppress(key, old, new string, d *schema.ResourceData) bool {
	if old == "" || new == "" || old == new {
		return false
	}
	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() {
		return false
	}
	creationAZ := rawConfig.GetAttr(names.AttrAvailabilityZone)
	prefix := multiAvailabilityZoneConfiguration + ".0."
	activeAZ := oldResourceDataString(d, prefix+multiAvailabilityZoneActiveAvailabilityZone)
	if !creationAZ.IsKnown() || creationAZ.IsNull() || activeAZ == "" || creationAZ.AsString() == activeAZ {
		return false
	}
	if strings.HasSuffix(key, multiAvailabilityZoneStandbyAvailabilityZoneID) {
		return new == oldResourceDataString(d, prefix+multiAvailabilityZoneActiveAvailabilityZoneID)
	}
	return new == activeAZ
}

func validateInstanceMultiAvailabilityZoneConfigurations(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
	rawConfig := diff.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() {
		return nil
	}
	primaryAvailabilityZone := rawConfig.GetAttr(names.AttrAvailabilityZone)
	if primaryAvailabilityZone.IsKnown() && primaryAvailabilityZone.IsNull() && !diff.HasChanges(names.AttrSubnetID, "network_interface", names.AttrLaunchTemplate) {
		old, _ := diff.GetChange(names.AttrAvailabilityZone)
		if value, ok := old.(string); ok && value != "" {
			primaryAvailabilityZone = cty.StringVal(value)
		}
	}
	availabilityZoneID := availabilityZoneIDLookup(ctx, diff, meta)

	for _, attribute := range []string{"ebs_block_device", "root_block_device"} {
		requiresReplacement := false
		blockDevices := rawConfig.GetAttr(attribute)
		if blockDevices.IsKnown() && !blockDevices.IsNull() {
			old, _ := diff.GetChange(attribute)
			var oldBlockDevices []any
			switch value := old.(type) {
			case *schema.Set:
				oldBlockDevices = value.List()
			case []any:
				oldBlockDevices = value
			}

			for it := blockDevices.ElementIterator(); it.Next(); {
				_, blockDevice := it.Element()
				if !blockDevice.IsKnown() || blockDevice.IsNull() {
					continue
				}
				multiAZConfiguration := blockDevice.GetAttr(multiAvailabilityZoneConfiguration)
				var oldConfiguration []any
				for _, oldBlockDevice := range oldBlockDevices {
					oldBlockDevice := oldBlockDevice.(map[string]any)
					if attribute == "ebs_block_device" {
						deviceName := blockDevice.GetAttr(names.AttrDeviceName)
						if !deviceName.IsKnown() || deviceName.IsNull() || oldBlockDevice[names.AttrDeviceName] != deviceName.AsString() {
							continue
						}
					}
					oldConfiguration, _ = oldBlockDevice[multiAvailabilityZoneConfiguration].([]any)
					break
				}
				plannedConfiguration, err := plannedMultiAvailabilityZoneConfiguration(multiAZConfiguration, oldConfiguration)
				if err != nil {
					return fmt.Errorf("%s: %w", attribute, err)
				}
				if attribute == "ebs_block_device" && diff.Id() != "" &&
					instanceBlockDeviceMultiAvailabilityZoneChanged(primaryAvailabilityZone, plannedConfiguration, oldConfiguration) {
					requiresReplacement = true
				}
				if !multiAZConfiguration.IsKnown() || multiAZConfiguration.IsNull() || multiAZConfiguration.LengthInt() == 0 {
					continue
				}
				if err := validateMultiAvailabilityZoneTopology(primaryAvailabilityZone, plannedConfiguration, oldConfiguration, availabilityZoneID); err != nil {
					return fmt.Errorf("%s: %w", attribute, err)
				}

				volumeType := blockDevice.GetAttr(names.AttrVolumeType)
				if !volumeType.IsKnown() {
					continue
				}
				if volumeType.IsNull() {
					continue
				}
				if err := validateMultiAvailabilityZoneVolumeType(awstypes.VolumeType(volumeType.AsString())); err != nil {
					return fmt.Errorf("%s: %w", attribute, err)
				}
			}
		}
		if requiresReplacement {
			old, new := diff.GetChange(attribute)
			if old.(*schema.Set).HashEqual(new) {
				// The SDK EBS set hash excludes MAZ fields.
				if err := diff.SetNewComputed(attribute); err != nil {
					return err
				}
			}
			if err := diff.ForceNew(attribute); err != nil {
				return err
			}
		}
	}

	return nil
}

func instanceBlockDeviceMultiAvailabilityZoneChanged(primaryAvailabilityZone, configuration cty.Value, oldConfiguration []any) bool {
	if !configuration.IsKnown() {
		return true
	}
	if configuration.IsNull() {
		return false
	}
	if configuration.LengthInt() == 0 {
		return len(oldConfiguration) != 0
	}
	if len(oldConfiguration) != 1 {
		return true
	}
	current, ok := oldConfiguration[0].(map[string]any)
	if !ok {
		return true
	}
	desired := configuration.Index(cty.NumberIntVal(0))
	if !desired.IsKnown() || desired.IsNull() {
		return true
	}
	configurationType := desired.GetAttr(multiAvailabilityZoneConfigurationType)
	if !configurationType.IsKnown() || configurationType.IsNull() || current[multiAvailabilityZoneConfigurationType] != configurationType.AsString() {
		return true
	}
	selector := configuredMultiAvailabilityZoneStandbySelector(configuration)
	value := configuredMultiAvailabilityZoneStandbyValue(configuration, selector)
	if selector == "" || value == "" {
		return true
	}
	if current[selector] == value {
		return false
	}
	if !primaryAvailabilityZone.IsKnown() || primaryAvailabilityZone.IsNull() {
		return true
	}
	primary := primaryAvailabilityZone.AsString()
	return !multiAvailabilityZoneStandbyRoleSwapEquivalent(current, primary, primary, selector == multiAvailabilityZoneStandbyAvailabilityZoneID, value)
}

func multiAvailabilityZoneStandbyDiffSuppressFunc(k, old, new string, d *schema.ResourceData) bool {
	if old == new || old == "" || new == "" {
		return false
	}

	rawConfig := d.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() {
		return false
	}
	rawPrimaryAvailabilityZone := rawConfig.GetAttr(names.AttrAvailabilityZone)
	if !rawPrimaryAvailabilityZone.IsKnown() {
		return false
	}
	previousPrimaryAvailabilityZone := oldResourceDataString(d, names.AttrAvailabilityZone)
	primaryAvailabilityZone := previousPrimaryAvailabilityZone
	if !rawPrimaryAvailabilityZone.IsNull() {
		primaryAvailabilityZone = rawPrimaryAvailabilityZone.AsString()
	}

	standbyAttribute := multiAvailabilityZoneStandbyAvailabilityZone
	standbyUsesID := strings.HasSuffix(k, multiAvailabilityZoneStandbyAvailabilityZoneID)
	if standbyUsesID {
		standbyAttribute = multiAvailabilityZoneStandbyAvailabilityZoneID
	}
	prefix := strings.TrimSuffix(k, standbyAttribute)
	oldConfiguration := map[string]any{
		multiAvailabilityZoneActiveAvailabilityZone:    oldResourceDataString(d, prefix+multiAvailabilityZoneActiveAvailabilityZone),
		multiAvailabilityZoneActiveAvailabilityZoneID:  oldResourceDataString(d, prefix+multiAvailabilityZoneActiveAvailabilityZoneID),
		multiAvailabilityZoneStandbyAvailabilityZone:   oldResourceDataString(d, prefix+multiAvailabilityZoneStandbyAvailabilityZone),
		multiAvailabilityZoneStandbyAvailabilityZoneID: oldResourceDataString(d, prefix+multiAvailabilityZoneStandbyAvailabilityZoneID),
	}

	return multiAvailabilityZoneStandbyRoleSwapEquivalent(oldConfiguration, primaryAvailabilityZone, previousPrimaryAvailabilityZone, standbyUsesID, new)
}

func multiAvailabilityZoneStandbyRoleSwapEquivalent(currentConfiguration map[string]any, primaryAvailabilityZone, previousPrimaryAvailabilityZone string, standbyUsesID bool, desiredStandbyAvailabilityZone string) bool {
	activeAvailabilityZone, _ := currentConfiguration[multiAvailabilityZoneActiveAvailabilityZone].(string)
	standbyAvailabilityZone, _ := currentConfiguration[multiAvailabilityZoneStandbyAvailabilityZone].(string)
	if primaryAvailabilityZone == "" || activeAvailabilityZone == "" || primaryAvailabilityZone == activeAvailabilityZone {
		return false
	}
	if primaryAvailabilityZone != standbyAvailabilityZone && primaryAvailabilityZone != previousPrimaryAvailabilityZone {
		return false
	}

	activeAttribute := multiAvailabilityZoneActiveAvailabilityZone
	if standbyUsesID {
		activeAttribute = multiAvailabilityZoneActiveAvailabilityZoneID
	}

	return currentConfiguration[activeAttribute] == desiredStandbyAvailabilityZone
}

func validateEBSVolumeMultiAvailabilityZoneTopology(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
	rawConfig := diff.GetRawConfig()
	if !rawConfig.IsKnown() || rawConfig.IsNull() {
		return nil
	}
	oldConfiguration, _ := diff.GetChange(multiAvailabilityZoneConfiguration)
	tfList, _ := oldConfiguration.([]any)

	plannedConfiguration, err := plannedMultiAvailabilityZoneConfiguration(rawConfig.GetAttr(multiAvailabilityZoneConfiguration), tfList)
	if err != nil {
		return err
	}

	return validateMultiAvailabilityZoneTopology(rawConfig.GetAttr(names.AttrAvailabilityZone), plannedConfiguration, tfList, availabilityZoneIDLookup(ctx, diff, meta))
}

func validateMultiAvailabilityZoneTopology(primaryAvailabilityZone, configuration cty.Value, oldConfiguration []any, availabilityZoneID func(string) (string, error)) error {
	if !primaryAvailabilityZone.IsKnown() || primaryAvailabilityZone.IsNull() {
		return nil
	}

	standbySelector := configuredMultiAvailabilityZoneStandbySelector(configuration)
	standbyValue := configuredMultiAvailabilityZoneStandbyValue(configuration, standbySelector)
	if standbyValue == "" {
		return nil
	}

	primary := primaryAvailabilityZone.AsString()
	if standbySelector == multiAvailabilityZoneStandbyAvailabilityZone {
		if standbyValue == primary {
			return fmt.Errorf("%q must differ from %q", standbySelector, names.AttrAvailabilityZone)
		}
		return nil
	}

	if len(oldConfiguration) > 0 && oldConfiguration[0] != nil {
		tfMap := oldConfiguration[0].(map[string]any)
		if (tfMap[multiAvailabilityZoneActiveAvailabilityZone] == primary && tfMap[multiAvailabilityZoneActiveAvailabilityZoneID] == standbyValue) ||
			(tfMap[multiAvailabilityZoneStandbyAvailabilityZone] == primary && tfMap[multiAvailabilityZoneStandbyAvailabilityZoneID] == standbyValue) {
			return fmt.Errorf("%q must differ from %q", standbySelector, names.AttrAvailabilityZone)
		}
	}

	if availabilityZoneID != nil {
		primaryID, err := availabilityZoneID(primary)
		if err != nil {
			return err
		}
		if standbyValue == primaryID {
			return fmt.Errorf("%q must differ from %q", standbySelector, names.AttrAvailabilityZone)
		}
	}

	return nil
}

func availabilityZoneIDLookup(ctx context.Context, diff *schema.ResourceDiff, meta any) func(string) (string, error) {
	if diff.Id() != "" || meta == nil {
		return nil
	}

	// Terraform plans replacements again without prior state.
	var id string
	return func(name string) (string, error) {
		if id == "" {
			conn := meta.(*conns.AWSClient).EC2Client(ctx)
			zone, err := findAvailabilityZone(ctx, conn, &ec2.DescribeAvailabilityZonesInput{ZoneNames: []string{name}})
			if err != nil {
				return "", fmt.Errorf("reading Availability Zone (%s): %w", name, err)
			}
			id = aws.ToString(zone.ZoneId)
		}
		return id, nil
	}
}

func oldResourceDataString(d *schema.ResourceData, key string) string {
	old, _ := d.GetChange(key)
	value, _ := old.(string)
	return value
}
