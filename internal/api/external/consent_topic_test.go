package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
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
// 0276), and email.unsubscribed names it.
func TestExternalUnsubscribesCreateRecordsATopic(t *testing.T) {
	for name, id := range map[string]int64{"kept": fixtures.TopicPromotionsID, "archived": fixtures.TopicArchivedID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			created, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
				Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Topic(id)),
			}, externalapi.UnsubscribesCreateParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.SendingSourceKindTopic, created.Response.SendingSource.Kind)
			assert.Equal(t, entityIDString(id), created.Response.SendingSource.TopicID.Value)
			row, err := scoped.New(env.DB, fixtures.AcmeID).Unsubscribe().Get(t.Context(), testhelper.Key(created.Response.ID))
			require.NoError(t, err)
			assert.Equal(t, id, lo.FromPtr(row.TopicID))
			published := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)
			topics := lo.Map(published, func(e *contactevents.EmailUnsubscribed, _ int) int64 { return e.TopicID })
			assert.Equal(t, []int64{id}, topics)
		})
	}
}

// Repeating the opt-out of a Topic records and publishes nothing new.
func TestExternalUnsubscribesCreateRepeatedForATopicRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination:   fixtures.ContactOptlineTopicLeftEmail,
		SendingSource: testhelper.SendingSourceIn(sendingsource.Topic(fixtures.TopicOptlineOffersID)),
	}, externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	rows, err := scoped.New(env.DB, fixtures.OptlineID).Unsubscribe().Query().
		Where(unsubscribe.DestinationEQ(fixtures.ContactOptlineTopicLeftEmail)).All(t.Context())
	require.NoError(t, err)
	left := lo.Map(rows, func(r *ent.Unsubscribe, _ int) int64 { return lo.FromPtr(r.TopicID) })
	assert.ElementsMatch(t, []int64{fixtures.TopicOptlineOffersID, fixtures.TopicOptlineArchivedID}, left)
	published := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	assert.Empty(t, published)
}

// The consent read names each Topic left, and the Channel state stays may_receive.
func TestExternalTheConsentReadNamesTheTopicsLeft(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineTopicLeftID)})

	require.NoError(t, err)
	email := channelOf(t, read, externalapi.ChannelStateChannelEmail)
	assert.Equal(t, externalapi.ChannelStateMayReceive, email.State)
	named := lo.Map(read.Topics, func(topic externalapi.ConsentTopic, _ int) string { return topic.Name })
	assert.ElementsMatch(t, []string{fixtures.TopicOptlineOffersName, fixtures.TopicOptlineArchivedName}, named)
}

// A Topic of another Workspace or one that does not exist is refused, and SMS takes everything only.
func TestExternalUnsubscribesCreateRefusesATopic(t *testing.T) {
	topicOf := func(id int64) externalapi.OptSendingSourceInput {
		return testhelper.SendingSourceIn(sendingsource.Topic(id))
	}
	for name, form := range map[string]*externalapi.CreateUnsubscribeInput{
		"of another Workspace": {Destination: fixtures.ContactAliceEmail, SendingSource: topicOf(fixtures.TopicGlobexID)},
		"that does not exist":  {Destination: fixtures.ContactAliceEmail, SendingSource: topicOf(999999)},
		"on sms": {
			Channel:     externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS),
			Destination: "+14155550132", SendingSource: topicOf(fixtures.TopicPromotionsID),
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			_, err := c.UnsubscribesCreate(t.Context(), form, externalapi.UnsubscribesCreateParams{})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			written := standingOptOuts(t, env, fixtures.AcmeID, form.Destination)
			assert.Empty(t, written)
		})
	}
}
