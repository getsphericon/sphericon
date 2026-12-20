package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Fixtures (workspace acme): BroadcastScheduled and BroadcastFailed (2 skipped) by id;
// SegmentProPlan is the rule segment "Pro & team members".
var (
	schedBroadcast  = entityIDString(fixtures.BroadcastScheduledID)
	failedBroadcast = entityIDString(fixtures.BroadcastFailedID)
	proSegment      = entityIDString(fixtures.SegmentProPlanID)
)

var (
	draftBroadcast = entityIDString(fixtures.BroadcastDraftID)
	sentBroadcast  = entityIDString(fixtures.BroadcastSentID)
)

var authorScopes = []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite}

func TestExternalBroadcastsAreCreatedAsDraftsAndEditedWhileDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	// test writes: the draft is created with its subject and no Segment
	b, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
		Name:    "Spring sale",
		Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Big news")}),
	})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState)
	assert.Equal(t, "Big news", b.Response.Content.Subject)
	assert.True(t, b.Response.SegmentId.IsNull(), "no Segment yet")

	_, err = testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastId: b.Response.ID})
	require.NoError(t, err)

	// test writes: the Broadcast answers with the new name
	updated, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("Spring sale v2")},
		externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(b.Response.ID))))), BroadcastId: b.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, "Spring sale v2", updated.Name)

	// A scheduled broadcast is no longer editable.
	// test writes: a scheduled Broadcast answers 409
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("x")},
		externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(schedBroadcast))))), BroadcastId: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	listed, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	require.NoError(t, err)
	assert.NotEmpty(t, listed.Items)
}

// The one pagination smoke of the external surface: the envelope is copied from the module's page.
// The /api body of an update is a merge patch with the fields /site has: a null clears the From
// name, an absent key keeps it and the Segment.
func TestExternalBroadcastsUpdateClearsANullAndKeepsAnAbsentField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	// The draft has a Segment and a From name.
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastId: entityIDString(fixtures.BroadcastProSegmentID)}
	params.IfMatch = testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(params.BroadcastId)))

	var none externalapi.OptNilString
	none.SetToNull()
	// test writes: a null clears the From name and the Segment is kept
	got, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{FromName: none})}, params)
	require.NoError(t, err)
	assert.Empty(t, got.Content.FromName.Or(""), "a null clears the From name")
	assert.Equal(t, externalapi.NewNilEntityId(proSegment), got.SegmentId, "an absent Segment is kept")
}

func TestExternalBroadcastsListPaginates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	broadcastIDs := func(items []externalapi.BroadcastSummary) []externalapi.EntityId {
		return lo.Map(items, func(b externalapi.BroadcastSummary, _ int) externalapi.EntityId { return b.ID })
	}
	firstFour, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Limit: externalapi.NewOptInt32(4)})
	require.NoError(t, err)
	four := broadcastIDs(firstFour.Items)

	pages := cursorPages(t, func(cursor externalapi.OptString) (*externalapi.BroadcastList, error) {
		return c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(2)})
	})
	require.NotEmpty(t, lo.Drop(pages, 2), "more than four Broadcasts")
	assert.Equal(t, four, broadcastIDs(lo.Flatten(pages[:2])), "pages of two hold the first four, in the order a page of four does")
	assert.Empty(t, lo.FindDuplicates(broadcastIDs(lo.Flatten(pages))), "no Broadcast is read twice")
}

func TestExternalBroadcastSegmentIsChangedToAnotherSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	b, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: proSegment},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	require.NoError(t, err)
	segment, ok := b.Response.Segment.Get()
	require.True(t, ok)
	assert.Equal(t, proSegment, segment.ID)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState, "setting a Segment never sends or schedules")

	changed, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, entityIDString(fixtures.SegmentAllContactsAcmeID), changed.Response.Segment.Value.ID)

	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(999999)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: proSegment},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(schedBroadcast))))), BroadcastId: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

func TestExternalBroadcastTestSendGoesToOneAddressOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	// test writes: the mail goes to the one address and the draft is kept
	res, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.EmailBroadcastsTestSendParams{BroadcastId: draftBroadcast})
	require.NoError(t, err)

	assert.Equal(t, externalapi.EmailAddress("hello@codebasics.dev"), res.From, "the answer names the From it went out from")
	assert.False(t, res.Captured, "the Workspace's Integration delivers it")
	assert.Equal(t, externalapi.TestSendSenderIntegration, res.Sender, "the Integration made it")
	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.Equal(t, []string{"qa@test.dev"}, recipients)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState, "a test send does not touch the lifecycle")
}

