package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestPublishedOnsiteFormRemainsStableAcrossDraftEdits(t *testing.T) {
	env := testhelper.Setup(t)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	configLink := applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.AcmeCollectKey}})
	contentLink := func(key string, form formsapi.PublishedForm) applink.Link {
		return applink.At(paths.Forms, "content").With(url.Values{"key": {key}, "id": {string(form.ID)}, "version": {string(form.Version)}})
	}
	request := func(link applink.Link, etag string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, link.On(origin.Origin(env.AppURL)), nil)
		req.Header.Set("If-None-Match", etag)
		return env.Serve(req)
	}

	empty := request(configLink, "")
	require.Equal(t, http.StatusOK, empty.Code)
	assert.JSONEq(t, `{"requireTrackerConsent":false,"sites":[],"forms":[]}`, empty.Body.String())

	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	saved := testFormDocument([]formBlock{
		{Type: "Heading", Props: map[string]any{"id": "headline", "text": "Join the newsletter"}},
		{Type: "Text", Props: map[string]any{"id": "blurb", "text": "A monthly note"}},
	}, nil)
	// test writes: the transition from an empty public list to a draft must leave its validator unchanged
	created, err := member.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name:   "Newsletter",
		Format: siteapi.NewOptSiteOnsiteFormFormat(siteapi.SiteOnsiteFormFormatEmbedded),
		Definition: siteapi.SiteOnsiteFormDefinition{
			Content:  saved,
			Audience: siteapi.SiteOnsiteFormAudienceEveryone,
			URLInclude: siteapi.NewOptSiteOnsiteFormURLRule(siteapi.SiteOnsiteFormURLRule{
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
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotModified, request(configLink, empty.Header().Get("ETag")).Code)

	reviewPath := siteapi.SiteOnsiteFormsReviewParams{WorkspaceID: workspace, OnsiteFormID: created.ID}
	review, err := member.SiteOnsiteFormsReview(t.Context(), reviewPath)
	require.NoError(t, err)
	authors := lo.Map(review.Authors, func(author siteapi.Author, _ int) siteapi.EntityID { return author.User.Value.ID.Value })
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.MemberMaryID)}, authors)
	assert.Equal(t, created.Revision, review.Revision)

	// test writes: the Publish permission is part of the public delivery boundary under test
	_, err = member.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// test writes: the first publication is the transition under test
	published, err := owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: review.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	require.NoError(t, err)

	publishedConfig := request(configLink, empty.Header().Get("ETag"))
	require.Equal(t, http.StatusOK, publishedConfig.Code)
	findForm := func(response *httptest.ResponseRecorder) formsapi.PublishedForm {
		t.Helper()
		var state formsapi.FormConfig
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &state))
		form, found := lo.Find(state.Forms, func(form formsapi.PublishedForm) bool { return string(form.ID) == string(created.ID) })
		require.True(t, found, "published form %s is listed", created.ID)
		return form
	}
	first := findForm(publishedConfig)
	assert.Equal(t, formsapi.SiteOnsiteFormFormatEmbedded, first.Format)
	assert.Equal(t, formsapi.FormPublicAudienceEveryone, first.Audience)
	rules, err := first.Rules.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{"placement":"offers","priority":"high","closeFrequency":"nextVisit","delaySeconds":30,"urlInclude":{"operator":"contains","value":"/offers"}}`, string(rules))
	start := time.Time(first.StartsAt.Value).UTC()
	end := time.Time(first.EndsAt.Value).UTC()
	assert.Equal(t, time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC), start)
	assert.Equal(t, time.Date(2027, 4, 2, 9, 30, 0, 0, time.UTC), end)
	assert.NotContains(t, publishedConfig.Body.String(), "Join the newsletter")

	firstContent := contentLink(fixtures.AcmeCollectKey, first)
	content := request(firstContent, "")
	require.Equal(t, http.StatusOK, content.Code)
	var displayed struct {
		Content json.RawMessage `json:"content"`
	}
	require.NoError(t, json.Unmarshal(content.Body.Bytes(), &displayed))
	assert.JSONEq(t, string(saved), string(displayed.Content))
	assert.Equal(t, http.StatusNotModified, request(firstContent, content.Header().Get("ETag")).Code)
	assert.Equal(t, http.StatusNotFound, request(contentLink(fixtures.GlobexCollectKey, first), "").Code)

	formPath := siteapi.SiteOnsiteFormsGetParams{WorkspaceID: workspace, OnsiteFormID: created.ID}
	editable, err := owner.SiteOnsiteFormsGet(t.Context(), formPath)
	require.NoError(t, err)
	require.True(t, editable.Definition.Set)
	assert.JSONEq(t, string(saved), string(editable.Definition.Value.Content))
	assert.Equal(t, "offers", editable.Definition.Value.Placement.Value)
	assert.Equal(t, "2027-04-01", editable.Definition.Value.Schedule.Value.StartsAt)

	// test writes: the draft edit must leave the first live version intact
	updated, err := member.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Newsletter",
		Definition: siteapi.SiteOnsiteFormDefinition{
			Content: testFormDocument([]formBlock{
				{Type: "Heading", Props: map[string]any{"id": "headline", "text": "Unpublished headline"}},
			}, nil),
			Audience: siteapi.SiteOnsiteFormAudienceEveryone,
			// Another place on the site, and no other rule.
			Placement: siteapi.NewOptString("footer"),
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: published.ID})
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotModified, request(configLink, publishedConfig.Header().Get("ETag")).Code)
	assert.Equal(t, content.Body.String(), request(firstContent, "").Body.String())
	require.True(t, updated.Definition.Set)
	reopened, err := owner.SiteOnsiteFormsGet(t.Context(), formPath)
	require.NoError(t, err)
	require.True(t, reopened.Definition.Set)
	assert.Contains(t, string(reopened.Definition.Value.Content), "Unpublished headline")
	assert.JSONEq(t, string(updated.Definition.Value.Content), string(reopened.Definition.Value.Content))

	// test writes: a Publish with a Revision from before the edit must not affect live visitors.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: published.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.NotEmpty(t, testhelper.SiteMessage(refused))
	assert.Equal(t, http.StatusNotModified, request(configLink, publishedConfig.Header().Get("ETag")).Code)

	review, err = owner.SiteOnsiteFormsReview(t.Context(), reviewPath)
	require.NoError(t, err)
	assert.Equal(t, updated.Revision, review.Revision)

	// test writes: replacement must give the live version its own content and validator
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: review.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	require.NoError(t, err)
	replaced := request(configLink, publishedConfig.Header().Get("ETag"))
	require.Equal(t, http.StatusOK, replaced.Code)
	second := findForm(replaced)
	assert.NotEqual(t, first.Version, second.Version)
	assert.Equal(t, formsapi.SiteOnsiteFormFormatEmbedded, second.Format)
	replacedRules, err := second.Rules.MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{"placement":"footer"}`, string(replacedRules))
	assert.Equal(t, http.StatusNotFound, request(firstContent, "").Code)
	newContent := request(contentLink(fixtures.AcmeCollectKey, second), "")
	require.Equal(t, http.StatusOK, newContent.Code)
	assert.Contains(t, newContent.Body.String(), "Unpublished headline")
}

