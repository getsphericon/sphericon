package external

import (
	"context"

	"github.com/getsphericon/sphericon/ent/contact"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func (h *Handlers) ContactsList(ctx context.Context, params externalapi.ContactsListParams) (*externalapi.ContactListHeaders, error) {
	page, err := h.contacts.Page(ctx, auth.TokenScoped(ctx), inputs.ContactsPage(params))
	if err != nil {
		return nil, err
	}

	return &externalapi.ContactListHeaders{Response: *mapper.ContactList(page)}, nil
}

func (h *Handlers) ContactsCreate(ctx context.Context, req *externalapi.CreateContactInput, _ externalapi.ContactsCreateParams) (*externalapi.ContactResourceHeaders, error) {
	c, err := h.contacts.Create(ctx, auth.TokenScoped(ctx), contact.SourceAPI, inputs.ContactCreate(req))
	if err != nil {
		return nil, err
	}

	created := mapper.ContactCreated(c)
	return &created, nil
}

func (h *Handlers) ContactsGet(ctx context.Context, params externalapi.ContactsGetParams) (*externalapi.ContactsGetOKHeaders, error) {
	id := int64(params.ID)

	c, err := h.contacts.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}

	read := mapper.ContactETagged(c)
	return &read, nil
}

// ContactsUpdate applies a merge patch to the Contact the request's If-Match names (ADR 0222).
func (h *Handlers) ContactsUpdate(ctx context.Context, req *externalapi.UpdateContactInput, params externalapi.ContactsUpdateParams) (*externalapi.ContactsGetOKHeaders, error) {
	id := int64(params.ID)
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}

	in := inputs.ContactUpdate(req)
	in.Revision = &revision
	c, err := h.contacts.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, problem.Moved(err)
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
func (h *Handlers) ContactsDelete(ctx context.Context, params externalapi.ContactsDeleteParams) (*externalapi.ContactsDeleteNoContent, error) {
	id := int64(params.ID)

	err := h.erasure.Erase(ctx, auth.TokenScoped(ctx), contacterasure.Identifier{ContactID: id},
		tokenRequester(ctx))
	if err != nil {
		return nil, err
	}
	return &externalapi.ContactsDeleteNoContent{}, nil
}

// ContactErasuresCreate is Erasure by id, email address or visitor id, named in the body so no
// personal data is in a URL (ADR 0021, ADR 0222), under the same scope and rules as deleting by id.
// Exactly one identifier is required: the erasure use case refuses anything else.
func (h *Handlers) ContactErasuresCreate(ctx context.Context, req *externalapi.ContactErasureInput, _ externalapi.ContactErasuresCreateParams) (*externalapi.ContactErasuresCreateNoContent, error) {
	id := contacterasure.Identifier{Email: (*string)(req.Email.Ptr()), VisitorID: req.VisitorId.Ptr()}
	if req.ID.Set {
		id.ContactID = int64(req.ID.Value)
	}
	if err := h.erasure.Erase(ctx, auth.TokenScoped(ctx), id, tokenRequester(ctx)); err != nil {
		return nil, err
	}
	return &externalapi.ContactErasuresCreateNoContent{}, nil
}

// ContactsBatchUpsert upserts each Contact independently and reports a per-item result.
func (h *Handlers) ContactsBatchUpsert(ctx context.Context, req *externalapi.UpsertContactsInput, _ externalapi.ContactsBatchUpsertParams) (*externalapi.UpsertContactsResultHeaders, error) {
	upserted, err := h.contacts.UpsertBatch(ctx, auth.TokenScoped(ctx), contact.SourceAPI, inputs.ContactIntakes(req.Contacts))
	if err != nil {
		return nil, err
	}
	outcomes := upserted.Items

	results := make([]externalapi.ContactBatchItemResult, len(outcomes))
	for i, o := range outcomes {
		results[i].Index = int32(i)
		switch {
		case o.Err != nil:
			results[i].Status = externalapi.ContactBatchStatusFailed
			results[i].Error = externalapi.NewOptString(itemError(o.Err))
		case o.Value.Created:
			results[i].Status = externalapi.ContactBatchStatusCreated
		default:
			results[i].Status = externalapi.ContactBatchStatusUpdated
		}
		if o.Err == nil {
			results[i].ContactId = externalapi.NewOptEntityId(externalapi.EntityId(o.Value.Contact.ID))
			results[i].Warnings = mapper.ContactBatchWarnings(o.Value.Warnings)
		}
	}
	return &externalapi.UpsertContactsResultHeaders{Response: externalapi.UpsertContactsResult{Results: results}}, nil
}

// itemError words a batch item's failure for the caller: a refusal of a module as its own
// message, anything else (storage) as a generic one so internals do not leak.
func itemError(err error) string {
	if shown, ok := validation.Shown(err); ok {
		return shown
	}
	return "internal error"
}
