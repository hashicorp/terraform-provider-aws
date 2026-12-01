// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package route53

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_route53_zone", name="Hosted Zone")
// @Testing(name="Zone")
// @Tags(identifierAttribute="zone_id", resourceType="hostedzone")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/route53;route53.GetHostedZoneOutput")
// @IdentityAttribute("zone_id")
// @Testing(idAttrDuplicates="zone_id")
// @Testing(domainTfVar="zoneName")
// @Testing(preIdentityVersion="v6.41.0")
// @Testing(importIgnore="force_destroy")
// @Testing(plannableImportAction="NoOp")
func resourceZone() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceZoneCreate,
		ReadWithoutTimeout:   resourceZoneRead,
		UpdateWithoutTimeout: resourceZoneUpdate,
		DeleteWithoutTimeout: resourceZoneDelete,

		CustomizeDiff: func(_ context.Context, d *schema.ResourceDiff, _ any) error {
			// Change History follows the tier, so its values are unknown until the tier change is applied.
			if d.Id() != "" && d.HasChange("hosted_zone_tier") {
				if err := d.SetNewComputed("change_history_status"); err != nil {
					return err
				}
				return d.SetNewComputed("change_history_retention_starts_at")
			}
			return nil
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"change_history_retention_starts_at": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"change_history_status": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrComment: {
					Type:         schema.TypeString,
					Optional:     true,
					Default:      "Managed by Terraform",
					ValidateFunc: validation.StringLenBetween(0, 256),
				},
				"delegation_set_id": {
					Type:          schema.TypeString,
					Optional:      true,
					ForceNew:      true,
					ConflictsWith: []string{"vpc"},
					ValidateFunc:  validation.StringLenBetween(0, 32),
				},
				"enable_accelerated_recovery": {
					Type:     schema.TypeBool,
					Optional: true,
					Computed: true,
				},
				names.AttrForceDestroy: {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  false,
				},
				// No Default: moving to STANDARD permanently deletes the change history,
				// so removing the argument must never plan a downgrade.
				"hosted_zone_tier": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[awstypes.HostedZoneTier](),
				},
				names.AttrName: {
					// AWS Provider 3.0.0 - trailing period removed from name
					// returned from API, no longer requiring custom DiffSuppressFunc;
					// instead a StateFunc allows input to be provided
					// with or without the trailing period
					Type:         schema.TypeString,
					Required:     true,
					ForceNew:     true,
					StateFunc:    normalizeDomainName,
					ValidateFunc: validation.StringLenBetween(1, 1024),
				},
				"name_servers": {
					Type:     schema.TypeList,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				"primary_name_server": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"vpc": {
					Type:          schema.TypeSet,
					Optional:      true,
					MinItems:      1,
					ConflictsWith: []string{"delegation_set_id"},
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrVPCID: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.NoZeroValues,
							},
							"vpc_region": {
								Type:     schema.TypeString,
								Optional: true,
								Computed: true,
							},
						},
					},
					Set: sdkv2.SimpleSchemaSetFunc(names.AttrVPCID),
				},
				"zone_id": {
					Type:     schema.TypeString,
					Computed: true,
				},
			}
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},
	}
}

func resourceZoneCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53Client(ctx)

	name := d.Get(names.AttrName).(string)
	input := route53.CreateHostedZoneInput{
		CallerReference: aws.String(create.UniqueId(ctx)),
		Name:            aws.String(name),
		HostedZoneConfig: &awstypes.HostedZoneConfig{
			Comment: aws.String(d.Get(names.AttrComment).(string)),
		},
	}

	if v, ok := d.GetOk("hosted_zone_tier"); ok {
		input.HostedZoneConfig.HostedZoneTier = awstypes.HostedZoneTier(v.(string))
	}

	if v, ok := d.GetOk("delegation_set_id"); ok {
		input.DelegationSetId = aws.String(v.(string))
	}

	// Private Route53 Hosted Zones can only be created with their first VPC association,
	// however we need to associate the remaining after creation.
	vpcs := expandVPCs(d.Get("vpc").(*schema.Set).List(), meta.(*conns.AWSClient).Region(ctx))
	if len(vpcs) > 0 {
		input.VPC = vpcs[0]
	}

	output, err := conn.CreateHostedZone(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Route53 Hosted Zone (%s): %s", name, err)
	}

	d.SetId(cleanZoneID(aws.ToString(output.HostedZone.Id)))

	timeout := d.Timeout(schema.TimeoutCreate)
	if output.ChangeInfo != nil {
		if _, err := waitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), timeout); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Route 53 Hosted Zone (%s) synchronize: %s", d.Id(), err)
		}
	}

	if v, ok := d.GetOk("enable_accelerated_recovery"); ok && v.(bool) && len(vpcs) == 0 { // only enable if not private zone
		err := updateEnableAcceleratedRecovery(ctx, conn, d.Id(), v.(bool), timeout)
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "enabling Route53 Hosted Zone (%s) accelerated recovery: %s", d.Id(), err)
		}
	}
	if err := createTags(ctx, conn, d.Id(), string(awstypes.TagResourceTypeHostedzone), getTagsIn(ctx)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting Route53 Hosted Zone (%s) tags: %s", d.Id(), err)
	}

	// Associate additional VPCs beyond the first.
	if len(vpcs) > 1 {
		for _, v := range vpcs[1:] {
			if err := hostedZoneAssociateVPC(ctx, conn, d.Id(), v, timeout); err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}
		}
	}

	return append(diags, resourceZoneRead(ctx, d, meta)...)
}

func resourceZoneRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53Client(ctx)

	output, err := findHostedZoneByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Route53 Hosted Zone %s not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Route53 Hosted Zone (%s): %s", d.Id(), err)
	}

	return append(diags, resourceZoneFlatten(ctx, conn, d, meta.(*conns.AWSClient), output)...)
}

func resourceZoneFlatten(ctx context.Context, conn *route53.Client, d *schema.ResourceData, awsClient *conns.AWSClient, output *route53.GetHostedZoneOutput) diag.Diagnostics {
	var diags diag.Diagnostics

	zoneID := cleanZoneID(aws.ToString(output.HostedZone.Id))
	d.Set(names.AttrARN, zoneARN(ctx, awsClient, zoneID))
	d.Set(names.AttrComment, "")
	d.Set("delegation_set_id", "")
	d.Set("change_history_retention_starts_at", "")
	d.Set("change_history_status", "")
	d.Set("enable_accelerated_recovery", false)
	if v := output.HostedZone.Features; v != nil {
		d.Set("enable_accelerated_recovery", v.AcceleratedRecoveryStatus == awstypes.AcceleratedRecoveryStatusEnabled)

		if v := v.ChangeHistory; v != nil {
			d.Set("change_history_status", v.Status)
			if v.RetentionStartsAt != nil {
				d.Set("change_history_retention_starts_at", aws.ToTime(v.RetentionStartsAt).Format(time.RFC3339))
			}
		}
	}
	// To be consistent with other AWS services (e.g. ACM) that do not accept a trailing period,
	// we remove the suffix from the Hosted Zone Name returned from the API.
	d.Set(names.AttrName, normalizeDomainName(aws.ToString(output.HostedZone.Name)))
	d.Set("zone_id", zoneID)

	var nameServers []string

	if output.DelegationSet != nil {
		d.Set("delegation_set_id", cleanDelegationSetID(aws.ToString(output.DelegationSet.Id)))

		nameServers = output.DelegationSet.NameServers
	}

	d.Set("hosted_zone_tier", "")
	if output.HostedZone.Config != nil {
		d.Set(names.AttrComment, output.HostedZone.Config.Comment)
		d.Set("hosted_zone_tier", output.HostedZone.Config.HostedZoneTier)

		if output.HostedZone.Config.PrivateZone {
			var err error
			nameServers, err = findNameServersByZone(ctx, conn, d.Id(), d.Get(names.AttrName).(string))

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "reading Route53 Hosted Zone (%s) name servers: %s", d.Id(), err)
			}
		}
	}

	d.Set("primary_name_server", nameServers[0])
	slices.Sort(nameServers)
	d.Set("name_servers", nameServers)
	if err := d.Set("vpc", flattenVPCs(output.VPCs)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting vpc: %s", err)
	}

	return diags
}

func resourceZoneUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53Client(ctx)

	if d.HasChange("hosted_zone_tier") {
		if err := updateHostedZoneTier(ctx, conn, d.Id(), awstypes.HostedZoneTier(d.Get("hosted_zone_tier").(string)), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}
	}

	if d.HasChange(names.AttrComment) {
		input := route53.UpdateHostedZoneCommentInput{
			Comment: aws.String(d.Get(names.AttrComment).(string)),
			Id:      aws.String(d.Id()),
		}

		_, err := conn.UpdateHostedZoneComment(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Route53 Hosted Zone (%s) comment: %s", d.Id(), err)
		}
	}

	if d.HasChange("vpc") {
		region := meta.(*conns.AWSClient).Region(ctx)
		timeout := d.Timeout(schema.TimeoutUpdate)
		o, n := d.GetChange("vpc")
		os, ns := o.(*schema.Set), n.(*schema.Set)

		// VPCs cannot be empty, so add first and then remove.
		for _, tfMapRaw := range ns.Difference(os).List() {
			tfMap, ok := tfMapRaw.(map[string]any)
			if !ok {
				continue
			}

			if err := hostedZoneAssociateVPC(ctx, conn, d.Id(), expandVPC(tfMap, region), timeout); err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}
		}

		for _, tfMapRaw := range os.Difference(ns).List() {
			tfMap, ok := tfMapRaw.(map[string]any)
			if !ok {
				continue
			}

			if err := hostedZoneDisassociateVPC(ctx, conn, d.Id(), expandVPC(tfMap, region), timeout); err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}
		}
	}

	if d.HasChange("enable_accelerated_recovery") {
		err := updateEnableAcceleratedRecovery(ctx, conn, d.Id(), d.Get("enable_accelerated_recovery").(bool), d.Timeout(schema.TimeoutUpdate))
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Route53 Hosted Zone (%s) accelerated recovery: %s", d.Id(), err)
		}
	}

	return append(diags, resourceZoneRead(ctx, d, meta)...)
}

func resourceZoneDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53Client(ctx)

	// Disable accelerated recovery before deletion if enabled
	output, err := findHostedZoneByID(ctx, conn, d.Id())
	if retry.NotFound(err) {
		return diags
	}
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Route53 Hosted Zone (%s) before deletion: %s", d.Id(), err)
	}
	if v := output.HostedZone.Features; v != nil && v.AcceleratedRecoveryStatus == awstypes.AcceleratedRecoveryStatusEnabled {
		err := updateEnableAcceleratedRecovery(ctx, conn, d.Id(), false, d.Timeout(schema.TimeoutDelete))
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "disabling Route53 Hosted Zone (%s) accelerated recovery: %s", d.Id(), err)
		}
	}

	// Use the actual zone name from AWS instead of relying on the Terraform state
	// which might contain the new zone name during a ForceNew operation
	if err := deleteHostedZone(ctx, conn, d.Id(), aws.ToString(output.HostedZone.Name), d.Get(names.AttrForceDestroy).(bool), d.Timeout(schema.TimeoutDelete)); err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	return diags
}