// An email Test send through a Test inbox answers that the preview was captured there, not sent to
// the address named (ADR 0058), as /site's does.
func TestExternalBroadcastTestSendThroughATestInboxIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// TestInboxDraft's draft Broadcast is sent through the Workspace's Test inbox.
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TestInboxDraftID, authorScopes...))

	// test writes: the test send over /api is the operation under test: its answer says the Test inbox captured it
	res, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.EmailBroadcastsTestSendParams{BroadcastId: entityIDString(fixtures.BroadcastTestInboxDraftID)})
	require.NoError(t, err)

	assert.True(t, res.Captured, "the Broadcast's Test inbox keeps it")
	assert.Equal(t, externalapi.TestSendSenderIntegration, res.Sender, "the Test inbox's Integration took it")
	assert.NotEmpty(t, res.From, "a captured preview still names the From it went out from")
	assert.Empty(t, env.CustomerMail.Messages(), "nothing is delivered")
}

func TestExternalBroadcastReport(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	r, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: failedBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateFailed, r.SendState)
	assert.EqualValues(t, 2, r.SkippedCount)
	assert.EqualValues(t, 3, r.FailedCount)

	sent, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: sentBroadcast})
	require.NoError(t, err)
	sr := sent
	// The figures are the recipients' (fixtures: 11 sent, 5 opened, 2 clicked).
	assert.EqualValues(t, 11, sr.RecipientsTotal)
	assert.EqualValues(t, 11, sr.SentCount)
	assert.EqualValues(t, 5, sr.OpenedCount.Value.Value)
	assert.EqualValues(t, 2, sr.ClickedCount)
	cancelled, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: testhelper.EID[externalapi.EntityId](fixtures.BroadcastCancelledID)})
	require.NoError(t, err)
	require.False(t, cancelled.MachineOpenedCount.Null, "a cancelled Broadcast that began sending has its machine opens counted")
	assert.Zero(t, cancelled.MachineOpenedCount.Value.Value)
}

func TestExternalBroadcastsRequireScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	readOnly := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	noScope := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	// read scope reads...
	_, err := testhelper.GetEmailBroadcast(ctx, readOnly, externalapi.EmailBroadcastsGetParams{BroadcastId: draftBroadcast})
	require.NoError(t, err)
	_, err = readOnly.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: sentBroadcast})
	require.NoError(t, err)

	// ...but cannot write, set the Segment or test-send.
	// test writes: 403 for a broadcasts:read token
	_, err = testhelper.CreateEmailBroadcast(ctx, readOnly, &externalapi.CreateEmailBroadcastInput{Name: "x", SegmentId: externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	// test writes: 403 for a broadcasts:read token
	_, err = testhelper.UpdateEmailBroadcast(ctx, readOnly, &externalapi.UpdateEmailBroadcastInput{}, externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))), BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = readOnly.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	// test writes: 403 for a broadcasts:read token, nothing sent
	_, err = testhelper.TestSendEmailBroadcast(ctx, readOnly, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}, externalapi.EmailBroadcastsTestSendParams{BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Empty(t, env.CustomerMail.Messages())

	// A token without any broadcast scope reads nothing.
	_, err = noScope.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = noScope.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: sentBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalBroadcastScheduleNeedsTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	when := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	body := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(when)}

	// Authoring scopes are not enough to send, in either direction.
	author := env.ExternalScoped(t, authorScopes...)
	_, err := author.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = author.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{BroadcastId: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
	assert.Equal(t, sendstate.Scheduled, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID).SendState)

	// emails:send is a different lock.
	emailer := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	_, err = emailer.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// broadcasts:send alone schedules and unschedules.
	sender := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	b, err := sender.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))), BroadcastId: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateScheduled, b.Response.SendState)
	sched, ok := b.Response.Schedule.Get()
	require.True(t, ok)
	assert.True(t, when.Equal(time.Time(sched.OneOf.MomentSchedule.At)))

	b, err = sender.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{BroadcastId: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState)
	assert.Nil(t, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).ScheduledAt)
}

