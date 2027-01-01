package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	entvisitor "github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestAFormSubmissionStartsItsPublishedAutomationOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	editor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)

	// test writes: expose the form whose submissions the Automation must match.
	_, err := editor.SiteOnsiteFormsPublish(ctx, &siteapi.RevisionInput{Revision: 1},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)

	ofForm := testhelper.JSONOf(t, &siteapi.FilterPropertyLeafInput{
		Kind: siteapi.FilterPropertyLeafInputKindProperty, Key: "formId",
		Test: siteapi.EventPropertyTestInput{OneOf: siteapi.NewTextTestInputEventPropertyTestInputSum(siteapi.TextTestInput{
			Kind: siteapi.TextTestInputKindText, Operator: siteapi.TextOperatorEq, Value: string(formID),
		})},
	})
	filter := testhelper.ConditionInput[siteapi.EventFilterInput](t, testhelper.GroupOf(t, conditiontree.And, ofForm))
	// test writes: save and arm the Automation before a submission has been recorded.
	created, err := editor.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Submitted the newsletter form", Trigger: testhelper.SiteTrigger(systemevent.OnsiteFormSubmitted, filter),
		Steps: siteapi.NewOptAutomationPathInput(testhelper.SitePath(siteapi.WaitStepInput{Seconds: 60})),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: activate the Trigger so the actual worker can make an Enrollment.
	_, err = editor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: workspace, AutomationID: created.ID})
	require.NoError(t, err)

	for range 2 {
		// test writes: a duplicate of the same submission must have the same effect as one submission.
		submitted := submitDisplayedForm(t, env, formID, version, fixtures.AcmeCollectKey,
			"first-welcome-form", "", fixtures.ContactAliceEmail, false)
		require.Equal(t, http.StatusOK, submitted.Code, submitted.Body.String())
	}
	// test writes: execute the form Trigger evaluation whose Enrollment the test asserts.
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	enrollments, err := editor.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{
		WorkspaceID: workspace, AutomationID: created.ID,
	})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)},
		lo.Map(enrollments.Items, func(enrollment siteapi.EnrollmentResource, _ int) siteapi.EntityID {
			return enrollment.ContactID
		}))
}

// The job of the form's Trigger and the step after it run before the job of the Sources, and the first
// Branch reads the Source of the visit the form has just tied to the Contact (ADR 0425).
func TestABranchAfterAFormReadsTheSourcesTheFormIdentified(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	editor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)
	const visitor, email = "came-by-ad-device", "came-by-ad@example.com"
	// test writes: expose the form the Visitor submits.
	_, err := editor.SiteOnsiteFormsPublish(ctx, &siteapi.RevisionInput{Revision: 1},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	branch := `{"type":"branch","paths":[{"condition":{"kind":"group","combinator":"and","entries":[
		{"kind":"source","position":"first","test":{"kind":"text","operator":"eq","value":"paid_search"}}]},
		"steps":[{"type":"apply_tag","tag":"came-by-ad"}]}],"otherwise":{"steps":[]}}`
	// test writes: save a Branch on the Sources before a submission has been recorded.
	created, err := editor.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Splits the leads of an ad", Trigger: testhelper.SiteTrigger(systemevent.OnsiteFormSubmitted),
		Steps: siteapi.NewOptAutomationPathInput(testhelper.SitePath(testhelper.SiteBranch(t, branch))),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: activate the Trigger so the actual worker can make an Enrollment.
	_, err = editor.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: created.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: workspace, AutomationID: created.ID})
	require.NoError(t, err)
	// test writes: the anonymous visit from an ad whose Source the Branch reads.
	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
		return env.Bus.PublishIn(ctx, tx, &contactevents.VisitStarted{
			WorkspaceID: fixtures.AcmeID, VisitorID: visitor, OccurredAt: time.Now().Add(-time.Hour),
			Properties: map[string]any{"url": "https://dest.test/x", "gclid": "abc"},
		})
	}))

	submitted := submitDisplayedForm(t, env, formID, version, fixtures.AcmeCollectKey, "came-by-ad-filling", visitor, email, false)
	require.Equal(t, http.StatusOK, submitted.Code, submitted.Body.String())
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, env.Steps())

	person, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.Email(email)).WithTags().Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"came-by-ad"}, lo.Map(person.Edges.Tags, func(tg *ent.Tag, _ int) string { return tg.Name }))
}

