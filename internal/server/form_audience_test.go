package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestFormAudienceWithoutGrantReturnsNoPersonalAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	body := strings.NewReader(testhelper.JSONOf(t, &formsapi.FormAudienceRefusalInput{Key: fixtures.AcmeCollectKey, VisitorID: "100"}))
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Forms, "audience-refusals").On(origin.Origin(env.AppURL)), body)
	request.Header.Set("Content-Type", "application/json")
	response := env.Serve(request)
	assert.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, "[]", response.Body.String())
	assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
}

func TestFormAudienceUsesWorkspaceMembershipAfterIdentify(t *testing.T) {
	env := testhelper.Setup(t)
	key := fixtures.SqConfirmerCollectKey
	member := testhelper.EID[formsapi.EntityID](fixtures.OnsiteFormSqConfirmerMemberID)
	excluded := testhelper.EID[formsapi.EntityID](fixtures.OnsiteFormSqConfirmerExcludedID)
	known := testhelper.EID[formsapi.EntityID](fixtures.OnsiteFormSqConfirmerKnownID)
	anonymous := testhelper.EID[formsapi.EntityID](fixtures.OnsiteFormSqConfirmerAnonymousID)
	everyone := testhelper.EID[formsapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)

	config := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		applink.At(paths.Forms, "config").With(url.Values{"key": {key}}).On(origin.Origin(env.AppURL)), nil))
	require.Equal(t, http.StatusOK, config.Code)
	assert.NotContains(t, config.Body.String(), "segmentId")
	assert.NotContains(t, config.Body.String(), "condition")

	var result formsapi.FormConfig
	require.NoError(t, json.Unmarshal(config.Body.Bytes(), &result))
	versionIDs := make([]formsapi.EntityID, 0, len(result.Forms))
	audiences := make(map[formsapi.EntityID]formsapi.FormPublicAudience, len(result.Forms))
	for _, form := range result.Forms {
		audiences[form.ID] = form.Audience
		versionIDs = append(versionIDs, form.Version)
	}
	assert.Equal(t, formsapi.FormPublicAudienceAnonymous, audiences[anonymous])
	assert.Equal(t, formsapi.FormPublicAudienceEveryone, audiences[everyone])
	assert.Equal(t, formsapi.FormPublicAudiencePersonalized, audiences[member])
	assert.Equal(t, formsapi.FormPublicAudiencePersonalized, audiences[excluded])
	assert.Equal(t, formsapi.FormPublicAudiencePersonalized, audiences[known])

	const device = "form-audience-identify"
	eligible := func(key string) []formsapi.EntityID {
		t.Helper()
		payload, err := json.Marshal(&formsapi.FormAudienceGrantInput{Key: key, VisitorID: device, Versions: versionIDs})
		require.NoError(t, err)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Forms, "audience-grants").On(origin.Origin(env.AppURL)), bytes.NewReader(payload))
		request.Header.Set("Content-Type", "application/json")
		response := env.Serve(request)
		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		assert.Empty(t, response.Header().Get("ETag"))
		var ids []formsapi.EntityID
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &ids))
		return ids
	}

	assert.ElementsMatch(t, []formsapi.EntityID{excluded, anonymous}, eligible(key))
	// test writes: Identify changes the same Visitor's eligibility
	err := env.CollectWithKey(t, key).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: device, Email: collectapi.NewOptNilEmailAddress(fixtures.ContactSqConfirmerAliceEmail),
	})
	require.NoError(t, err)
	// The Segment of the broken-pin form names a Tag the Workspace no longer has: its pinned Condition does
	// not compile, so that form shows to nobody and the other forms still answer (ADR 0316).
	assert.ElementsMatch(t, []formsapi.EntityID{member, known}, eligible(key))
	assert.NotContains(t, eligible(key), testhelper.EID[formsapi.EntityID](fixtures.OnsiteFormSqConfirmerBrokenPinID))
	assert.Empty(t, eligible(fixtures.GlobexCollectKey))
}

// Fixtures: the audiences of the member and the excluded form name one Segment, which Alice is in.
func TestFormAudienceRunsTheSameQueriesForOneSegmentAudienceAndSeveral(t *testing.T) {
	env := testhelper.Setup(t)
	const device = "form-audience-queries"
	// test writes: an audience is read for a Visitor known as a Contact
	err := env.CollectWithKey(t, fixtures.SqConfirmerCollectKey).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: device, Email: collectapi.NewOptNilEmailAddress(fixtures.ContactSqConfirmerAliceEmail),
	})
	require.NoError(t, err)
	version := func(formID int64) int64 {
		return env.Unscoped.OnsiteFormVersion.Query().Where(onsiteformversion.OnsiteFormID(formID)).OnlyIDX(t.Context())
	}
	member, excluded := version(fixtures.OnsiteFormSqConfirmerMemberID), version(fixtures.OnsiteFormSqConfirmerExcludedID)
	s := scoped.New(env.DB, fixtures.SqConfirmerID)
	forms := testhelper.Module[*onsiteforms.Module](env)
	n := testhelper.CountQueries(env)

	one, err := forms.EligibleForms(t.Context(), s, device, []int64{member})
	require.NoError(t, err)
	oneQueries := n.Swap(0)
	several, err := forms.EligibleForms(t.Context(), s, device, []int64{member, excluded})
	require.NoError(t, err)
	severalQueries := n.Load()

	assert.Equal(t, []int64{fixtures.OnsiteFormSqConfirmerMemberID}, one)
	assert.Equal(t, []int64{fixtures.OnsiteFormSqConfirmerMemberID}, several)
	assert.Positive(t, oneQueries)
	assert.Equal(t, oneQueries, severalQueries)
}
