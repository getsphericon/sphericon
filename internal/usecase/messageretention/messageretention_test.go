package messageretention_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastfigure"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/closedset"
	"github.com/getsphericon/sphericon/internal/kernel/deferralcause"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/messageretention"
)

// setupRetaining is an Instance that keeps messages for retention, by a clock the test moves. The
// fixtures were loaded before it starts, so moving it past the window puts every fixture row past.
func setupRetaining(t *testing.T, retention time.Duration) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(c *config.Config) { c.MessagesRetention = retention }))
	return env, clock
}

// setupPastTheWindow is an Instance that keeps messages for an hour, its clock two hours on: every
// fixture row is past the window.
func setupPastTheWindow(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	env, clock := setupRetaining(t, time.Hour)
	clock.Advance(2 * time.Hour)
	return env
}

// batchesOfOne is the Instance's message retention a row to a transaction, which only New takes,
// so every loop of a prune turns.
func batchesOfOne(env *testhelper.TestEnv) *messageretention.UseCase {
	return messageretention.New(env.DB, env.Bus, testhelper.Module[*broadcasts.Module](env),
		testhelper.Module[*config.Config](env).MessagesRetention, 1, testhelper.Module[app.Clock](env))
}

// pruneAll runs the prune of every Workspace Due lists, each run within budget, until none says
// more is left, and sums what went.
func pruneAll(t *testing.T, u *messageretention.UseCase, budget int) messageretention.Pruned {
	t.Helper()
	ctx := t.Context()
	due, err := u.Due(ctx)
	require.NoError(t, err)
	var total messageretention.Pruned
	for _, ws := range due {
		for {
			p, err := u.Prune(ctx, ws, budget)
			require.NoError(t, err)
			total.Broadcast += p.Broadcast
			total.Automation += p.Automation
			total.Transactional += p.Transactional
			total.Confirmation += p.Confirmation
			if !p.More {
				break
			}
		}
	}
	return total
}

// pruneMessages runs the Instance's message retention over every Workspace it lists as due.
func pruneMessages(t *testing.T, env *testhelper.TestEnv) messageretention.Pruned {
	t.Helper()
	return pruneAll(t, testhelper.Module[*messageretention.UseCase](env), messageretention.Budget)
}

// automationFigures is what the Automation report reads from its messages.
type automationFigures struct {
	Delivered, Bounced, Complained, Captured int
	Steps                                    []automations.StepFigures
	VersionSteps                             []automations.VersionStepFigures
	RevenuePerRecipient                      orders.PerRecipient
}

// reports reads every finished Broadcast's Stats and every Automation's message figures.
func reports(t *testing.T, env *testhelper.TestEnv) (stats map[int64]broadcasts.Stats, figures map[int64]automationFigures) {
	t.Helper()
	ctx := t.Context()
	bs := env.DB.Broadcast.Query().
		Where(broadcast.StatusIn(broadcast.StatusSent, broadcast.StatusFailed, broadcast.StatusCancelled)).
		AllX(ctx)
	stats = map[int64]broadcasts.Stats{}
	for _, b := range bs {
		got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(ctx, env.DB.Scoped(b.WorkspaceID), b.ID)
		require.NoError(t, err)
		stats[b.ID] = got[b.ID]
	}
	m := testhelper.Module[*automations.Module](env)
	figures = map[int64]automationFigures{}
	for _, a := range env.DB.Automation.Query().AllX(ctx) {
		r, err := m.ReportOf(ctx, env.DB.Scoped(a.WorkspaceID), a.ID, automations.ReportPeriod30Days)
		require.NoError(t, err)
		figures[a.ID] = automationFigures{r.Delivered, r.Bounced, r.Complained, r.Captured, r.Steps, r.VersionSteps, r.RevenuePerRecipient}
	}
	return stats, figures
}

