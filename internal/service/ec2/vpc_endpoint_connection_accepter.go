// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package ec2

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_vpc_endpoint_connection_accepter", name="VPC Endpoint Connection Accepter")
func resourceVPCEndpointConnectionAccepter() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceVPCEndpointConnectionAccepterCreate,
		ReadWithoutTimeout:   resourceVPCEndpointConnectionAccepterRead,
		DeleteWithoutTimeout: resourceVPCEndpointConnectionAccepterDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrVPCEndpointID: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"vpc_endpoint_service_id": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"vpc_endpoint_state": {
					Type:     schema.TypeString,
					Computed: true,
				},
			}
		},
	}
}

func resourceVPCEndpointConnectionAccepterCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	serviceID := d.Get("vpc_endpoint_service_id").(string)
	vpcEndpointID := d.Get(names.AttrVPCEndpointID).(string)
	id := vpcEndpointConnectionAccepterCreateResourceID(serviceID, vpcEndpointID)
	timeout := d.Timeout(schema.TimeoutCreate)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := acceptVPCEndpointConnection(ctx, conn, serviceID, vpcEndpointID, timeout); err != nil {
		return sdkdiag.AppendErrorf(diags, "accepting VPC Endpoint Connection (%s): %s", id, err)
	}

	d.SetId(id)

	if _, err := waitVPCEndpointConnectionAccepted(ctx, conn, serviceID, vpcEndpointID, timeout); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for VPC Endpoint Connection (%s) accept: %s", d.Id(), err)
	}

	return append(diags, resourceVPCEndpointConnectionAccepterRead(ctx, d, meta)...)
}

func resourceVPCEndpointConnectionAccepterRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	serviceID, vpcEndpointID, err := vpcEndpointConnectionAccepterParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	vpcEndpointConnection, err := findVPCEndpointConnectionByServiceIDAndVPCEndpointID(ctx, conn, serviceID, vpcEndpointID)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] VPC Endpoint Connection Accepter %s not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading VPC Endpoint Connection (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrVPCEndpointID, vpcEndpointConnection.VpcEndpointId)
	d.Set("vpc_endpoint_service_id", vpcEndpointConnection.ServiceId)
	d.Set("vpc_endpoint_state", vpcEndpointConnection.VpcEndpointState)

	return diags
}

func resourceVPCEndpointConnectionAccepterDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).EC2Client(ctx)

	serviceID, vpcEndpointID, err := vpcEndpointConnectionAccepterParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	log.Printf("[DEBUG] Rejecting VPC Endpoint Connection: %s", d.Id())
	input := ec2.RejectVpcEndpointConnectionsInput{
		ServiceId:      aws.String(serviceID),
		VpcEndpointIds: []string{vpcEndpointID},
	}
	_, err = conn.RejectVpcEndpointConnections(ctx, &input)

	if tfawserr.ErrCodeEquals(err, errCodeInvalidVPCEndpointServiceIdNotFound) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "rejecting VPC Endpoint Connection (%s): %s", d.Id(), err)
	}

	return diags
}

func acceptVPCEndpointConnection(ctx context.Context, conn *ec2.Client, serviceID, vpcEndpointID string, timeout time.Duration) error {
	input := &ec2.AcceptVpcEndpointConnectionsInput{
		ServiceId:      aws.String(serviceID),
		VpcEndpointIds: []string{vpcEndpointID},
	}

	_, err := retry.Op(func(ctx context.Context) (*ec2.AcceptVpcEndpointConnectionsOutput, error) {
		return conn.AcceptVpcEndpointConnections(ctx, input)
	}).If(func(output *ec2.AcceptVpcEndpointConnectionsOutput, err error) (bool, error) {
		if err != nil {
			return false, err
		}

		// EC2 can return a per-endpoint error in a successful HTTP response.
		err = unsuccessfulItemsError(output.Unsuccessful)
		return tfawserr.ErrMessageContains(err, "Unavailable", "still provisioning"), err
	})(ctx, timeout)

	return err
}

const vpcEndpointConnectionAccepterResourceIDSeparator = "_"

func vpcEndpointConnectionAccepterCreateResourceID(serviceID, vpcEndpointID string) string {
	parts := []string{serviceID, vpcEndpointID}
	id := strings.Join(parts, vpcEndpointConnectionAccepterResourceIDSeparator)

	return id
}

func vpcEndpointConnectionAccepterParseResourceID(id string) (string, string, error) {
	parts := strings.Split(id, vpcEndpointConnectionAccepterResourceIDSeparator)

	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return parts[0], parts[1], nil
	}

	return "", "", fmt.Errorf("unexpected format for ID (%[1]s), expected VPCEndpointServiceID%[2]sVPCEndpointID", id, vpcEndpointConnectionAccepterResourceIDSeparator)
}
