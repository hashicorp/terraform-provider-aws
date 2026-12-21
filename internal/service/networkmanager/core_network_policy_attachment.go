// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package networkmanager

import (
	"context"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_networkmanager_core_network_policy_attachment", name="Core Network Policy Attachment")
func resourceCoreNetworkPolicyAttachment() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceCoreNetworkPolicyAttachmentCreate,
		ReadWithoutTimeout:   resourceCoreNetworkPolicyAttachmentRead,
		UpdateWithoutTimeout: resourceCoreNetworkPolicyAttachmentUpdate,
		DeleteWithoutTimeout: schema.NoopContext,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		CustomizeDiff: resourceCoreNetworkPolicyAttachmentCustomizeDiff,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"core_network_id": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
					ValidateFunc: validation.All(
						validation.StringLenBetween(0, 50),
						lazyvalidation.StringMatch(`^core-network-([0-9a-f]{8,17})$`, "must be a valid Core Network ID"),
					),
				},
				"execute_change_set": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  true,
				},
				"policy_document": {
					Type:     schema.TypeString,
					Required: true,
					ValidateFunc: validation.All(
						validation.StringLenBetween(0, 10000000),
						validation.StringIsJSON,
					),
					DiffSuppressFunc: verify.SuppressEquivalentJSONDiffs,
					StateFunc: func(v any) string {
						json, _ := structure.NormalizeJsonString(v)
						return json
					},
				},
				"policy_version_id": {
					Type:     schema.TypeInt,
					Computed: true,
				},
				names.AttrState: {
					Type:     schema.TypeString,
					Computed: true,
				},
			}
		},
	}
}

func resourceCoreNetworkPolicyAttachmentCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	d.SetId(d.Get("core_network_id").(string))

	return resourceCoreNetworkPolicyAttachmentUpdate(ctx, d, meta)
}

func resourceCoreNetworkPolicyAttachmentRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).NetworkManagerClient(ctx)

	coreNetwork, err := findCoreNetworkByID(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Network Manager Core Network %s not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading Network Manager Core Network (%s): %s", d.Id(), err)
	}

	// On refresh and import there is no configuration. State written before execute_change_set existed,
	// and imported state, have no value for it: both mean true, the behavior before the argument was added.
	if rawState := d.GetRawState(); d.GetRawConfig().IsNull() && (rawState.IsNull() || rawState.GetAttr("execute_change_set").IsNull()) {
		d.Set("execute_change_set", true)
	}

	d.Set("core_network_id", coreNetwork.CoreNetworkId)
	d.Set(names.AttrState, coreNetwork.State)

	// Without an alias or a version, the API returns the LIVE policy. A policy put without being executed is LATEST but not yet LIVE.
	var coreNetworkPolicy *awstypes.CoreNetworkPolicy
	if d.Get("execute_change_set").(bool) {
		coreNetworkPolicy, err = findCoreNetworkPolicyByTwoPartKey(ctx, conn, d.Id(), latestPolicyVersionID)
	} else {
		coreNetworkPolicy, err = findCoreNetworkPolicyByAlias(ctx, conn, d.Id(), awstypes.CoreNetworkPolicyAliasLatest)
	}
	switch {
	case retry.NotFound(err):
		d.Set("policy_document", nil)
		d.Set("policy_version_id", nil)
	case err != nil:
		return sdkdiag.AppendErrorf(diags, "reading Network Manager Core Network (%s) policy: %s", d.Id(), err)
	default:
		encodedPolicyDocument, err := structure.NormalizeJsonString(aws.ToString(coreNetworkPolicy.PolicyDocument))
		if err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}
		d.Set("policy_document", encodedPolicyDocument)
		d.Set("policy_version_id", coreNetworkPolicy.PolicyVersionId)
	}

	return diags
}

func resourceCoreNetworkPolicyAttachmentUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).NetworkManagerClient(ctx)
	execute := d.Get("execute_change_set").(bool)

	timeout := d.Timeout(schema.TimeoutUpdate)
	if d.IsNewResource() {
		timeout = d.Timeout(schema.TimeoutCreate)
	}

	var policyVersionID int32
	switch {
	case d.HasChange("policy_document"):
		v, err := putCoreNetworkPolicy(ctx, conn, d.Id(), d.Get("policy_document").(string), timeout)
		if err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}

		if execute {
			policyVersionID = v
		}
	case d.HasChange("execute_change_set") && execute:
		// Execute the policy version put while execute_change_set was false, unless it was executed since.
		v := int32(d.Get("policy_version_id").(int))
		policy, err := findCoreNetworkPolicyByTwoPartKey(ctx, conn, d.Id(), v)
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading Network Manager Core Network (%s) policy version (%d): %s", d.Id(), v, err)
		}

		switch policy.ChangeSetState {
		case awstypes.ChangeSetStateReadyToExecute:
			policyVersionID = v
		case awstypes.ChangeSetStateExecutionSucceeded:
		default:
			return sdkdiag.AppendErrorf(diags, "executing Network Manager Core Network (%s) policy version (%d): change set state is %s", d.Id(), v, policy.ChangeSetState)
		}
	}

	if policyVersionID != 0 {
		if err := executeCoreNetworkChangeSet(ctx, conn, d.Id(), policyVersionID); err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}

		if _, err := waitCoreNetworkUpdated(ctx, conn, d.Id(), timeout); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Network Manager Core Network (%s) update: %s", d.Id(), err)
		}
	}

	return append(diags, resourceCoreNetworkPolicyAttachmentRead(ctx, d, meta)...)
}

func resourceCoreNetworkPolicyAttachmentCustomizeDiff(ctx context.Context, d *schema.ResourceDiff, meta any) error {
	// A new policy document is put as a new policy version.
	// HasChange compares the raw configuration with the normalized state, so compare the JSON as the diff suppression does.
	if !d.NewValueKnown("policy_document") {
		return d.SetNewComputed("policy_version_id")
	}
	if o, n := d.GetChange("policy_document"); !verify.JSONStringsEqual(o.(string), n.(string)) {
		return d.SetNewComputed("policy_version_id")
	}

	return nil
}
