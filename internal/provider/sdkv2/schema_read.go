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
type schemaReadProvider struct {
	*sdkProvider
}

func NewSchemaReadProvider(ctx context.Context) (*schemaReadProvider, error) {
	sdkProvider, err := newSDKProvider(ctx)
	if err != nil {
		return nil, err
	}

	return &schemaReadProvider{sdkProvider}, nil
}

func (p schemaReadProvider) Provider() *schema.Provider {
	return p.sdkProvider.provider
}

func (p schemaReadProvider) NewProviderServerFactory() func() tfprotov5.ProviderServer {
	return func() tfprotov5.ProviderServer {
		return schemaReadServer{
			GRPCProviderServer: schema.NewGRPCProviderServer(p.provider),
			provider:           p.sdkProvider,
		}
	}
}

type schemaReadServer struct {
	*schema.GRPCProviderServer
	provider *sdkProvider
}

func (s schemaReadServer) GetProviderSchema(ctx context.Context, request *tfprotov5.GetProviderSchemaRequest) (*tfprotov5.GetProviderSchemaResponse, error) {
	done := s.provider.readingEverySchema()
	defer done()

	return s.GRPCProviderServer.GetProviderSchema(ctx, request)
}

func (s schemaReadServer) PrepareProviderConfig(ctx context.Context, request *tfprotov5.PrepareProviderConfigRequest) (*tfprotov5.PrepareProviderConfigResponse, error) {
	done := s.provider.readingEverySchema()
	defer done()

	return s.GRPCProviderServer.PrepareProviderConfig(ctx, request)
}
