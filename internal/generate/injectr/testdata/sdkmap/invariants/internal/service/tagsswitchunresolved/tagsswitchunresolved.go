// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package tagsswitchunresolved

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
)

const fooResourceType = "Foo"

type servicePackage struct{}

// An unresolved switch has every clause walked.
func (p *servicePackage) ListTags(ctx context.Context, meta any, identifier, resourceType string) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	listNonLiteralCase(ctx, conn, resourceType)
	listNonStringCase(ctx, conn, resourceType)

	// Unresolved for Foo, which falls through.
	switch resourceType {
	case "Foo":
		conn.ListFooTags(ctx, &invariants.ListFooTagsInput{})
		fallthrough
	case "Bar":
		conn.ListBarTags(ctx, &invariants.ListBarTagsInput{})
	default:
		conn.ListDefaultTags(ctx, &invariants.ListDefaultTagsInput{})
	}

	return nil
}

// Unresolved for Bar, whose default falls through.
func (p *servicePackage) UpdateTags(ctx context.Context, meta any, identifier, resourceType string, oldTags, newTags any) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	switch resourceType {
	case "Foo":
		conn.TagFoo(ctx, &invariants.TagFooInput{})
	default:
		conn.TagDefault(ctx, &invariants.TagDefaultInput{})
		fallthrough
	case "Baz":
		conn.TagBaz(ctx, &invariants.TagBazInput{})
	}

	return nil
}

// Unresolved: a case isn't a literal.
func listNonLiteralCase(ctx context.Context, conn *invariants.Client, resourceType string) {
	switch resourceType {
	case fooResourceType:
		conn.ListNonLiteralFooTags(ctx, &invariants.ListNonLiteralFooTagsInput{})
	case "Bar":
		conn.ListNonLiteralBarTags(ctx, &invariants.ListNonLiteralBarTagsInput{})
	}
}

// Unresolved: a case isn't a string.
func listNonStringCase(ctx context.Context, conn *invariants.Client, resourceType string) {
	switch resourceType {
	case "Foo":
		conn.ListNonStringFooTags(ctx, &invariants.ListNonStringFooTagsInput{})
	case 1:
		conn.ListNonStringOneTags(ctx, &invariants.ListNonStringOneTagsInput{})
	}
}

// @SDKResource("aws_tagsswitchunresolved_foo", name="Foo")
// @Tags(identifierAttribute="arn", resourceType="Foo")
func resourceFoo() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource("aws_tagsswitchunresolved_bar", name="Bar")
// @Tags(identifierAttribute="arn", resourceType="Bar")
func resourceBar() *schema.Resource {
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
