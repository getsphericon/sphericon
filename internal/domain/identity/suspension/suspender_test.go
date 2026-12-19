package suspension_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/suspensionactor"
)

// An operator addresses a Workspace by its id (ADR 0043): the suspension's event tells the owner,
// once, and a second suspension keeps the first reason.
func TestSuspendAndUnsuspendAWorkspaceByItsID(t *testing.T) {
	env := testhelper.Setup(t)
	suspender := testhelper.Module[*suspension.Suspender](env)
	ctx := t.Context()

	changed, err := suspender.Suspend(ctx, fixtures.KramericaID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "complaint rate"})
	require.NoError(t, err)
	assert.True(t, changed)
	ws := env.DB.Workspace.GetX(ctx, fixtures.KramericaID)
	require.NotNil(t, ws.SuspendedAt)
	assert.Equal(t, suspensionactor.Staff, *ws.SuspendedByKind)
	assert.Equal(t, "4242", *ws.SuspendedByID)
	assert.Equal(t, "complaint rate", *ws.SuspensionReason)
	suspended := testhelper.Queued[*identityevents.WorkspaceSuspended](t, env, identityevents.NameWorkspaceSuspended)
	notified := lo.Map(suspended, func(e *identityevents.WorkspaceSuspended, _ int) int64 { return e.WorkspaceID })
	require.Equal(t, []int64{fixtures.KramericaID}, notified, "the owner is told")

	changed, err = suspender.Suspend(ctx, fixtures.KramericaID, suspension.SuspendInput{By: suspension.CLI, Reason: "again"})
	require.NoError(t, err)
	assert.False(t, changed, "already suspended: nothing changes")
	suspended = testhelper.Queued[*identityevents.WorkspaceSuspended](t, env, identityevents.NameWorkspaceSuspended)
	notified = lo.Map(suspended, func(e *identityevents.WorkspaceSuspended, _ int) int64 { return e.WorkspaceID })
	assert.Equal(t, []int64{fixtures.KramericaID}, notified, "and the owner is not told twice")
	assert.Equal(t, "complaint rate", *env.DB.Workspace.GetX(ctx, fixtures.KramericaID).SuspensionReason)

	changed, err = suspender.Unsuspend(ctx, fixtures.KramericaID, suspension.CLI)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.Nil(t, env.DB.Workspace.GetX(ctx, fixtures.KramericaID).SuspendedAt)

	changed, err = suspender.Unsuspend(ctx, fixtures.KramericaID, suspension.CLI)
	require.NoError(t, err)
	assert.False(t, changed)
}

func TestSuspendAndUnsuspendByIDRejectBadInput(t *testing.T) {
	env := testhelper.Setup(t)
	suspender := testhelper.Module[*suspension.Suspender](env)
	ctx := t.Context()

	_, err := suspender.Suspend(ctx, 999999, suspension.SuspendInput{By: suspension.CLI, Reason: "why"})
	require.ErrorContains(t, err, "workspace 999999")
	_, err = suspender.Unsuspend(ctx, 999999, suspension.CLI)
	require.ErrorContains(t, err, "workspace 999999")

	changed, err := suspender.Suspend(ctx, fixtures.KramericaID, suspension.SuspendInput{By: suspension.Actor{}, Reason: "reason"})
	require.ErrorContains(t, err, "an actor is required")
	assert.False(t, changed)
	assert.Nil(t, env.DB.Workspace.GetX(ctx, fixtures.KramericaID).SuspendedAt)
}
