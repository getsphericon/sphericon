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
	rows, err := env.DB.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(broadcastID)).
		WithContact().
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) string { return lo.FromPtr(r.Edges.Contact.Email) })
}

func scheduleBroadcast(t *testing.T, c *externalapi.Client, id externalapi.EntityId) {
	t.Helper()
	// A Schedule names the revision it was made on (ADR 0119), so the client reads the Broadcast first.
	read, err := c.BroadcastsGet(t.Context(), externalapi.BroadcastsGetParams{ID: id})
	require.NoError(t, err)
	_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Revision: read.Revision, ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{ID: id})
	require.NoError(t, err)
}

func setSegmentCondition(t *testing.T, c *externalapi.Client, id externalapi.EntityId, def string) {
	t.Helper()
	// An edit names the revision it was made on (ADR 0119), so the client reads the Segment first.
	seg, err := c.SegmentsGet(t.Context(), externalapi.SegmentsGetParams{ID: id})
	require.NoError(t, err)
	_, err = c.SegmentsUpdate(t.Context(), &externalapi.UpdateSegmentInput{Revision: seg.Revision, Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, def))},
		externalapi.SegmentsUpdateParams{ID: id})
	require.NoError(t, err)
}

// moveToPro puts the Contact on the pro plan.
func moveToPro(t *testing.T, c *externalapi.Client, contactID int64) {
	t.Helper()
	// An edit names the revision it was made on (ADR 0119), so the client reads the Contact first.
	read, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ID: externalapi.EntityId(contactID)})
	require.NoError(t, err)
	_, err = c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{Revision: read.Revision,
		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{"plan": jx.Raw(`"pro"`)}),
	}, externalapi.ContactsUpdateParams{ID: externalapi.EntityId(contactID)})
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

	_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(t.Context(), t, int64(id))), ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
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

// A Broadcast's audience is always named (ADR 0149): a create that leaves segmentId out is refused
// and stores nothing, null is all contacts chosen as such, and an id is that Segment.
func TestExternalBroadcastCreateNamesItsAudience(t *testing.T) {
	draft := func(segment externalapi.NilEntityId) *externalapi.CreateBroadcastInput {
		return &externalapi.CreateBroadcastInput{
			Name:      "Spring news",
			Content:   testhelper.ExternalEmail(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Spring")}),
			SegmentId: segment,
		}
	}

	t.Run("left out is refused", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, audienceScopes...)
		unnamed := env.ExternalVia(t, env.ScopedBearer(t, audienceScopes...), testhelper.EditBody(func(body map[string]any) {
			delete(body, "segmentId")
		}))
		before, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})
		require.NoError(t, err)

		_, err = unnamed.BroadcastsCreate(t.Context(), draft(externalapi.NilEntityId{Null: true}))

		after, listErr := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})
		require.NoError(t, listErr)
		refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		detail := refused.Detail.Or("")
		assert.Contains(t, detail, "segmentId (field required)", "the refusal names the missing audience")
		assert.Equal(t, before.TotalItems, after.TotalItems, "a refused create stores nothing")
	})

	t.Run("null is all contacts", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, audienceScopes...)

		created, err := c.BroadcastsCreate(t.Context(), draft(externalapi.NilEntityId{Null: true}))

		require.NoError(t, err)
		_, named := created.SegmentId.Get()
		assert.False(t, named, "null targets all contacts: no Segment")
	})

	t.Run("an id is that segment", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, audienceScopes...)

		created, err := c.BroadcastsCreate(t.Context(), draft(externalapi.NewNilEntityId(proSegment)))

		require.NoError(t, err)
		assert.Equal(t, proSegment, created.SegmentId.Value)
		assert.False(t, created.SegmentId.Null)
	})
}

// Schedule answers the Recipients the Broadcast would take at that moment (ADR 0149): the figure
// the preview gives for its audience on its Channel, which leaves a suppressed Contact out.
func TestExternalScheduleAnswersTheRecipientsAtThatMoment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	env.SuppressDestination(t.Context(), fixtures.ContactLiamEmail)
	preview, err := c.SegmentsPreview(t.Context(), &externalapi.PreviewSegmentInput{
		Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, proPlanCondition)),
		Channel:   externalapi.NewOptBroadcastChannel(externalapi.BroadcastChannelEmail),
	})
	require.NoError(t, err)
	require.Less(t, preview.Recipients.Value, preview.Count, "the suppressed pro Contact is matched but not reached")
	id := entityIDString(fixtures.BroadcastProSegmentID)
	read, err := c.BroadcastsGet(t.Context(), externalapi.BroadcastsGetParams{ID: id})
	require.NoError(t, err)

	scheduled, err := c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Revision: read.Revision, ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{ID: id})

	require.NoError(t, err)
	assert.Equal(t, preview.Recipients, scheduled.Recipients)
}

// A Broadcast whose audience cannot be counted at Schedule (its Segment's rule names a field that
// no longer exists) is refused with the reason and stays a draft: Schedule never arms a send its
// plan would fail.
func TestExternalScheduleRefusesAnAudienceItCannotCount(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, audienceScopes...)
	broken := `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`
	brokenCondition := testhelper.SegmentCondition(t, broken)
	err := env.DB.Segment.UpdateOneID(fixtures.SegmentProPlanID).SetCondition(brokenCondition).Exec(t.Context())
	require.NoError(t, err)
	id := entityIDString(fixtures.BroadcastProSegmentID)
	read, err := c.BroadcastsGet(t.Context(), externalapi.BroadcastsGetParams{ID: id})
	require.NoError(t, err)

	_, err = c.BroadcastsSchedule(t.Context(), &externalapi.ScheduleBroadcastInput{Revision: read.Revision, ScheduledAt: externalapi.Timestamp(time.Now().Add(time.Hour))},
		externalapi.BroadcastsScheduleParams{ID: id})
	after, getErr := c.BroadcastsGet(t.Context(), externalapi.BroadcastsGetParams{ID: id})

	require.NoError(t, getErr)
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity, "audience cannot be counted")
	assert.Equal(t, externalapi.BroadcastStatusDraft, after.Status)
}
