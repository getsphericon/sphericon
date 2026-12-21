package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteLegalDocumentsSignUpItemsList is what the sign-up form asks (ADR 0062): the Sign-up items in
// effect, each with the label of its current version. Public.
func (h *Handlers) SiteLegalDocumentsSignUpItemsList(ctx context.Context) (*siteapi.SiteSignupItemList, error) {
	docs, err := h.SignupItems.InEffect(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.SignupItemListPage(pagination.Whole(docs)), nil
}

// SiteLegalDocumentsGet is the current version of a Sign-up item's Legal document, for its public
// page. Public.
func (h *Handlers) SiteLegalDocumentsGet(ctx context.Context, params siteapi.SiteLegalDocumentsGetParams) (*siteapi.SiteLegalDocument, error) {
	doc, err := h.SignupItems.Document(ctx, string(params.Key))
	if err != nil {
		return nil, err
	}
	return new(mapper.LegalDocumentToSite(doc)), nil
}
