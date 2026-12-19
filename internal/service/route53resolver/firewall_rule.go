// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package route53resolver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53resolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53resolver/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	sdkid "github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_route53_resolver_firewall_rule", name="Firewall Rule")
func resourceFirewallRule() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceFirewallRuleCreate,
		ReadWithoutTimeout:   resourceFirewallRuleRead,
		UpdateWithoutTimeout: resourceFirewallRuleUpdate,
		DeleteWithoutTimeout: resourceFirewallRuleDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(5 * time.Minute),
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrAction: {
					Type:             schema.TypeString,
					Required:         true,
					ValidateDiagFunc: enum.Validate[awstypes.Action](),
				},
				"block_override_dns_type": {
					Type:             schema.TypeString,
					Optional:         true,
					ValidateDiagFunc: enum.Validate[awstypes.BlockOverrideDnsType](),
				},
				"block_override_domain": {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(1, 255),
				},
				"block_override_ttl": {
					Type:         schema.TypeInt,
					Optional:     true,
					ValidateFunc: validation.IntBetween(0, 604800),
				},
				"block_response": {
					Type:             schema.TypeString,
					Optional:         true,
					ValidateDiagFunc: enum.Validate[awstypes.BlockResponse](),
				},
				"confidence_threshold": {
					Type:             schema.TypeString,
					Optional:         true,
					ForceNew:         true,
					ValidateDiagFunc: enum.Validate[awstypes.ConfidenceThreshold](),
					ConflictsWith:    []string{"firewall_domain_list_id"},
				},
				"dns_threat_protection": {
					Type:             schema.TypeString,
					Optional:         true,
					ForceNew:         true,
					ValidateDiagFunc: enum.Validate[awstypes.DnsThreatProtection](),
					ConflictsWith:    []string{"firewall_domain_list_id"},
				},
				"firewall_domain_list_id": {
					Type:          schema.TypeString,
					ForceNew:      true,
					Optional:      true,
					ValidateFunc:  validation.StringLenBetween(1, 64),
					ConflictsWith: []string{"dns_threat_protection", "confidence_threshold"},
				},
				"firewall_domain_redirection_action": {
					Type:             schema.TypeString,
					Optional:         true,
					Default:          awstypes.FirewallDomainRedirectionActionInspectRedirectionDomain,
					ValidateDiagFunc: enum.Validate[awstypes.FirewallDomainRedirectionAction](),
				},
				"firewall_rule_group_id": {
					Type:         schema.TypeString,
					ForceNew:     true,
					Required:     true,
					ValidateFunc: validation.StringLenBetween(1, 64),
				},
				"firewall_rule_type": {
					Type:     schema.TypeList,
					Optional: true,
					ForceNew: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"auto_allowlist": {
								Type:     schema.TypeList,
								Required: true,
								ForceNew: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"auto_allowlist_firewall_domain_list_id": {
											Type:     schema.TypeString,
											Computed: true,
										},
										"import_from_firewall_domain_list_id": {
											Type:         schema.TypeString,
											Optional:     true,
											ForceNew:     true,
											ValidateFunc: validation.StringLenBetween(1, 64),
										},
										"initial_data_timeframe_hours": {
											Type:         schema.TypeInt,
											Required:     true,
											ForceNew:     true,
											ValidateFunc: validation.IntBetween(1, 168),
										},
									},
								},
							},
						},
					},
				},
				"firewall_threat_protection_id": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrName: {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validResolverName,
				},
				names.AttrPriority: {
					Type:     schema.TypeInt,
					Required: true,
				},
				"q_type": {
					Type:     schema.TypeString,
					Optional: true,
				},
				names.AttrStatus: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrStatusMessage: {
					Type:     schema.TypeString,
					Computed: true,
				},
			}
		},
		CustomizeDiff: firewallRuleCustomizeDiff,
	}
}

func resourceFirewallRuleCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53ResolverClient(ctx)

	firewallRuleGroupID := d.Get("firewall_rule_group_id").(string)
	name := d.Get(names.AttrName).(string)
	input := &route53resolver.CreateFirewallRuleInput{
		Action:              awstypes.Action(d.Get(names.AttrAction).(string)),
		CreatorRequestId:    aws.String(sdkid.PrefixedUniqueId("tf-r53-resolver-firewall-rule-")),
		FirewallRuleGroupId: aws.String(firewallRuleGroupID),
		Name:                aws.String(name),
		Priority:            aws.Int32(int32(d.Get(names.AttrPriority).(int))),
	}

	// Standard rule (domain list-based)
	if v, ok := d.GetOk("firewall_domain_list_id"); ok {
		input.FirewallDomainListId = aws.String(v.(string))
		input.FirewallDomainRedirectionAction = awstypes.FirewallDomainRedirectionAction(d.Get("firewall_domain_redirection_action").(string))
	}

	// Advanced rule (DNS threat protection)
	if v, ok := d.GetOk("dns_threat_protection"); ok {
		input.DnsThreatProtection = awstypes.DnsThreatProtection(v.(string))
	}

	if v, ok := d.GetOk("confidence_threshold"); ok {
		input.ConfidenceThreshold = awstypes.ConfidenceThreshold(v.(string))
	}

	if v, ok := d.GetOk("block_override_dns_type"); ok {
		input.BlockOverrideDnsType = awstypes.BlockOverrideDnsType(v.(string))
	}

	if v, ok := d.GetOk("block_override_domain"); ok {
		input.BlockOverrideDomain = aws.String(v.(string))
	}

	if v, ok := d.GetOk("block_override_ttl"); ok {
		input.BlockOverrideTtl = aws.Int32(int32(v.(int)))
	}

	if v, ok := d.GetOk("block_response"); ok {
		input.BlockResponse = awstypes.BlockResponse(v.(string))
	}

	if v, ok := d.GetOk("q_type"); ok {
		input.Qtype = aws.String(v.(string))
	}

	if v, ok := d.GetOk("firewall_rule_type"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
		input.FirewallRuleType = expandFirewallRuleType(v.([]any)[0].(map[string]any))
	}

	output, err := conn.CreateFirewallRule(ctx, input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Route53 Resolver Firewall Rule (%s): %s", name, err)
	}

	// Set the resource ID based on rule type
	if output.FirewallRule.FirewallThreatProtectionId != nil {
		// Advanced rule
		d.SetId(firewallRuleCreateResourceID(firewallRuleGroupID, aws.ToString(output.FirewallRule.FirewallThreatProtectionId)))
	} else {
		// Standard rule
		d.SetId(firewallRuleCreateResourceID(firewallRuleGroupID, aws.ToString(output.FirewallRule.FirewallDomainListId)))
	}

	// An AutoAllowlist rule starts in CREATING while DNS Firewall reads the look-back window
	// of every VPC that uses the rule group, and the API rejects updates until it is COMPLETE.
	if input.FirewallRuleType != nil {
		if _, err := waitFirewallRuleCreated(ctx, conn, firewallRuleGroupID, aws.ToString(output.FirewallRule.FirewallThreatProtectionId), d.Timeout(schema.TimeoutCreate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Route53 Resolver Firewall Rule (%s) create: %s", d.Id(), err)
		}
	}

	return append(diags, resourceFirewallRuleRead(ctx, d, meta)...)
}

func resourceFirewallRuleRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53ResolverClient(ctx)

	firewallRuleGroupID, ruleIdentifier, err := firewallRuleParseResourceID(d.Id())

	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	firewallRule, err := findFirewallRuleByTwoPartKey(ctx, conn, firewallRuleGroupID, ruleIdentifier)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Route53 Resolver Firewall Rule (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Route53 Resolver Firewall Rule (%s): %s", d.Id(), err)
	}

	d.Set(names.AttrAction, firewallRule.Action)
	d.Set("block_override_dns_type", firewallRule.BlockOverrideDnsType)
	d.Set("block_override_domain", firewallRule.BlockOverrideDomain)
	d.Set("block_override_ttl", firewallRule.BlockOverrideTtl)
	d.Set("block_response", firewallRule.BlockResponse)
	d.Set("confidence_threshold", firewallRule.ConfidenceThreshold)
	d.Set("dns_threat_protection", firewallRule.DnsThreatProtection)
	d.Set("firewall_domain_list_id", firewallRule.FirewallDomainListId)
	d.Set("firewall_domain_redirection_action", firewallRule.FirewallDomainRedirectionAction)
	d.Set("firewall_rule_group_id", firewallRule.FirewallRuleGroupId)
	if err := d.Set("firewall_rule_type", flattenFirewallRuleType(firewallRule.FirewallRuleType)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting firewall_rule_type: %s", err)
	}
	d.Set("firewall_threat_protection_id", firewallRule.FirewallThreatProtectionId)
	d.Set(names.AttrName, firewallRule.Name)
	d.Set(names.AttrPriority, firewallRule.Priority)
	d.Set("q_type", firewallRule.Qtype)
	d.Set(names.AttrStatus, firewallRule.Status)
	d.Set(names.AttrStatusMessage, firewallRule.StatusMessage)

	return diags
}

func resourceFirewallRuleUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53ResolverClient(ctx)

	firewallRuleGroupID, ruleIdentifier, err := firewallRuleParseResourceID(d.Id())

	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	input := &route53resolver.UpdateFirewallRuleInput{
		Action:              awstypes.Action(d.Get(names.AttrAction).(string)),
		FirewallRuleGroupId: aws.String(firewallRuleGroupID),
		Name:                aws.String(d.Get(names.AttrName).(string)),
		Priority:            aws.Int32(int32(d.Get(names.AttrPriority).(int))),
	}

	// Standard rule (domain list-based)
	if v, ok := d.GetOk("firewall_domain_list_id"); ok {
		input.FirewallDomainListId = aws.String(v.(string))
	}

	// Advanced rule (DNS threat protection)
	if v, ok := d.GetOk("firewall_threat_protection_id"); ok {
		input.FirewallThreatProtectionId = aws.String(v.(string))
	} else if _, ok := d.GetOk("dns_threat_protection"); ok {
		// Use the identifier from the resource ID for advanced rules
		input.FirewallThreatProtectionId = aws.String(ruleIdentifier)
	}

	if v, ok := d.GetOk("block_override_dns_type"); ok {
		input.BlockOverrideDnsType = awstypes.BlockOverrideDnsType(v.(string))
	}

	if v, ok := d.GetOk("block_override_domain"); ok {
		input.BlockOverrideDomain = aws.String(v.(string))
	}

	if v, ok := d.GetOk("block_override_ttl"); ok {
		input.BlockOverrideTtl = aws.Int32(int32(v.(int)))
	}

	if v, ok := d.GetOk("block_response"); ok {
		input.BlockResponse = awstypes.BlockResponse(v.(string))
	}

	// AutoAllowlist rules always inspect redirection domains and reject the setting.
	_, autoAllowlist := d.GetOk("firewall_rule_type.0.auto_allowlist")
	if v, ok := d.GetOk("firewall_domain_redirection_action"); ok && !autoAllowlist {
		input.FirewallDomainRedirectionAction = awstypes.FirewallDomainRedirectionAction(v.(string))
	}

	if v, ok := d.GetOk("q_type"); ok {
		input.Qtype = aws.String(v.(string))
	}

	_, err = conn.UpdateFirewallRule(ctx, input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "updating Route53 Resolver Firewall Rule (%s): %s", d.Id(), err)
	}

	return append(diags, resourceFirewallRuleRead(ctx, d, meta)...)
}

func resourceFirewallRuleDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).Route53ResolverClient(ctx)

	firewallRuleGroupID, ruleIdentifier, err := firewallRuleParseResourceID(d.Id())

	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	input := &route53resolver.DeleteFirewallRuleInput{
		FirewallRuleGroupId: aws.String(firewallRuleGroupID),
	}

	// Standard rule (domain list-based)
	if v, ok := d.GetOk("firewall_domain_list_id"); ok {
		input.FirewallDomainListId = aws.String(v.(string))
	}

	// Advanced rule (DNS threat protection)
	if v, ok := d.GetOk("firewall_threat_protection_id"); ok {
		input.FirewallThreatProtectionId = aws.String(v.(string))
	} else if _, ok := d.GetOk("dns_threat_protection"); ok {
		// Use the identifier from the resource ID for advanced rules
		input.FirewallThreatProtectionId = aws.String(ruleIdentifier)
	}

	if v, ok := d.GetOk("q_type"); ok {
		input.Qtype = aws.String(v.(string))
	}

	log.Printf("[DEBUG] Deleting Route53 Resolver Firewall Rule: %s", d.Id())
	_, err = conn.DeleteFirewallRule(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Route53 Resolver Firewall Rule (%s): %s", d.Id(), err)
	}

	// Deleting an AutoAllowlist rule also deletes its managed domain list, asynchronously.
	if v, ok := d.GetOk("firewall_rule_type.0.auto_allowlist.0.auto_allowlist_firewall_domain_list_id"); ok {
		if _, err := waitAutoAllowlistFirewallDomainListDeleted(ctx, conn, v.(string), d.Timeout(schema.TimeoutDelete)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Route53 Resolver Firewall Rule (%s) managed domain list (%s) delete: %s", d.Id(), v.(string), err)
		}
	}

	return diags
}

