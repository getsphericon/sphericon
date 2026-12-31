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

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteformdailystepfigures"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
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
		body := fmt.Sprintf(`{"formId":%q,"versionId":%q,"visitorId":%q,"clientEventId":%q,"kind":%q,"step":%q,"device":%q,"context":{"page":"https://example.com/signup"},"sentAt":"2026-01-01T00:00:00Z","occurredAt":"2026-01-01T00:00:00Z"}`, form, version, visitor, observation, action, step, device)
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
	assert.Equal(t, []siteapi.OnsiteFormDeviceFigures{
		{Device: siteapi.OnsiteFormReportDeviceDesktop, CapturedRevenue: "0", Figures: siteapi.OnsiteFormFigures{Clicks: 1, Submits: 3, NewContacts: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(nil)}},
		{Device: siteapi.OnsiteFormReportDeviceMobile, CapturedRevenue: "0", Figures: siteapi.OnsiteFormFigures{Views: 2, Closes: 1, Clicks: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(new(0.0))}},
	}, before.ByDevice)
	require.Contains(t, before.Versions, *draft.DraftVersion.Ptr())
	latest, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{
		WorkspaceID: workspace, OnsiteFormID: form, Version: siteapi.NewOptInt32(*draft.DraftVersion.Ptr()),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.OnsiteFormFigures{Clicks: 1, Submits: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(nil)}, latest.Totals)
	assert.Equal(t, before.Versions, latest.Versions)
	wantDays := make([]siteapi.OnsiteFormReportDay, 0, 30)
	firstDay := time.Date(2026, time.November, 19, 0, 0, 0, 0, time.UTC)
	for i := range 28 {
		wantDays = append(wantDays, siteapi.OnsiteFormReportDay{CapturedRevenue: "0", Day: firstDay.AddDate(0, 0, i).Format(time.DateOnly), SubmitRate: siteapi.NewNilFloat64FromPtr(nil)})
	}
	wantDays = append(wantDays,
		siteapi.OnsiteFormReportDay{CapturedRevenue: "0", Day: "2026-12-17", Views: 2, Closes: 1, Clicks: 1, Submits: 1, NewContacts: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(new(0.5))},
		siteapi.OnsiteFormReportDay{CapturedRevenue: "0", Day: "2026-12-18", Clicks: 1, Submits: 2, SubmitRate: siteapi.NewNilFloat64FromPtr(nil)},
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
	require.NoError(t, owner.SitePrivacyErasuresCreate(t.Context(), &siteapi.SitePrivacyErasureInput{Address: email}, siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: workspace}))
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
	require.Equal(t, []string{string(onsiteformdef.StepSuccess), string(onsiteformdef.StepCapture)}, lo.Map(clicked, func(ev *orchestrationevents.OnsiteFormObserved, _ int) string {
		return fmt.Sprint(ev.Properties["step"])
	}))
	assert.Equal(t, "popup-viewer-b", clicked[0].VisitorID)
	assert.Equal(t, string(form), clicked[0].Properties["formId"])
	assert.Equal(t, original, clicked[0].Properties["versionId"])
	assert.Equal(t, "mobile", clicked[0].Properties["device"])
	assert.Equal(t, replacement, clicked[1].Properties["versionId"])
	assert.Equal(t, "desktop", clicked[1].Properties["device"])

	submitted := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	require.Equal(t, []string{email, fixtures.ContactSqConfirmerAliceEmail, fixtures.ContactSqConfirmerAliceEmail},
		lo.Map(submitted, func(ev *orchestrationevents.OnsiteFormSubmitted, _ int) string { return ev.Email }))
	assert.Equal(t, submitted[0].ContactID, clicked[0].ContactID)
	assert.Equal(t, original, submitted[0].Properties["versionId"])
	assert.Equal(t, original, submitted[1].Properties["versionId"])
	assert.Equal(t, replacement, submitted[2].Properties["versionId"])
	assert.Equal(t, "capture", submitted[2].Properties["step"])
	assert.Empty(t, submitted[2].VisitorID)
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
				body := fmt.Sprintf(`{"formId":%q,"versionId":%q,"visitorId":"busy-viewer-%d","clientEventId":"busy-view-%d","kind":"shown","step":"capture","device":"desktop","context":{"page":"https://example.com/signup"},"sentAt":"2026-01-01T00:00:00Z","occurredAt":"2026-01-01T00:00:00Z"}`, form, version, i, i)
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

