// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package ec2

import (
	"context"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	awspolicy "github.com/hashicorp/awspolicyequivalence"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	// Maximum amount of time to wait for VPC Endpoint creation.
	vpcEndpointCreationTimeout = 10 * time.Minute

	privateDNSSpecifiedDomainsAll = "*"
)

// @SDKResource("aws_vpc_endpoint", name="VPC Endpoint")
// @Tags(identifierAttribute="id")
// @Testing(tagsTest=false)
// @IdentityAttribute("id")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/ec2/types;types.VpcEndpoint")
// @Testing(preIdentityVersion="v6.12.0")
func resourceVPCEndpoint() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVPCEndpointCreate,
		ReadWithoutTimeout:   resourceVPCEndpointRead,
		UpdateWithoutTimeout: resourceVPCEndpointUpdate,
		DeleteWithoutTimeout: resourceVPCEndpointDelete,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"auto_accept": {
					Type:     schema.TypeBool,
					Optional: true,
				},
				"cidr_blocks": {
					Type:     schema.TypeList,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				"dns_entry": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrDNSName: {
								Type:     schema.TypeString,
								Computed: true,
							},
							names.AttrHostedZoneID: {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"dns_options": {
					Type:             schema.TypeList,
					Optional:         true,
					Computed:         true,
					DiffSuppressFunc: verify.SuppressMissingOptionalConfigurationBlock,
					MaxItems:         1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"dns_record_ip_type": {
								Type:             schema.TypeString,
								Optional:         true,
								Computed:         true,
								ValidateDiagFunc: enum.Validate[awstypes.DnsRecordIpType](),
							},
							"private_dns_only_for_inbound_resolver_endpoint": {
								Type:     schema.TypeBool,
								Optional: true,
							},
							"private_dns_preference": {
								Type:         schema.TypeString,
								Optional:     true,
								Computed:     true,
								ValidateFunc: validation.StringInSlice([]string{"ALL_DOMAINS", "VERIFIED_DOMAINS_ONLY", "VERIFIED_DOMAINS_AND_SPECIFIED_DOMAINS", "SPECIFIED_DOMAINS_ONLY"}, false),
							},
							"private_dns_specified_domains": {
								Type:     schema.TypeSet,
								Optional: true,
								Computed: true,
								MinItems: 1,
								MaxItems: 10,
								Elem: &schema.Schema{
									Type: schema.TypeString,
								},
							},
						},
					},
				},
				names.AttrIPAddressType: {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					DiffSuppressFunc: sdkv2.SuppressEquivalentStringCaseInsensitive,
					ValidateDiagFunc: enum.Validate[awstypes.IpAddressType](),
				},
				"network_interface_ids": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				names.AttrOwnerID: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrPolicy: sdkv2.IAMPolicyDocumentSchemaOptionalComputed(),
				"prefix_list_id": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"private_dns_enabled": {
					Type:     schema.TypeBool,
					Optional: true,
					Computed: true,
				},
				"requester_managed": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				"resource_configuration_arn": {
					Type:          schema.TypeString,
					Optional:      true,
					ForceNew:      true,
					ConflictsWith: []string{names.AttrServiceName, "service_network_arn"},
					ValidateFunc:  verify.ValidARN,
				},
				"route_table_ids": {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				names.AttrSecurityGroupIDs: {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				names.AttrServiceName: {
					Type:          schema.TypeString,
					Optional:      true,
					ForceNew:      true,
					ConflictsWith: []string{"resource_configuration_arn", "service_network_arn"},
				},
				"service_network_arn": {
					Type:          schema.TypeString,
					Optional:      true,
					ForceNew:      true,
					ConflictsWith: []string{names.AttrServiceName, "resource_configuration_arn"},
					ValidateFunc:  verify.ValidARN,
				},
				"service_region": {
					Type:     schema.TypeString,
					Optional: true,
					Computed: true,
					ForceNew: true,
				},
				names.AttrState: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"subnet_configuration": {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"ipv4": {
								Type:     schema.TypeString,
								Optional: true,
							},
							"ipv6": {
								Type:     schema.TypeString,
								Optional: true,
							},
							// subnet_id in subnet_configuration must have a corresponding subnet in subnet_ids attribute
							names.AttrSubnetID: {
								Type:     schema.TypeString,
								Optional: true,
							},
						},
					},
				},
				names.AttrSubnetIDs: {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"vpc_endpoint_type": {
					Type:             schema.TypeString,
					Optional:         true,
					ForceNew:         true,
					Default:          awstypes.VpcEndpointTypeGateway,
					ValidateDiagFunc: enum.Validate[awstypes.VpcEndpointType](),
				},
				names.AttrVPCID: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
			}
		},

		CustomizeDiff: customdiff.All(
			func(ctx context.Context, diff *schema.ResourceDiff, meta any) error {
				if diff.Id() == "" {
					return nil
				}

				// Interface, Resource and ServiceNetwork endpoints apply private DNS changes in place.
				switch awstypes.VpcEndpointType(diff.Get("vpc_endpoint_type").(string)) {
				case awstypes.VpcEndpointTypeInterface:
					return nil
				case awstypes.VpcEndpointTypeResource, awstypes.VpcEndpointTypeServiceNetwork:
					return customizeDiffPrivateDNSSpecifiedDomains(diff)
				}

				if diff.HasChange("private_dns_enabled") {
					if err := diff.ForceNew("private_dns_enabled"); err != nil {
						return err
					}
				}

				return nil
			},
			customdiff.ComputedIf("network_interface_ids", func(_ context.Context, diff *schema.ResourceDiff, meta any) bool {
				return diff.HasChange("subnet_configuration") || diff.HasChange(names.AttrSubnetIDs)
			}),
		),

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(vpcEndpointCreationTimeout),
			Update: schema.DefaultTimeout(10 * time.Minute),
			Delete: schema.DefaultTimeout(10 * time.Minute),
		},
	}
}

func resourceVPCEndpointCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)
	partition := meta.(*conns.AWSClient).Partition(ctx)

	serviceName := d.Get(names.AttrServiceName).(string)
	input := &ec2.CreateVpcEndpointInput{
		ClientToken:       aws.String(create.UniqueId(ctx)),
		PrivateDnsEnabled: aws.Bool(d.Get("private_dns_enabled").(bool)),
		TagSpecifications: getTagSpecificationsIn(ctx, awstypes.ResourceTypeVpcEndpoint),
		VpcEndpointType:   awstypes.VpcEndpointType(d.Get("vpc_endpoint_type").(string)),
		VpcId:             aws.String(d.Get(names.AttrVPCID).(string)),
	}

	if v, ok := d.GetOk("dns_options"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		// PrivateDnsOnlyForInboundResolverEndpoint is only supported for services
		// that support both gateway and interface endpoints, i.e. S3.
		if isAmazonS3VPCEndpoint(serviceName) && d.Get("vpc_endpoint_type").(string) == string(awstypes.VpcEndpointTypeInterface) {
			input.DnsOptions = expandDNSOptionsSpecificationWithPrivateDNSOnly(v.([]any)[0].(map[string]any))
		} else {
			input.DnsOptions = expandDNSOptionsSpecification(v.([]any)[0].(map[string]any))
		}
	}

	if v, ok := d.GetOk(names.AttrIPAddressType); ok {
		input.IpAddressType = awstypes.IpAddressType(v.(string))
	}

	if v, ok := d.GetOk(names.AttrPolicy); ok {
		policy, err := structure.NormalizeJsonString(v)

		if err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}

		input.PolicyDocument = aws.String(policy)
	}

	if v, ok := d.GetOk("resource_configuration_arn"); ok {
		input.ResourceConfigurationArn = aws.String(v.(string))
	}

	if v, ok := d.GetOk("route_table_ids"); ok && v.(*schema.Set).Len() > 0 {
		input.RouteTableIds = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	if v, ok := d.GetOk(names.AttrSecurityGroupIDs); ok && v.(*schema.Set).Len() > 0 {
		input.SecurityGroupIds = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	if v, ok := d.GetOk(names.AttrServiceName); ok {
		input.ServiceName = aws.String(v.(string))
	}

	if v, ok := d.GetOk("service_network_arn"); ok {
		input.ServiceNetworkArn = aws.String(v.(string))
	}

	if v, ok := d.GetOk("subnet_configuration"); ok && v.(*schema.Set).Len() > 0 {
		input.SubnetConfigurations = expandSubnetConfigurations(v.(*schema.Set).List())
	}

	if v, ok := d.GetOk(names.AttrSubnetIDs); ok && v.(*schema.Set).Len() > 0 {
		input.SubnetIds = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	if v, ok := d.GetOk("service_region"); ok {
		input.ServiceRegion = aws.String(v.(string))
	}

	output, err := conn.CreateVpcEndpoint(ctx, input)

	// Some partitions (e.g. ISO) may not support tag-on-create.
	if input.TagSpecifications != nil && errs.IsUnsupportedOperationInPartitionError(partition, err) {
		input.TagSpecifications = nil
		output, err = conn.CreateVpcEndpoint(ctx, input)
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating EC2 VPC Endpoint (%s): %s", serviceName, err)
	}

	vpce := output.VpcEndpoint
	d.SetId(aws.ToString(vpce.VpcEndpointId))

	if d.Get("auto_accept").(bool) && strings.EqualFold(string(vpce.State), vpcEndpointStatePendingAcceptance) {
		if err := vpcEndpointAccept(ctx, conn, d.Id(), aws.ToString(vpce.ServiceName), d.Timeout(schema.TimeoutCreate)); err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}
	}

	if _, err := waitVPCEndpointAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutCreate)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for EC2 VPC Endpoint (%s) create: %s", serviceName, err)
	}

	// For partitions not supporting tag-on-create, attempt tag after create.
	if tags := getTagsIn(ctx); input.TagSpecifications == nil && len(tags) > 0 {
		err := createTags(ctx, conn, d.Id(), tags)

		// If default tags only, continue. Otherwise, error.
		if v, ok := d.GetOk(names.AttrTags); (!ok || len(v.(map[string]any)) == 0) && errs.IsUnsupportedOperationInPartitionError(partition, err) {
			return append(diags, resourceVPCEndpointRead(ctx, d, meta)...)
		}

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "setting EC2 VPC Endpoint (%s) tags: %s", serviceName, err)
		}
	}

	return append(diags, resourceVPCEndpointRead(ctx, d, meta)...)
}

func resourceVPCEndpointRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	awsClient := meta.(*conns.AWSClient)
	conn := awsClient.EC2Client(ctx)

	vpce, err := findVPCEndpointByID(ctx, conn, d.Id())
	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] VPC Endpoint (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading VPC Endpoint (%s): %s", d.Id(), err)
	}

	if err := resourceVPCEndpointFlatten(ctx, awsClient, vpce, d); err != nil {
		return sdkdiag.AppendErrorf(diags, "flattening VPC Endpoint (%s): %s", d.Id(), err)
	}

	setTagsOut(ctx, vpce.Tags)

	return diags
}

func resourceVPCEndpointUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	if d.HasChange("auto_accept") && d.Get("auto_accept").(bool) && strings.EqualFold(d.Get(names.AttrState).(string), vpcEndpointStatePendingAcceptance) {
		if err := vpcEndpointAccept(ctx, conn, d.Id(), d.Get(names.AttrServiceName).(string), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}
	}

	if d.HasChanges("dns_options", names.AttrIPAddressType, names.AttrPolicy, "private_dns_enabled", names.AttrSecurityGroupIDs, "route_table_ids", "subnet_configuration", names.AttrSubnetIDs) {
		input := &ec2.ModifyVpcEndpointInput{
			VpcEndpointId: aws.String(d.Id()),
		}

		if d.HasChange("dns_options") {
			if v, ok := d.GetOk("dns_options"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
				tfMap := v.([]any)[0].(map[string]any)
				// PrivateDnsOnlyForInboundResolverEndpoint is only supported for services
				// that support both gateway and interface endpoints, i.e. S3.
				if isAmazonS3VPCEndpoint(d.Get(names.AttrServiceName).(string)) && d.Get("vpc_endpoint_type").(string) == string(awstypes.VpcEndpointTypeInterface) {
					input.DnsOptions = expandDNSOptionsSpecificationWithPrivateDNSOnly(tfMap)
				} else {
					input.DnsOptions = expandDNSOptionsSpecificationForUpdate(tfMap, d.Get("private_dns_enabled").(bool))
				}
			}
		}

		if d.HasChange(names.AttrIPAddressType) {
			input.IpAddressType = awstypes.IpAddressType(d.Get(names.AttrIPAddressType).(string))
		}

		privateDNSEnabled := d.Get("private_dns_enabled").(bool)
		if d.HasChange("private_dns_enabled") {
			input.PrivateDnsEnabled = aws.Bool(privateDNSEnabled)

			// when private_dns_enabled is set to true, always set dns_options
			if privateDNSEnabled {
				if v, ok := d.GetOk("dns_options"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
					tfMap := v.([]any)[0].(map[string]any)
					// PrivateDnsOnlyForInboundResolverEndpoint is only supported for services
					// that support both gateway and interface endpoints, i.e. S3.
					if isAmazonS3VPCEndpoint(d.Get(names.AttrServiceName).(string)) && d.Get("vpc_endpoint_type").(string) == string(awstypes.VpcEndpointTypeInterface) {
						input.DnsOptions = expandDNSOptionsSpecificationWithPrivateDNSOnly(tfMap)
					} else {
						input.DnsOptions = expandDNSOptionsSpecificationForUpdate(tfMap, privateDNSEnabled)
					}
				}
			}
		}

		input.AddRouteTableIds, input.RemoveRouteTableIds = flattenAddAndRemoveStringValueLists(d, "route_table_ids")
		input.AddSecurityGroupIds, input.RemoveSecurityGroupIds = flattenAddAndRemoveStringValueLists(d, names.AttrSecurityGroupIDs)
		input.AddSubnetIds, input.RemoveSubnetIds = flattenAddAndRemoveStringValueLists(d, names.AttrSubnetIDs)

		if d.HasChange(names.AttrPolicy) {
			o, n := d.GetChange(names.AttrPolicy)

			if equivalent, err := awspolicy.PoliciesAreEquivalent(o.(string), n.(string)); err != nil || !equivalent {
				policy, err := structure.NormalizeJsonString(d.Get(names.AttrPolicy))

				if err != nil {
					return sdkdiag.AppendFromErr(diags, err)
				}

				if policy == "" {
					input.ResetPolicy = aws.Bool(true)
				} else {
					input.PolicyDocument = aws.String(policy)
				}
			}
		}

		if d.HasChange("subnet_configuration") {
			if v, ok := d.GetOk("subnet_configuration"); ok && v.(*schema.Set).Len() > 0 {
				input.SubnetConfigurations = expandSubnetConfigurations(v.(*schema.Set).List())
			}
		}

		_, err := conn.ModifyVpcEndpoint(ctx, input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating EC2 VPC Endpoint (%s): %s", d.Id(), err)
		}

		if _, err := waitVPCEndpointAvailable(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for EC2 VPC Endpoint (%s) update: %s", d.Id(), err)
		}
	}

	return append(diags, resourceVPCEndpointRead(ctx, d, meta)...)
}

func resourceVPCEndpointDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	log.Printf("[DEBUG] Deleting EC2 VPC Endpoint: %s", d.Id())
	input := ec2.DeleteVpcEndpointsInput{
		VpcEndpointIds: []string{d.Id()},
	}
	output, err := conn.DeleteVpcEndpoints(ctx, &input)

	if err == nil && output != nil {
		err = unsuccessfulItemsError(output.Unsuccessful)
	}

	if tfawserr.ErrCodeEquals(err, errCodeInvalidVPCEndpointNotFound) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting EC2 VPC Endpoint (%s): %s", d.Id(), err)
	}

	if err = waitVPCEndpointDeleted(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for EC2 VPC Endpoint (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func vpcEndpointAccept(ctx context.Context, conn *ec2.Client, vpceID, serviceName string, timeout time.Duration) error {
	serviceConfiguration, err := findVPCEndpointServiceConfigurationByServiceName(ctx, conn, serviceName)

	if err != nil {
		return fmt.Errorf("reading EC2 VPC Endpoint Service Configuration (%s): %w", serviceName, err)
	}

	input := &ec2.AcceptVpcEndpointConnectionsInput{
		ServiceId:      serviceConfiguration.ServiceId,
		VpcEndpointIds: []string{vpceID},
	}

	_, err = conn.AcceptVpcEndpointConnections(ctx, input)

	if err != nil {
		return fmt.Errorf("accepting EC2 VPC Endpoint (%s) connection: %w", vpceID, err)
	}

	if _, err = waitVPCEndpointAccepted(ctx, conn, vpceID, timeout); err != nil {
		return fmt.Errorf("waiting for EC2 VPC Endpoint (%s) acceptance: %w", vpceID, err)
	}

	return nil
}

type subnetConfiguration struct {
	ipv4     *string
	ipv6     *string
	subnetID *string
}

func findSubnetConfigurationsByNetworkInterfaceIDs(ctx context.Context, conn *ec2.Client, networkInterfaceIDs []string) ([]subnetConfiguration, error) {
	var output []subnetConfiguration

	for _, v := range networkInterfaceIDs {
		networkInterface, err := findNetworkInterfaceByID(ctx, conn, v)

		if err != nil {
			return nil, err
		}

		output = append(output, subnetConfiguration{
			ipv4:     networkInterface.PrivateIpAddress,
			ipv6:     networkInterface.Ipv6Address,
			subnetID: networkInterface.SubnetId,
		})
	}

	return output, nil
}

func isAmazonS3VPCEndpoint(serviceName string) bool {
	// In FIPS mode the Service Name for the S3 service is s3-fips, so both s3 and s3-fips need to be handled here
	ok, _ := regexp.MatchString(`^com\.amazonaws\.`+inttypes.CanonicalRegionPatternNoAnchors+`\.s3(?:-fips)?$`, serviceName)
	return ok
}

func expandDNSOptionsSpecification(tfMap map[string]any) *awstypes.DnsOptionsSpecification {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.DnsOptionsSpecification{}

	if v, ok := tfMap["dns_record_ip_type"].(string); ok && v != "" {
		apiObject.DnsRecordIpType = awstypes.DnsRecordIpType(v)
	}

	if v, ok := tfMap["private_dns_preference"].(string); ok && v != "" {
		apiObject.PrivateDnsPreference = aws.String(v)
	}

	if v, ok := tfMap["private_dns_specified_domains"].(*schema.Set); ok {
		apiObject.PrivateDnsSpecifiedDomains = flex.ExpandStringValueSet(v)
	}

	return apiObject
}

// customizeDiffPrivateDNSSpecifiedDomains plans the private DNS specified domains that the API reports
// after an in-place private DNS change when they are not configured. The attribute is an Optional and
// Computed set, so the plan would otherwise keep the previous domains, and SDKv2 keeps a known planned
// set in state after apply instead of the value read back from the API.
func customizeDiffPrivateDNSSpecifiedDomains(diff *schema.ResourceDiff) error {
	if !diff.HasChanges("private_dns_enabled", "dns_options.0.private_dns_preference") {
		return nil
	}

	if v := diff.GetRawConfig().GetAttr("dns_options"); v.IsKnown() && !v.IsNull() && v.LengthInt() > 0 {
		if v := v.Index(cty.NumberIntVal(0)).GetAttr("private_dns_specified_domains"); !v.IsNull() {
			return nil
		}
	}

	tfList, ok := diff.Get("dns_options").([]any)
	if !ok || len(tfList) == 0 || tfList[0] == nil {
		return nil
	}
	tfMap := tfList[0].(map[string]any)

	domains := []any{}
	if diff.Get("private_dns_enabled").(bool) {
		switch tfMap["private_dns_preference"].(string) {
		case "", "ALL_DOMAINS", "VERIFIED_DOMAINS_ONLY":
			domains = []any{privateDNSSpecifiedDomainsAll}
		default:
			return nil
		}
	}
	tfMap["private_dns_specified_domains"] = domains

	return diff.SetNew("dns_options", tfList)
}

// expandDNSOptionsSpecificationForUpdate expands DNS options for ModifyVpcEndpoint.
// private_dns_specified_domains is Optional and Computed, so after an in-place change to a
// preference that takes no domains, the planned value still holds the previous domains.
// Send them only with a preference that uses them. The API rejects a preference while private DNS is
// disabled, so send neither when it is.
func expandDNSOptionsSpecificationForUpdate(tfMap map[string]any, privateDNSEnabled bool) *awstypes.DnsOptionsSpecification {
	apiObject := expandDNSOptionsSpecification(tfMap)
	if apiObject == nil {
		return nil
	}

	if !privateDNSEnabled {
		apiObject.PrivateDnsPreference = nil
	}

	if v := aws.ToString(apiObject.PrivateDnsPreference); v != "SPECIFIED_DOMAINS_ONLY" && v != "VERIFIED_DOMAINS_AND_SPECIFIED_DOMAINS" {
		apiObject.PrivateDnsSpecifiedDomains = nil
	}

	if apiObject.DnsRecordIpType == "" && apiObject.PrivateDnsPreference == nil && apiObject.PrivateDnsSpecifiedDomains == nil {
		return nil
	}

	return apiObject
}

func expandDNSOptionsSpecificationWithPrivateDNSOnly(tfMap map[string]any) *awstypes.DnsOptionsSpecification {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.DnsOptionsSpecification{}

	if v, ok := tfMap["dns_record_ip_type"].(string); ok && v != "" {
		apiObject.DnsRecordIpType = awstypes.DnsRecordIpType(v)
	}

	if v, ok := tfMap["private_dns_only_for_inbound_resolver_endpoint"].(bool); ok {
		apiObject.PrivateDnsOnlyForInboundResolverEndpoint = aws.Bool(v)
	}

	return apiObject
}

func expandSubnetConfiguration(tfMap map[string]any) *awstypes.SubnetConfiguration {
	if tfMap == nil {
		return nil
	}

	apiObject := &awstypes.SubnetConfiguration{}

	if v, ok := tfMap["ipv4"].(string); ok && v != "" {
		apiObject.Ipv4 = aws.String(v)
	}

	if v, ok := tfMap["ipv6"].(string); ok && v != "" {
		apiObject.Ipv6 = aws.String(v)
	}

	if v, ok := tfMap[names.AttrSubnetID].(string); ok && v != "" {
		apiObject.SubnetId = aws.String(v)
	}

	return apiObject
}

func expandSubnetConfigurations(tfList []any) []awstypes.SubnetConfiguration {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []awstypes.SubnetConfiguration

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandSubnetConfiguration(tfMap)

		if apiObject == nil {
			continue
		}

		apiObjects = append(apiObjects, *apiObject)
	}

	return apiObjects
}

func flattenDNSEntry(apiObject *awstypes.DnsEntry) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.DnsName; v != nil {
		tfMap[names.AttrDNSName] = aws.ToString(v)
	}

	if v := apiObject.HostedZoneId; v != nil {
		tfMap[names.AttrHostedZoneID] = aws.ToString(v)
	}

	return tfMap
}