func updateEnableAcceleratedRecovery(ctx context.Context, conn *route53.Client, zoneID string, enabled bool, timeout time.Duration) error {
	const zoneMutexKey = "aws_route53_zone_accelerated_recovery"

	conns.GlobalMutexKV.Lock(zoneMutexKey)
	defer conns.GlobalMutexKV.Unlock(zoneMutexKey)

	input := route53.UpdateHostedZoneFeaturesInput{
		HostedZoneId:              aws.String(zoneID),
		EnableAcceleratedRecovery: aws.Bool(enabled),
	}
	_, err := conn.UpdateHostedZoneFeatures(ctx, &input)
	if err != nil {
		return fmt.Errorf("updating Route53 Hosted Zone (%s) accelerated recovery: %w", zoneID, err)
	}

	if _, err := waitUpdateAcceleratedRecoveryCompleted(ctx, conn, zoneID, timeout); err != nil {
		return fmt.Errorf("waiting for Route53 Hosted Zone (%s) accelerated recovery to be %t: %w", zoneID, enabled, err)
	}
	return nil
}

func updateHostedZoneTier(ctx context.Context, conn *route53.Client, zoneID string, tier awstypes.HostedZoneTier, timeout time.Duration) error {
	input := route53.UpdateHostedZoneTierInput{
		HostedZoneId:   aws.String(zoneID),
		HostedZoneTier: tier,
	}
	if _, err := conn.UpdateHostedZoneTier(ctx, &input); err != nil {
		return fmt.Errorf("updating Route53 Hosted Zone (%s) tier to %s: %w", zoneID, tier, err)
	}

	if _, err := waitHostedZoneTierUpdated(ctx, conn, zoneID, tier, timeout); err != nil {
		return fmt.Errorf("waiting for Route53 Hosted Zone (%s) tier to be %s: %w", zoneID, tier, err)
	}

	return nil
}

func statusHostedZoneTier(conn *route53.Client, zoneID string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findHostedZoneByID(ctx, conn, zoneID)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		if output.HostedZone.Config == nil {
			return output, "", nil
		}

		return output, string(output.HostedZone.Config.HostedZoneTier), nil
	}
}

func waitHostedZoneTierUpdated(ctx context.Context, conn *route53.Client, zoneID string, tier awstypes.HostedZoneTier, timeout time.Duration) (*route53.GetHostedZoneOutput, error) {
	stateConf := &retry.StateChangeConf{
		Pending: tfslices.Filter(enum.Values[awstypes.HostedZoneTier](), func(v string) bool {
			return v != string(tier)
		}),
		Target:     enum.Slice(tier),
		Refresh:    statusHostedZoneTier(conn, zoneID),
		MinTimeout: 5 * time.Second,
		Timeout:    timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*route53.GetHostedZoneOutput); ok {
		return output, err
	}

	return nil, err
}

func findHostedZoneByID(ctx context.Context, conn *route53.Client, id string) (*route53.GetHostedZoneOutput, error) {
	input := route53.GetHostedZoneInput{
		Id: aws.String(id),
	}

	output, err := conn.GetHostedZone(ctx, &input)

	if errs.IsA[*awstypes.NoSuchHostedZone](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.HostedZone == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func deleteHostedZone(ctx context.Context, conn *route53.Client, hostedZoneID, hostedZoneName string, force bool, timeout time.Duration) error {
	if force {
		if err := deleteAllResourceRecordsFromHostedZone(ctx, conn, hostedZoneID, hostedZoneName, timeout); err != nil {
			return err
		}

		hostedZoneDNSSEC, err := findHostedZoneDNSSECByZoneID(ctx, conn, hostedZoneID)

		switch {
		case retry.NotFound(err),
			errs.IsAErrorMessageContains[*awstypes.InvalidArgument](err, "Operation is unsupported for private"),
			tfawserr.ErrMessageContains(err, errCodeAccessDenied, "The operation GetDNSSEC is not available for the current AWS account"):
		case err != nil:
			return fmt.Errorf("reading Route 53 Hosted Zone DNSSEC (%s): %w", hostedZoneID, err)
		case aws.ToString(hostedZoneDNSSEC.Status.ServeSignature) == serveSignatureSigning:
			err := hostedZoneDNSSECDisable(ctx, conn, hostedZoneID, timeout)

			switch {
			case errs.IsA[*awstypes.DNSSECNotFound](err), errs.IsA[*awstypes.NoSuchHostedZone](err), errs.IsAErrorMessageContains[*awstypes.InvalidArgument](err, "Operation is unsupported for private"):
			case err != nil:
				return err
			}
		}
	}

	input := route53.DeleteHostedZoneInput{
		Id: aws.String(hostedZoneID),
	}
	output, err := conn.DeleteHostedZone(ctx, &input)

	if errs.IsA[*awstypes.NoSuchHostedZone](err) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("deleting Route53 Hosted Zone (%s): %w", hostedZoneID, err)
	}

	if output.ChangeInfo != nil {
		if _, err := waitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), timeout); err != nil {
			return fmt.Errorf("waiting for Route 53 Hosted Zone (%s) synchronize: %w", hostedZoneID, err)
		}
	}

	return nil
}

