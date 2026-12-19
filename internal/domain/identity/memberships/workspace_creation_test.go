package memberships_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// A Workspace is created with its creator as its only Owner, the Send cap its caller hands it and
// the `workspace.create` entry in its own Audit log, the creator its actor.
func TestAWorkspaceIsCreatedWithItsOwnerTheSendCapItIsHandedAndItsAuditEntry(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	creator := env.DB.User.GetX(ctx, fixtures.UmbrellaOwnerRitaID)
	ms := testhelper.Module[*memberships.Module](env)

	var ws *ent.Workspace
	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		var err error
		// test writes: the Workspace's creation is the operation under test
		ws, err = ms.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{Creator: creator, Name: "  Second Brand  ", SendCap: new(500)})
		return err
	}))
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	assert.Equal(t, "Second Brand", ws.Name)
	assert.Equal(t, 500, lo.FromPtr(ws.SendCap), "the Workspace starts with the Send cap it is handed")
	member, err := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(ws.ID)).Only(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.UmbrellaOwnerRitaID, member.UserID)
	assert.Equal(t, memberrole.Owner, member.Role)
	assert.Equal(t, membershipsource.Creator, member.Source)

	entry, err := env.Unscoped.AuditEntry.Query().
		Where(auditentry.WorkspaceID(ws.ID), auditentry.Action(events.ActionWorkspaceCreate)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, auditactor.User, entry.ActorKind)
	assert.Equal(t, creator.Name, lo.FromPtr(entry.ActorName))
	assert.Equal(t, "Second Brand", lo.FromPtr(entry.TargetName))
}

// An Unverified User creates no Workspace (ADR 0030), so sign-up verification is not bypassed by
// creating Workspaces first: nothing is written.
func TestAnUnverifiedUserCreatesNoWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	creator := env.DB.User.GetX(ctx, fixtures.FreshUnverifiedUserID)

	ms := testhelper.Module[*memberships.Module](env)

	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		// test writes: the refused creation is the operation under test
		_, err := ms.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{Creator: creator, Name: "Fresh"})
		return err
	})

	require.ErrorIs(t, err, memberships.ErrCreatorUnverified)
	created, err := env.DB.Workspace.Query().Where(workspace.Name("Fresh")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, created)
}

// A Send cap outside the contract's bounds is refused by the Workspace's own rule
// (workspaces.CheckSendCap), and nothing is written.
func TestAWorkspaceHandedAnInvalidSendCapIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	creator := env.DB.User.GetX(ctx, fixtures.UmbrellaOwnerRitaID)

	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		// test writes: the refused creation is the operation under test
		_, err := testhelper.Module[*memberships.Module](env).CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{Creator: creator, Name: "Refused send cap", SendCap: new(0)})
		return err
	})

	require.ErrorIs(t, err, validation.ErrOutOfRange)
	created, err := env.DB.Workspace.Query().Where(workspace.Name("Refused send cap")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, created, "no Workspace is created")
}
