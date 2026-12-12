// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/route53"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53/types"
)

func TestIsRecordNotFoundChangeBatchError(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		err  *awstypes.InvalidChangeBatch
		want bool
	}{
		"not found in Messages": {
			err: &awstypes.InvalidChangeBatch{
				Messages: []string{"Tried to delete resource record set [name='www.example.com.', type='A'] but it was not found"},
			},
			want: true,
		},
		"not found in Message": {
			err: &awstypes.InvalidChangeBatch{
				Message: aws.String("Tried to delete resource record set [name='www.example.com.', type='A'] but it was not found"),
			},
			want: true,
		},
		"change guardrail": {
			err: &awstypes.InvalidChangeBatch{
				Messages: []string{"ACTIVE_RECORD_CHECK: The resource record set [name='www.example.com.', type='A'] received DNS queries recently"},
			},
			want: false,
		},
		"record set protection": {
			err: &awstypes.InvalidChangeBatch{
				Messages: []string{"The resource record set [name='www.example.com.', type='A'] is protected"},
			},
			want: false,
		},
		"empty": {
			err:  &awstypes.InvalidChangeBatch{},
			want: false,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got := isRecordNotFoundChangeBatchError(testCase.err); got != testCase.want {
				t.Errorf("isRecordNotFoundChangeBatchError() = %t, want %t", got, testCase.want)
			}
		})
	}
}

// TestIsRecordNotFoundChangeBatchError_sdkDeserialization sends mocked Route 53 error responses
// through the AWS SDK so that the check runs against the error that the SDK actually builds.
// Route 53 returns InvalidChangeBatch in its own XML shape, which the SDK deserializes into
// Messages, or in the standard REST XML shape, which the SDK deserializes into Message.
func TestIsRecordNotFoundChangeBatchError_sdkDeserialization(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		body string
		want bool
	}{
		"not found, InvalidChangeBatch shape": {
			body: `<?xml version="1.0" encoding="UTF-8"?>
<InvalidChangeBatch xmlns="https://route53.amazonaws.com/doc/2013-04-01/">
  <Messages>
    <Message>Tried to delete resource record set [name='www.example.com.', type='A'] but it was not found</Message>
  </Messages>
  <RequestId>b25f48e8-84fd-11e6-80d9-574e0c4664cb</RequestId>
</InvalidChangeBatch>`,
			want: true,
		},
		"not found, standard error shape": {
			body: `<?xml version="1.0"?>
<ErrorResponse xmlns="https://route53.amazonaws.com/doc/2013-04-01/">
  <Error>
    <Type>Sender</Type>
    <Code>InvalidChangeBatch</Code>
    <Message>[Tried to delete resource record set [name='www.example.com.', type='A'] but it was not found]</Message>
  </Error>
  <RequestId>b25f48e8-84fd-11e6-80d9-574e0c4664cb</RequestId>
</ErrorResponse>`,
			want: true,
		},
		"rejected, InvalidChangeBatch shape": {
			body: `<?xml version="1.0" encoding="UTF-8"?>
<InvalidChangeBatch xmlns="https://route53.amazonaws.com/doc/2013-04-01/">
  <Messages>
    <Message>ACTIVE_RECORD_CHECK: The resource record set [name='www.example.com.', type='A'] received DNS queries recently</Message>
    <Message>The resource record set [name='api.example.com.', type='A'] is protected</Message>
  </Messages>
  <RequestId>b25f48e8-84fd-11e6-80d9-574e0c4664cb</RequestId>
</InvalidChangeBatch>`,
			want: false,
		},
		"rejected, standard error shape": {
			body: `<?xml version="1.0"?>
<ErrorResponse xmlns="https://route53.amazonaws.com/doc/2013-04-01/">
  <Error>
    <Type>Sender</Type>
    <Code>InvalidChangeBatch</Code>
    <Message>[The resource record set [name='www.example.com.', type='A'] is protected]</Message>
  </Error>
  <RequestId>b25f48e8-84fd-11e6-80d9-574e0c4664cb</RequestId>
</ErrorResponse>`,
			want: false,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/xml")
				w.WriteHeader(http.StatusBadRequest)
				if _, err := w.Write([]byte(testCase.body)); err != nil {
					t.Errorf("writing response: %s", err)
				}
			}))
			t.Cleanup(server.Close)

			conn := route53.New(route53.Options{
				BaseEndpoint: aws.String(server.URL),
				Credentials:  credentials.NewStaticCredentialsProvider("AKID", "SECRET", ""),
				Region:       "us-east-1", //lintignore:AWSAT003
			})

			input := route53.ChangeResourceRecordSetsInput{
				ChangeBatch: &awstypes.ChangeBatch{
					Changes: []awstypes.Change{
						{
							Action: awstypes.ChangeActionDelete,
							ResourceRecordSet: &awstypes.ResourceRecordSet{
								Name:            aws.String("www.example.com"),
								ResourceRecords: []awstypes.ResourceRecord{{Value: aws.String("192.0.2.1")}},
								TTL:             aws.Int64(300),
								Type:            awstypes.RRTypeA,
							},
						},
					},
				},
				HostedZoneId: aws.String("Z123456789"),
			}
			_, err := conn.ChangeResourceRecordSets(t.Context(), &input)

			v, ok := errors.AsType[*awstypes.InvalidChangeBatch](err)
			if !ok {
				t.Fatalf("expected *types.InvalidChangeBatch, got %T: %v", err, err)
			}

			if got := isRecordNotFoundChangeBatchError(v); got != testCase.want {
				t.Errorf("isRecordNotFoundChangeBatchError() = %t, want %t (Message: %q, Messages: %q)", got, testCase.want, v.ErrorMessage(), v.Messages)
			}
		})
	}
}
