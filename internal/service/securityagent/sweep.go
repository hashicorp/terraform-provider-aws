// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

import (
	"context"
	"strings"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securityagent"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// The application sweeper only removes applications whose IAM role name starts with the test prefix,
// because the API offers no tags or name to filter on. Still, only run sweepers in dedicated test accounts.
func RegisterSweepers() {
	awsv2.Register("aws_securityagent_application", sweepApplications, "aws_securityagent_agent_space")
	awsv2.Register("aws_securityagent_agent_space", sweepAgentSpaces)
	awsv2.Register("aws_securityagent_target_domain", sweepTargetDomains, "aws_securityagent_agent_space")
}

func sweepApplications(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.SecurityAgentClient(ctx)
	var input securityagent.ListApplicationsInput
	var sweepResources []sweep.Sweepable

	pages := securityagent.NewListApplicationsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.ApplicationSummaries {
			id := aws.ToString(v.ApplicationId)
			app, err := findApplicationByID(ctx, conn, id)
			if err != nil {
				return nil, smarterr.NewError(err)
			}
			// Test roles are named with the test prefix, e.g. arn:aws:iam::123456789012:role/tf-acc-test-123.
			roleARN := aws.ToString(app.RoleArn)
			if !strings.HasPrefix(roleARN[strings.LastIndex(roleARN, "/")+1:], sweep.ResourcePrefix) {
				continue
			}

			sweepResources = append(sweepResources, framework.NewSweepResource(newApplicationResource, client,
				framework.NewAttribute(names.AttrApplicationID, id)))
		}
	}

	return sweepResources, nil
}

func sweepTargetDomains(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.SecurityAgentClient(ctx)
	var input securityagent.ListTargetDomainsInput
	var sweepResources []sweep.Sweepable

	pages := securityagent.NewListTargetDomainsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.TargetDomainSummaries {
			sweepResources = append(sweepResources, framework.NewSweepResource(newTargetDomainResource, client,
				framework.NewAttribute("target_domain_id", aws.ToString(v.TargetDomainId))))
		}
	}

	return sweepResources, nil
}

func sweepAgentSpaces(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.SecurityAgentClient(ctx)
	var input securityagent.ListAgentSpacesInput
	var sweepResources []sweep.Sweepable

	pages := securityagent.NewListAgentSpacesPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.AgentSpaceSummaries {
			sweepResources = append(sweepResources, framework.NewSweepResource(newAgentSpaceResource, client,
				framework.NewAttribute("agent_space_id", aws.ToString(v.AgentSpaceId))))
		}
	}

	return sweepResources, nil
}