func TestOnsiteFormRevertAndReactivationKeepTheLiveVersion(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	member := env.SiteActor(t, fixtures.SqMemberEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	live := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, live)

	// test writes: Revert discards this draft while the live version stays publicly displayed.
	draft, err := member.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Signup without tracking consent",
		Definition: siteapi.SiteOnsiteFormDefinition{
			Content: testFormDocument([]formBlock{
				{Type: "Heading", Props: map[string]any{"id": "headline", "text": "Discard this draft"}},
			}, nil),
			Audience: siteapi.SiteOnsiteFormAudienceEveryone,
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	// test writes: Revert by the author clears the draft and its pending approvals.
	_, err = member.SiteOnsiteFormsRevert(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsRevertParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	stillLive := displayedFormVersion(t, env, key, id)
	assert.Equal(t, live, stillLive)
	reverted, err := member.SiteOnsiteFormsGet(t.Context(), siteapi.SiteOnsiteFormsGetParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	assert.True(t, reverted.DraftVersion.Null)
	assert.EqualValues(t, 1, reverted.LiveVersion.Value)
	assert.Contains(t, string(reverted.Definition.Value.Content), "Join the newsletter")

	// test writes: the existing live version can be restored to public configuration without a draft.
	_, err = member.SiteOnsiteFormsDeactivate(t.Context(),
		siteapi.SiteOnsiteFormsDeactivateParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	inactive := displayedFormVersion(t, env, key, id)
	assert.Empty(t, inactive)
	review, err := owner.SiteOnsiteFormsReview(t.Context(), siteapi.SiteOnsiteFormsReviewParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	assert.Empty(t, review.Authors)
	// test writes: Publish with no draft reactivates the same version.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: review.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	reactivated := displayedFormVersion(t, env, key, id)
	assert.Equal(t, live, reactivated)
}

// formBlock is one block of a step of an On-site form's document.
type formBlock struct {
	Type  string         `json:"type"`
	Props map[string]any `json:"props"`
}

func signupFormDocument(firstName bool, permission string) jx.Raw {
	capture := []formBlock{
		{Type: "Heading", Props: map[string]any{"id": "headline", "text": "Join the newsletter"}},
		{Type: "Email", Props: map[string]any{"id": "email", "label": "Email"}},
	}
	if firstName {
		capture = append(capture, formBlock{Type: "FirstName", Props: map[string]any{"id": "first", "label": "First name"}})
	}
	if permission != "" {
		capture = append(capture, formBlock{Type: "Permission", Props: map[string]any{"id": "permission", "label": permission}})
	}
	capture = append(capture, formBlock{Type: "Button", Props: map[string]any{"id": "submit", "label": "Join", "action": "submit"}})
	return testFormDocument(capture, []formBlock{{Type: "Text", Props: map[string]any{"id": "thanks", "text": "Check your inbox."}}})
}

func testFormDocument(capture, success []formBlock) jx.Raw {
	return jx.Raw(lo.Must(json.Marshal(map[string]any{
		"root": map[string]any{"props": map[string]any{
			"theme": map[string]any{"background": "#ffffff", "text": "#172b4d", "accent": "#1459c7", "accentText": "#ffffff"},
			// A step with no blocks is an empty list, not null.
			"capture": append([]formBlock{}, capture...),
			"success": append([]formBlock{}, success...),
		}},
		"content": []any{},
	})))
}

func TestOnsiteFormPublishRefusesInvalidBlocks(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	email := formBlock{Type: "Email", Props: map[string]any{"id": "email", "label": "Email"}}
	button := formBlock{Type: "Button", Props: map[string]any{"id": "submit", "label": "Join", "action": "submit"}}
	thanks := formBlock{Type: "Text", Props: map[string]any{"id": "thanks", "text": "Thank you."}}

	for _, tc := range []struct {
		name    string
		capture []formBlock
		success []formBlock
		field   string
	}{
		{
			name: "unknown block", capture: []formBlock{{Type: "Script", Props: map[string]any{"id": "script"}}},
			field: "definition.content.root.props.capture[0].type",
		},
		{
			name: "executable markup", capture: []formBlock{{Type: "Text", Props: map[string]any{"id": "text", "text": "<img src=x onerror=alert(1)>"}}},
			field: "definition.content.root.props.capture[0].props",
		},
		{
			name: "unsafe capture image", capture: []formBlock{
				email,
				button,
				{Type: "Image", Props: map[string]any{"id": "image", "alt": "Offer", "url": "data:image/svg+xml,invalid"}},
			},
			success: []formBlock{thanks},
			field:   "definition.content.root.props.capture[2].props.url",
		},
		{
			name: "unsafe success link", capture: []formBlock{email, button},
			success: []formBlock{{Type: "UrlButton", Props: map[string]any{"id": "next", "label": "Next", "url": "https://trusted.example@other.example/"}}},
			field:   "definition.content.root.props.success[0].props.url",
		},
		{
			name: "missing submit", capture: []formBlock{email}, success: []formBlock{thanks},
			field: "definition.content.root.props.capture",
		},
		{
			name: "duplicate email", capture: []formBlock{
				email,
				{Type: "Email", Props: map[string]any{"id": "second", "label": "Another email"}},
				button,
			}, success: []formBlock{thanks},
			field: "definition.content.root.props.capture[1]",
		},
		{
			name: "duplicate first name",
			capture: []formBlock{
				email,
				{Type: "FirstName", Props: map[string]any{"id": "first", "label": "First name"}},
				{Type: "FirstName", Props: map[string]any{"id": "second", "label": "Given name"}},
				button,
			}, success: []formBlock{thanks},
			field: "definition.content.root.props.capture[2]",
		},
		{
			name: "duplicate permission",
			capture: []formBlock{
				email,
				{Type: "Permission", Props: map[string]any{"id": "first", "label": "Allow tracking"}},
				{Type: "Permission", Props: map[string]any{"id": "second", "label": "Measure opens and clicks"}},
				button,
			}, success: []formBlock{thanks},
			field: "definition.content.root.props.capture[2]",
		},
		{
			name: "empty permission statement",
			capture: []formBlock{
				email,
				{Type: "Permission", Props: map[string]any{"id": "permission", "label": "  "}},
				button,
			},
			success: []formBlock{thanks},
			field:   "definition.content.root.props.capture[1].props.label",
		},
		{
			name: "success step hidden with the switch off", capture: []formBlock{email, button},
			success: []formBlock{{Type: "CheckInbox", Props: map[string]any{"id": "inbox", "text": "Check your inbox."}}},
			field:   "definition.content.root.props.success",
		},
		{
			name: "check your inbox before a submit", capture: []formBlock{
				email,
				button,
				{Type: "CheckInbox", Props: map[string]any{"id": "inbox", "text": "Check your inbox."}},
			},
			success: []formBlock{thanks},
			field:   "definition.content.root.props.capture[2].type",
		},
		{
			name: "answer on success", capture: []formBlock{email, button}, success: []formBlock{email},
			field: "definition.content.root.props.success[0].type",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// test writes: each draft holds the content whose publication is being checked.
			draft, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
				Name: siteapi.Name(tc.name),
				Definition: siteapi.SiteOnsiteFormDefinition{
					Audience: siteapi.SiteOnsiteFormAudienceEveryone,
					Content:  testFormDocument(tc.capture, tc.success),
				},
			}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
			require.NoError(t, err)

			// test writes: Publish is the public validation boundary for a saved version.
			_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
				siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: draft.ID})
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.NotEmpty(t, refused.Fields[tc.field], "Publish refusal should name %s", tc.field)
			requireHiddenForm(t, env, draft.ID, "invalid drafts stay private")
		})
	}
}

func TestOnsiteFormReviewsMediaAndLinksFromBothSteps(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.MediaURL = "https://media.example.test"
	}))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	capture := []formBlock{
		{Type: "Email", Props: map[string]any{"id": "email", "label": "Email"}},
		{Type: "Button", Props: map[string]any{"id": "submit", "label": "Join", "action": "submit"}},
		{Type: "Image", Props: map[string]any{"id": "logo", "alt": "Offer", "url": "https://media.example.test/logo.png"}},
		{Type: "UrlButton", Props: map[string]any{"id": "details", "label": "Details", "url": "https://offer.example.test:/details"}},
		{Type: "CloseButton", Props: map[string]any{"id": "close", "label": "No thanks"}},
	}
	successLeadingTo := func(next string) []formBlock {
		return []formBlock{
			{Type: "Image", Props: map[string]any{"id": "bonus", "alt": "Your bonus", "url": "https://offer.example.test/bonus.png"}},
			{Type: "UrlButton", Props: map[string]any{"id": "next", "label": "Next", "url": next}},
			{Type: "CloseButton", Props: map[string]any{"id": "done", "label": "Done"}},
		}
	}
	definition := siteapi.SiteOnsiteFormDefinition{
		Audience: siteapi.SiteOnsiteFormAudienceEveryone,
		Content:  testFormDocument(capture, successLeadingTo("https://next.example.test/")),
	}
	// test writes: save the document whose destinations must be reviewed before publication.
	created, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name: "Offer", Definition: definition,
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	reviewPath := siteapi.SiteOnsiteFormsReviewParams{WorkspaceID: workspace, OnsiteFormID: created.ID}
	publishPath := siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: created.ID}
	review, err := owner.SiteOnsiteFormsReview(t.Context(), reviewPath)
	require.NoError(t, err)
	assert.Equal(t, created.Revision, review.Revision)
	media := siteapi.ReviewHost{Host: siteapi.NewOptString("media.example.test"), Uses: []siteapi.HostUse{siteapi.HostUseImage}}
	offer := siteapi.ReviewHost{Host: siteapi.NewOptString("offer.example.test"), New: true, Uses: []siteapi.HostUse{siteapi.HostUseLink, siteapi.HostUseImage}}
	next := siteapi.ReviewHost{Host: siteapi.NewOptString("next.example.test"), New: true, Uses: []siteapi.HostUse{siteapi.HostUseLink}}
	assert.ElementsMatch(t, []siteapi.ReviewHost{media, offer, next}, review.Hosts)

	definition.Content = testFormDocument(capture, successLeadingTo("https://changed.example.test/"))
	// test writes: a saved destination change invalidates the revision previously reviewed.
	edited, err := owner.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Offer", Definition: definition,
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: created.ID})
	require.NoError(t, err)
	// test writes: publishing the stale review must reject the changed destination.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: review.Revision}, publishPath)
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	fresh, err := owner.SiteOnsiteFormsReview(t.Context(), reviewPath)
	require.NoError(t, err)
	assert.Equal(t, edited.Revision, fresh.Revision)
	next.Host = siteapi.NewOptString("changed.example.test")
	assert.ElementsMatch(t, []siteapi.ReviewHost{media, offer, next}, fresh.Hosts)

	// test writes: publication by a member in a session makes its hosts known.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: fresh.Revision}, publishPath)
	require.NoError(t, err)
	published, err := owner.SiteOnsiteFormsReview(t.Context(), reviewPath)
	require.NoError(t, err)
	offer.New, next.New = false, false
	assert.ElementsMatch(t, []siteapi.ReviewHost{media, offer, next}, published.Hosts)
}

