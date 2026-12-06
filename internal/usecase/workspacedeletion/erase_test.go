package workspacedeletion_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gocloud.dev/blob"

	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/trackinghostchange"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/blobstore"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// deleteUmbrella puts Umbrella into its deletion window, deleted ago before now.
func deleteUmbrella(t *testing.T, env *testhelper.TestEnv, ago time.Duration) {
	t.Helper()
	env.DeleteWorkspace(t, fixtures.UmbrellaID, now.Add(-ago))
}

// runErase is one erase at now.
func runErase(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	clock := func() time.Time { return now }
	m := workspacedeletion.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), testhelper.Module[*images.Module](env), clock)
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

// rowsOfAll is the rows of every entity across every Workspace of the fixtures.
func rowsOfAll(t *testing.T, env *testhelper.TestEnv) map[string][]int64 {
	t.Helper()
	workspaceIDs := env.DB.Workspace.Query().IDsX(t.Context())
	rows := map[string][]int64{}
	for _, ws := range workspaceIDs {
		for name, ids := range rowsOf(t, env, ws) {
			rows[name] = append(rows[name], ids...)
		}
	}
	return rows
}

// Every Workspace of the fixtures is erased, so an entity with no step leaves its rows behind.
// The fixtures hold rows of every scoped entity, which the first check requires.
func TestEraseCoversEveryWorkspaceOwnedEntity(t *testing.T) {
	env := testhelper.Setup(t)
	env.Feed(t, func(tx *ent.Client) error {
		return tx.Workspace.Update().SetDiscardedAt(now.Add(-testhelper.DeletionWindow - time.Hour)).Exec(t.Context())
	})
	before := rowsOfAll(t, env)
	for _, e := range ent.ScopedEntities() {
		assert.NotEmptyf(t, before[e.Name], "the fixtures hold a %s row", e.Name)
	}

	runErase(t, env)

	for name, ids := range rowsOfAll(t, env) {
		assert.Emptyf(t, ids, "%s rows are erased", name)
	}
}

// writeEventAfterContactDelete is an ent hook that, after a Contact is deleted, writes an Event of
// Initech: a row written while the erase runs. It adds the id of every Event it writes to written.
func writeEventAfterContactDelete(written *[]int64) ent.Hook {
	return hook.If(func(next ent.Mutator) ent.Mutator {
		return hook.ContactFunc(func(ctx context.Context, m *ent.ContactMutation) (ent.Value, error) {
			v, err := next.Mutate(ctx, m)
			if err != nil {
				return v, err
			}
			return v, writeInitechEvent(ctx, m.Client(), written)
		})
	}, deletesOf(ent.TypeContact))
}

// writeEventAfterEventDelete is an ent hook that, after Events are deleted, writes another Event of
// Initech, so every pass of the erase finds one more.
func writeEventAfterEventDelete(written *[]int64) ent.Hook {
	return hook.If(func(next ent.Mutator) ent.Mutator {
		return hook.EventFunc(func(ctx context.Context, m *ent.EventMutation) (ent.Value, error) {
			v, err := next.Mutate(ctx, m)
			if err != nil {
				return v, err
			}
			return v, writeInitechEvent(ctx, m.Client(), written)
		})
	}, deletesOf(ent.TypeEvent))
}

// deletesOf is the condition of a delete of the entity typ.
func deletesOf(typ string) hook.Condition {
	return hook.And(hook.HasOp(ent.OpDelete|ent.OpDeleteOne), func(_ context.Context, m ent.Mutation) bool { return m.Type() == typ })
}

// writeInitechEvent writes an Event of Initech and adds its id to written.
func writeInitechEvent(ctx context.Context, client *ent.Client, written *[]int64) error {
	// test writes: a concurrent write simulated inside a hook is the race under test
	e, err := client.Event.Create().SetWorkspaceID(fixtures.InitechID).SetAction("written.during.erasure").Save(ctx)
	if err != nil {
		return err
	}
	*written = append(*written, e.ID)
	return nil
}

