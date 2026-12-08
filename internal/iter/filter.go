// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iter

import (
	"iter"

	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
)

// Predicate represents a predicate (boolean-valued function) of one argument.
type Predicate[T any] func(T) bool

// Filter returns an iterator over the filtered elements of the sequence.
func Filter[T any](seq iter.Seq[T], pred Predicate[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for e := range seq {
			if pred(e) && !yield(e) {
				return
			}
		}
	}
}

// FilterWithError returns an iterator over the filtered values of seq.
// The first non-nil error is yielded with a zero value and stops iteration.
func FilterWithError[T any](seq iter.Seq2[T, error], pred Predicate[T]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for value, err := range seq {
			if err != nil {
				yield(inttypes.Zero[T](), err)
				return
			}
			if pred(value) && !yield(value, nil) {
				return
			}
		}
	}
}
