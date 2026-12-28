package broadcasts_test

import (
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// A Broadcast belongs to an optional Topic (ADR 0276): its audience, its count and its send take
// the Topic by the one definition, and its message is sent under it.

// The scenario is BcTopic: Alice left the Topic, Bob Broadcasts and Carol everything, and Liam and
// Dan left none of them. Its drafts are in the Topic, in another, in none and in an archived one,
// and two sending Broadcasts have their recipients placed.

func newTopicDelivery(t *testing.T, broadcastID int64) *delivery {
	t.Helper()
	return newDeliveryOf(t, time.Now, fixtures.BcTopicID, broadcastID)
}

// plannedContacts are the Contacts the draft is planned for.
func plannedContacts(d *delivery) []int64 {
	d.t.Helper()
	// test writes: the plan under test: its recipient rows are what the callers read
	_, err := d.del.Plan(d.t.Context(), d.s, d.broadcastID)
	require.NoError(d.t, err)
	rows := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(d.broadcastID)).AllX(d.t.Context())
	return lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
}

func TestABroadcastOfATopicIsNotPlannedForAnAddressThatLeftItsTopicBroadcastsOrEverything(t *testing.T) {
	for name, left := range map[string]int64{
		"an address that left the topic": fixtures.ContactBcTopicAliceID, "an address that left broadcasts": fixtures.ContactBcTopicBobID, "an address that left everything": fixtures.ContactBcTopicCarolID,
	} {
		t.Run(name, func(t *testing.T) {
			d := newTopicDelivery(t, fixtures.BroadcastBcTopicDraftInTopicID)

			planned := plannedContacts(d)

			assert.NotContains(t, planned, left)
			assert.Contains(t, planned, int64(fixtures.ContactBcTopicLiamID), "an address that left nothing is planned")
		})
	}
}

func TestABroadcastOfNoTopicOrOfAnotherTopicReachesAnAddressThatLeftTheFirstTopic(t *testing.T) {
	for name, draftID := range map[string]int64{
		"no topic": fixtures.BroadcastBcTopicDraftNoTopicID, "another topic": fixtures.BroadcastBcTopicDraftOtherTopicID,
	} {
		t.Run(name, func(t *testing.T) {
			d := newTopicDelivery(t, draftID)

			assert.Contains(t, plannedContacts(d), int64(fixtures.ContactBcTopicAliceID))
		})
	}
}

