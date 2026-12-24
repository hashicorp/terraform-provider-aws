// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package customizediff

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
	"github.com/example/diff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
)

// No functions.
//
// @SDKResource("aws_customizediff_empty_combinator", name="Empty Combinator")
func resourceEmptyCombinator() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: customdiff.All(),
	}
}

// An ordinary function reference.
//
// @SDKResource("aws_customizediff_uncalled_combinator", name="Uncalled Combinator")
func resourceUncalledCombinator() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: customdiff.All,
	}
}

// Not flattened, but analyzed.
//
// @SDKResource("aws_customizediff_other_package_combinator", name="Other Package Combinator")
func resourceOtherPackageCombinator() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: diff.All(first, second),
	}
}

// @SDKResource("aws_customizediff_unqualified_combinator", name="Unqualified Combinator")
func resourceUnqualifiedCombinator() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: All(first, second),
	}
}

// Flattened in order.
//
// @SDKResource("aws_customizediff_deeply_nested", name="Deeply Nested")
func resourceDeeplyNested() *schema.Resource {
	return &schema.Resource{
		CustomizeDiff: customdiff.Sequence(
			customdiff.All(customdiff.Sequence(first), second),
			customdiff.All(),
			third,
		),
	}
}

func first(ctx context.Context, d *schema.ResourceDiff, meta any) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)
	_, err := conn.CheckFirst(ctx, &invariants.CheckFirstInput{})
	return err
}

func second(ctx context.Context, d *schema.ResourceDiff, meta any) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)
	_, err := conn.CheckSecond(ctx, &invariants.CheckSecondInput{})
	return err
}

func third(ctx context.Context, d *schema.ResourceDiff, meta any) error {
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)
	_, err := conn.CheckThird(ctx, &invariants.CheckThirdInput{})
	return err
}
