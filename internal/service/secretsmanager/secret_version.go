// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package secretsmanager

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/sdkv2"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	secretVersionStageCurrent  = "AWSCURRENT"
	secretVersionStagePending  = "AWSPENDING"
	secretVersionStagePrevious = "AWSPREVIOUS"
)

// @SDKResource("aws_secretsmanager_secret_version", name="Secret Version")
// @IdentityAttribute("secret_id")
// @IdentityAttribute("version_id")
// @Testing(preIdentityVersion="v6.10.0")
// @ImportIDHandler("secretVersionImportID")
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/secretsmanager;secretsmanager.GetSecretValueOutput")
// @Testing(importStateIdFunc="testAccSecretVersionImportStateIdFunc")
// @Testing(importIgnore="has_secret_binary_wo;has_secret_string_wo")
// @Testing(plannableImportAction="NoOp")
func resourceSecretVersion() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceSecretVersionCreate,
		ReadWithoutTimeout:   resourceSecretVersionRead,
		UpdateWithoutTimeout: resourceSecretVersionUpdate,
		DeleteWithoutTimeout: resourceSecretVersionDelete,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:       schema.TypeString,
					Computed:   true,
					Deprecated: "arn is deprecated. Use secret_arn instead.",
				},
				"has_secret_binary_wo": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				"has_secret_string_wo": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				"secret_arn": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"secret_id": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"secret_binary": {
					Type:          schema.TypeString,
					Optional:      true,
					ForceNew:      true,
					Sensitive:     true,
					ConflictsWith: []string{"secret_binary_wo", "secret_string", "secret_string_wo"},
					ValidateFunc:  verify.ValidBase64String,
				},
				// Not Sensitive: Terraform never stores or displays a write-only value, and adding a sensitive
				// attribute makes existing state plan an update when it isn't refreshed first.
				"secret_binary_wo": {
					Type:          schema.TypeString,
					Optional:      true,
					WriteOnly:     true,
					ConflictsWith: []string{"secret_binary", "secret_string", "secret_string_wo"},
					RequiredWith:  []string{"secret_binary_wo_version"},
					ValidateFunc:  validSecretBinaryWO,
				},
				"secret_binary_wo_version": {
					Type:         schema.TypeInt,
					Optional:     true,
					ForceNew:     true,
					RequiredWith: []string{"secret_binary_wo"},
					// SDKv2 can't detect removal of a zero value, which would hide a switch to another secret argument.
					ValidateFunc: validation.IntAtLeast(1),
				},
				"secret_string": {
					Type:          schema.TypeString,
					Optional:      true,
					Sensitive:     true,
					ConflictsWith: []string{"secret_binary", "secret_binary_wo", "secret_string_wo"},
				},
				"secret_string_wo": {
					Type:          schema.TypeString,
					Optional:      true,
					WriteOnly:     true,
					Sensitive:     true,
					ConflictsWith: []string{"secret_binary", "secret_binary_wo", "secret_string"},
					RequiredWith:  []string{"secret_string_wo_version"},
				},
				"secret_string_wo_version": {
					Type:         schema.TypeInt,
					Optional:     true,
					RequiredWith: []string{"secret_string_wo"},
				},
				"version_id": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"version_stages": {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
			}
		},

		CustomizeDiff: secretVersionForceNewCustomDiff,
	}
}

func resourceSecretVersionCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SecretsManagerClient(ctx)

	secretID := d.Get("secret_id").(string)
	input := &secretsmanager.PutSecretValueInput{
		ClientRequestToken: aws.String(create.UniqueId(ctx)), // Needed because we're handling our own retries
		SecretId:           aws.String(secretID),
	}

	if v, ok := d.GetOk("secret_binary"); ok {
		var err error
		input.SecretBinary, err = inttypes.Base64Decode(v.(string))
		if err != nil {
			return sdkdiag.AppendFromErr(diags, err)
		}
	}

	secretBinaryWO, di := flex.GetWriteOnlyStringValue(d, cty.GetAttrPath("secret_binary_wo"))
	diags = append(diags, di...)
	if diags.HasError() {
		return diags
	}

	if secretBinaryWO != "" {
		var err error
		input.SecretBinary, err = inttypes.Base64Decode(secretBinaryWO)
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "decoding secret_binary_wo: %s", err)
		}
	}

	if v, ok := d.GetOk("secret_string"); ok {
		input.SecretString = aws.String(v.(string))
	}

	secretStringWO, di := flex.GetWriteOnlyStringValue(d, cty.GetAttrPath("secret_string_wo"))
	diags = append(diags, di...)
	if diags.HasError() {
		return diags
	}

	if secretStringWO != "" {
		input.SecretString = aws.String(secretStringWO)
	}

	if v, ok := d.GetOk("version_stages"); ok && v.(*schema.Set).Len() > 0 {
		input.VersionStages = flex.ExpandStringValueSet(v.(*schema.Set))
	}

	output, err := conn.PutSecretValue(ctx, input)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "putting Secrets Manager Secret (%s) value: %s", secretID, err)
	}

	versionID := aws.ToString(output.VersionId)
	d.SetId(secretVersionCreateResourceID(secretID, versionID))

	// Record these before any call that can fail. Otherwise the next refresh would read the secret value into state.
	if secretBinaryWO != "" {
		d.Set("has_secret_binary_wo", true)
	}
	if secretStringWO != "" {
		d.Set("has_secret_string_wo", true)
	}

	_, err = tfresource.RetryWhenNotFound(ctx, propagationTimeout, func(ctx context.Context) (any, error) {
		return findSecretVersionForExistence(ctx, conn, secretID, versionID, hasWriteOnlySecretValue(d))
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Secrets Manager Secret Version (%s) create: %s", d.Id(), err)
	}

	return append(diags, resourceSecretVersionRead(ctx, d, meta)...)
}

func hasWriteOnlySecretValue(d *schema.ResourceData) bool {
	return flex.HasWriteOnlyValue(d, "secret_binary_wo") || flex.HasWriteOnlyValue(d, "secret_string_wo")
}

type secretVersionExistsOutput struct {
	VersionStages []string
}

// findSecretVersionForExistence falls back to ListSecretVersionIds only when needed, so readable versions don't require that permission.
func findSecretVersionForExistence(ctx context.Context, conn *secretsmanager.Client, secretID, versionID string, hasWriteOnly bool) (*secretVersionExistsOutput, error) {
	if !hasWriteOnly {
		output, err := findSecretVersionByTwoPartKey(ctx, conn, secretID, versionID)
		if err == nil {
			return &secretVersionExistsOutput{VersionStages: output.VersionStages}, nil
		}
		if !isKMSKeyUnavailable(err) {
			return nil, err
		}
	}

	_, output, err := findSecretVersionEntryByTwoPartKey(ctx, conn, secretID, versionID)
	if err != nil {
		return nil, err
	}
	return &secretVersionExistsOutput{VersionStages: output.VersionStages}, nil
}

func resourceSecretVersionRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SecretsManagerClient(ctx)

	secretID, versionID, err := secretVersionParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	secretStringWO, di := flex.GetWriteOnlyStringValue(d, cty.GetAttrPath("secret_string_wo"))
	diags = append(diags, di...)
	if diags.HasError() {
		return diags
	}

	// Changing secret_string to secret_string_wo can update in place, so state alone isn't enough here.
	if secretStringWO != "" {
		d.Set("has_secret_string_wo", true)
	}

	d.Set("secret_id", secretID)

	if hasWriteOnlySecretValue(d) {
		// synthesize a NotFoundError when staging labels have not yet
		// propagated for a freshly-created version, ensuring state is
		// populated with a non-empty `version_stages`.
		type writeOnlyEntry struct {
			arn          *string
			versionEntry *types.SecretVersionsListEntry
		}
		entry, err := tfresource.RetryWhenNewResourceNotFound(ctx, propagationTimeout, func(ctx context.Context) (*writeOnlyEntry, error) {
			arn, versionEntry, err := findSecretVersionEntryByTwoPartKey(ctx, conn, secretID, versionID)
			if err != nil {
				return nil, err
			}
			if d.IsNewResource() && len(versionEntry.VersionStages) == 0 {
				return nil, &retry.NotFoundError{}
			}
			return &writeOnlyEntry{arn: arn, versionEntry: versionEntry}, nil
		}, d.IsNewResource())

		if !d.IsNewResource() && retry.NotFound(err) {
			log.Printf("[WARN] Secrets Manager Secret Version (%s) not found, removing from state", d.Id())
			d.SetId("")
			return diags
		}
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading Secrets Manager Secret Version (%s): %s", d.Id(), err)
		}

		d.Set(names.AttrARN, entry.arn)
		d.Set("secret_arn", entry.arn)
		d.Set("secret_binary", nil)
		d.Set("secret_string", nil)
		d.Set("version_id", entry.versionEntry.VersionId)
		d.Set("version_stages", entry.versionEntry.VersionStages)

		return diags
	}

	output, err := tfresource.RetryWhenNewResourceNotFound(ctx, propagationTimeout, func(ctx context.Context) (*secretsmanager.GetSecretValueOutput, error) {
		o, err := findSecretVersionByTwoPartKey(ctx, conn, secretID, versionID)
		if err != nil {
			return nil, err
		}
		if d.IsNewResource() && len(o.VersionStages) == 0 {
			return nil, &retry.NotFoundError{}
		}
		return o, nil
	}, d.IsNewResource())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] Secrets Manager Secret Version (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}
	if err != nil {
		// When a secret's KMS key changes, Secrets Manager re-encrypts only the AWSCURRENT,
		// AWSPENDING, and AWSPREVIOUS versions. Once the old key is gone, a version that had
		// already been superseded can't be decrypted. It can't change either, so keep it and its
		// last-known value. Don't do this when state has no value (e.g. import), or a later
		// configured value would be recorded by Update without calling PutSecretValue.
		_, hasSecretString := d.GetOk("secret_string")
		_, hasSecretBinary := d.GetOk("secret_binary")
		if isKMSKeyUnavailable(err) && (hasSecretString || hasSecretBinary) {
			decryptErr := err
			arn, versionEntry, err := findSecretVersionEntryByTwoPartKey(ctx, conn, secretID, versionID)

			if !d.IsNewResource() && retry.NotFound(err) {
				log.Printf("[WARN] Secrets Manager Secret Version (%s) not found, removing from state", d.Id())
				d.SetId("")
				return diags
			}
			if err != nil {
				return sdkdiag.AppendErrorf(diags, "reading Secrets Manager Secret Version (%s): %s", d.Id(), err)
			}

			// An undecryptable AWSCURRENT or AWSPENDING version breaks the secret for its consumers.
			// That must stay an error.
			if !isSecretVersionSuperseded(versionEntry.VersionStages) {
				return sdkdiag.AppendErrorf(diags, "reading Secrets Manager Secret Version (%s): %s", d.Id(), decryptErr)
			}

			d.Set(names.AttrARN, arn)
			d.Set("secret_arn", arn)
			d.Set("version_id", versionEntry.VersionId)
			d.Set("version_stages", versionEntry.VersionStages)

			return sdkdiag.AppendWarningf(diags, "Secrets Manager Secret Version (%s) is no longer current and cannot be decrypted because its KMS key is unavailable; using the secret value from state: %s", d.Id(), decryptErr)
		}

		return sdkdiag.AppendErrorf(diags, "reading Secrets Manager Secret Version (%s): %s", d.Id(), err)
	}

	resourceSecretVersionFlatten(d, output)

	return diags
}

