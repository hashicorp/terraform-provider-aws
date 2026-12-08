// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package annotations

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
)

// Recognized annotations.

// @SDKResource("aws_annotations_quoted", name="Quoted")
func resourceQuoted() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource(name="Named First", "aws_annotations_named_first")
func resourceNamedFirst() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// Two type names around an unrelated annotation.
//
// @SDKResource("aws_annotations_among_others_first", name="Among Others")
// @Region(global=true)
// @SDKResource("aws_annotations_among_others_second", name="Among Others")
func resourceAmongOthers() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// A data source reports only Read.
//
// @SDKDataSource("aws_annotations_data_source_annotation", name="Data Source Annotation")
func resourceDataSourceAnnotation() *schema.Resource {
	return &schema.Resource{
		CreateWithoutTimeout: resourceCreate,
		ReadWithoutTimeout:   resourceRead,
	}
}

// Ignored annotations.

// @SDKResource("aws_annotations_text_after", name="Text After") is the resource.
func resourceTextAfter() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource
func resourceNoArguments() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource()
func resourceEmptyArguments() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource(name="Only Named")
func resourceOnlyNamed() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource("annotations_no_prefix", name="No Prefix")
func resourceNoPrefix() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource("aws_annotations_Uppercase", name="Uppercase")
func resourceUppercase() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @SDKResource("aws_annotations_trailing_underscore_", name="Trailing Underscore")
func resourceTrailingUnderscore() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// Only the first positional argument can be the type name.
//
// @SDKResource("annotations_invalid_first", "aws_annotations_valid_second", name="Invalid First")
func resourceInvalidFirst() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

// @Tags(identifierAttribute="arn")
func resourceTagsOnly() *schema.Resource {
	return &schema.Resource{ReadWithoutTimeout: resourceRead}
}

func resourceCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	var diags diag.Diagnostics
	conn := meta.(*conns.AWSClient).InvariantsClient(ctx)

	input := invariants.CreateResourceInput{}
	if _, err := conn.CreateResource(ctx, &input); err != nil {
		return diag.FromErr(err)
	}

	return diags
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
