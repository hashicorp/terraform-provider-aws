// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package acm

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	"github.com/aws/aws-sdk-go-v2/service/acm/types"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_acm_certificate_validation", name="Certificate Validation")
// @ArnIdentity("certificate_arn")
// @NoImport
// @Testing(preIdentityVersion="v6.42.0")
// @Testing(checkDestroyNoop=true)
// @Testing(acmRootDomainTfVar="rootDomain")
// @Testing(acmSubdomainTfVar="rootDomain;domainName")
// @Testing(identityTest=false)
func resourceCertificateValidation() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceCertificateValidationCreate,
		ReadWithoutTimeout:   resourceCertificateValidationRead,
		DeleteWithoutTimeout: schema.NoopContext,

		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(75 * time.Minute),
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				names.AttrCertificateARN: {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"validation_record_fqdns": {
					Type:     schema.TypeSet,
					Optional: true,
					ForceNew: true,
					Elem:     &schema.Schema{Type: schema.TypeString},
				},
			}
		},
	}
}

func resourceCertificateValidationCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ACMClient(ctx)

	arn := d.Get(names.AttrCertificateARN).(string)
	certificate, err := findCertificateByARN(ctx, conn, arn)

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ACM Certificate (%s): %s", arn, err)
	}

	if v := certificate.Type; v != types.CertificateTypeAmazonIssued {
		return sdkdiag.AppendErrorf(diags, "ACM Certificate (%s) has type %s, no validation necessary", arn, v)
	}

	if v, ok := d.GetOk("validation_record_fqdns"); ok && v.(*schema.Set).Len() > 0 {
		fqdns := make(map[string]types.DomainValidation)

		domainValidations, err := findCurrentDomainValidations(ctx, conn, certificate)

		if err != nil {
			return sdkdiag.AppendErrorf(diags, "reading ACM Certificate (%s) domain validations: %s", arn, err)
		}

		for _, domainValidation := range domainValidations {
			if v := domainValidation.ValidationMethod; v != types.ValidationMethodDns {
				return sdkdiag.AppendErrorf(diags, "validation_record_fqdns is not valid for %s validation", v)
			}

			if v := domainValidation.ResourceRecord; v != nil {
				if v := aws.ToString(v.Name); v != "" {
					fqdns[strings.TrimSuffix(v, ".")] = domainValidation
				}
			}
		}

		for _, v := range v.(*schema.Set).List() {
			delete(fqdns, strings.TrimSuffix(v.(string), "."))
		}

		if len(fqdns) > 0 {
			var errs []error

			for fqdn, domainValidation := range fqdns {
				errs = append(errs, fmt.Errorf("missing %s DNS validation record: %s", aws.ToString(domainValidation.DomainName), fqdn))
			}

			return sdkdiag.AppendFromErr(diags, errors.Join(errs...))
		}
	}

	// A certificate whose validation method is being switched is already issued, so wait for the switch
	// instead.
	if isValidationMethodSwitchPending(certificate) {
		if _, err := waitCertificateValidationMethodUpdated(ctx, conn, arn, d.Timeout(schema.TimeoutCreate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for ACM Certificate (%s) validation method switch: %s", arn, err)
		}
	} else {
		if _, err := waitCertificateIssued(ctx, conn, arn, d.Timeout(schema.TimeoutCreate)); err != nil {
			return sdkdiag.AppendErrorf(diags, "waiting for ACM Certificate (%s) to be issued: %s", arn, err)
		}
	}

	d.SetId(aws.ToTime(certificate.IssuedAt).String())

	return append(diags, resourceCertificateValidationRead(ctx, d, meta)...)
}

func resourceCertificateValidationRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics

	conn := meta.(*conns.AWSClient).ACMClient(ctx)

	arn := d.Get(names.AttrCertificateARN).(string)
	certificate, err := findCertificateValidationByARN(ctx, conn, arn)

	if !d.IsNewResource() && retry.NotFound(err) {
		log.Printf("[WARN] ACM Certificate %s not found, removing from state", arn)
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading ACM Certificate (%s): %s", arn, err)
	}

	d.Set(names.AttrCertificateARN, certificate.CertificateArn)

	return diags
}

func findCertificateValidationByARN(ctx context.Context, conn *acm.Client, arn string) (*types.CertificateDetail, error) {
	output, err := findCertificateByARN(ctx, conn, arn)

	if err != nil {
		return nil, err
	}

	if status := output.Status; status != types.CertificateStatusIssued {
		return nil, &retry.NotFoundError{
			Message: string(status),
		}
	}

	return output, nil
}

func statusCertificate(conn *acm.Client, arn string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		input := acm.DescribeCertificateInput{
			CertificateArn: aws.String(arn),
		}

		output, err := findCertificate(ctx, conn, &input)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		return output, string(output.Status), nil
	}
}

func waitCertificateIssued(ctx context.Context, conn *acm.Client, arn string, timeout time.Duration) (*types.CertificateDetail, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(types.CertificateStatusPendingValidation),
		Target:  enum.Slice(types.CertificateStatusIssued),
		Refresh: statusCertificate(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*types.CertificateDetail); ok {
		switch output.Status {
		case types.CertificateStatusFailed:
			retry.SetLastError(err, errors.New(string(output.FailureReason)))
		case types.CertificateStatusRevoked:
			retry.SetLastError(err, errors.New(string(output.RevocationReason)))
		}

		return output, err
	}

	return nil, err
}

func statusCertificateValidationMethodUpdate(conn *acm.Client, arn string) retry.StateRefreshFunc {
	return func(ctx context.Context) (any, string, error) {
		output, err := findCertificateByARN(ctx, conn, arn)

		if retry.NotFound(err) {
			return nil, "", nil
		}

		if err != nil {
			return nil, "", err
		}

		if output.UpdateSummary == nil {
			return nil, "", nil
		}

		return output, string(output.UpdateSummary.Status), nil
	}
}

func waitCertificateValidationMethodUpdated(ctx context.Context, conn *acm.Client, arn string, timeout time.Duration) (*types.CertificateDetail, error) {
	stateConf := &retry.StateChangeConf{
		Pending: enum.Slice(types.UpdateStatusPendingDomainValidation),
		Target:  enum.Slice(types.UpdateStatusSuccess),
		Refresh: statusCertificateValidationMethodUpdate(conn, arn),
		Timeout: timeout,
	}

	outputRaw, err := stateConf.WaitForStateContext(ctx)

	if output, ok := outputRaw.(*types.CertificateDetail); ok {
		return output, err
	}

	return nil, err
}
