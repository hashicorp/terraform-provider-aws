// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package networkfirewall

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkfirewall"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkfirewall/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKDataSource("aws_networkfirewall_firewall", name="Firewall")
// @Tags
func dataSourceFirewall() *schema.Resource {
	return &schema.Resource{
		ReadWithoutTimeout: dataSourceFirewallResourceRead,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"availability_zone_change_protection": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				"availability_zone_mapping": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"availability_zone_id": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				names.AttrARN: {
					Type:         schema.TypeString,
					Optional:     true,
					Computed:     true,
					ValidateFunc: verify.ValidARN,
					AtLeastOneOf: []string{names.AttrARN, names.AttrName},
				},
				"delete_protection": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				names.AttrDescription: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"enabled_analysis_types": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				names.AttrEncryptionConfiguration: {
					Type:     schema.TypeSet,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrKeyID: {
								Type:     schema.TypeString,
								Computed: true,
							},
							names.AttrType: {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"firewall_policy_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"firewall_policy_change_protection": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				"firewall_status": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"capacity_usage_summary": {
								Type:     schema.TypeSet,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"cidrs": {
											Type:     schema.TypeSet,
											Computed: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													"available_cidr_count": {
														Type:     schema.TypeInt,
														Computed: true,
													},
													"ip_set_references": {
														Type:     schema.TypeSet,
														Computed: true,
														Elem: &schema.Resource{
															Schema: map[string]*schema.Schema{
																"resolved_cidr_count": {
																	Type:     schema.TypeInt,
																	Computed: true,
																},
															},
														},
													},
													"utilized_cidr_count": {
														Type:     schema.TypeInt,
														Computed: true,
													},
												},
											},
										},
									},
								},
							},
							"configuration_sync_state_summary": {
								Type:     schema.TypeString,
								Computed: true,
							},
							names.AttrStatus: {
								Type:     schema.TypeString,
								Computed: true,
							},
							"sync_states": {
								Type:     schema.TypeSet,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"attachment": {
											Type:     schema.TypeList,
											Computed: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													names.AttrDNSName: {
														Type:     schema.TypeString,
														Computed: true,
													},
													"endpoint_id": {
														Type:     schema.TypeString,
														Computed: true,
													},
													names.AttrStatus: {
														Type:     schema.TypeString,
														Computed: true,
													},
													names.AttrStatusMessage: {
														Type:     schema.TypeString,
														Computed: true,
													},
													names.AttrSubnetID: {
														Type:     schema.TypeString,
														Computed: true,
													},
												},
											},
										},
										names.AttrAvailabilityZone: {
											Type:     schema.TypeString,
											Computed: true,
										},
										"nat_gateway_attachment": {
											Type:     schema.TypeList,
											Computed: true,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													"nat_gateway_id": {
														Type:     schema.TypeString,
														Computed: true,
													},
													names.AttrStatus: {
														Type:     schema.TypeString,
														Computed: true,
													},
													names.AttrStatusMessage: {
														Type:     schema.TypeString,
														Computed: true,
													},
												},
											},
										},
									},
								},
							},
							"transit_gateway_attachment_sync_states": {
								Type:     schema.TypeList,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"attachment_id": {
											Type:     schema.TypeString,
											Computed: true,
										},
										names.AttrStatusMessage: {
											Type:     schema.TypeString,
											Computed: true,
										},
										"transit_gateway_attachment_status": {
											Type:     schema.TypeString,
											Computed: true,
										},
									},
								},
							},
						},
					},
				},
				"firewall_type": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.FirewallType](),
				},
				"igw_firewall_configuration": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"enforcement_mode": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				names.AttrName: {
					Type:         schema.TypeString,
					Optional:     true,
					Computed:     true,
					AtLeastOneOf: []string{names.AttrARN, names.AttrName},
					ValidateFunc: lazyvalidation.StringMatch(`^[0-9A-Za-z-]{1,128}$`, "Must have 1-128 valid characters: a-z, A-Z, 0-9 and -(hyphen)"),
				},
				"nat_gateway_create_mapping": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"allocation_ids": {
								Type:     schema.TypeList,
								Computed: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							"private_ips": {
								Type:     schema.TypeList,
								Computed: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							names.AttrSubnetID: {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"proxy_settings": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrCertificateARN: {
								Type:     schema.TypeString,
								Computed: true,
							},
							names.AttrDomainName: {
								Type:     schema.TypeString,
								Computed: true,
							},
							"listener_property": {
								Type:     schema.TypeSet,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrPort: {
											Type:     schema.TypeInt,
											Computed: true,
										},
										names.AttrType: {
											Type:     schema.TypeString,
											Computed: true,
										},
									},
								},
							},
						},
					},
				},
				"subnet_change_protection": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				"subnet_mapping": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrSubnetID: {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				names.AttrTags: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				names.AttrTransitGatewayID: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"transit_gateway_owner_account_id": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"transparent_filtering_nat_scope": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"update_token": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrVPCID: {
					Type:     schema.TypeString,
					Computed: true,
				},
			}
		},
	}
}

func dataSourceFirewallResourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).NetworkFirewallClient(ctx)

	var input networkfirewall.DescribeFirewallInput
	if v, ok := d.GetOk(names.AttrARN); ok {
		input.FirewallArn = aws.String(v.(string))
	}
	if v, ok := d.GetOk(names.AttrName); ok {
		input.FirewallName = aws.String(v.(string))
	}
	// Without a type, a lookup by name only finds standard firewalls.
	if v, ok := d.GetOk("firewall_type"); ok {
		input.FirewallType = awstypes.FirewallType(v.(string))
	}

	output, err := findFirewall(ctx, conn, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading NetworkFirewall Firewall: %s", err)
	}

	firewall := output.Firewall
	d.SetId(aws.ToString(firewall.FirewallArn))
	d.Set(names.AttrARN, firewall.FirewallArn)
	d.Set("availability_zone_change_protection", firewall.AvailabilityZoneChangeProtection)
	d.Set("availability_zone_mapping", flattenDataSourceAvailabilityZoneMapping(firewall.AvailabilityZoneMappings))
	d.Set("delete_protection", firewall.DeleteProtection)
	d.Set(names.AttrDescription, firewall.Description)
	d.Set("enabled_analysis_types", firewall.EnabledAnalysisTypes)
	if err := d.Set(names.AttrEncryptionConfiguration, flattenDataSourceEncryptionConfiguration(firewall.EncryptionConfiguration)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting encryption_configuration: %s", err)
	}
	d.Set("firewall_policy_arn", firewall.FirewallPolicyArn)
	d.Set("firewall_policy_change_protection", firewall.FirewallPolicyChangeProtection)
	if err := d.Set("firewall_status", flattenDataSourceFirewallStatus(output.FirewallStatus)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting firewall_status: %s", err)
	}
	// The service returns igw_firewall_configuration only for internet gateway firewalls.
	if firewall.IgwFirewallConfiguration != nil {
		d.Set("firewall_type", awstypes.FirewallTypeIgwFirewall)
	} else {
		d.Set("firewall_type", awstypes.FirewallTypeFirewall)
	}
	if err := d.Set("igw_firewall_configuration", flattenDataSourceIgwFirewallConfiguration(firewall.IgwFirewallConfiguration)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting igw_firewall_configuration: %s", err)
	}
	d.Set(names.AttrName, firewall.FirewallName)
	natGatewayCreateMappings, err := findNATGatewayCreateMappings(ctx, meta.(*conns.AWSClient).EC2Client(ctx), output.FirewallStatus)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading NetworkFirewall Firewall (%s) NAT gateways: %s", d.Id(), err)
	}
	if err := d.Set("nat_gateway_create_mapping", flattenNatGatewayCreateMappings(orderNATGatewayCreateMappings(natGatewayCreateMappings, nil))); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting nat_gateway_create_mapping: %s", err)
	}
	if err := d.Set("proxy_settings", flattenProxySettings(firewall.ProxySettings)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting proxy_settings: %s", err)
	}
	d.Set("subnet_change_protection", firewall.SubnetChangeProtection)
	if err := d.Set("subnet_mapping", flattenDataSourceSubnetMappings(firewall.SubnetMappings)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting subnet_mappings: %s", err)
	}
	d.Set(names.AttrTransitGatewayID, firewall.TransitGatewayId)
	d.Set("transit_gateway_owner_account_id", firewall.TransitGatewayOwnerAccountId)
	d.Set("transparent_filtering_nat_scope", firewall.TransparentFilteringNatScope)
	d.Set("update_token", output.UpdateToken)
	d.Set(names.AttrVPCID, firewall.VpcId)

	setTagsOut(ctx, firewall.Tags)

	return diags
}

func flattenDataSourceIgwFirewallConfiguration(apiObject *awstypes.IgwFirewallConfiguration) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"enforcement_mode": apiObject.EnforcementMode,
	}

	return []any{tfMap}
}

