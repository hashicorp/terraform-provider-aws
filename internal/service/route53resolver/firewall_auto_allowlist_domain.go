// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package route53resolver

import (
	"context"
	"fmt"
	"strings"

	"github.com/YakDriver/smarterr"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53resolver"
	awstypes "github.com/aws/aws-sdk-go-v2/service/route53resolver/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-provider-aws/internal/errs"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/fwdiag"
	intflex "github.com/hashicorp/terraform-provider-aws/internal/flex"
	"github.com/hashicorp/terraform-provider-aws/internal/framework"
	lazystringvalidator "github.com/hashicorp/terraform-provider-aws/internal/framework/validators/stringvalidator/lazy"
	"github.com/hashicorp/terraform-provider-aws/internal/retry"
	"github.com/hashicorp/terraform-provider-aws/internal/smerr"
	inttypes "github.com/hashicorp/terraform-provider-aws/internal/types"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// @FrameworkResource("aws_route53_resolver_firewall_auto_allowlist_domain", name="Firewall Auto Allowlist Domain")
// @IdentityAttribute("firewall_domain_list_id")
// @IdentityAttribute("domain")
// @ImportIDHandler("firewallAutoAllowlistDomainImportID")
// @Testing(hasNoPreExistingResource=true)
// @Testing(importStateIdFunc=testAccFirewallAutoAllowlistDomainImportStateIDFunc)
// @Testing(importStateIdAttribute="domain")
// @Testing(existsType="string")
func newFirewallAutoAllowlistDomainResource(context.Context) (resource.ResourceWithConfigure, error) {
	return &firewallAutoAllowlistDomainResource{}, nil
}

const (
	firewallAutoAllowlistDomainIDParts = 2
)

type firewallAutoAllowlistDomainResource struct {
	framework.ResourceWithModel[firewallAutoAllowlistDomainResourceModel]
	framework.WithNoUpdate
	framework.WithImportByIdentity
}

func (r *firewallAutoAllowlistDomainResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			names.AttrDomain: schema.StringAttribute{
				Required: true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 255),
					lazystringvalidator.RegexMatches(`^(\*\.)?([0-9A-Za-z-]+\.)*[0-9A-Za-z-]+\.?$`, "must be a domain name, optionally starting with *."),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"firewall_domain_list_id": schema.StringAttribute{
				Required: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *firewallAutoAllowlistDomainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	conn := r.Meta().Route53ResolverClient(ctx)

	var plan firewallAutoAllowlistDomainResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.Plan.Get(ctx, &plan))
	if resp.Diagnostics.HasError() {
		return
	}

	domainListID, domain := plan.FirewallDomainListID.ValueString(), plan.Domain.ValueString()
	id := firewallAutoAllowlistDomainCreateResourceID(domainListID, domain)

	input := route53resolver.UpdateFirewallDomainsInput{
		Domains:              []string{domain},
		FirewallDomainListId: aws.String(domainListID),
		Operation:            awstypes.FirewallDomainUpdateOperationAdd,
	}
	_, err := conn.UpdateFirewallDomains(ctx, &input)

	// RSLVR-02024: the domain is already on the list, for example as one of the rule's seed domains.
	if errs.IsAErrorMessageContains[*awstypes.ValidationException](err, "RSLVR-02024") {
		smerr.AddError(ctx, &resp.Diagnostics, fmt.Errorf("domain %q is already on firewall domain list %s; import it instead: %w", domain, domainListID, err), smerr.ID, id)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, plan), smerr.ID, id)
}

func (r *firewallAutoAllowlistDomainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	conn := r.Meta().Route53ResolverClient(ctx)

	var state firewallAutoAllowlistDomainResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	domainListID, domain := state.FirewallDomainListID.ValueString(), state.Domain.ValueString()
	id := firewallAutoAllowlistDomainCreateResourceID(domainListID, domain)

	// The configured value is kept in state: the API stores the domain in lowercase with a trailing dot.
	_, err := findFirewallAutoAllowlistDomainByTwoPartKey(ctx, conn, domainListID, domain)
	if retry.NotFound(err) {
		smerr.AddOne(ctx, &resp.Diagnostics, fwdiag.NewResourceNotFoundWarningDiagnostic(err))
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}

	smerr.AddEnrich(ctx, &resp.Diagnostics, resp.State.Set(ctx, &state), smerr.ID, id)
}

func (r *firewallAutoAllowlistDomainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	conn := r.Meta().Route53ResolverClient(ctx)

	var state firewallAutoAllowlistDomainResourceModel
	smerr.AddEnrich(ctx, &resp.Diagnostics, req.State.Get(ctx, &state))
	if resp.Diagnostics.HasError() {
		return
	}

	domainListID, domain := state.FirewallDomainListID.ValueString(), state.Domain.ValueString()
	id := firewallAutoAllowlistDomainCreateResourceID(domainListID, domain)

	input := route53resolver.UpdateFirewallDomainsInput{
		Domains:              []string{domain},
		FirewallDomainListId: aws.String(domainListID),
		Operation:            awstypes.FirewallDomainUpdateOperationRemove,
	}
	_, err := conn.UpdateFirewallDomains(ctx, &input)

	// RSLVR-02502: the domain isn't on the list.
	if errs.IsA[*awstypes.ResourceNotFoundException](err) || errs.IsAErrorMessageContains[*awstypes.ValidationException](err, "RSLVR-02502") {
		return
	}
	if err != nil {
		smerr.AddError(ctx, &resp.Diagnostics, err, smerr.ID, id)
		return
	}
}

func findFirewallAutoAllowlistDomainByTwoPartKey(ctx context.Context, conn *route53resolver.Client, domainListID, domain string) (*string, error) {
	input := route53resolver.ListFirewallDomainsInput{
		FirewallDomainListId: aws.String(domainListID),
	}
	want := normalizeFirewallDomain(domain)

	pages := route53resolver.NewListFirewallDomainsPaginator(conn, &input)
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if errs.IsA[*awstypes.ResourceNotFoundException](err) {
			return nil, smarterr.NewError(&retry.NotFoundError{
				LastError: err,
			})
		}
		if err != nil {
			return nil, smarterr.NewError(err)
		}

		for _, v := range page.Domains {
			if normalizeFirewallDomain(v) == want {
				return aws.String(v), nil
			}
		}
	}

	return nil, smarterr.NewError(&retry.NotFoundError{})
}

// normalizeFirewallDomain returns the form DNS Firewall stores a domain in: lowercase, with a trailing dot.
func normalizeFirewallDomain(domain string) string {
	return strings.ToLower(strings.TrimSuffix(domain, ".")) + "."
}

func firewallAutoAllowlistDomainCreateResourceID(domainListID, domain string) string {
	return domainListID + intflex.ResourceIdSeparator + domain
}

type firewallAutoAllowlistDomainResourceModel struct {
	framework.WithRegionModel
	Domain               types.String `tfsdk:"domain"`
	FirewallDomainListID types.String `tfsdk:"firewall_domain_list_id"`
}

var _ inttypes.ImportIDParser = firewallAutoAllowlistDomainImportID{}

type firewallAutoAllowlistDomainImportID struct{}

func (firewallAutoAllowlistDomainImportID) Parse(id string) (string, map[string]any, error) {
	parts, err := intflex.ExpandResourceId(id, firewallAutoAllowlistDomainIDParts, false)
	if err != nil {
		return "", nil, err
	}

	result := map[string]any{
		"firewall_domain_list_id": parts[0],
		names.AttrDomain:          parts[1],
	}

	return id, result, nil
}
