package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/ruleversion"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// refusedBy holds err to be the database's refusal by the foreign key name, a fault: no
// ErrNotInWorkspace, which a client's request could cause, and no constraint a writer declared.
func refusedBy(t *testing.T, err error, key string) {
	t.Helper()
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	require.True(t, ok, "the database's own error: %v", err)
	assert.Equal(t, pgerrcode.ForeignKeyViolation, pgErr.Code)
	assert.Equal(t, key, pgErr.ConstraintName)
	assert.NotErrorIs(t, err, ent.ErrNotInWorkspace)
}

// The database refuses an Enrollment whose version belongs to another Automation than the one it
// names (ADR 0250), and takes the same Enrollment on a version of its own.
func TestTheDatabaseRefusesAnEnrollmentWhoseVersionBelongsToAnotherAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	run, err := env.Unscoped.AutomationRun.Query().WithVersion().First(ctx)
	require.NoError(t, err)
	foreign, err := env.Unscoped.AutomationVersion.Query().
		Where(automationversion.WorkspaceID(run.WorkspaceID), automationversion.AutomationIDNEQ(run.AutomationID)).First(ctx)
	require.NoError(t, err)
	enroll := func(versionID int64, ordinal int) error {
		// test writes: the Enrollment the database accepts or refuses is the operation under test.
		return env.Unscoped.AutomationRun.Create().
			SetWorkspaceID(run.WorkspaceID).SetAutomationID(run.AutomationID).SetContactID(run.ContactID).
			SetVersionID(versionID).SetOrdinal(ordinal).SetProgressState(automationrun.ProgressStateCompleted).Exec(ctx)
	}

	// The refusal aborts the transaction the test runs in, so it comes last.
	accepted := enroll(run.VersionID, run.Ordinal+1000)
	refused := enroll(foreign.ID, run.Ordinal+2000)

	refusedBy(t, refused, "automation_runs_version_id_owner")
	require.NoError(t, accepted)
}

// The database refuses a Firing whose version belongs to another Rule than the one it names.
func TestTheDatabaseRefusesAFiringWhoseVersionBelongsToAnotherRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	firing, err := env.Unscoped.RuleFiring.Query().First(ctx)
	require.NoError(t, err)
	foreign, err := env.Unscoped.RuleVersion.Query().
		Where(ruleversion.WorkspaceID(firing.WorkspaceID), ruleversion.RuleIDNEQ(firing.RuleID)).First(ctx)
	require.NoError(t, err)
	fire := func(versionID int64, source string) error {
		// test writes: the Firing the database accepts or refuses is the operation under test.
		return env.Unscoped.RuleFiring.Create().
			SetWorkspaceID(firing.WorkspaceID).SetRuleID(firing.RuleID).SetContactID(firing.ContactID).
			SetAction(firing.Action).SetSourceID(source).SetVersionID(versionID).Exec(ctx)
	}

	// The refusal aborts the transaction the test runs in, so it comes last.
	accepted := fire(firing.VersionID, "owner-key-accepted")
	refused := fire(foreign.ID, "owner-key-refused")

	refusedBy(t, refused, "rule_firings_version_id_owner")
	require.NoError(t, accepted)
}
