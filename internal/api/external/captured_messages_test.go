package external_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/capturedmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func globexClient(t *testing.T, env *testhelper.TestEnv, scopes ...apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, scopes...))
}

func TestExternalCapturedMessagesAreListedAndReadWithTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := globexClient(t, env, "captured_messages:read")

	list, err := c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{})
	require.NoError(t, err)
	one, err := c.CapturedMessagesGet(t.Context(), externalapi.CapturedMessagesGetParams{ID: testhelper.EID[externalapi.EntityId](fixtures.CapturedMessageGlobexWelcomeID)})
	require.NoError(t, err)

	page := list
	listed := lo.Map(page.Response.Items, func(m externalapi.CapturedMessageSummary, _ int) int64 { return testhelper.Key(m.ID) })
	require.Equal(t, []int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, listed, "newest first")
	msg := one
	assert.Equal(t, fixtures.CapturedMessageGlobexWelcomeSubject, msg.Response.Subject)
	assert.Contains(t, msg.Response.HTML, "start here")
	assert.Equal(t, []string{"https://globex.test/start"}, msg.Response.Links)
	headerNames := lo.Map(msg.Response.Headers, func(h externalapi.CapturedMessageHeader, _ int) string { return h.Name })
	assert.Equal(t, []string{"From", "To", "Subject"}, headerNames)
}

func TestExternalCapturedMessagesNeedTheirScopes(t *testing.T) {
	env := testhelper.Setup(t)
	reader := globexClient(t, env, "captured_messages:read")
	writer := globexClient(t, env, "captured_messages:write")
	id := testhelper.EID[externalapi.EntityId](fixtures.CapturedMessageGlobexWelcomeID)

	_, noRead := writer.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{})
	_, noReadOne := writer.CapturedMessagesGet(t.Context(), externalapi.CapturedMessagesGetParams{ID: id})
	_, noWrite := reader.CapturedMessagesDelete(t.Context(), externalapi.CapturedMessagesDeleteParams{ID: id})
	_, noWriteAll := reader.CapturedMessagesDeleteAll(t.Context())

	testhelper.ExternalRefusal(t, noRead, http.StatusForbidden)
	testhelper.ExternalRefusal(t, noReadOne, http.StatusForbidden)
	testhelper.ExternalRefusal(t, noWrite, http.StatusForbidden)
	testhelper.ExternalRefusal(t, noWriteAll, http.StatusForbidden)
}

func TestExternalCapturedMessagesAreDeletedOneAndAllWithinTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := globexClient(t, env, "captured_messages:read", "captured_messages:write")
	welcome := testhelper.EID[externalapi.EntityId](fixtures.CapturedMessageGlobexWelcomeID)
	others := env.DB.CapturedMessage.Query().Where(capturedmessage.WorkspaceIDNEQ(fixtures.GlobexID)).IDsX(t.Context())

	_, one := c.CapturedMessagesDelete(t.Context(), externalapi.CapturedMessagesDeleteParams{ID: welcome})
	_, again := c.CapturedMessagesDelete(t.Context(), externalapi.CapturedMessagesDeleteParams{ID: welcome})
	_, foreign := c.CapturedMessagesGet(t.Context(), externalapi.CapturedMessagesGetParams{ID: testhelper.EID[externalapi.EntityId](fixtures.CapturedMessageUmbrellaID)})

	require.NoError(t, one)
	testhelper.ExternalRefusal(t, again, http.StatusNotFound)
	testhelper.ExternalRefusal(t, foreign, http.StatusNotFound, "another Workspace's message is not found")

	_, err := c.CapturedMessagesDeleteAll(t.Context())
	require.NoError(t, err)
	list, err := c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{})
	require.NoError(t, err)
	assert.Empty(t, list.Response.Items)
	kept := env.DB.CapturedMessage.Query().IDsX(t.Context())
	assert.ElementsMatch(t, others, kept, "the other Workspaces' messages are untouched")
}

func TestExternalCapturedMessageOfAnotherWorkspaceIsNeitherListedNorDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	c := globexClient(t, env, "captured_messages:read", "captured_messages:write")
	foreign := testhelper.EID[externalapi.EntityId](fixtures.CapturedMessageUmbrellaID)

	list, err := c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{})
	require.NoError(t, err)
	_, deleted := c.CapturedMessagesDelete(t.Context(), externalapi.CapturedMessagesDeleteParams{ID: foreign})

	for _, item := range list.Response.Items {
		assert.NotEqual(t, testhelper.Key(foreign), testhelper.Key(item.ID), "another Workspace's message is not listed")
	}
	testhelper.ExternalRefusal(t, deleted, http.StatusNotFound)
	assert.True(t, env.DB.CapturedMessage.Query().Where(capturedmessage.ID(testhelper.Key(foreign))).ExistX(t.Context()), "and it survives")
}

// The captured messages are cleared by a DELETE of their collection; `/captured-messages/all` is
// no address of the API, and a DELETE of it clears nothing.
func TestExternalCapturedMessagesHaveNoAllAddress(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeCapturedMessagesRead, apitokens.ScopeCapturedMessagesWrite)
	c := env.ExternalWithToken(t, bearer)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, paths.API+"/captured-messages/all", nil)
	req.Header.Set("Authorization", "Bearer "+bearer)

	rec := env.Serve(req)
	list, err := c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{})
	require.NoError(t, err)

	assert.NotEqual(t, http.StatusNoContent, rec.Code)
	listed := lo.Map(list.Response.Items, func(m externalapi.CapturedMessageSummary, _ int) int64 { return testhelper.Key(m.ID) })
	assert.Equal(t, []int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, listed)
}
