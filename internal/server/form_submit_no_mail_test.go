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

func TestFormHostRefusesANewAddressAtADomainThatCannotReceiveMail(t *testing.T) {
	dns := testhelper.NewMailExchangers(nil)
	dns.Missing("nowhere.example")
	dns.Missing("gmaii.com")
	dns.Missing("sqconfirmer.test")
	dns.Fail("flaky.example")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns))
	id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	version := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, version)
	send := func(filling, email string) *httptest.ResponseRecorder {
		t.Helper()
		return submitDisplayedForm(t, env, id, version, key, "filling-no-mail-"+filling, "", email, false)
	}
	submitted := func() []string {
		return lo.Map(testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted),
			func(event *orchestrationevents.OnsiteFormSubmitted, _ int) string { return event.Email })
	}

	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	report := func() siteapi.OnsiteFormFigures {
		t.Helper()
		got, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: id})
		require.NoError(t, err)
		return got.Totals
	}
	before := report()

	res := send("corrected", "new@nowhere.example")
	require.Equal(t, http.StatusBadRequest, res.Code, res.Body.String())
	type fieldProblem struct {
		Pointer string `json:"pointer"`
		Code    string `json:"code"`
		Detail  string `json:"detail"`
	}
	var problem struct {
		Errors []fieldProblem `json:"errors"`
	}
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &problem))
	assert.Equal(t, []fieldProblem{{
		Pointer: "/email", Code: "invalid_value", Detail: "the domain of this email address does not accept mail; check the address for a typo or use another one",
	}}, problem.Errors)
	refused := submitted()
	assert.Empty(t, refused)
	after := report()
	assert.Equal(t, before, after, "a refused submit counts in no figure")
	found, err := owner.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{
		WorkspaceID: workspace,
		Search:      siteapi.NewOptString("new@nowhere.example"),
	})
	require.NoError(t, err)
	assert.Empty(t, found.Items)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	assert.Empty(t, mail)

	// A held address gets the answer of a new one: the form tells nobody whom the Workspace has.
	held := send("held", fixtures.ContactSqConfirmerAliceEmail)
	require.Equal(t, http.StatusBadRequest, held.Code, held.Body.String())
	assert.JSONEq(t, res.Body.String(), held.Body.String())

	res = send("typo", "typo@gmaii.com")
	require.Equal(t, http.StatusOK, res.Code, "the typo suggestion answers first: %s", res.Body.String())

	for filling, email := range map[string]string{
		"corrected":  "new@example.org",
		"unjudged":   "unjudged@flaky.example",
		"role":       "info@example.net",
		"disposable": "visitor@mailinator.com",
	} {
		res := send(filling, email)
		require.Equal(t, http.StatusOK, res.Code, "%s: %s", email, res.Body.String())
	}
	accepted := submitted()
	assert.ElementsMatch(t, []string{
		"new@example.org", "unjudged@flaky.example", "info@example.net", "visitor@mailinator.com",
	}, accepted)
}