func flattenDNSEntries(apiObjects []awstypes.DnsEntry) []any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenDNSEntry(&apiObject))
	}

	return tfList
}

func flattenDNSOptions(apiObject *awstypes.DnsOptions) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		"dns_record_ip_type": string(apiObject.DnsRecordIpType),
	}

	if v := apiObject.PrivateDnsOnlyForInboundResolverEndpoint; v != nil {
		tfMap["private_dns_only_for_inbound_resolver_endpoint"] = aws.ToBool(v)
	}

	if v := apiObject.PrivateDnsPreference; v != nil {
		tfMap["private_dns_preference"] = aws.ToString(v)
	}

	switch aws.ToString(apiObject.PrivateDnsPreference) {
	case "ALL_DOMAINS", "VERIFIED_DOMAINS_ONLY":
		// The API reports ["*"] for these preferences after create but [] after ModifyVpcEndpoint.
		tfMap["private_dns_specified_domains"] = flex.FlattenStringValueSet([]string{privateDNSSpecifiedDomainsAll})
	default:
		if v := apiObject.PrivateDnsSpecifiedDomains; v != nil {
			tfMap["private_dns_specified_domains"] = flex.FlattenStringValueSet(v)
		}
	}

	return tfMap
}

func flattenSecurityGroupIdentifiers(apiObjects []awstypes.SecurityGroupIdentifier) []string {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []string

	for _, apiObject := range apiObjects {
		tfList = append(tfList, aws.ToString(apiObject.GroupId))
	}

	return tfList
}

