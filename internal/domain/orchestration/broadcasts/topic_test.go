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
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// A Broadcast belongs to an optional Topic (ADR 0276): its audience, its count and its send take
// the Topic by the one definition, and its message is sent under it.

const topicDraft = fixtures.BroadcastDraftID

// putInTopic gives the Acme draft Broadcast the Topic; 0 leaves it with none.
func putInTopic(d *delivery, topicID int64) {
	d.t.Helper()
	// test writes: the Topic the Broadcast is planned and sent under
	d.env.Unscoped.Broadcast.UpdateOneID(topicDraft).SetNillableTopicID(lo.EmptyableToPtr(topicID)).ExecX(d.t.Context())
}

// leave records Alice's opt-out of the source.
func leave(d *delivery, source sendingsource.Source) {
	d.t.Helper()
	alice := d.env.Unscoped.Contact.GetX(d.t.Context(), fixtures.ContactAliceID)
	// test writes: the opt-out is the condition under test: a plan and a send read it
	d.env.Unscoped.Unsubscribe.Create().SetWorkspaceID(fixtures.AcmeID).SetDestination(alice.Email.String()).SetContactID(alice.ID).
		SetSendingSource(source.Kind()).SetNillableAutomationID(source.AutomationRef()).SetNillableTopicID(source.TopicRef()).
		SetChannel("email").ExecX(d.t.Context())
}

// plannedContacts are the Contacts the draft is planned for.
func plannedContacts(d *delivery) []int64 {
	d.t.Helper()
	// test writes: the plan under test: its recipient rows are what the callers read
	_, err := d.del.Plan(d.t.Context(), d.s, topicDraft)
	require.NoError(d.t, err)
	rows := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(topicDraft)).AllX(d.t.Context())
	return lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
}

func TestABroadcastOfATopicIsNotPlannedForAnAddressThatLeftItsTopicBroadcastsOrEverything(t *testing.T) {
	for _, source := range []sendingsource.Source{
		sendingsource.Topic(fixtures.TopicPromotionsID), sendingsource.Broadcasts(), sendingsource.Everything(),
	} {
		t.Run(string(source.Kind()), func(t *testing.T) {
			d := newDelivery(t, time.Now)
			putInTopic(d, fixtures.TopicPromotionsID)
			leave(d, source)

			assert.NotContains(t, plannedContacts(d), int64(fixtures.ContactAliceID))
		})
	}
}

func TestABroadcastOfNoTopicOrOfAnotherTopicReachesAnAddressThatLeftTheFirstTopic(t *testing.T) {
	for name, topicID := range map[string]int64{"no topic": 0, "another topic": fixtures.TopicProductUpdatesID} {
		t.Run(name, func(t *testing.T) {
			d := newDelivery(t, time.Now)
			putInTopic(d, topicID)
			leave(d, sendingsource.Topic(fixtures.TopicPromotionsID))

			assert.Contains(t, plannedContacts(d), int64(fixtures.ContactAliceID))
		})
	}
}

