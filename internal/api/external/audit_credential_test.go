package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// renameContact renames a Contact through /api with the token bearer, then delivers the Audit
// entry it published to the Audit log.
func renameContact(t *testing.T, env *testhelper.TestEnv, bearer string, contactID int64) {
	t.Helper()
	revision := env.ContactRevision(t.Context(), t, contactID)
	// test writes: the Contact update through the credential is the operation under test: every caller asserts the audit entry it records with that credential
	_, err := env.ExternalWithToken(t, bearer).ContactsUpdate(t.Context(),
		&externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilString("Renamed")},
		externalapi.ContactsUpdateParams{ID: entityIDString(contactID), IfMatch: testhelper.ETag(revision)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
}

// contactUpdateCredential is the credential of the one contact.update entry of the Workspace's
// Audit log as /api reads it, which must be of the Contact.
func contactUpdateCredential(t *testing.T, env *testhelper.TestEnv, workspaceID, contactID int64) externalapi.NilAuditCredential {
	t.Helper()
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeAuditRead))
	page, err := reader.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Action: externalapi.NewOptAuditAction(externalapi.AuditActionContactUpdate)})
	require.NoError(t, err)
	targets := lo.Map(page.Items, func(e externalapi.AuditEntryResource, _ int) string { return e.Target.ID.Value })
	require.Equal(t, []string{testhelper.ID(contactID)}, targets)
	return page.Items[0].Credential
}

// The Audit log tells an Agent connection from a person without parsing a name: an entry of a write
// through an Agent connection reads back with the Agent connection, its token and its client (ADR 0132).
func TestTheAuditLogReadsAnAgentConnectionWithItsClient(t *testing.T) {
	env := testhelper.Setup(t)
	lenas := credentials.APIToken.Value(fixtures.LacunaOwnerAgentConnectionPrefix, fixtures.LacunaOwnerAgentConnectionSecret)

	renameContact(t, env, lenas, fixtures.ContactLacunaAdaID)

	viaAPI := contactUpdateCredential(t, env, fixtures.LacunaID, fixtures.ContactLacunaAdaID)
	assert.Equal(t, externalapi.NewNilAuditCredential(externalapi.AuditCredential{
		Kind:       externalapi.AuditCredentialKindAgentConnection,
		TokenId:    externalapi.NewNilString(testhelper.ID(fixtures.LacunaOwnerAgentConnectionID)),
		TokenName:  externalapi.NewNilString(fixtures.LacunaOwnerAgentConnectionName),
		ClientName: externalapi.NewNilString("Example Agent"),
		ClientHost: externalapi.NewNilString("agent.example"),
	}), viaAPI)

	page, err := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail).SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID)})
	require.NoError(t, err)
	entry, found := lo.Find(page.Items, func(e siteapi.AuditEntryResource) bool { return e.Action == siteapi.AuditActionContactUpdate })
	require.True(t, found)
	assert.Equal(t, siteapi.AuditActorKindUser, entry.Actor.Kind, "an Agent connection acts as its User")
	assert.Equal(t, fixtures.LacunaOwnerLenaName, entry.Actor.Name.Value, "the User's name, not one built through the client")
	assert.Equal(t, siteapi.AuditCredentialKindAgentConnection, entry.Credential.Value.Kind)
	assert.Equal(t, "agent.example", entry.Credential.Value.ClientHost.Value)
}

// An Agent connection whose client registered itself dynamically has no host, and is recorded with none.
func TestTheAuditLogReadsAnAgentConnectionOfAClientWithoutAHostWithNone(t *testing.T) {
	env := testhelper.Setup(t)
	mels := credentials.APIToken.Value(fixtures.VehementMemberAgentConnectionPrefix, fixtures.VehementMemberAgentConnectionSecret)

	renameContact(t, env, mels, fixtures.ContactVehementVicID)

	got := contactUpdateCredential(t, env, fixtures.VehementID, fixtures.ContactVehementVicID)
	assert.Equal(t, externalapi.NewNilAuditCredential(externalapi.AuditCredential{
		Kind:       externalapi.AuditCredentialKindAgentConnection,
		TokenId:    externalapi.NewNilString(testhelper.ID(fixtures.VehementMemberAgentConnectionID)),
		TokenName:  externalapi.NewNilString(fixtures.VehementMemberAgentConnectionName),
		ClientName: externalapi.NewNilString("Fixture Connector"),
		ClientHost: externalapi.NilString{Null: true},
	}), got)
}

// A Personal token reads back as itself, with its name, never as its User's session.
func TestTheAuditLogReadsAPersonalTokenAsItself(t *testing.T) {
	env := testhelper.Setup(t)
	mels := credentials.APIToken.Value(fixtures.VehementMemberPersonalTokenPrefix, fixtures.VehementMemberPersonalTokenSecret)

	renameContact(t, env, mels, fixtures.ContactVehementVicID)

	got := contactUpdateCredential(t, env, fixtures.VehementID, fixtures.ContactVehementVicID)
	assert.Equal(t, externalapi.NewNilAuditCredential(externalapi.AuditCredential{
		Kind:       externalapi.AuditCredentialKindPersonalToken,
		TokenId:    externalapi.NewNilString(testhelper.ID(fixtures.VehementMemberPersonalTokenID)),
		TokenName:  externalapi.NewNilString(fixtures.VehementMemberPersonalTokenName),
		ClientName: externalapi.NilString{Null: true},
		ClientHost: externalapi.NilString{Null: true},
	}), got)
}

// The Audit stream carries the credential as columns of the row, so a machine reading the log
// tells an Agent connection from a person too.
func TestTheAuditStreamCarriesTheCredential(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	lenas := credentials.APIToken.Value(fixtures.LacunaOwnerAgentConnectionPrefix, fixtures.LacunaOwnerAgentConnectionSecret)
	renameContact(t, env, lenas, fixtures.ContactLacunaAdaID)

	page := readExportAudit(t, exportClient(t, env, fixtures.LacunaID), "", 0)

	row, found := lo.Find(page.rows, func(r map[string]any) bool { return r["action"] == "contact.update" })
	require.True(t, found)
	assert.Equal(t, "agent_connection", row["credentialKind"])
	assert.Equal(t, testhelper.ID(fixtures.LacunaOwnerAgentConnectionID), row["credentialTokenId"])
	assert.Equal(t, fixtures.LacunaOwnerAgentConnectionName, row["credentialTokenName"])
	assert.Equal(t, "Example Agent", row["credentialClientName"])
	assert.Equal(t, "agent.example", row["credentialClientHost"])
}
