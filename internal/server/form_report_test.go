package server_test

import (
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestPopupReportCountsAcceptedFillingsAndKeepsFiguresAfterErasure(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, time.December, 18, 4, 59, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	content := testFormDocument(
		`{"type":"Heading","props":{"id":"headline","text":"Join the newsletter"}},
		 {"type":"Email","props":{"id":"email","label":"Email"}},
		 {"type":"FirstName","props":{"id":"first","label":"First name"}},
		 {"type":"Button","props":{"id":"submit","label":"Join","action":"submit"}},
		 {"type":"UrlButton","props":{"id":"details","url":"https://example.com/details","label":"Details"}}`,
		`{"type":"UrlButton","props":{"id":"next","url":"https://example.com/next","label":"Next offer"}}`,
	)
	// test writes: both steps have a URL action so observations can name the action's actual step.
	popup, err := owner.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Form under test", Definition: siteapi.SiteOnsiteFormDefinition{
			Audience: siteapi.SiteOnsiteFormAudienceEveryone, Content: content,
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: form})
	require.NoError(t, err)
	// test writes: publish the fixture form that accepts the fillings counted in this report.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: popup.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: form})
	require.NoError(t, err)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	require.NotEmpty(t, version)
	observe := func(key, visitor, observation, action, step, device string) int {
		t.Helper()
		body := fmt.Sprintf(`{"formId":%q,"versionId":%q,"visitorId":%q,"clientEventId":%q,"kind":%q,"step":%q,"device":%q,"context":{"page":"https://example.com/signup"}}`, form, version, visitor, observation, action, step, device)
		return postJSON(t, env, "/collect/onsite-form-observations", body, map[string]string{"x-collect-key": key}).Code
	}
	require.Equal(t, http.StatusBadRequest, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-a", "popup-view-a", "shown", string(onsiteformdef.StepSuccess), "mobile"))
	require.Equal(t, http.StatusBadRequest, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-a", "", "clicked", string(onsiteformdef.StepCapture), "mobile"))
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-a", "popup-view-a", "shown", "capture", "mobile"))
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-a", "popup-close-a", "closed", "capture", "mobile"))
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-b", "popup-view-b", "shown", "capture", "mobile"))
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-b", "popup-view-b", "shown", "capture", "mobile"))
	require.Equal(t, http.StatusNotFound, observe(fixtures.GlobexCollectKey, "popup-viewer-b", "popup-view-b", "shown", "capture", "mobile"))

	email := "new-popup-contact@example.com"
	post := func(filling, address string, badProof bool) int {
		t.Helper()
		return submitDisplayedForm(t, env, form, version, fixtures.SqConfirmerCollectKey, filling, "", address, badProof).Code
	}
	submitNew := func() {
		t.Helper()
		response := submitDisplayedForm(t, env, form, version, fixtures.SqConfirmerCollectKey, "popup-new-filling", "popup-viewer-b", email, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
	submitNew()
	submitNew()
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-b", "popup-success-click", "clicked", "success", "mobile"))
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-b", "popup-success-click", "clicked", "success", "mobile"))
	require.Equal(t, http.StatusNotFound, observe(fixtures.GlobexCollectKey, "popup-viewer-b", "popup-success-click", "clicked", "success", "mobile"))
	firstReport, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: form})
	require.NoError(t, err)
	assert.Equal(t, siteapi.OnsiteFormFigures{Views: 2, Closes: 1, Clicks: 1, Submits: 1, NewContacts: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(new(0.5))}, firstReport.Totals)

	// test writes: replace the displayed version before the retry and the next filling.
	draft, err := owner.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Replacement popup", Definition: siteapi.SiteOnsiteFormDefinition{
			Audience: siteapi.SiteOnsiteFormAudienceEveryone, Content: content, ShowPopupDirectly: siteapi.NewOptBool(true),
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: form})
	require.NoError(t, err)
	// test writes: the new publication must not relabel the retry or the old display.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: form})
	require.NoError(t, err)
	replacement := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	require.NotEqual(t, version, replacement)

	clock.Advance(2 * time.Minute)
	require.Equal(t, http.StatusOK, post("popup-new-filling", email, false))
	require.Equal(t, http.StatusOK, post("popup-known-filling", fixtures.ContactSqConfirmerAliceEmail, false))
	original := version
	version = replacement
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-b", "popup-capture-click", "clicked", "capture", "desktop"))
	require.Equal(t, http.StatusOK, post("popup-replacement-filling", fixtures.ContactSqConfirmerAliceEmail, false))
	require.Equal(t, http.StatusBadRequest, post("popup-refused-filling", "refused@example.com", true))

	for _, action := range []string{systemevent.OnsiteFormSubmitted, systemevent.OnsiteFormShown, systemevent.OnsiteFormClosed, systemevent.OnsiteFormClicked} {
		// test writes: a custom Event claiming the reserved action must be rejected.
		err = testhelper.CollectEvents(t.Context(), env.CollectWithKey(t, fixtures.SqConfirmerCollectKey), &collectapi.CollectEventsInput{
			Events: []collectapi.CollectEventInput{{VisitorID: "popup-custom-visitor", Action: action}},
		})
		testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	}
	assertPopupReportEvents(t, env, form, original, replacement, email)

	read := func() *siteapi.OnsiteFormReport {
		t.Helper()
		report, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: form})
		require.NoError(t, err)
		return report
	}
	before := read()
	assert.Equal(t, siteapi.OnsiteFormFigures{Views: 2, Closes: 1, Clicks: 2, Submits: 3, NewContacts: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(new(1.5))}, before.Totals)
	wantDays := make([]siteapi.OnsiteFormReportDay, 0, 30)
	firstDay := time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC)
	for i := range 28 {
		wantDays = append(wantDays, siteapi.OnsiteFormReportDay{Day: firstDay.AddDate(0, 0, i).Format(time.DateOnly), SubmitRate: siteapi.NewNilFloat64FromPtr(nil)})
	}
	wantDays = append(wantDays,
		siteapi.OnsiteFormReportDay{Day: "2026-12-17", Views: 2, Closes: 1, Clicks: 1, Submits: 1, NewContacts: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(new(0.5))},
		siteapi.OnsiteFormReportDay{Day: "2026-12-18", Clicks: 1, Submits: 2, SubmitRate: siteapi.NewNilFloat64FromPtr(nil)},
	)
	assert.Equal(t, wantDays, before.Daily)

	list, err := owner.SiteOnsiteFormsList(t.Context(), siteapi.SiteOnsiteFormsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	item, found := lo.Find(list.Items, func(item siteapi.SiteOnsiteFormListItem) bool { return item.ID == form })
	require.True(t, found)
	assert.EqualValues(t, 1, item.NewContacts)
	assert.EqualValues(t, 2, item.Views)
	assert.Equal(t, siteapi.NewNilFloat64FromPtr(new(1.5)), item.SubmitRate)

	foreign := env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err = foreign.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), OnsiteFormID: form,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	// test writes: erase the new Contact and its individual Form submit.
	require.NoError(t, owner.SitePrivacyErasuresCreate(t.Context(), &siteapi.SitePrivacyRequestInput{Email: email}, siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: workspace}))
	assert.Equal(t, before, read())

	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-c", "popup-view-c", "shown", "capture", "mobile"))
	weighted := read()
	assert.Equal(t, siteapi.NewNilFloat64FromPtr(new(1.0)), weighted.Totals.SubmitRate)
	assert.Equal(t, siteapi.NewNilFloat64FromPtr(new(2.0)), weighted.Daily[29].SubmitRate)
	clock.Advance(time.Hour)
	version = original
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-a", "popup-late-close", "closed", string(onsiteformdef.StepCapture), "mobile"))
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-b", "popup-late-click", "clicked", string(onsiteformdef.StepSuccess), "mobile"))
	require.Equal(t, http.StatusNoContent, observe(fixtures.SqConfirmerCollectKey, "popup-viewer-b", "popup-late-click", "clicked", string(onsiteformdef.StepSuccess), "mobile"))
	lateReport := read()
	assert.EqualValues(t, 2, lateReport.Totals.Closes)
	assert.EqualValues(t, 3, lateReport.Totals.Clicks)
}

