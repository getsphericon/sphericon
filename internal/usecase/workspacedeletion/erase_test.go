package workspacedeletion_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/trackinghostchange"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/blobstore"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
)

// erasedAgo is the moment ago after the deletion of Razed (the fixtures hold it deleted past its window,
// not erased yet, with RazedSecond deleted at the same moment): a test stands the clock of its erase there.
func erasedAgo(t *testing.T, env *testhelper.TestEnv, ago time.Duration) time.Time {
	t.Helper()
	return env.AfterDeletion(t, fixtures.RazedID, ago)
}

// runErase is one erase at the moment at.
func runErase(t *testing.T, env *testhelper.TestEnv, at time.Time) {
	t.Helper()
	clock := func() time.Time { return at }
	m := workspacedeletion.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), testhelper.Module[*images.Module](env), analyticsstore.New(env.Bus, clock), clock)
	// test writes: EraseDue is the operation under test: every caller asserts what it erases and keeps
	_, err := m.EraseDue(t.Context())
	require.NoError(t, err)
}

// rowsOf is the ids of the Workspace's rows of every scoped entity, by the entity's name.
func rowsOf(t *testing.T, env *testhelper.TestEnv, ws int64) map[string][]int64 {
	t.Helper()
	rows := map[string][]int64{}
	for _, e := range ent.ScopedEntities() {
		ids, err := e.IDs(t.Context(), env.DB, ws)
		require.NoError(t, err)
		rows[e.Name] = ids
	}
	return rows
}

// InRazedAll, deleted past its window, holds a row of every scoped entity, so an entity with no erase
// step leaves its rows behind and fails the check.
func TestEraseCoversEveryWorkspaceOwnedEntity(t *testing.T) {
	env := testhelper.Setup(t)
	before := rowsOf(t, env, fixtures.InRazedAllID)
	for _, e := range ent.ScopedEntities() {
		assert.NotEmptyf(t, before[e.Name], "InRazedAll holds a %s row", e.Name)
	}

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))

	for name, ids := range rowsOf(t, env, fixtures.InRazedAllID) {
		assert.Emptyf(t, ids, "%s rows are erased", name)
	}
}

// writeEventAfterContactDelete is an ent hook that, after the first Contact delete of the run, writes an
// Event of Razed: a row written while the erase runs, once, so that the erase of another Workspace
// after Razed's does not write one more behind Razed's tombstone. It adds the id of the Event to written.
func writeEventAfterContactDelete(written *[]int64) ent.Hook {
	return hook.If(func(next ent.Mutator) ent.Mutator {
		return hook.ContactFunc(func(ctx context.Context, m *ent.ContactMutation) (ent.Value, error) {
			v, err := next.Mutate(ctx, m)
			if err != nil || len(*written) > 0 {
				return v, err
			}
			return v, writeRazedEvent(ctx, m.Client(), written)
		})
	}, deletesOf(ent.TypeContact))
}

// writeEventAfterEventDelete is an ent hook that, after Events are deleted, writes another Event of
// Razed, so every pass of the erase finds one more.
func writeEventAfterEventDelete(written *[]int64) ent.Hook {
	return hook.If(func(next ent.Mutator) ent.Mutator {
		return hook.EventFunc(func(ctx context.Context, m *ent.EventMutation) (ent.Value, error) {
			v, err := next.Mutate(ctx, m)
			if err != nil {
				return v, err
			}
			return v, writeRazedEvent(ctx, m.Client(), written)
		})
	}, deletesOf(ent.TypeEvent))
}

// deletesOf is the condition of a delete of the entity typ.
func deletesOf(typ string) hook.Condition {
	return hook.And(hook.HasOp(ent.OpDelete|ent.OpDeleteOne), func(_ context.Context, m ent.Mutation) bool { return m.Type() == typ })
}