func TestFormHostAnswersASubmitWithTheHoneypotFilledAsAcceptedAndCountsItAsSpam(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	version := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, version)
	const email, visitor = "bot-typed@example.com", "honeypot-bot-device"
	answers := func() map[string]any {
		return map[string]any{"email": email, "visitorId": visitor, "permission": true, "honeypot": "https://example.com"}
	}
	totals := func() siteapi.OnsiteFormFigures {
		t.Helper()
		report, err := owner.SiteOnsiteFormReportsGet(ctx, siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: id})
		require.NoError(t, err)
		return report.Totals
	}

	caught := submitFormAnswers(t, env, id, version, key, "honeypot-filling-first", answers(), false)
	require.Equal(t, http.StatusOK, caught.Code, caught.Body.String())
	assert.JSONEq(t, `{"outcome":"accepted"}`, caught.Body.String())

	s := scoped.New(env.DB, fixtures.SqConfirmerID)
	created, err := s.Contact().Query().Where(contact.Email(email)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, created)
	seen, err := s.Visitor().Query().Where(entvisitor.VisitorID(visitor)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, seen)
	submitted := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	assert.Empty(t, submitted)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Empty(t, env.CustomerMail.Messages())
	assert.Equal(t, siteapi.OnsiteFormFigures{Spam: 1, SubmitRate: siteapi.NewNilFloat64FromPtr(nil)}, totals())

	// A filling counts once however often its proof is sent again, and each new filling adds one.
	replayed := submitFormAnswers(t, env, id, version, key, "honeypot-filling-first", answers(), false)
	require.Equal(t, http.StatusOK, replayed.Code, replayed.Body.String())
	second := submitFormAnswers(t, env, id, version, key, "honeypot-filling-second", answers(), false)
	require.Equal(t, http.StatusOK, second.Code, second.Body.String())
	assert.EqualValues(t, 2, totals().Spam)

	// The proof comes first: a submit without one stays refused and counts nothing.
	refused := submitFormAnswers(t, env, id, version, key, "honeypot-filling-no-proof", answers(), true)
	require.Equal(t, http.StatusBadRequest, refused.Code, refused.Body.String())
	assert.EqualValues(t, 2, totals().Spam)
}

func TestFormHostCatchesASubmitSentSoonerThanAPersonCanFillTheForm(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	version := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, version)
	// The form is shown, its challenge fetched and solved, and submitted after the Visitor took `after`.
	// submitProof sends the answers with a proof, the Visitor taking `after` since its challenge.
	submitProof := func(after time.Duration, filling, email string, proof map[string]any) *httptest.ResponseRecorder {
		t.Helper()
		clock.Advance(after)
		answers := map[string]any{"email": email, "visitorId": "quick-" + filling, "permission": true}
		return postFormSubmit(t, env, formSubmitBody(t, id, version, key, filling, answers, proof), "")
	}
	submitAfter := func(after time.Duration, filling, email string) *httptest.ResponseRecorder {
		t.Helper()
		return submitProof(after, filling, email, formProof(t, env, id, version, key, filling))
	}
	figures := func() siteapi.OnsiteFormFigures {
		t.Helper()
		report, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: id})
		require.NoError(t, err)
		return report.Totals
	}

	const quick = "too-quick@example.com"
	caught := submitAfter(1999*time.Millisecond, "filled-too-quickly", quick)
	require.Equal(t, http.StatusOK, caught.Code, caught.Body.String())
	assert.JSONEq(t, `{"outcome":"accepted"}`, caught.Body.String())
	s := scoped.New(env.DB, fixtures.SqConfirmerID)
	created, err := s.Contact().Query().Where(contact.Email(quick)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, created)
	seen, err := s.Visitor().Query().Where(entvisitor.VisitorID("quick-filled-too-quickly")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, seen)
	submitted := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	assert.Empty(t, submitted)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Empty(t, env.CustomerMail.Messages())
	assert.EqualValues(t, 1, figures().Spam)
	assert.Zero(t, figures().Submits)

	for i, after := range []time.Duration{2 * time.Second, time.Hour - time.Second} {
		accepted := submitAfter(after, fmt.Sprintf("filled-by-a-person-%d", i), fmt.Sprintf("person-%d@example.com", i))
		require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	}
	assert.EqualValues(t, 2, figures().Submits)

	expired := submitAfter(time.Hour, "filled-after-the-hour", "late@example.com")
	require.Equal(t, http.StatusBadRequest, expired.Code, expired.Body.String())
	// A bot cannot make its challenge look older than it is: the issue time is signed.
	forged := formProof(t, env, id, version, key, "issue-time-altered-1")
	backdateProof(t, forged, clock.Now().Add(-time.Minute))
	altered := submitProof(0, "issue-time-altered-1", "altered@example.com", forged)
	require.Equal(t, http.StatusBadRequest, altered.Code, altered.Body.String())
	assert.EqualValues(t, 1, figures().Spam)
	assert.EqualValues(t, 2, figures().Submits)
}

// backdateProof rewrites the issue time a proof states, as a bot faking its age would.
func backdateProof(t *testing.T, proof map[string]any, issued time.Time) {
	t.Helper()
	signed := proof["challenge"].(map[string]any)["parameters"].(map[string]any)["data"].(map[string]any)
	require.Contains(t, signed, "issuedAt")
	signed["issuedAt"] = issued.UnixMilli()
}

