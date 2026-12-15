package external_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func readExportContacts(t *testing.T, c *externalapi.Client, cursor string, limit int32) exportPage {
	t.Helper()
	return readExportStream(t, c, contactsStream, cursor, limit)
}

// exportContactsClient carries the scopes to read the stream and to change a Contact and
// its Tags through the same API a customer uses.
func exportContactsClient(t *testing.T, env *testhelper.TestEnv, workspaceID int64) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeExportRead, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
}

func TestExportContactsRowCarriesColumnsCustomFieldsAndTags(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportContactsClient(t, env, fixtures.AcmeID)

	page := readExportContacts(t, c, "", 0)

	alice := page.row(fixtures.ContactAliceID)
	require.NotNil(t, alice)
	assert.Equal(t, fixtures.ContactAliceEmail, alice["email"])
	assert.Equal(t, "Alice", alice["firstName"])
	assert.Nil(t, alice["phone"])
	assert.Equal(t, []any{"newsletter", "vip"}, alice["tags"])
	assert.Equal(t, map[string]any{}, alice["customFields"])
	liam := page.row(fixtures.ContactLiamID)
	require.NotNil(t, liam)
	assert.Equal(t, "pro", liam["customFields"].(map[string]any)["plan"])
	assert.Equal(t, []any{}, liam["tags"])
}

func TestExportContactsDeliversAContactAgainOnACustomFieldEdit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	c := exportContactsClient(t, env, fixtures.AcmeID)
	before := readExportContacts(t, c, "", 0)

	_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{"plan": jx.Raw(`"team"`)}),
	}, externalapi.ContactsUpdateParams{ID: entityIDString(fixtures.ContactLiamID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(entityIDString(fixtures.ContactLiamID))))})
	require.NoError(t, err)

	after := readExportContacts(t, c, before.cursor, 0)
	liam := after.row(fixtures.ContactLiamID)
	require.NotNil(t, liam, "the edited Contact comes again from the cursor taken before")
	assert.Equal(t, "team", liam["customFields"].(map[string]any)["plan"])
}

func TestExportContactsDeliversAContactAgainOnATagChange(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	c := exportContactsClient(t, env, fixtures.AcmeID)
	before := readExportContacts(t, c, "", 0)

	tag, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "churn-risk"},
		externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)

	attached := readExportContacts(t, c, before.cursor, 0)
	bob := attached.row(fixtures.ContactBobID)
	require.NotNil(t, bob, "attaching a Tag re-delivers the Contact")
	assert.Equal(t, []any{"churn-risk"}, bob["tags"])

	err = c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: entityIDString(fixtures.ContactBobID), TagId: tag.ID})
	require.NoError(t, err)

	detached := readExportContacts(t, c, attached.cursor, 0)
	bob = detached.row(fixtures.ContactBobID)
	require.NotNil(t, bob, "detaching a Tag re-delivers the Contact")
	assert.Equal(t, []any{}, bob["tags"])
}

func TestExportContactsDeliversAContactAgainWhenItsTagIsDeletedFromTheCatalogue(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	c := exportContactsClient(t, env, fixtures.AcmeID)
	tag, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "churn-risk"},
		externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	checkpoint := readExportContacts(t, c, "", 0)
	require.Equal(t, []any{"churn-risk"}, checkpoint.row(fixtures.ContactBobID)["tags"])

	require.NoError(t, c.TagsDelete(ctx, externalapi.TagsDeleteParams{ID: tag.ID}))

	after := readExportContacts(t, c, checkpoint.cursor, 0)
	bob := after.row(fixtures.ContactBobID)
	require.NotNil(t, bob, "deleting a Tag re-delivers the Contact that carried it")
	assert.Equal(t, []any{}, bob["tags"])
}

func TestExportContactsDeletingATagNoContactCarriesDeliversNoContact(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	c := exportContactsClient(t, env, fixtures.AcmeID)
	tag, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "churn-risk"},
		externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	require.NoError(t, c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: entityIDString(fixtures.ContactBobID), TagId: tag.ID}))
	checkpoint := readExportContacts(t, c, "", 0)

	require.NoError(t, c.TagsDelete(ctx, externalapi.TagsDeleteParams{ID: tag.ID}))

	after := readExportContacts(t, c, checkpoint.cursor, 0)
	assert.Empty(t, after.rows)
}

func TestExportContactsPagingLosesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportContactsClient(t, env, fixtures.AcmeID)
	whole := readExportContacts(t, c, "", 0)
	// More rows than one page of three: the paging below crosses pages.
	require.Subset(t, whole.ids(), []int64{fixtures.ContactAliceID, fixtures.ContactBobID, fixtures.ContactCarolID, fixtures.ContactLiamID})

	seen, _ := pageThrough(func(cursor string, limit int32) exportPage { return readExportContacts(t, c, cursor, limit) }, 3, len(whole.rows)+1)

	assert.Equal(t, whole.ids(), seen, "every row exactly once, in order")
}

func TestExportContactsNeedsTheExportReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	for _, scopes := range [][]apitokens.Scope{{}, {apitokens.ScopeContactsRead}, {apitokens.ScopeContactsRead, apitokens.ScopeEventsRead, apitokens.ScopeAuditRead}} {
		c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.AcmeID, scopes...))
		_, err := c.ExportContacts(t.Context(), externalapi.ExportContactsParams{})
		testhelper.ExternalRefusal(t, err, http.StatusForbidden, "scopes %v are refused", scopes)
	}
}

func TestExportContactsAnswers404WithoutTheLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	c := exportContactsClient(t, env, fixtures.AcmeID)

	_, err := c.ExportContacts(t.Context(), externalapi.ExportContactsParams{})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExportContactsNeverReadsAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	acme := readExportContacts(t, exportContactsClient(t, env, fixtures.AcmeID), "", 0)
	initech := readExportContacts(t, exportContactsClient(t, env, fixtures.InitechID), "", 0)

	require.NotNil(t, initech.row(fixtures.ContactErasableID))
	assert.Equal(t, []any{"initech-shared"}, initech.row(fixtures.ContactErasableID)["tags"])
	assert.Nil(t, acme.row(fixtures.ContactErasableID))
	assert.Nil(t, initech.row(fixtures.ContactAliceID))
}

func TestExportContactsRefuseAMalformedCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := exportContactsClient(t, env, fixtures.AcmeID)

	_, err := c.ExportContacts(t.Context(), externalapi.ExportContactsParams{
		Cursor: externalapi.NewOptString("not-a-cursor"),
	})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}
