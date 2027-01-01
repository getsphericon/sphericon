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
		Name:     "Spring sale",
		Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Big news")}),
	})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState)
	assert.Equal(t, "Big news", b.Response.Variants[0].Subject)
	assert.True(t, b.Response.SegmentID.IsNull(), "no Segment yet")

	_, err = testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastID: b.Response.ID})
	require.NoError(t, err)

	// test writes: the Broadcast answers with the new name
	updated, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("Spring sale v2")},
		externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(b.Response.ID))))), BroadcastID: b.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, "Spring sale v2", updated.Name)

	// A scheduled broadcast is no longer editable.
	// test writes: a scheduled Broadcast answers 409
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("x")},
		externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(schedBroadcast))))), BroadcastID: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	listed, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	require.NoError(t, err)
	assert.NotEmpty(t, listed.Items)
}

// The one pagination smoke of the external surface: the envelope is copied from the module's page.
// The /api body of an update is a merge patch with the fields /ui has: a null clears the From
// name, an absent key keeps it and the Segment.
func TestExternalBroadcastsUpdateClearsANullAndKeepsAnAbsentField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	// The draft has a Segment and a From name.
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: entityIDString(fixtures.BroadcastProSegmentID)}
	params.IfMatch = testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(params.BroadcastID)))

	var none externalapi.OptNilString
	none.SetToNull()
	// test writes: a null clears the From name and the Segment is kept
	got, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{FromName: none})}, params)
	require.NoError(t, err)
	assert.Empty(t, got.Variants[0].FromName.Or(""), "a null clears the From name")
	assert.Equal(t, externalapi.NewNilEntityID(proSegment), got.SegmentID, "an absent Segment is kept")
}

func TestExternalBroadcastsListPaginates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	broadcastIDs := func(items []externalapi.BroadcastSummary) []externalapi.EntityID {
		return lo.Map(items, func(b externalapi.BroadcastSummary, _ int) externalapi.EntityID { return b.ID })
	}
	firstFour, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(4)})
	require.NoError(t, err)
	four := broadcastIDs(firstFour.Items)

	var pages [][]externalapi.BroadcastSummary
	// Acme's fixtures hold more than four Broadcasts: a third page of two is not empty.
	for page := int32(1); page <= 3; page++ {
		got, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(2)})
		require.NoError(t, err)
		assert.Equal(t, firstFour.TotalItems, got.TotalItems, "every page carries the totals of the list")
		pages = append(pages, got.Items)
	}
	require.NotEmpty(t, lo.Drop(pages, 2), "more than four Broadcasts")
	assert.Equal(t, four, broadcastIDs(lo.Flatten(pages[:2])), "pages of two hold the first four, in the order a page of four does")
	assert.Empty(t, lo.FindDuplicates(broadcastIDs(lo.Flatten(pages))), "no Broadcast is read twice")
}

func TestExternalBroadcastSegmentIsChangedToAnotherSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	b, err := c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: proSegment},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
	require.NoError(t, err)
	segment, ok := b.Response.Segment.Get()
	require.True(t, ok)
	assert.Equal(t, proSegment, segment.ID)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState, "setting a Segment never sends or schedules")

	changed, err := c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, entityIDString(fixtures.SegmentAllContactsAcmeID), changed.Response.Segment.Value.ID)

	_, err = c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(999999)},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	_, err = c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: proSegment},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(schedBroadcast))))), BroadcastID: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