func resourceSecretVersionFlatten(d *schema.ResourceData, output *secretsmanager.GetSecretValueOutput) {
	d.Set(names.AttrARN, output.ARN)
	d.Set("secret_arn", output.ARN)
	d.Set("secret_binary", inttypes.Base64EncodeOnce(output.SecretBinary))
	d.Set("secret_string", output.SecretString)
	d.Set("version_id", output.VersionId)
	d.Set("version_stages", output.VersionStages)
}

func resourceSecretVersionUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SecretsManagerClient(ctx)

	secretID, versionID, err := secretVersionParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	if d.HasChange("version_stages") {
		o, n := d.GetChange("version_stages")
		os, ns := o.(*schema.Set), n.(*schema.Set)
		add, del := flex.ExpandStringValueSet(ns.Difference(os)), flex.ExpandStringValueSet(os.Difference(ns))

		// Don't move staging labels, AWSCURRENT in particular, onto a version that can't be decrypted.
		// Other errors are reported by the Read that follows.
		if len(add) > 0 && !hasWriteOnlySecretValue(d) {
			if _, err := findSecretVersionByTwoPartKey(ctx, conn, secretID, versionID); isKMSKeyUnavailable(err) {
				return sdkdiag.AppendErrorf(diags, "adding Secrets Manager Secret Version (%s) stages: version cannot be decrypted because its KMS key is unavailable: %s", d.Id(), err)
			}
		}

		var listedVersionIDs bool
		for _, stage := range add {
			inputU := &secretsmanager.UpdateSecretVersionStageInput{
				MoveToVersionId: aws.String(versionID),
				SecretId:        aws.String(secretID),
				VersionStage:    aws.String(stage),
			}

			if !listedVersionIDs {
				if stage == secretVersionStageCurrent {
					inputL := &secretsmanager.ListSecretVersionIdsInput{
						SecretId: aws.String(secretID),
					}
					var versionStageCurrentVersionID string

					paginator := secretsmanager.NewListSecretVersionIdsPaginator(conn, inputL)
				listVersionIDs:
					for paginator.HasMorePages() {
						page, err := paginator.NextPage(ctx)

						if err != nil {
							return sdkdiag.AppendErrorf(diags, "listing Secrets Manager Secret (%s) version IDs: %s", secretID, err)
						}

						for _, version := range page.Versions {
							for _, versionStage := range version.VersionStages {
								if versionStage == secretVersionStageCurrent {
									versionStageCurrentVersionID = aws.ToString(version.VersionId)
									break listVersionIDs
								}
							}
						}
					}

					inputU.RemoveFromVersionId = aws.String(versionStageCurrentVersionID)
					listedVersionIDs = true
				}
			}

			_, err := conn.UpdateSecretVersionStage(ctx, inputU)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "adding Secrets Manager Secret Version (%s) stage (%s): %s", d.Id(), stage, err)
			}
		}

		for _, stage := range del {
			// InvalidParameterException: You can only move staging label AWSCURRENT to a different secret version. It can’t be completely removed.
			if stage == secretVersionStageCurrent {
				log.Printf("[INFO] Skipping removal of AWSCURRENT staging label for secret %q version %q", secretID, versionID)
				continue
			}

			// If we added AWSCURRENT to this version then any AWSPREVIOUS label will have been moved to another version.
			if listedVersionIDs && stage == secretVersionStagePrevious {
				continue
			}

			input := &secretsmanager.UpdateSecretVersionStageInput{
				RemoveFromVersionId: aws.String(versionID),
				SecretId:            aws.String(secretID),
				VersionStage:        aws.String(stage),
			}

			_, err := conn.UpdateSecretVersionStage(ctx, input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "deleting Secrets Manager Secret Version (%s) stage (%s): %s", d.Id(), stage, err)
			}
		}
	}

	return append(diags, resourceSecretVersionRead(ctx, d, meta)...)
}

func resourceSecretVersionDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).SecretsManagerClient(ctx)

	secretID, versionID, err := secretVersionParseResourceID(d.Id())
	if err != nil {
		return sdkdiag.AppendFromErr(diags, err)
	}

	if v, ok := d.GetOk("version_stages"); ok && v.(*schema.Set).Len() > 0 {
		for _, stage := range flex.ExpandStringValueSet(v.(*schema.Set)) {
			// InvalidParameterException: You can only move staging label AWSCURRENT to a different secret version. It can’t be completely removed.
			if stage == secretVersionStageCurrent {
				log.Printf("[WARN] Cannot remove AWSCURRENT staging label, which may leave the secret %q version %q active", secretID, versionID)
				continue
			}

			input := &secretsmanager.UpdateSecretVersionStageInput{
				RemoveFromVersionId: aws.String(versionID),
				SecretId:            aws.String(secretID),
				VersionStage:        aws.String(stage),
			}

			log.Printf("[DEBUG] Deleting Secrets Manager Secret Version (%s) stage: %s", d.Id(), stage)
			_, err := conn.UpdateSecretVersionStage(ctx, input)

			if errs.IsA[*types.ResourceNotFoundException](err) ||
				errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "because it was deleted") ||
				errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "because it was marked for deletion") {
				return diags
			}

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "deleting Secrets Manager Secret Version (%s) stage (%s): %s", d.Id(), stage, err)
			}
		}
	}

	_, err = tfresource.RetryUntilNotFound(ctx, propagationTimeout, func(ctx context.Context) (any, error) {
		output, err := findSecretVersionForExistence(ctx, conn, secretID, versionID, hasWriteOnlySecretValue(d))

		if err != nil {
			return nil, err
		}

		if len(output.VersionStages) == 0 || (len(output.VersionStages) == 1 && (output.VersionStages[0] == secretVersionStageCurrent || output.VersionStages[0] == secretVersionStagePrevious)) {
			return nil, &retry.NotFoundError{}
		}

		return output, nil
	})

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for Secrets Manager Secret Version (%s) delete: %s", d.Id(), err)
	}

	return diags
}

func findSecretVersionEntryByTwoPartKey(ctx context.Context, conn *secretsmanager.Client, secretID, versionID string) (*string, *types.SecretVersionsListEntry, error) {
	input := &secretsmanager.ListSecretVersionIdsInput{
		SecretId:          aws.String(secretID),
		IncludeDeprecated: aws.Bool(true),
	}

	paginator := secretsmanager.NewListSecretVersionIdsPaginator(conn, input)

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)

		if errs.IsA[*types.ResourceNotFoundException](err) ||
			errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "because it was deleted") ||
			errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "because it was marked for deletion") {
			return nil, nil, &retry.NotFoundError{
				LastError: err,
			}
		}

		if err != nil {
			return nil, nil, err
		}

		if page == nil {
			continue
		}

		for i := range page.Versions {
			version := &page.Versions[i]

			if aws.ToString(version.VersionId) == versionID {
				return page.ARN, version, nil
			}
		}
	}

	return nil, nil, &retry.NotFoundError{
		LastError: tfresource.NewEmptyResultError(),
	}
}

func findSecretVersion(ctx context.Context, conn *secretsmanager.Client, input *secretsmanager.GetSecretValueInput) (*secretsmanager.GetSecretValueOutput, error) {
	output, err := conn.GetSecretValue(ctx, input)

	if errs.IsA[*types.ResourceNotFoundException](err) ||
		errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "because it was deleted") ||
		errs.IsAErrorMessageContains[*types.InvalidRequestException](err, "because it was marked for deletion") {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output, nil
}

func findSecretVersionByTwoPartKey(ctx context.Context, conn *secretsmanager.Client, secretID, versionID string) (*secretsmanager.GetSecretValueOutput, error) {
	input := &secretsmanager.GetSecretValueInput{
		SecretId:  aws.String(secretID),
		VersionId: aws.String(versionID),
	}

	return findSecretVersion(ctx, conn, input)
}

