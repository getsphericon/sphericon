package db_test

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/jackc/pgerrcode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The database refuses an Enrollment whose version belongs to another Automation than the one it
// names (ADR 0250), and takes the same Enrollment on a version of its own.
func TestTheDatabaseRefusesAnEnrollmentWhoseVersionBelongsToAnotherAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	run, err := env.Unscoped.AutomationRun.Get(ctx, fixtures.AutomationRunWelcomeCompletedID)
	require.NoError(t, err)
	enroll := func(versionID int64, ordinal int) error {
		// test writes: the Enrollment the database accepts or refuses is the operation under test.
		return env.Unscoped.AutomationRun.Create().
			SetWorkspaceID(run.WorkspaceID).SetAutomationID(run.AutomationID).SetContactID(run.ContactID).
			SetVersionID(versionID).SetOrdinal(ordinal).SetProgressState(runstate.ProgressStateCompleted).Exec(ctx)
	}

	// The refusal aborts the transaction the test runs in, so it comes last.
	accepted := enroll(run.VersionID, run.Ordinal+1000)
	refused := enroll(fixtures.AutomationCourseCompletionVersionID, run.Ordinal+2000)

	testhelper.AssertPgViolation(t, refused, pgerrcode.ForeignKeyViolation, "automation_runs_version_id_owner")
	require.NoError(t, accepted)
}

// The database refuses a Firing whose version belongs to another Rule than the one it names.
func TestTheDatabaseRefusesAFiringWhoseVersionBelongsToAnotherRule(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	firing, err := env.Unscoped.RuleFiring.Get(ctx, fixtures.RuleFiringDoneID)
	require.NoError(t, err)
	fire := func(versionID int64, source string) error {
		// test writes: the Firing the database accepts or refuses is the operation under test.
		return env.Unscoped.RuleFiring.Create().
			SetWorkspaceID(firing.WorkspaceID).SetRuleID(firing.RuleID).SetContactID(firing.ContactID).
			SetAction(firing.Action).SetSourceID(source).SetVersionID(versionID).Exec(ctx)
	}

	// The refusal aborts the transaction the test runs in, so it comes last.
	accepted := fire(firing.VersionID, "owner-key-accepted")
	refused := fire(fixtures.RuleVipOnlyVersionID, "owner-key-refused")

	testhelper.AssertPgViolation(t, refused, pgerrcode.ForeignKeyViolation, "rule_firings_version_id_owner")
	require.NoError(t, accepted)
}

// The database refuses a message whose recipient belongs to another Broadcast than the one it names.
func TestTheDatabaseRefusesAMessageWhoseRecipientBelongsToAnotherBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	msg, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(fixtures.BroadcastRecipientSentID)).Only(ctx)
	require.NoError(t, err)

	// test writes: the reference the database refuses is the operation under test.
	err = env.Unscoped.OutboundMessage.UpdateOneID(msg.ID).SetBroadcastRecipientID(fixtures.BroadcastRecipientParkedAliceID).Exec(ctx)

	testhelper.AssertPgViolation(t, err, pgerrcode.ForeignKeyViolation, "outbound_messages_broadcast_recipient_id_owner")
}

// The database refuses a message whose Enrollment belongs to another Automation than the one it names.
func TestTheDatabaseRefusesAMessageWhoseEnrollmentBelongsToAnotherAutomation(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the reference the database refuses is the operation under test.
	err := env.Unscoped.OutboundMessage.UpdateOneID(fixtures.OutboundMessageErasableAutomationID).
		SetAutomationRunID(fixtures.AutomationRunBystanderHTTPFailedID).Exec(t.Context())

	testhelper.AssertPgViolation(t, err, pgerrcode.ForeignKeyViolation, "outbound_messages_automation_run_id_owner")
}

// Deleting a Broadcast recipient clears the message's recipient column and nothing else: it keeps its
// Broadcast, which the owner key does not clear with it.
func TestDeletingARecipientKeepsTheBroadcastOfItsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(fixtures.BroadcastRecipientSentID)).Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, before.BroadcastID)

	// test writes: the delete of the parent is the operation under test.
	require.NoError(t, env.Unscoped.BroadcastRecipient.DeleteOneID(fixtures.BroadcastRecipientSentID).Exec(ctx))

	after, err := env.Unscoped.OutboundMessage.Get(ctx, before.ID)
	require.NoError(t, err)
	assert.Nil(t, after.BroadcastRecipientID)
	assert.Equal(t, before.BroadcastID, after.BroadcastID)
}

// Deleting an Enrollment that a message names clears the message's column and keeps the message and
// its Automation, as its own key does (the owner key clears only automation_run_id).
func TestDeletingAnEnrollmentOfAMessageKeepsTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(fixtures.AutomationRunErasableID)).First(ctx)
	require.NoError(t, err)
	require.NotNil(t, before.AutomationID)

	// test writes: the delete of the parent is the operation under test.
	require.NoError(t, env.Unscoped.AutomationRun.DeleteOneID(fixtures.AutomationRunErasableID).Exec(ctx))

	after, err := env.Unscoped.OutboundMessage.Get(ctx, before.ID)
	require.NoError(t, err)
	assert.Nil(t, after.AutomationRunID)
	assert.Equal(t, before.AutomationID, after.AutomationID)
}

