// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitoidp

import (
	"context"
	"fmt"
	"iter"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	awstypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Function annotations are used for list resource registration to the Provider. DO NOT EDIT.
// @FrameworkListResource("aws_cognito_user_pool_client_session_configuration")
func newUserPoolClientSessionConfigurationResourceAsListResource() list.ListResourceWithConfigure {
	return &userPoolClientSessionConfigurationListResource{}
}

var _ list.ListResource = &userPoolClientSessionConfigurationListResource{}

type userPoolClientSessionConfigurationListResource struct {
	userPoolClientSessionConfigurationResource
	framework.WithList
}

func (l *userPoolClientSessionConfigurationListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().CognitoIDPClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		input := cognitoidentityprovider.ListUserPoolsInput{
			MaxResults: aws.Int32(60),
		}
		for item, err := range listUserPoolClientSessionConfigurations(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}

			userPoolID, clientID := aws.ToString(item.output.UserPoolId), aws.ToString(item.output.ClientId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrUserPoolID), userPoolID)
			ctx = tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrClientID), clientID)

			result := request.NewListResult(ctx)

			var data userPoolClientSessionConfigurationResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, item.output, &data), smerr.ID, clientID)
				if result.Diagnostics.HasError() {
					return
				}

				result.DisplayName = fmt.Sprintf("%s (%s)", item.clientName, clientID)
			})

			if !yield(result) {
				return
			}
		}
	}
}

type userPoolClientSessionConfigurationListItem struct {
	clientName string
	output     *cognitoidentityprovider.GetUserPoolClientSessionConfigurationOutput
}

// listUserPoolClientSessionConfigurations yields the session configuration of every app client whose configuration can be managed.
// Every app client has a session configuration, so a client with no matching Terraform resource is still listed.
// Clients in user pools on the Lite feature plan are skipped: their configuration can be read but not changed.
func listUserPoolClientSessionConfigurations(ctx context.Context, conn *cognitoidentityprovider.Client, input *cognitoidentityprovider.ListUserPoolsInput) iter.Seq2[userPoolClientSessionConfigurationListItem, error] {
	return func(yield func(userPoolClientSessionConfigurationListItem, error) bool) {
		pages := cognitoidentityprovider.NewListUserPoolsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(userPoolClientSessionConfigurationListItem{}, fmt.Errorf("listing Cognito User Pools: %w", err))
				return
			}

			for _, v := range page.UserPools {
				userPoolID := aws.ToString(v.Id)

				// ListUserPools doesn't return the feature plan.
				userPool, err := findUserPoolByID(ctx, conn, userPoolID)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(userPoolClientSessionConfigurationListItem{}, fmt.Errorf("reading Cognito User Pool (%s): %w", userPoolID, err))
					return
				}

				if userPool.UserPoolTier == awstypes.UserPoolTierTypeLite {
					continue
				}

				clientsInput := cognitoidentityprovider.ListUserPoolClientsInput{
					MaxResults: aws.Int32(60),
					UserPoolId: aws.String(userPoolID),
				}
				clientPages := cognitoidentityprovider.NewListUserPoolClientsPaginator(conn, &clientsInput)
				for clientPages.HasMorePages() {
					clientPage, err := clientPages.NextPage(ctx)
					// The user pool was deleted after it was listed.
					if errs.IsA[*awstypes.ResourceNotFoundException](err) {
						break
					}
					if err != nil {
						yield(userPoolClientSessionConfigurationListItem{}, fmt.Errorf("listing Cognito User Pool (%s) Clients: %w", userPoolID, err))
						return
					}

					for _, client := range clientPage.UserPoolClients {
						clientID := aws.ToString(client.ClientId)
						output, err := findUserPoolClientSessionConfigurationByTwoPartKey(ctx, conn, userPoolID, clientID)
						if retry.NotFound(err) {
							continue
						}
						if err != nil {
							yield(userPoolClientSessionConfigurationListItem{}, fmt.Errorf("reading Cognito User Pool Client (%s) Session Configuration: %w", clientID, err))
							return
						}

						item := userPoolClientSessionConfigurationListItem{
							clientName: aws.ToString(client.ClientName),
							output:     output,
						}
						if !yield(item, nil) {
							return
						}
					}
				}
			}
		}
	}
}
