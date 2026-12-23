// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package chimesdkvoice

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-aws/internal/tfresource"
)

const (
	voiceConnectorResourcePropagationTimeout = 1 * time.Minute
	voiceConnectorResourcePropagationDelay   = 15 * time.Second
)

func findVoiceConnectorResourceWithRetry[T any](ctx context.Context, d *schema.ResourceData, conn *chimesdkvoice.Client, f func(context.Context, *chimesdkvoice.Client, string) (T, error)) (T, error) {
	return tfresource.RetryWhenNewResourceNotFound(ctx, voiceConnectorResourcePropagationTimeout, func(ctx context.Context) (T, error) {
		return f(ctx, conn, d.Id())
	}, d.IsNewResource(), tfresource.WithDelay(voiceConnectorResourcePropagationDelay))
}
