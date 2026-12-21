package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// joinLinkResource is the Join link as its managers read it, empty for none.
func (h *Handlers) joinLinkResource(link *joinlinks.Link) siteapi.SiteJoinLinkResource {
	if link == nil {
		return mapper.JoinLinkToResource(resources.JoinLink{})
	}
	return mapper.JoinLinkToResource(resources.JoinLink{
		URL:       pagelinks.JoinToken(link.Token).On(h.AppURL),
		ExpiresAt: &link.ExpiresAt,
		NotifyMe:  &link.NotifyCreator,
	})
}

// SiteJoinLinkGet reads the Workspace's Join link, empty while it has none (ADR 0317).
func (h *Handlers) SiteJoinLinkGet(ctx context.Context, _ siteapi.SiteJoinLinkGetParams) (*siteapi.SiteJoinLinkResource, error) {
	link, err := h.JoinLinks.Current(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return new(h.joinLinkResource(link)), nil
}

// SiteJoinLinkCreate makes the Workspace's Join link, ending the one it had. Permission members:manage.
func (h *Handlers) SiteJoinLinkCreate(ctx context.Context, req *siteapi.SiteCreateJoinLinkInput, _ siteapi.SiteJoinLinkCreateParams) (*siteapi.SiteJoinLinkResource, error) {
	in := inputs.JoinLinkCreate(req)
	in.CreatorID = auth.GetSiteAuth(ctx).User.ID
	link, err := h.JoinLinks.Create(ctx, workspaceScope(ctx), h.actor(ctx), in)
	if err != nil {
		return nil, err
	}
	return new(h.joinLinkResource(link)), nil
}

// SiteJoinLinkRevoke ends the Workspace's Join link. Permission members:manage.
func (h *Handlers) SiteJoinLinkRevoke(ctx context.Context, _ siteapi.SiteJoinLinkRevokeParams) error {
	return h.JoinLinks.Revoke(ctx, workspaceScope(ctx), h.actor(ctx))
}

// SitePublicJoinLinksLookup reveals the Workspace of a standing Join link so the public join page
// can render. Session-less: the token is the authorization.
func (h *Handlers) SitePublicJoinLinksLookup(ctx context.Context, params siteapi.SitePublicJoinLinksLookupParams) (*siteapi.SiteJoinLinkLookupResult, error) {
	link, err := h.JoinLinks.Standing(ctx, params.Token)
	if err != nil {
		return nil, err
	}
	return mapper.JoinLinkToLookupResult(link), nil
}

// SitePublicJoinLinksAccept makes the signed-in Verified User a member of the link's Workspace at
// once, and answers it. A Deactivated member is not admitted (ADR 0318).
func (h *Handlers) SitePublicJoinLinksAccept(ctx context.Context, params siteapi.SitePublicJoinLinksAcceptParams) (*siteapi.SiteJoinedWorkspace, error) {
	ws, err := h.Users.Joining.JoinByLink(ctx, params.Token, auth.GetSiteAuth(ctx).User)
	if err != nil {
		return nil, err
	}
	return mapper.WorkspaceToJoined(ws), nil
}
