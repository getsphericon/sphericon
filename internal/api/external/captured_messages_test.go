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
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func globexClient(t *testing.T, env *testhelper.TestEnv, scopes ...apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, scopes...))
}

func TestExternalCapturedMessagesAreListedWithTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := globexClient(t, env, "captured_messages:read")

	list, err := c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{})

	require.NoError(t, err)
	listed := lo.Map(list.Items, func(m externalapi.CapturedMessageSummary, _ int) int64 { return testhelper.Key(m.ID) })
	assert.Equal(t, []int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, listed, "newest first, this Workspace's alone")
}

func TestExternalCapturedMessageIsReadWithTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := globexClient(t, env, "captured_messages:read")

	msg, err := c.CapturedMessagesGet(t.Context(), externalapi.CapturedMessagesGetParams{CapturedMessageID: entityIDString(fixtures.CapturedMessageGlobexWelcomeID)})

	require.NoError(t, err)
	assert.Equal(t, fixtures.CapturedMessageGlobexWelcomeSubject, msg.Subject)
	assert.Contains(t, msg.HTML, "start here")
	assert.Equal(t, []string{"https://globex.test/start"}, msg.Links)
	headerNames := lo.Map(msg.Headers, func(h externalapi.CapturedMessageHeader, _ int) string { return h.Name })
	assert.Equal(t, []string{"From", "To", "Subject"}, headerNames)
}

// capturedIDs are the stored Captured messages of every Workspace.
func capturedIDs(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	ids, err := env.Unscoped.CapturedMessage.Query().IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestExternalCapturedMessageIsDeletedAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := globexClient(t, env, "captured_messages:write")
	before := capturedIDs(t, env)

	err := c.CapturedMessagesDelete(t.Context(), externalapi.CapturedMessagesDeleteParams{CapturedMessageID: entityIDString(fixtures.CapturedMessageGlobexWelcomeID)})

	require.NoError(t, err)
	after := capturedIDs(t, env)
	assert.ElementsMatch(t, lo.Without(before, int64(fixtures.CapturedMessageGlobexWelcomeID)), after)
}

// Another Workspace's message is not found, by a read or a delete, and survives.
func TestExternalCapturedMessageOfAnotherWorkspaceIsNotFound(t *testing.T) {
	foreign := testhelper.EID[externalapi.EntityID](fixtures.CapturedMessageUmbrellaID)
	for name, call := range map[string]func(c *externalapi.Client) error{
		"a read": func(c *externalapi.Client) error {
			_, err := c.CapturedMessagesGet(t.Context(), externalapi.CapturedMessagesGetParams{CapturedMessageID: foreign})
			return err
		},
		"a delete": func(c *externalapi.Client) error {
			return c.CapturedMessagesDelete(t.Context(), externalapi.CapturedMessagesDeleteParams{CapturedMessageID: foreign})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := globexClient(t, env, "captured_messages:read", "captured_messages:write")
			before := capturedIDs(t, env)

			err := call(c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			after := capturedIDs(t, env)
			assert.ElementsMatch(t, before, after)
		})
	}
}

func TestExternalCapturedMessagesAreDeletedAllWithinTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := globexClient(t, env, "captured_messages:write")
	others, err := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceIDNEQ(fixtures.GlobexID)).IDs(t.Context())
	require.NoError(t, err)

	err = c.CapturedMessagesDeleteAll(t.Context())

	require.NoError(t, err)
	kept := capturedIDs(t, env)
	assert.ElementsMatch(t, others, kept, "the other Workspaces' messages are untouched")
}

// The captured messages are cleared by a DELETE of their collection; `/captured-messages/all` is
// no address of the API, and a DELETE of it clears nothing.
func TestExternalCapturedMessagesHaveNoAllAddress(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeCapturedMessagesRead, apitokens.ScopeCapturedMessagesWrite)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, apilinks.CapturedMessagesGet("all").String(), nil)
	req.Header.Set("Authorization", "Bearer "+bearer)
	before := capturedIDs(t, env)

	rec := env.Serve(req)

	assert.NotEqual(t, http.StatusNoContent, rec.Code)
	after := capturedIDs(t, env)
	assert.ElementsMatch(t, before, after)
}
