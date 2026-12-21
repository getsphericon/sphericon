package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func (h *Handlers) ContactsList(ctx context.Context, params externalapi.ContactsListParams) (externalapi.ContactsListRes, error) {
	// The module's one list of Contacts, ascending by id, the one /site reads, with no filter.
	page, err := h.Contacts.List(ctx, auth.TokenScoped(ctx), pagination.ParamsOf(params.Page, params.PageSize), contacts.Filter{})
	if err != nil {
		return nil, err
	}

	return mapper.ContactPage(page), nil
}

func (h *Handlers) ContactsCreate(ctx context.Context, req *externalapi.CreateContactInput, _ externalapi.ContactsCreateParams) (externalapi.ContactsCreateRes, error) {
	c, err := h.Contacts.Create(ctx, auth.TokenScoped(ctx), contactsource.API, inputs.ContactCreate(req))
	if err != nil {
		return nil, err
	}

	created := mapper.ContactCreated(c)
	return &created, nil
}

func (h *Handlers) ContactsGet(ctx context.Context, params externalapi.ContactsGetParams) (externalapi.ContactsGetRes, error) {
	id := resources.EntityKey(params.ContactID)

	c, err := h.Contacts.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}

	read := mapper.ContactETagged(c)
	return &read, nil
}

// ContactsUpdate applies a merge patch to the Contact the request's If-Match names (ADR 0222).
func (h *Handlers) ContactsUpdate(ctx context.Context, req *externalapi.UpdateContactInput, params externalapi.ContactsUpdateParams) (externalapi.ContactsUpdateRes, error) {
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

	read := mapper.ContactETagged(c)
	return &read, nil
}

// tokenRequester is the API token behind the request, as the requester of an Erasure.
func tokenRequester(ctx context.Context) contacterasure.Requester {
	return contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: auth.GetTokenAuth(ctx).TokenID}
}

// ContactsDelete is Erasure (ADR 0021): deleting a Contact removes its personal data.
// It has its own scope, separate from contacts:write, because it is irreversible.
func (h *Handlers) ContactsDelete(ctx context.Context, params externalapi.ContactsDeleteParams) (externalapi.ContactsDeleteRes, error) {
	id := resources.EntityKey(params.ContactID)

	err := h.Erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{ContactID: id},
		tokenRequester(ctx))
	if err != nil {
		return nil, err
	}
	return &externalapi.ContactsDeleteNoContent{}, nil
}

// PrivacyErasuresCreate is Erasure by email address, named in the body so no personal data is in a
// URL (ADR 0021, ADR 0222), under the same scope and rules as deleting by id. It also anonymizes
// delivery records to an address that never had a contact.
func (h *Handlers) PrivacyErasuresCreate(ctx context.Context, req *externalapi.PrivacyRequestInput, _ externalapi.PrivacyErasuresCreateParams) (externalapi.PrivacyErasuresCreateRes, error) {
	email := string(req.Email)
	if err := h.Erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{Email: &email}, tokenRequester(ctx)); err != nil {
		return nil, err
	}
	return &externalapi.PrivacyErasuresCreateNoContent{}, nil
}

// VisitorsDelete is Erasure of an anonymous visitor and its events, which needs no Contact (ADR 0021).
func (h *Handlers) VisitorsDelete(ctx context.Context, params externalapi.VisitorsDeleteParams) (externalapi.VisitorsDeleteRes, error) {
	visitorID := params.VisitorID
	if err := h.Erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{
		VisitorID:        &visitorID,
		VisitorNamespace: visitornamespace.Namespace(params.VisitorNamespace.Or("")),
	}, tokenRequester(ctx)); err != nil {
		return nil, err
	}
	return &externalapi.VisitorsDeleteNoContent{}, nil
}

// ContactsBatchUpsert upserts each Contact independently and reports a per-item result.
func (h *Handlers) ContactsBatchUpsert(ctx context.Context, req *externalapi.UpsertContactsInput, _ externalapi.ContactsBatchUpsertParams) (externalapi.ContactsBatchUpsertRes, error) {
	rows := inputs.ContactIntakes(req.Contacts)
	upserted, err := h.ContactIntake.UpsertBatch(ctx, auth.TokenScoped(ctx), contactsource.API, rows)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactsUpsertedToResult(upserted, ctx)), nil
}