func assertPopupReportEvents(t *testing.T, env *testhelper.TestEnv, form siteapi.EntityID, original, replacement, email string) {
	t.Helper()
	shown := testhelper.Queued[*orchestrationevents.OnsiteFormObserved](t, env, systemevent.OnsiteFormShown)
	shownVisitors := lo.Map(shown, func(ev *orchestrationevents.OnsiteFormObserved, _ int) string { return ev.VisitorID })
	require.Equal(t, []string{"popup-viewer-a", "popup-viewer-b"}, shownVisitors)
	assert.Equal(t, "mobile", shown[0].Properties["device"])
	assert.Equal(t, "capture", shown[0].Properties["step"])
	assert.Equal(t, "https://example.com/signup", shown[0].Properties["page"])
	closed := testhelper.Queued[*orchestrationevents.OnsiteFormObserved](t, env, systemevent.OnsiteFormClosed)
	closedVisitors := lo.Map(closed, func(ev *orchestrationevents.OnsiteFormObserved, _ int) string { return ev.VisitorID })
	assert.Equal(t, []string{"popup-viewer-a"}, closedVisitors)

	clicked := testhelper.Queued[*orchestrationevents.OnsiteFormObserved](t, env, systemevent.OnsiteFormClicked)
	require.Equal(t, []string{string(collectapi.OnsiteFormObservationStepSuccess), string(collectapi.OnsiteFormObservationStepCapture)}, lo.Map(clicked, func(ev *orchestrationevents.OnsiteFormObserved, _ int) string {
		return fmt.Sprint(ev.Properties["step"])
	}))
	assert.Equal(t, "popup-viewer-b", clicked[0].VisitorID)
	assert.Equal(t, string(form), clicked[0].Properties["formId"])
	assert.Equal(t, original, clicked[0].Properties["versionId"])
	assert.Equal(t, "mobile", clicked[0].Properties["device"])
	assert.Equal(t, replacement, clicked[1].Properties["versionId"])
	assert.Equal(t, "desktop", clicked[1].Properties["device"])

	events := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	require.Equal(t, []string{email, fixtures.ContactSqConfirmerAliceEmail, fixtures.ContactSqConfirmerAliceEmail},
		lo.Map(events, func(ev *orchestrationevents.OnsiteFormSubmitted, _ int) string { return ev.Email }))
	assert.Equal(t, events[0].ContactID, clicked[0].ContactID)
	assert.Equal(t, original, events[0].Properties["versionId"])
	assert.Equal(t, original, events[1].Properties["versionId"])
	assert.Equal(t, replacement, events[2].Properties["versionId"])
	assert.Equal(t, "capture", events[2].Properties["step"])
	assert.Empty(t, events[2].VisitorID)
}

// A busy site's views neither wait on the Workspace's other work nor lose a count to each other (ADR 0326).
func TestFormObservationsAddUpWhileTheWorkspaceLockIsHeldElsewhere(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	require.NotEmpty(t, version)
	views := func() int64 {
		t.Helper()
		report, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: form})
		require.NoError(t, err)
		return report.Totals.Views
	}
	before := views()

	const observations = 8
	codes := make([]int, observations)
	err := env.RunBesideKey(t, postgres.WorkspaceKey("workspace", fixtures.SqConfirmerID), func() error {
		var wg sync.WaitGroup
		for i := range observations {
			wg.Go(func() {
				body := fmt.Sprintf(`{"formId":%q,"versionId":%q,"visitorId":"busy-viewer-%d","clientEventId":"busy-view-%d","kind":"shown","step":"capture","device":"desktop","context":{"page":"https://example.com/signup"}}`, form, version, i, i)
				codes[i] = postJSON(t, env, "/collect/onsite-form-observations", body, map[string]string{"x-collect-key": fixtures.SqConfirmerCollectKey}).Code
			})
		}
		wg.Wait()
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, slices.Repeat([]int{http.StatusNoContent}, observations), codes)
	assert.Equal(t, before+observations, views())
}
