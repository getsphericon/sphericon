package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Conditions of the Segment "Pro & team members" (SegmentProPlan) before and after an edit.
const (
	proPlanCondition  = `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`
	freePlanCondition = `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"free"}}]}`
)

// audienceScopes is what these tests' token holds: it reads what it writes (ADR 0119), and sends.
var audienceScopes = []apitokens.Scope{
	apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend,
	apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite,
	apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite,
}

// recipientEmails is the addresses of the Broadcast's Recipients.
func recipientEmails(t *testing.T, env *testhelper.TestEnv, broadcastID int64) []string {
	t.Helper()
	rows, err := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(broadcastID)).
		WithContact().
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) string { return lo.FromPtr(r.Edges.Contact.Email).String() })
}

func scheduleBroadcast(t *testing.T, c *externalapi.Client, id externalapi.EntityId) {
	t.Helper()
	// A Schedule names the revision it was made on (ADR 0119), so the client reads the Broadcast first.
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: id})
	require.NoError(t, err)
	// test writes: scheduling through /api is the operation under test: the callers assert the audience condition the schedule copies and the one a reschedule takes
	_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(read.Revision)), ID: id})
	require.NoError(t, err)
}

func setSegmentCondition(t *testing.T, c *externalapi.Client, id externalapi.EntityId, def string) {
	t.Helper()
	// An edit names the revision it was made on (ADR 0119), so the client reads the Segment first.
	seg, err := c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{ID: id})
	require.NoError(t, err)
	// test writes: the Segment update through /api is the operation under test: the callers assert that a scheduled Broadcast keeps the condition copied at schedule and a reschedule takes the new one
	_, err = c.SegmentsUpdate(t.Context(), &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))},
		externalapi.SegmentsUpdateParams{ID: id, IfMatch: testhelper.ETag(int64(seg.Response.Revision))})
	require.NoError(t, err)
}

// moveToPro puts the Contact on the pro plan.
func moveToPro(t *testing.T, c *externalapi.Client, contactID int64) {
	t.Helper()
	// An edit names the revision it was made on (ADR 0119), so the client reads the Contact first.
	read, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ID: entityIDString(contactID)})
	require.NoError(t, err)
	// test writes: the Contact update through /api is the operation under test: the caller asserts that the schedule's copied condition, not the Contact's new plan, picks who gets the send
	_, err = c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{"plan": jx.Raw(`"pro"`)}),
	}, externalapi.ContactsUpdateParams{ID: entityIDString(contactID), IfMatch: read.ETag})
	require.NoError(t, err)
}

// A scheduled Broadcast keeps the Condition its Segment had when it was scheduled (ADR 0065): a
// token that can edit the Segment cannot change who receives it, while a Contact who comes to
// match the copy after scheduling (Carol, on no plan until then) still does.
func TestExternalScheduledBroadcastSendsToTheConditionCopiedAtSchedule(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := entityIDString(fixtures.BroadcastProSegmentID)

	scheduleBroadcast(t, c, id)
	setSegmentCondition(t, c, proSegment, freePlanCondition)
	moveToPro(t, c, fixtures.ContactCarolID)
	env.DeliverQueuedBroadcasts(t)

	got := recipientEmails(t, env, fixtures.BroadcastProSegmentID)
	assert.Contains(t, got, fixtures.ContactCarolEmail, "a Contact who matched after scheduling receives it")
	assert.Contains(t, got, fixtures.ContactLiamEmail, "a pro Contact receives it")
	assert.NotContains(t, got, fixtures.ContactNoahEmail, "a free Contact, who matches only the edited Segment, does not")
}

// A Tag named only in a scheduled Broadcast's copied Condition is in Definition use by that
// Broadcast, while its Segment of origin is free to archive (ADR 0065).
func TestExternalTagNamedInAScheduledBroadcastsCopyIsInDefinitionUse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeSegmentsWrite)

	err := c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{ID: entityIDString(fixtures.TagRenewalDueID)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	users := lo.Map(refused.UsedBy, func(u externalapi.UsedBy, _ int) string { return string(u.Kind) + ":" + u.Name })
	assert.Equal(t, []string{string(externalapi.UsedByKindBroadcast) + ":" + fixtures.BroadcastScheduledRenewalName}, users)

	_, err = c.SegmentsArchive(t.Context(), externalapi.SegmentsArchiveParams{ID: entityIDString(fixtures.SegmentRenewalAudienceID)})
	require.NoError(t, err)
}

// An archived Segment takes no part in new work (ADR 0049): a Broadcast unscheduled after its
// Segment was archived cannot be scheduled again.
func TestExternalBroadcastOfAnArchivedSegmentIsNotScheduledAgain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := entityIDString(fixtures.BroadcastScheduledRenewalID)

	_, err := c.SegmentsArchive(t.Context(), externalapi.SegmentsArchiveParams{ID: entityIDString(fixtures.SegmentRenewalAudienceID)})
	require.NoError(t, err)
	_, err = c.BroadcastsUnschedule(t.Context(), externalapi.BroadcastsUnscheduleParams{ID: id})
	require.NoError(t, err)

	_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id))))), ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// Unscheduling drops the copy, and scheduling again takes the Segment's current Condition.
