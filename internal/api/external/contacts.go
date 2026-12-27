package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// ContactsList lists the Workspace's Contacts, or the ones a Segment matches now, ascending by id: the
// order of the console (ADR 0342). Who is in a Segment tells what its Condition asks, so it takes the
// scope that reads Segments too.
func (h *Handlers) ContactsList(ctx context.Context, params externalapi.ContactsListParams) (*externalapi.ContactPage, error) {
	if params.SegmentID.IsSet() {
		if err := auth.RequireTokenScopes(ctx, apitokens.ScopeSegmentsRead); err != nil {
			return nil, err
		}
	}
	in := inputs.ContactsListInput(params)
	in.Page = pagination.ParamsOf(params.Page, params.PageSize)
	page, err := h.Segments.ContactsList(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}

	return mapper.ContactPage(page), nil
}

func (h *Handlers) ContactsCreate(ctx context.Context, req *externalapi.CreateContactInput, _ externalapi.ContactsCreateParams) (*externalapi.ContactResourceHeaders, error) {
	c, err := h.Contacts.Create(ctx, auth.TokenScoped(ctx), contactsource.API, inputs.ContactCreate(req))
	if err != nil {
		return nil, err
	}

	return new(mapper.ContactCreated(c.Contact)), nil
}

func (h *Handlers) ContactsGet(ctx context.Context, params externalapi.ContactsGetParams) (*externalapi.ContactsGetOKHeaders, error) {
	id := resources.EntityKey(params.ContactID)

	c, err := h.Contacts.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}

	return new(mapper.ContactETagged(c)), nil
}

// ContactsUpdate applies a merge patch to the Contact the request's If-Match names (ADR 0222).
func (h *Handlers) ContactsUpdate(ctx context.Context, req *externalapi.UpdateContactInput, params externalapi.ContactsUpdateParams) (*externalapi.ContactsGetOKHeaders, error) {
	id := resources.EntityKey(params.ContactID)

	in, err := inputs.ContactUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	in.Origin = contactsource.API
	c, err := h.Contacts.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, err
	}

	return new(mapper.ContactETagged(c)), nil
}

// tokenRequester is the API token behind the request, as the requester of an Erasure.
func tokenRequester(ctx context.Context) contacterasure.Requester {
	return contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: auth.GetTokenAuth(ctx).TokenID}
}

// ContactsDelete is Erasure (ADR 0021): deleting a Contact removes its personal data.
// It has its own scope, separate from contacts:write, because it is irreversible.
func (h *Handlers) ContactsDelete(ctx context.Context, params externalapi.ContactsDeleteParams) error {
	id := resources.EntityKey(params.ContactID)

	return h.Erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{ContactID: id},
		tokenRequester(ctx))
}

// PrivacyErasuresCreate is Erasure by email address or phone number, named in the body so no
// personal data is in a URL (ADR 0222): the one Contact erasure use case, with the API token as
// requester.
func (h *Handlers) PrivacyErasuresCreate(ctx context.Context, req *externalapi.PrivacyErasureInput, _ externalapi.PrivacyErasuresCreateParams) error {
	return h.Erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{Address: &req.Address}, tokenRequester(ctx))
}

// VisitorsDelete is Erasure of an anonymous visitor and its events, which needs no Contact (ADR 0021).
func (h *Handlers) VisitorsDelete(ctx context.Context, params externalapi.VisitorsDeleteParams) error {
	visitorID := params.VisitorID
	return h.Erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{
		VisitorID:        &visitorID,
		VisitorNamespace: visitornamespace.Namespace(params.VisitorNamespace.Or("")),
	}, tokenRequester(ctx))
}

// ContactLookupsCreate finds the Contact by the alias key in the body, so that no personal data
// is in a URL. It only reads.
func (h *Handlers) ContactLookupsCreate(ctx context.Context, req *externalapi.LookupContactInput) (*externalapi.LookupContactResult, error) {
	found, err := h.Contacts.Lookup(ctx, auth.TokenScoped(ctx), inputs.ContactAliasKeyIn(req.Key), req.Value)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactLookupToResource(found)), nil
}

// ContactsBatchUpsert upserts each Contact independently and reports a per-item result. A Backfill
// brings them as history, which starts nothing.
func (h *Handlers) ContactsBatchUpsert(ctx context.Context, req *externalapi.UpsertContactsInput, _ externalapi.ContactsBatchUpsertParams) (*externalapi.UpsertContactsResult, error) {
	rows := inputs.ContactIntakes(req.Contacts)
	upsert := h.ContactIntake.UpsertBatch
	if req.Backfill.Or(false) {
		upsert = h.ContactIntake.BackfillBatch
	}
	upserted, err := upsert(ctx, auth.TokenScoped(ctx), contactsource.API, rows)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactsUpsertedToResult(upserted, ctx)), nil
}