func TestEraseDueLeavesAWorkspaceInsideItsWindow(t *testing.T) {
	env := testhelper.Setup(t)
	deleteUmbrella(t, env, testhelper.DeletionWindow-time.Hour)
	before := rowsOf(t, env, fixtures.UmbrellaID)

	runErase(t, env)

	after := rowsOf(t, env, fixtures.UmbrellaID)
	assert.Equal(t, before, after)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)
	assert.Nil(t, ws.ErasedAt)
	assert.NotEmpty(t, ws.Name)
}

func TestEraseDueRemovesWhatAWorkspaceOwnedAndKeepsATombstone(t *testing.T) {
	env := testhelper.Setup(t)
	deleteUmbrella(t, env, testhelper.DeletionWindow+time.Hour)
	before := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)
	acme := rowsOf(t, env, fixtures.AcmeID)
	umbrella := rowsOf(t, env, fixtures.UmbrellaID)
	require.Contains(t, umbrella["SendingDomain"], int64(fixtures.SendingDomainUmbrellaID))
	require.Contains(t, umbrella["CapturedMessage"], int64(fixtures.CapturedMessageUmbrellaID), "Umbrella's Test inbox holds a Captured message")

	runErase(t, env)

	for name, ids := range rowsOf(t, env, fixtures.UmbrellaID) {
		assert.Emptyf(t, ids, "%s rows are erased", name)
	}
	acmeAfter := rowsOf(t, env, fixtures.AcmeID)
	assert.Equal(t, acme, acmeAfter, "another Workspace is untouched")
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)
	assert.True(t, before.CreatedAt.Equal(ws.CreatedAt))
	assert.True(t, before.DiscardedAt.Equal(*ws.DiscardedAt))
	assert.True(t, now.Equal(*ws.ErasedAt))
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

func TestEraseDueReleasesTheTrackingHostsAndAdvancesTheFeed(t *testing.T) {
	env := testhelper.Setup(t)
	deleteUmbrella(t, env, testhelper.DeletionWindow+time.Hour)
	_, cursor := feedTail(t, env, "")

	runErase(t, env)

	removed := env.DB.TrackingHostChange.Query().
		Where(trackinghostchange.WorkspaceID(fixtures.UmbrellaID), trackinghostchange.StateEQ(trackinghostchange.StateRemoved)).
		AllX(t.Context())
	hosts := lo.Map(removed, func(c *ent.TrackingHostChange, _ int) string { return c.Host })
	assert.ElementsMatch(t, []string{fixtures.TrackingDomainServingHost, fixtures.TrackingDomainRetiredHost}, hosts)

	entries, _ := feedTail(t, env, cursor)
	fed := lo.Map(entries, func(e workspaceoversight.FeedEntry, _ int) int64 { return e.Workspace.ID })
	require.Equal(t, []int64{fixtures.UmbrellaID}, fed)
	tomb := entries[0]
	assert.Equal(t, int64(fixtures.UmbrellaID), tomb.Workspace.ID)
	assert.NotNil(t, tomb.Workspace.ErasedAt)
	assert.NotNil(t, tomb.Workspace.DiscardedAt)
	assert.Empty(t, tomb.Workspace.Name)
	assert.Empty(t, tomb.Owners)
}

// Deleting a row can write another: here deleting one of Initech's Contacts writes an Event, after
// the Events step has run. The erasure settles, so nothing is left behind the tombstone.
func TestEraseDueRemovesRowsWrittenWhileItDeletes(t *testing.T) {
	env := testhelper.Setup(t)
	env.DeleteWorkspace(t, fixtures.InitechID, now.Add(-testhelper.DeletionWindow-time.Hour))
	// The erase deletes in transactions of the bus, whose client runs the bus's hooks only.
	var written []int64
	env.Bus.Use(writeEventAfterContactDelete(&written))

	runErase(t, env)

	require.NotEmpty(t, written, "deleting Initech's Contacts wrote Events after the Events step")
	left, err := env.DB.Event.Query().Where(event.IDIn(written...)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left, "the Events written while it deleted are erased")
	for name, ids := range rowsOf(t, env, fixtures.InitechID) {
		assert.Emptyf(t, ids, "%s rows are erased", name)
	}
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.InitechID)
	assert.NotNil(t, ws.ErasedAt)
}

