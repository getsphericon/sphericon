package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestFormAudienceWithoutGrantReturnsNoPersonalAnswer(t *testing.T) {
	env := testhelper.Setup(t)
	body := strings.NewReader(`{"key":"` + fixtures.AcmeCollectKey + `","visitorId":"100"}`)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, env.AppURL+"/forms/audience-refusals", body)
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
		env.AppURL+"/forms/config?key="+key, nil))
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
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, env.AppURL+"/forms/audience-grants", bytes.NewReader(payload))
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
	_, err := env.CollectWithKey(t, key).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: device, Email: collectapi.NewOptNilEmailAddress(fixtures.ContactSqConfirmerAliceEmail),
	})
	require.NoError(t, err)
	// The Segment of the broken-pin form names a Tag the Workspace no longer has: its pinned Condition does
	// not compile, so that form shows to nobody and the other forms still answer (ADR 0316).
	assert.ElementsMatch(t, []formsapi.EntityID{member, known}, eligible(key))
	assert.NotContains(t, eligible(key), testhelper.EID[formsapi.EntityID](fixtures.OnsiteFormSqConfirmerBrokenPinID))
	assert.Empty(t, eligible(fixtures.GlobexCollectKey))
}
