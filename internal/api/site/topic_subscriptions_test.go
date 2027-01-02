package site_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

// topicShown is what the list of topics is compared by.
type topicShown struct {
	id                     string
	state                  siteapi.TopicSubscriptionState
	canActivate, canRemove bool
}

func topicsShown(topics []siteapi.SiteTopicSubscription) []topicShown {
	return lo.Map(topics, func(topic siteapi.SiteTopicSubscription, _ int) topicShown {
		return topicShown{id: topic.ID, state: topic.State, canActivate: topic.CanActivate, canRemove: topic.CanRemove}
	})
}

// The account has no access to private tickets, so that topic is never offered to turn on.
func TestSiteTopicSubscriptionsList(t *testing.T) {
	const inactive, active, failed = siteapi.TopicSubscriptionStateInactive, siteapi.TopicSubscriptionStateActive, siteapi.TopicSubscriptionStateFailed
	for name, tt := range map[string]struct {
		connectionID int64
		want         []topicShown
	}{
		"none subscribed and no secret entered": {fixtures.ConnectionTopicDeskFreshID, []topicShown{
			{"closed", inactive, true, false}, {"resolved", inactive, true, false}, {"private", inactive, false, false},
		}},
		"two in effect": {fixtures.ConnectionTopicDeskConfirmedID, []topicShown{
			{"closed", active, true, true}, {"resolved", active, true, true}, {"private", inactive, false, false},
		}},
		"one whose change got no answer": {fixtures.ConnectionTopicDeskFailedID, []topicShown{
			{"closed", failed, true, true}, {"resolved", inactive, true, false}, {"private", inactive, false, false},
		}},
		"of a paused Connection": {fixtures.ConnectionTopicDeskPausedID, []topicShown{
			{"closed", active, false, true}, {"resolved", inactive, false, false}, {"private", inactive, false, false},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := setupTopicDesk(t, newTopicDesk())
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(tt.connectionID)}

			topics, err := ivy.SiteConnectionsListTopicSubscriptions(t.Context(), params)

			require.NoError(t, err)
			shown := topicsShown(topics)
			assert.Equal(t, tt.want, shown)
		})
	}
}

// With no secret entered the service makes one, which verifies its deliveries.
func TestSiteTopicSubscriptionKeepsTheSecretTheServiceMade(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			desk := newTopicDesk()
			env := testhelper.SetupAtFixturesNow(t, topicDeskExecution(t, desk, mode))
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := closedTopicOf(fixtures.ConnectionTopicDeskFreshID)
			form := fakeTopicSubscriptionForm(gofakeit.New(1))
			form.Parameters["queue"] = "general"

			// test writes: subscribing is the operation under test.
			subscribed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, subscribed.State)
			assert.True(t, subscribed.Active)
			assert.Equal(t, siteapi.TopicParameters{"queue": "general"}, subscribed.Parameters)
			stored := storedTopic(t, env, fixtures.ConnectionTopicDeskFreshID, "closed")
			secret := topicSecretOf(t, env, stored)
			assert.Equal(t, "desk-made-secret-1", secret)
			registered := desk.Subscription("ticket-closed")
			assert.Equal(t, stored.CallbackURL, registered.GetUrl())
		})
	}
}

func topicDeskExecution(t *testing.T, desk *topicDesk, mode string) testhelper.Option {
	t.Helper()
	if mode == "remote" {
		return testhelper.ConfiguredProviderExecution(t, desk.Provider())
	}
	return testhelper.WithEmbeddedProvider(desk.Provider())
}

func TestSiteTopicSubscriptionSignsWithTheSecretAMemberEntered(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskSignedID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))

	// test writes: subscribing is the operation under test.
	_, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	registered := desk.Subscription("ticket-closed")
	assert.Equal(t, map[string]string{"secret": "entered-secret"}, registered.GetVerificationSettings())
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskSignedID, "closed")
	assert.Equal(t, topicstate.Active, stored.SubscriptionState)
}

// The webhook can exist although a later step of its registration failed, so its secret is kept.
func TestSiteTopicSubscriptionKeepsASecretMadeBesideAnIssue(t *testing.T) {
	desk := newTopicDesk()
	desk.issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskFreshID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))

	// test writes: subscribing is the operation under test.
	subscribed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateFailed, subscribed.State)
	assert.Equal(t, siteapi.ConnectionCheckIssueSetupRequired, subscribed.Issue.Value)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskFreshID, "closed")
	secret := topicSecretOf(t, env, stored)
	assert.Equal(t, "desk-made-secret-1", secret)
}

