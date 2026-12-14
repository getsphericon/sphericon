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
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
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

// messageOf finds a stored message that names a recipient and an Enrollment, to copy.
func messageOf(t *testing.T, env *testhelper.TestEnv, where ...predicate.OutboundMessage) *ent.OutboundMessage {
	t.Helper()
	m, err := env.Unscoped.OutboundMessage.Query().Where(where...).First(t.Context())
	require.NoError(t, err, "a message fixture")
	return m
}

// The database refuses a message whose recipient belongs to another Broadcast than the one it names.
func TestTheDatabaseRefusesAMessageWhoseRecipientBelongsToAnotherBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	msg := messageOf(t, env, outboundmessage.BroadcastRecipientIDNotNil(), outboundmessage.BroadcastIDNotNil())
	foreign, err := env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.WorkspaceID(msg.WorkspaceID), broadcastrecipient.BroadcastIDNEQ(*msg.BroadcastID)).First(ctx)
	require.NoError(t, err)

	// test writes: the reference the database refuses is the operation under test.
	err = env.Unscoped.OutboundMessage.UpdateOneID(msg.ID).SetBroadcastRecipientID(foreign.ID).Exec(ctx)

	refusedBy(t, err, "outbound_messages_broadcast_recipient_id_owner")
}

// The database refuses a message whose Enrollment belongs to another Automation than the one it names.
func TestTheDatabaseRefusesAMessageWhoseEnrollmentBelongsToAnotherAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	msg := messageOf(t, env, outboundmessage.AutomationRunIDNotNil(), outboundmessage.AutomationIDNotNil())
	foreign, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.WorkspaceID(msg.WorkspaceID), automationrun.AutomationIDNEQ(*msg.AutomationID)).First(ctx)
	require.NoError(t, err)

	// test writes: the reference the database refuses is the operation under test.
	err = env.Unscoped.OutboundMessage.UpdateOneID(msg.ID).SetAutomationRunID(foreign.ID).Exec(ctx)

	refusedBy(t, err, "outbound_messages_automation_run_id_owner")
}

// Deleting a Broadcast recipient clears the message's recipient column and nothing else: it keeps its
// Broadcast, which the owner key does not clear with it.
func TestDeletingARecipientKeepsTheBroadcastOfItsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	msg := messageOf(t, env, outboundmessage.BroadcastRecipientIDNotNil(), outboundmessage.BroadcastIDNotNil())

	// test writes: the delete of the parent is the operation under test.
	require.NoError(t, env.Unscoped.BroadcastRecipient.DeleteOneID(*msg.BroadcastRecipientID).Exec(ctx))

	after, err := env.Unscoped.OutboundMessage.Get(ctx, msg.ID)
	require.NoError(t, err)
	assert.Nil(t, after.BroadcastRecipientID)
	assert.Equal(t, msg.BroadcastID, after.BroadcastID)
}

// Deleting an Enrollment that a message names is refused (ADR 0246: its column is exported, so no key
// clears it); the message keeps its Automation and its Enrollment.
func TestDeletingAnEnrollmentOfAMessageIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	msg := messageOf(t, env, outboundmessage.AutomationRunIDNotNil(), outboundmessage.AutomationIDNotNil())

	// test writes: the delete of the parent is the operation under test.
	err := env.Unscoped.AutomationRun.DeleteOneID(*msg.AutomationRunID).Exec(ctx)

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	require.True(t, ok, "the database's own error: %v", err)
	assert.Equal(t, pgerrcode.RestrictViolation, pgErr.Code)
}
