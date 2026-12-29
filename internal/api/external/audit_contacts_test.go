package external_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A batch upsert is an import: ONE contact.import entry (counts only), none per row.
func TestExternalBatchUpsertRecordsOneImportEntry(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalAnchor(t)

	_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("import.one@example.org")},
		{Email: externalapi.NewOptNilEmailAddress("import.two@example.org")},
		{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail)},
		{FirstName: externalapi.NewOptNilContactName("no identity")},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.ContactImport}, actions)
	e := got[0]
	assert.Equal(t, auditaction.ContactImport, e.Action)
	assert.Equal(t, events.ActorAPIToken, e.Actor.Kind)
	assert.Empty(t, e.TargetID)
	raw, err := json.Marshal(e)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "example.org")
	assert.NotContains(t, string(raw), fixtures.ContactAliceEmail)
	assert.EqualValues(t, 2, e.Diff["created"])
	assert.EqualValues(t, 1, e.Diff["updated"])
	assert.EqualValues(t, 1, e.Diff["failed"])
}

// The same Contact edit through /api is audited under the token with names only, and
// deleting the Contact (erasure) leaves the entry as it was: it holds no personal data.
func TestExternalContactEditIsAuditedWithNamesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	ctx := t.Context()

	_, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Renamed")},
		externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactBobID), IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(entityIDString(fixtures.ContactBobID))))})
	require.NoError(t, err)
	err = c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"contact.update", "contact.delete"}, actions)
	for _, e := range got {
		assert.Equal(t, events.ActorAPIToken, e.Actor.Kind)
		assert.Equal(t, testhelper.ID(fixtures.ContactBobID), e.TargetID)
		assert.Empty(t, e.TargetName)
		raw, err := json.Marshal(e)
		require.NoError(t, err)
		assert.NotContains(t, string(raw), fixtures.ContactBobEmail)
		assert.NotContains(t, string(raw), "Renamed")
		assert.NotContains(t, string(raw), "Bob")
	}
	assert.Equal(t, map[string]any{"first_name": "changed"}, got[0].Diff)
}