// The app makes the secret before the service is told of the address, so a lost answer loses none.
func TestSiteTopicSubscriptionKeepsTheAddressSecretOfALostAnswer(t *testing.T) {
	desk := newTopicDesk()
	desk.takesAddressSecret = true
	desk.LoseNextSubscriptionResponse()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskFreshID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))

	// test writes: subscribing is the operation under test.
	subscribed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateFailed, subscribed.State)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskFreshID, "closed")
	secret := topicSecretOf(t, env, stored)
	assert.NotEmpty(t, secret)
	registered := desk.Subscription("ticket-closed")
	assert.Equal(t, map[string]string{"secret": secret}, registered.GetVerificationSettings())
}

// The secret stays as long as the address, whoever made it.
func TestSiteAChangedTopicSubscriptionKeepsItsAddressAndSecret(t *testing.T) {
	for name, takesAddressSecret := range map[string]bool{"made by the service": false, "made by the app": true} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			desk.takesAddressSecret = takesAddressSecret
			env := setupTopicDesk(t, desk)
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := closedTopicOf(fixtures.ConnectionTopicDeskConfirmedID)
			form := fakeTopicSubscriptionForm(gofakeit.New(1))
			form.Parameters["queue"] = "priority"

			// test writes: the change of the subscription is the operation under test.
			changed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, changed.State)
			assert.Equal(t, siteapi.TopicParameters{"queue": "priority"}, changed.Parameters)
			registered := desk.Subscription("ticket-closed")
			assert.Equal(t, topicDeskAddress+"topic-desk-confirmed-closed", registered.GetUrl())
			assert.Equal(t, map[string]string{"secret": topicDeskSecret}, registered.GetVerificationSettings())
			stored := storedTopic(t, env, fixtures.ConnectionTopicDeskConfirmedID, "closed")
			assert.Equal(t, topicstate.Active, stored.SubscriptionState)
			assert.Equal(t, "topic-desk-confirmed-closed", stored.CallbackKey)
		})
	}
}

// The service may or may not have done a change it did not answer, so every set of parameters asked for
// since the last confirmed change is told to it.
func TestSiteTopicSubscriptionTellsTheParametersAskedForBefore(t *testing.T) {
	for name, tt := range map[string]struct {
		connectionID int64
		queue        string
		told         []string
	}{
		"after a confirmed change":         {fixtures.ConnectionTopicDeskConfirmedID, "priority", []string{"general"}},
		"after a change with no answer":    {fixtures.ConnectionTopicDeskFailedID, "general", []string{"general", "priority"}},
		"the same again after no answer":   {fixtures.ConnectionTopicDeskFailedID, "priority", []string{"general", "priority"}},
		"for the first time there is none": {fixtures.ConnectionTopicDeskFreshID, "general", []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			env := setupTopicDesk(t, desk)
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := closedTopicOf(tt.connectionID)
			form := fakeTopicSubscriptionForm(gofakeit.New(1))
			form.Parameters["queue"] = tt.queue

			// test writes: the change of the subscription is the operation under test.
			changed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, changed.State)
			told := desk.toldQueues()
			assert.Equal(t, [][]string{tt.told}, told)
			stored := storedTopic(t, env, tt.connectionID, "closed")
			assert.Equal(t, []map[string]string{{"queue": tt.queue}}, stored.AskedParameters, "a success starts the list anew")
		})
	}
}

// A change with no answer is applied again soon, and no sooner than the service asks for. The other
// subscriptions of the Connection stay as they are.
func TestSiteAFailedTopicSubscriptionChangeWaitsForItsRetry(t *testing.T) {
	for name, tt := range map[string]struct {
		script func(desk *topicDesk)
		issue  siteapi.ConnectionCheckIssue
		wait   time.Duration
	}{
		"the answer is lost": {
			func(desk *topicDesk) { desk.LoseNextSubscriptionResponse() },
			siteapi.ConnectionCheckIssueTemporarilyUnavailable, 15 * time.Minute,
		},
		"the service throttles for an hour": {
			func(desk *topicDesk) {
				desk.issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(time.Hour)}
			},
			siteapi.ConnectionCheckIssueTemporarilyUnavailable, time.Hour,
		},
		"the service refuses": {
			func(desk *topicDesk) { desk.issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED} },
			siteapi.ConnectionCheckIssuePermissionDenied, 6 * time.Hour,
		},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			tt.script(desk)
			env := setupTopicDesk(t, desk)
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := closedTopicOf(fixtures.ConnectionTopicDeskConfirmedID)
			form := fakeTopicSubscriptionForm(gofakeit.New(1))
			form.Parameters["queue"] = "priority"

			// test writes: the change of the subscription is the operation under test.
			changed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateFailed, changed.State)
			assert.True(t, changed.Active)
			assert.Equal(t, tt.issue, changed.Issue.Value)
			stored := storedTopic(t, env, fixtures.ConnectionTopicDeskConfirmedID, "closed")
			assert.WithinDuration(t, env.FixturesNow().Add(tt.wait), *stored.ReapplyAt, time.Second)
			other := storedTopic(t, env, fixtures.ConnectionTopicDeskConfirmedID, "resolved")
			assert.Equal(t, topicstate.Active, other.SubscriptionState)
			assert.Empty(t, other.Issue)
		})
	}
}

