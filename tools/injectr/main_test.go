// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"slices"
	"testing"
)

func TestNewLogger(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		verbose bool
		want    string
	}{
		{
			name: "default",
			want: "level=ERROR msg=\"error message\"\n",
		},
		{
			name:    "verbose",
			verbose: true,
			want: `level=DEBUG msg="debug message"
level=INFO msg="info message"
level=WARN msg="warning message"
level=ERROR msg="error message"
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var output bytes.Buffer
			logger := newLogger(&output, tc.verbose)
			logger.Debug("debug message")
			logger.Info("info message")
			logger.Warn("warning message")
			logger.Error("error message")
			if got := output.String(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStringListSet(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		values []string
		want   []string
	}{
		"single":            {values: []string{"s3"}, want: []string{"s3"}},
		"comma-separated":   {values: []string{"s3,sqs"}, want: []string{"s3", "sqs"}},
		"spaces and blanks": {values: []string{" s3 , ,sqs,"}, want: []string{"s3", "sqs"}},
		"repeated":          {values: []string{"s3", "sqs,sns"}, want: []string{"s3", "sqs", "sns"}},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var l stringList
			for _, v := range tc.values {
				if err := l.Set(v); err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(l, tc.want) {
				t.Errorf("got %v, want %v", l, tc.want)
			}
		})
	}
}