func flattenDataSourceFirewallStatus(apiObject *awstypes.FirewallStatus) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"configuration_sync_state_summary": apiObject.ConfigurationSyncStateSummary,
		names.AttrStatus:                   apiObject.Status,
	}

	if apiObject.CapacityUsageSummary != nil {
		tfMap["capacity_usage_summary"] = flattenDataSourceCapacityUsageSummary(apiObject.CapacityUsageSummary)
	}
	if apiObject.SyncStates != nil {
		tfMap["sync_states"] = flattenDataSourceSyncStates(apiObject.SyncStates)
	}
	if apiObject.TransitGatewayAttachmentSyncState != nil {
		tfMap["transit_gateway_attachment_sync_states"] = flattenDataSourceTransitGatewayAttachmentSyncState(apiObject.TransitGatewayAttachmentSyncState)
	}

	return []any{tfMap}
}

func flattenDataSourceCapacityUsageSummary(apiObject *awstypes.CapacityUsageSummary) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"cidrs": flattenDataSourceCIDRSummary(apiObject.CIDRs),
	}

	return []any{tfMap}
}

func flattenDataSourceCIDRSummary(apiObject *awstypes.CIDRSummary) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"available_cidr_count": aws.ToInt32(apiObject.AvailableCIDRCount),
		"ip_set_references":    flattenDataSourceIPSetReferences(apiObject.IPSetReferences),
		"utilized_cidr_count":  aws.ToInt32(apiObject.UtilizedCIDRCount),
	}

	return []any{tfMap}
}

func flattenDataSourceIPSetReferences(apiObject map[string]awstypes.IPSetMetadata) []any {
	if apiObject == nil {
		return nil
	}

	tfList := make([]any, 0, len(apiObject))

	for _, v := range apiObject {
		tfList = append(tfList, map[string]any{
			"resolved_cidr_count": aws.ToInt32(v.ResolvedCIDRCount),
		})
	}

	return tfList
}

func flattenDataSourceSyncStates(apiObject map[string]awstypes.SyncState) []any {
	if apiObject == nil {
		return nil
	}

	tfList := make([]any, 0, len(apiObject))

	for k, v := range apiObject {
		tfMap := map[string]any{
			"attachment":               flattenDataSourceAttachment(v.Attachment),
			names.AttrAvailabilityZone: k,
			"nat_gateway_attachment":   flattenDataSourceNATGatewayAttachments(v.NatGatewayAttachments),
		}

		tfList = append(tfList, tfMap)
	}

	return tfList
}

func flattenDataSourceAttachment(apiObject *awstypes.Attachment) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		names.AttrDNSName:       aws.ToString(apiObject.DnsName),
		"endpoint_id":           aws.ToString(apiObject.EndpointId),
		names.AttrStatus:        apiObject.Status,
		names.AttrStatusMessage: aws.ToString(apiObject.StatusMessage),
		names.AttrSubnetID:      aws.ToString(apiObject.SubnetId),
	}

	return []any{tfMap}
}

func flattenDataSourceNATGatewayAttachments(apiObjects []awstypes.NatGatewayAttachment) []any {
	tfList := make([]any, 0, len(apiObjects))

	for _, apiObject := range apiObjects {
		tfMap := map[string]any{
			"nat_gateway_id":        aws.ToString(apiObject.NatGatewayId),
			names.AttrStatus:        apiObject.Status,
			names.AttrStatusMessage: aws.ToString(apiObject.StatusMessage),
		}

		tfList = append(tfList, tfMap)
	}

	return tfList
}

func flattenDataSourceSubnetMappings(apiObjects []awstypes.SubnetMapping) []any {
	tfList := make([]any, 0, len(apiObjects))

	for _, s := range apiObjects {
		tfMap := map[string]any{
			names.AttrSubnetID: aws.ToString(s.SubnetId),
		}

		tfList = append(tfList, tfMap)
	}

	return tfList
}

func flattenDataSourceEncryptionConfiguration(apiObject *awstypes.EncryptionConfiguration) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		names.AttrKeyID: aws.ToString(apiObject.KeyId),
		names.AttrType:  apiObject.Type,
	}

	return []any{tfMap}
}

func flattenDataSourceTransitGatewayAttachmentSyncState(apiObject *awstypes.TransitGatewayAttachmentSyncState) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"attachment_id":                     aws.ToString(apiObject.AttachmentId),
		names.AttrStatusMessage:             aws.ToString(apiObject.StatusMessage),
		"transit_gateway_attachment_status": apiObject.TransitGatewayAttachmentStatus,
	}

	return []any{tfMap}
}

func flattenDataSourceAvailabilityZoneMapping(apiObjects []awstypes.AvailabilityZoneMapping) []any {
	tfList := make([]any, 0, len(apiObjects))

	for _, apiObject := range apiObjects {
		tfMap := map[string]any{
			"availability_zone_id": aws.ToString(apiObject.AvailabilityZone),
		}

		tfList = append(tfList, tfMap)
	}

	return tfList
}