func flattenAddAndRemoveStringValueLists(d *schema.ResourceData, key string) ([]string, []string) {
	if !d.HasChange(key) {
		return nil, nil
	}

	var add, del []string

	o, n := d.GetChange(key)
	os := o.(*schema.Set)
	ns := n.(*schema.Set)

	if v := flex.ExpandStringValueSet(ns.Difference(os)); len(v) > 0 {
		add = v
	}

	if v := flex.ExpandStringValueSet(os.Difference(ns)); len(v) > 0 {
		del = v
	}

	return add, del
}

func flattenSubnetConfiguration(apiObject *subnetConfiguration) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	if v := apiObject.ipv4; v != nil {
		tfMap["ipv4"] = aws.ToString(v)
	}

	if v := apiObject.ipv6; v != nil {
		tfMap["ipv6"] = aws.ToString(v)
	}

	if v := apiObject.subnetID; v != nil {
		tfMap[names.AttrSubnetID] = aws.ToString(v)
	}

	return tfMap
}

func flattenSubnetConfigurations(apiObjects []subnetConfiguration) []any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenSubnetConfiguration(&apiObject))
	}

	return tfList
}

func vpcEndpointARN(ctx context.Context, c *conns.AWSClient, ownerID, vpceID string) string {
	return c.RegionalARNWithAccount(ctx, "ec2", ownerID, "vpc-endpoint/"+vpceID)
}

