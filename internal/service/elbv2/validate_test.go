// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package elbv2_test

import (
	"testing"

	awstypes "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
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

func TestValidSANURIFilterValue(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		matchType string
		value     string
		wantErr   bool
	}{
		"exact with scheme":        {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypeExact), value: "spiffe://example.com/workload"},
		"exact scheme only":        {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypeExact), value: "spiffe:"},
		"exact scheme punctuation": {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypeExact), value: "a+b-c.d:x"},
		"exact without colon":      {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypeExact), value: "spiffe", wantErr: true},
		"prefix without colon":     {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypePrefix), value: "spiffe"},
		"prefix with scheme":       {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypePrefix), value: "spiffe://example.com/"},
		"leading digit":            {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypePrefix), value: "1spiffe://x", wantErr: true},
		"underscore in scheme":     {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypePrefix), value: "spiffe_id://x", wantErr: true},
		"space in scheme":          {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypePrefix), value: "sp iffe", wantErr: true},
		"underscore after colon":   {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypeExact), value: "urn:my_id"},
		"leading colon":            {matchType: string(awstypes.ClientCertificateIdentityFilterMatchTypePrefix), value: ":x", wantErr: true},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := tfelbv2.ValidSANURIFilterValue(testCase.matchType, testCase.value)
			if got := err != nil; got != testCase.wantErr {
				t.Errorf("ValidSANURIFilterValue(%q, %q) error = %v, wantErr %t", testCase.matchType, testCase.value, err, testCase.wantErr)
			}
		})
	}
}