// writeRazedEvent writes an Event of Razed and adds its id to written.
func writeRazedEvent(ctx context.Context, client *ent.Client, written *[]int64) error {
	// test writes: a concurrent write simulated inside a hook is the race under test
	e, err := testhelper.UnscopedOf(client).Event.Create().SetWorkspaceID(fixtures.RazedID).SetAction("written.during.erasure").Save(ctx)
	if err != nil {
		return err
	}
	*written = append(*written, e.ID)
	return nil
}

func TestEraseDueLeavesAWorkspaceInsideItsWindow(t *testing.T) {
	env := testhelper.Setup(t)
	before := rowsOf(t, env, fixtures.RazedID)

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow-time.Hour))

	after := rowsOf(t, env, fixtures.RazedID)
	assert.Equal(t, before, after)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
	assert.Nil(t, ws.ErasedAt)
	assert.NotEmpty(t, ws.Name)
}

func TestEraseDueRemovesWhatAWorkspaceOwnedAndKeepsATombstone(t *testing.T) {
	env := testhelper.Setup(t)
	at := erasedAgo(t, env, testhelper.DeletionWindow+time.Hour)
	before := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
	acme := rowsOf(t, env, fixtures.AcmeID)
	razed := rowsOf(t, env, fixtures.RazedID)
	require.Contains(t, razed["SendingDomain"], int64(fixtures.SendingDomainRazedID))
	require.Contains(t, razed["CapturedMessage"], int64(fixtures.CapturedMessageRazedID), "Razed's Test inbox holds a Captured message")

	runErase(t, env, at)

	for name, ids := range rowsOf(t, env, fixtures.RazedID) {
		assert.Emptyf(t, ids, "%s rows are erased", name)
	}
	acmeAfter := rowsOf(t, env, fixtures.AcmeID)
	assert.Equal(t, acme, acmeAfter, "another Workspace is untouched")
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
	assert.True(t, before.CreatedAt.Equal(ws.CreatedAt))
	assert.True(t, before.DiscardedAt.Equal(*ws.DiscardedAt))
	assert.True(t, at.Equal(*ws.ErasedAt))
	assert.Empty(t, ws.Name)
	assert.Nil(t, ws.PostalCountry)
	assert.Nil(t, ws.PostalLine1)
	assert.Nil(t, ws.PostalLine2)
	assert.Nil(t, ws.PostalLine3)
	assert.Nil(t, ws.PostalSublocality)
	assert.Nil(t, ws.PostalLocality)
	assert.Nil(t, ws.PostalRegion)
	assert.Nil(t, ws.PostalPostalCode)

	assert.NotEqual(t, before.CollectKey, ws.CollectKey, "the collect key no longer opens anything")
}

// Every column of a Workspace is named here as kept on the tombstone or cleared by the erasure, so
// a new column has to be classified.
func TestTheTombstoneClassifiesEveryColumn(t *testing.T) {
	kept := []string{
		workspace.FieldID, workspace.FieldCreatedAt, workspace.FieldUpdatedAt, workspace.FieldDiscardedAt, workspace.FieldRevision,
		workspace.FieldErasedAt, workspace.FieldConsentStatedAt, workspace.FieldMarketingEmailArmedAt, workspace.FieldSendCap,
		workspace.FieldSuspendedAt, workspace.FieldSuspendedByKind, workspace.FieldSuspendedByID, workspace.FieldClearedAt,
		workspace.FieldAbuseExempt,
	}
	cleared := []string{
		workspace.FieldName, workspace.FieldCollectKey, workspace.FieldRequireConfirmedOptIn, workspace.FieldConsentStatedBy,
		workspace.FieldConfirmationFromEmail, workspace.FieldConfirmationFromName, workspace.FieldConfirmationSubject,
		workspace.FieldConfirmationIntro, workspace.FieldConfirmationButtonLabel, workspace.FieldConfirmationClosing, workspace.FieldPostalCountry, workspace.FieldPostalLine1, workspace.FieldPostalLine2,
		workspace.FieldPostalLine3, workspace.FieldPostalSublocality, workspace.FieldPostalLocality, workspace.FieldPostalRegion,
		workspace.FieldPostalPostalCode, workspace.FieldRetentionDays, workspace.FieldTimezone, workspace.FieldEngagementTrackingDefault,
		workspace.FieldAuthoritativeOrderFeeds, workspace.FieldReportingCurrency, workspace.FieldAttributionWindowDays,
		workspace.FieldDomainJoinEnabled, workspace.FieldDomainJoinOpenerID, workspace.FieldDomainJoinNotify,
		workspace.FieldRequireTrackerConsent, workspace.FieldLinkIdentityEnabled, workspace.FieldLinkIdentityHosts,
		workspace.FieldSecondFactorRequiredAt, workspace.FieldSuspensionReason,
	}

	assert.ElementsMatch(t, workspace.Columns, slices.Concat(kept, cleared))
}

