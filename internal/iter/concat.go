// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iter

import (
	"iter"

	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
)

// Concat returns an iterator over the concatenation of the sequences.
func Concat[V any](seqs ...iter.Seq[V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, seq := range seqs {
			for e := range seq {
				if !yield(e) {
					return
				}
			}
		}
	}
}

// ConcatValuesWithError returns an iterator over the concatenation of the values from seq.
// The first non-nil error in seq is yielded and iteration stops.
// If seq yields no values, the returned iterator yields no values.
func ConcatValuesWithError[S ~[]E, E any](seq iter.Seq2[S, error]) iter.Seq2[E, error] {
	return func(yield func(E, error) bool) {
		for s, err := range seq {
			if err != nil {
				yield(inttypes.Zero[E](), err)
				return
			}

			for _, e := range s {
				if !yield(e, nil) {
					return
				}
			}
		}
	}
}

// ConcatValuePointersWithError returns an iterator over pointers to the elements of the slices from seq.
// The pointers refer to the original slice elements, which must not be overwritten while the pointers are in use.
// The first non-nil error in seq is yielded with a nil pointer and iteration stops.
func ConcatValuePointersWithError[S ~[]E, E any](seq iter.Seq2[S, error]) iter.Seq2[*E, error] {
	return func(yield func(*E, error) bool) {
		for s, err := range seq {
			if err != nil {
				yield(nil, err)
				return
			}

			for i := range s {
				if !yield(&s[i], nil) {
					return
				}
			}
		}
	}
}
