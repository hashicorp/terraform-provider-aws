// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package wafv2

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/YakDriver/regexache"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/wafv2"
	awstypes "github.com/aws/aws-sdk-go-v2/service/wafv2/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	sdkid "github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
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
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_wafv2_web_acl", name="Web ACL")
// @Tags(identifierAttribute="arn")
func resourceWebACL() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceWebACLCreate,
		ReadWithoutTimeout:   resourceWebACLRead,
		UpdateWithoutTimeout: resourceWebACLUpdate,
		DeleteWithoutTimeout: resourceWebACLDelete,

		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
				idParts := strings.Split(d.Id(), "/")
				if len(idParts) != 3 || idParts[0] == "" || idParts[1] == "" || idParts[2] == "" {
					return nil, fmt.Errorf("Unexpected format of ID (%q), expected ID/NAME/SCOPE", d.Id())
				}
				id := idParts[0]
				name := idParts[1]
				scope := idParts[2]
				d.SetId(id)
				d.Set(names.AttrName, name)
				d.Set(names.AttrScope, scope)
				return []*schema.ResourceData{d}, nil
			},
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"application_integration_url": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"association_config": associationConfigSchema(),
				"capacity": {
					Type:     schema.TypeInt,
					Computed: true,
				},
				"captcha_config":       outerCaptchaConfigSchema(),
				"challenge_config":     outerChallengeConfigSchema(),
				"custom_response_body": customResponseBodySchema(),
				"data_protection_config": {
					Type:     schema.TypeList,
					Optional: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"data_protection": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 26,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										names.AttrAction: {
											Type:             schema.TypeString,
											Required:         true,
											ValidateDiagFunc: enum.Validate[awstypes.DataProtectionAction](),
										},
										"exclude_rate_based_details": {
											Type:     schema.TypeBool,
											Optional: true,
										},
										"exclude_rule_match_details": {
											Type:     schema.TypeBool,
											Optional: true,
										},
										names.AttrField: {
											Type:     schema.TypeList,
											Required: true,
											MaxItems: 1,
											Elem: &schema.Resource{
												Schema: map[string]*schema.Schema{
													"field_keys": {
														Type:     schema.TypeList,
														Optional: true,
														MaxItems: 100,
														Elem: &schema.Schema{
															Type: schema.TypeString,
															ValidateFunc: validation.All(
																validation.StringLenBetween(1, 64),
																lazyvalidation.StringMatch(`^.*\S.*$`, ""),
															),
														},
													},
													"field_type": {
														Type:             schema.TypeString,
														Required:         true,
														ValidateDiagFunc: enum.Validate[awstypes.FieldToProtectType](),
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
				names.AttrDefaultAction: {
					Type:     schema.TypeList,
					Required: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"allow": allowConfigSchema(),
							"block": blockConfigSchema(),
						},
					},
				},
				names.AttrDescription: {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(1, 256),
				},
				"lock_token": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"monetization_config": monetizationConfigSchema(),
				names.AttrName: {
					Type:          schema.TypeString,
					Optional:      true,
					Computed:      true,
					ForceNew:      true,
					ConflictsWith: []string{names.AttrNamePrefix},
					ValidateFunc: validation.All(
						validation.StringLenBetween(1, 128),
						lazyvalidation.StringMatch(`^[0-9A-Za-z_-]+$`, "must contain only alphanumeric hyphen and underscore characters"),
					),
				},
				names.AttrNamePrefix: {
					Type:          schema.TypeString,
					Optional:      true,
					Computed:      true,
					ForceNew:      true,
					ConflictsWith: []string{names.AttrName},
					ValidateFunc: validation.All(
						validation.StringLenBetween(1, 128-sdkid.UniqueIDSuffixLength),
						lazyvalidation.StringMatch(`^[0-9A-Za-z_-]+$`, "must contain only alphanumeric hyphen and underscore characters"),
					),
				},
				"rule_json": {
					Type:             schema.TypeString,
					Optional:         true,
					ConflictsWith:    []string{names.AttrRule},
					ValidateFunc:     validation.StringIsJSON,
					DiffSuppressFunc: verify.SuppressEquivalentJSONDiffs,
					StateFunc: func(v any) string {
						json, _ := structure.NormalizeJsonString(v)
						return json
					},
				},
				names.AttrRule: {
					Type:          schema.TypeSet,
					Optional:      true,
					ConflictsWith: []string{"rule_json"},
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrAction: {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"allow":     allowConfigSchema(),
										"block":     blockConfigSchema(),
										"captcha":   captchaConfigSchema(),
										"challenge": challengeConfigSchema(),
										"count":     countConfigSchema(),
										"monetize":  monetizeConfigSchema(),
									},
								},
							},
							"captcha_config":   outerCaptchaConfigSchema(),
							"challenge_config": outerChallengeConfigSchema(),
							names.AttrName: {
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringLenBetween(1, 128),
							},
							"override_action": {
								Type:     schema.TypeList,
								Optional: true,
								MaxItems: 1,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"count": emptySchema(),
										"none":  emptySchema(),
									},
								},
							},
							names.AttrPriority: {
								Type:     schema.TypeInt,
								Required: true,
							},
							"rule_label":        ruleLabelsSchema(),
							"statement":         webACLRootStatementSchema(ruleStatementSchemaLevel),
							"visibility_config": visibilityConfigSchema(),
						},
					},
				},
				names.AttrScope: {
					Type:             schema.TypeString,
					Required:         true,
					ForceNew:         true,
					ValidateDiagFunc: enum.Validate[awstypes.Scope](),
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				"token_domains": {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Schema{
						Type: schema.TypeString,
						ValidateFunc: validation.All(
							validation.StringLenBetween(1, 253),
							lazyvalidation.StringMatch(`^[\w\.\-/]+$`, "must contain only alphanumeric, hyphen, dot, underscore and forward-slash characters"),
						),
					},
				},
				"visibility_config": visibilityConfigSchema(),
			}
		},
	}
}

func resourceWebACLCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).WAFV2Client(ctx)

	name := create.Name(ctx, d.Get(names.AttrName).(string), d.Get(names.AttrNamePrefix).(string))
	input := &wafv2.CreateWebACLInput{
		AssociationConfig: expandAssociationConfig(d.Get("association_config").([]any)),
		CaptchaConfig:     expandCaptchaConfig(d.Get("captcha_config").([]any)),
		ChallengeConfig:   expandChallengeConfig(d.Get("challenge_config").([]any)),
		DefaultAction:     expandDefaultAction(d.Get(names.AttrDefaultAction).([]any)),
		Name:              aws.String(name),
		Scope:             awstypes.Scope(d.Get(names.AttrScope).(string)),
		Tags:              getTagsIn(ctx),
		VisibilityConfig:  expandVisibilityConfig(d.Get("visibility_config").([]any)),
	}

	if v, ok := d.GetOk(names.AttrRule); ok {
		input.Rules = expandWebACLRules(v.(*schema.Set).List())
	}

	if v, ok := d.GetOk("rule_json"); ok {
		rules, err := expandWebACLRulesJSON(v.(string))
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "setting rule: %s", err)
		}
		input.Rules = rules
	}

	if v, ok := d.GetOk("custom_response_body"); ok && v.(*schema.Set).Len() > 0 {
		input.CustomResponseBodies = expandCustomResponseBodies(v.(*schema.Set).List())
	}

	if v, ok := d.GetOk("data_protection_config"); ok && len(v.([]any)) > 0 {
		input.DataProtectionConfig = expandDataProtectionConfig(v.([]any))
	}

	if v, ok := d.GetOk(names.AttrDescription); ok {
		input.Description = aws.String(v.(string))
	}

	if v, ok := d.GetOk("monetization_config"); ok && len(v.([]any)) > 0 {
		input.MonetizationConfig = expandMonetizationConfig(v.([]any))
	}

	if v, ok := d.GetOk("token_domains"); ok && v.(*schema.Set).Len() > 0 {
		input.TokenDomains = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	const (
		timeout = 5 * time.Minute
	)
	outputRaw, err := tfresource.RetryWhenIsA[any, *awstypes.WAFUnavailableEntityException](ctx, timeout, func(ctx context.Context) (any, error) {
		return conn.CreateWebACL(ctx, input)
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating WAFv2 WebACL (%s): %s", name, err)
	}

	output := outputRaw.(*wafv2.CreateWebACLOutput)

	d.SetId(aws.ToString(output.Summary.Id))
	d.Set(names.AttrName, name) // Required in Read.

	return append(diags, resourceWebACLRead(ctx, d, meta)...)
}

func resourceWebACLRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).WAFV2Client(ctx)

	output, err := findWebACLByThreePartKey(ctx, conn, d.Id(), d.Get(names.AttrName).(string), d.Get(names.AttrScope).(string))

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] WAFv2 WebACL (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading WAFv2 WebACL (%s): %s", d.Id(), err)
	}

	webACL := output.WebACL
	d.Set("application_integration_url", output.ApplicationIntegrationURL)
	d.Set(names.AttrARN, webACL.ARN)
	if err := d.Set("association_config", flattenAssociationConfig(webACL.AssociationConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting association_config: %s", err)
	}
	d.Set("capacity", webACL.Capacity)
	if err := d.Set("captcha_config", flattenCaptchaConfig(webACL.CaptchaConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting captcha_config: %s", err)
	}
	if err := d.Set("challenge_config", flattenChallengeConfig(webACL.ChallengeConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting challenge_config: %s", err)
	}
	if err := d.Set("custom_response_body", flattenCustomResponseBodies(webACL.CustomResponseBodies)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting custom_response_body: %s", err)
	}
	if err := d.Set("data_protection_config", flattenDataProtectionConfig(webACL.DataProtectionConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting data_protection_config: %s", err)
	}
	if err := d.Set(names.AttrDefaultAction, flattenDefaultAction(webACL.DefaultAction)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting default_action: %s", err)
	}
	d.Set(names.AttrDescription, webACL.Description)
	d.Set("lock_token", output.LockToken)
	if err := d.Set("monetization_config", flattenMonetizationConfig(webACL.MonetizationConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting monetization_config: %s", err)
	}
	d.Set(names.AttrName, webACL.Name)
	d.Set(names.AttrNamePrefix, create.NamePrefixFromName(aws.ToString(webACL.Name)))
	if _, ok := d.GetOk("rule_json"); !ok {
		rules := filterWebACLRules(webACL.Rules, expandWebACLRules(d.Get(names.AttrRule).(*schema.Set).List()))
		if err := d.Set(names.AttrRule, flattenWebACLRules(rules)); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting rule: %s", err)
		}
	} else {
		d.Set("rule_json", d.Get("rule_json"))
		d.Set(names.AttrRule, nil)
	}
	d.Set("token_domains", webACL.TokenDomains)
	if err := d.Set("visibility_config", flattenVisibilityConfig(webACL.VisibilityConfig)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting visibility_config: %s", err)
	}

	return diags
}

func resourceWebACLUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).WAFV2Client(ctx)

	// https://github.com/hashicorp/terraform-provider-aws/pull/42740.
	// if d.HasChangesExcept(names.AttrTags, names.AttrTagsAll) {
	if d.HasChanges(
		"association_config",
		"captcha_config",
		"challenge_config",
		"custom_response_body",
		"data_protection_config",
		names.AttrDefaultAction,
		names.AttrDescription,
		"monetization_config",
		"rule_json",
		names.AttrRule,
		"token_domains",
		"visibility_config",
	) {
		aclName := d.Get(names.AttrName).(string)
		aclScope := d.Get(names.AttrScope).(string)
		aclLockToken := d.Get("lock_token").(string)
		// Find the rules that Shield Advanced automatic application layer DDoS mitigation added, if any, and add them
		// to the set of rules to update so that the provider will not remove them when changes are applied to the WebACL.
		var rules []awstypes.Rule

		if v, ok := d.GetOk("rule_json"); ok {
			var err error
			rules, err = expandWebACLRulesJSON(v.(string))
			if err != nil {
				return sdkdiag.AppendErrorf(diags, "expanding WAFv2 WebACL JSON rule (%s): %s", d.Id(), err)
			}
		} else {
			rules = expandWebACLRules(d.Get(names.AttrRule).(*schema.Set).List())
		}

		output, err := findWebACLByThreePartKey(ctx, conn, d.Id(), aclName, aclScope)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading WAFv2 WebACL (%s): %s", d.Id(), err)
		}

		rules = appendShieldRules(rules, output.WebACL.Rules)

		input := &wafv2.UpdateWebACLInput{
			AssociationConfig:    expandAssociationConfig(d.Get("association_config").([]any)),
			CaptchaConfig:        expandCaptchaConfig(d.Get("captcha_config").([]any)),
			ChallengeConfig:      expandChallengeConfig(d.Get("challenge_config").([]any)),
			DataProtectionConfig: expandDataProtectionConfig(d.Get("data_protection_config").([]any)),
			DefaultAction:        expandDefaultAction(d.Get(names.AttrDefaultAction).([]any)),
			Id:                   aws.String(d.Id()),
			LockToken:            aws.String(aclLockToken),
			MonetizationConfig:   expandMonetizationConfig(d.Get("monetization_config").([]any)),
			Name:                 aws.String(aclName),
			Rules:                rules,
			Scope:                awstypes.Scope(aclScope),
			VisibilityConfig:     expandVisibilityConfig(d.Get("visibility_config").([]any)),
		}

		if v, ok := d.GetOk("custom_response_body"); ok && v.(*schema.Set).Len() > 0 {
			input.CustomResponseBodies = expandCustomResponseBodies(v.(*schema.Set).List())
		}

		if v, ok := d.GetOk(names.AttrDescription); ok {
			input.Description = aws.String(v.(string))
		}

		if v, ok := d.GetOk("token_domains"); ok {
			input.TokenDomains = flex.ExpandStringValueSet(v.(*schema.Set))
		}

		const (
			timeout = 5 * time.Minute
		)
		_, err = tfresource.RetryWhenIsA[any, *awstypes.WAFUnavailableEntityException](ctx, timeout, func(ctx context.Context) (any, error) {
			return conn.UpdateWebACL(ctx, input)
		})

		if errs.IsA[*awstypes.WAFOptimisticLockException](err) {
			var output *wafv2.GetWebACLOutput
			output, err = findWebACLByThreePartKey(ctx, conn, d.Id(), aclName, aclScope)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "reading WAFv2 WebACL (%s): %s", d.Id(), err)
			}

			if newLockToken := aws.ToString(output.LockToken); newLockToken != aclLockToken {
				// Retrieved a new lock token, retry due to other processes modifying the web ACL
				// concurrently (See: https://docs.aws.amazon.com/sdk-for-go/api/service/shield/#Shield.EnableApplicationLayerAutomaticResponse)
				input.LockToken = aws.String(newLockToken)

				// Rules may be managed separately from this resource.
				//
				// When no rule changes are planned send the most current rule set instead of
				// the originally planned values from state, which may now be stale.
				if !d.HasChanges(names.AttrRule, "rule_json") {
					input.Rules = output.WebACL.Rules
				}

				_, err = tfresource.RetryWhenIsOneOf2[any, *awstypes.WAFAssociatedItemException, *awstypes.WAFUnavailableEntityException](ctx, timeout, func(ctx context.Context) (any, error) {
					return conn.UpdateWebACL(ctx, input)
				})

				if errs.IsA[*awstypes.WAFOptimisticLockException](err) {
					return sdkdiag.AppendErrorf(diags, "updating WAFv2 WebACL (%s), resource has changed since last refresh please run a new plan before applying again: %s", d.Id(), err)
				}
			}
		}

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating WAFv2 WebACL (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceWebACLRead(ctx, d, meta)...)
}

func resourceWebACLDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).WAFV2Client(ctx)

	aclName := d.Get(names.AttrName).(string)
	aclScope := d.Get(names.AttrScope).(string)
	aclLockToken := d.Get("lock_token").(string)
	input := &wafv2.DeleteWebACLInput{
		Id:        aws.String(d.Id()),
		LockToken: aws.String(aclLockToken),
		Name:      aws.String(aclName),
		Scope:     awstypes.Scope(aclScope),
	}

	log.Printf("[INFO] Deleting WAFv2 WebACL: %s", d.Id())
	const (
		timeout = 5 * time.Minute
	)
	_, err := tfresource.RetryWhenIsOneOf2[any, *awstypes.WAFAssociatedItemException, *awstypes.WAFUnavailableEntityException](ctx, timeout, func(ctx context.Context) (any, error) {
		return conn.DeleteWebACL(ctx, input)
	})

	if errs.IsA[*awstypes.WAFOptimisticLockException](err) {
		var output *wafv2.GetWebACLOutput
		output, err = findWebACLByThreePartKey(ctx, conn, d.Id(), aclName, aclScope)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading WAFv2 WebACL (%s): %s", d.Id(), err)
		}

		if newLockToken := aws.ToString(output.LockToken); newLockToken != aclLockToken {
			// Retrieved a new lock token, retry due to other processes modifying the web acl out of band (See: https://docs.aws.amazon.com/sdk-for-go/api/service/shield/#Shield.EnableApplicationLayerAutomaticResponse)
			input.LockToken = aws.String(newLockToken)
			_, err = tfresource.RetryWhenIsOneOf2[any, *awstypes.WAFAssociatedItemException, *awstypes.WAFUnavailableEntityException](ctx, timeout, func(ctx context.Context) (any, error) {
				return conn.DeleteWebACL(ctx, input)
			})

			if errs.IsA[*awstypes.WAFOptimisticLockException](err) {
				return sdkdiag.AppendErrorf(diags, "deleting WAFv2 WebACL (%s), resource has changed since last refresh please run a new plan before applying again: %s", d.Id(), err)
			}
		}
	}

	if errs.IsA[*awstypes.WAFNonexistentItemException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting WAFv2 WebACL (%s): %s", d.Id(), err)
	}

	return diags
}