// A process that stopped while the desk was asked leaves the change unanswered: asking for what the
// subscription already holds changes nothing.
func TestSiteAskingForTheSameTopicSubscriptionAsksTheServiceNothing(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskReappliedID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))
	form.Parameters["queue"] = "general"

	// test writes: the change of the subscription is the operation under test.
	kept, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, kept.State)
	assert.Empty(t, desk.asked)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskReappliedID, "closed")
	assert.Equal(t, topicstate.Active, stored.SubscriptionState)
}

func TestSiteTopicSubscriptionIsRemovedAtTheService(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskConfirmedID)
	form := &siteapi.SiteTopicSubscriptionChange{Active: false, Parameters: siteapi.TopicParameters{}}

	// test writes: switching the topic off is the operation under test.
	removed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateInactive, removed.State)
	assert.False(t, removed.Active)
	wanted := lo.Map(desk.asked, func(req *v1.TopicSubscriptionRequest, _ int) bool { return req.GetActive() })
	assert.Equal(t, []bool{false}, wanted, "the service is asked once, to end it")
	left, err := env.Unscoped.ConnectionTopicSubscription.Query().
		Where(connectiontopicsubscription.ConnectionID(fixtures.ConnectionTopicDeskConfirmedID)).All(t.Context())
	require.NoError(t, err)
	states := lo.SliceToMap(left, func(row *ent.ConnectionTopicSubscription) (string, topicstate.State) {
		return row.TopicID, row.SubscriptionState
	})
	assert.Equal(t, map[string]topicstate.State{"resolved": topicstate.Active}, states)
}

// The removal may not have reached the service, so the address stays until one is confirmed.
func TestSiteTopicSubscriptionWhoseRemovalGotNoAnswerStaysFailed(t *testing.T) {
	desk := newTopicDesk()
	desk.LoseNextSubscriptionResponse()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskConfirmedID)
	form := &siteapi.SiteTopicSubscriptionChange{Active: false, Parameters: siteapi.TopicParameters{}}

	// test writes: switching the topic off is the operation under test.
	left, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateFailed, left.State)
	assert.True(t, left.Active)
	assert.False(t, left.DesiredActive)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskConfirmedID, "closed")
	assert.Equal(t, topicstate.Failed, stored.SubscriptionState)
	assert.True(t, stored.Active)
	assert.False(t, stored.DesiredActive)
}

func TestSiteTopicSubscriptionRefusals(t *testing.T) {
	for name, tt := range map[string]struct {
		email  string
		topic  string
		status int
	}{
		"a Member who does not manage integrations":  {fixtures.TopicDeskMemberEmail, "closed", http.StatusForbidden},
		"a topic the account has no access to":       {fixtures.TopicDeskOwnerEmail, "private", http.StatusBadRequest},
		"the Connection of a Workspace of no Member": {fixtures.OwnerJaneEmail, "closed", http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			env := setupTopicDesk(t, desk)
			actor := env.SiteActor(t, tt.email)
			params := closedTopicOf(fixtures.ConnectionTopicDeskFreshID)
			params.TopicID = tt.topic
			form := fakeTopicSubscriptionForm(gofakeit.New(1))
			form.Parameters = topicParameters(tt.topic)

			// test writes: the refused change is the operation under test.
			_, err := actor.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tt.status)
			assert.Empty(t, desk.asked)
			saved, err := env.Unscoped.ConnectionTopicSubscription.Query().
				Where(connectiontopicsubscription.ConnectionID(fixtures.ConnectionTopicDeskFreshID)).All(t.Context())
			require.NoError(t, err)
			assert.Empty(t, saved)
		})
	}
}

// topicParameters are the parameters topic asks for: only a closed ticket has a queue.
func topicParameters(topic string) siteapi.TopicParameters {
	if topic == "closed" {
		return siteapi.TopicParameters{"queue": "general"}
	}
	return siteapi.TopicParameters{}
}

