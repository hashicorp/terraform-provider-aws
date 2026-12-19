// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbv2_test

import (
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-provider-aws/internal/acctest"
	tfelbv2 "github.com/hashicorp/terraform-provider-aws/internal/service/elbv2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func TestValidName(t *testing.T) {
	t.Parallel()

	validNames := []string{
		"tf-test-elb",
	}

	for _, s := range validNames {
		_, errors := tfelbv2.ValidName(s, names.AttrName)
		if len(errors) > 0 {
			t.Fatalf("%q should be a valid ELB name: %v", s, errors)
		}
	}

	invalidNames := []string{
		"tf.test.elb.1",
		"tf-test-elb-tf-test-elb-tf-test-elb",
		"-tf-test-elb",
		"tf-test-elb-",
		"internal-tf-test-elb",
	}

	for _, s := range invalidNames {
		_, errors := tfelbv2.ValidName(s, names.AttrName)
		if len(errors) == 0 {
			t.Fatalf("%q should not be a valid ELB name: %v", s, errors)
		}
	}
}

func TestValidNamePrefix(t *testing.T) {
	t.Parallel()

	validNamePrefixes := []string{
		"test-",
	}

	for _, s := range validNamePrefixes {
		_, errors := tfelbv2.ValidNamePrefix(s, names.AttrNamePrefix)
		if len(errors) > 0 {
			t.Fatalf("%q should be a valid ELB name prefix: %v", s, errors)
		}
	}

	invalidNamePrefixes := []string{
		"tf.test.elb.",
		"tf-test",
		"-test",
		"internal-",
	}

	for _, s := range invalidNamePrefixes {
		_, errors := tfelbv2.ValidNamePrefix(s, names.AttrNamePrefix)
		if len(errors) == 0 {
			t.Fatalf("%q should not be a valid ELB name prefix: %v", s, errors)
		}
	}
}

func TestValidTargetGroupName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		Value    string
		ErrCount int
	}{
		{
			Value:    "tf.test.elb.target.1",
			ErrCount: 1,
		},
		{
			Value:    "-tf-test-target",
			ErrCount: 1,
		},
		{
			Value:    "tf-test-target-",
			ErrCount: 1,
		},
		{
			Value:    acctest.RandStringFromCharSet(t, 33, acctest.CharSetAlpha),
			ErrCount: 1,
		},
	}
	for _, tc := range cases {
		_, errors := tfelbv2.ValidTargetGroupName(tc.Value, "aws_lb_target_group")
		if len(errors) != tc.ErrCount {
			t.Fatalf("Expected the AWS LB Target Group Name to trigger a validation error for %q", tc.Value)
		}
	}
}

func TestValidTargetGroupNamePrefix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		Value    string
		ErrCount int
	}{
		{
			Value:    "tf.lb",
			ErrCount: 1,
		},
		{
			Value:    "-tf-lb",
			ErrCount: 1,
		},
		{
			Value:    acctest.RandStringFromCharSet(t, 32, acctest.CharSetAlpha),
			ErrCount: 1,
		},
	}
	for _, tc := range cases {
		_, errors := tfelbv2.ValidTargetGroupNamePrefix(tc.Value, "aws_lb_target_group")
		if len(errors) != tc.ErrCount {
			t.Fatalf("Expected the AWS LB Target Group Name to trigger a validation error for %q", tc.Value)
		}
	}
}

func TestMutualAuthPlantimeValidate(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		mutualAuth    cty.Value
		wantDiagCount int
	}{
		"off with null siblings": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationOff),
				"advertise_trust_store_ca_names":   cty.NullVal(cty.String),
				"ignore_client_certificate_expiry": cty.NullVal(cty.Bool),
				"trust_store_arn":                  cty.NullVal(cty.String),
			}),
		},
		"off with zero-valued siblings from ignore_changes": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationOff),
				"advertise_trust_store_ca_names":   cty.StringVal(""),
				"ignore_client_certificate_expiry": cty.False,
				"trust_store_arn":                  cty.StringVal(""),
			}),
		},
		"passthrough with zero-valued siblings from ignore_changes": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationPassthrough),
				"advertise_trust_store_ca_names":   cty.StringVal(""),
				"ignore_client_certificate_expiry": cty.False,
				"trust_store_arn":                  cty.StringVal(""),
			}),
		},
		"off with advertise on": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationOff),
				"advertise_trust_store_ca_names":   cty.StringVal("on"),
				"ignore_client_certificate_expiry": cty.NullVal(cty.Bool),
				"trust_store_arn":                  cty.NullVal(cty.String),
			}),
			wantDiagCount: 1,
		},
		"off with advertise off": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationOff),
				"advertise_trust_store_ca_names":   cty.StringVal("off"),
				"ignore_client_certificate_expiry": cty.NullVal(cty.Bool),
				"trust_store_arn":                  cty.NullVal(cty.String),
			}),
			wantDiagCount: 1,
		},
		"off with ignore_client_certificate_expiry true": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationOff),
				"advertise_trust_store_ca_names":   cty.NullVal(cty.String),
				"ignore_client_certificate_expiry": cty.True,
				"trust_store_arn":                  cty.NullVal(cty.String),
			}),
			wantDiagCount: 1,
		},
		"off with trust_store_arn": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationOff),
				"advertise_trust_store_ca_names":   cty.NullVal(cty.String),
				"ignore_client_certificate_expiry": cty.NullVal(cty.Bool),
				"trust_store_arn":                  cty.StringVal("arn:aws:elasticloadbalancing:us-east-1:123456789012:truststore/test/1234567890abcdef"), //lintignore:AWSAT003,AWSAT005
			}),
			wantDiagCount: 1,
		},
		"passthrough with all siblings set": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationPassthrough),
				"advertise_trust_store_ca_names":   cty.StringVal("on"),
				"ignore_client_certificate_expiry": cty.True,
				"trust_store_arn":                  cty.StringVal("arn:aws:elasticloadbalancing:us-east-1:123456789012:truststore/test/1234567890abcdef"), //lintignore:AWSAT003,AWSAT005
			}),
			wantDiagCount: 3,
		},
		"verify with trust_store_arn": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationVerify),
				"advertise_trust_store_ca_names":   cty.StringVal("off"),
				"ignore_client_certificate_expiry": cty.False,
				"trust_store_arn":                  cty.StringVal("arn:aws:elasticloadbalancing:us-east-1:123456789012:truststore/test/1234567890abcdef"), //lintignore:AWSAT003,AWSAT005
			}),
		},
		"verify without trust_store_arn": {
			mutualAuth: cty.ObjectVal(map[string]cty.Value{
				names.AttrMode:                     cty.StringVal(tfelbv2.MutualAuthenticationVerify),
				"advertise_trust_store_ca_names":   cty.NullVal(cty.String),
				"ignore_client_certificate_expiry": cty.NullVal(cty.Bool),
				"trust_store_arn":                  cty.NullVal(cty.String),
			}),
			wantDiagCount: 1,
		},
	}

	path := cty.GetAttrPath("mutual_authentication").IndexInt(0)

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var diags diag.Diagnostics
			tfelbv2.MutualAuthPlantimeValidate(path, tc.mutualAuth, &diags)

			if got, want := len(diags), tc.wantDiagCount; got != want {
				t.Errorf("got %d diagnostics (%v), want %d", got, diags, want)
			}
		})
	}
}
