package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func (h *Handlers) ContactsList(ctx context.Context, params externalapi.ContactsListParams) (*externalapi.ContactList, error) {
	page, err := h.Contacts.Page(ctx, auth.TokenScoped(ctx), inputs.ContactsPage(params))
	if err != nil {
		return nil, err
	}

	return mapper.ContactList(page), nil
}

func (h *Handlers) ContactsCreate(ctx context.Context, req *externalapi.CreateContactInput, _ externalapi.ContactsCreateParams) (*externalapi.ContactResourceHeaders, error) {
	c, err := h.Contacts.Create(ctx, auth.TokenScoped(ctx), contact.SourceAPI, inputs.ContactCreate(req))
	if err != nil {
		return nil, err
	}

	created := mapper.ContactCreated(c)
	return &created, nil
}

func (h *Handlers) ContactsGet(ctx context.Context, params externalapi.ContactsGetParams) (*externalapi.ContactsGetOKHeaders, error) {
	id := resources.EntityKey(params.ID)

	c, err := h.Contacts.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}

	read := mapper.ContactETagged(c)
	return &read, nil
}

// ContactsUpdate applies a merge patch to the Contact the request's If-Match names (ADR 0222).
func (h *Handlers) ContactsUpdate(ctx context.Context, req *externalapi.UpdateContactInput, params externalapi.ContactsUpdateParams) (*externalapi.ContactsGetOKHeaders, error) {
	id := resources.EntityKey(params.ID)

	in, err := inputs.ContactUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	c, err := h.Contacts.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, err
	}

	read := mapper.ContactETagged(c)
	return &read, nil
}

// tokenRequester is the API token behind the request, as the requester of an Erasure.
func tokenRequester(ctx context.Context) contacterasure.Requester {
	return contacterasure.Requester{Kind: contacterasure.RequesterAPIToken, ID: auth.GetTokenAuth(ctx).TokenID}
}

// ContactsDelete is Erasure (ADR 0021): deleting a Contact removes its personal data.
// It has its own scope, separate from contacts:write, because it is irreversible.
func (h *Handlers) ContactsDelete(ctx context.Context, params externalapi.ContactsDeleteParams) error {
	id := resources.EntityKey(params.ID)

	err := h.Erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{ContactID: id},
		tokenRequester(ctx))
	if err != nil {
		return err
	}
	return nil
}

// ContactErasuresCreate is Erasure by id, email address or visitor id, named in the body so no
// personal data is in a URL (ADR 0021, ADR 0222), under the same scope and rules as deleting by id.
// Exactly one identifier is required: the erasure use case refuses anything else.
func (h *Handlers) ContactErasuresCreate(ctx context.Context, req *externalapi.ContactErasureInput, _ externalapi.ContactErasuresCreateParams) error {
	return h.Erasure.Erase(ctx, auth.TokenScoped(ctx), inputs.ContactErasureIdentifier(req), tokenRequester(ctx))
}

// ContactsBatchUpsert upserts each Contact independently and reports a per-item result.
func (h *Handlers) ContactsBatchUpsert(ctx context.Context, req *externalapi.UpsertContactsInput, _ externalapi.ContactsBatchUpsertParams) (*externalapi.UpsertContactsResult, error) {
	rows := inputs.ContactIntakes(req.Contacts)
	for i := range rows {
		// The API's content is the customer's own: its unknown Custom fields are declared by use (ADR 0258).
		rows[i].ServerContent = true
	}
	upserted, err := h.Contacts.UpsertBatch(ctx, auth.TokenScoped(ctx), contact.SourceAPI, rows)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactsUpsertedToResult(upserted, ctx)), nil
}
