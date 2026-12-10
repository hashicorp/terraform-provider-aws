// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package provider_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-provider-aws/internal/provider"
)

// The provider is served over protocol 5, which cannot represent framework nested
// attributes. Converting the full schema catches them (and any other schema that
// cannot be sent to Terraform) without needing a Terraform binary.
func TestProtocol5ProviderSchema(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	factory, _, err := provider.ProtoV5ProviderServerFactory(ctx)
	if err != nil {
		t.Fatal(err)
	}

	response, err := factory().GetProviderSchema(ctx, &tfprotov5.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range response.Diagnostics {
		if d.Severity == tfprotov5.DiagnosticSeverityError {
			t.Errorf("%s: %s", d.Summary, d.Detail)
		}
	}
}