func TestTheTombstoneKeepsNoTextOrSettingOfTheCustomer(t *testing.T) {
	env := testhelper.Setup(t)

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))

	ws := env.DB.Workspace.GetX(t.Context(), fixtures.RazedSecondID)
	require.NotNil(t, ws.ErasedAt)
	assert.False(t, ws.RequireConfirmedOptIn)
	assert.Nil(t, ws.ConsentStatedBy)
	assert.NotNil(t, ws.ConsentStatedAt)
	assert.Nil(t, ws.ConfirmationFromEmail)
	assert.Nil(t, ws.ConfirmationFromName)
	assert.Nil(t, ws.ConfirmationSubject)
	assert.Nil(t, ws.ConfirmationIntro)
	assert.Nil(t, ws.ConfirmationButtonLabel)
	assert.Nil(t, ws.ConfirmationClosing)
	assert.Nil(t, ws.Timezone)
	assert.Nil(t, ws.ReportingCurrency)
	assert.False(t, ws.DomainJoinEnabled)
	assert.False(t, ws.DomainJoinNotify)
	assert.False(t, ws.RequireTrackerConsent)
	assert.False(t, ws.LinkIdentityEnabled)
	assert.Empty(t, ws.LinkIdentityHosts)
	assert.Nil(t, ws.SecondFactorRequiredAt)
	assert.Nil(t, ws.SuspensionReason)
	assert.NotNil(t, ws.SuspendedAt)
}

func TestEraseDueReleasesTheTrackingHostsAndAdvancesTheFeed(t *testing.T) {
	env := testhelper.Setup(t)
	_, cursor := feedTail(t, env, "")

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))

	removed := env.DB.TrackingHostChange.Query().
		Where(trackinghostchange.WorkspaceID(fixtures.RazedID), trackinghostchange.StateEQ(trackinghost.Removed)).
		AllX(t.Context())
	hosts := lo.Map(removed, func(c *ent.TrackingHostChange, _ int) string { return c.Host })
	assert.ElementsMatch(t, []string{fixtures.TrackingDomainRazedServingHost, fixtures.TrackingDomainRazedRetiredHost}, hosts)

	entries, _ := feedTail(t, env, cursor)
	tomb, found := lo.Find(entries, func(e workspaceoversight.FeedEntry) bool { return e.Workspace.ID == fixtures.RazedID })
	require.True(t, found, "the feed carries Razed's tombstone")
	assert.Equal(t, int64(fixtures.RazedID), tomb.Workspace.ID)
	assert.NotNil(t, tomb.Workspace.ErasedAt)
	assert.NotNil(t, tomb.Workspace.DiscardedAt)
	assert.Empty(t, tomb.Workspace.Name)
	assert.Empty(t, tomb.Owners)
}

