package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// acmeBroadcastFact is a fact about a Broadcast of Acme, of the User, 0 for none.
func acmeBroadcastFact(action string, broadcastID siteapi.EntityID, userID int64, at time.Time) activityFact {
	return activityFact{
		Action: action, UserID: userID, SubjectID: userSubjectID(userID), At: at.UTC(),
		Properties: map[string]any{"sourceWorkspaceId": string(eid(fixtures.AcmeID)), "broadcastId": string(broadcastID), "sourceOrganizationId": string(eid(fixtures.AcmeOrganizationID))},
	}
}

func TestInstanceActivityRecordsBroadcastDraftCreation(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	draft, err := john.SiteEmailBroadcastsCreate(t.Context(), fakeNewBroadcastForm(gofakeit.New(1)), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, draft.SendState)
	stored, err := env.Unscoped.Broadcast.Get(t.Context(), testhelper.Key(draft.ID))
	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{acmeBroadcastFact("instance_activity.broadcast_created", draft.ID, fixtures.OwnerJohnID, stored.CreatedAt)}, recorded)
}

// The delivery that follows is the same start: it records nothing more.
func TestInstanceActivityRecordsBroadcastSendOnceForItsUser(t *testing.T) {
	env, clock := activityEnv(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	sent, err := john.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSending, sent.SendState)
	env.DeliverQueuedBroadcasts(t)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{acmeBroadcastFact("instance_activity.broadcast_sending_started", eid(fixtures.BroadcastDraftID), fixtures.OwnerJohnID, clock.Now())}, recorded)
}

func TestInstanceActivityRecordsNoStartOfABroadcastAlreadySending(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSendingID)}

	_, err := john.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	recorded := recordedActivity(t, env)
	assert.Empty(t, recorded)
}

// A scheduled start is nobody's act, so it has no User. The plan redelivered while the Broadcast is still sending is the same start.
func TestInstanceActivityRecordsTheStartOfAScheduledBroadcastOnce(t *testing.T) {
	env, clock := activityEnv(t)
	scheduled, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastScheduledID)
	require.NoError(t, err)
	clock.Set(*scheduled.ScheduledAt)
	plan := broadcasts.SendArgs{WorkspaceID: fixtures.AcmeID, BroadcastID: fixtures.BroadcastScheduledID, ScheduledAt: scheduled.ScheduledAt}
	env.EnqueueJob(t, plan)
	env.EnqueueJob(t, plan)

	env.DeliverQueuedBroadcasts(t)

	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{acmeBroadcastFact("instance_activity.broadcast_sending_started", eid(fixtures.BroadcastScheduledID), 0, clock.Now())}, recorded)
}

// A plan left in the queue by a schedule since withdrawn or moved starts nothing.
func TestInstanceActivityRecordsNoStartOfAStalePlan(t *testing.T) {
	for name, broadcastID := range map[string]int64{
		"of a withdrawn schedule": fixtures.BroadcastDraftID,
		"of a moved schedule":     fixtures.BroadcastScheduledID,
	} {
		t.Run(name, func(t *testing.T) {
			env, clock := activityEnv(t)
			planned := clock.Now()

			// test writes: the queued run is the stale job under test: it must record no start
			stale := testhelper.Module[*broadcasts.Delivery](env).RunQueued(t.Context(), scoped.New(env.DB, fixtures.AcmeID), broadcasts.SendArgs{
				WorkspaceID: fixtures.AcmeID, BroadcastID: broadcastID, ScheduledAt: &planned,
			})

			require.NoError(t, stale.Err)
			recorded := recordedActivity(t, env)
			assert.Empty(t, recorded)
		})
	}
}
