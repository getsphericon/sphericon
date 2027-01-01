package external_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastvariant"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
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

// broadcastInAnHour is a Schedule an hour from now, at a whole second.
func broadcastInAnHour() (*externalapi.ScheduleBroadcastInput, time.Time) {
	at := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	return &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(at)}, at
}

// storedBroadcast is the Broadcast with the id as stored.
func storedBroadcast(t *testing.T, env *testhelper.TestEnv, id int64) *ent.Broadcast {
	t.Helper()
	row, err := env.Unscoped.Broadcast.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

func TestExternalBroadcastsAreCreatedAsDrafts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.CreateEmailBroadcastInput{
		Name:     "Spring sale",
		Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Big news")}),
	}

	// test writes: the create is the operation under test
	created, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, created.Response.SendState)
	assert.Equal(t, "Big news", created.Response.Variants[0].Subject)
	assert.True(t, created.Response.SegmentID.IsNull(), "no Segment yet")
	stored := storedBroadcast(t, env, testhelper.Key(created.Response.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, "Spring sale", stored.Name)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.SegmentID)
	subjects := env.Unscoped.BroadcastVariant.Query().Where(broadcastvariant.BroadcastID(stored.ID)).
		Select(broadcastvariant.FieldSubject).StringsX(t.Context())
	assert.Equal(t, []string{"Big news"}, subjects)
}

func TestExternalADraftBroadcastIsRenamed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("Spring sale v2")}
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: draftBroadcast, IfMatch: testhelper.ETag(1)}

	// test writes: the edit is the operation under test
	updated, err := c.EmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Spring sale v2", updated.Response.Name)
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, "Spring sale v2", stored.Name)
	assert.Equal(t, testhelper.ETag(stored.Revision), updated.ETag)
}

// A scheduled Broadcast is no longer editable.
func TestExternalAScheduledBroadcastIsNotEdited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("x")}
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: schedBroadcast, IfMatch: testhelper.ETag(1)}

	// test writes: the refusal of the edit is under test
	_, err := c.EmailBroadcastsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	stored := storedBroadcast(t, env, fixtures.BroadcastScheduledID)
	assert.Equal(t, fixtures.BroadcastScheduledName, stored.Name)
}

// The /api body of an update is a merge patch with the fields /ui has: a null clears the From
// name, an absent key keeps it and the Segment.
func TestExternalBroadcastsUpdateClearsANullAndKeepsAnAbsentField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	// The draft has a Segment and a From name.
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: entityIDString(fixtures.BroadcastProSegmentID), IfMatch: testhelper.ETag(1)}
	var none externalapi.OptNilString
	none.SetToNull()
	form := &externalapi.UpdateEmailBroadcastInput{Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{FromName: none})}

	// test writes: a null clears the From name and the Segment is kept
	got, err := testhelper.UpdateEmailBroadcast(t.Context(), c, form, params)

	require.NoError(t, err)
	assert.Empty(t, got.Variants[0].FromName.Or(""), "a null clears the From name")
	assert.Equal(t, externalapi.NewNilEntityID(proSegment), got.SegmentID, "an absent Segment is kept")
	stored := storedBroadcast(t, env, fixtures.BroadcastProSegmentID)
	assert.Equal(t, new(int64(fixtures.SegmentProPlanID)), stored.SegmentID)
	variant := env.Unscoped.BroadcastVariant.Query().Where(broadcastvariant.BroadcastID(stored.ID)).OnlyX(t.Context())
	assert.Empty(t, lo.FromPtr(variant.FromName))
}

// Rebuy holds four Broadcasts: pages of two hold the newest first, and every page carries the
// totals of the list. Another Workspace's are on no page.
func TestExternalBroadcastsListPaginates(t *testing.T) {
	for name, tc := range map[string]struct {
		page int32
		ids  []int64
	}{
		"the first page":  {1, []int64{fixtures.BroadcastRebuyTextedID, fixtures.BroadcastRebuyScheduledID}},
		"the second page": {2, []int64{fixtures.BroadcastRebuyNoAudienceDraftID, fixtures.BroadcastRebuyDraftID}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := rebuyBroadcasts(t, env)
			params := externalapi.BroadcastsListParams{Page: externalapi.NewOptInt32(tc.page), PageSize: externalapi.NewOptInt32(2)}

			got, err := c.BroadcastsList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(got.Items, func(b externalapi.BroadcastSummary, _ int) externalapi.EntityID { return b.ID })
			assert.Equal(t, lo.Map(tc.ids, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) }), ids)
			assert.Equal(t, int32(4), got.TotalItems)
		})
	}
}

