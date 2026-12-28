package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteContactErasuresCreate starts the erasure of the Contacts selected in the Contacts list, chosen ones
// or all its filter matches (ADR 0283).
func (h *Handlers) SiteContactErasuresCreate(ctx context.Context, req *siteapi.SiteStartContactErasureInput, params siteapi.SiteContactErasuresCreateParams) (*siteapi.SiteContactErasureStart, error) {
	member := callerMembership(ctx)
	selection := inputs.ContactErasure(req)
	selection.Filter = inputs.ContactsSelectionFilter(params)
	start, err := h.BulkErasure.Start(ctx, workspaceScope(ctx), bulkerasure.Confirmation{
		Of: selection, Count: int(req.ConfirmedCount),
		Actor: bulkerasure.Actor{MemberID: member.ID, UserID: member.UserID},
	})
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactErasureStartToResource(start)), nil
}

// SiteContactErasuresList lists the Workspace's erasures of many Contacts, newest first.
func (h *Handlers) SiteContactErasuresList(ctx context.Context, params siteapi.SiteContactErasuresListParams) (*siteapi.SiteContactErasuresListOK, error) {
	page, err := h.BulkErasure.Page(ctx, workspaceScope(ctx), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.ContactErasuresListPage(page.Map(mapper.ContactErasureToResource)), nil
}

// SiteContactErasuresGet reads one erasure of many Contacts.
func (h *Handlers) SiteContactErasuresGet(ctx context.Context, params siteapi.SiteContactErasuresGetParams) (*siteapi.SiteContactErasure, error) {
	job, err := h.BulkErasure.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.ErasureID))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactErasureToResource(job)), nil
}

// SiteContactErasuresStop stops one after its admitted batch.
func (h *Handlers) SiteContactErasuresStop(ctx context.Context, params siteapi.SiteContactErasuresStopParams) (*siteapi.SiteContactErasure, error) {
	job, err := h.BulkErasure.Stop(ctx, workspaceScope(ctx), resources.EntityKey(params.ErasureID))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactErasureToResource(job)), nil
}