func TestPruneMessagesKeepsEveryReportsFigures(t *testing.T) {
	env, clock := setupRetaining(t, time.Hour)
	ctx := t.Context()
	beforeStats, beforeFigures := reports(t, env)
	require.NotEmpty(t, beforeStats)
	require.NotEmpty(t, beforeFigures)
	require.True(t, lo.SomeBy(lo.Values(beforeStats), func(st broadcasts.Stats) bool { return len(st.SkippedBy) > 0 }),
		"a finished Broadcast has messages Skipped by reason, which its frozen figures keep (ADR 0178)")
	require.True(t, lo.SomeBy(lo.Values(beforeStats), func(st broadcasts.Stats) bool { return st.SingleZone > 0 }),
		"a finished Broadcast has sends a Sending window judged by a single zone, which its frozen figures keep (ADR 0134)")
	require.True(t, lo.SomeBy(lo.Values(beforeFigures), func(f automationFigures) bool {
		return lo.SomeBy(f.Steps, func(st automations.StepFigures) bool { return st.SingleZone > 0 })
	}), "an Automation has sends a Sending window judged by a single zone, which its pruned figures keep")
	require.True(t, lo.SomeBy(lo.Values(beforeFigures), func(f automationFigures) bool { return f.RevenuePerRecipient.CreditClosesAt != nil }),
		"an Automation has tracked messages, whose count and last send its pruned figures keep (ADR 0191)")
	finished := env.DB.Broadcast.Query().
		Where(broadcast.StatusIn(broadcast.StatusSent, broadcast.StatusFailed, broadcast.StatusCancelled)).
		IDsX(ctx)
	// A pending message of a finished Broadcast goes with its frozen rows; any other stays.
	pendingQuery := env.DB.OutboundMessage.Query().Where(
		outboundmessage.StatusEQ(outboundmessage.StatusPending),
		outboundmessage.Or(outboundmessage.BroadcastIDIsNil(), outboundmessage.BroadcastIDNotIn(finished...)),
	)
	pending := pendingQuery.Clone().IDsX(ctx)
	require.NotEmpty(t, pending, "the fixtures hold a message still pending outside a finished Broadcast")

	// Batches of one and a budget of three: every loop of the prune turns, and a run its budget cuts
	// short is continued by the next (TestARunCutShortLeavesItsBroadcastFrozenButNotPruned).
	clock.Advance(2 * time.Hour)
	pruned := pruneAll(t, batchesOfOne(env), 3)
	assert.Positive(t, pruned.Broadcast)
	assert.Positive(t, pruned.Automation)
	assert.Positive(t, pruned.Transactional)

	afterStats, afterFigures := reports(t, env)
	assert.Equal(t, beforeStats, afterStats, "a frozen Broadcast reports what its rows counted")
	assert.Equal(t, beforeFigures, afterFigures, "an Automation's pruned messages still count")

	recipients := env.DB.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastIDIn(finished...)).IDsX(ctx)
	assert.Empty(t, recipients)
	broadcastMessages := env.DB.OutboundMessage.Query().Where(outboundmessage.BroadcastIDIn(finished...)).IDsX(ctx)
	assert.Empty(t, broadcastMessages)
	unmarked := env.DB.BroadcastFigure.Query().Where(broadcastfigure.PrunedAtIsNil()).IDsX(ctx)
	assert.Empty(t, unmarked, "every frozen Broadcast is marked pruned once its rows are gone")
	finishedMessages := env.DB.OutboundMessage.Query().
		Where(
			outboundmessage.KindIn(outboundmessage.KindAutomation, outboundmessage.KindTransactional, outboundmessage.KindConfirmation),
			outboundmessage.StatusNEQ(outboundmessage.StatusPending),
		).
		IDsX(ctx)
	assert.Empty(t, finishedMessages)
	stillPending := pendingQuery.Clone().IDsX(ctx)
	assert.ElementsMatch(t, pending, stillPending, "a message still pending is never pruned")
}

