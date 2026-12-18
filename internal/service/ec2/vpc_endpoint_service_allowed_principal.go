// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package ec2

import (
	"context"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
)

// @SDKResource("aws_vpc_endpoint_service_allowed_principal", name="Endpoint Service Allowed Principal")
func resourceVPCEndpointServiceAllowedPrincipal() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVPCEndpointServiceAllowedPrincipalCreate,
		ReadWithoutTimeout:   resourceVPCEndpointServiceAllowedPrincipalRead,
		DeleteWithoutTimeout: resourceVPCEndpointServiceAllowedPrincipalDelete,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"permission_type": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ForceNew:         true,
					ValidateDiagFunc: enum.Validate[awstypes.PermissionType](),
				},
				"principal_arn": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"vpc_endpoint_service_id": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
			}
		},
	}
}

func resourceVPCEndpointServiceAllowedPrincipalCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	serviceID := d.Get("vpc_endpoint_service_id").(string)
	principalARN := d.Get("principal_arn").(string)

	input := ec2.ModifyVpcEndpointServicePermissionsInput{
		AddAllowedPrincipals: []string{principalARN},
		ServiceId:            aws.String(serviceID),
	}
	if v, ok := d.GetOk("permission_type"); ok {
		input.PermissionType = awstypes.PermissionType(v.(string))
	}
	output, err := conn.ModifyVpcEndpointServicePermissions(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "modifying EC2 VPC Endpoint Service (%s) permissions: %s", serviceID, err)
	}

	permissionType := vpcEndpointServicePermissionType(d)
	for _, v := range output.AddedPrincipals {
		if aws.ToString(v.Principal) == principalARN && normalizeVPCEndpointServicePermissionType(v.PermissionType) == permissionType {
			d.SetId(aws.ToString(v.ServicePermissionId))
		}
	}

	return append(diags, resourceVPCEndpointServiceAllowedPrincipalRead(ctx, d, meta)...)
}

func resourceVPCEndpointServiceAllowedPrincipalRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	serviceID := d.Get("vpc_endpoint_service_id").(string)
	principalARN := d.Get("principal_arn").(string)

	permissionType := vpcEndpointServicePermissionType(d)

	output, err := findVPCEndpointServicePermission(ctx, conn, serviceID, principalARN, permissionType)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] EC2 VPC Endpoint Service Allowed Principal %s not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading EC2 VPC Endpoint Service (%s) Allowed Principal (%s): %s", serviceID, principalARN, err)
	}

	d.SetId(aws.ToString(output.ServicePermissionId))
	d.Set("permission_type", normalizeVPCEndpointServicePermissionType(output.PermissionType))

	return diags
}

func resourceVPCEndpointServiceAllowedPrincipalDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	serviceID := d.Get("vpc_endpoint_service_id").(string)
	principalARN := d.Get("principal_arn").(string)

	// Always send the permission type. Without it the API removes only the
	// vpc-endpoint permission, and reports success even when there is none.
	input := ec2.ModifyVpcEndpointServicePermissionsInput{
		PermissionType:          vpcEndpointServicePermissionType(d),
		RemoveAllowedPrincipals: []string{principalARN},
		ServiceId:               aws.String(serviceID),
	}
	_, err := conn.ModifyVpcEndpointServicePermissions(ctx, &input)

	if tfawserr.ErrCodeEquals(err, errCodeInvalidVPCEndpointServiceIdNotFound) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "modifying EC2 VPC Endpoint Service (%s) permissions: %s", serviceID, err)
	}

	return diags
}

// vpcEndpointServicePermissionType returns the configured permission type.
// State written by provider versions without the argument has none, which means vpc-endpoint.
func vpcEndpointServicePermissionType(d *schema.ResourceData) awstypes.PermissionType {
	return normalizeVPCEndpointServicePermissionType(awstypes.PermissionType(d.Get("permission_type").(string)))
}

func normalizeVPCEndpointServicePermissionType(v awstypes.PermissionType) awstypes.PermissionType {
	if v == "" {
		return awstypes.PermissionTypeVpcEndpoint
	}

	return v
}