// A caught submit is told what anyone is told about its answers, so it cannot probe the checks.
func TestFormHostAnswersACaughtSubmitOfRefusedAnswersAsAnyOther(t *testing.T) {
	dns := testhelper.NewMailExchangers(nil)
	dns.Missing("nowhere.example")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns))
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	version := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, version)
	send := func(filling, email, honeypot string) *httptest.ResponseRecorder {
		t.Helper()
		answers := map[string]any{"email": email, "honeypot": honeypot}
		return submitFormAnswers(t, env, id, version, key, "probing-filling-"+filling, answers, false)
	}
	answersAlike := func(filling, email string, status int) {
		t.Helper()
		caught := send(filling+"-caught", email, "https://example.com")
		uncaught := send(filling+"-uncaught", email, "")
		require.Equal(t, status, uncaught.Code, uncaught.Body.String())
		assert.Equal(t, uncaught.Code, caught.Code)
		assert.JSONEq(t, uncaught.Body.String(), caught.Body.String())
	}

	answersAlike("invalid", "not-an-address", http.StatusBadRequest)
	answersAlike("typo", "typo@gmaii.com", http.StatusOK)
	answersAlike("no-mail", "new@nowhere.example", http.StatusBadRequest)

	report, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	assert.Zero(t, report.Totals.Spam)
}

