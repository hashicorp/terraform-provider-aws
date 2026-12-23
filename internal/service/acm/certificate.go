// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package acm

import (
	"context"
	"crypto/sha1" //nolint:gosec // SHA1 used for backward compatibility with older provider state normalization, not cryptographic security
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	"github.com/aws/aws-sdk-go-v2/service/acm/types"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	sdkid "github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/create"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	sdktypes "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/types"
	lazyvalidation "github.com/hashicorp/terraform-provider-aws/internal/sdkv2/validation/lazy"
	tftags "github.com/hashicorp/terraform-provider-aws/internal/tags"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/internal/types/duration"
	"github.com/hashicorp/terraform-provider-aws/internal/verify"
	"github.com/hashicorp/terraform-provider-aws/names"
)

const (
	// Maximum amount of time for ACM Certificate cross-service reference propagation.
	// Removal of ACM Certificates from API Gateway Custom Domains can take >15 minutes.
	certificateCrossServicePropagationTimeout = 20 * time.Minute

	// Maximum amount of time for ACM Certificate asynchronous DNS validation record assignment.
	// This timeout is unrelated to any creation or validation of those assigned DNS records.
	certificateDNSValidationAssignmentTimeout = 5 * time.Minute

	// certificateRenewalTimeout is the amount of time to wait for managed renewal of a certificate
	certificateRenewalTimeout = 1 * time.Minute

	certificateValidationMethodNone = "NONE"
)