// Initech's sent Broadcast is referenced by Outbound messages (RESTRICT), so the erase removes the
// messages before the Broadcast; the other Workspaces keep theirs.
func TestEraseRemovesABroadcastThatHasSentOutboundMessages(t *testing.T) {
	env := testhelper.Setup(t)
	env.DeleteWorkspace(t, fixtures.InitechID, now.Add(-testhelper.DeletionWindow-time.Hour))
	sent := env.DB.Scoped(fixtures.InitechID).OutboundMessage().Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastInitechID)).IDsX(t.Context())
	require.ElementsMatch(t, []int64{fixtures.OutboundMessageErasableBroadcastID, fixtures.OutboundMessageBystanderID, fixtures.OutboundMessageMovedOriginID}, sent)
	acmeBefore := rowsOf(t, env, fixtures.AcmeID)

	runErase(t, env)

	initech := rowsOf(t, env, fixtures.InitechID)
	acmeAfter := rowsOf(t, env, fixtures.AcmeID)
	assert.Empty(t, initech["Broadcast"])
	assert.Empty(t, initech["OutboundMessage"])
	assert.Equal(t, acmeBefore, acmeAfter)
}

func TestASecondEraseRunChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	deleteUmbrella(t, env, testhelper.DeletionWindow+time.Hour)
	runErase(t, env)
	_, cursor := feedTail(t, env, "")
	hostLog := env.DB.TrackingHostChange.Query().IDsX(t.Context())
	first := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)

	runErase(t, env)

	entries, _ := feedTail(t, env, cursor)
	hostLogAfter := env.DB.TrackingHostChange.Query().IDsX(t.Context())
	second := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)
	assert.Empty(t, entries, "the feed does not move")
	assert.ElementsMatch(t, hostLog, hostLogAfter)
	assert.True(t, first.ErasedAt.Equal(*second.ErasedAt))
}

// feedTail reads the Workspace feed after cursor and returns its entries and the next cursor.
func feedTail(t *testing.T, env *testhelper.TestEnv, cursor string) (entries []workspaceoversight.FeedEntry, next string) {
	t.Helper()
	page, err := testhelper.Module[*workspaceoversight.Module](env).WorkspaceFeed(t.Context(), cursor, 200)
	require.NoError(t, err)
	return page.Items, page.NextCursor
}

// bounceIn publishes a hard bounce of address in the Workspace through the bus, which queues its
// webhooks fan-out as any producer's publish does.
func bounceIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address string) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(t.Context(), &events.EmailDelivery{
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
	deleteUmbrella(t, env, testhelper.DeletionWindow+time.Hour)
	later := now.Add(7 * 24 * time.Hour)
	for _, ws := range []int64{fixtures.UmbrellaID, fixtures.AcmeID} {
		bounceIn(t, env, ws, "bounced@example.com")
		env.EnqueueDiscardedJob(t, jobs.DeliverWebhookArgs{WorkspaceID: ws, EndpointID: 1, EventName: systemevent.EmailBounced, DeliveryID: "d", Body: []byte(`{"data":{"email":"bounced@example.com"}}`)})
		env.EnqueueScheduledJob(t, broadcasts.SendArgs{WorkspaceID: ws, BroadcastID: 1}, later)
	}
	env.EnqueueRunningJob(t, automations.RunStepArgs{WorkspaceID: fixtures.UmbrellaID, RunID: 1})
	env.EnqueueJob(t, jobs.PruneEventsArgs{})
	queuedFanOuts := workspacesOfJobs(t, env, jobs.WebhookEventArgs{}.Kind())
	require.Equal(t, []int64{fixtures.UmbrellaID, fixtures.AcmeID}, queuedFanOuts, "the publish queued the webhooks fan-out")

	runErase(t, env)

	fanOuts := workspacesOfJobs(t, env, jobs.WebhookEventArgs{}.Kind())
	deliveries := workspacesOfJobs(t, env, jobs.DeliverWebhookArgs{}.Kind())
	sends := workspacesOfJobs(t, env, broadcasts.SendArgs{}.Kind())
	steps := workspacesOfJobs(t, env, automations.RunStepArgs{}.Kind())
	prunes := lo.Map(env.JobRowsOf(t, jobs.PruneEventsArgs{}.Kind()), func(j *rivertype.JobRow, _ int) rivertype.JobState { return j.State })
	assert.Equal(t, []int64{fixtures.AcmeID}, fanOuts)
	assert.Equal(t, []int64{fixtures.AcmeID}, deliveries, "a discarded delivery goes")
	assert.Equal(t, []int64{fixtures.AcmeID}, sends, "a scheduled send goes")
	assert.Equal(t, []int64{fixtures.UmbrellaID}, steps, "a running job is left to finish")
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateAvailable}, prunes, "a job of the Instance stays")
}