func findFirewallRuleByTwoPartKey(ctx context.Context, conn *route53resolver.Client, firewallRuleGroupID, ruleIdentifier string) (*awstypes.FirewallRule, error) {
	input := route53resolver.ListFirewallRulesInput{
		FirewallRuleGroupId: aws.String(firewallRuleGroupID),
	}
	output, err := findFirewallRules(ctx, conn, &input, func(v *awstypes.FirewallRule) bool {
		// Match standard rules by firewall_domain_list_id
		if aws.ToString(v.FirewallDomainListId) == ruleIdentifier {
			return true
		}
		// Match advanced rules by firewall_threat_protection_id
		if aws.ToString(v.FirewallThreatProtectionId) == ruleIdentifier {
			return true
		}
		return false
	})

	if err != nil {
		return nil, err
	}

	return tfresource.AssertSingleValueResult(output)
}

func findFirewallRules(ctx context.Context, conn *route53resolver.Client, input *route53resolver.ListFirewallRulesInput, f tfslices.Predicate[*awstypes.FirewallRule]) ([]awstypes.FirewallRule, error) {
	var output []awstypes.FirewallRule

	pages := route53resolver.NewListFirewallRulesPaginator(conn, input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if errs.IsA[*awstypes.ResourceNotFoundException](err) {
			return nil, &retry.NotFoundError{
				LastError: err,
			}
		}

		if err != nil {
			return nil, err
		}

		for _, v := range page.FirewallRules {
			if f(&v) {
				output = append(output, v)
			}
		}
	}

	return output, nil
}

// The SDK models FirewallRule.Status as a plain string.
const (
	firewallRuleStatusComplete       = "COMPLETE"
	firewallRuleStatusCreating       = "CREATING"
	firewallRuleStatusCreationFailed = "CREATION_FAILED"
)

func statusFirewallRule(conn *route53resolver.Client, firewallRuleGroupID, ruleIdentifier string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findFirewallRuleByTwoPartKey(ctx, conn, firewallRuleGroupID, ruleIdentifier)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, aws.ToString(output.Status), nil
	}
}

func waitFirewallRuleCreated(ctx context.Context, conn *route53resolver.Client, firewallRuleGroupID, ruleIdentifier string, timeout time.Duration) (*awstypes.FirewallRule, error) {
	stateConf := &retry.StateChangeConf{
		Pending: []string{firewallRuleStatusCreating},
		Target:  []string{firewallRuleStatusComplete},
		Refresh: statusFirewallRule(conn, firewallRuleGroupID, ruleIdentifier),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.FirewallRule); ok {
		if aws.ToString(output.Status) == firewallRuleStatusCreationFailed && aws.ToString(output.StatusMessage) != "" {
			retry.SetLastError(err, errors.New(aws.ToString(output.StatusMessage)))
		}

		return output, err
	}

	return nil, err
}

// waitAutoAllowlistFirewallDomainListDeleted waits for the managed domain list of a deleted
// AutoAllowlist rule to disappear. The list can still report its previous status for a few
// seconds after the rule is deleted, so every status is pending.
func waitAutoAllowlistFirewallDomainListDeleted(ctx context.Context, conn *route53resolver.Client, id string, timeout time.Duration) (*awstypes.FirewallDomainList, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Values[awstypes.FirewallDomainListStatus](),
		Target:  []string{},
		Refresh: statusFirewallDomainList(conn, id),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.FirewallDomainList); ok {
		return output, err
	}

	return nil, err
}

const firewallRuleIDSeparator = ":"

func firewallRuleCreateResourceID(firewallRuleGroupID, firewallDomainListID string) string {
	parts := []string{firewallRuleGroupID, firewallDomainListID}
	id := strings.Join(parts, firewallRuleIDSeparator)

	return id
}

func firewallRuleParseResourceID(id string) (string, string, error) {
	parts := strings.SplitN(id, firewallRuleIDSeparator, 2)

	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("unexpected format for ID (%[1]s), expected firewall_rule_group_id%[2]srule_identifier", id, firewallRuleIDSeparator)
	}

	return parts[0], parts[1], nil
}

