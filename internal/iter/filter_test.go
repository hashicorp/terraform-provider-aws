// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package iter

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFilter(t *testing.T) {
	t.Parallel()

	type testCase struct {
		input    []string
		expected []string
	}
	tests := map[string]testCase{
		"three elements": {
			input:    []string{"one", "two", "3", "a0"},
			expected: []string{"a0"},
		},
		"one element": {
			input:    []string{"abcdEFGH"},
			expected: []string{"abcdEFGH"},
		},
		"zero elements": {
			input:    []string{},
			expected: nil,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			iter := Filter(slices.Values(test.input), func(v string) bool {
				return strings.HasPrefix(v, "a")
			})

			got := slices.Collect(iter)

			if diff := cmp.Diff(got, test.expected); diff != "" {
				t.Errorf("unexpected diff (+wanted, -got): %s", diff)
			}
		})
	}
}

func TestFilterWithError(t *testing.T) {
	t.Parallel()

	testError := errors.New("test error")
	testCases := map[string]struct {
		input    []int
		expected []int
		wantErr  bool
		visited  int
	}{
		"empty": {},
		"matching and non-matching values": {
			input:    []int{1, 2, 3, 4},
			expected: []int{2, 4},
			visited:  4,
		},
		"no matching values": {
			input:   []int{1, 3},
			visited: 2,
		},
		"error before values": {
			input:   []int{99, 2},
			wantErr: true,
			visited: 1,
		},
		"error after values": {
			input:    []int{2, 3, 99, 4},
			expected: []int{2},
			wantErr:  true,
			visited:  3,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			visited := 0
			seq := func(yield func(int, error) bool) {
				for _, value := range testCase.input {
					visited++
					var err error
					if value == 99 {
						err = testError
					}
					if !yield(value, err) {
						return
					}
				}
			}
			var got []int
			var gotErr error
			for value, err := range FilterWithError(seq, func(value int) bool {
				if value == 99 {
					t.Fatal("predicate called for an error")
				}
				return value%2 == 0
			}) {
				if err != nil {
					gotErr = err
					if value != 0 {
						t.Errorf("expected zero value on error, got %d", value)
					}
					continue
				}
				got = append(got, value)
			}
			if diff := cmp.Diff(testCase.expected, got); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
			if testCase.wantErr {
				if !errors.Is(gotErr, testError) {
					t.Errorf("expected error %v, got %v", testError, gotErr)
				}
			} else if gotErr != nil {
				t.Errorf("unexpected error: %v", gotErr)
			}
			if visited != testCase.visited {
				t.Errorf("expected %d visited values, got %d", testCase.visited, visited)
			}
		})
	}
}

func TestFilterWithErrorStops(t *testing.T) {
	t.Parallel()

	visited := 0
	seq := func(yield func(int, error) bool) {
		for i := range 3 {
			visited++
			if !yield(i, nil) {
				return
			}
		}
	}
	for range FilterWithError(seq, func(int) bool { return true }) {
		break
	}
	if visited != 1 {
		t.Errorf("expected one visited value, got %d", visited)
	}
}