// lateOpen is a webhook fan-out a worker fetched before erasure and runs afterward.
func lateOpen(t *testing.T, workspaceID int64) jobs.WebhookEventArgs {
	t.Helper()
	data, err := json.Marshal(&events.EmailEngagement{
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
	deleteUmbrella(t, env, testhelper.DeletionWindow+time.Hour)
	runErase(t, env)
	env.EnqueueJob(t, lateOpen(t, fixtures.UmbrellaID))
	env.EnqueueJob(t, lateOpen(t, fixtures.AcmeID))

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})

	states := lo.Map(env.JobRowsOf(t, jobs.WebhookEventArgs{}.Kind()), func(j *rivertype.JobRow, _ int) rivertype.JobState { return j.State })
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateCancelled, rivertype.JobStateCompleted}, states)
	deliveries := workspacesOfJobs(t, env, jobs.DeliverWebhookArgs{}.Kind())
	assert.Equal(t, []int64{fixtures.AcmeID}, deliveries)
}

// eraseWith is one erase at now whose image library is imgs.
func eraseWith(t *testing.T, env *testhelper.TestEnv, imgs *images.Module) error {
	t.Helper()
	clock := func() time.Time { return now }
	_, err := workspacedeletion.New(env.DB, env.Bus, workspaces.New(env.DB, env.Bus, clock), imgs, clock).EraseDue(t.Context())
	return err
}

// openBucket opens the storage of url.
func openBucket(t *testing.T, url string) *blob.Bucket {
	t.Helper()
	bucket, err := blobstore.Open(t.Context(), url, 1)
	require.NoError(t, err)
	return bucket
}

// A stored file that fails to go keeps the Workspace pending its erase, with the Image's row that
// names the file; the next erase deletes the file and finishes.
func TestAFileThatFailsToGoIsRetriedByTheNextErase(t *testing.T) {
	env := testhelper.Setup(t)
	storage := "file://" + t.TempDir()
	refusing := openBucket(t, storage)
	img, err := images.New(refusing, 1024).Upload(t.Context(), env.DB.Scoped(fixtures.UmbrellaID), images.UploadInput{
		File:         strings.NewReader("\x89PNG\r\n\x1a\nnot really pixels"),
		MembershipID: fixtures.UmbrellaRitaMembershipID,
		Base:         images.OnRoute("http://localhost:3000"),
	})
	require.NoError(t, err)
	// A closed bucket refuses every delete, as a storage that is down does.
	require.NoError(t, refusing.Close())
	deleteUmbrella(t, env, testhelper.DeletionWindow+time.Hour)

	failed := eraseWith(t, env, images.New(refusing, 1024))
	pending := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)
	kept := rowsOf(t, env, fixtures.UmbrellaID)["Image"]
	reopened := openBucket(t, storage)
	defer cleanup.Close(reopened, "the reopened storage")
	working := images.New(reopened, 1024)
	retried := eraseWith(t, env, working)
	erased := env.DB.Workspace.GetX(t.Context(), fixtures.UmbrellaID)
	left := rowsOf(t, env, fixtures.UmbrellaID)["Image"]
	_, gone := working.Open(t.Context(), img.Key)

	require.Error(t, failed)
	assert.Nil(t, pending.ErasedAt)
	assert.Equal(t, []int64{img.ID}, kept)
	require.NoError(t, retried)
	assert.NotNil(t, erased.ErasedAt)
	assert.Empty(t, left)
	assert.ErrorIs(t, gone, images.ErrNotFound)
}
