// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package tagsannotations

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
)

type servicePackage struct{}

// The branch walked shows each resource's tags resource type.
func (p *servicePackage) ListTags(ctx context.Context, meta any, identifier, resourceType string) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	var err error
	switch resourceType {
	case "First":
		_, err = conn.ListFirstTags(ctx, &invariants.ListFirstTagsInput{})
	case "Second":
		_, err = conn.ListSecondTags(ctx, &invariants.ListSecondTagsInput{})
	default:
		_, err = conn.ListTagsForResource(ctx, &invariants.ListTagsForResourceInput{})
	}

	return err
}

func (p *servicePackage) UpdateTags(ctx context.Context, meta any, identifier, resourceType string, oldTags, newTags any) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	var err error
	switch resourceType {
	case "First":
		_, err = conn.TagFirst(ctx, &invariants.TagFirstInput{})
	case "Second":
		_, err = conn.TagSecond(ctx, &invariants.TagSecondInput{})
	default:
		_, err = conn.TagResource(ctx, &invariants.TagResourceInput{})
	}

	return err
}

// @SDKResource("aws_tagsannotations_reversed", name="Reversed")
// @Tags(resourceType="First", identifierAttribute="arn")
func resourceReversed() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// Untagged without identifierAttribute.
//
// @SDKResource("aws_tagsannotations_resource_type_only", name="Resource Type Only")
// @Tags(resourceType="First")
func resourceResourceTypeOnly() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// The later resourceType wins.
//
// @SDKResource("aws_tagsannotations_replaced", name="Replaced")
// @Tags(identifierAttribute="arn", resourceType="First")
// @Tags(resourceType="Second")
func resourceReplaced() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// Still tagged. With no resourceType, every branch is walked.
//
// @SDKResource("aws_tagsannotations_bare_after", name="Bare After")
// @Tags(identifierAttribute="arn")
// @Tags
func resourceBareAfter() *schema.Resource {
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
