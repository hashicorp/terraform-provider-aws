// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package networkmanager

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmanager"
	awstypes "github.com/aws/aws-sdk-go-v2/service/networkmanager/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	// CoreNetwork is in PENDING state before AVAILABLE. No value for PENDING at the moment.
	coreNetworkStatePending = "PENDING"
	// Minimum valid policy version id is 1
	minimumValidPolicyVersionID = 1
	// Using the following in the FindCoreNetworkPolicyByID function will default to get the latest policy version
	latestPolicyVersionID = -1
)

// @SDKResource("aws_networkmanager_core_network", name="Core Network")
// @Tags(identifierAttribute="arn")
// @Testing(skipEmptyTags=true)
// @Testing(generator=false)
// @Testing(importIgnore="create_base_policy")
func resourceCoreNetwork() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceCoreNetworkCreate,
		ReadWithoutTimeout:   resourceCoreNetworkRead,
		UpdateWithoutTimeout: resourceCoreNetworkUpdate,
		DeleteWithoutTimeout: resourceCoreNetworkDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		CustomizeDiff: resourceCoreNetworkCustomizeDiff,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(30 * time.Minute),
			Update: schema.DefaultTimeout(30 * time.Minute),
			Delete: schema.DefaultTimeout(30 * time.Minute),
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"base_policy_document": {
					Type:     schema.TypeString,
					Optional: true,
					ValidateFunc: validation.All(
						validation.StringLenBetween(0, 10000000),
						validation.StringIsJSON,
					),
					DiffSuppressFunc: verify.SuppressEquivalentJSONDiffs,
					StateFunc: func(v any) string {
						json, _ := structure.NormalizeJsonString(v)
						return json
					},
					ConflictsWith: []string{"base_policy_regions", "policy_document"},
				},
				"base_policy_regions": {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: verify.ValidRegionName,
					},
					ConflictsWith: []string{"base_policy_document", "policy_document"},
				},
				"create_base_policy": {
					Type:          schema.TypeBool,
					Optional:      true,
					Default:       false,
					ConflictsWith: []string{"policy_document"},
				},
				names.AttrCreatedAt: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrDescription: {
					Type:         schema.TypeString,
					Optional:     true,
					ValidateFunc: validation.StringLenBetween(0, 256),
				},
				"edges": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"asn": {
								Type:     schema.TypeInt,
								Computed: true,
							},
							"edge_location": {
								Type:     schema.TypeString,
								Computed: true,
							},
							"inside_cidr_blocks": {
								Type:     schema.TypeList,
								Computed: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
						},
					},
				},
				"execute_change_set": {
					Type:     schema.TypeBool,
					Optional: true,
					Default:  true,
				},
				"global_network_id": {
					Type:         schema.TypeString,
					Required:     true,
					ForceNew:     true,
					ValidateFunc: validation.StringLenBetween(0, 50),
				},
				"policy_document": {
					Type:     schema.TypeString,
					Optional: true,
					ValidateFunc: validation.All(
						validation.StringLenBetween(0, 10000000),
						validation.StringIsJSON,
					),
					DiffSuppressFunc: verify.SuppressEquivalentJSONDiffs,
					StateFunc: func(v any) string {
						json, _ := structure.NormalizeJsonString(v)
						return json
					},
					ConflictsWith: []string{"base_policy_document", "base_policy_regions", "create_base_policy"},
				},
				"policy_version_id": {
					Type:     schema.TypeInt,
					Computed: true,
				},
				"segments": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"edge_locations": {
								Type:     schema.TypeList,
								Computed: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
							names.AttrName: {
								Type:     schema.TypeString,
								Computed: true,
							},
							"shared_segments": {
								Type:     schema.TypeList,
								Computed: true,
								Elem:     &schema.Schema{Type: schema.TypeString},
							},
						},
					},
				},
				names.AttrState: {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
			}
		},
	}
}

func resourceCoreNetworkCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).NetworkManagerClient(ctx)

	globalNetworkID := d.Get("global_network_id").(string)
	input := networkmanager.CreateCoreNetworkInput{
		ClientToken:     aws.String(create.UniqueId(ctx)),
		GlobalNetworkId: aws.String(globalNetworkID),
		Tags:            getTagsIn(ctx),
	}

	if v, ok := d.GetOk(names.AttrDescription); ok {
		input.Description = aws.String(v.(string))
	}

	// The core network is created with this policy set to LIVE.
	if v, ok := d.GetOk("policy_document"); ok {
		input.PolicyDocument = aws.String(v.(string))
	}

	// A base policy is created and set to LIVE so that attachments and prefix list associations
	// can be created before the final policy, which references them, is applied.
	if _, ok := d.GetOk("create_base_policy"); ok {
		// Use base_policy_document if supplied. Otherwise, build one from the regions list.
		if v, ok := d.GetOk("base_policy_document"); ok {
			input.PolicyDocument = aws.String(v.(string))
		} else {
			// If user supplies regions, use them in the base policy. Otherwise use current region.
			regions := []any{meta.(*conns.AWSClient).Region(ctx)}
			if v, ok := d.GetOk("base_policy_regions"); ok && v.(*schema.Set).Len() > 0 {
				regions = v.(*schema.Set).List()
			}

			policyDocumentTarget, err := buildCoreNetworkBasePolicyDocument(regions)
			if err != nil {
				return sdkdiag.AppendErrorf(diags, "Formatting Core Network Base Policy: %s", err)
			}
			input.PolicyDocument = aws.String(policyDocumentTarget)
		}
	}

	output, err := conn.CreateCoreNetwork(ctx, &input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating Core Network: %s", err)
	}

	d.SetId(aws.ToString(output.CoreNetwork.CoreNetworkId))

	if _, err := waitCoreNetworkCreated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutCreate)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Network Manager Core Network (%s) create: %s", d.Id(), err)
	}

	return append(diags, resourceCoreNetworkRead(ctx, d, meta)...)
}

func resourceCoreNetworkRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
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

	d.Set(names.AttrARN, coreNetwork.CoreNetworkArn)
	if coreNetwork.CreatedAt != nil {
		d.Set(names.AttrCreatedAt, aws.ToTime(coreNetwork.CreatedAt).Format(time.RFC3339))
	} else {
		d.Set(names.AttrCreatedAt, nil)
	}
	d.Set(names.AttrDescription, coreNetwork.Description)
	if err := d.Set("edges", flattenCoreNetworkEdges(coreNetwork.Edges)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting edges: %s", err)
	}
	d.Set("global_network_id", coreNetwork.GlobalNetworkId)
	if err := d.Set("segments", flattenCoreNetworkSegments(coreNetwork.Segments)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting segments: %s", err)
	}
	d.Set(names.AttrState, coreNetwork.State)

	// On refresh and import there is no configuration. State written before execute_change_set existed,
	// and imported state, have no value for it: both mean true, the behavior before the argument was added.
	if rawState := d.GetRawState(); d.GetRawConfig().IsNull() && (rawState.IsNull() || rawState.GetAttr("execute_change_set").IsNull()) {
		d.Set("execute_change_set", true)
	}

	// policy_document is optional. The policy may instead be managed by the
	// aws_networkmanager_core_network_policy_attachment resource, so only refresh
	// policy_document when it is managed by this resource (i.e. already in state).
	if _, ok := d.GetOk("policy_document"); ok {
		coreNetworkPolicy, err := findCoreNetworkPolicyManaged(ctx, conn, d.Id(), d.Get("execute_change_set").(bool))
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
	} else {
		d.Set("policy_version_id", nil)
	}

	setTagsOut(ctx, coreNetwork.Tags)

	return diags
}

func resourceCoreNetworkUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).NetworkManagerClient(ctx)

	if d.HasChange(names.AttrDescription) {
		input := networkmanager.UpdateCoreNetworkInput{
			CoreNetworkId: aws.String(d.Id()),
			Description:   aws.String(d.Get(names.AttrDescription).(string)),
		}
		_, err := conn.UpdateCoreNetwork(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating Network Manager Core Network (%s): %s", d.Id(), err)
		}

		if _, err := waitCoreNetworkUpdated(ctx, conn, d.Id(), d.Timeout(schema.TimeoutUpdate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for Network Manager Core Network (%s) update: %s", d.Id(), err)
		}
	}

	// Removing policy_document stops managing the policy with this resource.
	// The current LIVE policy is left in place, as a core network cannot be left without a policy.
	if document, ok := d.GetOk("policy_document"); ok {
		execute := d.Get("execute_change_set").(bool)
		timeout := d.Timeout(schema.TimeoutUpdate)

		var policyVersionID int32
		switch {
		case d.HasChange("policy_document"):
			v, err := putCoreNetworkPolicy(ctx, conn, d.Id(), document.(string), timeout)
			if err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}

			if execute {
				policyVersionID = v
			}
		case d.HasChange("execute_change_set") && execute:
			// Execute the policy version put while execute_change_set was false, unless it was executed since.
			v, err := findCoreNetworkPolicyVersionToExecute(ctx, conn, d.Id(), int32(d.Get("policy_version_id").(int)))
			if err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}

			policyVersionID = v
		}

		if policyVersionID != 0 {
			if err := executeCoreNetworkChangeSet(ctx, conn, d.Id(), policyVersionID); err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}

			if _, err := waitCoreNetworkUpdated(ctx, conn, d.Id(), timeout); err != nil {
				return sdkdiag.AppendErrorf(diags, "waiting for Network Manager Core Network (%s) update: %s", d.Id(), err)
			}
		}
	}

	if d.HasChange("create_base_policy") {
		if _, ok := d.GetOk("create_base_policy"); ok {
			// If user supplies regions, use them in the base policy. Otherwise use current region.
			regions := []any{meta.(*conns.AWSClient).Region(ctx)}
			if v, ok := d.GetOk("base_policy_regions"); ok && v.(*schema.Set).Len() > 0 {
				regions = v.(*schema.Set).List()
			}

			policyDocumentTarget, err := buildCoreNetworkBasePolicyDocument(regions)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "Formatting Core Network Base Policy: %s", err)
			}

			if err := updateCoreNetworkPolicy(ctx, conn, d.Id(), policyDocumentTarget, d.Timeout(schema.TimeoutUpdate)); err != nil {
				return sdkdiag.AppendFromErr(diags, err)
			}
		}
	}

	return append(diags, resourceCoreNetworkRead(ctx, d, meta)...)
}

// updateCoreNetworkPolicy puts and executes a policy and waits for the core network to be updated.
func updateCoreNetworkPolicy(ctx context.Context, conn *networkmanager.Client, coreNetworkID, policyDocument string, timeout time.Duration) error {
	if err := putAndExecuteCoreNetworkPolicy(ctx, conn, coreNetworkID, policyDocument, timeout); err != nil {
		return err
	}

	if _, err := waitCoreNetworkUpdated(ctx, conn, coreNetworkID, timeout); err != nil {
		return fmt.Errorf("waiting for Network Manager Core Network (%s) update: %w", coreNetworkID, err)
	}

	return nil
}

func resourceCoreNetworkDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).NetworkManagerClient(ctx)

	log.Printf("[DEBUG] Deleting Network Manager Core Network: %s", d.Id())
	input := networkmanager.DeleteCoreNetworkInput{
		CoreNetworkId: aws.String(d.Id()),
	}
	_, err := conn.DeleteCoreNetwork(ctx, &input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting Network Manager Core Network (%s): %s", d.Id(), err)
	}

	if _, err := waitCoreNetworkDeleted(ctx, conn, d.Id(), d.Timeout(schema.TimeoutDelete)); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Network Manager Core Network (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func resourceCoreNetworkCustomizeDiff(_ context.Context, d *schema.ResourceDiff, meta any) error {
	documentKnown, executeKnown := d.NewValueKnown("policy_document"), d.NewValueKnown("execute_change_set")
	o, n := d.GetChange("policy_document")
	document := n.(string)
	execute := !executeKnown || d.Get("execute_change_set").(bool)

	if documentKnown && executeKnown && document == "" && !execute {
		return errors.New("`execute_change_set` requires `policy_document`")
	}

	// A new policy document is put as a new policy version. Removing policy_document leaves the LIVE policy in place.
	// ResourceDiff.HasChange compares the raw configuration with the normalized state and ignores
	// DiffSuppressFunc, so the documents must be compared semantically.
	documentChanged := !documentKnown || (document != "" && !verify.JSONStringsEqual(o.(string), document))
	if documentChanged || (documentKnown && document == "" && o.(string) != "") {
		if err := d.SetNewComputed("policy_version_id"); err != nil {
			return err
		}
	}

	// edges and segments change only when a policy version is executed: a new document while execute_change_set is true,
	// or execute_change_set set to true for a version already put.
	if (documentChanged && execute) || (d.HasChange("execute_change_set") && execute && (!documentKnown || document != "")) {
		if err := d.SetNewComputed("edges"); err != nil {
			return err
		}
		if err := d.SetNewComputed("segments"); err != nil {
			return err
		}
	}

	return nil
}

func findCoreNetworkByID(ctx context.Context, conn *networkmanager.Client, id string) (*awstypes.CoreNetwork, error) {
	input := networkmanager.GetCoreNetworkInput{
		CoreNetworkId: aws.String(id),
	}

	return findCoreNetwork(ctx, conn, &input)
}

func findCoreNetwork(ctx context.Context, conn *networkmanager.Client, input *networkmanager.GetCoreNetworkInput) (*awstypes.CoreNetwork, error) {
	output, err := conn.GetCoreNetwork(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.CoreNetwork == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.CoreNetwork, nil
}

func findCoreNetworkPolicyByTwoPartKey(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, policyVersionID int32) (*awstypes.CoreNetworkPolicy, error) {
	input := networkmanager.GetCoreNetworkPolicyInput{
		CoreNetworkId: aws.String(coreNetworkID),
	}
	if policyVersionID >= minimumValidPolicyVersionID {
		input.PolicyVersionId = aws.Int32(policyVersionID)
	}

	return findCoreNetworkPolicy(ctx, conn, &input)
}

func findCoreNetworkPolicy(ctx context.Context, conn *networkmanager.Client, input *networkmanager.GetCoreNetworkPolicyInput) (*awstypes.CoreNetworkPolicy, error) {
	output, err := conn.GetCoreNetworkPolicy(ctx, input)

	if errs.IsA[*awstypes.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.CoreNetworkPolicy == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.CoreNetworkPolicy, nil
}

func statusCoreNetworkState(conn *networkmanager.Client, id string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findCoreNetworkByID(ctx, conn, id)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, string(output.State), nil
	}
}

func waitCoreNetworkCreated(ctx context.Context, conn *networkmanager.Client, id string, timeout time.Duration) (*awstypes.CoreNetwork, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CoreNetworkStateCreating, coreNetworkStatePending),
		Target:  enum.Slice(awstypes.CoreNetworkStateAvailable),
		Timeout: timeout,
		Refresh: statusCoreNetworkState(conn, id),
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.CoreNetwork); ok {
		return output, err
	}

	return nil, err
}

func waitCoreNetworkUpdated(ctx context.Context, conn *networkmanager.Client, id string, timeout time.Duration) (*awstypes.CoreNetwork, error) { //nolint:unparam
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.CoreNetworkStateUpdating),
		Target:  enum.Slice(awstypes.CoreNetworkStateAvailable),
		Timeout: timeout,
		Refresh: statusCoreNetworkState(conn, id),
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.CoreNetwork); ok {
		return output, err
	}

	return nil, err
}

func waitCoreNetworkDeleted(ctx context.Context, conn *networkmanager.Client, id string, timeout time.Duration) (*awstypes.CoreNetwork, error) {
	stateConf := &retry.StateChangeConf{
		Pending:    enum.Slice(awstypes.CoreNetworkStateDeleting),
		Target:     []string{},
		Timeout:    timeout,
		Delay:      4 * time.Minute,
		MinTimeout: 10 * time.Second,
		Refresh:    statusCoreNetworkState(conn, id),
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.CoreNetwork); ok {
		return output, err
	}

	return nil, err
}