// An observation is dated by its age, and a reached Form step is counted in a rollup of its own
// (ADR 0360).
func TestFormObservationsAreDatedByAgeAndReachedStepsAreCountedByStep(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	// Past the fixture versions' publication by more than the ages below.
	clock.Set(env.FixturesNow().Add(72 * time.Hour))
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	// Globex's fixture form holds a live version and a superseded one, both published.
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormGlobexID)
	superseded := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormVersionGlobexSupersededID)
	live := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormVersionGlobexLiveID)
	// The client's clock is years ahead: only the age of what it dates counts.
	const sentAt, twoDaysBefore, afterSent = "2030-05-05T10:00:00Z", "2030-05-03T10:00:00Z", "2030-05-06T10:00:00Z"
	const beforePublication = "2029-01-01T10:00:00Z"
	observe := func(version siteapi.EntityID, clientEventID, kind, step, device, occurredAt string) int {
		t.Helper()
		body := fmt.Sprintf(`{"formId":%q,"versionId":%q,"visitorId":"age-viewer","clientEventId":%q,"kind":%q,"step":%q,"device":%q,"sentAt":%q,"occurredAt":%q}`, form, version, clientEventID, kind, step, device, sentAt, occurredAt)
		return postJSON(t, env, "/collect/onsite-form-observations", body, map[string]string{"x-collect-key": fixtures.GlobexCollectKey}).Code
	}

	// test writes: the observations whose counting by age and step is asserted
	require.Equal(t, http.StatusBadRequest, observe(live, "unknown-step-reached", "reached", "plan", "desktop", sentAt))
	require.Equal(t, http.StatusBadRequest, observe(live, "unknown-step-clicked", "clicked", "plan", "desktop", sentAt))
	require.Equal(t, http.StatusNoContent, observe(superseded, "old-capture", "reached", "capture", "desktop", twoDaysBefore))
	require.Equal(t, http.StatusNoContent, observe(superseded, "old-capture", "reached", "capture", "desktop", twoDaysBefore))
	require.Equal(t, http.StatusNoContent, observe(superseded, "old-capture-again", "reached", "capture", "desktop", twoDaysBefore))
	require.Equal(t, http.StatusNoContent, observe(live, "live-capture", "reached", "capture", "mobile", afterSent))
	require.Equal(t, http.StatusNoContent, observe(live, "live-success", "reached", "success", "mobile", afterSent))
	require.Equal(t, http.StatusNoContent, observe(live, "old-view", "shown", "capture", "mobile", twoDaysBefore))
	require.Equal(t, http.StatusNoContent, observe(live, "ancient-view", "shown", "capture", "desktop", beforePublication))
	require.Equal(t, http.StatusNoContent, observe(live, "ancient-capture", "reached", "capture", "desktop", beforePublication))

	// Globex's time zone names the days.
	ws, err := env.DB.Scoped(fixtures.GlobexID).Workspace(t.Context())
	require.NoError(t, err)
	zone, err := timezone.Location(ws.Timezone)
	require.NoError(t, err)
	version, err := env.DB.Scoped(fixtures.GlobexID).OnsiteFormVersion().Get(t.Context(), fixtures.OnsiteFormVersionGlobexLiveID)
	require.NoError(t, err)
	published := version.PublishedAt.UTC()
	dayOf := func(at time.Time) string { return at.In(zone).Format(time.DateOnly) }
	today, twoDaysAgo, publicationDay := dayOf(clock.Now()), dayOf(clock.Now().Add(-48*time.Hour)), dayOf(published)

	rows, err := env.DB.Scoped(fixtures.GlobexID).OnsiteFormDailyStepFigures().Query().
		Where(onsiteformdailystepfigures.OnsiteFormID(fixtures.OnsiteFormGlobexID),
			onsiteformdailystepfigures.DayIn(today, twoDaysAgo, publicationDay)).
		Order(onsiteformdailystepfigures.ByVersionID(), onsiteformdailystepfigures.ByDevice(), onsiteformdailystepfigures.ByStep()).All(t.Context())
	require.NoError(t, err)
	type stepCount struct {
		Version           int64
		Day, Device, Step string
		Reached           int64
	}
	assert.Equal(t, []stepCount{
		{Version: fixtures.OnsiteFormVersionGlobexLiveID, Day: publicationDay, Device: "desktop", Step: "capture", Reached: 1},
		{Version: fixtures.OnsiteFormVersionGlobexLiveID, Day: today, Device: "mobile", Step: "capture", Reached: 1},
		{Version: fixtures.OnsiteFormVersionGlobexLiveID, Day: today, Device: "mobile", Step: "success", Reached: 1},
		{Version: fixtures.OnsiteFormVersionGlobexSupersededID, Day: twoDaysAgo, Device: "desktop", Step: "capture", Reached: 2},
	}, lo.Map(rows, func(row *ent.OnsiteFormDailyStepFigures, _ int) stepCount {
		return stepCount{Version: row.VersionID, Day: row.Day, Device: string(row.Device), Step: row.Step, Reached: row.Reached}
	}))

	report, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), OnsiteFormID: form,
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.OnsiteFormFigures{Views: 2, SubmitRate: siteapi.NewNilFloat64FromPtr(new(0.0))}, report.Totals)
	day, found := lo.Find(report.Daily, func(day siteapi.OnsiteFormReportDay) bool { return day.Day == twoDaysAgo })
	require.True(t, found)
	assert.EqualValues(t, 1, day.Views)
	// The views are the only System events, dated by their age and no earlier than the publication.
	queued := env.QueuedEnvelopes(t)
	assert.Equal(t, []string{systemevent.OnsiteFormShown, systemevent.OnsiteFormShown},
		lo.Map(queued, func(e events.Envelope, _ int) string { return e.Name }))
	shown := testhelper.Queued[*orchestrationevents.OnsiteFormObserved](t, env, systemevent.OnsiteFormShown)
	assert.Equal(t, []time.Time{clock.Now().Add(-48 * time.Hour).UTC(), published},
		lo.Map(shown, func(ev *orchestrationevents.OnsiteFormObserved, _ int) time.Time { return ev.OccurredAt.UTC() }))
}

