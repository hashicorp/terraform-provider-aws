// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package ec2

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awstypes "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestSecondaryNetworkACLEntryPortRange(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		entry *awstypes.SecondaryNetworkAclEntry
		want  *awstypes.SecondaryNetworkAclEntryPortRange
	}{
		"nil entry":      {entry: nil},
		"no port range":  {entry: &awstypes.SecondaryNetworkAclEntry{}},
		"all ports (-1)": {entry: &awstypes.SecondaryNetworkAclEntry{PortRange: &awstypes.SecondaryNetworkAclEntryPortRange{From: aws.Int32(-1), To: aws.Int32(-1)}}},
		"a range": {
			entry: &awstypes.SecondaryNetworkAclEntry{PortRange: &awstypes.SecondaryNetworkAclEntryPortRange{From: aws.Int32(80), To: aws.Int32(443)}},
			want:  &awstypes.SecondaryNetworkAclEntryPortRange{From: aws.Int32(80), To: aws.Int32(443)},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := secondaryNetworkACLEntryPortRange(tc.entry)

			if (got == nil) != (tc.want == nil) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if got != nil && (aws.ToInt32(got.From) != aws.ToInt32(tc.want.From) || aws.ToInt32(got.To) != aws.ToInt32(tc.want.To)) {
				t.Errorf("got %d-%d, want %d-%d", aws.ToInt32(got.From), aws.ToInt32(got.To), aws.ToInt32(tc.want.From), aws.ToInt32(tc.want.To))
			}
		})
	}
}

func TestSecondaryNetworkACLEntryMatchesRequest_allPortsRange(t *testing.T) {
	t.Parallel()

	// An entry created without ports is reported by the API with the range -1 to -1.
	got := &awstypes.SecondaryNetworkAclEntry{
		Protocol:      aws.Int32(-1),
		Ipv4CidrBlock: aws.String("0.0.0.0/0"),
		PortRange:     &awstypes.SecondaryNetworkAclEntryPortRange{From: aws.Int32(-1), To: aws.Int32(-1)},
	}
	request := awstypes.SecondaryNetworkAclEntryRequest{
		Protocol:      aws.Int32(-1),
		Ipv4CidrBlock: aws.String("0.0.0.0/0"),
	}

	if !secondaryNetworkACLEntryMatchesRequest(got, request) {
		t.Error("an entry reported with the -1 port range should match a request without a port range")
	}
}