func resourceVPCEndpointFlatten(ctx context.Context, awsClient *conns.AWSClient, vpce *awstypes.VpcEndpoint, d *schema.ResourceData) error {
	conn := awsClient.EC2Client(ctx)
	ownerID := aws.ToString(vpce.OwnerId)

	d.Set(names.AttrARN, vpcEndpointARN(ctx, awsClient, ownerID, d.Id()))
	if err := d.Set("dns_entry", flattenDNSEntries(vpce.DnsEntries)); err != nil {
		return fmt.Errorf("setting dns_entry: %w", err)
	}
	if vpce.DnsOptions != nil {
		if err := d.Set("dns_options", []any{flattenDNSOptions(vpce.DnsOptions)}); err != nil {
			return fmt.Errorf("setting dns_options: %w", err)
		}
	} else {
		d.Set("dns_options", nil)
	}
	d.Set(names.AttrIPAddressType, vpce.IpAddressType)
	d.Set("network_interface_ids", vpce.NetworkInterfaceIds)
	d.Set(names.AttrOwnerID, ownerID)
	d.Set("private_dns_enabled", vpce.PrivateDnsEnabled)
	d.Set("requester_managed", vpce.RequesterManaged)
	d.Set("resource_configuration_arn", vpce.ResourceConfigurationArn)
	d.Set("route_table_ids", vpce.RouteTableIds)
	d.Set(names.AttrSecurityGroupIDs, flattenSecurityGroupIdentifiers(vpce.Groups))
	d.Set("service_network_arn", vpce.ServiceNetworkArn)
	d.Set("service_region", vpce.ServiceRegion)
	d.Set(names.AttrState, vpce.State)
	d.Set(names.AttrSubnetIDs, vpce.SubnetIds)

	// VPC endpoints don't have types in GovCloud, so set type to default if empty
	if v := string(vpce.VpcEndpointType); v == "" {
		d.Set("vpc_endpoint_type", awstypes.VpcEndpointTypeGateway)
	} else {
		d.Set("vpc_endpoint_type", v)
	}
	d.Set(names.AttrVPCID, vpce.VpcId)

	// Prefix List
	if vpce.ServiceName != nil {
		serviceName := aws.ToString(vpce.ServiceName)

		if pl, err := findPrefixListByName(ctx, conn, serviceName); err != nil {
			if retry.NotFound(err) {
				d.Set("cidr_blocks", nil)
			} else {
				return fmt.Errorf("reading EC2 Prefix List (%s): %w", serviceName, err)
			}
		} else {
			d.Set("cidr_blocks", pl.Cidrs)
			d.Set("prefix_list_id", pl.PrefixListId)
		}

		d.Set(names.AttrServiceName, serviceName)
	} else {
		d.Set("cidr_blocks", nil)
		d.Set(names.AttrServiceName, nil)
	}

	// Subnet Configurations
	subnetConfigurations, err := findSubnetConfigurationsByNetworkInterfaceIDs(ctx, conn, vpce.NetworkInterfaceIds)
	if err != nil {
		return fmt.Errorf("reading VPC Endpoint (%s) subnet configurations: %w", d.Id(), err)
	}
	if err := d.Set("subnet_configuration", flattenSubnetConfigurations(subnetConfigurations)); err != nil {
		return fmt.Errorf("setting subnet_configuration: %w", err)
	}

	// Policy
	policyToSet, err := verify.SecondJSONUnlessEquivalent(d.Get(names.AttrPolicy).(string), aws.ToString(vpce.PolicyDocument))
	if err != nil {
		return err
	}
	policyToSet, err = structure.NormalizeJsonString(policyToSet)
	if err != nil {
		return err
	}
	d.Set(names.AttrPolicy, policyToSet)

	return nil
}
