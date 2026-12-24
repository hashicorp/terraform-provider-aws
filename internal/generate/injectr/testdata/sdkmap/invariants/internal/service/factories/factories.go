// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package factories

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwresource "github.com/hashicorp/terraform-provider-aws/internal/framework/resource"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Undeterminable return types: no functions.

// @FrameworkResource("aws_factories_no_final_return", name="No Final Return")
func newNoFinalReturnResource(context.Context) (resource.ResourceWithConfigure, error) {
	panic("unreachable")
}

// @FrameworkResource("aws_factories_empty_body", name="Empty Body")
func newEmptyBodyResource(context.Context) (resource.ResourceWithConfigure, error) {
}

// @FrameworkResource("aws_factories_nil", name="Nil")
func newNilResource(context.Context) (resource.ResourceWithConfigure, error) {
	return nil, errors.New("unsupported")
}

// @FrameworkResource("aws_factories_unknown_function", name="Unknown Function")
func newUnknownFunctionResource(context.Context) (resource.ResourceWithConfigure, error) {
	return framework.NewResource(), nil
}

// Returns a value, not a pointer.
//
// @FrameworkResource("aws_factories_value", name="Value")
func newValueResource(context.Context) (resource.ResourceWithConfigure, error) {
	return valueResource{}, nil
}

type valueResource struct{}

func (r valueResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().InvariantsClient(ctx)
	conn.GetValue(ctx, &invariants.GetValueInput{})
}

// An empty ImportState isn't a passthrough.
//
// @FrameworkResource("aws_factories_empty_import", name="Empty Import")
func newEmptyImportResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &emptyImportResource{}, nil
}

type emptyImportResource struct{}

func (r *emptyImportResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().InvariantsClient(ctx)
	conn.GetEmptyImport(ctx, &invariants.GetEmptyImportInput{})
}

func (r *emptyImportResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
}

// Only resource.ImportStatePassthroughID is a passthrough.
//
// @FrameworkResource("aws_factories_other_package_passthrough", name="Other Package Passthrough")
func newOtherPackagePassthroughResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &otherPackagePassthroughResource{}, nil
}

type otherPackagePassthroughResource struct{}

func (r *otherPackagePassthroughResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().InvariantsClient(ctx)
	conn.GetOtherPackagePassthrough(ctx, &invariants.GetOtherPackagePassthroughInput{})
}

func (r *otherPackagePassthroughResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	fwresource.ImportStatePassthroughID(ctx, path.Root(names.AttrID), request, response)
}

// No schema.Resource literal: no functions.

// @SDKResource("aws_factories_sdk_variable", name="SDK Variable")
func resourceSDKVariable() *schema.Resource {
	r := &schema.Resource{
		ReadWithoutTimeout: resourceRead,
	}

	return r
}

// @SDKResource("aws_factories_sdk_nil", name="SDK Nil")
func resourceSDKNil() *schema.Resource {
	return nil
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
