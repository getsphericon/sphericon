package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
)

func (h *Handlers) SiteConnectionsGetReception(ctx context.Context, params siteapi.SiteConnectionsGetReceptionParams) (*siteapi.SiteReception, error) {
	setup, err := h.Connections.Reception(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), h.IngestURL)
	if err != nil {
		return nil, err
	}
	return new(mapper.ReceptionToResource(setup)), nil
}

func (h *Handlers) SiteConnectionsListConsentForms(ctx context.Context, params siteapi.SiteConnectionsListConsentFormsParams) (*siteapi.SiteConsentFormList, error) {
	list, err := h.Connections.ConsentForms(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteConsentFormList{Forms: resources.ConsentForms(list.Forms), Incomplete: list.Incomplete}, nil
}

func (h *Handlers) SiteConnectionsPutReception(ctx context.Context, settings *siteapi.SiteReceptionInput, params siteapi.SiteConnectionsPutReceptionParams) (*siteapi.SiteReception, error) {
	in := inputs.ConfigureReception(settings)
	in.Origin = h.IngestURL
	setup, err := h.Connections.ConfigureReception(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID), in)
	if err != nil {
		return nil, err
	}
	return new(mapper.ReceptionToResource(setup)), nil
}
