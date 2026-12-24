// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package sdkv2

import (
	"context"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// schemaReadServer is the Plugin SDK's server, except that a request for the full provider schema frees each resource's schema once it is sent
// instead of keeping all of them. It embeds the SDK's own type so the list and action methods the mux looks for are still there.
type schemaReadServer struct {
	*schema.GRPCProviderServer
}

func (s schemaReadServer) GetProviderSchema(ctx context.Context, request *tfprotov5.GetProviderSchemaRequest) (*tfprotov5.GetProviderSchemaResponse, error) {
	done := readingEverySchema()
	defer done()

	return s.GRPCProviderServer.GetProviderSchema(ctx, request)
}

func (s schemaReadServer) PrepareProviderConfig(ctx context.Context, request *tfprotov5.PrepareProviderConfigRequest) (*tfprotov5.PrepareProviderConfigResponse, error) {
	done := readingEverySchema()
	defer done()

	return s.GRPCProviderServer.PrepareProviderConfig(ctx, request)
}

// NewSchemaReadServer returns the Plugin SDK's server for p, wrapped as a schemaReadServer.
func NewSchemaReadServer(p *schema.Provider) func() tfprotov5.ProviderServer {
	return func() tfprotov5.ProviderServer {
		return schemaReadServer{schema.NewGRPCProviderServer(p)}
	}
}