func TestFormCapturesNetRevenueOnceOnTheDayAndDeviceOfTheLastSubmit(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, time.December, 18, 1, 30, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	version := displayedFormVersion(t, env, fixtures.SqConfirmerCollectKey, form)
	email := fixtures.ContactSqConfirmerAliceEmail
	order := func(action, id, total, currency string) {
		t.Helper()
		// test writes: the report must follow each completion, cancellation and refund.
		env.ShopEmailOrder(t, fixtures.SqConfirmerID, email, action, map[string]string{"order_id": fmt.Sprintf("%q", id), "currency": fmt.Sprintf("%q", currency), "total": total})
	}
	read := func() *siteapi.OnsiteFormReport {
		t.Helper()
		report, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: form})
		require.NoError(t, err)
		return report
	}
	order("Order Completed", "early", "123", "USD")
	clock.Advance(time.Hour)
	answers := displayedFormAnswers("", email)
	answers["device"] = "mobile"
	mobile := submitFormAnswers(t, env, form, version, fixtures.SqConfirmerCollectKey, "mobile-submit-001", answers, false)
	require.Equal(t, http.StatusOK, mobile.Code)
	clock.Advance(24 * time.Hour)
	desktop := submitDisplayedForm(t, env, form, version, fixtures.SqConfirmerCollectKey, "desktop-submit-001", "", email, false)
	require.Equal(t, http.StatusOK, desktop.Code)
	clock.Advance(24 * time.Hour)
	order("Order Completed", "captured", "25.15", "USD")
	order("Order Completed", "foreign", "50", "EUR")
	order("Order Completed", "cancelled", "21", "USD")
	order("Order Cancelled", "cancelled", "21", "USD")
	beforeRefund := read()
	assert.Equal(t, siteapi.MoneyAmount("25.15"), beforeRefund.CapturedRevenue)
	order("Order Refunded", "captured", "5.10", "USD")
	report := read()
	assert.Equal(t, siteapi.CurrencyCode("USD"), report.ReportingCurrency.Value)
	assert.Equal(t, siteapi.MoneyAmount("20.05"), report.CapturedRevenue)
	assert.Equal(t, siteapi.MoneyAmount("20.05"), report.Daily[28].CapturedRevenue)
	assert.Equal(t, siteapi.OnsiteFormReportDeviceMobile, report.ByDevice[1].Device)
	assert.Equal(t, siteapi.OnsiteFormReportDeviceDesktop, report.ByDevice[0].Device)
	assert.Equal(t, siteapi.MoneyAmount("20.05"), report.ByDevice[0].CapturedRevenue)
	// test writes: a zone change must not separate the submit and its captured revenue.
	_, err := owner.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{
		Name: "SqConfirmer", Timezone: siteapi.NewOptTimeZoneName("UTC"),
	}, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	afterZone := read()
	assert.Equal(t, "2026-12-18", afterZone.Daily[27].Day)
	assert.Equal(t, int64(1), afterZone.Daily[27].Submits)
	assert.Equal(t, siteapi.MoneyAmount("20.05"), afterZone.Daily[27].CapturedRevenue)
	clock.Advance(14 * 24 * time.Hour)
	order("Order Completed", "late", "150", "USD")
	afterWindow := read()
	assert.Equal(t, siteapi.MoneyAmount("20.05"), afterWindow.CapturedRevenue)
}