func TestFormHostAcceptsTheDisplayedVersionOnce(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)
	in := &siteapi.SiteOnsiteFormInput{
		Name: "Form under test",
		Definition: siteapi.SiteOnsiteFormDefinition{
			Content:  signupFormDocument(true, "Allow engagement tracking"),
			Audience: siteapi.SiteOnsiteFormAudienceEveryone,
		},
	}
	// test writes: the initial publication provides the version already on screen when the form changes.
	_, err := actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: 1},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)

	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	post := func(key, filling, visitor, email string, corruptProof bool) *httptest.ResponseRecorder {
		t.Helper()
		return submitDisplayedForm(t, env, formID, version, key, filling, visitor, email, corruptProof)
	}

	require.Equal(t, http.StatusBadRequest, post(fixtures.AcmeCollectKey, "filling-invalid-email", "", "invalid email", false).Code)
	require.Equal(t, http.StatusBadRequest, post(fixtures.AcmeCollectKey, "filling-invalid-proof", "", "proof@example.com", true).Code)
	require.Equal(t, http.StatusNotFound, post(fixtures.GlobexCollectKey, "filling-other-workspace", "", "workspace@example.com", false).Code)

	// Publishing a new version does not replace the fields or permission statement already on screen.
	in.Definition.Content = signupFormDocument(true, "Replacement permission statement")
	// test writes: the old display must keep using its disclosure after this draft goes live.
	draft, err := actor.SiteOnsiteFormsUpdate(t.Context(), in, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	// test writes: the replacement starts the first grace period on the controlled clock.
	_, err = actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)

	clock.Advance(time.Hour - time.Second)
	accepted := post(fixtures.AcmeCollectKey, "filling-without-tracker", "", "visitor@example.com", false)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	assert.JSONEq(t, `{"outcome":"accepted"}`, accepted.Body.String())
	require.Equal(t, http.StatusOK, post(fixtures.AcmeCollectKey, "filling-without-tracker", "", "visitor@example.com", false).Code)

	knownDevice := "form-known-device"
	// test writes: the test exercises a browser that submits after it already identified a different contact.
	err = env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: knownDevice, Email: collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, post(fixtures.AcmeCollectKey, "filling-known-visitor", knownDevice, "second@example.com", false).Code)
	require.Equal(t, http.StatusOK, post(fixtures.AcmeCollectKey, "filling-anonymous-visitor", "form-anonymous-device", "third@example.com", false).Code)
	// test writes: the later event reveals which contact the visitor remains bound to after the form submission.
	err = testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: knownDevice, Action: "after_form"}},
	})
	require.NoError(t, err)

	clock.Advance(time.Second)
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-at-deadline", "", "deadline@closed.example", false).Code)
	clock.Advance(time.Second)
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-after-deadline", "", "expired@closed.example", false).Code)

	all := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	require.Equal(t, []string{"visitor@example.com", "second@example.com", "third@example.com"},
		lo.Map(all, func(ev *orchestrationevents.OnsiteFormSubmitted, _ int) string { return ev.Email }))
	assertDisplayedSubmissionContext(t, all, version)
	tracked := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
	after, found := lo.Find(tracked, func(ev *events.CollectedEvent) bool { return ev.Action == "after_form" })
	require.True(t, found)
	assert.EqualValues(t, fixtures.ContactAliceID, after.ContactID)

	version = displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	// test writes: the deactivation itself starts the grace period being checked.
	_, err = actor.SiteOnsiteFormsDeactivate(t.Context(), siteapi.SiteOnsiteFormsDeactivateParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	requireHiddenForm(t, env, formID, "deactivation stops new displays")
	clock.Advance(30 * time.Minute)
	in.Definition.Content = signupFormDocument(false, "")
	// test writes: editing a deactivated form midway through its grace must preserve the original deadline.
	draft, err = actor.SiteOnsiteFormsUpdate(t.Context(), in, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	// Publishing the draft replaces an already-inactive version and preserves its earlier deadline.
	clock.Advance(29*time.Minute + 59*time.Second)
	// test writes: publishing the new draft must also preserve the inactive version’s deadline.
	_, err = actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	accepted = post(fixtures.AcmeCollectKey, "filling-after-deactivation", "", "deactivated@example.com", false)
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	clock.Advance(time.Second)
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-after-edit", "", "after-edit@closed.example", false).Code)
	all = testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	require.Equal(t, []string{"visitor@example.com", "second@example.com", "third@example.com", "deactivated@example.com"},
		lo.Map(all, func(ev *orchestrationevents.OnsiteFormSubmitted, _ int) string { return ev.Email }))
	assert.Equal(t, version, all[3].Properties["versionId"])
	assert.Equal(t, "Replacement permission statement", all[3].Properties["permissionStatement"])
	assert.Equal(t, "Form name", all[3].Properties["firstName"])

	// Create a second grace period by replacing the active version, then archive both versions.
	version = displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	require.Equal(t, http.StatusBadRequest, post(fixtures.AcmeCollectKey, "undeclared-first-name", "", "extra@example.com", false).Code)
	for _, answers := range []map[string]any{
		{"email": "extra@example.com", "firstName": ""},
		{"email": "extra@example.com", "permission": false},
		{"email": "extra@example.com", "permission": true},
	} {
		rejected := submitFormAnswers(t, env, formID, version, fixtures.AcmeCollectKey, "filling-undeclared-field", answers, false)
		require.Equal(t, http.StatusBadRequest, rejected.Code, rejected.Body.String())
	}
	in.Definition.Content = signupFormDocument(true, "Replacement permission statement")
	// test writes: this draft provides the replacement that opens a grace period before Archive.
	draft, err = actor.SiteOnsiteFormsUpdate(t.Context(), in, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	// test writes: the replacement puts the formerly live version in grace before the Archive.
	_, err = actor.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	superseded, latest := version, displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, latest)
	require.NotEqual(t, latest, superseded)

	// test writes: Archive is the operation that revokes all in-flight submissions being checked.
	_, err = actor.SiteOnsiteFormsArchive(t.Context(), siteapi.SiteOnsiteFormsArchiveParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	requireHiddenForm(t, env, formID, "archive stops new displays")
	refused := post(fixtures.AcmeCollectKey, "filling-after-archive", "", "archived@closed.example", false)
	require.Equal(t, http.StatusGone, refused.Code, refused.Body.String())
	assert.Contains(t, refused.Body.String(), "no longer accepting submissions")

	// test writes: Restore must leave the published version inactive and the grace period revoked.
	_, err = actor.SiteOnsiteFormsUnarchive(t.Context(), siteapi.SiteOnsiteFormsUnarchiveParams{WorkspaceID: workspace, OnsiteFormID: formID})
	require.NoError(t, err)
	requireHiddenForm(t, env, formID, "restore leaves the form inactive")
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-restored-old", "", "restored-old@closed.example", false).Code)
	version = latest
	require.Equal(t, http.StatusGone, post(fixtures.AcmeCollectKey, "filling-restored-live", "", "restored-live@closed.example", false).Code)
	afterRestore := testhelper.Queued[*orchestrationevents.OnsiteFormSubmitted](t, env, systemevent.OnsiteFormSubmitted)
	assert.Equal(t, all, afterRestore)

	tracking := testhelper.Module[*engagementtracking.Module](env)
	for _, email := range []string{"deadline@closed.example", "expired@closed.example", "after-edit@closed.example", "archived@closed.example", "restored-old@closed.example", "restored-live@closed.example"} {
		permission, err := tracking.Of(t.Context(), scoped.New(env.DB, fixtures.AcmeID), channels.Email, email)
		require.NoError(t, err)
		assert.Equal(t, engagementtracking.ReadingDefault, permission.State, email)
	}
}

func assertDisplayedSubmissionContext(t *testing.T, all []*orchestrationevents.OnsiteFormSubmitted, version string) {
	t.Helper()
	assert.Empty(t, all[0].VisitorID)
	assert.NotContains(t, all[0].Properties, "page")
	assert.Equal(t, "desktop", all[0].Properties["device"])
	assert.Equal(t, version, all[0].Properties["versionId"])
	assert.Equal(t, "Allow engagement tracking", all[0].Properties["permissionStatement"])
	assert.Equal(t, false, all[0].Properties["permission"])
	assert.Empty(t, all[1].VisitorID)
	assert.NotContains(t, all[1].Properties, "page")
	assert.Equal(t, "form-anonymous-device", all[2].VisitorID)
	assert.Equal(t, "https://example.com/newsletter", all[2].Properties["page"])
	assert.Equal(t, "https://example.org/", all[2].Properties["entryReferrer"])
	assert.Equal(t, map[string]any{"source": "newsletter"}, all[2].Properties["entryCampaign"])
}

func TestFormHostConfirmsEmailAndUsesTheObservedEngagementConsent(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	location, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	year, month, date := env.FixturesNow().In(location).Date()
	observedAt := time.Date(year, month, date, 23, 59, 0, 0, location)
	submitDay := observedAt.Format(time.DateOnly)
	confirmedAt := observedAt.Add(48*time.Hour + 2*time.Minute)
	confirmationDay := confirmedAt.Format(time.DateOnly)
	clock.Set(observedAt)
	id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormSqConfirmerSignupID)
	key := fixtures.SqConfirmerCollectKey
	version := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, version)

	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.SqConfirmerID)
	readReport := func() *siteapi.OnsiteFormReport {
		t.Helper()
		report, err := owner.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{WorkspaceID: workspace, OnsiteFormID: id})
		require.NoError(t, err)
		return report
	}
	readDay := func(report *siteapi.OnsiteFormReport, day string) siteapi.OnsiteFormReportDay {
		t.Helper()
		point, found := lo.Find(report.Daily, func(point siteapi.OnsiteFormReportDay) bool { return point.Day == day })
		require.True(t, found, "missing report day %s", day)
		return point
	}

	const checked = fixtures.ContactSqConfirmerAliceEmail
	const unchecked = fixtures.ContactSqConfirmerLateReaderEmail
	for _, filling := range []struct {
		submission, address string
		permission          bool
	}{
		{"popup-filling-checked", checked, true},
		{"popup-filling-checked", checked, true},
		{"popup-filling-unchecked", unchecked, false},
		{"popup-filling-suppressed", fixtures.ContactSqConfirmerBouncedEmail, true},
		{"popup-filling-budget", fixtures.ContactSqConfirmerRaeEmail, true},
		{"popup-filling-standing", fixtures.ContactSqConfirmerConfirmedEmail, false},
	} {
		response := submitFormAnswers(t, env, id, version, key, filling.submission, map[string]any{
			"email": filling.address, "permission": filling.permission, "device": "mobile",
		}, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}

	// test writes: turning the verified address rule off exercises the returning address without it.
	_, err = owner.SiteWorkspacesSetVerifiedAddressRule(t.Context(), &siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: false},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: workspace})
	require.NoError(t, err)
	const returning = fixtures.ContactSqConfirmerLeftEmail
	response := submitFormAnswers(t, env, id, version, key, "popup-filling-returning",
		map[string]any{"email": returning}, false)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	beforeReturn := readFormEmailConsent(t, owner, workspace, fixtures.ContactSqConfirmerLeftID)
	assert.Equal(t, siteapi.ChannelStateOptedOut, beforeReturn.State)
	assert.True(t, beforeReturn.Confirmation.Null)

	const unrelatedEmail = "confirmation-without-popup@example.com"
	// test writes: create an unconfirmed address for a regular Workspace confirmation request.
	unrelated, err := owner.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(unrelatedEmail)},
		siteapi.SiteContactsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: a real unrelated confirmation must never affect this Form report.
	_, err = owner.SiteConfirmationRequestsCreate(t.Context(), siteapi.SiteConfirmationRequestsCreateParams{WorkspaceID: workspace, ContactID: unrelated.ID})
	require.NoError(t, err)
	// test writes: pending confirmations must belong to the former version when a replacement goes live.
	draft, err := owner.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Replacement signup", Definition: siteapi.SiteOnsiteFormDefinition{
			Content: signupFormDocument(true, "Allow engagement tracking"), Audience: siteapi.SiteOnsiteFormAudienceEveryone,
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	// test writes: the replacement becomes active before a Confirmation occurs.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	replacement := displayedFormVersion(t, env, key, id)
	require.NotEmpty(t, replacement)
	require.NotEqual(t, version, replacement)

	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	require.ElementsMatch(t, []string{checked, unchecked, returning, unrelatedEmail, fixtures.ContactSqConfirmerConfirmedEmail}, testhelper.MailRecipients(mail))
	grantsBeforeConfirmation := testhelper.Queued[*contactevents.EngagementTrackingGranted](t, env, systemevent.EmailEngagementTrackingGranted)
	assert.Empty(t, grantsBeforeConfirmation)
	report := readReport()
	assert.Zero(t, report.Totals.EmailConfirmations)
	submitted := readDay(report, submitDay)
	assert.Zero(t, submitted.EmailConfirmations)
	clock.Set(confirmedAt)
	anon := env.SiteAnonymous(t)
	linkToken := regexp.MustCompile(`/e/confirm/([A-Za-z0-9_.-]+)`)
	credits := map[string]int64{checked: 1, unchecked: 1, returning: 1}
	var credited int64
	for _, message := range mail {
		link := linkToken.FindStringSubmatch(message.HTML)
		require.NotEmpty(t, link, "confirmation email carries a link")
		params := siteapi.SitePublicConfirmationsPerformParams{Token: link[1]}
		// test writes: confirm from the delivered link to apply the checkbox choice.
		require.NoError(t, anon.SitePublicConfirmationsPerform(t.Context(), params))
		credited += credits[message.To]
		report := readReport()
		assert.Equal(t, credited, report.Totals.EmailConfirmations)
		// A Confirmation counts on the day its form was filled in (ADR 0326), not the day it arrived.
		submitted := readDay(report, submitDay)
		assert.Equal(t, credited, submitted.EmailConfirmations)
		confirmed := readDay(report, confirmationDay)
		assert.Zero(t, confirmed.EmailConfirmations)
		// test writes: a repeated confirmation must not record another grant.
		require.NoError(t, anon.SitePublicConfirmationsPerform(t.Context(), params))
		afterRetry := readReport()
		assert.Equal(t, report, afterRetry)
	}
	foreign := env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err = foreign.SiteOnsiteFormReportsGet(t.Context(), siteapi.SiteOnsiteFormReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), OnsiteFormID: id,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	grants := testhelper.Queued[*contactevents.EngagementTrackingGranted](t, env, systemevent.EmailEngagementTrackingGranted)
	grantDestinations := lo.Map(grants, func(grant *contactevents.EngagementTrackingGranted, _ int) string { return grant.Destination })
	require.Equal(t, []string{checked}, grantDestinations)
	assert.WithinDuration(t, observedAt, grants[0].ObservationTime(), 0)
	for _, tc := range []struct {
		id         int64
		permission siteapi.EngagementTrackingReading
	}{
		{fixtures.ContactSqConfirmerAliceID, siteapi.EngagementTrackingReadingGranted},
		{fixtures.ContactSqConfirmerLateReaderID, siteapi.EngagementTrackingReadingDefault},
		{fixtures.ContactSqConfirmerLeftID, siteapi.EngagementTrackingReadingDefault},
	} {
		email := readFormEmailConsent(t, owner, workspace, tc.id)
		assert.False(t, email.Confirmation.Null)
		assert.Equal(t, siteapi.ConfirmationProvenanceDoubleOptIn, email.Confirmation.Value.Provenance)
		states := engagementStates(email)
		assert.Equal(t, []siteapi.EngagementTrackingReading{tc.permission}, states)
	}
	afterReturn := readFormEmailConsent(t, owner, workspace, fixtures.ContactSqConfirmerLeftID)
	assert.Empty(t, afterReturn.OptOuts)
	suppressed := readFormEmailConsent(t, owner, workspace, fixtures.ContactSqConfirmerBouncedID)
	assert.False(t, suppressed.Suppression.Null)
}

