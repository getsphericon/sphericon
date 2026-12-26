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

func scheduleBroadcast(t *testing.T, c *externalapi.Client, id externalapi.EntityID) {
	t.Helper()
	// A Schedule names the revision it was made on (ADR 0119), so the client reads the Broadcast first.
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)
	// test writes: scheduling through /api is the operation under test: the callers assert the version the schedule pins and the one a reschedule pins
	_, err = c.EmailBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(read.Revision)), BroadcastID: id})
	require.NoError(t, err)
}

func setSegmentCondition(t *testing.T, c *externalapi.Client, id externalapi.EntityID, def string) {
	t.Helper()
	// An edit names the revision it was made on (ADR 0119), so the client reads the Segment first.
	seg, err := c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{SegmentID: id})
	require.NoError(t, err)
	// test writes: the Segment update through /api is the operation under test: the callers assert that a scheduled Broadcast keeps the version pinned at schedule and a reschedule pins the new one
	_, err = c.SegmentsUpdate(t.Context(), &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))},
		externalapi.SegmentsUpdateParams{SegmentID: id, IfMatch: testhelper.ETag(int64(seg.Response.Revision))})
	require.NoError(t, err)
}

// assertPinnedVersion checks the Segment version the Broadcast answers it pinned.
func assertPinnedVersion(t *testing.T, c *externalapi.Client, id externalapi.EntityID, want int64) {
	t.Helper()
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)
	got, ok := read.SegmentVersion.Get()
	require.True(t, ok, "an armed Broadcast names the version it pinned")
	assert.Equal(t, want, int64(got))
}