func TestExternalBroadcastSegmentIsChangedToAnotherSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	form := &externalapi.SetBroadcastSegmentInput{SegmentID: proSegment}
	params := externalapi.EmailBroadcastsSetSegmentParams{BroadcastID: draftBroadcast, IfMatch: testhelper.ETag(1)}

	changed, err := c.EmailBroadcastsSetSegment(t.Context(), form, params)

	require.NoError(t, err)
	segment, ok := changed.Response.Segment.Get()
	require.True(t, ok)
	assert.Equal(t, proSegment, segment.ID)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, changed.Response.SendState, "setting a Segment never sends or schedules")
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, new(int64(fixtures.SegmentProPlanID)), stored.SegmentID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
}

func TestExternalBroadcastSegmentIsNotChanged(t *testing.T) {
	for name, tc := range map[string]struct {
		broadcast int64
		segment   externalapi.EntityID
		status    int
	}{
		"to a Segment that does not exist": {fixtures.BroadcastDraftID, entityIDString(999999), http.StatusBadRequest},
		"of a scheduled Broadcast":         {fixtures.BroadcastScheduledID, proSegment, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)
			form := &externalapi.SetBroadcastSegmentInput{SegmentID: tc.segment}
			params := externalapi.EmailBroadcastsSetSegmentParams{BroadcastID: entityIDString(tc.broadcast), IfMatch: testhelper.ETag(1)}
			before := storedBroadcast(t, env, tc.broadcast).SegmentID

			_, err := c.EmailBroadcastsSetSegment(t.Context(), form, params)

			testhelper.ExternalRefusal(t, err, tc.status)
			after := storedBroadcast(t, env, tc.broadcast).SegmentID
			assert.Equal(t, before, after)
		})
	}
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

// A failed Broadcast tells what it skipped and what failed.
func TestExternalBroadcastReportOfAFailedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	report, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: failedBroadcast})

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateFailed, report.SendState)
	assert.Equal(t, int32(2), report.SkippedCount)
	assert.Equal(t, int32(3), report.FailedCount)
}

// The figures are the recipients' (fixtures: 11 sent, 5 opened, 2 clicked).
func TestExternalBroadcastReportOfASentBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	report, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: sentBroadcast})

	require.NoError(t, err)
	assert.Equal(t, int32(11), report.RecipientsTotal)
	assert.Equal(t, int32(11), report.SentCount)
	assert.Equal(t, int32(5), report.OpenedCount.Value.Value)
	assert.Equal(t, int32(2), report.ClickedCount)
	assert.Zero(t, report.UnsubscribedCount)
	assert.InDelta(t, 5.0/11, report.OpenRate.Value.Value, 1e-6)
	assert.InDelta(t, 2.0/11, report.ClickRate, 1e-6)
}

// A Broadcast that sent nothing has rates of zero.
func TestExternalBroadcastReportOfADraftHasZeroRates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	report, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: draftBroadcast})

	require.NoError(t, err)
	assert.False(t, report.OpenRate.Null)
	assert.Zero(t, report.OpenRate.Value.Value)
	assert.Zero(t, report.ClickRate)
}

// A cancelled Broadcast that began sending has its machine opens counted, and shows the Recipients
// its Cancel left unsent, none pending.
func TestExternalBroadcastReportOfACancelledBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	params := externalapi.EmailBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastCancelledID)}

	report, err := c.EmailBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateCancelled, report.SendState)
	assert.Equal(t, int32(2), report.CancelledCount)
	assert.Zero(t, report.PendingCount)
	require.False(t, report.MachineOpenedCount.Null)
	assert.Zero(t, report.MachineOpenedCount.Value.Value)
}

func TestExternalBroadcastsReadScopeReadsADraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)

	got, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: draftBroadcast})

	require.NoError(t, err)
	assert.Equal(t, draftBroadcast, got.ID)
}