func TestFormHostGrantsEngagementConsentWithTheVerifiedAddressRuleOffAndKeepsARefusal(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.FormsHeldBackID)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormFormsHeldBackSignupID)
	version := displayedFormVersion(t, env, fixtures.FormsHeldBackCollectKey, form)
	require.NotEmpty(t, version)
	// test writes: the refusal immediately preceding the unverified form grant must stand.
	_, err := testhelper.RecordSiteTracking(t.Context(), owner, siteapi.EngagementTrackingStateDenied, &siteapi.SiteRecordEngagementTrackingInput{
		Channel: siteapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactFormsHeldBackKnownEmail,
	}, workspace, testhelper.EID[siteapi.EntityID](fixtures.ContactFormsHeldBackKnownID))
	require.NoError(t, err)

	const newAddress = "popup-permission@example.com"
	for filling, address := range map[string]string{"popup-filling-grant": newAddress, "popup-filling-refusal": fixtures.ContactFormsHeldBackKnownEmail} {
		response := submitFormAnswers(t, env, form, version, fixtures.FormsHeldBackCollectKey, filling,
			map[string]any{"email": address, "firstName": "Alex", "permission": true}, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
	grants := testhelper.Queued[*contactevents.EngagementTrackingGranted](t, env, systemevent.EmailEngagementTrackingGranted)
	grantDestinations := lo.Map(grants, func(grant *contactevents.EngagementTrackingGranted, _ int) string { return grant.Destination })
	require.Equal(t, []string{newAddress}, grantDestinations)
	created, err := owner.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceID: workspace, ContactID: testhelper.EID[siteapi.EntityID](grants[0].ContactID),
	})
	require.NoError(t, err)
	assert.Equal(t, "Alex", created.FirstName)
	assert.Equal(t, newAddress, created.Email)
	known, err := owner.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceID: workspace, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactFormsHeldBackKnownID),
	})
	require.NoError(t, err)
	assert.Equal(t, "Lee", known.FirstName)
	assert.Equal(t, fixtures.ContactFormsHeldBackKnownEmail, known.Email)
	consent := readFormEmailConsent(t, owner, workspace, fixtures.ContactFormsHeldBackKnownID)
	states := engagementStates(consent)
	assert.Equal(t, []siteapi.EngagementTrackingReading{siteapi.EngagementTrackingReadingDenied}, states)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestFormHostAcceptsAnOptedOutAddressWhenConfirmationMailIsUnavailable(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.FormsHeldBackID)
	form := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormFormsHeldBackSignupID)
	version := displayedFormVersion(t, env, fixtures.FormsHeldBackCollectKey, form)
	response := submitFormAnswers(t, env, form, version, fixtures.FormsHeldBackCollectKey, "filling-returning-address",
		map[string]any{"email": fixtures.ContactFormsHeldBackLeftEmail, "reviewedEmail": fixtures.ContactFormsHeldBackLeftEmail, "permission": true}, false)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())

	email := readFormEmailConsent(t, owner, workspace, fixtures.ContactFormsHeldBackLeftID)
	assert.Equal(t, siteapi.ChannelStateOptedOut, email.State)
	assert.True(t, email.Confirmation.Null)
	grants := testhelper.Queued[*contactevents.EngagementTrackingGranted](t, env, systemevent.EmailEngagementTrackingGranted)
	assert.Empty(t, grants)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	assert.Empty(t, env.CustomerMail.Messages())
}

