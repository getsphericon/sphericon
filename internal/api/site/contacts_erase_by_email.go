package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// SitePrivacyErasuresCreate is Erasure by email address (ADR 0021, a Privacy request): the one
// Contact erasure use case, with the signed-in User as requester. Owner or admin only, like
// deleting a Contact. Not found means neither a Contact nor delivery records hold the
// address; an invalid address is refused (contacterasure.ErrInvalidEmail) before anything is
// erased.
func (h *Handlers) SitePrivacyErasuresCreate(ctx context.Context, req *siteapi.SitePrivacyRequestInput, _ siteapi.SitePrivacyErasuresCreateParams) error {
	return h.Erasure.Erase(ctx, workspaceScope(ctx), contacterasure.Identifier{Email: &req.Email}, erasureRequester(ctx))
}

// erasureRequester is the signed-in User as the requester of an Erasure.
func erasureRequester(ctx context.Context) contacterasure.Requester {
	return contacterasure.Requester{Kind: contactevents.RequestedByUser, ID: auth.GetSiteAuth(ctx).User.ID}
}
