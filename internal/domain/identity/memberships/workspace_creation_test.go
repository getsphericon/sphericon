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
		ws, err = ms.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{Creator: creator, Name: "  Second Brand  ", SendCap: new(500)})
		return err
	}))
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	assert.Equal(t, "Second Brand", ws.Name)
	assert.Equal(t, 500, lo.FromPtr(ws.SendCap), "the Workspace starts with the Send cap it is handed")
	members, err := env.DB.Membership.Query().Where(membership.WorkspaceID(ws.ID)).All(ctx)
	require.NoError(t, err)
	require.Len(t, members, 1)
	assert.EqualValues(t, fixtures.UmbrellaOwnerRitaID, members[0].UserID)
	assert.Equal(t, membership.RoleOwner, members[0].Role)
	assert.Equal(t, membership.SourceCreator, members[0].Source)

	entry, err := env.DB.AuditEntry.Query().
		Where(auditentry.WorkspaceID(ws.ID), auditentry.Action(events.ActionWorkspaceCreate)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, auditentry.ActorKindUser, entry.ActorKind)
	assert.Equal(t, creator.Name, lo.FromPtr(entry.ActorName))
	assert.Equal(t, "Second Brand", lo.FromPtr(entry.TargetName))
}

// An Unverified User creates no Workspace (ADR 0030), so sign-up verification is not bypassed by
// creating Workspaces first: nothing is written.
func TestAnUnverifiedUserCreatesNoWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	creator := env.DB.User.GetX(ctx, fixtures.FreshUnverifiedUserID)
	before := env.DB.Workspace.Query().CountX(ctx)

	ms := testhelper.Module[*memberships.Module](env)

	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		_, err := ms.CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{Creator: creator, Name: "Fresh"})
		return err
	})

	require.ErrorIs(t, err, memberships.ErrCreatorUnverified)
	assert.Equal(t, before, env.DB.Workspace.Query().CountX(ctx))
}

// A Send cap outside the contract's bounds is refused by the Workspace's own rule
// (workspaces.CheckSendCap), and nothing is written.
func TestAWorkspaceHandedAnInvalidSendCapIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	creator := env.DB.User.GetX(ctx, fixtures.UmbrellaOwnerRitaID)

	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		_, err := testhelper.Module[*memberships.Module](env).CreateWorkspaceIn(ctx, tx, memberships.CreateWorkspaceInput{Creator: creator, Name: "Capped", SendCap: new(0)})
		return err
	})

	require.ErrorIs(t, err, validation.ErrOutOfRange)
	created, err := env.DB.Workspace.Query().Where(workspace.Name("Capped")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, created, "no Workspace is created")
}
