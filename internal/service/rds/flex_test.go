// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package rds

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestKeepConfiguredBooleanParameterValues(t *testing.T) {
	t.Parallel()

	parameter := func(name, value, dataType string) types.Parameter {
		p := types.Parameter{
			ParameterName:  aws.String(name),
			ParameterValue: aws.String(value),
		}
		if dataType != "" {
			p.DataType = aws.String(dataType)
		}
		return p
	}

	type testCase struct {
		apiObjects []types.Parameter
		configured []types.Parameter
		expected   []types.Parameter
	}
	testCases := map[string]testCase{
		"off is kept for 0": {
			apiObjects: []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("log_duration", "off", "")},
			expected:   []types.Parameter{parameter("log_duration", "off", parameterDataTypeBoolean)},
		},
		"ON is kept for 1": {
			apiObjects: []types.Parameter{parameter("log_duration", "1", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("log_duration", "ON", "")},
			expected:   []types.Parameter{parameter("log_duration", "ON", parameterDataTypeBoolean)},
		},
		"true is kept for 1": {
			apiObjects: []types.Parameter{parameter("innodb_print_all_deadlocks", "1", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("innodb_print_all_deadlocks", "true", "")},
			expected:   []types.Parameter{parameter("innodb_print_all_deadlocks", "true", parameterDataTypeBoolean)},
		},
		"parameter name case is ignored": {
			apiObjects: []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("Log_Duration", "FALSE", "")},
			expected:   []types.Parameter{parameter("log_duration", "FALSE", parameterDataTypeBoolean)},
		},
		"different boolean value is not kept": {
			apiObjects: []types.Parameter{parameter("log_duration", "1", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("log_duration", "off", "")},
			expected:   []types.Parameter{parameter("log_duration", "1", parameterDataTypeBoolean)},
		},
		"string parameter is not changed": {
			apiObjects: []types.Parameter{parameter("synchronous_commit", "1", "string")},
			configured: []types.Parameter{parameter("synchronous_commit", "on", "")},
			expected:   []types.Parameter{parameter("synchronous_commit", "1", "string")},
		},
		"value that is not a boolean form is not changed": {
			apiObjects: []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("log_duration", "no", "")},
			expected:   []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
		},
		"parameter not in configuration is not changed": {
			apiObjects: []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("log_connections", "off", "")},
			expected:   []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
		},
		"Oracle TRUE is kept as true": {
			apiObjects: []types.Parameter{parameter("deferred_segment_creation", "TRUE", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("deferred_segment_creation", "true", "")},
			expected:   []types.Parameter{parameter("deferred_segment_creation", "true", parameterDataTypeBoolean)},
		},
		"formula value is not changed": {
			apiObjects: []types.Parameter{parameter("read_only", "{TrueIfReplica}", parameterDataTypeBoolean)},
			configured: []types.Parameter{parameter("read_only", "{TrueIfReplica}", "")},
			expected:   []types.Parameter{parameter("read_only", "{TrueIfReplica}", parameterDataTypeBoolean)},
		},
		"missing data type is not changed": {
			apiObjects: []types.Parameter{parameter("log_duration", "0", "")},
			configured: []types.Parameter{parameter("log_duration", "off", "")},
			expected:   []types.Parameter{parameter("log_duration", "0", "")},
		},
		"no configuration": {
			apiObjects: []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
			expected:   []types.Parameter{parameter("log_duration", "0", parameterDataTypeBoolean)},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := keepConfiguredBooleanParameterValues(testCase.apiObjects, testCase.configured)

			if diff := cmp.Diff(testCase.expected, got, cmpopts.IgnoreUnexported(types.Parameter{})); diff != "" {
				t.Errorf("unexpected diff (+wanted, -got): %s", diff)
			}
		})
	}
}
