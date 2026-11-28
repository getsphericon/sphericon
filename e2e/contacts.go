//go:build e2e

package e2e

import (
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// ImportContacts upserts a Contact per email through the batch endpoint.
func (w *Workspace) ImportContacts(emails ...string) {
	w.t.Helper()
	items := make([]externalapi.UpsertContactInput, len(emails))
	for i, e := range emails {
		items[i] = externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(e))}
	}
	w.upsertContacts(items...)
}

// ImportContactNamed upserts one Contact with a first name, which a message can merge in.
func (w *Workspace) ImportContactNamed(email, firstName string) {
	w.t.Helper()
	w.upsertContacts(externalapi.UpsertContactInput{
		Email:     externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		FirstName: externalapi.NewOptNilString(firstName),
	})
}

// upsertContacts upserts the Contacts through the batch endpoint, requires that none failed and
// returns a result per Contact, in order.
func (w *Workspace) upsertContacts(items ...externalapi.UpsertContactInput) []externalapi.ContactBatchItemResult {
	w.t.Helper()
	res, err := w.api.ContactsBatchUpsert(w.t.Context(), &externalapi.UpsertContactsInput{Contacts: items})
	out := ok[externalapi.UpsertContactsResult](w.t, "upsert contacts", res, err)
	require.Len(w.t, out.Results, len(items))
	for _, r := range out.Results {
		require.NotEqual(w.t, externalapi.ContactBatchStatusFailed, r.Status, "upsert contact #%d: %s", r.Index, r.Error.Value)
	}
	return out.Results
}