func TestExternalBroadcastTestSendGoesToOneAddressOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	// test writes: the mail goes to the one address and the draft is kept
	res, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.EmailBroadcastsTestSendParams{BroadcastID: draftBroadcast})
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
// the address named (ADR 0058), as /ui's does.
func TestExternalBroadcastTestSendThroughATestInboxIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// TestInboxDraft's draft Broadcast is sent through the Workspace's Test inbox.
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TestInboxDraftID, authorScopes...))

	// test writes: the test send over /api is the operation under test: its answer says the Test inbox captured it
	res, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
		externalapi.EmailBroadcastsTestSendParams{BroadcastID: entityIDString(fixtures.BroadcastTestInboxDraftID)})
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

	r, err := c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: failedBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateFailed, r.SendState)
	assert.EqualValues(t, 2, r.SkippedCount)
	assert.EqualValues(t, 3, r.FailedCount)

	sent, err := c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: sentBroadcast})
	require.NoError(t, err)
	sr := sent
	// The figures are the recipients' (fixtures: 11 sent, 5 opened, 2 clicked).
	assert.EqualValues(t, 11, sr.RecipientsTotal)
	assert.EqualValues(t, 11, sr.SentCount)
	assert.EqualValues(t, 5, sr.OpenedCount.Value.Value)
	assert.EqualValues(t, 2, sr.ClickedCount)
	cancelled, err := c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastCancelledID)})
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
	_, err := testhelper.GetEmailBroadcast(ctx, readOnly, externalapi.EmailBroadcastsGetParams{BroadcastID: draftBroadcast})
	require.NoError(t, err)
	_, err = readOnly.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: sentBroadcast})
	require.NoError(t, err)

	// ...but cannot write, set the Segment or test-send.
	// test writes: 403 for a broadcasts:read token
	_, err = testhelper.CreateEmailBroadcast(ctx, readOnly, &externalapi.CreateEmailBroadcastInput{Name: "x", SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	// test writes: 403 for a broadcasts:read token
	_, err = testhelper.UpdateEmailBroadcast(ctx, readOnly, &externalapi.UpdateEmailBroadcastInput{}, externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = readOnly.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	// test writes: 403 for a broadcasts:read token, nothing sent
	_, err = testhelper.TestSendEmailBroadcast(ctx, readOnly, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}, externalapi.EmailBroadcastsTestSendParams{BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Empty(t, env.CustomerMail.Messages())

	// A token without any broadcast scope reads nothing.
	_, err = noScope.BroadcastsList(ctx, externalapi.BroadcastsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = noScope.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: sentBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalBroadcastScheduleNeedsTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	when := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	body := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(when)}

	// Authoring scopes are not enough to send, in either direction.
	author := env.ExternalScoped(t, authorScopes...)
	_, err := author.EmailBroadcastsSchedule(ctx, body, externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = author.EmailBroadcastsUnschedule(ctx, externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
	assert.Equal(t, sendstate.Scheduled, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID).SendState)

	// emails:send is a different lock.
	emailer := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	_, err = emailer.EmailBroadcastsSchedule(ctx, body, externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// broadcasts:send alone schedules and unschedules.
	sender := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	b, err := sender.EmailBroadcastsSchedule(ctx, body, externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))), BroadcastID: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateScheduled, b.Response.SendState)
	sched, ok := b.Response.Schedule.Get()
	require.True(t, ok)
	assert.True(t, when.Equal(time.Time(sched.OneOf.MomentSchedule.At)))

	b, err = sender.EmailBroadcastsUnschedule(ctx, externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: draftBroadcast})
	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, b.Response.SendState)
	assert.Nil(t, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).ScheduledAt)
}

func TestExternalBroadcastScheduleRefusesWhatCannotBeScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	body := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}

	_, err := c.EmailBroadcastsSchedule(ctx, body, externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(sentBroadcast))))), BroadcastID: sentBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict, "a sent broadcast is history")
	_, err = c.EmailBroadcastsSchedule(ctx, body, externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.EmailBroadcastsUnschedule(ctx, externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict, "nothing to unschedule on a draft")
	_, err = c.EmailBroadcastsUnschedule(ctx, externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: entityIDString(999999)})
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

	_, err = testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	// test writes: 404 for a foreign Broadcast, which stays untouched
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("hijack")}, externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(foreignID))))), BroadcastID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	// test writes: 404 for a foreign Broadcast, nothing is sent
	_, err = testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}, externalapi.EmailBroadcastsTestSendParams{BroadcastID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages())
	_, err = c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)}, externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(foreignID))))), BroadcastID: foreignID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	// Another workspace's segment cannot be the Segment of our broadcast.
	_, err = c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(foreignSegID)},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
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

	_, err := c.EmailBroadcastsSetSegment(ctx,
		&externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentArchivedID)},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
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

	b, err := testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastID: entityIDString(fixtures.BroadcastArchivedID)})
	require.NoError(t, err)
	segmentID, ok := b.SegmentID.Get()
	require.True(t, ok)
	assert.Equal(t, entityIDString(fixtures.SegmentArchivedID), segmentID)
}

func TestExternalBroadcastSegmentRefusesAForeignSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SegmentID

	_, err := c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentGlobexID)},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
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

	b, err := c.EmailBroadcastsCancel(ctx, externalapi.EmailBroadcastsCancelParams{BroadcastID: sending})
	require.NoError(t, err)
	report, err := c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: sending})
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
	_, err := c.EmailBroadcastsCancel(ctx, externalapi.EmailBroadcastsCancelParams{BroadcastID: sending})
	require.NoError(t, err)

	for _, id := range []externalapi.EntityID{draftBroadcast, schedBroadcast, sentBroadcast, failedBroadcast, sending} {
		_, err := c.EmailBroadcastsCancel(ctx, externalapi.EmailBroadcastsCancelParams{BroadcastID: id})
		testhelper.ExternalRefusal(t, err, http.StatusConflict, "broadcast %d", id)
	}
	_, err = c.EmailBroadcastsCancel(ctx, externalapi.EmailBroadcastsCancelParams{BroadcastID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
}

// Machines opened two messages of Scanned's Broadcast (fixtures/events.yml).
func TestExternalEmailBroadcastReportCountsMachineOpens(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ScannedID, apitokens.ScopeBroadcastsRead))
	params := externalapi.EmailBroadcastsReportParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastScannedID)}

	report, err := c.EmailBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), report.MachineOpenedCount.Value.Value)
}