func TestExternalBroadcastsReadScopeDoesNotCreate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	form := &externalapi.CreateEmailBroadcastInput{Name: "Never made", SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID))}

	// test writes: 403 for a broadcasts:read token
	_, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	made := env.Unscoped.Broadcast.Query().Where(broadcast.Name("Never made")).ExistX(t.Context())
	assert.False(t, made)
}

func TestExternalBroadcastsReadScopeDoesNotEdit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	form := &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("hijack")}
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: draftBroadcast, IfMatch: testhelper.ETag(1)}

	// test writes: 403 for a broadcasts:read token
	_, err := testhelper.UpdateEmailBroadcast(t.Context(), c, form, params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, fixtures.BroadcastDraftName, stored.Name)
}

func TestExternalBroadcastsReadScopeDoesNotSetTheSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	form := &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)}
	params := externalapi.EmailBroadcastsSetSegmentParams{BroadcastID: draftBroadcast, IfMatch: testhelper.ETag(1)}
	before := storedBroadcast(t, env, fixtures.BroadcastDraftID).SegmentID

	_, err := c.EmailBroadcastsSetSegment(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	after := storedBroadcast(t, env, fixtures.BroadcastDraftID).SegmentID
	assert.Equal(t, before, after)
}

func TestExternalBroadcastsReadScopeDoesNotTestSend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	form := &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"}

	// test writes: 403 for a broadcasts:read token, nothing sent
	_, err := testhelper.TestSendEmailBroadcast(t.Context(), c, form, externalapi.EmailBroadcastsTestSendParams{BroadcastID: draftBroadcast})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestExternalBroadcastsAreNotListedWithoutABroadcastScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalABroadcastReportIsNotReadWithoutABroadcastScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.EmailBroadcastsReport(t.Context(), externalapi.EmailBroadcastsReportParams{BroadcastID: sentBroadcast})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Authoring scopes are not enough to send, and emails:send is a different lock.
func TestExternalBroadcastIsNotScheduledWithoutTheSendScope(t *testing.T) {
	for name, scopes := range map[string][]apitokens.Scope{
		"with the authoring scopes": authorScopes,
		"with emails:send":          {apitokens.ScopeEmailsSend},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, scopes...)
			form, _ := broadcastInAnHour()
			params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: draftBroadcast, IfMatch: testhelper.ETag(1)}

			_, err := c.EmailBroadcastsSchedule(t.Context(), form, params)

			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
			stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
			assert.Equal(t, sendstate.Draft, stored.SendState)
			assert.Nil(t, stored.ScheduledAt)
			assertNoSendJobQueued(t, env)
		})
	}
}

func TestExternalBroadcastIsNotUnscheduledWithoutTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	_, err := c.EmailBroadcastsUnschedule(t.Context(), externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: schedBroadcast})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	stored := storedBroadcast(t, env, fixtures.BroadcastScheduledID)
	assert.Equal(t, sendstate.Scheduled, stored.SendState)
	assert.NotNil(t, stored.ScheduledAt)
}

// broadcasts:send alone schedules.
func TestExternalBroadcastIsScheduledWithTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	form, at := broadcastInAnHour()
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: draftBroadcast, IfMatch: testhelper.ETag(1)}

	scheduled, err := c.EmailBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateScheduled, scheduled.Response.SendState)
	sched, ok := scheduled.Response.Schedule.Get()
	require.True(t, ok)
	assert.True(t, at.Equal(time.Time(sched.OneOf.MomentSchedule.At)))
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Scheduled, stored.SendState)
	assert.True(t, at.Equal(lo.FromPtr(stored.ScheduledAt)))
	assert.Equal(t, testhelper.ETag(stored.Revision), scheduled.ETag)
	starts := lo.Map(env.JobSchedules(t, broadcasts.SendArgs{}.Kind()), func(start time.Time, _ int) time.Time { return start.UTC() })
	require.Equal(t, []time.Time{at}, starts, "one send job, due at the schedule")
	var args broadcasts.SendArgs
	queued := env.JobRowsOf(t, args.Kind())
	require.NoError(t, json.Unmarshal(queued[0].EncodedArgs, &args))
	assert.True(t, at.Equal(lo.FromPtr(args.ScheduledAt)), "the job names the time it was queued for")
}