// The Onboarding drip's first email is one Step that both its versions hold (ADR 0122): what its
// pruned messages sent stays under each version and that Step, beside what was pruned before.
func TestPrunedMessagesStayUnderTheirVersionAndStep(t *testing.T) {
	env := setupPastTheWindow(t)
	pruneMessages(t, env)
	left := env.DB.OutboundMessage.Query().Where(outboundmessage.AutomationID(fixtures.AutomationOnboardingDripID)).IDsX(t.Context())
	require.Empty(t, left, "the drip's messages are gone")

	_, figures := reports(t, env)

	firstEmail := automationstep.MustParseID("2a17428c-014b-5b9e-866e-a08363b2780d")
	drip := figures[fixtures.AutomationOnboardingDripID]
	none := closedset.Counts(deferralcause.All(), nil)
	// Version 1's skip was pruned before, version 2's now: each keeps its reason (ADR 0178).
	suppressed := closedset.Counts(skipreason.All(), map[skipreason.Reason]int{skipreason.Suppressed: 1})
	noDestination := closedset.Counts(skipreason.All(), map[skipreason.Reason]int{skipreason.NoDestination: 1})
	versionSteps := lo.Map(drip.VersionSteps, func(f automations.VersionStepFigures, _ int) automations.VersionStepFigures {
		f.RevenuePerRecipient = orders.PerRecipient{}
		return f
	})
	steps := lo.Map(drip.Steps, func(f automations.StepFigures, _ int) automations.StepFigures {
		f.RevenuePerRecipient = orders.PerRecipient{}
		return f
	})
	assert.Equal(t, []automations.VersionStepFigures{
		{Version: 1, StepID: firstEmail, Sent: 4, Skipped: 1, SkippedByReason: suppressed, WaitingByCause: none},
		{Version: 2, StepID: firstEmail, Skipped: 1, SkippedByReason: noDestination, WaitingByCause: none},
	}, versionSteps, "what they sent and skipped; TestPruneMessagesKeepsEveryReportsFigures holds their revenue")
	both := closedset.Counts(skipreason.All(), map[skipreason.Reason]int{skipreason.Suppressed: 1, skipreason.NoDestination: 1})
	assert.Equal(t, []automations.StepFigures{{StepID: firstEmail, Sent: 4, Skipped: 2, SkippedByReason: both, WaitingByCause: none}}, steps)
}

func TestPruneMessagesIsIdempotent(t *testing.T) {
	env := setupPastTheWindow(t)
	pruneMessages(t, env)
	left := env.DB.OutboundMessage.Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastUmbrellaTrackingMixID)).IDsX(t.Context())
	require.Empty(t, left, "the tracking mix Broadcast's messages are gone")
	stats, figures := reports(t, env)
	frozen := frozenRows(t, env)

	again := pruneMessages(t, env)
	assert.Zero(t, again, "nothing is left to delete")

	againStats, againFigures := reports(t, env)
	assert.Equal(t, stats, againStats)
	assert.Equal(t, figures, againFigures)
	frozenAgain := frozenRows(t, env)
	assert.Equal(t, frozen, frozenAgain, "a figures row is never recomputed")
}

// frozenRows is every BroadcastFigure as text, its columns and nothing of the client.
func frozenRows(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	rows := env.DB.BroadcastFigure.Query().Order(broadcastfigure.ByID()).AllX(t.Context())
	out := make([]string, 0, len(rows))
	for _, f := range rows {
		out = append(out, f.String())
	}
	return out
}

func TestAZeroRetentionDisablesThePrune(t *testing.T) {
	env, clock := setupRetaining(t, 0)
	ctx := t.Context()
	messages := env.DB.OutboundMessage.Query().IDsX(ctx)
	clock.Advance(1000 * 24 * time.Hour)

	pruneMessages(t, env)

	kept := env.DB.OutboundMessage.Query().IDsX(ctx)
	assert.ElementsMatch(t, messages, kept)
}

// The oldest fixture messages, Meter's, are 19 months old: inside a window of 1000 days.
func TestPruneMessagesLeavesRowsInsideTheWindow(t *testing.T) {
	env, _ := setupRetaining(t, 1000*24*time.Hour)
	ctx := t.Context()
	messages := env.DB.OutboundMessage.Query().IDsX(ctx)
	frozen := env.DB.BroadcastFigure.Query().IDsX(ctx)

	pruneMessages(t, env)

	inside := env.DB.OutboundMessage.Query().IDsX(ctx)
	assert.ElementsMatch(t, messages, inside, "nothing is older than the window")
	stillFrozen := env.DB.BroadcastFigure.Query().IDsX(ctx)
	assert.ElementsMatch(t, frozen, stillFrozen, "no Broadcast is frozen")
}