// isKMSKeyUnavailable excludes other DecryptionFailure causes, such as missing kms:Decrypt permission.
// A newly created key that is still "is creating" is transient (KMS eventual consistency), not unavailable.
func isKMSKeyUnavailable(err error) bool {
	if errs.IsAErrorMessageContains[*types.DecryptionFailure](err, "is creating") {
		return false
	}
	return errs.IsAErrorMessageContains[*types.DecryptionFailure](err, "Error Code: KMSInvalidStateException") ||
		errs.IsAErrorMessageContains[*types.DecryptionFailure](err, "Error Code: DisabledException") ||
		errs.IsAErrorMessageContains[*types.DecryptionFailure](err, "Error Code: NotFoundException")
}

// isSecretVersionSuperseded reports whether a version no longer carries a staging label that
// consumers or rotation read from.
func isSecretVersionSuperseded(stages []string) bool {
	return !slices.Contains(stages, secretVersionStageCurrent) && !slices.Contains(stages, secretVersionStagePending)
}

const secretVersionIDSeparator = "|"

func secretVersionCreateResourceID(secretID, versionID string) string {
	parts := []string{secretID, versionID}
	id := strings.Join(parts, secretVersionIDSeparator)

	return id
}

func secretVersionParseResourceID(id string) (string, string, error) {
	parts := strings.SplitN(id, secretVersionIDSeparator, 2)

	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("unexpected format of ID (%[1]s), expected SecretID%[2]sVersionID", id, secretVersionIDSeparator)
	}

	return parts[0], parts[1], nil
}

var _ inttypes.SDKv2ImportID = secretVersionImportID{}

type secretVersionImportID struct{}

func (secretVersionImportID) Create(d *schema.ResourceData) string {
	secretID := d.Get("secret_id").(string)
	versionID := d.Get("version_id").(string)
	return secretVersionCreateResourceID(secretID, versionID)
}

func (secretVersionImportID) Parse(id string) (string, map[string]any, error) {
	secretID, versionID, err := secretVersionParseResourceID(id)
	if err != nil {
		return id, nil, err
	}

	results := map[string]any{
		"secret_id":  secretID,
		"version_id": versionID,
	}

	return id, results, nil
}

func secretVersionForceNewCustomDiff(ctx context.Context, rd *schema.ResourceDiff, meta any) error {
	return secretVersionForceNewCustomDiffInner(ctx, rd, meta)
}