func TestExternalBroadcastIsUnscheduledWithTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)

	unscheduled, err := c.EmailBroadcastsUnschedule(t.Context(), externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: schedBroadcast})

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateDraft, unscheduled.Response.SendState)
	stored := storedBroadcast(t, env, fixtures.BroadcastScheduledID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
}

// A sent Broadcast is history.
func TestExternalASentBroadcastIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)
	form, _ := broadcastInAnHour()
	params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: sentBroadcast, IfMatch: testhelper.ETag(1)}

	_, err := c.EmailBroadcastsSchedule(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	stored := storedBroadcast(t, env, fixtures.BroadcastSentID)
	assert.Equal(t, sendstate.Sent, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
	assertNoSendJobQueued(t, env)
}

func TestExternalADraftBroadcastIsNotUnscheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend)

	_, err := c.EmailBroadcastsUnschedule(t.Context(), externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: draftBroadcast})

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Equal(t, int64(1), stored.Revision)
}

// Another tenant's Broadcast is not read, changed, archived, reported or test-sent.
func TestExternalBroadcastOfAnotherWorkspaceIsNotFound(t *testing.T) {
	foreign := entityIDString(fixtures.BroadcastGlobexID)
	for name, call := range map[string]func(ctx context.Context, c *externalapi.Client) error{
		"read": func(ctx context.Context, c *externalapi.Client) error {
			_, err := testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastID: foreign})
			return err
		},
		"edited": func(ctx context.Context, c *externalapi.Client) error {
			// test writes: 404 for a foreign Broadcast, which stays untouched
			_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("hijack")},
				externalapi.EmailBroadcastsUpdateParams{BroadcastID: foreign, IfMatch: testhelper.ETag(1)})
			return err
		},
		"archived": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: foreign})
			return err
		},
		"reported": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: foreign})
			return err
		},
		"test-sent": func(ctx context.Context, c *externalapi.Client) error {
			// test writes: 404 for a foreign Broadcast, nothing is sent
			_, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@test.dev"},
				externalapi.EmailBroadcastsTestSendParams{BroadcastID: foreign})
			return err
		},
		"given a Segment": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)},
				externalapi.EmailBroadcastsSetSegmentParams{BroadcastID: foreign, IfMatch: testhelper.ETag(1)})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)
			before := storedBroadcast(t, env, fixtures.BroadcastGlobexID).String()

			err := call(t.Context(), c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			after := storedBroadcast(t, env, fixtures.BroadcastGlobexID).String()
			assert.Equal(t, before, after)
			assert.Empty(t, env.CustomerMail.Messages())
		})
	}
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
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(1), BroadcastID: draftBroadcast})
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
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(1), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, before, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SegmentID)
}

// Cancel ends a sending Broadcast with the write scope alone (ADR 0150): it only narrows reach. The
// answer is the cancelled Broadcast and how many Recipients it left unsent.
func TestExternalBroadcastCancelEndsASendingBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DispatchID, authorScopes...))
	params := externalapi.EmailBroadcastsCancelParams{BroadcastID: entityIDString(fixtures.BroadcastDispatchAID)}

	cancelled, err := c.EmailBroadcastsCancel(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.BroadcastSendStateCancelled, cancelled.Response.SendState)
	assert.Equal(t, externalapi.NewOptInt32(1), cancelled.Response.Unsent)
	stored := storedBroadcast(t, env, fixtures.BroadcastDispatchAID)
	assert.Equal(t, sendstate.Cancelled, stored.SendState)
	assert.NotNil(t, stored.CancelledAt)
}

// Only a sending Broadcast is cancelled.
func TestExternalBroadcastCancelRefusesWhatIsNotSending(t *testing.T) {
	for name, id := range map[string]int64{
		"a draft": fixtures.BroadcastDraftID, "a scheduled one": fixtures.BroadcastScheduledID, "a sent one": fixtures.BroadcastSentID,
		"a failed one": fixtures.BroadcastFailedID, "a cancelled one": fixtures.BroadcastCancelledID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)
			before := storedBroadcast(t, env, id).String()

			_, err := c.EmailBroadcastsCancel(t.Context(), externalapi.EmailBroadcastsCancelParams{BroadcastID: entityIDString(id)})

			testhelper.ExternalRefusal(t, err, http.StatusConflict)
			after := storedBroadcast(t, env, id).String()
			assert.Equal(t, before, after)
		})
	}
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
