package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
)

// The Tracking domain operations are thin adapters over internal/domain/sending/trackingdomains
// (ADR 0071), the module /site shares. No operation can set a state: only the live check does.

// trackingDomainResource maps the row, then attaches the CNAME and the ownership TXT to publish,
// which the module builds and the mapper cannot see.
func (h *Handlers) trackingDomainResource(d *ent.TrackingDomain) externalapi.TrackingDomainResource {
	res := mapper.TrackingDomainToResource(d)
	res.Record = mapper.CnameRecordToResource(h.trackingDomains.Record(d))
	res.OwnershipRecord = mapper.OwnershipRecordToResource(h.trackingDomains.OwnershipRecord(d))
	return res
}

// TrackingDomainsList returns the Workspace's Tracking domains with the CNAME to publish.
func (h *Handlers) TrackingDomainsList(ctx context.Context) (*externalapi.TrackingDomainListHeaders, error) {
	rows, err := h.trackingDomains.List(ctx, auth.TokenScoped(ctx))
	if err != nil {
		return nil, err
	}
	items := make([]externalapi.TrackingDomainResource, len(rows))
	for i, d := range rows {
		items[i] = h.trackingDomainResource(d)
	}
	return &externalapi.TrackingDomainListHeaders{Response: externalapi.TrackingDomainList{Items: items}}, nil
}

// TrackingDomainsCreate creates a Tracking domain of the Workspace (the module's Set) and answers
// where it is read.
func (h *Handlers) TrackingDomainsCreate(ctx context.Context, req *externalapi.SetTrackingDomainInput, _ externalapi.TrackingDomainsCreateParams) (*externalapi.TrackingDomainResourceHeaders, error) {
	d, err := h.trackingDomains.Set(ctx, auth.TokenScoped(ctx), req.Host)
	if err != nil {
		return nil, err
	}
	res := h.trackingDomainResource(d)
	return &externalapi.TrackingDomainResourceHeaders{Location: apilinks.TrackingDomainsGet(idOf(res.ID)).String(), Response: res}, nil
}

// TrackingDomainsGet reads one Tracking domain of the Workspace with the records to publish.
func (h *Handlers) TrackingDomainsGet(ctx context.Context, params externalapi.TrackingDomainsGetParams) (*externalapi.TrackingDomainsGetOKHeaders, error) {
	d, err := h.trackingDomains.Get(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := h.trackingDomainResource(d)
	return &externalapi.TrackingDomainsGetOKHeaders{Response: res}, nil
}

// TrackingDomainsVerify checks a Tracking domain now.
func (h *Handlers) TrackingDomainsVerify(ctx context.Context, params externalapi.TrackingDomainsVerifyParams) (*externalapi.TrackingDomainsGetOKHeaders, error) {
	d, err := h.trackingDomains.Verify(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := h.trackingDomainResource(d)
	return &externalapi.TrackingDomainsGetOKHeaders{Response: res}, nil
}

// TrackingDomainsRemove removes a Tracking domain by its role.
func (h *Handlers) TrackingDomainsRemove(ctx context.Context, params externalapi.TrackingDomainsRemoveParams) (*externalapi.TrackingDomainsRemoveNoContent, error) {
	if err := h.trackingDomains.Remove(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID)); err != nil {
		return nil, err
	}
	return &externalapi.TrackingDomainsRemoveNoContent{}, nil
}