// Deleting a row can write another: here deleting one of Razed's Contacts writes an Event, after
// the Events step has run. The erasure settles, so nothing is left behind the tombstone.
func TestEraseDueRemovesRowsWrittenWhileItDeletes(t *testing.T) {
	env := testhelper.Setup(t)
	// The erase deletes in transactions of the bus, whose client runs the bus's hooks only.
	var written []int64
	env.DB.Use(writeEventAfterContactDelete(&written))

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))

	require.NotEmpty(t, written, "deleting Razed's Contacts wrote Events after the Events step")
	left, err := env.Unscoped.Event.Query().Where(event.IDIn(written...)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left, "the Events written while it deleted are erased")
	for name, ids := range rowsOf(t, env, fixtures.RazedID) {
		assert.Emptyf(t, ids, "%s rows are erased", name)
	}
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
	assert.NotNil(t, ws.ErasedAt)
}

// Razed's sent Broadcast is referenced by Outbound messages (RESTRICT), so the erase removes the
// messages before the Broadcast; the other Workspaces keep theirs.
func TestEraseRemovesABroadcastThatHasSentOutboundMessages(t *testing.T) {
	env := testhelper.Setup(t)
	sent := env.DB.Scoped(fixtures.RazedID).OutboundMessage().Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastRazedSentID)).IDsX(t.Context())
	require.ElementsMatch(t, []int64{fixtures.OutboundMessageRazedBroadcastID}, sent)
	acmeBefore := rowsOf(t, env, fixtures.AcmeID)

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))

	razed := rowsOf(t, env, fixtures.RazedID)
	acmeAfter := rowsOf(t, env, fixtures.AcmeID)
	assert.Empty(t, razed["Broadcast"])
	assert.Empty(t, razed["OutboundMessage"])
	assert.Equal(t, acmeBefore, acmeAfter)
}

func TestASecondEraseRunChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	at := erasedAgo(t, env, testhelper.DeletionWindow+time.Hour)
	runErase(t, env, at)
	_, cursor := feedTail(t, env, "")
	hostLog := env.DB.TrackingHostChange.Query().IDsX(t.Context())
	first := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)

	runErase(t, env, at)

	entries, _ := feedTail(t, env, cursor)
	hostLogAfter := env.DB.TrackingHostChange.Query().IDsX(t.Context())
	second := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
	assert.Empty(t, entries, "the feed does not move")
	assert.ElementsMatch(t, hostLog, hostLogAfter)
	assert.True(t, first.ErasedAt.Equal(*second.ErasedAt))
}

// feedTail reads the Workspace feed after cursor to its end, page by page, and returns its entries and
// the cursor of the end.
func feedTail(t *testing.T, env *testhelper.TestEnv, cursor string) (entries []workspaceoversight.FeedEntry, next string) {
	t.Helper()
	for {
		page, err := testhelper.Module[*ee.Edition](env).Staff.WorkspaceFeed(t.Context(), cursor, 200)
		require.NoError(t, err)
		entries, cursor = append(entries, page.Items...), page.NextCursor
		if !page.HasMore {
			return entries, cursor
		}
	}
}

// bounceIn publishes a hard bounce of address in the Workspace through the bus, which queues its
// webhooks fan-out as any producer's publish does.
func bounceIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address string) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(t.Context(), &sendingevents.MessageDelivery{
			Action: systemevent.EmailBounced, WorkspaceID: workspaceID, Email: address,
			BounceKind: systemevent.BounceKindHard, DedupID: fmt.Sprintf("bounce-%d", workspaceID),
		})
	}))
}

// workspacesOfJobs is the Workspace each queued job of kind names, oldest first.
func workspacesOfJobs(t *testing.T, env *testhelper.TestEnv, kind string) []int64 {
	t.Helper()
	return lo.Map(env.JobsOf(t, kind), func(args map[string]any, _ int) int64 {
		id, _ := args[jobkind.WorkspaceArg].(float64)
		return int64(id)
	})
}