func TestTheCountBeforeScheduleIsTheCountScheduleAnswersAndTakesTheTopic(t *testing.T) {
	d := newTopicDelivery(t, fixtures.BroadcastBcTopicDraftInTopicID)
	ctx := d.t.Context()
	baseline, err := d.broadcasts().Review(ctx, d.s, fixtures.BroadcastBcTopicDraftNoTopicID, broadcasts.ReviewInput{})
	require.NoError(t, err)

	review, err := d.broadcasts().Review(ctx, d.s, d.broadcastID, broadcasts.ReviewInput{})
	require.NoError(t, err)
	scheduled, err := d.broadcasts().Schedule(ctx, d.s, d.broadcastID, broadcasts.ScheduleInput{Revision: review.Revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	require.NoError(t, err)

	require.NotNil(t, review.Recipients)
	assert.Equal(t, scheduled.Recipients, *review.Recipients)
	assert.Equal(t, *baseline.Recipients-1, *review.Recipients, "Alice left the Topic: one fewer than the audience of no Topic")
}

func TestAnAddressThatLeftTheTopicAfterThePlanIsSkipped(t *testing.T) {
	d := newTopicDelivery(t, fixtures.BroadcastBcTopicSendingInTopicID)
	id := d.env.RecipientOf(d.t.Context(), d.broadcastID, fixtures.ContactBcTopicAliceID)

	// test writes: the send is the operation under test: it reads the opt-out Alice made after the plan placed her
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(d.t.Context())
	assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
	assert.Equal(t, skipreason.UnsubscribedSource, *msg.SkippedReason)
}

func TestTheMessageOfABroadcastOfATopicIsSentUnderTheTopicAndStillNamesTheBroadcast(t *testing.T) {
	d := newTopicDelivery(t, fixtures.BroadcastBcTopicSendingInTopicID)
	id := d.env.RecipientOf(d.t.Context(), d.broadcastID, fixtures.ContactBcTopicLiamID)

	// test writes: the send is the operation under test
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(d.t.Context())
	require.NotNil(t, msg.SendingSource)
	assert.Equal(t, sendingsource.KindTopic, *msg.SendingSource)
	assert.Equal(t, int64(fixtures.TopicBcTopicPromotionsID), *msg.TopicID)
	assert.Equal(t, d.broadcastID, *msg.BroadcastID, "the message still names the Broadcast")
	require.Equal(t, []string{fixtures.ContactBcTopicLiamEmail}, d.box.recipients())
	_, token, ok := strings.Cut(d.box.sent[0].ListUnsubscribeURL, "/e/u/")
	require.True(t, ok)
	link, err := messagetoken.New(d.env.Cipher, "test-secret", "http://local", time.Now).ReadUnsub(token)
	require.NoError(t, err)
	assert.Equal(t, sendingsource.Topic(fixtures.TopicBcTopicPromotionsID), link.Target().Source, "the link leaves the Topic")
	assert.Equal(t, d.broadcastID, link.Target().BroadcastID, "and names the Broadcast")
}

func TestABroadcastWithNoTopicIsSentUnderBroadcasts(t *testing.T) {
	d := newTopicDelivery(t, fixtures.BroadcastBcTopicSendingNoTopicID)
	id := d.env.RecipientOf(d.t.Context(), d.broadcastID, fixtures.ContactBcTopicLiamID)

	// test writes: the send is the operation under test
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(d.t.Context())
	assert.Equal(t, sendingsource.KindBroadcasts, *msg.SendingSource)
	assert.Nil(t, msg.TopicID)
}

func TestAnArchivedOrUnknownTopicIsNotAssignedToABroadcast(t *testing.T) {
	topicDraft := int64(fixtures.BroadcastBcTopicDraftNoTopicID)
	d := newTopicDelivery(t, topicDraft)
	ctx := d.t.Context()
	assign := func(topicID int64) error {
		// test writes: the Update under test: the Topic is the one field it changes
		_, err := d.broadcasts().UpdateOn(ctx, d.s, broadcasts.OnChannel{Channel: channels.Email, ID: topicDraft}, broadcasts.UpdateInput{
			Revision: new(testhelper.BroadcastRevisionIn(ctx, t, d.s, topicDraft)), TopicID: patch.Set(topicID),
		})
		return err
	}

	require.ErrorIs(t, assign(fixtures.TopicBcTopicArchivedID), broadcasts.ErrTopicArchived)
	require.ErrorIs(t, assign(fixtures.TopicGlobexID), broadcasts.ErrTopicNotFound)
	require.NoError(t, assign(fixtures.TopicBcTopicPromotionsID))
	assert.Equal(t, int64(fixtures.TopicBcTopicPromotionsID), *d.env.Unscoped.Broadcast.GetX(ctx, topicDraft).TopicID)
}

func TestADraftOfAnArchivedTopicCannotBeScheduledOrSent(t *testing.T) {
	d := newTopicDelivery(t, fixtures.BroadcastBcTopicDraftArchivedTopicID)
	ctx := d.t.Context()
	revision := testhelper.BroadcastRevisionIn(ctx, t, d.s, d.broadcastID)

	_, scheduleErr := d.broadcasts().Schedule(ctx, d.s, d.broadcastID, broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	_, sendErr := d.broadcasts().Send(ctx, d.s, d.broadcastID, revision)

	require.ErrorIs(t, scheduleErr, broadcasts.ErrTopicArchived)
	require.ErrorIs(t, sendErr, broadcasts.ErrTopicArchived)
}
