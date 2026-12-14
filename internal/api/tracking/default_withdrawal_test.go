package tracking_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A default turned to dont_track withdraws the tracking of the messages already sent to every
// Destination without a granted, and deletes nothing (ADR 0120): they leave the rates, their
// recorded opens stay. A default turned back to track restores nothing and applies to the messages
// rendered from then on.

// withdraw works the queued withdrawals of tracking, as the job runner does.
func withdraw(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PerformEnqueuedJobs(t, outboundmessages.WithdrawUngrantedArgs{})
}

// globexOpensOf lists the opens recorded of address in Globex, as its Owner reads the Events.
func globexOpensOf(t *testing.T, env *testhelper.TestEnv, address string) []siteapi.SiteEventResource {
	t.Helper()
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	res, err := jane.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID),
		Action:      siteapi.NewOptString(string(systemevent.EmailOpened)),
		Email:       siteapi.NewOptString(address),
	})
	require.NoError(t, err)
	return res.Items
}

// Messages sent under track, then the default turned to dont_track: the message of the Destination
// with no consent counts as untracked in the report, the one of the Destination that granted stays
// tracked, and the open recorded of the withdrawn message is still there.
func TestADefaultTurnedToDontTrackWithdrawsTheMessagesOfDestinationsWithoutAGrant(t *testing.T) {
	env := testhelper.Setup(t)
	recordTracking(t, env, fixtures.GlobexID, fixtures.ContactGlobexReaderEmail, externalapi.EngagementTrackingStateGranted)
	html := sendToReader(t, env, globexShop)
	trackingGet(t, env, capturedPixel.FindString(html))
	usagePixel := openPath(t, env, fixtures.OutboundMessageGlobexUsageID)
	trackingGet(t, env, usagePixel)
	hit(t, env, usagePixel, scannerUA, personAddr)
	machineOpened := globexEmail(t, env).Current.MachineOpened.Value
	require.EqualValues(t, 1, machineOpened)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionDontTrack)
	withdraw(t, env)

	email := globexEmail(t, env).Current
	assert.Equal(t, int32(1), email.Cohort.Tracked, "the granted reader's message stays tracked")
	assert.Equal(t, int32(1), email.Cohort.Untracked, "the usage message is withdrawn")
	assert.Equal(t, int32(1), email.Opened.Value, "the rates count the tracked message's open")
	assert.Equal(t, siteapi.OpenCount{Confidence: siteapi.FigureConfidenceLow}, email.MachineOpened, "a withdrawn message leaves the machine count too")
	kept := globexOpensOf(t, env, fixtures.OutboundMessageGlobexUsageDestination)
	keptFor := lo.Map(kept, func(e siteapi.SiteEventResource, _ int) string { return e.Email.Value })
	assert.Equal(t, []string{fixtures.OutboundMessageGlobexUsageDestination}, keptFor, "the open recorded of the withdrawn message is kept")
}

// A default turned back to track gives no message its tracking back.
func TestADefaultTurnedBackToTrackRestoresNothing(t *testing.T) {
	env := testhelper.Setup(t)
	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionDontTrack)
	withdraw(t, env)

	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionTrack)
	withdraw(t, env)

	email := globexEmail(t, env).Current
	assert.Zero(t, email.Cohort.Tracked)
	assert.Equal(t, int32(1), email.Cohort.Untracked, "the usage message stays withdrawn")
}

// A message sent after the default was turned back to track is tracked, even when the withdrawal of
// the earlier turn to dont_track runs only after it: the withdrawal reaches only what was there
// when the default was turned.
func TestAMessageSentAfterTheDefaultTurnedBackToTrackIsTracked(t *testing.T) {
	env := testhelper.Setup(t)
	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionDontTrack)
	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionTrack)
	html := sendToReader(t, env, globexShop)
	require.NotEmpty(t, capturedPixel.FindString(html), "the new message went out tracked")

	withdraw(t, env)

	email := globexEmail(t, env).Current
	assert.Equal(t, int32(1), email.Cohort.Tracked, "the reader's new message is tracked")
	assert.Equal(t, int32(1), email.Cohort.Untracked, "the usage message, sent before the turn, is withdrawn")
}

// Turning the default to dont_track again withdraws nothing more than the first turn did.
func TestTurningTheDefaultToDontTrackAgainWithdrawsNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	recordTracking(t, env, fixtures.GlobexID, fixtures.ContactGlobexReaderEmail, externalapi.EngagementTrackingStateGranted)
	sendToReader(t, env, globexShop)
	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionDontTrack)
	withdraw(t, env)
	once := globexEmail(t, env).Current

	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionTrack)
	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionDontTrack)
	withdraw(t, env)
	twice := globexEmail(t, env).Current

	assert.Equal(t, int32(1), once.Cohort.Untracked)
	assert.Equal(t, once.Cohort.Tracked, twice.Cohort.Tracked)
	assert.Equal(t, once.Cohort.Untracked, twice.Cohort.Untracked)
}

// An open that arrives after the default turned to dont_track, before its withdrawal reached the
// message, records nothing: the recording reads the live default.
func TestAnOpenBeforeTheWithdrawalReachesTheMessageRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	setGlobexDefault(t, env, siteapi.EngagementTrackingDecisionDontTrack)

	trackingGet(t, env, openPath(t, env, fixtures.OutboundMessageGlobexUsageID))

	opens := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opens, "no open is recorded")
}