// A run whose budget runs out inside a Broadcast says more is left and does not mark it pruned:
// Initech's one finished Broadcast has two recipients, and a budget of one batch of one deletes
// one of them, either.
func TestARunCutShortLeavesItsBroadcastFrozenButNotPruned(t *testing.T) {
	env := setupPastTheWindow(t)
	ctx := t.Context()

	pruned, err := batchesOfOne(env).Prune(ctx, fixtures.InitechID, 1)

	require.NoError(t, err)
	assert.True(t, pruned.More)
	frozen := env.DB.BroadcastFigure.Query().Where(broadcastfigure.BroadcastID(fixtures.BroadcastInitechID)).OnlyX(ctx)
	assert.Nil(t, frozen.PrunedAt)
	left := env.DB.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastInitechID)).IDsX(ctx)
	oneLeft := [][]int64{{fixtures.BroadcastRecipientErasableID}, {fixtures.BroadcastRecipientBystanderID}}
	assert.Contains(t, oneLeft, left, "the next run deletes the other")
}

// A send job of a frozen Broadcast's recipient finds its recipient gone and sends nothing.
func TestAFrozenBroadcastsRecipientSendsNothing(t *testing.T) {
	env := setupPastTheWindow(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	untracked := env.DB.BroadcastRecipient.Query().Where(broadcastrecipient.ID(fixtures.BroadcastRecipientUntrackedID))
	present := untracked.Clone().ExistX(ctx)
	require.True(t, present, "the recipient is there before the prune")

	pruneMessages(t, env)
	remains := untracked.Clone().ExistX(ctx)
	require.False(t, remains, "the prune froze its Broadcast and deleted the recipient")
	pruned := env.DB.OutboundMessage.Query().IDsX(ctx)

	err := testhelper.Module[*broadcasts.Delivery](env).SendRecipient(ctx, s, fixtures.BroadcastRecipientUntrackedID)
	require.NoError(t, err)
	after := env.DB.OutboundMessage.Query().IDsX(ctx)
	assert.ElementsMatch(t, pruned, after, "no message is sent")
}

// cancelledFigures is the cancelled fixture Broadcast's figures: both its recipients left unsent.
var cancelledFigures = broadcasts.Stats{Recipients: 2, Cancelled: 2}

// cancelledStats is the report's figures of the cancelled Broadcast.
func cancelledStats(t *testing.T, env *testhelper.TestEnv) broadcasts.Stats {
	t.Helper()
	stats, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastCancelledID)
	require.NoError(t, err)
	return stats[fixtures.BroadcastCancelledID]
}

// cancelledRows is the Contacts the cancelled Broadcast's recipients are of and whether its figures
// are frozen.
func cancelledRows(env *testhelper.TestEnv) (recipients []int64, frozen bool) {
	ctx := context.Background()
	rows := env.DB.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastCancelledID)).AllX(ctx)
	recipients = lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
	frozen = env.DB.BroadcastFigure.Query().Where(broadcastfigure.BroadcastID(fixtures.BroadcastCancelledID)).ExistX(ctx)
	return recipients, frozen
}

// A cancelled Broadcast is final (ADR 0150) and is frozen once its Cancel is past the window (ADR
// 0151): its figures, cancelled included, go to its figures row and its rows are deleted. Its Cancel
// is two days old in the fixtures, past a window of one.
func TestPruneMessagesFreezesACancelledBroadcastPastTheWindow(t *testing.T) {
	env, _ := setupRetaining(t, 24*time.Hour)
	ctx := t.Context()
	before := cancelledStats(t, env)
	require.Equal(t, cancelledFigures, before)

	pruneMessages(t, env)

	after := cancelledStats(t, env)
	assert.Equal(t, cancelledFigures, after, "the report reads the frozen row, cancelled included")
	figure, err := env.DB.BroadcastFigure.Query().Where(broadcastfigure.BroadcastID(fixtures.BroadcastCancelledID)).Only(ctx)
	require.NoError(t, err, "its figures are frozen")
	assert.Equal(t, 2, figure.Cancelled)
	assert.NotNil(t, figure.PrunedAt)
	recipients, _ := cancelledRows(env)
	assert.Empty(t, recipients)
}

// The window of a cancelled Broadcast counts from its Cancel (two days ago in the fixtures), not
// from when it was created or its recipients were resolved (four and three days ago): a window of
// three days keeps it.
func TestPruneMessagesLeavesACancelledBroadcastInsideTheWindow(t *testing.T) {
	env, clock := setupRetaining(t, 3*24*time.Hour)
	ctx := t.Context()
	created := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastCancelledID).CreatedAt
	require.Less(t, created, clock.Now().Add(-3*24*time.Hour), "it was created before the window")

	pruneMessages(t, env)

	recipients, frozen := cancelledRows(env)
	assert.False(t, frozen)
	assert.ElementsMatch(t, []int64{fixtures.ContactLiamID, fixtures.ContactEmmaID}, recipients)
	stats := cancelledStats(t, env)
	assert.Equal(t, cancelledFigures, stats)
}