func TestOnsiteFormScheduleUsesWorkspaceTimeAndRefusesEmptyWindows(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2031, 5, 31, 14, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	workspace := testhelper.EID[siteapi.EntityID](fixtures.GothamID)
	owner := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	definition := siteapi.SiteOnsiteFormDefinition{
		Audience: siteapi.SiteOnsiteFormAudienceAnonymous,
		Content:  signupFormDocument(false, ""),
		Schedule: siteapi.NewOptFormScheduleInput(siteapi.FormScheduleInput{
			StartsAt: "2031-06-01T10:00:00",
			EndsAt:   "2031-06-01T14:00:00Z",
		}),
	}
	// test writes: creating a draft with equal start and end in different time zones must fail.
	_, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name: "Scheduled newsletter", Definition: definition,
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "definition.schedule")

	definition.Schedule.Value.EndsAt = "2031-06-01T15:00:00Z"
	// test writes: the valid draft supplies the schedule whose public boundaries are checked.
	draft, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
		Name: "Scheduled newsletter", Definition: definition,
	}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: a published form stays active outside its display window.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: draft.ID})
	require.NoError(t, err)
	editable, err := owner.SiteOnsiteFormsGet(t.Context(), siteapi.SiteOnsiteFormsGetParams{
		WorkspaceID: workspace, OnsiteFormID: draft.ID,
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOnsiteFormActivityStateActive, editable.ActivityState)

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet,
		applink.At(paths.Forms, "config").With(url.Values{"key": {fixtures.GothamCollectKey}}).On(origin.Origin(env.AppURL)), nil)
	response := env.Serve(request)
	require.Equal(t, http.StatusOK, response.Code)
	var publishedConfig formsapi.FormConfig
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &publishedConfig))
	form, found := lo.Find(publishedConfig.Forms, func(form formsapi.PublishedForm) bool {
		return string(form.ID) == string(draft.ID)
	})
	require.True(t, found, "an active form remains in public configuration before its display window")
	assert.Equal(t, time.Date(2031, 6, 1, 14, 0, 0, 0, time.UTC), time.Time(form.StartsAt.Value).UTC())
	assert.Equal(t, time.Date(2031, 6, 1, 15, 0, 0, 0, time.UTC), time.Time(form.EndsAt.Value).UTC())
}

