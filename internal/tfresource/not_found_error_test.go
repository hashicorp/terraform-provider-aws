// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package tfresource

import (
	"errors"
	"fmt"
	"iter"
	"testing"

	sdkretry "github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	tfiter "github.com/hashicorp/terraform-provider-aws/internal/iter"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
)

func TestEmptyResultErrorAsSDKNotFoundError(t *testing.T) {
	t.Parallel()

	err := NewEmptyResultError()

	var nfe *sdkretry.NotFoundError
	ok := errors.As(err, &nfe)

	if !ok {
		t.Fatal("expected errors.As() to return true")
	}
	if nfe.Message != "empty result" {
		t.Errorf(`expected Message to be "empty result", got %q`, nfe.Message)
	}
	if nfe.LastRequest != nil {
		t.Errorf("unexpected value for LastRequest")
	}
}

func TestEmptyResultErrorAsRetryNotFoundError(t *testing.T) {
	t.Parallel()

	err := NewEmptyResultError()

	var nfe *retry.NotFoundError
	ok := errors.As(err, &nfe)

	if !ok {
		t.Fatal("expected errors.As() to return true")
	}
	if nfe.Message != "empty result" {
		t.Errorf(`expected Message to be "empty result", got %q`, nfe.Message)
	}
}

func TestEmptyResultErrorErrorsIs(t *testing.T) {
	t.Parallel()

	if !errors.Is(&emptyResultError{}, ErrEmptyResult) {
		t.Error("Expected `errors.Is` to match EmptyResultError")
	}
}

func TestEmptyResultErrorIs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "compare to nil",
			err:  nil,
		},
		{
			name: "other error",
			err:  errors.New("test"),
		},
		{
			name: "EmptyResultError with LastRequest",
			err: &emptyResultError{
				LastRequest: 123,
			},
			expected: true,
		},
		{
			name:     "ErrEmptyResult",
			err:      ErrEmptyResult,
			expected: true,
		},
		{
			name: "wrapped other error",
			err:  fmt.Errorf("test: %w", errors.New("test")),
		},
		{
			name: "wrapped EmptyResultError with LastRequest",
			err: fmt.Errorf("test: %w", &emptyResultError{
				LastRequest: 123,
			}),
			expected: true,
		},
		{
			name:     "wrapped ErrEmptyResult",
			err:      fmt.Errorf("test: %w", ErrEmptyResult),
			expected: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := &emptyResultError{}
			ok := errors.Is(testCase.err, err)
			if ok != testCase.expected {
				t.Errorf("got %t, expected %t", ok, testCase.expected)
			}
		})
	}
}

func TestTooManyResultsErrorAsNotFoundError(t *testing.T) {
	t.Parallel()

	count := 2
	lastRequest := 123
	err := NewTooManyResultsError(count, lastRequest)

	var nfe *sdkretry.NotFoundError
	ok := errors.As(err, &nfe)

	if !ok {
		t.Fatal("expected errors.As() to return true")
	}
	if expected := fmt.Sprintf("too many results: wanted 1, got %d", count); nfe.Message != expected {
		t.Errorf(`expected Message to be %q, got %q`, expected, nfe.Message)
	}
	if nfe.LastRequest != lastRequest {
		t.Errorf("unexpected value for LastRequest")
	}
}

func TestTooManyResultsErrorIs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name: "compare to nil",
			err:  nil,
		},
		{
			name: "other error",
			err:  errors.New("test"),
		},
		{
			name: "TooManyResultsError with LastRequest",
			err: &TooManyResultsError{
				LastRequest: 123,
			},
			expected: true,
		},
		{
			name:     "ErrTooManyResults",
			err:      ErrTooManyResults,
			expected: true,
		},
		{
			name: "wrapped other error",
			err:  fmt.Errorf("test: %w", errors.New("test")),
		},
		{
			name: "wrapped TooManyResultsError with LastRequest",
			err: fmt.Errorf("test: %w", &TooManyResultsError{
				LastRequest: 123,
			}),
			expected: true,
		},
		{
			name:     "wrapped ErrTooManyResults",
			err:      fmt.Errorf("test: %w", ErrTooManyResults),
			expected: true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := &TooManyResultsError{}
			ok := errors.Is(testCase.err, err)
			if ok != testCase.expected {
				t.Errorf("got %t, expected %t", ok, testCase.expected)
			}
		})
	}
}

func TestAssertSingleValueResult(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		input         []int
		expectedValue int
		expectedError error
	}{
		"empty slice": {
			input:         []int{},
			expectedError: NewEmptyResultError(),
		},
		"single element": {
			input:         []int{42},
			expectedValue: 42,
		},
		"multiple elements": {
			input:         []int{42, 43},
			expectedError: NewTooManyResultsError(2, nil),
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, err := AssertSingleValueResult(testCase.input)

			if testCase.expectedError != nil {
				if err == nil {
					t.Errorf("expected error: %v, got nil", testCase.expectedError)
				} else if err.Error() != testCase.expectedError.Error() {
					t.Errorf("expected error: %v, got %v", testCase.expectedError, err)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if result == nil {
				if testCase.expectedError == nil {
					t.Errorf("expected %d, got nil", testCase.expectedValue)
				}
				return
			} else if *result != testCase.expectedValue {
				t.Errorf("expected %d, got %d", testCase.expectedValue, *result)
			}
		})
	}
}

