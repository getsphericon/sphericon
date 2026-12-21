package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteJoinDomainsList lists the Workspace's Join domains. Permission join_domains:manage.
func (h *Handlers) SiteJoinDomainsList(ctx context.Context, _ siteapi.SiteJoinDomainsListParams) ([]siteapi.SiteJoinDomainResource, error) {
	s := workspaceScope(ctx)

	rows, err := h.JoinDomains.List(ctx, s)
	if err != nil {
		return nil, err
	}
	return mapper.JoinDomainsToResources(rows), nil
}

// SiteJoinDomainsCreate adds a pending Join domain. Permission join_domains:manage.
func (h *Handlers) SiteJoinDomainsCreate(ctx context.Context, req *siteapi.SiteAddJoinDomainInput, _ siteapi.SiteJoinDomainsCreateParams) (*siteapi.SiteJoinDomainResource, error) {
	s := workspaceScope(ctx)

	d, err := h.JoinDomains.Add(ctx, s, req.Domain)
	if err != nil {
		return nil, err
	}
	return new(mapper.JoinDomainToResource(d)), nil
}

// SiteJoinDomainsVerify checks the TXT record live and verifies the domain. Permission join_domains:manage.
func (h *Handlers) SiteJoinDomainsVerify(ctx context.Context, params siteapi.SiteJoinDomainsVerifyParams) (*siteapi.SiteJoinDomainResource, error) {
	s := workspaceScope(ctx)

	d, err := h.JoinDomains.Verify(ctx, s, resources.EntityKey(params.JoinDomainID))
	if err != nil {
		return nil, err
	}
	return new(mapper.JoinDomainToResource(d)), nil
}

// SiteJoinDomainsRemove removes a Join domain claim. Permission join_domains:manage.
func (h *Handlers) SiteJoinDomainsRemove(ctx context.Context, params siteapi.SiteJoinDomainsRemoveParams) error {
	s := workspaceScope(ctx)

	return h.JoinDomains.Remove(ctx, s, resources.EntityKey(params.JoinDomainID))
}

// SiteDomainJoinGet reads the Workspace's domain join switch. Permission join_domains:manage.
func (h *Handlers) SiteDomainJoinGet(ctx context.Context, _ siteapi.SiteDomainJoinGetParams) (*siteapi.SiteDomainJoinResource, error) {
	w, err := callerWorkspace(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.DomainJoinToResource(w), nil
}

// SiteDomainJoinSet switches the Workspace's domain join on or off. Permission join_domains:manage.
func (h *Handlers) SiteDomainJoinSet(ctx context.Context, req *siteapi.SiteSetDomainJoinInput, _ siteapi.SiteDomainJoinSetParams) (*siteapi.SiteDomainJoinResource, error) {
	s := workspaceScope(ctx)

	in := inputs.DomainJoinSet(req)
	in.Opener = callerMembership(ctx).ID
	w, err := h.Workspaces.SetDomainJoin(ctx, s, nil, in)
	if err != nil {
		return nil, err
	}
	return mapper.DomainJoinToResource(w), nil
}
