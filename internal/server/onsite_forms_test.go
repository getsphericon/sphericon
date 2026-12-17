package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestPublishedOnsiteFormRemainsStableAcrossDraftEdits(t *testing.T) {
	env := testhelper.Setup(t)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	root := env.AppURL + "/forms/"
	acme := "?key=" + fixtures.AcmeCollectKey
	request := func(path, etag string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, root+path, nil)
		req.Header.Set("If-None-Match", etag)
		return env.Serve(req)
	}

	empty := request("config"+acme, "")
	require.Equal(t, http.StatusOK, empty.Code)
	assert.JSONEq(t, `{"requireTrackerConsent":false,"forms":[]}`, empty.Body.String())

	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the transition from an empty public list to a draft must leave its validator unchanged
	created, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name:   "Newsletter",
		Format: siteapi.NewOptSiteOnsiteFormFormat(siteapi.SiteOnsiteFormFormatEmbedded),
		Definition: siteapi.SiteOnsiteFormDefinition{
			Title: "Join the newsletter", Description: "A monthly note", Audience: siteapi.SiteOnsiteFormAudienceEveryone,
			UrlInclude: siteapi.NewOptSiteOnsiteFormURLRule(siteapi.SiteOnsiteFormURLRule{
				Operator: siteapi.SiteOnsiteFormURLMatchContains, Value: "/offers",
			}),
			DelaySeconds:   siteapi.NewOptInt32(30),
			Placement:      siteapi.NewOptString("offers"),
			Priority:       siteapi.NewOptSiteOnsiteFormPriority(siteapi.SiteOnsiteFormPriorityHigh),
			CloseFrequency: siteapi.NewOptSiteOnsiteFormCloseFrequency(siteapi.SiteOnsiteFormCloseFrequencyNextVisit),
			Schedule: siteapi.NewOptFormScheduleInput(siteapi.FormScheduleInput{
				StartsAt: "2027-04-01",
				EndsAt:   "2027-04-02T10:30:00+01:00",
			}),
		},
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotModified, request("config"+acme, empty.Header().Get("ETag")).Code)

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	// test writes: the Publish permission is part of the public delivery boundary under test
	_, err = member.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceId: workspace, ID: created.ID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// test writes: the first publication is the transition under test
	published, err := owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceId: workspace, ID: created.ID})
	require.NoError(t, err)

	config := request("config"+acme, empty.Header().Get("ETag"))
	require.Equal(t, http.StatusOK, config.Code)
	findForm := func(response *httptest.ResponseRecorder) formsapi.PublishedForm {
		t.Helper()
		var state formsapi.FormConfig
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &state))
		form, found := lo.Find(state.Forms, func(form formsapi.PublishedForm) bool { return string(form.ID) == string(created.ID) })
		require.True(t, found, "published form %s is listed", created.ID)
		return form
	}
	first := findForm(config)
	assert.Equal(t, formsapi.SiteOnsiteFormFormatEmbedded, first.Format)
	assert.Equal(t, formsapi.FormPublicAudienceEveryone, first.Audience)
	rules, err := first.Rules.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{"placement":"offers","priority":"high","closeFrequency":"nextVisit","delaySeconds":30,"urlInclude":{"operator":"contains","value":"/offers"}}`, string(rules))
	start := time.Time(first.StartsAt.Value).UTC()
	end := time.Time(first.EndsAt.Value).UTC()
	assert.Equal(t, time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC), start)
	assert.Equal(t, time.Date(2027, 4, 2, 9, 30, 0, 0, time.UTC), end)
	assert.NotContains(t, config.Body.String(), "Join the newsletter")

	contentPath := "content" + acme + "&id=" + string(first.ID) + "&version=" + string(first.Version)
	content := request(contentPath, "")
	require.Equal(t, http.StatusOK, content.Code)
	assert.Contains(t, content.Body.String(), "Join the newsletter")
	assert.Equal(t, http.StatusNotModified, request(contentPath, content.Header().Get("ETag")).Code)
	assert.Equal(t, http.StatusNotFound, request(strings.Replace(contentPath, fixtures.AcmeCollectKey, fixtures.GlobexCollectKey, 1), "").Code)

	// test writes: the draft edit must leave the first live version intact
	updated, err := owner.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Newsletter",
		Definition: siteapi.SiteOnsiteFormDefinition{
			Title: "Unpublished headline", Audience: siteapi.SiteOnsiteFormAudienceEveryone,
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceId: workspace, ID: published.ID})
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotModified, request("config"+acme, config.Header().Get("ETag")).Code)
	assert.Equal(t, content.Body.String(), request(contentPath, "").Body.String())

	// test writes: replacement must give the live version its own content and validator
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: updated.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceId: workspace, ID: created.ID})
	require.NoError(t, err)
	replaced := request("config"+acme, config.Header().Get("ETag"))
	require.Equal(t, http.StatusOK, replaced.Code)
	second := findForm(replaced)
	assert.NotEqual(t, first.Version, second.Version)
	assert.Equal(t, formsapi.SiteOnsiteFormFormatEmbedded, second.Format)
	assert.Empty(t, second.Rules)
	assert.Equal(t, http.StatusNotFound, request(contentPath, "").Code)
	newContent := request("content"+acme+"&id="+string(second.ID)+"&version="+string(second.Version), "")
	require.Equal(t, http.StatusOK, newContent.Code)
	assert.Contains(t, newContent.Body.String(), "Unpublished headline")
}