var firewallRuleCustomizeDiff = customdiff.All(
	func(ctx context.Context, d *schema.ResourceDiff, meta any) error {
		// Use GetRawConfig to check if attributes are set in the configuration,
		// regardless of whether their values are known yet (e.g., references to other resources)
		rawConfig := d.GetRawConfig()
		domainListVal := rawConfig.GetAttr("firewall_domain_list_id")
		threatProtectionVal := rawConfig.GetAttr("dns_threat_protection")
		confidenceThresholdVal := rawConfig.GetAttr("confidence_threshold")
		ruleTypeVal := rawConfig.GetAttr("firewall_rule_type")

		hasDomainList := !domainListVal.IsNull()
		hasThreatProtection := !threatProtectionVal.IsNull()
		hasConfidenceThreshold := !confidenceThresholdVal.IsNull()
		// An omitted block is an empty list, not null. A dynamic block may be unknown.
		hasRuleType := !ruleTypeVal.IsNull() && (!ruleTypeVal.IsKnown() || ruleTypeVal.LengthInt() > 0)

		if hasRuleType {
			return validateAutoAllowlistFirewallRuleConfig(d)
		}

		// Must have either firewall_domain_list_id OR (dns_threat_protection AND confidence_threshold)
		if !hasDomainList && !hasThreatProtection {
			return fmt.Errorf("one of firewall_domain_list_id, dns_threat_protection or firewall_rule_type must be specified")
		}

		// For advanced rules, both dns_threat_protection and confidence_threshold are required
		if hasThreatProtection && !hasConfidenceThreshold {
			return fmt.Errorf("confidence_threshold is required when dns_threat_protection is specified")
		}

		if hasConfidenceThreshold && !hasThreatProtection {
			return fmt.Errorf("dns_threat_protection is required when confidence_threshold is specified")
		}

		return nil
	},
)

// validateAutoAllowlistFirewallRuleConfig rejects the arguments that the API refuses on an
// AutoAllowlist rule, so that the error surfaces at plan time instead of after a failed create.
// firewall_domain_redirection_action has a schema default, so only the raw configuration
// tells whether the practitioner set it.
func validateAutoAllowlistFirewallRuleConfig(d *schema.ResourceDiff) error {
	rawConfig := d.GetRawConfig()

	var conflicts []string
	for _, k := range []string{
		"block_override_dns_type",
		"block_override_domain",
		"block_override_ttl",
		"block_response",
		"confidence_threshold",
		"dns_threat_protection",
		"firewall_domain_list_id",
		"firewall_domain_redirection_action",
		"q_type",
	} {
		if !rawConfig.GetAttr(k).IsNull() {
			conflicts = append(conflicts, k)
		}
	}

	if len(conflicts) > 0 {
		return fmt.Errorf("%s cannot be specified with firewall_rule_type.auto_allowlist", strings.Join(conflicts, ", "))
	}

	if v := rawConfig.GetAttr(names.AttrAction); v.IsKnown() && !v.IsNull() {
		if action := awstypes.Action(v.AsString()); action != awstypes.ActionAllow {
			return fmt.Errorf("action must be %s with firewall_rule_type.auto_allowlist, got %s", awstypes.ActionAllow, action)
		}
	}

	return nil
}

func expandFirewallRuleType(tfMap map[string]any) *awstypes.FirewallRuleType {
	apiObject := &awstypes.FirewallRuleType{}

	if v, ok := tfMap["auto_allowlist"].([]any); ok && len(v) > 0 && v[0] != nil {
		apiObject.AutoAllowlist = expandAutoAllowlistConfig(v[0].(map[string]any))
	}

	return apiObject
}

func expandAutoAllowlistConfig(tfMap map[string]any) *awstypes.AutoAllowlistConfig {
	apiObject := &awstypes.AutoAllowlistConfig{
		InitialDataTimeframeHours: aws.Int32(int32(tfMap["initial_data_timeframe_hours"].(int))),
	}

	if v, ok := tfMap["import_from_firewall_domain_list_id"].(string); ok && v != "" {
		apiObject.ImportFromFirewallDomainListId = aws.String(v)
	}

	return apiObject
}

// flattenFirewallRuleType only handles the AutoAllowlist member. The API may also return the
// other rule-type members for rules that this resource configures through top-level arguments.
func flattenFirewallRuleType(apiObject *awstypes.FirewallRuleType) []any {
	if apiObject == nil || apiObject.AutoAllowlist == nil {
		return nil
	}

	autoAllowlist := apiObject.AutoAllowlist
	tfMap := map[string]any{
		"auto_allowlist_firewall_domain_list_id": aws.ToString(autoAllowlist.AutoAllowlistFirewallDomainListId),
		"import_from_firewall_domain_list_id":    aws.ToString(autoAllowlist.ImportFromFirewallDomainListId),
		"initial_data_timeframe_hours":           aws.ToInt32(autoAllowlist.InitialDataTimeframeHours),
	}

	return []any{
		map[string]any{
			"auto_allowlist": []any{tfMap},
		},
	}
}