// secretVersionForceNewCustomDiffInner determines when to force resource
// replacement vs. allow in-place update based on changes between
// `secret_string`, `secret_string_wo`, and `secret_string_wo_version`.
// `secret_binary` and `secret_binary_wo_version` are ForceNew in the schema.
//
// CustomizeDiff is invoked twice for a typical update with unknowns: once
// during plan (with whatever values the config provides, including unknowns)
// and again during apply expansion (after upstream values become known). The
// ForceNew decision _must_ be the same on both invocations or Terraform Core
// reports "Provider produced inconsistent final plan" with the planned action
// changing between Update and DeleteThenCreate (issue #47907).
//
// To keep both invocations consistent we:
//  1. ForceNew proactively at plan time when a relevant config attribute is
//     unknown (we cannot know if the value differs from state, so assume it
//     does). At apply expansion the value will be known and either differs
//     (ForceNew via the value-comparison path) or matches (handled by 2).
//  2. At apply expansion, detect a previously-planned recreation by checking
//     whether the planned `id` is unknown. If so, ForceNew again even when
//     the resolved config value happens to match state.
func secretVersionForceNewCustomDiffInner(ctx context.Context, diff sdkv2.ResourceForceNewDiffer, meta any) error {
	rawState := diff.GetRawState()
	if rawState.IsNull() {
		return nil
	}

	rawConfig := diff.GetRawConfig()
	if rawConfig.IsNull() {
		return nil
	}

	// At apply expansion, a non-null `RawPlan` reflects what plan decided.
	// If the planned `id` is unknown then plan required recreation; we must
	// force replacement again here even if the resolved config matches state.
	plannedRecreation := false
	if rawPlan := diff.GetRawPlan(); !rawPlan.IsNull() {
		if planID := rawPlan.GetAttr(names.AttrID); !planID.IsKnown() {
			plannedRecreation = true
		}
	}

	stateStringValue := rawState.GetAttr("secret_string")
	hasStateString := stateStringValue.IsKnown() && !stateStringValue.IsNull()
	if hasStateString {
		hasStateString = stateStringValue.AsString() != ""
	}

	if hasStateString {
		configStringValue := rawConfig.GetAttr("secret_string")

		// Issue #47907: If the configured `secret_string` is unknown at plan
		// time, ForceNew proactively to keep plan and apply decisions
		// consistent. Without this, plan would show Update but apply
		// expansion (after the value resolves and differs) would require
		// recreation, raising "Provider produced inconsistent final plan".
		if !configStringValue.IsKnown() {
			return sdkv2.ForceNewIfChanged(diff, "secret_string")
		}

		hasConfigString := !configStringValue.IsNull()
		if hasConfigString {
			hasConfigString = configStringValue.AsString() != ""
		}

		if hasConfigString {
			stateString := stateStringValue.AsString()
			configString := configStringValue.AsString()
			if stateString != configString || plannedRecreation {
				return sdkv2.ForceNewIfChanged(diff, "secret_string")
			}
			return nil
		}

		configStringWOValue := rawConfig.GetAttr("secret_string_wo")

		// `secret_string_wo` may also be unknown at plan time when its value
		// references a not-yet-resolved upstream attribute.
		if !configStringWOValue.IsKnown() {
			if err := sdkv2.ForceNewIfChanged(diff, "secret_string"); err != nil {
				return err
			}
			return sdkv2.ForceNewIfChanged(diff, "secret_string_wo")
		}

		hasConfigStringWO := !configStringWOValue.IsNull()
		if hasConfigStringWO {
			stateString := stateStringValue.AsString()
			configString := configStringWOValue.AsString()
			if stateString != configString || plannedRecreation {
				if err := sdkv2.ForceNewIfChanged(diff, "secret_string"); err != nil {
					return err
				}
				if err := sdkv2.ForceNewIfChanged(diff, "secret_string_wo"); err != nil {
					return err
				}
			}
			return nil
		}
	}

	stateStringWoVersionValue := rawState.GetAttr("secret_string_wo_version")
	hasStateStringWoVersion := stateStringWoVersionValue.IsKnown() && !stateStringWoVersionValue.IsNull()

	if hasStateStringWoVersion {
		configStringWoVersionValue := rawConfig.GetAttr("secret_string_wo_version")

		// Issue #47907: If the configured `secret_string_wo_version` is
		// unknown at plan time, ForceNew proactively for consistency.
		if !configStringWoVersionValue.IsKnown() {
			return sdkv2.ForceNewIfChanged(diff, "secret_string_wo_version")
		}

		if !configStringWoVersionValue.IsNull() {
			if configStringWoVersionValue.Equals(stateStringWoVersionValue).False() || plannedRecreation {
				return sdkv2.ForceNewIfChanged(diff, "secret_string_wo_version")
			}
			return nil
		}

		// Switching from `secret_string_wo` to `secret_string` always requires
		// recreation; treat unknown `secret_string` the same as a known value.
		configStringValue := rawConfig.GetAttr("secret_string")
		if !configStringValue.IsKnown() {
			return sdkv2.ForceNewIfChanged(diff, "secret_string")
		}
		if !configStringValue.IsNull() {
			return sdkv2.ForceNewIfChanged(diff, "secret_string")
		}
	}

	return nil
}
