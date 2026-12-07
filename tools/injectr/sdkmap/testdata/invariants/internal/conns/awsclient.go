// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package conns

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/invariants"
)

type AWSClient struct {
	clients map[string]any
}

func (c *AWSClient) InvariantsClient(context.Context) *invariants.Client {
	return c.clients["invariants"].(*invariants.Client)
}
