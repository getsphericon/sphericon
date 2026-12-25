package auditlogretention_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/auditentries"
	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ee/usecase/auditlogretention"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Acme's one fixture entry is on 2026-01-01; Globex's oldest is on 2026-01-02 and the rest are
// from February on.
var febFirst = time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

// retention is the use case under lic, on the clock now, over the env's Audit log.
func retention(env *testhelper.TestEnv, lic *licensekey.License, now func() time.Time) *auditlogretention.UseCase {
	return auditlogretention.New(env.DB, auditentries.NewLog(env.Unscoped, lic, env.Bus), lic, now)
}

// pruneEach is what the job's fan-out does with Prune: one run per Workspace Due lists, summed.
func pruneEach(t *testing.T, u *auditlogretention.UseCase) int {
	t.Helper()
	due, err := u.Due(t.Context())
	require.NoError(t, err)
	var total int
	for _, ws := range due {
		// test writes: Prune is the operation under test: the caller asserts how many audit entries it removed and which stay
		n, err := u.Prune(t.Context(), ws)
		require.NoError(t, err)
		total += n
	}
	return total
}

// entryIDs are the ids of the Workspace's Audit entries, in id order.
func entryIDs(t *testing.T, env *testhelper.TestEnv, ws int64) []int64 {
	t.Helper()
	ids, err := env.DB.Scoped(ws).AuditEntry().Query().Order(auditentry.ByID()).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// Only Audit entries are pruned: no Event is deleted for being old (ADR 0215).
func TestPruneKeepsEveryEvent(t *testing.T) {
	env := eetest.Setup(t)
	before := env.Unscoped.Event.Query().IDsX(t.Context())
	later := time.Now().Add(1000 * 24 * time.Hour)

	removed := pruneEach(t, retention(env, eetest.License(t, licensekey.FeatureRetention), func() time.Time { return later }))

	assert.Positive(t, removed)
	kept := env.Unscoped.Event.Query().IDsX(t.Context())
	assert.ElementsMatch(t, before, kept)
}

func TestPruneRemovesEntriesOlderThanTheWorkspaceRetention(t *testing.T) {
	env := eetest.Setup(t)
	lic := eetest.License(t, licensekey.FeatureRetention)

	u := retention(env, lic, func() time.Time { return febFirst })

	shredderRemoved, err := u.Prune(t.Context(), fixtures.ShredderID)
	require.NoError(t, err)
	globexRemoved, err := u.Prune(t.Context(), fixtures.GlobexID)
	require.NoError(t, err)

	assert.Equal(t, 1, shredderRemoved, "Shredder's one entry is older than its retention")
	shredderLeft := entryIDs(t, env, fixtures.ShredderID)
	globexLeft := entryIDs(t, env, fixtures.GlobexID)
	assert.Empty(t, shredderLeft, "the entry older than the retention is removed")
	assert.Zero(t, globexRemoved)
	assert.Subset(t, globexLeft, []int64{fixtures.GlobexAuditEntryID, fixtures.GlobexAuditIntegrationUpdateID, fixtures.GlobexAuditWebhookCreateID, fixtures.GlobexAuditIntegrationDeleteID, fixtures.GlobexAuditFormulaEntryID},
		"a Workspace with no retention keeps its log")
}

func TestPruneKeepsEntriesInsideTheWindow(t *testing.T) {
	env := eetest.Setup(t)

	removed, err := retention(env, eetest.License(t, licensekey.FeatureRetention), func() time.Time { return febFirst }).Prune(t.Context(), fixtures.KeeperID)

	require.NoError(t, err)
	assert.Zero(t, removed)
	left := entryIDs(t, env, fixtures.KeeperID)
	assert.Equal(t, []int64{fixtures.KeeperAuditEntryID}, left)
}

func TestPrunesNothingWithoutTheRetentionLicense(t *testing.T) {
	env := eetest.Setup(t)

	for _, lic := range []*licensekey.License{nil, eetest.License(t), eetest.License(t, licensekey.FeatureAudit)} {
		removed := pruneEach(t, retention(env, lic, func() time.Time { return febFirst }))
		assert.Zero(t, removed, "nothing is removed")
	}
	left := entryIDs(t, env, fixtures.ShredderID)
	assert.Equal(t, []int64{fixtures.ShredderAuditEntryID}, left)
}

func TestPruneSkipsAWorkspaceInItsDeletionWindow(t *testing.T) {
	env := eetest.Setup(t)

	removed, err := retention(env, eetest.License(t, licensekey.FeatureRetention), func() time.Time { return febFirst }).Prune(t.Context(), fixtures.ShredderDoomedID)

	require.NoError(t, err)
	assert.Zero(t, removed)
	left := entryIDs(t, env, fixtures.ShredderDoomedID)
	assert.Equal(t, []int64{fixtures.ShredderDoomedAuditEntryID}, left, "the entry is older than the window and stays")
}

// An entry older than the client window loses the client's address and user agent and keeps the
// rest; a younger one keeps them. It needs no license: the entries were written under one.
func TestForgetClientsClearsTheAddressOfEntriesOlderThanTheWindow(t *testing.T) {
	env := eetest.Setup(t)
	// 2026-06-01 less 90 days is 2026-03-03: the February and March entries are older.
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	n, err := retention(env, nil, func() time.Time { return now }).ForgetClients(t.Context(), fixtures.GlobexID)

	require.NoError(t, err)
	assert.Equal(t, 2, n, "the integration update and the webhook creation are older than the window")
	log := env.DB.Scoped(fixtures.GlobexID).AuditEntry()
	update := log.Query().Where(auditentry.ID(fixtures.GlobexAuditIntegrationUpdateID)).OnlyX(t.Context())
	assert.Nil(t, update.IP)
	assert.Equal(t, "req-a", *update.RequestID, "the rest of the entry stays")
	webhook := log.Query().Where(auditentry.ID(fixtures.GlobexAuditWebhookCreateID)).OnlyX(t.Context())
	assert.Nil(t, webhook.IP)
	assert.Nil(t, webhook.UserAgent)
	assert.Equal(t, "req-b", *webhook.RequestID)
	young := log.Query().Where(auditentry.ID(fixtures.GlobexAuditIntegrationDeleteID)).OnlyX(t.Context())
	assert.Equal(t, "10.0.0.1", *young.IP)
	assert.Equal(t, "Mozilla/5.0 (fixture delete)", *young.UserAgent)
}

// The job fans out over every Workspace: client details are cleared without the license and in a
// Workspace in its deletion window too, so none is left out.
func TestDueListsEveryWorkspace(t *testing.T) {
	env := eetest.Setup(t)

	due, err := retention(env, nil, time.Now).Due(t.Context())

	require.NoError(t, err)
	assert.Subset(t, due, []int64{fixtures.AcmeID, fixtures.GlobexID, fixtures.BluthID, fixtures.MonarchID},
		"a Workspace without a window, one in its deletion window and a suspended one too")
}

// A Prune that fails does not keep the same Workspace's client details from being cleared: the
// sweep of a Workspace runs both and reports the failure.
func TestASweepWhosePruneFailsStillForgetsTheClients(t *testing.T) {
	env := eetest.Setup(t)
	boom := errors.New("boom")
	env.Unscoped.AuditEntry.Use(failing(ent.OpDelete|ent.OpDeleteOne, boom))
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	err := retention(env, eetest.License(t, licensekey.FeatureRetention), func() time.Time { return now }).Sweep(t.Context(), fixtures.ShredderID)

	require.ErrorIs(t, err, boom)
	old := env.DB.Scoped(fixtures.ShredderID).AuditEntry().Query().Where(auditentry.ID(fixtures.ShredderAuditEntryID)).OnlyX(t.Context())
	assert.Nil(t, old.IP, "the entry the prune failed to remove still loses its client")
}

// A ForgetClients that fails is reported by the sweep after its Prune did its work.
func TestASweepWhoseForgetClientsFailsStillPrunes(t *testing.T) {
	env := eetest.Setup(t)
	boom := errors.New("boom")
	env.Unscoped.AuditEntry.Use(failing(ent.OpUpdate|ent.OpUpdateOne, boom))

	err := retention(env, eetest.License(t, licensekey.FeatureRetention), func() time.Time { return febFirst }).Sweep(t.Context(), fixtures.ShredderID)

	require.ErrorIs(t, err, boom)
	left := entryIDs(t, env, fixtures.ShredderID)
	assert.Empty(t, left, "the prune removed Shredder's one old entry")
}

// failing is an ent hook that fails every mutation of the ops with err.
func failing(ops ent.Op, err error) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if m.Op().Is(ops) {
				return nil, err
			}
			return next.Mutate(ctx, m)
		})
	}
}