func flattenCoreNetworkEdge(apiObject awstypes.CoreNetworkEdge) map[string]any {
	tfMap := map[string]any{}

	if v := apiObject.Asn; v != nil {
		tfMap["asn"] = aws.ToInt64(v)
	}

	if v := apiObject.EdgeLocation; v != nil {
		tfMap["edge_location"] = aws.ToString(v)
	}

	if v := apiObject.InsideCidrBlocks; v != nil {
		tfMap["inside_cidr_blocks"] = v
	}

	return tfMap
}

func flattenCoreNetworkEdges(apiObjects []awstypes.CoreNetworkEdge) []any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenCoreNetworkEdge(apiObject))
	}

	return tfList
}

func flattenCoreNetworkSegment(apiObject awstypes.CoreNetworkSegment) map[string]any {
	tfMap := map[string]any{}

	if v := apiObject.EdgeLocations; v != nil {
		tfMap["edge_locations"] = v
	}

	if v := apiObject.Name; v != nil {
		tfMap[names.AttrName] = aws.ToString(v)
	}

	if v := apiObject.SharedSegments; v != nil {
		tfMap["shared_segments"] = v
	}

	return tfMap
}

func flattenCoreNetworkSegments(apiObjects []awstypes.CoreNetworkSegment) []any {
	if len(apiObjects) == 0 {
		return nil
	}

	var tfList []any

	for _, apiObject := range apiObjects {
		tfList = append(tfList, flattenCoreNetworkSegment(apiObject))
	}

	return tfList
}

func putAndExecuteCoreNetworkPolicy(ctx context.Context, conn *networkmanager.Client, coreNetworkID, policyDocument string, timeout time.Duration) error {
	policyVersionID, err := putCoreNetworkPolicy(ctx, conn, coreNetworkID, policyDocument, timeout)

	if err != nil {
		return err
	}

	return executeCoreNetworkChangeSet(ctx, conn, coreNetworkID, policyVersionID)
}

// putCoreNetworkPolicy puts a policy document and waits for its change set to be ready to execute.
// It returns the ID of the new policy version.
func putCoreNetworkPolicy(ctx context.Context, conn *networkmanager.Client, coreNetworkID, policyDocument string, timeout time.Duration) (int32, error) {
	document, err := structure.NormalizeJsonString(policyDocument)

	if err != nil {
		return 0, fmt.Errorf("decoding Network Manager Core Network (%s) policy document: %w", coreNetworkID, err)
	}

	inputPCNP := networkmanager.PutCoreNetworkPolicyInput{
		ClientToken:    aws.String(create.UniqueId(ctx)),
		CoreNetworkId:  aws.String(coreNetworkID),
		PolicyDocument: aws.String(document),
	}
	output, err := conn.PutCoreNetworkPolicy(ctx, &inputPCNP)

	if err != nil {
		return 0, fmt.Errorf("putting Network Manager Core Network (%s) policy: %w", coreNetworkID, err)
	}

	policyVersionID := aws.ToInt32(output.CoreNetworkPolicy.PolicyVersionId)
	if _, err := waitCoreNetworkPolicyCreated(ctx, conn, coreNetworkID, policyVersionID, timeout); err != nil {
		return 0, fmt.Errorf("waiting for Network Manager Core Network Policy from Core Network (%s) create: %w", coreNetworkID, err)
	}

	return policyVersionID, nil
}

func executeCoreNetworkChangeSet(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, policyVersionID int32) error {
	inputECNCS := networkmanager.ExecuteCoreNetworkChangeSetInput{
		CoreNetworkId:   aws.String(coreNetworkID),
		PolicyVersionId: aws.Int32(policyVersionID),
	}
	_, err := conn.ExecuteCoreNetworkChangeSet(ctx, &inputECNCS)

	if err != nil {
		return fmt.Errorf("executing Network Manager Core Network (%s) change set (%d): %w", coreNetworkID, policyVersionID, err)
	}

	return nil
}