// @SDKResource("aws_acm_certificate", name="Certificate")
// @Tags(identifierAttribute="arn")
// @ArnIdentity
// @V60SDKv2Fix
// @Testing(existsType="github.com/aws/aws-sdk-go-v2/service/acm/types;types.CertificateDetail")
// @Testing(tlsKey=true)
// @Testing(importIgnore="certificate_body;private_key")
// @Testing(generator=false)
func resourceCertificate() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceCertificateCreate,
		ReadWithoutTimeout:   resourceCertificateRead,
		UpdateWithoutTimeout: resourceCertificateUpdate,
		DeleteWithoutTimeout: resourceCertificateDelete,

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrARN: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"certificate_authority_arn": {
					Type:          schema.TypeString,
					Optional:      true,
					ForceNew:      true,
					ValidateFunc:  verify.ValidARN,
					ConflictsWith: []string{"certificate_body", names.AttrPrivateKey, "private_key_wo", "validation_method"},
				},
				"certificate_body": {
					Type:          schema.TypeString,
					Optional:      true,
					ConflictsWith: []string{"certificate_authority_arn", names.AttrDomainName, "validation_method"},
				},
				names.AttrCertificateChain: {
					Type:          schema.TypeString,
					Optional:      true,
					ConflictsWith: []string{"certificate_authority_arn", names.AttrDomainName, "validation_method"},
				},
				names.AttrDomainName: {
					Type:          schema.TypeString,
					Optional:      true,
					Computed:      true,
					ValidateFunc:  lazyvalidation.StringDoesNotMatch(`\.$`, "cannot end with a period"),
					ExactlyOneOf:  []string{names.AttrDomainName, names.AttrPrivateKey, "private_key_wo"},
					ConflictsWith: []string{"certificate_body", names.AttrCertificateChain, names.AttrPrivateKey},
				},
				"domain_validation_options": {
					Type:     schema.TypeSet,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrDomainName: {
								Type:     schema.TypeString,
								Computed: true,
							},
							"resource_record_name": {
								Type:     schema.TypeString,
								Computed: true,
							},
							"resource_record_type": {
								Type:     schema.TypeString,
								Computed: true,
							},
							"resource_record_value": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
					Set: domainValidationOptionsHash,
				},
				"early_renewal_duration": {
					Type:             schema.TypeString,
					Optional:         true,
					ValidateDiagFunc: validateHybridDuration,
					ConflictsWith:    []string{"certificate_body", names.AttrCertificateChain, names.AttrPrivateKey, "validation_method"},
				},
				"key_algorithm": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ForceNew:         true,
					ValidateDiagFunc: enum.Validate[types.KeyAlgorithm](),
					ConflictsWith:    []string{"certificate_body", names.AttrCertificateChain, names.AttrPrivateKey},
				},
				"not_after": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"not_before": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"options": {
					Type:     schema.TypeList,
					Optional: true,
					Computed: true,
					MaxItems: 1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"certificate_transparency_logging_preference": {
								Type:             schema.TypeString,
								Optional:         true,
								Default:          types.CertificateTransparencyLoggingPreferenceEnabled,
								ValidateDiagFunc: enum.Validate[types.CertificateTransparencyLoggingPreference](),
								ConflictsWith:    []string{"certificate_body", names.AttrCertificateChain, names.AttrPrivateKey},
							},
							"export": {
								Type:             schema.TypeString,
								Optional:         true,
								Computed:         true,
								ValidateDiagFunc: enum.Validate[types.CertificateExport](),
							},
						},
					},
				},
				"pending_renewal": {
					Type:     schema.TypeBool,
					Computed: true,
				},
				names.AttrPrivateKey: {
					Type:         schema.TypeString,
					Optional:     true,
					Sensitive:    true,
					ExactlyOneOf: []string{names.AttrDomainName, names.AttrPrivateKey, "private_key_wo"},
				},
				"private_key_wo": {
					Type:         schema.TypeString,
					Optional:     true,
					WriteOnly:    true,
					ExactlyOneOf: []string{names.AttrDomainName, names.AttrPrivateKey, "private_key_wo"},
					RequiredWith: []string{"private_key_wo_version"},
				},
				"private_key_wo_version": {
					Type:         schema.TypeInt,
					Optional:     true,
					RequiredWith: []string{"private_key_wo"},
				},
				"renewal_eligibility": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"renewal_summary": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"renewal_status": {
								Type:     schema.TypeString,
								Computed: true,
							},
							"renewal_status_reason": {
								Type:     schema.TypeString,
								Computed: true,
							},
							"updated_at": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				names.AttrStatus: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"subject_alternative_names": {
					Type:     schema.TypeSet,
					Optional: true,
					Computed: true,
					Elem: &schema.Schema{
						Type: schema.TypeString,
						ValidateFunc: validation.All(
							validation.StringLenBetween(1, 253),
							lazyvalidation.StringDoesNotMatch(`\.$`, "cannot end with a period"),
						),
					},
					ConflictsWith: []string{"certificate_body", names.AttrCertificateChain, names.AttrPrivateKey},
				},
				names.AttrTags:    tftags.TagsSchema(),
				names.AttrTagsAll: tftags.TagsSchemaOptionalComputedWarnShouldBeComputedOnly(),
				names.AttrType: {
					Type:     schema.TypeString,
					Computed: true,
				},
				"update_summary": {
					Type:     schema.TypeList,
					Computed: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"domain_validation_method_update_summary": {
								Type:     schema.TypeList,
								Computed: true,
								Elem: &schema.Resource{
									Schema: map[string]*schema.Schema{
										"from": {
											Type:     schema.TypeString,
											Computed: true,
										},
										"to": {
											Type:     schema.TypeString,
											Computed: true,
										},
									},
								},
							},
							names.AttrStatus: {
								Type:     schema.TypeString,
								Computed: true,
							},
							"updated_at": {
								Type:     schema.TypeString,
								Computed: true,
							},
						},
					},
				},
				"validation_emails": {
					Type:     schema.TypeList,
					Computed: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
				"validation_method": {
					Type:             schema.TypeString,
					Optional:         true,
					Computed:         true,
					ValidateDiagFunc: enum.Validate[types.ValidationMethod](),
					ConflictsWith:    []string{"certificate_authority_arn", "certificate_body", names.AttrCertificateChain, names.AttrPrivateKey},
					// Read reports DNS while a switch is pending. If EMAIL is still configured, ignore the difference
					// rather than replacing the certificate.
					DiffSuppressFunc: func(_, old, new string, d *schema.ResourceData) bool {
						return shouldIgnoreValidationMethodChange(old, new, d.Get("update_summary.0.status").(string))
					},
				},
				"validation_option": {
					Type:     schema.TypeSet,
					Optional: true,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							names.AttrDomainName: {
								Type:     schema.TypeString,
								Required: true,
							},
							"validation_domain": {
								Type:     schema.TypeString,
								Required: true,
							},
						},
					},
					ConflictsWith: []string{"certificate_body", names.AttrCertificateChain, names.AttrPrivateKey},
				},
			}
		},

		CustomizeDiff: customdiff.Sequence(
			func(_ context.Context, diff *schema.ResourceDiff, _ any) error {
				// Attempt to calculate the domain validation options based on domains present in domain_name and
				// subject_alternative_names. A validation method switch needs them too, so that for_each keys are
				// known and records can be created in the same apply.
				if diff.Get("validation_method").(string) == string(types.ValidationMethodDns) && (diff.HasChange(names.AttrDomainName) || diff.HasChange("subject_alternative_names") || diff.HasChange("validation_method")) {
					domainValidationOptionsList := []any{map[string]any{
						names.AttrDomainName: diff.Get(names.AttrDomainName).(string),
					}}

					if sanSet, ok := diff.Get("subject_alternative_names").(*schema.Set); ok {
						for _, sanRaw := range sanSet.List() {
							san, ok := sanRaw.(string)

							if !ok {
								continue
							}

							m := map[string]any{
								names.AttrDomainName: san,
							}

							domainValidationOptionsList = append(domainValidationOptionsList, m)
						}
					}

					if err := diff.SetNew("domain_validation_options", schema.NewSet(domainValidationOptionsHash, domainValidationOptionsList)); err != nil {
						return fmt.Errorf("setting new domain_validation_options diff: %w", err)
					}
				}

				// ACM automatically adds the domain_name value to the list of SANs. Mimic ACM's behavior
				// so that the user doesn't need to explicitly set it themselves.
				if diff.HasChange(names.AttrDomainName) || diff.HasChange("subject_alternative_names") {
					domainName := diff.Get(names.AttrDomainName).(string)

					if sanSet, ok := diff.Get("subject_alternative_names").(*schema.Set); ok {
						sanSet.Add(domainName)
						if err := diff.SetNew("subject_alternative_names", sanSet); err != nil {
							return fmt.Errorf("setting new subject_alternative_names diff: %w", err)
						}
					}
				}

				return nil
			},
			forceNewIfValidationOptionChanged,
			forceNewIfValidationMethodChanged,
			func(_ context.Context, diff *schema.ResourceDiff, _ any) error {
				if diff.Id() == "" || !diff.HasChange("validation_method") || !canSwitchValidationMethod(diff) {
					return nil
				}

				if err := diff.SetNewComputed("update_summary"); err != nil {
					return err
				}

				return diff.SetNewComputed("validation_emails")
			},
			func(_ context.Context, diff *schema.ResourceDiff, _ any) error {
				if diff.Id() == "" {
					return nil
				}

				switch diff.Get(names.AttrType).(string) {
				case string(types.CertificateTypeImported):
					// Pending renewal is never true for imported certificates
					if err := diff.SetNew("pending_renewal", false); err != nil {
						return err
					}
				}

				if diff.HasChange("early_renewal_duration") {
					if duration := diff.Get("early_renewal_duration").(string); duration == "" {
						if err := diff.SetNew("pending_renewal", false); err != nil {
							return err
						}
					} else {
						if err := diff.SetNew("pending_renewal", certificateSetPendingRenewal(diff)); err != nil {
							return err
						}
					}
				} else if diff.Get("pending_renewal").(bool) {
					// Trigger a diff
					if err := diff.SetNewComputed("pending_renewal"); err != nil {
						return err
					}
				}

				return nil
			},
			func(_ context.Context, diff *schema.ResourceDiff, _ any) error {
				if diff.Id() == "" {
					return nil
				}

				switch diff.Get(names.AttrType).(string) {
				case string(types.CertificateTypeImported):
					// Domain and Subject Alternative Names are derived from the certificate body for imported certificates
					if diff.HasChange("certificate_body") {
						if err := diff.SetNewComputed(names.AttrDomainName); err != nil {
							return err
						}
						if err := diff.SetNewComputed("subject_alternative_names"); err != nil {
							return err
						}
					}

				default:
					if diff.HasChange(names.AttrDomainName) {
						if err := diff.ForceNew(names.AttrDomainName); err != nil {
							return err
						}
					}
					if diff.HasChange("subject_alternative_names") {
						if err := diff.ForceNew("subject_alternative_names"); err != nil {
							return err
						}
					}
				}

				return nil
			},
		),
	}
}

func resourceCertificateCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ACMClient(ctx)

	if _, ok := d.GetOk(names.AttrDomainName); ok {
		_, v1 := d.GetOk("certificate_authority_arn")
		_, v2 := d.GetOk("validation_method")

		if !v1 && !v2 {
			return sdkdiag.AppendErrorf(diags, "`certificate_authority_arn` or `validation_method` must be set when creating an ACM certificate")
		}

		domainName := d.Get(names.AttrDomainName).(string)
		input := acm.RequestCertificateInput{
			DomainName:       aws.String(domainName),
			IdempotencyToken: aws.String(sdkid.PrefixedUniqueId("tf")), // 32 character limit
			Tags:             getTagsIn(ctx),
		}

		if v, ok := d.GetOk("certificate_authority_arn"); ok {
			input.CertificateAuthorityArn = aws.String(v.(string))
		}

		if v, ok := d.GetOk("key_algorithm"); ok {
			input.KeyAlgorithm = types.KeyAlgorithm(v.(string))
		}

		if v, ok := d.GetOk("options"); ok && len(v.([]any)) > 0 && v.([]any)[0] != nil {
			input.Options = expandCertificateOptions(v.([]any)[0].(map[string]any))
		}

		if v, ok := d.GetOk("subject_alternative_names"); ok && v.(*schema.Set).Len() > 0 {
			input.SubjectAlternativeNames = flex.ExpandStringValueSet(v.(*schema.Set))
		}

		if v, ok := d.GetOk("validation_method"); ok {
			input.ValidationMethod = types.ValidationMethod(v.(string))
		}

		if v, ok := d.GetOk("validation_option"); ok && v.(*schema.Set).Len() > 0 {
			input.DomainValidationOptions = expandDomainValidationOptions(v.(*schema.Set).List())
		}

		output, err := conn.RequestCertificate(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "requesting ACM Certificate (%s): %s", domainName, err)
		}

		d.SetId(aws.ToString(output.CertificateArn))
	} else {
		privateKey := d.Get(names.AttrPrivateKey).(string)
		privateKeyWo, di := flex.GetWriteOnlyStringValue(d, cty.GetAttrPath("private_key_wo"))
		diags = append(diags, di...)
		if diags.HasError() {
			return diags
		}
		if privateKeyWo != "" {
			privateKey = privateKeyWo
		}
		input := acm.ImportCertificateInput{
			Certificate: []byte(d.Get("certificate_body").(string)),
			PrivateKey:  []byte(privateKey),
			Tags:        getTagsIn(ctx),
		}

		if v, ok := d.GetOk(names.AttrCertificateChain); ok {
			input.CertificateChain = []byte(v.(string))
		}

		output, err := conn.ImportCertificate(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "importing ACM Certificate: %s", err)
		}

		d.SetId(aws.ToString(output.CertificateArn))
	}

	if _, err := waitCertificateDomainValidationsAvailable(ctx, conn, d.Id(), false, certificateDNSValidationAssignmentTimeout); err != nil {
		return sdkdiag.AppendErrorf(diags, "waiting for ACM Certificate (%s) to be issued: %s", d.Id(), err)
	}

	return append(diags, resourceCertificateRead(ctx, d, meta)...)
}

func resourceCertificateRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ACMClient(ctx)

	certificate, err := findCertificateByARN(ctx, conn, d.Id())

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ACM Certificate %s not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ACM Certificate (%s): %s", d.Id(), err)
	}

	return append(diags, resourceCertificateFlatten(ctx, conn, d, certificate)...)
}

func resourceCertificateFlatten(ctx context.Context, conn *acm.Client, d *schema.ResourceData, certificate *types.CertificateDetail) diag.Diagnostics {
	var diags diag.Diagnostics

	domainValidations, err := findCurrentDomainValidations(ctx, conn, certificate)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ACM Certificate (%s) domain validations: %s", d.Id(), err)
	}
	domainValidationOptions, _ := flattenDomainValidations(domainValidations)
	_, validationEmails := flattenDomainValidations(certificate.DomainValidationOptions)

	d.Set(names.AttrARN, certificate.CertificateArn)
	d.Set("certificate_authority_arn", certificate.CertificateAuthorityArn)
	d.Set(names.AttrDomainName, certificate.DomainName)
	d.Set("early_renewal_duration", d.Get("early_renewal_duration"))
	if err := d.Set("domain_validation_options", domainValidationOptions); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting domain_validation_options: %s", err)
	}
	keyAlgorithmValue := string(certificate.KeyAlgorithm)
	// ACM DescribeCertificate returns hyphenated string values instead of underscore separated
	// This sets the value to the string in the ACM SDK (i.e. underscore separated)
	for _, v := range enum.Values[types.KeyAlgorithm]() {
		if strings.ReplaceAll(keyAlgorithmValue, "-", "_") == strings.ReplaceAll(v, "-", "_") {
			keyAlgorithmValue = v
			break
		}
	}
	d.Set("key_algorithm", keyAlgorithmValue)
	if certificate.NotAfter != nil {
		d.Set("not_after", aws.ToTime(certificate.NotAfter).Format(time.RFC3339))
	} else {
		d.Set("not_after", nil)
	}
	if certificate.NotBefore != nil {
		d.Set("not_before", aws.ToTime(certificate.NotBefore).Format(time.RFC3339))
	} else {
		d.Set("not_before", nil)
	}
	if certificate.Options != nil {
		if err := d.Set("options", []any{flattenCertificateOptions(certificate.Options)}); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting options: %s", err)
		}
	} else {
		d.Set("options", nil)
	}
	d.Set("renewal_eligibility", certificate.RenewalEligibility)
	if certificate.RenewalSummary != nil {
		if err := d.Set("renewal_summary", []any{flattenRenewalSummary(certificate.RenewalSummary)}); err != nil {
			return sdkdiag.AppendErrorf(diags, "setting renewal_summary: %s", err)
		}
	} else {
		d.Set("renewal_summary", nil)
	}
	d.Set(names.AttrStatus, certificate.Status)
	if err := d.Set("subject_alternative_names", certificate.SubjectAlternativeNames); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting subject_alternative_names: %s", err)
	}
	d.Set(names.AttrType, certificate.Type)
	if err := d.Set("update_summary", flattenUpdateSummary(certificate.UpdateSummary)); err != nil {
		return sdkdiag.AppendErrorf(diags, "setting update_summary: %s", err)
	}
	d.Set("validation_emails", validationEmails)
	d.Set("validation_method", certificateValidationMethod(certificate))

	// Value of `pending_renewal` depends on several other attribute values
	d.Set("pending_renewal", certificateSetPendingRenewal(d))

	return diags
}

func resourceCertificateUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ACMClient(ctx)

	if d.HasChanges(names.AttrPrivateKey, "certificate_body", names.AttrCertificateChain, "private_key_wo_version") {
		oCBRaw, nCBRaw := d.GetChange("certificate_body")
		oCCRaw, nCCRaw := d.GetChange(names.AttrCertificateChain)
		oPKRaw, nPKRaw := d.GetChange(names.AttrPrivateKey)

		if !isChangeNormalizeCertRemoval(oCBRaw, nCBRaw) || !isChangeNormalizeCertRemoval(oCCRaw, nCCRaw) || !isChangeNormalizeCertRemoval(oPKRaw, nPKRaw) || d.HasChange("private_key_wo_version") {
			privateKey := d.Get(names.AttrPrivateKey).(string)
			privateKeyWo, di := flex.GetWriteOnlyStringValue(d, cty.GetAttrPath("private_key_wo"))
			diags = append(diags, di...)
			if diags.HasError() {
				return diags
			}
			if privateKeyWo != "" {
				privateKey = privateKeyWo
			}
			input := acm.ImportCertificateInput{
				Certificate:    []byte(d.Get("certificate_body").(string)),
				CertificateArn: aws.String(d.Get(names.AttrARN).(string)),
				PrivateKey:     []byte(privateKey),
			}

			if chain, ok := d.GetOk(names.AttrCertificateChain); ok {
				input.CertificateChain = []byte(chain.(string))
			}

			_, err := conn.ImportCertificate(ctx, &input)

			if err != nil {
				return sdkdiag.AppendErrorf(diags, "importing ACM Certificate (%s): %s", d.Id(), err)
			}
		}
	} else if d.Get("pending_renewal").(bool) {
		input := acm.RenewCertificateInput{
			CertificateArn: aws.String(d.Get(names.AttrARN).(string)),
		}
		_, err := conn.RenewCertificate(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "renewing ACM Certificate (%s): %s", d.Id(), err)
		}

		if _, err := waitCertificateRenewed(ctx, conn, d.Get(names.AttrARN).(string), certificateRenewalTimeout); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for ACM Certificate (%s) renewal: %s", d.Id(), err)
		}
	}

	if d.HasChange("options") {
		_, n := d.GetChange("options")
		input := acm.UpdateCertificateOptionsInput{
			CertificateArn: aws.String(d.Get(names.AttrARN).(string)),
			Options:        expandCertificateOptions(n.([]any)[0].(map[string]any)),
		}

		_, err := conn.UpdateCertificateOptions(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ACM Certificate options (%s): %s", d.Id(), err)
		}
	}

	// CustomizeDiff already forces replacement for every change except EMAIL to DNS.
	if d.HasChange("validation_method") {
		input := acm.UpdateCertificateOptionsInput{
			CertificateArn: aws.String(d.Id()),
			Options: &types.CertificateOptions{
				ValidationMethod: types.ValidationMethod(d.Get("validation_method").(string)),
			},
		}

		_, err := conn.UpdateCertificateOptions(ctx, &input)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating ACM Certificate validation method (%s): %s", d.Id(), err)
		}

		if _, err := waitCertificateDomainValidationsAvailable(ctx, conn, d.Id(), true, certificateDNSValidationAssignmentTimeout); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for ACM Certificate (%s) validation records: %s", d.Id(), err)
		}
	}

	return append(diags, resourceCertificateRead(ctx, d, meta)...)
}

func resourceCertificateDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ACMClient(ctx)

	log.Printf("[INFO] Deleting ACM Certificate: %s", d.Id())
	input := acm.DeleteCertificateInput{
		CertificateArn: aws.String(d.Id()),
	}
	_, err := tfresource.RetryWhenIsA[any, *types.ResourceInUseException](ctx, certificateCrossServicePropagationTimeout,
		func(ctx context.Context) (any, error) {
			return conn.DeleteCertificate(ctx, &input)
		})

	if errs.IsA[*types.ResourceNotFoundException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting ACM Certificate (%s): %s", d.Id(), err)
	}

	return diags
}

// forceNewIfValidationMethodChanged replaces the certificate on any change to validation_method that can't
// be made in place, including to a value that isn't known yet.
func forceNewIfValidationMethodChanged(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if diff.Id() == "" {
		return nil
	}

	if diff.NewValueKnown("validation_method") {
		// CustomizeDiff doesn't apply DiffSuppressFunc, so check for an ignored change here too.
		o, n := diff.GetChange("validation_method")

		if !diff.HasChange("validation_method") || canSwitchValidationMethod(diff) || shouldIgnoreValidationMethodChange(o.(string), n.(string), diff.Get("update_summary.0.status").(string)) {
			return nil
		}
	} else {
		// ForceNew alone loses that the value is unknown, and plans no change.
		if err := diff.SetNewComputed("validation_method"); err != nil {
			return err
		}
	}

	return diff.ForceNew("validation_method")
}

// forceNewIfValidationOptionChanged replaces the certificate on any change to validation_option. The one
// exception is removing every block when validation_method is DNS, as the blocks only have an effect on
// email validation.
func forceNewIfValidationOptionChanged(_ context.Context, diff *schema.ResourceDiff, _ any) error {
	if diff.Id() == "" {
		return nil
	}

	// An unknown set of blocks reads as empty, which mustn't be taken for removing them. NewValueKnown
	// doesn't report it, so check the configuration.
	if v := diff.GetRawConfig(); !v.IsNull() && !v.GetAttr("validation_option").IsKnown() {
		return diff.ForceNew("validation_option")
	}

	if !diff.HasChange("validation_option") {
		return nil
	}

	o, n := diff.GetChange("validation_option")
	oldMethod, newMethod := diff.GetChange("validation_method")

	if n.(*schema.Set).Len() == 0 && newMethod.(string) == string(types.ValidationMethodDns) {
		return nil
	}

	// Restoring the blocks along with EMAIL while a switch is pending mustn't replace the certificate either.
	if o.(*schema.Set).Len() == 0 && shouldIgnoreValidationMethodChange(oldMethod.(string), newMethod.(string), diff.Get("update_summary.0.status").(string)) {
		return nil
	}

	for _, key := range diff.GetChangedKeysPrefix("validation_option") {
		if !diff.HasChange(key) {
			continue
		}

		if err := diff.ForceNew(key); err != nil {
			return err
		}
	}

	return nil
}