// popular@example.com has had eight confirmation emails of the day from other Workspaces (fixtures),
// two short of the Instance-wide cap, and none from the two Workspaces whose forms it is typed into.
func TestFormHostHoldsBackTheConfirmationPastTheInstanceCap(t *testing.T) {
	env := testhelper.Setup(t)
	const address = "popular@example.com"

	for _, filling := range []struct {
		form              int64
		key, submissionID string
	}{
		{fixtures.OnsiteFormSqConfirmerSignupID, fixtures.SqConfirmerCollectKey, "filling-of-the-ninth"},
		{fixtures.OnsiteFormSqConfirmerPeerSignupID, fixtures.SqConfirmerPeerCollectKey, "filling-of-the-tenth"},
		{fixtures.OnsiteFormSqConfirmerSignupID, fixtures.SqConfirmerCollectKey, "filling-of-the-eleventh"},
	} {
		id := testhelper.EID[siteapi.EntityID](filling.form)
		version := displayedFormVersion(t, env, filling.key, id)
		require.NotEmpty(t, version)
		response := submitFormAnswers(t, env, id, version, filling.key, filling.submissionID, map[string]any{"email": address}, false)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		assert.JSONEq(t, `{"outcome":"accepted"}`, response.Body.String())
	}

	asked := queuedConfirmationWorkspaces(t, env, address)
	assert.ElementsMatch(t, []int64{fixtures.SqConfirmerID, fixtures.SqConfirmerPeerID}, asked)
}

