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
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Function annotations are used for list resource registration to the Provider. DO NOT EDIT.
// @FrameworkListResource("aws_cognito_user_pool_session_configuration")
func newUserPoolSessionConfigurationResourceAsListResource() list.ListResourceWithConfigure {
	return &userPoolSessionConfigurationListResource{}
}

var _ list.ListResource = &userPoolSessionConfigurationListResource{}

type userPoolSessionConfigurationListResource struct {
	userPoolSessionConfigurationResource
	framework.WithList
}

func (l *userPoolSessionConfigurationListResource) List(ctx context.Context, request list.ListRequest, stream *list.ListResultsStream) {
	conn := l.Meta().CognitoIDPClient(ctx)

	stream.Results = func(yield func(list.ListResult) bool) {
		input := cognitoidentityprovider.ListUserPoolsInput{
			MaxResults: aws.Int32(60),
		}
		for item, err := range listUserPoolSessionConfigurations(ctx, conn, &input) {
			if err != nil {
				yield(smerr.NewListResultError(ctx, err))
				return
			}

			userPoolID := aws.ToString(item.output.UserPoolId)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrUserPoolID), userPoolID)

			result := request.NewListResult(ctx)

			var data userPoolSessionConfigurationResourceModel
			l.SetResult(ctx, l.Meta(), request.IncludeResource, &data, &result, func() {
				smerr.AddEnrich(ctx, &result.Diagnostics, l.flatten(ctx, item.output, &data), smerr.ID, userPoolID)
				if result.Diagnostics.HasError() {
					return
				}

				result.DisplayName = fmt.Sprintf("%s (%s)", item.userPoolName, userPoolID)
			})

			if !yield(result) {
				return
			}
		}
	}
}

type userPoolSessionConfigurationListItem struct {
	userPoolName string
	output       *cognitoidentityprovider.GetUserPoolSessionConfigurationOutput
}

// listUserPoolSessionConfigurations yields the session configuration of every user pool whose configuration can be managed.
// Every user pool has a session configuration, so a pool with no matching Terraform resource is still listed.
// Pools on the Lite feature plan are skipped: their configuration can be read but not changed.
func listUserPoolSessionConfigurations(ctx context.Context, conn *cognitoidentityprovider.Client, input *cognitoidentityprovider.ListUserPoolsInput) iter.Seq2[userPoolSessionConfigurationListItem, error] {
	return func(yield func(userPoolSessionConfigurationListItem, error) bool) {
		pages := cognitoidentityprovider.NewListUserPoolsPaginator(conn, input)
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				yield(userPoolSessionConfigurationListItem{}, fmt.Errorf("listing Cognito User Pools: %w", err))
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
					yield(userPoolSessionConfigurationListItem{}, fmt.Errorf("reading Cognito User Pool (%s): %w", userPoolID, err))
					return
				}

				if userPool.UserPoolTier == awstypes.UserPoolTierTypeLite {
					continue
				}

				output, err := findUserPoolSessionConfigurationByUserPoolID(ctx, conn, userPoolID)
				if retry.NotFound(err) {
					continue
				}
				if err != nil {
					yield(userPoolSessionConfigurationListItem{}, fmt.Errorf("reading Cognito User Pool (%s) Session Configuration: %w", userPoolID, err))
					return
				}

				item := userPoolSessionConfigurationListItem{
					userPoolName: aws.ToString(userPool.Name),
					output:       output,
				}
				if !yield(item, nil) {
					return
				}
			}
		}
	}
}