// The queue keeps a job's args, which carry personal data (an event's address, a webhook's body),
// for days after it ran, and a waiting job still runs: the erase removes every job of the
// Workspace with its rows, waiting, scheduled and discarded alike. A running one is left to
// finish, and another Workspace's jobs and the Instance's stay.
func TestEraseDueRemovesTheWorkspacesJobs(t *testing.T) {
	env := testhelper.Setup(t)
	at := erasedAgo(t, env, testhelper.DeletionWindow+time.Hour)
	later := at.Add(7 * 24 * time.Hour)
	for _, ws := range []int64{fixtures.RazedID, fixtures.AcmeID} {
		bounceIn(t, env, ws, "bounced@example.com")
		env.EnqueueDiscardedJob(t, jobs.DeliverWebhookArgs{WorkspaceID: ws, EndpointID: 1, DeliveryID: "d"})
		env.EnqueueScheduledJob(t, broadcasts.SendArgs{WorkspaceID: ws, BroadcastID: 1}, later)
	}
	env.EnqueueRunningJob(t, automations.RunStepArgs{WorkspaceID: fixtures.RazedID, RunID: 1})
	env.EnqueueJob(t, jobs.PruneReceiptsArgs{})
	queuedFanOuts := workspacesOfJobs(t, env, jobs.WebhookEventArgs{}.Kind())
	require.Equal(t, []int64{fixtures.RazedID, fixtures.RazedID, fixtures.AcmeID, fixtures.AcmeID}, queuedFanOuts, "each bounce queues both the observation and the Suppression")

	runErase(t, env, at)

	fanOuts := workspacesOfJobs(t, env, jobs.WebhookEventArgs{}.Kind())
	deliveries := workspacesOfJobs(t, env, jobs.DeliverWebhookArgs{}.Kind())
	sends := workspacesOfJobs(t, env, broadcasts.SendArgs{}.Kind())
	steps := workspacesOfJobs(t, env, automations.RunStepArgs{}.Kind())
	prunes := lo.Map(env.JobRowsOf(t, jobs.PruneReceiptsArgs{}.Kind()), func(j *rivertype.JobRow, _ int) rivertype.JobState { return j.State })
	assert.Equal(t, []int64{fixtures.AcmeID, fixtures.AcmeID}, fanOuts)
	assert.Equal(t, []int64{fixtures.AcmeID}, deliveries, "a discarded delivery goes")
	assert.Equal(t, []int64{fixtures.AcmeID}, sends, "a scheduled send goes")
	assert.Equal(t, []int64{fixtures.RazedID}, steps, "a running job is left to finish")
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateAvailable}, prunes, "a job of the Instance stays")
}

// lateOpen is a webhook fan-out a worker fetched before erasure and runs afterward.
func lateOpen(t *testing.T, workspaceID int64) jobs.WebhookEventArgs {
	t.Helper()
	data, err := json.Marshal(&sendingevents.EmailEngagement{
		Action: systemevent.EmailOpened, WorkspaceID: workspaceID, Email: "late@example.com",
	})
	require.NoError(t, err)
	return jobs.WebhookEventArgs{
		ID: fmt.Sprintf("late-%d", workspaceID), Name: systemevent.EmailOpened, Version: 1, WorkspaceID: workspaceID, Data: data,
	}
}

// A worker cancels a fan-out after Workspace erasure. The live Workspace's endpoint still gets a delivery.
func TestAJobOfAnErasedWorkspaceWritesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	env.EnqueueJob(t, lateOpen(t, fixtures.InErasedID))
	env.EnqueueJob(t, lateOpen(t, fixtures.AcmeID))

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	states := lo.Map(env.JobRowsOf(t, jobs.WebhookEventArgs{}.Kind()), func(j *rivertype.JobRow, _ int) rivertype.JobState { return j.State })
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateCancelled, rivertype.JobStateCompleted}, states)
	deliveries := workspacesOfJobs(t, env, jobs.DeliverWebhookArgs{}.Kind())
	assert.Equal(t, []int64{fixtures.AcmeID}, deliveries)
}

// eraseWith is one erase at the moment at whose image library is imgs.
func eraseWith(t *testing.T, env *testhelper.TestEnv, imgs *images.Module, at time.Time) error {
	t.Helper()
	clock := func() time.Time { return at }
	// test writes: EraseDue is the operation under test: the caller asserts the refusal when storage is down
	_, err := workspacedeletion.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), imgs, analyticsstore.New(env.Bus, clock), clock).EraseDue(t.Context())
	return err
}

