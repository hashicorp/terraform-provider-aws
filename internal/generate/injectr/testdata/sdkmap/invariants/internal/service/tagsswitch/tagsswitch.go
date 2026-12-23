// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package tagsswitch

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
)

type servicePackage struct{}

// The init statement is always walked.
func (p *servicePackage) ListTags(ctx context.Context, meta any, identifier, resourceType string) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	var err error
	switch _, err = conn.PrepareTags(ctx, &invariants.PrepareTagsInput{}); resourceType {
	case "Empty":
	case "Before":
		_, err = conn.ListBeforeTags(ctx, &invariants.ListBeforeTagsInput{})
		fallthrough
	case "After":
		_, err = conn.ListAfterTags(ctx, &invariants.ListAfterTagsInput{})
	default:
		_, err = conn.ListDefaultTags(ctx, &invariants.ListDefaultTagsInput{})
	case "AfterDefault":
		_, err = conn.ListAfterDefaultTags(ctx, &invariants.ListAfterDefaultTagsInput{})
	}

	return err
}

// No default.
func (p *servicePackage) UpdateTags(ctx context.Context, meta any, identifier, resourceType string, oldTags, newTags any) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	switch resourceType {
	case "After":
		_, err := conn.TagAfter(ctx, &invariants.TagAfterInput{})
		return err
	}

	return nil
}

// An empty matching case runs nothing.
//
// @SDKResource("aws_tagsswitch_empty", name="Empty")
// @Tags(identifierAttribute="arn", resourceType="Empty")
func resourceEmpty() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// Before falls through into After, which alone is walked.
//
// @SDKResource("aws_tagsswitch_after", name="After")
// @Tags(identifierAttribute="arn", resourceType="After")
func resourceAfter() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// Matches a case after default.
//
// @SDKResource("aws_tagsswitch_after_default", name="After Default")
// @Tags(identifierAttribute="arn", resourceType="AfterDefault")
func resourceAfterDefault() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// Matches no case.
//
// @SDKResource("aws_tagsswitch_other", name="Other")
// @Tags(identifierAttribute="arn", resourceType="Other")
func resourceOther() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

func resourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	input := invariants.GetResourceInput{}
	if _, err := conn.GetResource(ctx, &input); err != nil {
		return diag.FromErr(err)
	}

	return diags
}
