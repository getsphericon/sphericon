package site_test

import (
	"encoding/json"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

// reapplyClosedTopic works the job that applies the closed-ticket subscription of the Connection again.
func reapplyClosedTopic(t *testing.T, env *testhelper.TestEnv, connectionID int64) {
	t.Helper()
	env.EnqueueJob(t, jobs.ReapplyTopicSubscriptionArgs{
		WorkspaceID: fixtures.TopicDeskID, ConnectionID: connectionID, TopicID: "closed",
	})
	env.PerformEnqueuedJobs(t, jobs.ReapplyTopicSubscriptionArgs{})
}

// actAsIvy is TopicDesk's scope with its owner acting, for what the desk's callback makes the app do.
func actAsIvy(env *testhelper.TestEnv) *scoped.Scoped {
	return env.Bus.Act(scoped.New(env.DB, fixtures.TopicDeskID), events.Actor{
		Kind: events.ActorUser, ID: testhelper.ID(fixtures.TopicDeskOwnerID), Name: fixtures.TopicDeskOwnerName,
	})
}

// The sweep asks for the subscriptions in effect that are due. It leaves alone one applied not long ago, one
// a change waits for, one switched off, and those of a paused Connection.
func TestTopicSubscriptionSweepAsksForTheDueOnes(t *testing.T) {
	env := setupTopicDesk(t, newTopicDesk())

	env.EnqueueJob(t, jobs.SweepTopicSubscriptionsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepTopicSubscriptionsArgs{})

	asked := topicDeskReapplies(t, env)
	assert.ElementsMatch(t, []int64{
		fixtures.ConnectionTopicDeskDueID, fixtures.ConnectionTopicDeskFailedID, fixtures.ConnectionTopicDeskReappliedID,
	}, asked)
}

// topicDeskReapplies are the Connections of TopicDesk with a queued re-apply.
func topicDeskReapplies(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	var asked []int64
	for _, job := range env.JobRowsOf(t, jobs.ReapplyTopicSubscriptionArgs{}.Kind()) {
		var args jobs.ReapplyTopicSubscriptionArgs
		require.NoError(t, json.Unmarshal(job.EncodedArgs, &args))
		if args.WorkspaceID == fixtures.TopicDeskID {
			asked = append(asked, args.ConnectionID)
		}
	}
	return asked
}

// The service lost the registration: it comes back at the same address, with the secret the service made.
func TestATopicSubscriptionRemovedAtTheServiceComesBack(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)

	reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskDueID)

	registered := desk.Subscription("ticket-closed")
	require.NotNil(t, registered)
	assert.Equal(t, topicDeskAddress+"topic-desk-due-closed", registered.GetUrl())
	assert.Equal(t, map[string]string{"secret": topicDeskSecret}, registered.GetVerificationSettings())
	assert.Equal(t, map[string]string{"queue": "general"}, registered.GetParameters())
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskDueID, "closed")
	assert.Equal(t, topicstate.Active, stored.SubscriptionState)
	assert.WithinDuration(t, env.FixturesNow().Add(6*time.Hour), *stored.ReapplyAt, time.Second)
	assert.Nil(t, stored.LeaseEndsAt)
}

func TestATopicSubscriptionWhoseChangeGotNoAnswerIsConfirmedByTheNextReapply(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)

	reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskFailedID)

	told := desk.toldQueues()
	assert.Equal(t, [][]string{{"general", "priority"}}, told)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskFailedID, "closed")
	assert.Equal(t, topicstate.Active, stored.SubscriptionState)
	assert.Empty(t, stored.Issue)
}

func TestATopicSubscriptionThatIsNotDueIsNotAppliedAgain(t *testing.T) {
	for name, connectionID := range map[string]int64{
		"applied not long ago":   fixtures.ConnectionTopicDeskConfirmedID,
		"switched off":           fixtures.ConnectionTopicDeskLeavingID,
		"of a paused Connection": fixtures.ConnectionTopicDeskPausedID,
		"changing now":           fixtures.ConnectionTopicDeskChangingID,
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			env := setupTopicDesk(t, desk)

			reapplyClosedTopic(t, env, connectionID)

			assert.Empty(t, desk.asked)
		})
	}
}