// canSwitchValidationMethod reports whether a change to validation_method can be made in place. AWS only
// allows switching the validation method for an issued certificate, and only from EMAIL to DNS.
func canSwitchValidationMethod(diff *schema.ResourceDiff) bool {
	o, n := diff.GetChange("validation_method")

	return diff.Get(names.AttrStatus).(string) == string(types.CertificateStatusIssued) &&
		o.(string) == string(types.ValidationMethodEmail) &&
		n.(string) == string(types.ValidationMethodDns)
}

// shouldIgnoreValidationMethodChange reports whether EMAIL is configured while a switch to DNS is
// pending. ACM can't cancel a switch, so there's nothing to do until it finishes.
func shouldIgnoreValidationMethodChange(old, new, updateStatus string) bool {
	return old == string(types.ValidationMethodDns) &&
		new == string(types.ValidationMethodEmail) &&
		updateStatus == string(types.UpdateStatusPendingDomainValidation)
}

func isValidationMethodSwitchPending(certificate *types.CertificateDetail) bool {
	v := certificate.UpdateSummary

	return v != nil && v.Type == types.UpdateTypeDomainValidationMethod && v.Status == types.UpdateStatusPendingDomainValidation
}

// certificateValidationMethod returns the method being switched to while a switch is pending, so that it
// isn't requested again, and the method still in use if the switch failed, so that it is.
func certificateValidationMethod(certificate *types.CertificateDetail) string {
	if certificate.Type == types.CertificateTypeAmazonIssued {
		if v := certificate.UpdateSummary; v != nil && v.DomainValidationMethodUpdateSummary != nil {
			switch v.Status {
			case types.UpdateStatusPendingDomainValidation:
				return string(v.DomainValidationMethodUpdateSummary.To)
			case types.UpdateStatusFailed:
				return string(v.DomainValidationMethodUpdateSummary.From)
			}
		}

		for _, v := range certificate.DomainValidationOptions {
			return string(v.ValidationMethod)
		}
	}

	return certificateValidationMethodNone
}

func domainValidationOptionsHash(v any) int {
	m, ok := v.(map[string]any)

	if !ok {
		return 0
	}

	if v, ok := m[names.AttrDomainName].(string); ok {
		return create.StringHashcode(v)
	}

	return 0
}

type resourceGetter interface {
	Get(key string) any
}

func certificateSetPendingRenewal(d resourceGetter) bool {
	if d.Get("renewal_eligibility") != string(types.RenewalEligibilityEligible) {
		return false
	}

	notAfterRaw := d.Get("not_after")
	if notAfterRaw == nil {
		return false
	}
	notAfter, _ := time.Parse(time.RFC3339, notAfterRaw.(string))

	earlyDuration := d.Get("early_renewal_duration").(string)

	duration, null, err := hybridDurationType(earlyDuration).Value()
	if null || err != nil {
		return false
	}

	earlyExpiration := duration.SubFrom(notAfter)

	return time.Now().After(earlyExpiration)
}

func expandCertificateOptions(tfMap map[string]any) *types.CertificateOptions {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.CertificateOptions{}

	if v, ok := tfMap["certificate_transparency_logging_preference"].(string); ok && v != "" {
		apiObject.CertificateTransparencyLoggingPreference = types.CertificateTransparencyLoggingPreference(v)
	}

	if v, ok := tfMap["export"].(string); ok && v != "" {
		apiObject.Export = types.CertificateExport(v)
	}

	return apiObject
}

func flattenCertificateOptions(apiObject *types.CertificateOptions) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap["certificate_transparency_logging_preference"] = apiObject.CertificateTransparencyLoggingPreference

	if apiObject.Export != "" {
		tfMap["export"] = apiObject.Export
	}

	return tfMap
}

func expandDomainValidationOption(tfMap map[string]any) *types.DomainValidationOption {
	if tfMap == nil {
		return nil
	}

	apiObject := &types.DomainValidationOption{}

	if v, ok := tfMap[names.AttrDomainName].(string); ok && v != "" {
		apiObject.DomainName = aws.String(v)
	}

	if v, ok := tfMap["validation_domain"].(string); ok && v != "" {
		apiObject.ValidationDomain = aws.String(v)
	}

	return apiObject
}

func expandDomainValidationOptions(tfList []any) []types.DomainValidationOption {
	if len(tfList) == 0 {
		return nil
	}

	var apiObjects []types.DomainValidationOption

	for _, tfMapRaw := range tfList {
		tfMap, ok := tfMapRaw.(map[string]any)

		if !ok {
			continue
		}

		apiObject := expandDomainValidationOption(tfMap)

		if apiObject == nil {
			continue
		}

		apiObjects = append(apiObjects, *apiObject)
	}

	return apiObjects
}

