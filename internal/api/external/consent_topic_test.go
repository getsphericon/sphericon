package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Topic of the Workspace is a Sending source an email address opts out of, archived or not (ADR
// 0276): the consent read names it with the Topic's name, the Channel state stays may_receive, and
// repeating the opt-out records and publishes nothing new.
func TestExternalUnsubscribesCreateRecordsATopicAndRepeatingItRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	ctx := t.Context()
	input := func(id int64) *externalapi.CreateUnsubscribeInput {
		return &externalapi.CreateUnsubscribeInput{
			Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Topic(id)),
		}
	}

	first, err := c.UnsubscribesCreate(ctx, input(fixtures.TopicPromotionsID), externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.SendingSourceKindTopic, first.Response.SendingSource.Kind)
	assert.Equal(t, entityIDString(fixtures.TopicPromotionsID), first.Response.SendingSource.TopicId.Value)
	_, err = c.UnsubscribesCreate(ctx, input(fixtures.TopicPromotionsID), externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	_, err = c.UnsubscribesCreate(ctx, input(fixtures.TopicArchivedID), externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err, "an archived Topic is accepted")

	rows, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactAliceEmail)).All(ctx)
	require.NoError(t, err)
	stored := lo.Map(rows, func(r *ent.Unsubscribe, _ int) int64 { return lo.FromPtr(r.TopicID) })
	assert.ElementsMatch(t, []int64{fixtures.TopicPromotionsID, fixtures.TopicArchivedID}, stored, "the repeat wrote no row")
	published := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)
	topics := lo.Map(published, func(e *contactevents.EmailUnsubscribed, _ int) int64 { return e.TopicID })
	assert.ElementsMatch(t, []int64{fixtures.TopicPromotionsID, fixtures.TopicArchivedID}, topics, "once per Topic, each naming it")

	read := consentOf(t, c, fixtures.ContactAliceID)
	email := channelOf(t, read, externalapi.ChannelStateChannelEmail)
	assert.Equal(t, externalapi.ChannelStateMayReceive, email.State)
	named := lo.Map(read.Topics, func(topic externalapi.ConsentTopic, _ int) string { return topic.Name })
	assert.ElementsMatch(t, []string{fixtures.TopicPromotionsName, fixtures.TopicArchivedName}, named)
}

// A Topic of another Workspace, or one that does not exist, is refused, and SMS takes everything only.
func TestExternalUnsubscribesCreateRefusesATopicOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	for _, id := range []int64{fixtures.TopicGlobexID, 999999} {
		_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
			Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Topic(id)),
		}, externalapi.UnsubscribesCreateParams{})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	}
	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel:     externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS),
		Destination: "+14155550132", SendingSource: testhelper.SendingSourceIn(sendingsource.Topic(fixtures.TopicPromotionsID)),
	}, externalapi.UnsubscribesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	written, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactAliceEmail)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, written)
}