// A version that an Enrollment names cannot move to another Automation: the Enrollment's owner key
// refuses it, before the version's own Workspace key says whether the Automation is the Workspace's
// (Postgres checks the keys that restrict a row's referenced columns before those that check its
// references). The scoped client reads ErrNotInWorkspace for a version no Enrollment names.
func TestAVersionAnEnrollmentNamesCannotMoveToAnotherAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// The second version of the onboarding drip, which an Enrollment is on; the win-back has one version.
	run, err := env.Unscoped.AutomationRun.Get(ctx, fixtures.AutomationRunOnboardingOnVersion2ID)
	require.NoError(t, err)

	// test writes: the change the database refuses is the operation under test.
	err = env.Unscoped.AutomationVersion.UpdateOneID(run.VersionID).SetAutomationID(fixtures.AutomationWinBackID).Exec(ctx)

	testhelper.AssertPgViolation(t, err, pgerrcode.ForeignKeyViolation, "automation_runs_version_id_owner")
}

// enrollFromFiring writes an Enrollment of the Automation of run, for the Contact contactID, that
// the Firing firingID made, and returns the database's answer.
func enrollFromFiring(t *testing.T, env *testhelper.TestEnv, run *ent.AutomationRun, contactID, firingID int64, ordinal int) error {
	t.Helper()
	// test writes: the Enrollment the database accepts or refuses is the operation under test.
	return env.Unscoped.AutomationRun.Create().
		SetWorkspaceID(run.WorkspaceID).SetAutomationID(run.AutomationID).SetContactID(contactID).
		SetVersionID(run.VersionID).SetOrdinal(ordinal).SetProgressState(runstate.ProgressStateCompleted).
		SetFiringID(firingID).Exec(t.Context())
}

// The database refuses an Enrollment whose Firing belongs to another Contact than the one it names
// (ADR 0250), and takes the same Enrollment for the Firing's own Contact.
func TestTheDatabaseRefusesAnEnrollmentWhoseFiringBelongsToAnotherContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	run, err := env.Unscoped.AutomationRun.Get(ctx, fixtures.AutomationRunCourseCompletionFromFiringID)
	require.NoError(t, err)
	own, err := env.Unscoped.RuleFiring.Get(ctx, fixtures.RuleFiringPendingID)
	require.NoError(t, err)
	other, err := env.Unscoped.RuleFiring.Get(ctx, fixtures.RuleFiringOldID)
	require.NoError(t, err)
	require.NotEqual(t, own.ContactID, other.ContactID, "the refused Enrollment names a Contact that is not the Firing's")
	require.NotEqual(t, run.ContactID, own.ContactID)

	// The refusal aborts the transaction the test runs in, so it comes last. A Firing enrolls an
	// Automation once, so the two Enrollments name two Firings.
	accepted := enrollFromFiring(t, env, run, own.ContactID, own.ID, run.Ordinal+1000)
	refused := enrollFromFiring(t, env, run, own.ContactID, other.ID, run.Ordinal+2000)

	testhelper.AssertPgViolation(t, refused, pgerrcode.ForeignKeyViolation, "automation_runs_firing_id_owner")
	require.NoError(t, accepted)
}

// Deleting a Firing clears the Enrollment's firing_id and nothing else: the Enrollment keeps its
// Contact, which the owner key does not clear with it.
func TestDeletingAFiringKeepsTheEnrollmentItMadeAndItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.AutomationRun.Get(ctx, fixtures.AutomationRunCourseCompletionFromFiringID)
	require.NoError(t, err)
	require.NotNil(t, before.FiringID)

	// test writes: the delete of the parent is the operation under test.
	require.NoError(t, env.Unscoped.RuleFiring.DeleteOneID(*before.FiringID).Exec(ctx))

	after, err := env.Unscoped.AutomationRun.Get(ctx, before.ID)
	require.NoError(t, err)
	assert.Nil(t, after.FiringID)
	assert.Equal(t, before.ContactID, after.ContactID)
}

// Changing a Firing's Contact moves the Contact of the Enrollments it made with it (ON UPDATE
// CASCADE): what a Contact merge does to a Firing (ADR 0128) needs no write to its Enrollments.
func TestChangingAFiringsContactMovesItsEnrollmentsWithIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.AutomationRun.Get(ctx, fixtures.AutomationRunCourseCompletionFromFiringID)
	require.NoError(t, err)
	survivor := int64(fixtures.ContactBobID)
	require.NotEqual(t, before.ContactID, survivor)

	// test writes: the change of the parent is the operation under test.
	require.NoError(t, env.Unscoped.RuleFiring.UpdateOneID(*before.FiringID).SetContactID(survivor).Exec(ctx))

	after, err := env.Unscoped.AutomationRun.Get(ctx, before.ID)
	require.NoError(t, err)
	assert.Equal(t, survivor, after.ContactID)
	assert.Equal(t, before.FiringID, after.FiringID)
}
