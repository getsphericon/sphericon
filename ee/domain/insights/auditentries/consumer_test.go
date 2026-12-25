package auditentries_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	eejobs "github.com/getsphericon/sphericon/ee/jobs"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// recordEntry records an Audit entry of a User in Initech through the seam, as an audited change
// does.
func recordEntry(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		return events.RecordAudit(t.Context(), pub, &events.AuditEntry{
			WorkspaceID: fixtures.InitechID, Actor: events.Actor{Kind: events.ActorUser, ID: "7", Name: "Mary"},
			Action: "segment.update", TargetType: segment.Label, TargetID: "11",
		})
	}))
}

// entryKeys are the keys (the event ids) of Initech's stored Audit entries of the change
// recordEntry records.
func entryKeys(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	keys, err := env.Unscoped.AuditEntry.Query().
		Where(auditentry.WorkspaceID(fixtures.InitechID), auditentry.Action("segment.update"), auditentry.TargetID("11")).
		Select(auditentry.FieldEntryKey).
		Strings(t.Context())
	require.NoError(t, err)
	return keys
}

// envelopeNames are the event names of the queued envelopes.
func envelopeNames(queued []events.Envelope) []string {
	return lo.Map(queued, func(e events.Envelope, _ int) string { return e.Name })
}

// An audited change inserts one audit job; working it stores the Audit entry once, also when
// river retries the job.
func TestAnAuditedChangeIsStoredOnceThroughItsJob(t *testing.T) {
	env := eetest.Setup(t)
	recordEntry(t, env)
	queued := env.EventJobs(t, eejobs.EntryEventArgs{}.Kind())
	names := envelopeNames(queued)
	require.Equal(t, []string{events.NameAuditEntry}, names)

	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)
	env.RetryJobs(t, eetest.EditionJobs...)
	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)

	stored := entryKeys(t, env)
	assert.Equal(t, []string{queued[0].ID}, stored)
}

// Without the audit license the job is worked and stores nothing.
func TestAnUnlicensedInstanceStoresNoAuditEntry(t *testing.T) {
	env := eetest.Setup(t, eetest.WithoutLicense())
	recordEntry(t, env)
	queued := env.EventJobs(t, eejobs.EntryEventArgs{}.Kind())
	names := envelopeNames(queued)
	require.Equal(t, []string{events.NameAuditEntry}, names, "the job is queued whatever the license")

	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)

	stored := entryKeys(t, env)
	assert.Empty(t, stored)
}