func TestOnsiteFormPublishAsksWhatItsFormatNeeds(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	banner := testFormDocument([]formBlock{
		{Type: "Heading", Props: map[string]any{"id": "headline", "text": "Sale"}},
		{Type: "UrlButton", Props: map[string]any{"id": "link", "label": "Shop", "url": "https://shop.example.com/sale"}},
	}, nil)

	// publish saves a draft of the format that holds the banner and publishes it.
	publish := func(t *testing.T, name string, format siteapi.SiteOnsiteFormFormat, placement siteapi.OptString) error {
		t.Helper()
		// test writes: a draft of the format holds a banner, whose publication is being checked.
		draft, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
			Name: siteapi.Name(name), Format: siteapi.NewOptSiteOnsiteFormFormat(format),
			Definition: siteapi.SiteOnsiteFormDefinition{Content: banner, Audience: siteapi.SiteOnsiteFormAudienceEveryone, Placement: placement},
		}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)

		// test writes: Publish is the public validation boundary for a saved version.
		_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
			siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: draft.ID})
		return err
	}
	offers := siteapi.NewOptString("offers")

	slideIn := publish(t, "Slide-in banner", siteapi.SiteOnsiteFormFormatSlideIn, siteapi.OptString{})
	require.NoError(t, slideIn)
	bar := publish(t, "Bar banner", siteapi.SiteOnsiteFormFormatBar, siteapi.OptString{})
	require.NoError(t, bar)
	embedded := publish(t, "Embedded banner", siteapi.SiteOnsiteFormFormatEmbedded, offers)
	require.NoError(t, embedded)

	popup := publish(t, "Popup banner", siteapi.SiteOnsiteFormFormatPopup, siteapi.OptString{})
	asked := testhelper.SiteRefusal(t, popup, http.StatusBadRequest)
	assert.NotEmpty(t, asked.Fields["definition.content.root.props.capture"], "a popup asks for an answer")
	placeless := publish(t, "Placeless banner", siteapi.SiteOnsiteFormFormatEmbedded, siteapi.OptString{})
	nowhere := testhelper.SiteRefusal(t, placeless, http.StatusBadRequest)
	assert.NotEmpty(t, nowhere.Fields["definition.placement"], "an embedded form needs a Placement")
}