func flattenDomainValidation(apiObject types.DomainValidation) (map[string]any, []string) {
	tfMap := map[string]any{}
	var tfStrings []string

	if v := apiObject.ResourceRecord; v != nil {
		if v := apiObject.DomainName; v != nil {
			tfMap[names.AttrDomainName] = aws.ToString(v)
		}

		if v := v.Name; v != nil {
			tfMap["resource_record_name"] = aws.ToString(v)
		}

		tfMap["resource_record_type"] = v.Type

		if v := v.Value; v != nil {
			tfMap["resource_record_value"] = aws.ToString(v)
		}
	}

	tfStrings = apiObject.ValidationEmails

	return tfMap, tfStrings
}

func flattenDomainValidations(apiObjects []types.DomainValidation) ([]any, []string) {
	if len(apiObjects) == 0 {
		return nil, nil
	}

	var tfList []any
	var tfStrings []string

	for _, apiObject := range apiObjects {
		v1, v2 := flattenDomainValidation(apiObject)

		if len(v1) > 0 {
			tfList = append(tfList, v1)
		}
		if len(v2) > 0 {
			tfStrings = append(tfStrings, v2...)
		}
	}

	return tfList, tfStrings
}

// pendingDomainValidations returns the DNS validation records of a pending validation method switch in
// the shape that DescribeCertificate uses, which keeps describing email validation until the switch
// succeeds. A domain keeps its requested configuration until then, even once validated.
func pendingDomainValidations(apiObjects []types.DomainValidationSummary) []types.DomainValidation {
	var domainValidations []types.DomainValidation

	for _, apiObject := range apiObjects {
		domainValidation := types.DomainValidation{
			DomainName:       apiObject.DomainName,
			ValidationMethod: types.ValidationMethodDns,
		}

		if config := apiObject.RequestedValidationConfiguration; config != nil {
			if v, ok := config.ValidationChallenge.(*types.ValidationChallengeMemberDnsValidationChallenge); ok {
				domainValidation.ResourceRecord = v.Value.ResourceRecord
			}
		}

		domainValidations = append(domainValidations, domainValidation)
	}

	return domainValidations
}

func flattenUpdateSummary(apiObject *types.UpdateSummary) []any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{
		names.AttrStatus: apiObject.Status,
	}

	if v := apiObject.DomainValidationMethodUpdateSummary; v != nil {
		tfMap["domain_validation_method_update_summary"] = []any{map[string]any{
			"from": v.From,
			"to":   v.To,
		}}
	}

	if v := apiObject.UpdatedAt; v != nil {
		tfMap["updated_at"] = aws.ToTime(v).Format(time.RFC3339)
	}

	return []any{tfMap}
}

func flattenRenewalSummary(apiObject *types.RenewalSummary) map[string]any {
	if apiObject == nil {
		return nil
	}

	tfMap := map[string]any{}

	tfMap["renewal_status"] = apiObject.RenewalStatus
	tfMap["renewal_status_reason"] = apiObject.RenewalStatusReason

	if v := apiObject.UpdatedAt; v != nil {
		tfMap["updated_at"] = aws.ToTime(v).Format(time.RFC3339)
	}

	return tfMap
}

func isChangeNormalizeCertRemoval(oldRaw, newRaw any) bool {
	old, ok := oldRaw.(string)

	if !ok {
		return false
	}

	new, ok := newRaw.(string)

	if !ok {
		return false
	}

	// strip CRs from raw literals. Lifted from go/scanner/scanner.go
	// See https://github.com/golang/go/blob/release-branch.go1.6/src/go/scanner/scanner.go#L479
	stripCR := func(b []byte) []byte {
		c := make([]byte, len(b))
		i := 0
		for _, ch := range b {
			if ch != '\r' {
				c[i] = ch
				i++
			}
		}
		return c[:i]
	}

	newCleanVal := sha1.Sum(stripCR([]byte(strings.TrimSpace(new)))) //nolint:gosec // SHA1 used for backward compatibility with older provider state normalization, not cryptographic security
	return hex.EncodeToString(newCleanVal[:]) == old
}

func findCertificate(ctx context.Context, conn *acm.Client, input *acm.DescribeCertificateInput) (*types.CertificateDetail, error) {
	output, err := conn.DescribeCertificate(ctx, input)

	if errs.IsA[*types.ResourceNotFoundException](err) {
		return nil, &retry.NotFoundError{
			LastError: err,
		}
	}

	if err != nil {
		return nil, err
	}

	if output == nil || output.Certificate == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return output.Certificate, nil
}

func findCertificateByARN(ctx context.Context, conn *acm.Client, arn string) (*types.CertificateDetail, error) {
	input := acm.DescribeCertificateInput{
		CertificateArn: aws.String(arn),
	}

	output, err := findCertificate(ctx, conn, &input)

	if err != nil {
		return nil, err
	}

	if status := output.Status; status == types.CertificateStatusValidationTimedOut {
		return nil, &retry.NotFoundError{
			Message: string(status),
		}
	}

	return output, nil
}

