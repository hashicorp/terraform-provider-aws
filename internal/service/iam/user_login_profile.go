// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// DONOTCOPY: Copying old resources spreads bad habits. Use skaff instead.

package iam

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"log"
	"math/big"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	awstypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/hashicorp/aws-sdk-go-base/v2/tfawserr"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @SDKResource("aws_iam_user_login_profile", name="User Login Profile")
func resourceUserLoginProfile() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceUserLoginProfileCreate,
		ReadWithoutTimeout:   resourceUserLoginProfileRead,
		UpdateWithoutTimeout: resourceUserLoginProfileUpdate,
		DeleteWithoutTimeout: resourceUserLoginProfileDelete,

		Importer: &schema.ResourceImporter{
			StateContext: func(ctx context.Context, d *schema.ResourceData, meta any) ([]*schema.ResourceData, error) {
				d.Set("encrypted_password", "")
				d.Set("key_fingerprint", "")
				return []*schema.ResourceData{d}, nil
			},
		},

		SchemaFunc: func() map[string]*schema.Schema {
			return map[string]*schema.Schema{
				"user": {
					Type:     schema.TypeString,
					Required: true,
					ForceNew: true,
				},
				"pgp_key": {
					Type:     schema.TypeString,
					Optional: true,
					ForceNew: true,
				},
				"password_reset_required": {
					Type:     schema.TypeBool,
					Optional: true,
					Computed: true,
					ForceNew: true,
				},
				"password_length": {
					Type:         schema.TypeInt,
					Optional:     true,
					Default:      20,
					ForceNew:     true,
					ValidateFunc: validation.IntBetween(5, 128),
				},
				"max_signin_session_duration": {
					Type:         schema.TypeInt,
					Optional:     true,
					Computed:     true,
					ValidateFunc: validation.IntBetween(3600, 7776000),
				},

				"key_fingerprint": {
					Type:     schema.TypeString,
					Computed: true,
				},
				"encrypted_password": {
					Type:     schema.TypeString,
					Computed: true,
				},
				names.AttrPassword: {
					Type:      schema.TypeString,
					Computed:  true,
					Sensitive: true,
				},
			}
		},
	}
}

const (
	charLower   = "abcdefghijklmnopqrstuvwxyz"
	charUpper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	charNumbers = "0123456789"
	charSymbols = "!@#$%^&*()_+-=[]{}|'"
)

// generatePassword generates a random password of a given length, matching the
// most restrictive iam password policy.
func generatePassword(length int) (string, error) {
	const charset = charLower + charUpper + charNumbers + charSymbols

	result := make([]byte, length)
	charsetSize := big.NewInt(int64(len(charset)))

	// rather than trying to artificially add specific characters from each
	// class to the password to match the policy, we generate passwords
	// randomly and reject those that don't match.
	//
	// Even in the worst case, this tends to take less than 10 tries to find a
	// matching password. Any sufficiently long password is likely to succeed
	// on the first try
	for range 100000 {
		for i := range result {
			r, err := rand.Int(rand.Reader, charsetSize)
			if err != nil {
				return "", err
			}
			if !r.IsInt64() {
				return "", errors.New("rand.Int() not representable as an Int64")
			}

			result[i] = charset[r.Int64()]
		}

		if !checkPwdPolicy(result) {
			continue
		}

		return string(result), nil
	}

	return "", errors.New("failed to generate acceptable password")
}

// Check the generated password contains all character classes listed in the
// IAM password policy.
func checkPwdPolicy(pass []byte) bool {
	return (bytes.ContainsAny(pass, charLower) &&
		bytes.ContainsAny(pass, charNumbers) &&
		bytes.ContainsAny(pass, charSymbols) &&
		bytes.ContainsAny(pass, charUpper))
}

func resourceUserLoginProfileCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)
	username := d.Get("user").(string)

	passwordLength := d.Get("password_length").(int)
	initialPassword, err := generatePassword(passwordLength)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating IAM User Login Profile for %q: %s", username, err)
	}

	request := &iam.CreateLoginProfileInput{
		UserName:              aws.String(username),
		Password:              aws.String(initialPassword),
		PasswordResetRequired: d.Get("password_reset_required").(bool),
	}

	if v, ok := d.GetOk("max_signin_session_duration"); ok {
		request.MaxSigninSessionDuration = aws.Int32(int32(v.(int)))
	}

	createResp, err := conn.CreateLoginProfile(ctx, request)
	if err != nil {
		return sdkdiag.AppendErrorf(diags, "creating IAM User Login Profile for %q: %s", username, err)
	}

	d.SetId(aws.ToString(createResp.LoginProfile.UserName))

	if v, ok := d.GetOk("pgp_key"); ok {
		encryptionKey, err := retrieveGPGKey(v.(string))
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "creating IAM User Login Profile for %q: %s", username, err)
		}

		fingerprint, encrypted, err := encryptValue(encryptionKey, initialPassword, "Password")
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "creating IAM User Login Profile for %q: %s", username, err)
		}

		d.Set("key_fingerprint", fingerprint)
		d.Set("encrypted_password", encrypted)
	} else {
		d.Set(names.AttrPassword, initialPassword)
	}

	return append(diags, resourceUserLoginProfileRead(ctx, d, meta)...)
}

func resourceUserLoginProfileRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)

	input := &iam.GetLoginProfileInput{
		UserName: aws.String(d.Id()),
	}

	var output *iam.GetLoginProfileOutput

	err := tfresource.Retry(ctx, propagationTimeout, func(ctx context.Context) *tfresource.RetryError {
		var err error

		output, err = conn.GetLoginProfile(ctx, input)

		if d.IsNewResource() && errs.IsA[*awstypes.NoSuchEntityException](err) {
			return tfresource.RetryableError(err)
		}

		if err != nil {
			return tfresource.NonRetryableError(err)
		}

		return nil
	})

	if !d.IsNewResource() && errs.IsA[*awstypes.NoSuchEntityException](err) {
		log.Printf("[WARN] IAM User Login Profile (%s) not found, removing from state", d.Id())
		d.SetId("")
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "reading IAM User Login Profile (%s): %s", d.Id(), err)
	}

	if output == nil || output.LoginProfile == nil {
		return sdkdiag.AppendErrorf(diags, "reading IAM User Login Profile (%s): empty response", d.Id())
	}

	d.Set("max_signin_session_duration", output.LoginProfile.MaxSigninSessionDuration)
	d.Set("user", output.LoginProfile.UserName)
	return diags
}

func resourceUserLoginProfileUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)

	if d.HasChange("max_signin_session_duration") {
		input := iam.UpdateLoginProfileInput{
			MaxSigninSessionDuration: aws.Int32(int32(d.Get("max_signin_session_duration").(int))),
			UserName:                 aws.String(d.Id()),
		}

		_, err := tfresource.RetryWhenIsA[any, *awstypes.EntityTemporarilyUnmodifiableException](ctx, propagationTimeout, func(ctx context.Context) (any, error) {
			return conn.UpdateLoginProfile(ctx, &input)
		})
		if err != nil {
			return sdkdiag.AppendErrorf(diags, "updating IAM User Login Profile (%s): %s", d.Id(), err)
		}
	}

	return append(diags, resourceUserLoginProfileRead(ctx, d, meta)...)
}

func resourceUserLoginProfileDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).IAMClient(ctx)

	input := &iam.DeleteLoginProfileInput{
		UserName: aws.String(d.Id()),
	}

	log.Printf("[DEBUG] Deleting IAM User Login Profile (%s): %v", d.Id(), input)
	// Handle IAM eventual consistency
	err := tfresource.Retry(ctx, propagationTimeout, func(ctx context.Context) *tfresource.RetryError {
		_, err := conn.DeleteLoginProfile(ctx, input)

		var nse *awstypes.NoSuchEntityException
		if tfawserr.ErrCodeEquals(err, nse.ErrorCode()) {
			return nil
		}

		// EntityTemporarilyUnmodifiable: Login Profile for User XXX cannot be modified while login profile is being created.
		var etu *awstypes.EntityTemporarilyUnmodifiableException
		if tfawserr.ErrCodeEquals(err, etu.ErrorCode()) {
			return tfresource.RetryableError(err)
		}

		if err != nil {
			return tfresource.NonRetryableError(err)
		}

		return nil
	})

	if errs.IsA[*awstypes.NoSuchEntityException](err) {
		return diags
	}

	if err != nil {
		return sdkdiag.AppendErrorf(diags, "deleting IAM User Login Profile (%s): %s", d.Id(), err)
	}

	return diags
}