// An answer the service never gave says nothing of the registration: the state stays, and the service is asked
// again sooner, though no sooner than it says.
func TestATopicReapplyWithNoAnswerKeepsTheSubscriptionAndIsRetried(t *testing.T) {
	for name, tt := range map[string]struct {
		script func(desk *topicDesk)
		wait   time.Duration
	}{
		"the answer is lost": {func(desk *topicDesk) { desk.LoseNextSubscriptionResponse() }, 15 * time.Minute},
		"the service throttles": {func(desk *topicDesk) {
			desk.issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED}
		}, 15 * time.Minute},
		"the service throttles for an hour": {func(desk *topicDesk) {
			desk.issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(time.Hour)}
		}, time.Hour},
		"the check is refused": {func(desk *topicDesk) {
			desk.checkIssue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED}
		}, 15 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newTopicDesk()
			tt.script(desk)
			env := setupTopicDesk(t, desk)

			reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskDueID)

			stored := storedTopic(t, env, fixtures.ConnectionTopicDeskDueID, "closed")
			assert.Equal(t, topicstate.Active, stored.SubscriptionState)
			assert.True(t, stored.Active)
			assert.WithinDuration(t, env.FixturesNow().Add(tt.wait), *stored.ReapplyAt, time.Second)
		})
	}
}

func TestARefusedTopicReapplyFailsTheSubscription(t *testing.T) {
	desk := newTopicDesk()
	desk.issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED}
	env := setupTopicDesk(t, desk)

	reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskDueID)

	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskDueID, "closed")
	assert.Equal(t, topicstate.Failed, stored.SubscriptionState)
	assert.Equal(t, "permissionDenied", stored.Issue)
}

// The lease of the re-apply lapsed before its answer came, and a Member changed the subscription meanwhile.
func TestALateAnswerToATopicReapplyLeavesTheLaterChange(t *testing.T) {
	desk := newTopicDesk()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()), testhelper.WithClock(clock.Now))
	desk.issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED}
	var changeErr error
	desk.whileAsked = func() {
		clock.Advance(2 * time.Minute)
		// test writes: a sequence under test: the change comes while the re-apply waits for its answer.
		_, changeErr = testhelper.Module[*connections.Module](env).SetTopicSubscription(t.Context(), actAsIvy(env), fixtures.ConnectionTopicDeskDueID,
			connections.TopicSubscriptionChange{TopicID: "closed", Active: true, Parameters: map[string]string{"queue": "priority"}, Origin: "https://app.example.com"})
	}

	reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskDueID)

	require.NoError(t, changeErr)
	stored := storedTopic(t, env, fixtures.ConnectionTopicDeskDueID, "closed")
	assert.Equal(t, topicstate.Active, stored.SubscriptionState)
	assert.Equal(t, map[string]string{"queue": "priority"}, stored.Parameters)
	assert.Empty(t, stored.Issue)
}

// A credential can reach several accounts, so every question to the service names the one the Connection is
// bound to.
func TestATopicReapplyNamesTheAccountOfTheConnection(t *testing.T) {
	desk := newTopicDesk()
	desk.moved = true
	env := setupTopicDesk(t, desk)

	reapplyClosedTopic(t, env, fixtures.ConnectionTopicDeskDueID)

	registered := desk.Subscription("ticket-closed")
	assert.Equal(t, "desk-42", registered.GetAccount().GetId())
}

func TestSiteACheckOfAConnectionNamesTheAccountItIsBoundTo(t *testing.T) {
	desk := newTopicDesk()
	desk.moved = true
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskFreshID)}

	// test writes: the check is the operation under test.
	report, err := ivy.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.False(t, report.Issue.IsSet())
}
