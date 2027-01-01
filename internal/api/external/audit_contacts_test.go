package external_test

import (
	"encoding/json"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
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
	assert.InDelta(t, 2, e.Diff["created"], 0)
	assert.InDelta(t, 1, e.Diff["updated"], 0)
	assert.InDelta(t, 1, e.Diff["failed"], 0)
}

// A Contact edit through /api is audited under the token with the names of the fields only, so
// the entry holds no personal data for an erasure to leave behind.
func TestExternalContactEditIsAuditedWithNamesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	form := &externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName(externalapi.ContactName(gofakeit.New(1).FirstName()))}
	params := externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactBobID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, fixtures.ContactBobID))}

	_, err := writer.ContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entry := assertContactBobAudited(t, env, auditaction.ContactUpdate, string(form.FirstName.Value))
	assert.Equal(t, map[string]any{"first_name": "changed"}, entry.Diff)
}

// An erasure is audited under the token and names nobody.
func TestExternalContactErasureIsAuditedWithoutPersonalData(t *testing.T) {
	env := testhelper.Setup(t)
	eraser := env.ExternalScoped(t, apitokens.ScopeContactsErase)
	params := externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactBobID)}

	err := eraser.ContactsDelete(t.Context(), params)

	require.NoError(t, err)
	assertContactBobAudited(t, env, auditaction.ContactDelete, "Bob")
}

// What was recorded about a Contact stays as it was when the Contact is erased: the entries name
// fields only, so the Erasure has nothing in them to take.
func TestExternalContactErasureLeavesTheEarlierEntries(t *testing.T) {
	env := testhelper.Setup(t)
	eraser := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RelayKeptID, apitokens.ScopeContactsErase))
	params := externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactRelayKeptID)}
	before := env.Unscoped.AuditEntry.GetX(t.Context(), fixtures.AuditEntryRelayKeptContactUpdateID)

	err := eraser.ContactsDelete(t.Context(), params)

	require.NoError(t, err)
	after := env.Unscoped.AuditEntry.GetX(t.Context(), fixtures.AuditEntryRelayKeptContactUpdateID)
	assert.Equal(t, before.String(), after.String())
}

// assertContactBobAudited checks the one queued entry is the action on Bob under a token, and that
// neither his address nor the name it must not hold reaches it.
func assertContactBobAudited(t *testing.T, env *testhelper.TestEnv, action auditaction.Action, name string) *events.AuditEntry {
	t.Helper()
	queued := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(queued, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{action}, actions)
	entry := queued[0]
	assert.Equal(t, events.ActorAPIToken, entry.Actor.Kind)
	assert.Equal(t, testhelper.ID(fixtures.ContactBobID), entry.TargetID)
	assert.Empty(t, entry.TargetName)
	raw, err := json.Marshal(entry)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), fixtures.ContactBobEmail)
	assert.NotContains(t, string(raw), name)
	assert.NotContains(t, string(raw), "Bob")
	return entry
}
