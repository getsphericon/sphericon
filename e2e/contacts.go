//go:build e2e

package e2e

import (
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// ImportContacts upserts a Contact per email through the batch endpoint and returns their ids, in
// the order of the emails. Each address is one the customer's server verified, as a list mailed before
// is: a new Workspace sends marketing email to no other (ADR 0428).
func (w *Workspace) ImportContacts(emails ...string) []externalapi.EntityID {
	w.t.Helper()
	items := make([]externalapi.UpsertContactInput, len(emails))
	for i, e := range emails {
		items[i] = externalapi.UpsertContactInput{
			Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(e)), EmailVerified: externalapi.NewOptBool(true),
		}
	}
	results := w.upsertContacts(items...)
	ids := make([]externalapi.EntityID, len(results))
	for i := range results {
		ids[i] = results[i].ContactID.Value
	}
	return ids
}

// RegisterPerson is the customer's server telling of a person who registered: an upsert that says
// nothing of the address when verified is false, and that it is verified when it is true.
func (w *Workspace) RegisterPerson(email string, verified bool) {
	w.t.Helper()
	person := externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))}
	if verified {
		person.EmailVerified = externalapi.NewOptBool(true)
	}
	w.upsertContacts(person)
}

// ImportContactNamed upserts one Contact with a verified address and a first name, which a message can
// merge in.
func (w *Workspace) ImportContactNamed(email, firstName string) {
	w.t.Helper()
	w.upsertContacts(externalapi.UpsertContactInput{
		Email:         externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		EmailVerified: externalapi.NewOptBool(true),
		FirstName:     externalapi.NewOptNilContactName(externalapi.ContactName(firstName)),
	})
}

// upsertContacts upserts the Contacts through the batch endpoint, requires that none failed and
// returns a result per Contact, in order.
func (w *Workspace) upsertContacts(items ...externalapi.UpsertContactInput) []externalapi.ContactBatchItemResult {
	w.t.Helper()
	res, err := w.api.ContactsBatchUpsert(w.t.Context(), &externalapi.UpsertContactsInput{Contacts: items}, externalapi.ContactsBatchUpsertParams{})
	out := ok[externalapi.UpsertContactsResult](w.t, "upsert contacts", res, err)
	expectedIndexes := make([]int32, len(items))
	for i := range items {
		expectedIndexes[i] = int32(i)
	}
	indexes := make([]int32, 0, len(out.Results))
	for i := range out.Results {
		r := &out.Results[i]
		indexes = append(indexes, r.Index)
		require.NotEqual(w.t, externalapi.ContactBatchStatusFailed, r.Status, "upsert contact #%d: %s", r.Index, r.Error.Value)
	}
	require.Equal(w.t, expectedIndexes, indexes)
	return out.Results
}
