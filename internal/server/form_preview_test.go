package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSavedOnsiteFormPreviewIsPrivateAndBoundToTheDraft(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	author := env.SiteActor(t, fixtures.MemberMaryEmail)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	definition := siteapi.SiteOnsiteFormDefinition{
		Content: testFormDocument([]formBlock{
			{Type: "Heading", Props: map[string]any{"id": "heading", "text": "Private draft"}},
		}, nil),
		Audience: siteapi.SiteOnsiteFormAudienceEveryone,
	}
	// test writes: previewing a new draft before first Publish is the behavior under test
	created, err := author.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name: "Preview newsletter", Definition: definition,
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	path := siteapi.SiteOnsiteFormsPreviewParams{WorkspaceID: workspace, OnsiteFormID: created.ID}
	issue := func(revision siteapi.Revision) string {
		t.Helper()
		// test writes: request a link for the saved revision under test.
		link, err := author.SiteOnsiteFormsPreview(t.Context(), &siteapi.RevisionInput{Revision: revision}, path)
		require.NoError(t, err)
		require.NotEmpty(t, link.Token)
		return link.Token
	}
	read := func(key, token string) *httptest.ResponseRecorder {
		t.Helper()
		body, err := json.Marshal(map[string]string{"key": key, "token": token})
		require.NoError(t, err)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Forms, "preview").On(origin.Origin(env.AppURL)), bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://shop.example")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("If-None-Match", "*")
		res := env.Serve(req)
		assert.Equal(t, "no-store", res.Header().Get("Cache-Control"))
		assert.Equal(t, "https://shop.example", res.Header().Get("Access-Control-Allow-Origin"))
		assert.Empty(t, res.Header().Get("Access-Control-Allow-Credentials"))
		assert.Empty(t, res.Header().Get("ETag"))
		return res
	}
	token := issue(created.Revision)
	preview := read(fixtures.AcmeCollectKey, token)
	require.Equal(t, http.StatusOK, preview.Code, preview.Body.String())
	assert.Contains(t, preview.Body.String(), "Private draft")
	assert.NotContains(t, preview.Body.String(), token)
	assert.Equal(t, http.StatusBadRequest, read(fixtures.AcmeCollectKey, "").Code)
	assert.Equal(t, http.StatusBadRequest, read(fixtures.AcmeCollectKey, "forged").Code)
	assert.Equal(t, http.StatusBadRequest, read(fixtures.GlobexCollectKey, token).Code)

	config := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.AcmeCollectKey}}).On(origin.Origin(env.AppURL)), nil))
	require.Equal(t, http.StatusOK, config.Code)
	assert.JSONEq(t, `{"requireTrackerConsent":false,"sites":[],"forms":[]}`, config.Body.String())
	assert.Contains(t, config.Header().Get("Cache-Control"), "public")

	definition.Content = testFormDocument([]formBlock{
		{Type: "Heading", Props: map[string]any{"id": "heading", "text": "Revised draft"}},
		{Type: "Email", Props: map[string]any{"id": "email", "label": "Email"}},
		{Type: "Button", Props: map[string]any{"id": "submit", "label": "Join", "action": "submit"}},
	}, []formBlock{
		{Type: "Text", Props: map[string]any{"id": "thanks", "text": "Thank you"}},
	})
	// test writes: an edit must invalidate the earlier preview, even if it retains the draft version ID
	edited, err := author.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: siteapi.Name(created.Name), Definition: definition,
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	require.NoError(t, err)
	// test writes: the old revision must not issue another link.
	_, err = author.SiteOnsiteFormsPreview(t.Context(), &siteapi.RevisionInput{Revision: created.Revision}, path)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, http.StatusGone, read(fixtures.AcmeCollectKey, token).Code)
	configReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.AcmeCollectKey}}).On(origin.Origin(env.AppURL)), nil)
	configReq.Header.Set("If-None-Match", config.Header().Get("ETag"))
	assert.Equal(t, http.StatusNotModified, env.Serve(configReq).Code)

	token = issue(edited.Revision)
	assert.Contains(t, read(fixtures.AcmeCollectKey, token).Body.String(), "Revised draft")
	clock.Advance(time.Hour)
	assert.Equal(t, http.StatusGone, read(fixtures.AcmeCollectKey, token).Code)

	token = issue(edited.Revision)
	// test writes: publishing invalidates the preview even if the draft version becomes the live version
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: edited.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, http.StatusGone, read(fixtures.AcmeCollectKey, token).Code)

	// test writes: a draft that was valid immediately before Archive must cease to be readable
	next, err := author.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: siteapi.Name(created.Name), Definition: siteapi.SiteOnsiteFormDefinition{
			Content: testFormDocument([]formBlock{
				{Type: "Heading", Props: map[string]any{"id": "heading", "text": "Next draft"}},
			}, nil),
			Audience: siteapi.SiteOnsiteFormAudienceEveryone,
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	require.NoError(t, err)
	token = issue(next.Revision)
	// test writes: archiving cuts off the preview
	_, err = owner.SiteOnsiteFormsArchive(t.Context(), siteapi.SiteOnsiteFormsArchiveParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, http.StatusGone, read(fixtures.AcmeCollectKey, token).Code)
}