func TestExternalRescheduledBroadcastTakesTheSegmentsCurrentCondition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := entityIDString(fixtures.BroadcastProSegmentID)

	scheduleBroadcast(t, c, id)
	setSegmentCondition(t, c, proSegment, freePlanCondition)
	_, err := c.BroadcastsUnschedule(t.Context(), externalapi.BroadcastsUnscheduleParams{ID: id})
	require.NoError(t, err)

	scheduleBroadcast(t, c, id)
	setSegmentCondition(t, c, proSegment, proPlanCondition)
	env.DeliverQueuedBroadcasts(t)

	got := recipientEmails(t, env, fixtures.BroadcastProSegmentID)
	assert.Contains(t, got, fixtures.ContactNoahEmail, "a free Contact matches the Condition copied at the second schedule")
	assert.NotContains(t, got, fixtures.ContactLiamEmail, "a pro Contact matches only the Segment's later edit")
}

// A create names a Broadcast's Segment or leaves its audience to be chosen later (ADR 0202): left
// out, the draft names no Segment and Schedule refuses it until a change of its Segment chooses one.
// All contacts is a Segment like any other.
func TestExternalBroadcastCreateNamesItsAudience(t *testing.T) {
	draft := func(segment externalapi.OptEntityId) *externalapi.CreateEmailBroadcastInput {
		return &externalapi.CreateEmailBroadcastInput{
			Name:      "Spring news",
			Content:   testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Spring")}),
			SegmentId: segment,
		}
	}

	t.Run("left out is chosen later", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, audienceScopes...)
		// test writes: the create over /api is the operation under test: the audience the Broadcast is created with
		created, err := testhelper.CreateEmailBroadcast(t.Context(), c, draft(externalapi.OptEntityId{}))
		require.NoError(t, err)
		require.True(t, created.Response.SegmentId.IsNull())
		params := externalapi.BroadcastsScheduleParams{ID: created.Response.ID}
		at := externalapi.Timestamp(time.Now().Add(time.Hour))

		_, refusedErr := c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Time(at))}, externalapi.BroadcastsScheduleParams{ID: params.ID, IfMatch: testhelper.ETag(int64(created.Response.Revision))})
		chosen, err := c.BroadcastsSetSegment(t.Context(), &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)},
			externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(created.Response.Revision)), ID: created.Response.ID})
		require.NoError(t, err)

		testhelper.ExternalRefusal(t, refusedErr, http.StatusBadRequest, "a draft with no audience is not scheduled")
		_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Time(at))}, externalapi.BroadcastsScheduleParams{ID: params.ID, IfMatch: testhelper.ETag(int64(chosen.Response.Revision))})
		require.NoError(t, err)
	})

	t.Run("an id is that segment", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, audienceScopes...)

		// test writes: the create over /api is the operation under test: the audience the Broadcast is created with
		created, err := testhelper.CreateEmailBroadcast(t.Context(), c, draft(externalapi.NewOptEntityId(proSegment)))

		require.NoError(t, err)
		assert.Equal(t, proSegment, created.Response.SegmentId.Value)
		assert.False(t, created.Response.SegmentId.Null)
	})
}

// Schedule answers the Recipients the Broadcast would take at that moment (ADR 0149): the figure
// the preview gives for its audience on its Channel, which leaves a suppressed Contact out.
func TestExternalScheduleAnswersTheRecipientsAtThatMoment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReachID, audienceScopes...))
	preview, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
		Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, proPlanCondition)),
		Channel:   externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelEmail),
	})
	require.NoError(t, err)
	require.EqualValues(t, 2, preview.Count, "Reach has two pro Contacts")
	require.EqualValues(t, 1, preview.Recipients.Value, "the suppressed pro Contact is matched but not reached")
	id := entityIDString(fixtures.BroadcastReachProDraftID)
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: id})
	require.NoError(t, err)

	scheduled, err := c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(read.Revision)), ID: id})

	require.NoError(t, err)
	assert.Equal(t, preview.Recipients, scheduled.Response.Recipients)
}

// A Broadcast whose audience cannot be counted at Schedule (its Segment's rule names a field that
// no longer exists) is refused with the reason and stays a draft: Schedule never arms a send its
// plan would fail.
func TestExternalScheduleRefusesAnAudienceItCannotCount(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.CrackedID, audienceScopes...))
	id := entityIDString(fixtures.BroadcastCrackedDraftID)
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: id})
	require.NoError(t, err)

	_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(read.Revision)), ID: id})
	after, getErr := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.BroadcastsGetParams{ID: id})

	require.NoError(t, getErr)
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "audience cannot be counted")
	assert.Equal(t, externalapi.BroadcastSendStateDraft, after.SendState)
}
