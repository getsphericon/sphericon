//go:build e2e

package e2e

import (
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// ImportContacts upserts a Contact per email through the batch endpoint and returns their ids, in
// the order of the emails.
func (w *Workspace) ImportContacts(emails ...string) []externalapi.EntityId {
	w.t.Helper()
	items := make([]externalapi.UpsertContactInput, len(emails))
	for i, e := range emails {
		items[i] = externalapi.UpsertContactInput{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(e))}
	}
	results := w.upsertContacts(items...)
	ids := make([]externalapi.EntityId, len(results))
	for i, r := range results {
		ids[i] = r.ContactId.Value
	}
	return ids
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
	expectedIndexes := make([]int32, len(items))
	for i := range items {
		expectedIndexes[i] = int32(i)
	}
	indexes := make([]int32, 0, len(out.Results))
	for _, r := range out.Results {
		indexes = append(indexes, r.Index)
		require.NotEqual(w.t, externalapi.ContactBatchStatusFailed, r.Status, "upsert contact #%d: %s", r.Index, r.Error.Value)
	}
	require.Equal(w.t, expectedIndexes, indexes)
	return out.Results
}

// ContactsOptedOutOfAutomation lists, through the SPA's API, the Contacts the Contacts list shows
// filtered by "Opted out of" the Automation, and returns their ids.
func (w *Workspace) ContactsOptedOutOfAutomation(automationID externalapi.EntityId) []externalapi.EntityId {
	w.t.Helper()
	listed, err := w.site.SiteContactsList(w.t.Context(), siteapi.SiteContactsListParams{
		WorkspaceId:                 w.workspaceID,
		EmailOptedOutOf:             siteapi.NewOptSendingSourceKind(siteapi.SendingSourceKindAutomation),
		EmailOptedOutOfAutomationId: siteapi.NewOptEntityId(siteapi.EntityId(automationID)),
	})
	require.NoError(w.t, err, "list the contacts opted out of the automation")
	return lo.Map(listed.Items, func(c siteapi.SiteContactResource, _ int) externalapi.EntityId { return externalapi.EntityId(c.ID) })
}