// queuedConfirmationWorkspaces are the Workspaces of the confirmation emails queued for address, one
// entry per email.
func queuedConfirmationWorkspaces(t *testing.T, env *testhelper.TestEnv, address string) []int64 {
	t.Helper()
	var workspaces []int64
	for _, row := range env.JobRowsOf(t, confirmationrequests.SendArgs{}.Kind()) {
		var args confirmationrequests.SendArgs
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		if args.Destination == address {
			workspaces = append(workspaces, args.WorkspaceID)
		}
	}
	return workspaces
}

func engagementStates(consent siteapi.ChannelConsent) []siteapi.EngagementTrackingReading {
	return lo.Map(consent.EngagementTracking, func(tracking siteapi.EngagementTrackingConsent, _ int) siteapi.EngagementTrackingReading {
		return tracking.State
	})
}

func readFormEmailConsent(t *testing.T, actor *siteapi.Client, workspace siteapi.EntityID, contactID int64) siteapi.ChannelConsent {
	t.Helper()
	consents, err := actor.SiteContactConsentsGet(t.Context(), siteapi.SiteContactConsentsGetParams{
		WorkspaceID: workspace, ContactID: testhelper.EID[siteapi.EntityID](contactID),
	})
	require.NoError(t, err)
	email, found := lo.Find(consents.Channels, func(channel siteapi.ChannelConsent) bool {
		return channel.Channel == siteapi.ChannelStateChannelEmail
	})
	require.True(t, found)
	return email
}

func getFormHost(t *testing.T, env *testhelper.TestEnv, path string, query url.Values) *httptest.ResponseRecorder {
	t.Helper()
	return getFormHostFrom(t, env, path, query, "")
}

// getFormHostFrom reads the Form host from the client address ip, or from the harness's own address
// when ip is empty.
func getFormHostFrom(t *testing.T, env *testhelper.TestEnv, path string, query url.Values, ip string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, env.AppURL+path+"?"+query.Encode(), nil)
	return env.Serve(fromClientAddress(req, ip))
}