func TestTheCountBeforeScheduleIsTheCountScheduleAnswersAndTakesTheTopic(t *testing.T) {
	d := newDelivery(t, time.Now)
	ctx := d.t.Context()
	baseline, err := d.broadcasts().Review(ctx, d.s, topicDraft)
	require.NoError(t, err)
	putInTopic(d, fixtures.TopicPromotionsID)
	leave(d, sendingsource.Topic(fixtures.TopicPromotionsID))

	review, err := d.broadcasts().Review(ctx, d.s, topicDraft)
	require.NoError(t, err)
	scheduled, err := d.broadcasts().Schedule(ctx, d.s, topicDraft, broadcasts.ScheduleInput{Revision: review.Revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	require.NoError(t, err)

	require.NotNil(t, review.Recipients)
	assert.Equal(t, scheduled.Recipients, *review.Recipients)
	assert.Equal(t, *baseline.Recipients-1, *review.Recipients, "Alice left the Topic: one fewer than the audience of no Topic")
}

func TestAnAddressThatLeavesTheTopicAfterThePlanIsSkipped(t *testing.T) {
	d := newDelivery(t, time.Now)
	putInTopic(d, fixtures.TopicPromotionsID)
	require.Contains(t, plannedContacts(d), int64(fixtures.ContactAliceID))
	leave(d, sendingsource.Topic(fixtures.TopicPromotionsID))
	id := d.env.RecipientOf(d.t.Context(), topicDraft, fixtures.ContactAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(d.t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, msg.DeliveryState)
	assert.Equal(t, skipreason.UnsubscribedSource, *msg.SkippedReason)
}

func TestTheMessageOfABroadcastOfATopicIsSentUnderTheTopicAndStillNamesTheBroadcast(t *testing.T) {
	d := newDelivery(t, time.Now)
	putInTopic(d, fixtures.TopicPromotionsID)
	require.Contains(t, plannedContacts(d), int64(fixtures.ContactAliceID))
	id := d.env.RecipientOf(d.t.Context(), topicDraft, fixtures.ContactAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(d.t.Context())
	require.NotNil(t, msg.SendingSource)
	assert.Equal(t, sendingsource.KindTopic, *msg.SendingSource)
	assert.Equal(t, int64(fixtures.TopicPromotionsID), *msg.TopicID)
	assert.Equal(t, int64(topicDraft), *msg.BroadcastID, "the message still names the Broadcast")
	alice := d.env.Unscoped.Contact.GetX(d.t.Context(), fixtures.ContactAliceID)
	require.Equal(t, []string{alice.Email.String()}, d.box.recipients())
	_, token, ok := strings.Cut(d.box.sent[0].ListUnsubscribeURL, "/e/u/")
	require.True(t, ok)
	link, err := messagetoken.New(d.env.Cipher, "test-secret", "http://local", time.Now).ReadUnsub(token)
	require.NoError(t, err)
	assert.Equal(t, sendingsource.Topic(fixtures.TopicPromotionsID), link.Target().Source, "the link leaves the Topic")
	assert.Equal(t, int64(topicDraft), link.Target().BroadcastID, "and names the Broadcast")
}

func TestABroadcastWithNoTopicIsSentUnderBroadcasts(t *testing.T) {
	d := newDelivery(t, time.Now)
	require.Contains(t, plannedContacts(d), int64(fixtures.ContactAliceID))
	id := d.env.RecipientOf(d.t.Context(), topicDraft, fixtures.ContactAliceID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	msg := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(id)).OnlyX(d.t.Context())
	assert.Equal(t, sendingsource.KindBroadcasts, *msg.SendingSource)
	assert.Nil(t, msg.TopicID)
}

func TestAnArchivedOrUnknownTopicIsNotAssignedToABroadcast(t *testing.T) {
	d := newDelivery(t, time.Now)
	ctx := d.t.Context()
	assign := func(topicID int64) error {
		// test writes: the Update under test: the Topic is the one field it changes
		_, err := d.broadcasts().UpdateOn(ctx, d.s, broadcasts.OnChannel{Channel: channels.Email, ID: topicDraft}, broadcasts.UpdateInput{
			Revision: new(testhelper.BroadcastRevisionIn(ctx, t, d.s, topicDraft)), TopicID: patch.Set(topicID),
		})
		return err
	}

	require.ErrorIs(t, assign(fixtures.TopicArchivedID), broadcasts.ErrTopicArchived)
	require.ErrorIs(t, assign(fixtures.TopicGlobexID), broadcasts.ErrTopicNotFound)
	require.NoError(t, assign(fixtures.TopicPromotionsID))
	assert.Equal(t, int64(fixtures.TopicPromotionsID), *d.env.Unscoped.Broadcast.GetX(ctx, topicDraft).TopicID)
}

func TestADraftOfAnArchivedTopicCannotBeScheduledOrSent(t *testing.T) {
	d := newDelivery(t, time.Now)
	ctx := d.t.Context()
	putInTopic(d, fixtures.TopicPromotionsID)
	// test writes: the Topic is archived behind the draft: a draft holds no Topic against it
	d.env.Unscoped.Topic.UpdateOneID(fixtures.TopicPromotionsID).SetArchivedAt(time.Now()).ExecX(ctx)
	revision := testhelper.BroadcastRevisionIn(ctx, t, d.s, topicDraft)

	_, scheduleErr := d.broadcasts().Schedule(ctx, d.s, topicDraft, broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	_, sendErr := d.broadcasts().Send(ctx, d.s, topicDraft, revision)

	require.ErrorIs(t, scheduleErr, broadcasts.ErrTopicArchived)
	require.ErrorIs(t, sendErr, broadcasts.ErrTopicArchived)
}