func findWebACL(ctx context.Context, conn *wafv2.Client, input *wafv2.GetWebACLInput) (*wafv2.GetWebACLOutput, error) {
	output, err := conn.GetWebACL(ctx, input)

	if errs.IsA[*awstypes.WAFNonexistentItemException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.WebACL == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func findWebACLByThreePartKey(ctx context.Context, conn *wafv2.Client, id, name, scope string) (*wafv2.GetWebACLOutput, error) {
	input := wafv2.GetWebACLInput{
		Id:    aws.String(id),
		Name:  aws.String(name),
		Scope: awstypes.Scope(scope),
	}

	return findWebACL(ctx, conn, &input)
}

// Shield Advanced automatic application layer DDoS mitigation can add an AWSManagedRulesAntiDDoSRuleSet managed
// rule group rule to a protected web ACL, in addition to the ShieldMitigationRuleGroup_* rule. Its priority is not
// fixed, so it is identified by name and statement on a web ACL that has the ShieldMitigationRuleGroup_* rule.
// See https://github.com/hashicorp/terraform-provider-aws/issues/50754.
const (
	shieldAntiDDoSRuleName = "AWSManagedRulesAntiDDoSRuleSet"

	shieldMitigationRuleNamePattern = `^ShieldMitigationRuleGroup_\d{12}_[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}_.*`
)

// filterWebACLRules removes the AWS-added Shield Advanced auto mitigation rules here
// so that the provider will not report diff and/or attempt to remove the rules as they are
// owned and managed by AWS. A rule that the configuration declares by name is kept.
// See https://github.com/hashicorp/terraform-provider-aws/issues/22869
// See https://docs.aws.amazon.com/waf/latest/developerguide/ddos-automatic-app-layer-response-rg.html
func filterWebACLRules(rules, configRules []awstypes.Rule) []awstypes.Rule {
	shieldRules := findShieldRule(rules)
	if len(shieldRules) == 0 {
		return rules
	}

	var fr []awstypes.Rule
	for _, r := range rules {
		name := aws.ToString(r.Name)
		if containsRuleName(shieldRules, name) && !containsRuleName(configRules, name) {
			continue
		}
		fr = append(fr, r)
	}
	return fr
}

// appendShieldRules adds the AWS-added Shield Advanced auto mitigation rules in remoteRules
// that rules does not already declare by name.
func appendShieldRules(rules, remoteRules []awstypes.Rule) []awstypes.Rule {
	for _, sr := range findShieldRule(remoteRules) {
		if !containsRuleName(rules, aws.ToString(sr.Name)) {
			rules = append(rules, sr)
		}
	}
	return rules
}

// findShieldRule returns the rules that Shield Advanced automatic application layer DDoS mitigation added to a
// web ACL: the ShieldMitigationRuleGroup_* rule group reference and, on a web ACL that has it, the
// AWSManagedRulesAntiDDoSRuleSet managed rule group rule.
func findShieldRule(rules []awstypes.Rule) []awstypes.Rule {
	if !slices.ContainsFunc(rules, isShieldMitigationRule) {
		return nil
	}

	var sr []awstypes.Rule
	for _, r := range rules {
		if isShieldMitigationRule(r) || isShieldAntiDDoSRule(r) {
			sr = append(sr, r)
		}
	}
	return sr
}

// isShieldMitigationRule reports whether r is the ShieldMitigationRuleGroup_* rule group reference.
func isShieldMitigationRule(r awstypes.Rule) bool {
	return regexache.MustCompile(shieldMitigationRuleNamePattern).MatchString(aws.ToString(r.Name))
}

// isShieldAntiDDoSRule reports whether r has the name and statement of the AWSManagedRulesAntiDDoSRuleSet rule
// that Shield adds, at any priority.
func isShieldAntiDDoSRule(r awstypes.Rule) bool {
	if aws.ToString(r.Name) != shieldAntiDDoSRuleName || r.Statement == nil {
		return false
	}

	mrgs := r.Statement.ManagedRuleGroupStatement

	return mrgs != nil && aws.ToString(mrgs.VendorName) == "AWS" && aws.ToString(mrgs.Name) == shieldAntiDDoSRuleName
}

func containsRuleName(rules []awstypes.Rule, name string) bool {
	return slices.ContainsFunc(rules, func(r awstypes.Rule) bool {
		return aws.ToString(r.Name) == name
	})
}