// Umbrella's tracking mix Broadcast (broadcasts.yml) froze with two of its three messages
// untracked (ADR 0120): its figures keep that count, and its opened and clicked over the tracked
// one, once its messages are gone.
func TestAFrozenBroadcastKeepsItsUntrackedCount(t *testing.T) {
	env := setupPastTheWindow(t)
	pruneMessages(t, env)
	left := env.DB.OutboundMessage.Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastUmbrellaTrackingMixID)).IDsX(t.Context())
	require.Empty(t, left, "the tracking mix Broadcast's messages are gone")

	got, err := testhelper.Module[*broadcasts.Module](env).StatsOf(t.Context(), env.DB.Scoped(fixtures.UmbrellaID), fixtures.BroadcastUmbrellaTrackingMixID)
	require.NoError(t, err)

	mix := got[fixtures.BroadcastUmbrellaTrackingMixID]
	assert.Equal(t, 3, mix.Sent)
	assert.Equal(t, 2, mix.Untracked)
	assert.Equal(t, 1, mix.Opened)
	assert.Equal(t, 1, mix.Clicked)
}

// Fixtures (events.yml): a privacy proxy opened the tracking mix Broadcast's tracked message and
// the one whose tracking was withdrawn since; the Broadcast began sending three hours ago.
func TestBroadcastMachineOpensKeepTheTrackedCohortUntilItsEventHorizon(t *testing.T) {
	const retention = 4 * time.Hour
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithConfig(func(c *config.Config) {
		c.EventsRetention = retention
		c.MessagesRetention = time.Hour
	}))
	// The fixtures are dated from FixturesNow, so the horizon is read on that clock.
	clock.Set(env.FixturesNow())
	ctx := t.Context()
	b := testhelper.Module[*broadcasts.Module](env)
	scope := env.DB.Scoped(fixtures.UmbrellaID)
	read := func() *int {
		t.Helper()
		r, err := b.Report(ctx, scope, fixtures.BroadcastUmbrellaTrackingMixID)
		require.NoError(t, err)
		return r.MachineOpenedCount
	}
	now := clock.Now()

	inside := read()
	clock.Advance(2 * time.Hour)
	past := read()
	clock.Set(now)
	_, err := testhelper.Module[*messageretention.UseCase](env).Prune(ctx, fixtures.UmbrellaID, messageretention.Budget)
	require.NoError(t, err)
	left := env.DB.OutboundMessage.Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastUmbrellaTrackingMixID)).IDsX(t.Context())
	require.Empty(t, left, "the tracking mix Broadcast's messages are gone")
	frozen := read()
	clock.Advance(2 * time.Hour)
	frozenPast := read()

	assert.Equal(t, new(1), inside, "the withdrawn message is outside the tracked cohort")
	assert.Nil(t, past, "past the horizon while the message rows still exist")
	assert.Equal(t, new(1), frozen, "pruning keeps the withdrawn message outside the count")
	assert.Nil(t, frozenPast, "the frozen Broadcast keeps its horizon")
}

// A confirmation email past the window is pruned by its kind: Lumon has only two
// (OutboundMessageLumonConfirmation, OutboundMessageLumonBouncedConfirmation), and nothing else
// past the window.
func TestAConfirmationEmailPastTheWindowIsPruned(t *testing.T) {
	env := setupPastTheWindow(t)
	ctx := t.Context()

	pruned, err := testhelper.Module[*messageretention.UseCase](env).Prune(ctx, fixtures.LumonID, messageretention.Budget)

	require.NoError(t, err)
	assert.Equal(t, messageretention.Pruned{Confirmation: 2}, pruned)
	left := env.DB.OutboundMessage.Query().
		Where(outboundmessage.IDIn(fixtures.OutboundMessageLumonConfirmationID, fixtures.OutboundMessageLumonBouncedConfirmationID)).
		IDsX(ctx)
	assert.Empty(t, left)
}
