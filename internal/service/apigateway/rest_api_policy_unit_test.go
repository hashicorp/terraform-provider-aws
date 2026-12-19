// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package apigateway_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/aws-sdk-go-base/v2/endpoints"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	tfapigateway "github.com/hashicorp/terraform-provider-aws/internal/service/apigateway"
)

func TestRestAPIPolicyToSet(t *testing.T) {
	t.Parallel()

	invokeARN := fmt.Sprintf("arn:%s:execute-api:%s:123456789012:abc123", endpoints.AwsPartitionID, endpoints.UsWest2RegionID)

	configured := `{"Version":"2012-10-17","Statement":[` +
		`{"Effect":"Allow","Principal":"*","Action":"execute-api:Invoke","Resource":"execute-api:/*"},` +
		`{"Effect":"Deny","Principal":"*","Action":"execute-api:Invoke","Resource":"execute-api:/*",` +
		`"Condition":{"StringNotEquals":{"aws:SourceVpce":["vpce-1"]}}}]}`
	normalized := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[`+
		`{"Effect":"Allow","Principal":"*","Action":"execute-api:Invoke","Resource":"%[1]s/*"},`+
		`{"Effect":"Deny","Principal":"*","Action":"execute-api:Invoke","Resource":"%[1]s/*",`+
		`"Condition":{"StringNotEquals":{"aws:SourceVpce":"vpce-1"}}}]}`, invokeARN)
	different := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[`+
		`{"Effect":"Deny","Principal":"*","Action":"execute-api:Invoke","Resource":"%s/*"}]}`, invokeARN)

	normalize := func(s string) string {
		v, err := structure.NormalizeJsonString(s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	testCases := map[string]struct {
		configured string
		remote     string
		want       string
	}{
		"equivalent after execute-api and list normalization keeps configured": {
			configured: configured,
			remote:     normalized,
			want:       normalize(configured),
		},
		"different policy returns remote": {
			configured: configured,
			remote:     different,
			want:       normalize(different),
		},
		"no configured policy returns remote": {
			configured: "",
			remote:     normalized,
			want:       normalize(normalized),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := tfapigateway.RestAPIPolicyToSet(tc.configured, tc.remote, invokeARN)
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