func deleteAllResourceRecordsFromHostedZone(ctx context.Context, conn *route53.Client, hostedZoneID, hostedZoneName string, timeout time.Duration) error {
	input := route53.ListResourceRecordSetsInput{
		HostedZoneId: aws.String(hostedZoneID),
	}

	resourceRecordSets, err := findResourceRecordSets(ctx, conn, &input, tfslices.PredicateTrue[*route53.ListResourceRecordSetsOutput](), func(v *awstypes.ResourceRecordSet) bool {
		// Zone NS & SOA records cannot be deleted.
		if normalizeDomainName(v.Name) == normalizeDomainName(hostedZoneName) && (v.Type == awstypes.RRTypeNs || v.Type == awstypes.RRTypeSoa) {
			return false
		}
		return true
	})

	if retry.NotFound(err) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("reading Route53 Hosted Zone (%s) resource record sets: %w", hostedZoneID, err)
	}

	const (
		chunkSize = 100
	)
	for chunk := range slices.Chunk(resourceRecordSets, chunkSize) {
		changes := tfslices.ApplyToAll(chunk, func(v awstypes.ResourceRecordSet) awstypes.Change {
			return awstypes.Change{
				Action:            awstypes.ChangeActionDelete,
				ResourceRecordSet: &v,
			}
		})
		input := route53.ChangeResourceRecordSetsInput{
			ChangeBatch: &awstypes.ChangeBatch{
				Changes: changes,
				Comment: aws.String("Deleted by Terraform"),
			},
			HostedZoneId: aws.String(hostedZoneID),
		}

		output, err := conn.ChangeResourceRecordSets(ctx, &input)

		if v, ok := errors.AsType[*awstypes.InvalidChangeBatch](err); ok && len(v.Messages) > 0 {
			err = fmt.Errorf("%s: %w", v.ErrorCode(), errors.Join(tfslices.ApplyToAll(v.Messages, errors.New)...))
		}

		if err != nil {
			return fmt.Errorf("deleting Route53 Hosted Zone (%s) resource record sets: %w", hostedZoneID, err)
		}

		if output.ChangeInfo != nil {
			if _, err := waitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), timeout); err != nil {
				return fmt.Errorf("waiting for Route 53 Hosted Zone (%s) synchronize: %w", hostedZoneID, err)
			}
		}
	}

	return nil
}

func findNameServersByZone(ctx context.Context, conn *route53.Client, zoneID, zoneName string) ([]string, error) {
	rrType := awstypes.RRTypeNs
	input := route53.ListResourceRecordSetsInput{
		HostedZoneId:    aws.String(zoneID),
		StartRecordName: aws.String(zoneName),
		StartRecordType: rrType,
	}
	output, err := findResourceRecordSets(ctx, conn, &input, resourceRecordsFor(zoneName, rrType), tfslices.PredicateTrue[*awstypes.ResourceRecordSet]())

	if err != nil {
		return nil, err
	}
	if len(output) == 0 {
		return nil, nil
	}
	records := output[0].ResourceRecords

	ns := tfslices.ApplyToAll(records, func(v awstypes.ResourceRecord) string {
		return aws.ToString(v.Value)
	})
	slices.Sort(ns)

	return ns, nil
}