// findCoreNetworkPolicyManaged returns the policy a resource manages: the LIVE policy when it executes the change sets
// it puts, otherwise the LATEST policy, which may have been put without being executed.
func findCoreNetworkPolicyManaged(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, executeChangeSet bool) (*awstypes.CoreNetworkPolicy, error) {
	if executeChangeSet {
		return findCoreNetworkPolicyByTwoPartKey(ctx, conn, coreNetworkID, latestPolicyVersionID)
	}

	return findCoreNetworkPolicyByAlias(ctx, conn, coreNetworkID, awstypes.CoreNetworkPolicyAliasLatest)
}

// findCoreNetworkPolicyVersionToExecute returns the policy version to execute when execute_change_set is set to true:
// the version put while it was false, or 0 if that version was executed since.
func findCoreNetworkPolicyVersionToExecute(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, policyVersionID int32) (int32, error) {
	policy, err := findCoreNetworkPolicyByTwoPartKey(ctx, conn, coreNetworkID, policyVersionID)
	if err != nil {
		return 0, fmt.Errorf("reading Network Manager Core Network (%s) policy version (%d): %w", coreNetworkID, policyVersionID, err)
	}

	switch policy.ChangeSetState {
	case awstypes.ChangeSetStateReadyToExecute:
		return policyVersionID, nil
	case awstypes.ChangeSetStateExecutionSucceeded:
		return 0, nil
	default:
		return 0, fmt.Errorf("executing Network Manager Core Network (%s) policy version (%d): change set state is %s", coreNetworkID, policyVersionID, policy.ChangeSetState)
	}
}

func findCoreNetworkPolicyByAlias(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, alias awstypes.CoreNetworkPolicyAlias) (*awstypes.CoreNetworkPolicy, error) {
	input := networkmanager.GetCoreNetworkPolicyInput{
		Alias:         alias,
		CoreNetworkId: aws.String(coreNetworkID),
	}

	return findCoreNetworkPolicy(ctx, conn, &input)
}

func statusCoreNetworkPolicyState(conn *networkmanager.Client, coreNetworkID string, policyVersionID int32) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findCoreNetworkPolicyByTwoPartKey(ctx, conn, coreNetworkID, policyVersionID)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, string(output.ChangeSetState), nil
	}
}

func waitCoreNetworkPolicyCreated(ctx context.Context, conn *networkmanager.Client, coreNetworkID string, policyVersionID int32, timeout time.Duration) (*awstypes.CoreNetworkPolicy, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(awstypes.ChangeSetStatePendingGeneration),
		Target:  enum.Slice(awstypes.ChangeSetStateReadyToExecute),
		Timeout: timeout,
		Refresh: statusCoreNetworkPolicyState(conn, coreNetworkID, policyVersionID),
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*awstypes.CoreNetworkPolicy); ok {
		if state, v := output.ChangeSetState, output.PolicyErrors; state == awstypes.ChangeSetStateFailedGeneration && len(v) > 0 {
			var errs []error

			for _, err := range v {
				errs = append(errs, fmt.Errorf("%s: %s", aws.ToString(err.ErrorCode), aws.ToString(err.Message)))
			}

			retry.SetLastError(err, errors.Join(errs...))
		}

		return output, err
	}

	return nil, err
}

// buildCoreNetworkBasePolicyDocument returns a base policy document
func buildCoreNetworkBasePolicyDocument(regions []any) (string, error) {
	edgeLocations := make([]*coreNetworkPolicyCoreNetworkEdgeLocation, len(regions))
	for i, location := range regions {
		edgeLocations[i] = &coreNetworkPolicyCoreNetworkEdgeLocation{Location: location.(string)}
	}

	basePolicy := &coreNetworkPolicyDocument{
		Version: "2021.12",
		CoreNetworkConfiguration: &coreNetworkPolicyCoreNetworkConfiguration{
			AsnRanges:     coreNetworkPolicyExpandStringList([]any{"64512-65534"}),
			EdgeLocations: edgeLocations,
		},
		Segments: []*coreNetworkPolicySegment{
			{
				Name:        "segment",
				Description: "base-policy",
			},
		},
	}

	b, err := json.MarshalIndent(basePolicy, "", "  ")
	if err != nil {
		// should never happen if the above code is correct
		return "", fmt.Errorf("building base policy document: %w", err)
	}

	return string(b), nil
}
