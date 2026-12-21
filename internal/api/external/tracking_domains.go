package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// The Tracking domain operations are thin adapters over internal/domain/sending/trackingdomains
// (ADR 0071), the module /site shares. No operation can set a state: only the live check does.

// TrackingDomainsList returns the Workspace's Tracking domains with the CNAME to publish.
func (h *Handlers) TrackingDomainsList(ctx context.Context) (externalapi.TrackingDomainsListRes, error) {
	rows, err := h.TrackingDomains.List(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.TrackingDomainListPage(pagination.Whole(rows)), nil
}

// TrackingDomainsCreate creates a Tracking domain of the Workspace (the module's Set) and answers
// where it is read.
func (h *Handlers) TrackingDomainsCreate(ctx context.Context, req *externalapi.SetTrackingDomainInput, _ externalapi.TrackingDomainsCreateParams) (externalapi.TrackingDomainsCreateRes, error) {
	d, err := h.TrackingDomains.Set(ctx, auth.TokenScoped(ctx), req.Host)
	if err != nil {
		return nil, err
	}
	created := mapper.TrackingDomainCreated(mapper.TrackingDomainToResource(d))
	return &created, nil
}

// TrackingDomainsGet reads one Tracking domain of the Workspace with the records to publish.
func (h *Handlers) TrackingDomainsGet(ctx context.Context, params externalapi.TrackingDomainsGetParams) (externalapi.TrackingDomainsGetRes, error) {
	d, err := h.TrackingDomains.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TrackingDomainID))
	if err != nil {
		return nil, err
	}
	res := mapper.TrackingDomainToResource(d)
	return &res, nil
}

// TrackingDomainsVerify checks a Tracking domain now.
func (h *Handlers) TrackingDomainsVerify(ctx context.Context, params externalapi.TrackingDomainsVerifyParams) (externalapi.TrackingDomainsVerifyRes, error) {
	d, err := h.TrackingDomains.Verify(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TrackingDomainID))
	if err != nil {
		return nil, err
	}
	res := mapper.TrackingDomainToResource(d)
	return &res, nil
}

// TrackingDomainsRemove removes a Tracking domain by its role.
func (h *Handlers) TrackingDomainsRemove(ctx context.Context, params externalapi.TrackingDomainsRemoveParams) (externalapi.TrackingDomainsRemoveRes, error) {
	if err := h.TrackingDomains.Remove(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TrackingDomainID)); err != nil {
		return nil, err
	}
	return &externalapi.TrackingDomainsRemoveNoContent{}, nil
}
