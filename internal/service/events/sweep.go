// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package events

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/logging"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep"
	"github.com/hashicorp/terraform-provider-aws/internal/sweep/awsv2"
	"github.com/hashicorp/terraform-provider-aws/names"
)

func RegisterSweepers() {
	awsv2.Register("aws_cloudwatch_event_api_destination", sweepAPIDestination, "aws_cloudwatch_event_connection")
	awsv2.Register("aws_cloudwatch_event_archive", sweepArchives, "aws_cloudwatch_event_bus")
	awsv2.Register("aws_cloudwatch_event_bus", sweepBuses,
		"aws_cloudwatch_event_rule",
		"aws_cloudwatch_event_target",
		"aws_schemas_discoverer",
	)
	awsv2.Register("aws_cloudwatch_event_connection", sweepConnection)
	awsv2.Register("aws_cloudwatch_event_rule", sweepRules, "aws_cloudwatch_event_target")
	awsv2.Register("aws_cloudwatch_event_target", sweepTargets)
}

func sweepAPIDestination(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.EventsClient(ctx)
	input := eventbridge.ListApiDestinationsInput{
		Limit: aws.Int32(100),
	}
	var sweepResources []sweep.Sweepable

	err := listAPIDestinationsPages(ctx, conn, &input, func(page *eventbridge.ListApiDestinationsOutput, lastPage bool) bool {
		if page == nil {
			return !lastPage
		}

		for _, v := range page.ApiDestinations {
			r := resourceAPIDestination()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.Name))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}

		return !lastPage
	})

	if err != nil {
		return nil, err
	}

	return sweepResources, nil
}

func sweepArchives(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.EventsClient(ctx)
	var input eventbridge.ListArchivesInput
	var sweepResources []sweep.Sweepable

	err := listArchivesPages(ctx, conn, &input, func(page *eventbridge.ListArchivesOutput, lastPage bool) bool {
		if page == nil {
			return !lastPage
		}

		for _, v := range page.Archives {
			r := resourceArchive()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.ArchiveName))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}

		return !lastPage
	})

	if err != nil {
		return nil, err
	}

	return sweepResources, nil
}

func sweepBuses(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.EventsClient(ctx)
	var input eventbridge.ListEventBusesInput
	var sweepResources []sweep.Sweepable

	err := listEventBusesPages(ctx, conn, &input, func(page *eventbridge.ListEventBusesOutput, lastPage bool) bool {
		if page == nil {
			return !lastPage
		}

		for _, eventBus := range page.EventBuses {
			name := aws.ToString(eventBus.Name)

			if name == defaultEventBusName {
				tflog.Info(ctx, "Skipping resource", map[string]any{
					names.AttrName: name,
				})
				continue
			}

			r := resourceBus()
			d := r.Data(nil)
			d.SetId(name)

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}

		return !lastPage
	})

	if err != nil {
		return nil, err
	}

	return sweepResources, nil
}

func sweepConnection(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.EventsClient(ctx)
	input := eventbridge.ListConnectionsInput{
		Limit: aws.Int32(100),
	}
	var sweepResources []sweep.Sweepable

	err := listConnectionsPages(ctx, conn, &input, func(page *eventbridge.ListConnectionsOutput, lastPage bool) bool {
		if page == nil {
			return !lastPage
		}

		for _, v := range page.Connections {
			r := resourceConnection()
			d := r.Data(nil)
			d.SetId(aws.ToString(v.Name))

			sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
		}

		return !lastPage
	})

	if err != nil {
		return nil, err
	}

	return sweepResources, nil
}

func sweepRules(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.EventsClient(ctx)
	var input eventbridge.ListEventBusesInput
	var sweepResources []sweep.Sweepable

	err := listEventBusesPages(ctx, conn, &input, func(page *eventbridge.ListEventBusesOutput, lastPage bool) bool {
		if page == nil {
			return !lastPage
		}

		for _, v := range page.EventBuses {
			eventBusName := aws.ToString(v.Name)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey("event_bus_name"), eventBusName)
			input := eventbridge.ListRulesInput{
				EventBusName: aws.String(eventBusName),
			}

			err := listRulesPages(ctx, conn, &input, func(page *eventbridge.ListRulesOutput, lastPage bool) bool {
				if page == nil {
					return !lastPage
				}

				for _, v := range page.Rules {
					ruleName := aws.ToString(v.Name)
					ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), ruleName)
					if managedBy := aws.ToString(v.ManagedBy); managedBy != "" {
						tflog.Info(ctx, "Skipping resource", map[string]any{
							"managed_by": managedBy,
						})
						continue
					}

					r := resourceRule()
					d := r.Data(nil)
					d.SetId(ruleCreateResourceID(eventBusName, ruleName))
					d.Set(names.AttrForceDestroy, true)

					sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
				}

				return !lastPage
			})

			if err != nil {
				continue
			}
		}

		return !lastPage
	})

	if err != nil {
		return nil, err
	}

	return sweepResources, nil
}

func sweepTargets(ctx context.Context, client *conns.AWSClient) ([]sweep.Sweepable, error) {
	conn := client.EventsClient(ctx)
	var input eventbridge.ListEventBusesInput
	var sweepResources []sweep.Sweepable

	err := listEventBusesPages(ctx, conn, &input, func(page *eventbridge.ListEventBusesOutput, lastPage bool) bool {
		if page == nil {
			return !lastPage
		}

		for _, v := range page.EventBuses {
			eventBusName := aws.ToString(v.Name)
			ctx := tflog.SetField(ctx, logging.ResourceAttributeKey("event_bus_name"), eventBusName)
			input := eventbridge.ListRulesInput{
				EventBusName: aws.String(eventBusName),
			}

			err := listRulesPages(ctx, conn, &input, func(page *eventbridge.ListRulesOutput, lastPage bool) bool {
				if page == nil {
					return !lastPage
				}

				for _, v := range page.Rules {
					ruleName := aws.ToString(v.Name)
					ctx := tflog.SetField(ctx, logging.ResourceAttributeKey(names.AttrName), ruleName)
					if managedBy := aws.ToString(v.ManagedBy); managedBy != "" {
						tflog.Info(ctx, "Skipping resource", map[string]any{
							"managed_by": managedBy,
						})
						continue
					}
					input := eventbridge.ListTargetsByRuleInput{
						EventBusName: aws.String(eventBusName),
						Rule:         aws.String(ruleName),
					}

					err := listTargetsByRulePages(ctx, conn, &input, func(page *eventbridge.ListTargetsByRuleOutput, lastPage bool) bool {
						if page == nil {
							return !lastPage
						}

						for _, v := range page.Targets {
							targetID := aws.ToString(v.Id)

							r := resourceTarget()
							d := r.Data(nil)
							d.SetId(targetCreateResourceID(eventBusName, ruleName, targetID))
							d.Set("event_bus_name", eventBusName)
							d.Set(names.AttrForceDestroy, true)
							d.Set(names.AttrRule, ruleName)
							d.Set("target_id", targetID)

							sweepResources = append(sweepResources, sweep.NewSweepResource(r, d, client))
						}

						return !lastPage
					})

					if err != nil {
						continue
					}
				}

				return !lastPage
			})

			if err != nil {
				continue
			}
		}

		return !lastPage
	})

	if err != nil {
		return nil, err
	}

	return sweepResources, nil
}