func TestAssertSinglePointerResult(t *testing.T) {
	t.Parallel()

	value := 42
	other := 43
	testCases := map[string]struct {
		input         []*int
		filters       []foundFunc[int]
		expectedValue *int
		expectedError error
	}{
		"empty slice": {
			expectedError: NewEmptyResultError(),
		},
		"nil pointer": {
			input:         []*int{nil},
			expectedError: NewEmptyResultError(),
		},
		"single element": {
			input:         []*int{&value},
			expectedValue: &value,
		},
		"multiple elements": {
			input:         []*int{&value, &other},
			expectedError: NewTooManyResultsError(2, nil),
		},
		"matching predicate": {
			input:         []*int{&value},
			filters:       []foundFunc[int]{func(v *int) bool { return *v == 42 }},
			expectedValue: &value,
		},
		"non-matching predicate": {
			input:         []*int{&value},
			filters:       []foundFunc[int]{func(v *int) bool { return *v == 43 }},
			expectedError: NewEmptyResultError(),
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, err := AssertSinglePointerResult(testCase.input, testCase.filters...)
			if testCase.expectedError != nil {
				if err == nil || err.Error() != testCase.expectedError.Error() {
					t.Errorf("expected error %v, got %v", testCase.expectedError, err)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result != testCase.expectedValue {
				t.Errorf("expected pointer %p, got %p", testCase.expectedValue, result)
			}
		})
	}
}

func TestAssertSingleValueResultMap(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		input         map[string]int
		key           string
		expectedValue int
		expectedError error
	}{
		"value": {
			input: map[string]int{
				"key": 42,
			},
			key:           "key",
			expectedValue: 42,
		},
		"zero value": {
			input: map[string]int{
				"key": 0,
			},
			key: "key",
		},
		"missing key": {
			input:         map[string]int{},
			key:           "key",
			expectedError: NewEmptyResultError(),
		},
		"nil map": {
			key:           "key",
			expectedError: NewEmptyResultError(),
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, err := AssertSingleValueResultMap(testCase.input, testCase.key)

			if testCase.expectedError != nil {
				if !errors.Is(err, testCase.expectedError) {
					t.Errorf("expected error: %v, got %v", testCase.expectedError, err)
				}
				if result != nil {
					t.Errorf("expected nil result, got %d", *result)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result == nil {
				t.Errorf("expected %d, got nil", testCase.expectedValue)
			} else if *result != testCase.expectedValue {
				t.Errorf("expected %d, got %d", testCase.expectedValue, *result)
			}
		})
	}
}

func TestAssertSingleValueResultIterErr(t *testing.T) {
	t.Parallel()

	testError := errors.New("test error")
	errorAfter := func(values ...int) iter.Seq2[int, error] {
		return func(yield func(int, error) bool) {
			for _, value := range values {
				if !yield(value, nil) {
					return
				}
			}
			yield(0, testError)
		}
	}

	testCases := map[string]struct {
		input         iter.Seq2[int, error]
		expectedValue int
		expectedError error
	}{
		"empty slice": {
			input:         tfiter.Null2[int, error](),
			expectedError: NewEmptyResultError(),
		},
		"single element": {
			input:         valuesWithErrors([]int{42}),
			expectedValue: 42,
		},
		"single zero value": {
			input: valuesWithErrors([]int{0}),
		},
		"multiple elements": {
			input:         valuesWithErrors([]int{42, 43}),
			expectedError: NewTooManyResultsError(2, nil),
		},
		"three elements": {
			input:         valuesWithErrors([]int{42, 43, 44}),
			expectedError: NewTooManyResultsError(3, nil),
		},
		"with error": {
			input:         valueError(testError),
			expectedError: testError,
		},
		"error after one value": {
			input:         errorAfter(42),
			expectedError: testError,
		},
		"error after multiple values": {
			input:         errorAfter(42, 43),
			expectedError: testError,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			result, err := AssertSingleValueResultIterErr(testCase.input)

			if testCase.expectedError != nil {
				if !errors.Is(err, testCase.expectedError) || err.Error() != testCase.expectedError.Error() {
					t.Errorf("expected error: %v, got %v", testCase.expectedError, err)
				}
				if result != nil {
					t.Errorf("expected nil result, got %d", *result)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if result == nil {
				t.Errorf("expected %d, got nil", testCase.expectedValue)
			} else if *result != testCase.expectedValue {
				t.Errorf("expected %d, got %d", testCase.expectedValue, *result)
			}
		})
	}
}

func TestAssertSingleValueResultIterErrStopsOnError(t *testing.T) {
	t.Parallel()

	testError := errors.New("test error")
	visited := 0
	stopped := false
	seq := func(yield func(int, error) bool) {
		defer func() { stopped = true }()
		visited++
		if !yield(42, nil) {
			return
		}
		visited++
		if !yield(0, testError) {
			return
		}
		visited++
	}
	result, err := AssertSingleValueResultIterErr(seq)
	if result != nil || !errors.Is(err, testError) {
		t.Errorf("expected nil and %v, got %v and %v", testError, result, err)
	}
	if visited != 2 || !stopped {
		t.Errorf("expected iterator to stop after error; visited %d, stopped %t", visited, stopped)
	}
}

func TestAssertSinglePointerResultIterErr(t *testing.T) {
	t.Parallel()

	value, other, third := 42, 43, 44
	testError := errors.New("test error")
	type entry struct {
		value *int
		err   error
	}
	testCases := map[string]struct {
		entries       []entry
		expectedValue *int
		expectedError error
		expectedCount int
	}{
		"empty iterator": {
			expectedError: ErrEmptyResult,
		},
		"single value": {
			entries: []entry{
				{
					value: &value,
				},
			},
			expectedValue: &value,
		},
		"single nil pointer": {
			entries:       []entry{{}},
			expectedError: ErrEmptyResult,
		},
		"multiple values": {
			entries: []entry{
				{
					value: &value,
				},
				{
					value: &other,
				},
				{
					value: &third,
				},
			},
			expectedError: ErrTooManyResults,
			expectedCount: 3,
		},
		"nil and value": {
			entries: []entry{
				{},
				{
					value: &value,
				},
			},
			expectedError: ErrTooManyResults,
			expectedCount: 2,
		},
		"first error": {
			entries: []entry{
				{
					err: testError,
				},
			},
			expectedError: testError,
		},
		"error after value": {
			entries: []entry{
				{
					value: &value,
				},
				{
					err: testError,
				},
			},
			expectedError: testError,
		},
		"error after multiple values": {
			entries: []entry{
				{
					value: &value,
				},
				{
					value: &other,
				},
				{
					err: testError,
				},
			},
			expectedError: testError,
		},
		"error after nil": {
			entries: []entry{
				{},
				{
					err: testError,
				},
			},
			expectedError: testError,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			seq := func(yield func(*int, error) bool) {
				for _, entry := range testCase.entries {
					if !yield(entry.value, entry.err) {
						return
					}
				}
			}
			result, err := AssertSinglePointerResultIterErr(seq)
			if !errors.Is(err, testCase.expectedError) {
				t.Errorf("expected error %v, got %v", testCase.expectedError, err)
			}
			if result != testCase.expectedValue {
				t.Errorf("expected pointer %p, got %p", testCase.expectedValue, result)
			}
			if testCase.expectedCount > 0 {
				var tooMany *TooManyResultsError
				if !errors.As(err, &tooMany) || tooMany.Count != testCase.expectedCount {
					t.Errorf("expected %d results, got %v", testCase.expectedCount, err)
				}
			}
		})
	}
}

func TestAssertSinglePointerResultIterErrDrainsIterator(t *testing.T) {
	t.Parallel()

	value := 42
	visited := 0
	stopped := false
	seq := func(yield func(*int, error) bool) {
		defer func() { stopped = true }()
		for range 3 {
			visited++
			if !yield(&value, nil) {
				return
			}
		}
	}
	result, err := AssertSinglePointerResultIterErr(seq)
	if result != nil || !errors.Is(err, ErrTooManyResults) {
		t.Errorf("expected nil and %v, got %v and %v", ErrTooManyResults, result, err)
	}
	var tooMany *TooManyResultsError
	if !errors.As(err, &tooMany) || tooMany.Count != 3 {
		t.Errorf("expected 3 results, got %v", err)
	}
	if visited != 3 || !stopped {
		t.Errorf("expected iterator to be drained; visited %d, stopped %t", visited, stopped)
	}
}

func TestAssertSinglePointerResultIterErrFilteredError(t *testing.T) {
	t.Parallel()

	value := 42
	testError := errors.New("test error")
	visited := 0
	seq := func(yield func(*int, error) bool) {
		visited++
		if !yield(&value, nil) {
			return
		}
		visited++
		if !yield(nil, testError) {
			return
		}
		visited++
	}
	filtered := tfiter.FilterWithError(seq, func(value *int) bool {
		return *value == 42
	})
	result, err := AssertSinglePointerResultIterErr(filtered)
	if result != nil || !errors.Is(err, testError) {
		t.Errorf("expected nil and %v, got %v and %v", testError, result, err)
	}
	if visited != 2 {
		t.Errorf("expected iteration to stop after error, visited %d entries", visited)
	}
}

func valuesWithErrors(values []int) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		for _, v := range values {
			if !yield(v, nil) {
				break
			}
		}
	}
}

func valueError(err error) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		if !yield(0, err) {
			return
		}
	}
}
