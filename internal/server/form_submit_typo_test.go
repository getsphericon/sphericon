package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestFormHostAcceptsOnlyAfterEmailTypoIsReviewed(t *testing.T) {
	env := testhelper.Setup(t)
	id := testhelper.EID[siteapi.EntityId](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	version := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, version)

	send := func(filling, email string, reviewedEmail ...string) *httptest.ResponseRecorder {
		t.Helper()
		return submitDisplayedForm(t, env, id, version, key, "filling-typo-"+filling, "", email, false, reviewedEmail...)
	}
	warned := func(filling, email, suggestion string, reviewedEmail ...string) {
		t.Helper()
		res := send(filling, email, reviewedEmail...)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		var body map[string]string
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &body))
		assert.Equal(t, "emailSuggestion", body["outcome"])
		assert.Equal(t, suggestion, body["suggestedEmail"])
		assert.Equal(t, "no-store", res.Header().Get("Cache-Control"))
	}
	submitted := func() []*orchestrationevents.OnsiteFormSubmitted {
		return testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	}

	warned("choose-suggestion", "choose@gmaii.com", "choose@gmail.com")
	warned("keep-original", "keep@gmaii.com", "keep@gmail.com")
	warned("keep-original", "keep@gmai.com", "keep@gmail.com", "keep@gmaii.com")
	assert.Empty(t, submitted())
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	for _, email := range []string{"choose@gmaii.com", "keep@gmaii.com", "keep@gmai.com"} {
		contacts, err := owner.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{
			WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqConfirmerID),
			Search:      siteapi.NewOptString(email),
		})
		require.NoError(t, err)
		assert.Empty(t, contacts.Items)
	}
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Empty(t, env.CustomerMail.Messages())

	for _, choice := range []struct{ filling, address, reviewed string }{
		{"choose-suggestion", "choose@gmail.com", "choose@gmail.com"},
		{"keep-original", "keep@gmai.com", "keep@gmai.com"},
		{"ordinary-address", "ordinary@example.org", ""},
	} {
		res := send(choice.filling, choice.address, choice.reviewed)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		res = send(choice.filling, choice.address, choice.reviewed)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	}
	destinations := []string{"choose@gmail.com", "keep@gmai.com", "ordinary@example.org"}
	assert.Equal(t, destinations, lo.Map(submitted(), func(event *orchestrationevents.OnsiteFormSubmitted, _ int) string {
		return event.Email
	}))
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.ElementsMatch(t, destinations, testhelper.MailRecipients(env.CustomerMail.Messages()))
}