// moveToPro puts the Contact on the pro plan.
func moveToPro(t *testing.T, c *externalapi.Client, contactID int64) {
	t.Helper()
	// An edit names the revision it was made on (ADR 0119), so the client reads the Contact first.
	read, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ContactID: entityIDString(contactID)})
	require.NoError(t, err)
	// test writes: the Contact update through /api is the operation under test: the caller asserts that the schedule's pinned version, not the Contact's new plan, picks who gets the send
	_, err = c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"pro"`)}),
	}, externalapi.ContactsUpdateParams{ContactID: entityIDString(contactID), IfMatch: read.ETag})
	require.NoError(t, err)
}

// A scheduled Broadcast keeps the Segment version it pinned when it was scheduled (ADR 0316): a
// token that can edit the Segment cannot change who receives it, while a Contact who comes to
// match the pinned version after scheduling (Carol, on no plan until then) still does.
func TestExternalScheduledBroadcastSendsToTheSegmentVersionPinnedAtSchedule(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := entityIDString(fixtures.BroadcastProSegmentID)

	scheduleBroadcast(t, c, id)
	setSegmentCondition(t, c, proSegment, freePlanCondition)
	moveToPro(t, c, fixtures.ContactCarolID)
	env.DeliverQueuedBroadcasts(t)
	assertPinnedVersion(t, c, id, 1)

	got := recipientEmails(t, env, fixtures.BroadcastProSegmentID)
	assert.Contains(t, got, fixtures.ContactCarolEmail, "a Contact who matched after scheduling receives it")
	assert.Contains(t, got, fixtures.ContactLiamEmail, "a pro Contact receives it")
	assert.NotContains(t, got, fixtures.ContactNoahEmail, "a free Contact, who matches only the edited Segment, does not")
}

// A Tag named only in the Segment version a scheduled Broadcast pinned is in Definition use by that
// Broadcast, while its Segment of origin, whose latest version names no Tag, is free to archive
// (ADR 0316). Once the Broadcast is unscheduled nothing pins the version, and the Tag can go.
func TestExternalTagNamedInAScheduledBroadcastsPinnedVersionIsInDefinitionUse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeSegmentsWrite)

	err := c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: entityIDString(fixtures.TagRenewalDueID)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	users := lo.Map(refused.UsedBy, func(u externalapi.UsedBy, _ int) string { return string(u.Kind) + ":" + u.Name })
	assert.Equal(t, []string{string(externalapi.UsedByKindBroadcast) + ":" + fixtures.BroadcastScheduledRenewalName}, users)

	_, err = c.SegmentsArchive(t.Context(), externalapi.SegmentsArchiveParams{SegmentID: entityIDString(fixtures.SegmentRenewalAudienceID)})
	require.NoError(t, err)
}

// The Tag is released once the Broadcast that pinned the version names it no more: unscheduling
// drops the pin, and the Segment's latest version names no Tag (ADR 0316).
func TestExternalTagIsReleasedWhenTheBroadcastThatPinnedItsVersionIsUnscheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)

	// test writes: unscheduling over /api is the operation under test: it drops the pin that held the Tag
	_, err := c.EmailBroadcastsUnschedule(t.Context(), externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: entityIDString(fixtures.BroadcastScheduledRenewalID)})
	require.NoError(t, err)

	// test writes: the Tag delete over /api is the operation under test: nothing pins the version that named it
	require.NoError(t, c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: entityIDString(fixtures.TagRenewalDueID)}))
}

// An archived Segment takes no part in new work (ADR 0049): a Broadcast unscheduled after its
// Segment was archived cannot be scheduled again.
func TestExternalBroadcastOfAnArchivedSegmentIsNotScheduledAgain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := entityIDString(fixtures.BroadcastScheduledRenewalID)

	_, err := c.SegmentsArchive(t.Context(), externalapi.SegmentsArchiveParams{SegmentID: entityIDString(fixtures.SegmentRenewalAudienceID)})
	require.NoError(t, err)
	_, err = c.EmailBroadcastsUnschedule(t.Context(), externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: id})
	require.NoError(t, err)

	_, err = c.EmailBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id))))), BroadcastID: id})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// Scheduling a scheduled Broadcast again adopts the Segment's latest version (ADR 0316, story 13):
// the answer names the new version and the send reaches that version's Contacts.
func TestExternalSchedulingAScheduledBroadcastAgainPinsTheSegmentsLatestVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := entityIDString(fixtures.BroadcastProSegmentID)

	scheduleBroadcast(t, c, id)
	setSegmentCondition(t, c, proSegment, freePlanCondition)
	assertPinnedVersion(t, c, id, 1)
	scheduleBroadcast(t, c, id)
	env.DeliverQueuedBroadcasts(t)

	assertPinnedVersion(t, c, id, 2)
	got := recipientEmails(t, env, fixtures.BroadcastProSegmentID)
	assert.Contains(t, got, fixtures.ContactNoahEmail, "a free Contact matches the version pinned by the second schedule")
	assert.NotContains(t, got, fixtures.ContactLiamEmail, "a pro Contact matches only the version the Broadcast left")
}

// Unscheduling drops the pin, and scheduling again pins the Segment's then latest version.
func TestExternalRescheduledBroadcastPinsTheSegmentsLatestVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := entityIDString(fixtures.BroadcastProSegmentID)

	scheduleBroadcast(t, c, id)
	setSegmentCondition(t, c, proSegment, freePlanCondition)
	_, err := c.EmailBroadcastsUnschedule(t.Context(), externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: id})
	require.NoError(t, err)

	scheduleBroadcast(t, c, id)
	setSegmentCondition(t, c, proSegment, proPlanCondition)
	env.DeliverQueuedBroadcasts(t)
	assertPinnedVersion(t, c, id, 2)

	got := recipientEmails(t, env, fixtures.BroadcastProSegmentID)
	assert.Contains(t, got, fixtures.ContactNoahEmail, "a free Contact matches the version pinned at the second schedule")
	assert.NotContains(t, got, fixtures.ContactLiamEmail, "a pro Contact matches only the Segment's later edit")
}

// A draft follows its Segment's latest version (ADR 0316): the review counts the Recipients on the
// Condition the Segment has now, and Schedule pins that version, whose count it answers.
func TestExternalDraftsReviewCountFollowsTheSegmentsLatestVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	id := int64(fixtures.BroadcastProSegmentID)

	pro := reviewOfAcme(t, env, id).Recipients
	setSegmentCondition(t, c, proSegment, freePlanCondition)
	free := reviewOfAcme(t, env, id).Recipients

	require.True(t, pro.Set)
	require.True(t, free.Set)
	assert.NotEqual(t, pro.Value, free.Value, "the pro and free plans hold different Contacts")
	assertNoPin(t, c, entityIDString(id))
}

// assertNoPin checks that the Broadcast answers it pinned no Segment version.
func assertNoPin(t *testing.T, c *externalapi.Client, id externalapi.EntityID) {
	t.Helper()
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)
	assert.True(t, read.SegmentVersion.IsNull(), "a draft follows the latest version")
}

// A Tag named only by the Segment version a scheduled Broadcast pinned cannot be deleted; once the
// Broadcast is sent nothing can act on that version, and the Tag goes, as the Segment's latest
// version, edited meanwhile, names none (ADR 0316).
func TestExternalTagOfAPinnedVersionIsReleasedOnceTheBroadcastIsSent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	tagged := `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"unused","operator":"has"}]}`
	// test writes: the Segment and Broadcast creates over /api are the setup of the scenario: a Segment naming the Tag and a Broadcast to it
	seg, err := c.SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{
		Name:      "Unused tag holders",
		Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, tagged),
	}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	// test writes: the Broadcast create over /api is the setup of the scenario, as the Segment's above.
	created, err := testhelper.CreateEmailBroadcast(t.Context(), c, &externalapi.CreateEmailBroadcastInput{
		Name:      "Unused tag news",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("News")}),
		SegmentID: externalapi.NewOptEntityID(seg.Response.ID),
	})
	require.NoError(t, err)
	scheduleBroadcast(t, c, created.Response.ID)
	setSegmentCondition(t, c, seg.Response.ID, `{"kind":"group","combinator":"and","entries":[]}`)
	deleteTag := func() error {
		return c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: entityIDString(fixtures.TagUnusedID)})
	}

	testhelper.ExternalRefusal(t, deleteTag(), http.StatusConflict)
	env.DeliverQueuedBroadcasts(t)

	require.NoError(t, deleteTag(), "a sent Broadcast pins nothing that can still act")
}

// A create names a Broadcast's Segment or leaves its audience to be chosen later (ADR 0202): left
// out, the draft names no Segment and Schedule refuses it until a change of its Segment chooses one.
// All contacts is a Segment like any other.
func TestExternalBroadcastCreateNamesItsAudience(t *testing.T) {
	draft := func(segment externalapi.OptEntityID) *externalapi.CreateEmailBroadcastInput {
		return &externalapi.CreateEmailBroadcastInput{
			Name:      "Spring news",
			Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Spring")}),
			SegmentID: segment,
		}
	}

	t.Run("left out is chosen later", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, audienceScopes...)
		// test writes: the create over /api is the operation under test: the audience the Broadcast is created with
		created, err := testhelper.CreateEmailBroadcast(t.Context(), c, draft(externalapi.OptEntityID{}))
		require.NoError(t, err)
		require.True(t, created.Response.SegmentID.IsNull())
		params := externalapi.EmailBroadcastsScheduleParams{BroadcastID: created.Response.ID}
		at := externalapi.Timestamp(time.Now().Add(time.Hour))

		_, refusedErr := c.EmailBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Time(at))}, externalapi.EmailBroadcastsScheduleParams{BroadcastID: params.BroadcastID, IfMatch: testhelper.ETag(int64(created.Response.Revision))})
		chosen, err := c.EmailBroadcastsSetSegment(t.Context(), &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)},
			externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(created.Response.Revision)), BroadcastID: created.Response.ID})
		require.NoError(t, err)

		testhelper.ExternalRefusal(t, refusedErr, http.StatusBadRequest, "a draft with no audience is not scheduled")
		_, err = c.EmailBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Time(at))}, externalapi.EmailBroadcastsScheduleParams{BroadcastID: params.BroadcastID, IfMatch: testhelper.ETag(int64(chosen.Response.Revision))})
		require.NoError(t, err)
	})

	t.Run("an id is that segment", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, audienceScopes...)

		// test writes: the create over /api is the operation under test: the audience the Broadcast is created with
		created, err := testhelper.CreateEmailBroadcast(t.Context(), c, draft(externalapi.NewOptEntityID(proSegment)))

		require.NoError(t, err)
		assert.Equal(t, proSegment, created.Response.SegmentID.Value)
		assert.False(t, created.Response.SegmentID.Null)
	})
}

// A Broadcast's Segment is a value that can be absent (ADR 0330): GET reads it, PUT sets it and
// DELETE leaves the audience to be chosen again, which Schedule refuses.
func TestExternalBroadcastSegmentCanBeReadSetAndCleared(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	// test writes: the create over /api is the operation under test: the audience the Broadcast is created with
	created, err := testhelper.CreateEmailBroadcast(t.Context(), c, &externalapi.CreateEmailBroadcastInput{
		Name:      "Spring news",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Subject: externalapi.NewOptString("Spring")}),
		SegmentID: externalapi.NewOptEntityID(proSegment),
	})
	require.NoError(t, err)

	read, err := c.EmailBroadcastsGetSegment(t.Context(), externalapi.EmailBroadcastsGetSegmentParams{BroadcastID: created.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, proSegment, read.Response.Segment.Value.ID)

	// test writes: clearing over /api is the operation under test
	require.NoError(t, c.EmailBroadcastsDeleteSegment(t.Context(), externalapi.EmailBroadcastsDeleteSegmentParams{
		IfMatch: testhelper.ETag(int64(read.Response.Revision)), BroadcastID: created.Response.ID,
	}))

	cleared, err := c.EmailBroadcastsGetSegment(t.Context(), externalapi.EmailBroadcastsGetSegmentParams{BroadcastID: created.Response.ID})
	require.NoError(t, err)
	assert.True(t, cleared.Response.Segment.Null)

	staleErr := c.EmailBroadcastsDeleteSegment(t.Context(), externalapi.EmailBroadcastsDeleteSegmentParams{
		IfMatch: testhelper.ETag(int64(read.Response.Revision)), BroadcastID: created.Response.ID,
	})
	testhelper.ExternalRefusal(t, staleErr, http.StatusPreconditionFailed, "a clear on a stale Revision is refused")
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
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)

	scheduled, err := c.EmailBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(read.Revision)), BroadcastID: id})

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
	read, err := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)

	_, err = c.EmailBroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(read.Revision)), BroadcastID: id})
	after, getErr := testhelper.GetEmailBroadcast(t.Context(), c, externalapi.EmailBroadcastsGetParams{BroadcastID: id})

	require.NoError(t, getErr)
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "audience cannot be counted")
	assert.Equal(t, externalapi.BroadcastSendStateDraft, after.SendState)
}
