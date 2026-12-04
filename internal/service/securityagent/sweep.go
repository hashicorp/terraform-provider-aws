// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package securityagent

import (
	"context"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securityagent"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/framework"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// Only run sweepers in dedicated test accounts: an account has at most one application per Region,
// so the application sweeper removes any real one.
func RegisterSweepers() {
	awsv2.Register("aws_securityagent_application", sweepApplications)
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
			sweepResources = append(sweepResources, framework.NewSweepResource(newApplicationResource, client,
				framework.NewAttribute(names.AttrApplicationID, aws.ToString(v.ApplicationId))))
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
