// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package tfresource

import (
	"errors"
	"fmt"
	"iter"

	sdkretry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	tfslices "github.com/hashicorp/terraform-provider-aws/internal/slices"
	"github.com/hashicorp/terraform-provider-aws/internal/types/option"
)

type emptyResultError struct {
	LastRequest any
}

var ErrEmptyResult = &emptyResultError{}

func NewEmptyResultError() error {
	return &emptyResultError{}
}

func (e *emptyResultError) Error() string {
	return "empty result"
}

func (e *emptyResultError) Is(err error) bool {
	_, ok := err.(*emptyResultError)
	return ok
}

func (e *emptyResultError) As(target any) bool {
	switch v := target.(type) {
	case **sdkretry.NotFoundError:
		*v = &sdkretry.NotFoundError{
			Message:     e.Error(),
			LastRequest: e.LastRequest,
		}
		return true

	case **retry.NotFoundError:
		*v = &retry.NotFoundError{
			Message: e.Error(),
		}
		return true

	default:
		return false
	}
}

type TooManyResultsError struct {
	Count       int
	LastRequest any
}

var ErrTooManyResults = &TooManyResultsError{}

func NewTooManyResultsError(count int, lastRequest any) error {
	return &TooManyResultsError{
		Count:       count,
		LastRequest: lastRequest,
	}
}

func (e *TooManyResultsError) Error() string {
	return fmt.Sprintf("too many results: wanted 1, got %d", e.Count)
}

func (e *TooManyResultsError) Is(err error) bool {
	_, ok := err.(*TooManyResultsError)
	return ok
}

func (e *TooManyResultsError) As(target any) bool {
	t, ok := target.(**sdkretry.NotFoundError)
	if !ok {
		return false
	}

	*t = &sdkretry.NotFoundError{
		Message:     e.Error(),
		LastRequest: e.LastRequest,
	}

	return true
}

// SingularDataSourceFindError returns a standard error message for a singular data source's non-nil resource find error.
func SingularDataSourceFindError(resourceType string, err error) error {
	if errors.Is(err, &TooManyResultsError{}) {
		return fmt.Errorf("multiple %[1]ss matched; use additional constraints to reduce matches to a single %[1]s", resourceType)
	}

	if retry.NotFound(err) { // nosemgrep:ci.semgrep.errors.notfound-without-err-checks
		return fmt.Errorf("no matching %[1]s found", resourceType)
	}

	return fmt.Errorf("reading %s: %w", resourceType, err)
}

// foundFunc is function that returns false if the specified value causes a `NotFound` error to be returned.
type foundFunc[T any] tfslices.Predicate[*T]

// AssertMaybeSingleValueResult returns the single non-nil value in the specified slice, or `None` if the slice is empty.
// Returns a `NotFound` error otherwise.
func AssertMaybeSingleValueResult[T any](a []T) (option.Option[T], error) {
	if l := len(a); l == 0 {
		return option.None[T](), nil
	} else if l > 1 {
		return nil, NewTooManyResultsError(l, nil)
	}

	return option.Some(a[0]), nil
}

// AssertSingleValueResult returns a pointer to the single value in the specified slice of values.
// Returns a `NotFound` error otherwise.
func AssertSingleValueResult[T any](a []T, fs ...foundFunc[T]) (*T, error) {
	if l := len(a); l == 0 {
		return nil, NewEmptyResultError()
	} else if l > 1 {
		return nil, NewTooManyResultsError(l, nil)
	} else {
		v := &a[0]
		for _, f := range fs {
			if !f(v) {
				return nil, NewEmptyResultError()
			}
		}
		return v, nil
	}
}

// AssertSinglePointerResult returns the single non-nil pointer in the specified slice.
// It returns a NotFound error if the slice has zero or multiple elements, the pointer is nil, or a predicate fails.
func AssertSinglePointerResult[T any](a []*T, fs ...foundFunc[T]) (*T, error) {
	if l := len(a); l == 0 {
		return nil, NewEmptyResultError()
	} else if l > 1 {
		return nil, NewTooManyResultsError(l, nil)
	}

	v := a[0]
	if v == nil {
		return nil, NewEmptyResultError()
	}
	for _, f := range fs {
		if !f(v) {
			return nil, NewEmptyResultError()
		}
	}

	return v, nil
}

// AssertSingleValueResultIterErr returns a pointer to the single value in the iterator.
// It consumes the iterator until it is exhausted or yields an error, returning the first iterator error.
// If the iterator yields zero or multiple values without an error, it returns a NotFound error;
// the multiple-result error includes the total number of values.
func AssertSingleValueResultIterErr[T any](i iter.Seq2[T, error]) (*T, error) {
	next, stop := iter.Pull2(i)
	defer stop()

	v, err, ok := next()
	if !ok {
		return nil, NewEmptyResultError()
	}

	if err != nil {
		return nil, err
	}

	_, err, ok = next()
	if !ok {
		return &v, nil
	}

	if err != nil {
		return nil, err
	}
	n := 2
	for {
		_, err, ok = next()
		if !ok {
			break
		}
		if err != nil {
			return nil, err
		}
		n++
	}
	return nil, NewTooManyResultsError(n, nil)
}

// AssertSinglePointerResultIterErr returns the single non-nil pointer in the iterator.
// It consumes the iterator until it is exhausted or yields an error, returning the first iterator error.
// If the iterator yields zero values, multiple values, or a single nil pointer without an error,
// it returns a NotFound error; the multiple-result error includes the total number of values.
func AssertSinglePointerResultIterErr[T any](i iter.Seq2[*T, error]) (*T, error) {
	next, stop := iter.Pull2(i)
	defer stop()

	v, err, ok := next()
	if !ok {
		return nil, NewEmptyResultError()
	}
	if err != nil {
		return nil, err
	}

	_, err, ok = next()
	if !ok {
		if v == nil {
			return nil, NewEmptyResultError()
		}
		return v, nil
	}
	if err != nil {
		return nil, err
	}

	n := 2
	for {
		_, err, ok = next()
		if !ok {
			break
		}
		if err != nil {
			return nil, err
		}
		n++
	}
	return nil, NewTooManyResultsError(n, nil)
}

// AssertFirstValueResult returns a pointer to the first value in the specified slice of values.
// Returns a `NotFound` error otherwise.
func AssertFirstValueResult[T any](a []T) (*T, error) {
	if l := len(a); l == 0 {
		return nil, NewEmptyResultError()
	}
	return &a[0], nil
}

// AssertSingleValueResultMap returns a pointer to the single value in the specified map of values that matches the key.
// Returns a `NotFound` error otherwise.
func AssertSingleValueResultMap[Map ~map[K]V, K comparable, V any](m Map, k K) (*V, error) {
	v, ok := m[k]
	if !ok {
		return nil, NewEmptyResultError()
	}
	return &v, nil
}