func requireHiddenForm(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID, reason string) {
	t.Helper()
	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, id)
	require.Empty(t, version, reason)
}

func displayedFormVersion(t *testing.T, env *testhelper.TestEnv, key string, id siteapi.EntityID) string {
	t.Helper()
	config := getFormHost(t, env, "/forms/config", url.Values{"key": {key}})
	require.Equal(t, http.StatusOK, config.Code, config.Body.String())
	type displayed struct {
		ID      string `json:"id"`
		Version string `json:"version"`
	}
	var state struct {
		Forms []displayed `json:"forms"`
	}
	require.NoError(t, json.Unmarshal(config.Body.Bytes(), &state))
	selected, _ := lo.Find(state.Forms, func(form displayed) bool { return form.ID == string(id) })
	return selected.Version
}

func submitDisplayedForm(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID, version, key, filling, visitor, email string, corruptProof bool, reviewedEmail ...string) *httptest.ResponseRecorder {
	t.Helper()
	return submitFormAnswers(t, env, id, version, key, filling, displayedFormAnswers(visitor, email, reviewedEmail...), corruptProof)
}

// displayedFormAnswers are the answers a Visitor gives the displayed form: an email, a first name
// and the page they were on.
func displayedFormAnswers(visitor, email string, reviewedEmail ...string) map[string]any {
	answers := map[string]any{
		"visitorId": visitor, "email": email, "firstName": "Form name",
		"device": "desktop", "context": map[string]any{
			"page": "https://example.com/newsletter", "entryReferrer": "https://example.org/",
			"entryCampaign": map[string]any{"source": "newsletter"},
		},
	}
	if strings.HasSuffix(email, "@closed.example") {
		answers["permission"] = true
	}
	if len(reviewedEmail) > 0 && reviewedEmail[0] != "" {
		answers["reviewedEmail"] = reviewedEmail[0]
	}
	return answers
}

func submitFormAnswers(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID, version, key, filling string, answers map[string]any, corruptProof bool) *httptest.ResponseRecorder {
	t.Helper()
	return postFormSubmit(t, env, formSubmission(t, env, id, version, key, filling, answers, corruptProof), "")
}

// formSubmission asks the Form host for the challenge of a filling, solves it and returns the body
// of the submit that carries the answers with its proof.
func formSubmission(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID, version, key, filling string, answers map[string]any, corruptProof bool) []byte {
	t.Helper()
	var proof map[string]any
	// The Visitor was shown the form long enough ago to have filled it.
	env.Earlier(formFillTime, func() { proof = formProof(t, env, id, version, key, filling) })
	if corruptProof {
		proof["challenge"].(map[string]any)["signature"] = "invalid"
	}
	return formSubmitBody(t, id, version, key, filling, answers, proof)
}

// formFillTime is how long the shared helpers' Visitor takes over a form.
const formFillTime = 10 * time.Second

// formProof asks the Form host for the challenge of a filling, as a shown form does, and solves it.
func formProof(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID, version, key, filling string) map[string]any {
	t.Helper()
	response := getFormHost(t, env, "/forms/challenge", formFillingQuery(id, version, key, filling))
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	return solveFormChallenge(t, response.Body.Bytes())
}

func formSubmitBody(t *testing.T, id siteapi.EntityID, version, key, filling string, answers, proof map[string]any) []byte {
	t.Helper()
	answers["key"], answers["id"], answers["version"], answers["submissionId"], answers["proof"] = key, id, version, filling, proof
	body, err := json.Marshal(answers)
	require.NoError(t, err)
	return body
}

func formFillingQuery(id siteapi.EntityID, version, key, filling string) url.Values {
	return url.Values{"key": {key}, "id": {string(id)}, "version": {version}, "submissionId": {filling}}
}

// postFormSubmit posts a submission from the client address ip, or from the harness's own address
// when ip is empty.
func postFormSubmit(t *testing.T, env *testhelper.TestEnv, body []byte, ip string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Forms, "submissions").On(origin.Origin(env.AppURL)), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return env.Serve(fromClientAddress(req, ip))
}

func fromClientAddress(req *http.Request, ip string) *http.Request {
	if ip != "" {
		req.Header.Set("X-Forwarded-For", ip)
	}
	return req
}

func solveFormChallenge(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var challenge altcha.Challenge
	require.NoError(t, json.Unmarshal(body, &challenge))
	solution, err := altcha.SolveChallenge(altcha.SolveChallengeOptions{Challenge: challenge, DeriveKey: altcha.DeriveKeySHA()})
	require.NoError(t, err)
	require.NotNil(t, solution, "the Form host returned a challenge with no solution")
	var signed map[string]any
	require.NoError(t, json.Unmarshal(body, &signed))
	delete(signed, "expiresIn")
	return map[string]any{
		"challenge": signed,
		"solution":  map[string]any{"counter": solution.Counter, "derivedKey": solution.DerivedKey},
	}
}
