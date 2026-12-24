// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53resolver

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53resolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53resolver/types"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/action/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-provider-aws/internal/enum"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	fwactions "github.com/hashicorp/terraform-provider-aws/internal/framework/actions"
	fwflex "github.com/hashicorp/terraform-provider-aws/internal/framework/flex"
	fwtypes "github.com/hashicorp/terraform-provider-aws/internal/framework/types"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @Action(aws_route53_resolver_update_firewall_domains, name="Update Firewall Domains")
func newUpdateFirewallDomainsAction(context.Context) (action.ActionWithConfigure, error) {
	var a updateFirewallDomainsAction
	a.SetDefaultInvokeTimeout(10 * time.Minute)

	return &a, nil
}

type updateFirewallDomainsAction struct {
	framework.ActionWithModel[updateFirewallDomainsActionModel]
	framework.ActionWithTimeouts
}

func (a *updateFirewallDomainsAction) Schema(ctx context.Context, req action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"domains": schema.SetAttribute{
				CustomType:  fwtypes.SetOfStringType,
				ElementType: types.StringType,
				Required:    true,
				Validators: []validator.Set{
					setvalidator.SizeBetween(1, 1000),
					setvalidator.ValueStringsAre(
						stringvalidator.LengthBetween(1, 255),
						lazystringvalidator.RegexMatches(`^(\*\.)?([0-9A-Za-z-]+\.)*[0-9A-Za-z-]+\.?$`, "must be a domain name, optionally starting with *."),
					),
				},
			},
			"firewall_domain_list_id": schema.StringAttribute{
				Required: true,
			},
			"operation": schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					// REPLACE is left out: AutoAllowlist lists reject it, and on a standard list it would replace the domains that aws_route53_resolver_firewall_domain_list manages.
					stringvalidator.OneOf(enum.Slice(awstypes.FirewallDomainUpdateOperationAdd, awstypes.FirewallDomainUpdateOperationRemove, awstypes.FirewallDomainUpdateOperationDeny)...),
				},
			},
		},
		Blocks: map[string]schema.Block{
			names.AttrTimeouts: timeouts.Block(ctx),
		},
	}
}

func (a *updateFirewallDomainsAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var config updateFirewallDomainsActionModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Config.Get(ctx, &config))
	if resp.Diagnostics.HasError() {
		return
	}

	conn := a.Meta().Route53ResolverClient(ctx)
	domainListID := config.FirewallDomainListID.ValueString()
	operation := awstypes.FirewallDomainUpdateOperation(config.Operation.ValueString())
	domains := fwflex.ExpandFrameworkStringValueSet(ctx, config.Domains)

	ctx = tflog.SetField(ctx, "firewall_domain_list_id", domainListID)
	ctx = tflog.SetField(ctx, "operation", operation)
	cb := fwactions.NewSendProgressFunc(resp)

	if operation == awstypes.FirewallDomainUpdateOperationDeny {
		for _, d := range domains {
			// RSLVR-02404: DENY doesn't accept wildcard domains.
			if strings.HasPrefix(d, "*") {
				smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("domain %q: DENY doesn't accept wildcard domains", d), smerr.ID, domainListID)
				return
			}
		}
	}

	send, err := firewallDomainsToSend(ctx, conn, domainListID, operation, domains)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, domainListID)
		return
	}

	if skipped := len(domains) - len(send); skipped > 0 {
		cb(ctx, "Skipping %d domain(s) on firewall domain list %s: %s needs no change for them", skipped, domainListID, operation)
	}
	if len(send) == 0 {
		cb(ctx, "Firewall domain list %s is already up to date", domainListID)
		return
	}

	cb(ctx, "Sending %s of %d domain(s) to firewall domain list %s...", operation, len(send), domainListID)

	input := route53resolver.UpdateFirewallDomainsInput{
		Domains:              send,
		FirewallDomainListId: aws.String(domainListID),
		Operation:            operation,
	}
	output, err := conn.UpdateFirewallDomains(ctx, &input)
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, domainListID)
		return
	}

	if output.Status == awstypes.FirewallDomainListStatusUpdating || output.Status == awstypes.FirewallDomainListStatusImporting {
		cb(ctx, "Waiting for firewall domain list %s to finish updating...", domainListID)

		if _, err := waitFirewallDomainListUpdated(ctx, conn, domainListID, a.InvokeTimeout(ctx, config.Timeouts)); err != nil {
			smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, domainListID)
			return
		}
	}

	cb(ctx, "%s of %d domain(s) on firewall domain list %s complete", operation, len(send), domainListID)
}

// firewallDomainsToSend returns the domains that change the list, so that the action can be triggered again
// without ADD failing on duplicates (RSLVR-02024) or REMOVE failing on absent domains (RSLVR-02502).
// DENY is always sent: it also records the domain as denied, even when the domain isn't on the list.
// Spellings of one domain that differ only in case or the trailing dot are sent once.
func firewallDomainsToSend(ctx context.Context, conn *route53resolver.Client, domainListID string, operation awstypes.FirewallDomainUpdateOperation, domains []string) ([]string, error) {
	var current map[string]struct{}
	if operation != awstypes.FirewallDomainUpdateOperationDeny {
		var err error
		current, err = findFirewallDomainsByListID(ctx, conn, domainListID)
		if err != nil {
			return nil, err
		}
	}

	var send []string
	seen := make(map[string]struct{})
	for _, d := range domains {
		n := normalizeFirewallDomain(d)
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}

		if operation != awstypes.FirewallDomainUpdateOperationDeny {
			_, onList := current[n]
			if (operation == awstypes.FirewallDomainUpdateOperationAdd) == onList {
				continue
			}
		}

		send = append(send, d)
	}

	return send, nil
}

// findFirewallDomainsByListID returns the list's domains in normalized form.
func findFirewallDomainsByListID(ctx context.Context, conn *route53resolver.Client, domainListID string) (map[string]struct{}, error) {
	input := route53resolver.ListFirewallDomainsInput{
		FirewallDomainListId: aws.String(domainListID),
	}
	domains := make(map[string]struct{})

	pages := route53resolver.NewListFirewallDomainsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("listing domains on firewall domain list %s: %w", domainListID, err)
		}

		for _, v := range page.Domains {
			domains[normalizeFirewallDomain(v)] = struct{}{}
		}
	}

	return domains, nil
}

type updateFirewallDomainsActionModel struct {
	framework.WithRegionModel
	Domains              fwtypes.SetOfString `tfsdk:"domains"`
	FirewallDomainListID types.String        `tfsdk:"firewall_domain_list_id"`
	Operation            types.String        `tfsdk:"operation"`
	Timeouts             timeouts.Value      `tfsdk:"timeouts"`
}