func findCurrentDomainValidations(ctx context.Context, conn *acm.Client, certificate *types.CertificateDetail) ([]types.DomainValidation, error) {
	if !isValidationMethodSwitchPending(certificate) {
		return certificate.DomainValidationOptions, nil
	}

	input := acm.ListCertificateDomainValidationsInput{
		CertificateArn: certificate.CertificateArn,
	}
	var output []types.DomainValidationSummary

	pages := acm.NewListCertificateDomainValidationsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)

		if errs.IsA[*types.ResourceNotFoundException](err) {
			return nil, &retry.NotFoundError{
				LastError: err,
			}
		}

		if err != nil {
			return nil, err
		}

		output = append(output, page.DomainValidationSummaryList...)
	}

	return pendingDomainValidations(output), nil
}

func findCertificateRenewalByARN(ctx context.Context, conn *acm.Client, arn string) (*types.RenewalSummary, error) {
	certificate, err := findCertificateByARN(ctx, conn, arn)

	if err != nil {
		return nil, err
	}

	if certificate.RenewalSummary == nil {
		return nil, tfresource.NewEmptyResultError()
	}

	return certificate.RenewalSummary, nil
}

// statusCertificateDomainValidationsAvailable reports whether ACM has assigned what's needed to validate
// the certificate. switching must be true after requesting a validation method switch.
func statusCertificateDomainValidationsAvailable(conn *acm.Client, arn string, switching bool) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		certificate, err := findCertificateByARN(ctx, conn, arn)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		if switching {
			// Until UpdateSummary appears, the certificate looks as it did before the request.
			if certificate.UpdateSummary == nil {
				return certificate, strconv.FormatBool(false), nil
			}

			if certificate.UpdateSummary.Status == types.UpdateStatusFailed {
				return nil, "", errors.New("validation method switch failed")
			}

			domainValidations, err := findCurrentDomainValidations(ctx, conn, certificate)

			if err != nil {
				return nil, "", err
			}

			available := len(domainValidations) > 0 && !slices.ContainsFunc(domainValidations, func(v types.DomainValidation) bool {
				return v.ResourceRecord == nil
			})

			return certificate, strconv.FormatBool(available), nil
		}

		domainValidationsAvailable := true

		switch certificate.Type {
		case types.CertificateTypeAmazonIssued:
			domainValidationsAvailable = false

			for _, v := range certificate.DomainValidationOptions {
				if v.ResourceRecord != nil || len(v.ValidationEmails) > 0 || (v.ValidationStatus == types.DomainStatusSuccess) {
					domainValidationsAvailable = true

					break
				}
			}

		case types.CertificateTypePrivate:
			// While ACM PRIVATE certificates do not need to be validated, there is a slight delay for
			// the API to fill in all certificate details, which is during the PENDING_VALIDATION status.
			if certificate.Status == types.CertificateStatusPendingValidation {
				domainValidationsAvailable = false
			}
		}

		return certificate, strconv.FormatBool(domainValidationsAvailable), nil
	}
}

func waitCertificateDomainValidationsAvailable(ctx context.Context, conn *acm.Client, arn string, switching bool, timeout time.Duration) (*types.CertificateDetail, error) { //nolint:unparam
	stateConf := &retry.StateChangeConf{
		Target:  []string{strconv.FormatBool(true)},
		Refresh: statusCertificateDomainValidationsAvailable(conn, arn, switching),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*types.CertificateDetail); ok {
		return output, err
	}

	return nil, err
}

func statusCertificateRenewal(conn *acm.Client, arn string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findCertificateRenewalByARN(ctx, conn, arn)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, string(output.RenewalStatus), nil
	}
}

func waitCertificateRenewed(ctx context.Context, conn *acm.Client, arn string, timeout time.Duration) (*types.RenewalSummary, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(types.RenewalStatusPendingAutoRenewal),
		Target:  enum.Slice(types.RenewalStatusSuccess),
		Refresh: statusCertificateRenewal(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*types.RenewalSummary); ok {
		if output.RenewalStatus == types.RenewalStatusFailed {
			retry.SetLastError(err, errors.New(string(output.RenewalStatusReason)))
		}

		return output, err
	}

	return nil, err
}

var validateHybridDuration = validation.AnyDiag(
	sdktypes.ValidateDuration,
	sdktypes.ValidateRFC3339Duration,
)

type hybridDurationType string

func (d hybridDurationType) IsNull() bool {
	return d == ""
}

func (d hybridDurationType) Value() (hybridDurationValue, bool, error) {
	if d.IsNull() {
		return nil, true, nil
	}

	value, err := parseHybridDuration(string(d))
	if err != nil {
		return nil, false, err
	}
	return value, false, nil
}

type hybridDurationValue interface {
	SubFrom(time.Time) time.Time
}

func parseHybridDuration(s string) (hybridDurationValue, error) {
	if duration, err := duration.Parse(s); err == nil {
		return rfc3339HybridDurationValue{d: duration}, nil
	}
	if duration, err := time.ParseDuration(s); err == nil {
		return goHybridDurationValue{d: duration}, nil
	}
	return nil, fmt.Errorf("unable to parse: %q", s)
}

type rfc3339HybridDurationValue struct {
	d duration.Duration
}

func (v rfc3339HybridDurationValue) SubFrom(t time.Time) time.Time {
	return duration.Sub(t, v.d)
}

type goHybridDurationValue struct {
	d time.Duration
}

func (v goHybridDurationValue) SubFrom(t time.Time) time.Time {
	return t.Add(-v.d)
}
