// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package embedding

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

type base struct{}

func (r *base) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	conn := r.Meta().InvariantsClient(ctx)
	conn.CreateBase(ctx, &invariants.CreateBaseInput{})
}

func (r *base) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().InvariantsClient(ctx)
	conn.GetBase(ctx, &invariants.GetBaseInput{})
}

// Promoted through a pointer.
//
// @FrameworkResource("aws_embedding_pointer", name="Pointer")
func newPointerResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &pointerResource{}, nil
}

type pointerResource struct {
	*base
}

// Promoted through several levels, including a generic type. Own methods win.
//
// @FrameworkResource("aws_embedding_multi_level", name="Multi Level")
func newMultiLevelResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &multiLevelResource{}, nil
}

type wrapper[T any] struct {
	base
}

type multiLevelResource struct {
	wrapper[string]
}

func (r *multiLevelResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	conn := r.Meta().InvariantsClient(ctx)
	conn.GetMultiLevel(ctx, &invariants.GetMultiLevelInput{})
}

// Promoted from a generic type with two type parameters.
//
// @FrameworkResource("aws_embedding_type_parameters", name="Type Parameters")
func newTypeParametersResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &typeParametersResource{}, nil
}

type pair[K comparable, V any] struct{}

func (r *pair[K, V]) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	conn := r.Meta().InvariantsClient(ctx)
	conn.DeletePair(ctx, &invariants.DeletePairInput{})
}

type typeParametersResource struct {
	pair[string, int]
}

// Terminates, with no methods.
//
// @FrameworkResource("aws_embedding_cycle", name="Cycle")
func newCycleResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &cycleResource{}, nil
}

type cycleResource struct {
	cycleLoop
}

type cycleLoop struct {
	*cycleResource
}

// Read isn't promoted: the embedded interface doesn't declare it.
//
// @FrameworkResource("aws_embedding_interface", name="Interface")
func newInterfaceResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &interfaceResource{creator: &creatorImpl{}}, nil
}

type creator interface {
	create(context.Context) error
}

type interfaceResource struct {
	creator
}

func (r *interfaceResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	r.create(ctx)
}

type creatorImpl struct {
	conn *invariants.Client
}

func (c *creatorImpl) create(ctx context.Context) error {
	_, err := c.conn.CreateImpl(ctx, &invariants.CreateImplInput{})
	return err
}

func (c *creatorImpl) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	c.conn.GetImpl(ctx, &invariants.GetImplInput{})
}