func TestSiteATopicIsUnsupportedOnAnInstanceWithoutHTTPS(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			desk := newTopicDesk()
			env := testhelper.SetupAtFixturesNow(t, topicDeskExecution(t, desk, mode), testhelper.WithConfig(func(cfg *config.Config) {
				cfg.IngestURL = origin.Origin("http://app.example.com")
			}))
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := closedTopicOf(fixtures.ConnectionTopicDeskFreshID)
			form := fakeTopicSubscriptionForm(gofakeit.New(1))

			// test writes: subscribing is the operation under test.
			subscribed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateFailed, subscribed.State)
			assert.Equal(t, siteapi.ConnectionCheckIssueUnsupported, subscribed.Issue.Value)
			stored := storedTopic(t, env, fixtures.ConnectionTopicDeskFreshID, "closed")
			assert.Equal(t, topicstate.Failed, stored.SubscriptionState)
		})
	}
}

// The service signs with the secret its subscription was made with, so a new secret reaches it at once. One
// whose last change failed still receives, so it reaches that one too, and replaces a secret the service made.
func TestSiteANewReceptionSecretReachesTheTopicSubscriptions(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"in effect by an earlier secret": fixtures.ConnectionTopicDeskEnteredID,
		"whose last change failed":       fixtures.ConnectionTopicDeskFailedID,
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			env := setupTopicDesk(t, desk)
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(connectionID)}
			form := fakeReceptionForm(gofakeit.New(1))
			form.Secrets = testhelper.SiteSecrets(map[string]string{"secret": "new-secret"})

			// test writes: entering the secret is the operation under test.
			reception, err := ivy.SiteConnectionsPutReception(t.Context(), form, params)

			require.NoError(t, err)
			assert.True(t, reception.Configured)
			registered := desk.Subscription("ticket-closed")
			assert.Equal(t, map[string]string{"secret": "new-secret"}, registered.GetVerificationSettings())
			stored := storedTopic(t, env, connectionID, "closed")
			assert.Equal(t, topicstate.Active, stored.SubscriptionState)
			assert.Empty(t, stored.Issue)
		})
	}
}

func TestSiteANewReceptionSecretWithNoAnswerFailsTheTopicSubscription(t *testing.T) {
	desk := newTopicDesk()
	desk.LoseNextSubscriptionResponse()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskEnteredID)}
	form := fakeReceptionForm(gofakeit.New(1))

	// test writes: entering the secret is the operation under test.
	reception, err := ivy.SiteConnectionsPutReception(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, reception.Configured)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskEnteredID, "closed")
	assert.Equal(t, topicstate.Failed, stored.SubscriptionState)
	assert.Equal(t, "temporarilyUnavailable", stored.Issue)
}

// The desk checks the address while the topic is being registered, before the subscription is confirmed. It
// signs the query of its challenge, so only an adapter that is given it can answer.
func TestSiteATopicAddressAnswersAChallengeWhileItIsRegistered(t *testing.T) {
	desk := newTopicDesk()
	desk.takesAddressSecret = true
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskFreshID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))
	var answered string
	desk.whileAsked = func() {
		signed := integrationstest.SupportDeskChallenge(desk.asked[0].GetVerificationSettings()["secret"], "echo-42")
		address := lo.Must(url.Parse(desk.asked[0].GetUrl()))
		address.RawQuery = url.Values{"challenge": {"echo-42"}}.Encode()
		request := topicDeskRequest(t.Context(), address.String(), signed)
		answered = env.Serve(request).Body.String()
	}

	// test writes: registering the topic is the operation under test.
	subscribed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, subscribed.State)
	assert.Equal(t, "echo-42", answered)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskFreshID, "closed")
	assert.Equal(t, topicstate.Active, stored.SubscriptionState)
}

// A subscription asked again is still in effect, so it asks nothing of the Member; one whose change failed,
// waits or stopped does. A paused Connection is the Member's own doing.
func TestSiteDataSourcesCountTheConnectionsWithAnUnconfirmedTopic(t *testing.T) {
	_, provider := ticketDesk()
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithEmbeddedProvider(provider))
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteDataSourcesListParams{WorkspaceID: eid(fixtures.TopicDeskID)}

	sources, err := ivy.SiteDataSourcesList(t.Context(), params)

	require.NoError(t, err)
	desk, found := lo.Find(sources, func(source siteapi.SiteDataSourceSummary) bool { return source.ProviderID == topicDeskProvider })
	require.True(t, found)
	assert.Equal(t, int32(12), desk.ConnectionCount)
	assert.Equal(t, int32(4), desk.AttentionCount, "Failed, Changing, Stopped and Leaving")
}