func hostedZoneAssociateVPC(ctx context.Context, conn *route53.Client, zoneID string, vpc *awstypes.VPC, timeout time.Duration) error {
	input := route53.AssociateVPCWithHostedZoneInput{
		HostedZoneId: aws.String(zoneID),
		VPC:          vpc,
	}

	output, err := conn.AssociateVPCWithHostedZone(ctx, &input)

	if err != nil {
		return fmt.Errorf("associating Route53 Hosted Zone (%s) with VPC (%s): %w", zoneID, aws.ToString(vpc.VPCId), err)
	}

	if output.ChangeInfo != nil {
		if _, err := waitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), timeout); err != nil {
			return fmt.Errorf("waiting for Route 53 Hosted Zone (%s) synchronize: %w", zoneID, err)
		}
	}

	return nil
}

func hostedZoneDisassociateVPC(ctx context.Context, conn *route53.Client, zoneID string, vpc *awstypes.VPC, timeout time.Duration) error {
	input := route53.DisassociateVPCFromHostedZoneInput{
		HostedZoneId: aws.String(zoneID),
		VPC:          vpc,
	}

	output, err := conn.DisassociateVPCFromHostedZone(ctx, &input)

	if err != nil {
		return fmt.Errorf("disassociating Route53 Hosted Zone (%s) from VPC (%s): %w", zoneID, aws.ToString(vpc.VPCId), err)
	}

	if output.ChangeInfo != nil {
		if _, err := waitChangeInsync(ctx, conn, aws.ToString(output.ChangeInfo.Id), timeout); err != nil {
			return fmt.Errorf("waiting for Route 53 Hosted Zone (%s) synchronize: %w", zoneID, err)
		}
	}

	return nil
}

func expandVPCs(tfList []any, currentRegion string) []*awstypes.VPC {
	apiObjects := []*awstypes.VPC{}

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)
		if !ok {
			continue
		}

		apiObjects = append(apiObjects, expandVPC(tfMap, currentRegion))
	}

	return apiObjects
}

func expandVPC(tfMap map[string]any, currentRegion string) *awstypes.VPC {
	apiObject := &awstypes.VPC{
		VPCId:     aws.String(tfMap[names.AttrVPCID].(string)),
		VPCRegion: awstypes.VPCRegion(currentRegion),
	}

	if v, ok := tfMap["vpc_region"]; ok && v.(string) != "" {
		apiObject.VPCRegion = awstypes.VPCRegion(v.(string))
	}

	return apiObject
}

func flattenVPCs(apiObjects []awstypes.VPC) []any {
	tfList := []any{}

	for _, apiObject := range apiObjects {
		tfMap := map[string]any{
			names.AttrVPCID: aws.ToString(apiObject.VPCId),
			"vpc_region":    apiObject.VPCRegion,
		}

		tfList = append(tfList, tfMap)
	}

	return tfList
}

func findPublicHostedZoneIDByDomainName(ctx context.Context, conn *route53.Client, domainName string) (*string, error) {
	input := route53.ListHostedZonesInput{}

	hostedZone, err := findHostedZone(ctx, conn, &input, func(v *awstypes.HostedZone) bool {
		return !v.Config.PrivateZone && normalizeDomainName(v.Name) == normalizeDomainName(domainName)
	})

	if err != nil {
		return nil, err
	}

	hostedZoneID := cleanZoneID(aws.ToString(hostedZone.Id))

	return &hostedZoneID, nil
}

// See https://docs.aws.amazon.com/service-authorization/latest/reference/list_amazonroute53.html#amazonroute53-resources-for-iam-policies.
func zoneARN(ctx context.Context, c *conns.AWSClient, id string) string {
	return c.GlobalARNNoAccount(ctx, "route53", "hostedzone/"+id)
}