func TestExternalBroadcastScheduleRefusesWhatCannotBeScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	body := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}

	_, err := c.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(sentBroadcast))))), BroadcastId: sentBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict, "a sent broadcast is history")
	_, err = c.BroadcastsSchedule(ctx, body, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastId: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict, "nothing to unschedule on a draft")
	_, err = c.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{BroadcastId: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalBroadcastsAreIsolatedToTheTokensWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The Globex tenant's committed broadcast and segment.
	foreignID := entityIDString(fixtures.BroadcastGlobexID)
	foreignSegID := int64(fixtures.SegmentGlobexID)

	c := env.ExternalScoped(t, authorScopes...) // bound to workspace 1

	list, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	require.NoError(t, err)
	for _, item := range list.Items {
		assert.NotEqual(t, foreignID, item.ID, "another tenant's broadcast leaked")
	}

	_, err = testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastId: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	// test writes: 404 for a foreign Broadcast, which stays untouched
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("hijack")}, externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(foreignID))))), BroadcastId: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.BroadcastsArchive(ctx, externalapi.BroadcastsArchiveParams{BroadcastId: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	// test writes: 404 for a foreign Broadcast, nothing is sent
	_, err = testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}, externalapi.EmailBroadcastsTestSendParams{BroadcastId: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages())
	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)}, externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(foreignID))))), BroadcastId: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	// Another workspace's segment cannot be the Segment of our broadcast.
	_, err = c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(foreignSegID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	assert.Equal(t, fixtures.BroadcastGlobexName, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastGlobexID).Name, "the foreign broadcast is untouched")
}

// An archived Segment leaves new work: a draft cannot be pointed at it, and a refused call
// changes nothing.
func TestExternalBroadcastSegmentRefusesAnArchivedSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := c.BroadcastsSetSegment(ctx,
		&externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentArchivedID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, problem.Detail.Value, fixtures.SegmentArchivedName, "the refusal names the archived Segment")

	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID)
}

// A Broadcast that already points at an archived Segment keeps showing it.
func TestExternalBroadcastKeepsShowingItsArchivedSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	ctx := t.Context()

	b, err := testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastId: entityIDString(fixtures.BroadcastArchivedID)})
	require.NoError(t, err)
	segmentID, ok := b.SegmentId.Get()
	require.True(t, ok)
	assert.Equal(t, entityIDString(fixtures.SegmentArchivedID), segmentID)
}

func TestExternalBroadcastSegmentRefusesAForeignSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SegmentID

	_, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentGlobexID)},
		externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastId: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, before, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SegmentID)
}

// Cancel ends a sending Broadcast with the write scope alone (ADR 0150): it only narrows reach. The
// answer is the cancelled Broadcast and how many Recipients it left unsent, and its report shows them
// cancelled, none pending.
func TestExternalBroadcastCancelEndsASendingBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DispatchID, authorScopes...))
	sending := entityIDString(fixtures.BroadcastDispatchAID)

	b, err := c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{BroadcastId: sending})
	require.NoError(t, err)
	report, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{BroadcastId: sending})
	require.NoError(t, err)

	assert.Equal(t, externalapi.BroadcastSendStateCancelled, b.Response.SendState)
	assert.Equal(t, externalapi.NewOptInt32(1), b.Response.Unsent)
	assert.Equal(t, externalapi.BroadcastSendStateCancelled, report.SendState)
	assert.EqualValues(t, 1, report.CancelledCount)
	assert.Zero(t, report.PendingCount)
}

// Only a sending Broadcast is cancelled: a draft, a scheduled, a sent, a failed and a cancelled one
// are a 409, and an unknown one a 404.
func TestExternalBroadcastCancelRefusesWhatIsNotSending(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)
	sending := entityIDString(fixtures.BroadcastSendingID)
	_, err := c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{BroadcastId: sending})
	require.NoError(t, err)

	for _, id := range []externalapi.EntityId{draftBroadcast, schedBroadcast, sentBroadcast, failedBroadcast, sending} {
		_, err := c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{BroadcastId: id})
		testhelper.ExternalRefusal(t, err, http.StatusConflict, "broadcast %d", id)
	}
	_, err = c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{BroadcastId: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
}
