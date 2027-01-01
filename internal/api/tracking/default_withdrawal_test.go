package tracking_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A default turned to dont_track withdraws the tracking of the messages already sent to every
// Destination without a granted, and deletes nothing (ADR 0120): they leave the rates, their
// recorded opens stay. A default turned back to track restores nothing and applies to the messages
// rendered from then on. Each test starts from the rows a turn left, in a Workspace of its own.

// withdraw works the withdrawal the turn of the Workspace's default at `turned` queued, as the job
// runner does.
func withdraw(t *testing.T, env *testhelper.TestEnv, workspaceID int64, turned time.Time) {
	t.Helper()
	env.EnqueueJob(t, outboundmessages.WithdrawUngrantedArgs{WorkspaceID: workspaceID, Before: turned})
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
}

// setDefault sets the Workspace's Engagement tracking default through /ui, as its Owner does.
func setDefault(t *testing.T, env *testhelper.TestEnv, workspaceID int64, d siteapi.EngagementTrackingDecision) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.RelayworksOwnerEmail)
	// test writes: changing the Workspace default is the operation whose effect on the messages the test asserts
	_, err := owner.SiteWorkspacesSetEngagementTrackingDefault(t.Context(), &siteapi.SiteSetEngagementTrackingDefaultInput{
		EngagementTrackingDefault: d,
	}, siteapi.SiteWorkspacesSetEngagementTrackingDefaultParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	require.NoError(t, err)
}

// recordedOpen is an email.opened as it is stored.
type recordedOpen struct {
	id          int64
	destination string
	machine     bool
}

// Turned is under dont_track, its messages sent and opened under track: the message of the
// Destination with no consent counts as untracked in the report, the one of the Destination that
// granted stays tracked, and the opens recorded of the withdrawn message are still there.
func TestADefaultTurnedToDontTrackWithdrawsTheMessagesOfDestinationsWithoutAGrant(t *testing.T) {
	env := testhelper.Setup(t)

	withdraw(t, env, fixtures.TurnedID, env.FixturesNow())

	email := emailReportOf(t, env, fixtures.TurnedID).Current
	withdrawn := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.TurnedID), outboundmessage.TrackingWithdrawnAtNotNil()).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.OutboundMessageTurnedUsageID}, withdrawn)
	assert.Equal(t, 1, email.Cohort.Tracked, "the granted reader's message stays tracked")
	assert.Equal(t, 1, email.Cohort.Untracked, "the usage message is withdrawn")
	assert.Equal(t, 1, email.Opened, "the rates count the tracked message's open")
	assert.Zero(t, email.MachineOpened, "a withdrawn message leaves the machine count too")
	kept, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.TurnedID), event.Action(systemevent.EmailOpened)).All(t.Context())
	require.NoError(t, err)
	opens := lo.Map(kept, func(e *ent.Event, _ int) recordedOpen {
		return recordedOpen{e.ID, lo.FromPtr(e.Email).String(), e.Machine}
	})
	assert.ElementsMatch(t, []recordedOpen{
		{fixtures.EventTurnedHumanOpenID, fixtures.OutboundMessageTurnedUsageDestination, false},
		{fixtures.EventTurnedMachineOpenID, fixtures.OutboundMessageTurnedUsageDestination, true},
	}, opens, "the opens recorded of the withdrawn message are kept")
}

// A default turned back to track gives no message its tracking back.
func TestADefaultTurnedBackToTrackRestoresNothing(t *testing.T) {
	env := testhelper.Setup(t)

	setDefault(t, env, fixtures.TurnedBackID, siteapi.EngagementTrackingDecisionTrack)

	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
	email := emailReportOf(t, env, fixtures.TurnedBackID).Current
	assert.Zero(t, email.Cohort.Tracked)
	assert.Equal(t, 1, email.Cohort.Untracked, "the usage message stays withdrawn")
}

// The withdrawal of a turn that runs after the default was turned back to track reaches only what
// was there when the default was turned: a message sent since stays tracked.
func TestAMessageSentAfterTheDefaultTurnedBackToTrackIsTracked(t *testing.T) {
	env := testhelper.Setup(t)

	withdraw(t, env, fixtures.QueuedID, env.FixturesNow().Add(-48*time.Hour))

	email := emailReportOf(t, env, fixtures.QueuedID).Current
	assert.Equal(t, 1, email.Cohort.Tracked, "the message sent after the turn is tracked")
	assert.Equal(t, 1, email.Cohort.Untracked, "the message sent before it is withdrawn")
}

// Restored has been through one turn to dont_track and back: turning it again withdraws nothing
// more than the first turn did.
func TestTurningTheDefaultToDontTrackAgainWithdrawsNothingMore(t *testing.T) {
	env := testhelper.Setup(t)

	setDefault(t, env, fixtures.RestoredID, siteapi.EngagementTrackingDecisionDontTrack)

	queued := env.JobRowsOf(t, outboundmessages.WithdrawUngrantedArgs{}.Kind())
	require.NotEmpty(t, queued, "the turn queues a withdrawal")
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
	email := emailReportOf(t, env, fixtures.RestoredID).Current
	assert.Equal(t, 1, email.Cohort.Tracked)
	assert.Equal(t, 1, email.Cohort.Untracked)
}

// An open that arrives after the default turned to dont_track, before its withdrawal reached the
// message, records nothing: the recording reads the live default.
func TestAnOpenBeforeTheWithdrawalReachesTheMessageRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	pixel := openPath(t, env, fixtures.OutboundMessageTurnedUsageID)

	opened := trackingGet(t, env, pixel)

	require.Equal(t, 200, opened.Code)
	opens := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opens, "no open is recorded")
}