// downStorage is a storage that refuses every delete, as one that is down does: a closed bucket.
func downStorage(t *testing.T) *images.Module {
	t.Helper()
	bucket, err := blobstore.Open(t.Context(), "mem://", 1)
	require.NoError(t, err)
	require.NoError(t, bucket.Close())
	return images.New(bucket, 1024)
}

// The erase transaction makes no object store call: it queues the deletion of the batch's keys, so
// a storage that is down does not hold the erase, and the files go when the job runs. The fixture Images
// of Razed and InRazedAll, the two Workspaces past their window, are stored.
func TestEraseQueuesTheDeletionOfTheImageFilesAndCallsNoStorage(t *testing.T) {
	env := testhelper.Setup(t)
	working := testhelper.Module[*images.Module](env)

	err := eraseWith(t, env, downStorage(t), erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))
	erased := env.DB.Workspace.GetX(t.Context(), fixtures.RazedID)
	left := rowsOf(t, env, fixtures.RazedID)["Image"]
	queued := env.JobsOf(t, images.DeleteFilesArgs{}.Kind())
	_, stored := working.Open(t.Context(), fixtures.ImageRazedBannerKey)

	require.NoError(t, err)
	assert.NotNil(t, erased.ErasedAt)
	assert.Empty(t, left)
	assert.Contains(t, queued, map[string]any{"keys": []any{fixtures.ImageRazedBannerKey}}, "Razed's file is queued for deletion")
	assert.Contains(t, queued, map[string]any{"keys": []any{fixtures.ImageInRazedAllKey}}, "InRazedAll's file is queued for deletion")
	require.NoError(t, stored, "the file stays until the job runs")

	env.PerformEnqueuedJobs(t, images.DeleteFilesArgs{})
	_, gone := working.Open(t.Context(), fixtures.ImageRazedBannerKey)
	assert.ErrorIs(t, gone, images.ErrNotFound)
}

// The Contacts an erase deletes are counted as erased by the Instance, as many as the rows it
// deleted, and only once their batch committed.
func TestEraseCountsTheContactsItDeletesAsErasedByTheInstance(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := env.Unscoped.Contact.Query().IDs(t.Context())
	require.NoError(t, err)
	metricstest.StartMetrics(t)

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))

	after, err := env.Unscoped.Contact.Query().IDs(t.Context())
	require.NoError(t, err)
	gone := lo.Without(before, after...)
	value := metricstest.ScrapeMetrics(t).Reader(t)
	erased := value("contacts_writes_total", map[string]string{"op": "erased", "origin": "instance"})
	assert.NotEmpty(t, gone, "the erase deletes Contacts")
	// one erased write per deleted Contact
	each := lo.Map(gone, func(int64, int) float64 { return 1 })
	assert.InDelta(t, lo.Sum(each), erased, 0)
}

// A Workspace's final erasure leaves one removal for the Analytics store, naming no subject (ADR
// 0347); one that is not erased, inside its window, leaves none.
func TestEraseDueLeavesOneRemovalOfTheWorkspaceAndOnlyOnceErased(t *testing.T) {
	env := testhelper.Setup(t)
	removals := func() []*ent.AnalyticsRemoval {
		return env.Unscoped.AnalyticsRemoval.Query().Where(analyticsremoval.WorkspaceID(fixtures.RazedID)).AllX(t.Context())
	}

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow-time.Hour))
	assert.Empty(t, removals(), "a Workspace inside its window is not erased")

	runErase(t, env, erasedAgo(t, env, testhelper.DeletionWindow+time.Hour))
	subjects := lo.Map(removals(), func(r *ent.AnalyticsRemoval, _ int) *int64 { return r.SubjectID })
	assert.Equal(t, []*int64{nil}, subjects, "one removal of the whole Workspace, none of the rows it deleted")
}
