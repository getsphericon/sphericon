package workspaceoversight_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Workspace created on an Instance that has Send caps starts with the Instance's default Send cap
// (ADR 0067), set by a Staff member in the core console; changing the default leaves existing
// Workspaces as they are, and a self-hosted Instance gives a new Workspace none.

// consoles logs the enrolled fixture Staff member in once and returns a client of the core console
// (the Instance's settings) and one of its Enterprise sections (the Workspaces), on one session.
func (h *harness) consoles(t *testing.T) (core *staffapi.Client, enterprise *staffeeapi.Client) {
	t.Helper()
	_, cookie := h.staffSession(t)
	return h.env.StaffWithToken(t, cookie.Value), h.env.StaffEnterpriseWithToken(t, cookie.Value)
}

func (h *harness) setDefaultSendCap(t *testing.T, c *staffapi.Client, perDay int32) {
	t.Helper()
	// test writes: setting the Instance's default Send cap is the change its callers check against: the Workspaces created before and after it take the cap in force at their creation
	_, err := c.StaffInstanceSetDefaultSendCap(t.Context(), &staffapi.StaffDefaultSendCapInput{PerDay: staffapi.MaxPerDay(perDay)})
	require.NoError(t, err)
}

func (h *harness) clearDefaultSendCap(t *testing.T, c *staffapi.Client) {
	t.Helper()
	// test writes: clearing the Instance's default Send cap is the change its callers check against: a Workspace created after it takes none
	_, err := c.StaffInstanceClearDefaultSendCap(t.Context())
	require.NoError(t, err)
}

// createWorkspace creates a Workspace as John, its Owner, and returns its id.
func (h *harness) createWorkspace(t *testing.T, name string) int64 {
	t.Helper()
	// test writes: creating the Workspace is the operation under test: it takes the default Send cap in force at creation
	res, err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: siteapi.Name(name)})
	require.NoError(t, err)
	created := res
	return testhelper.Key(created.ID)
}

// sendCapOf is the Workspace's Send cap as the console shows it.
func (h *harness) sendCapOf(t *testing.T, c *staffeeapi.Client, id int64) staffeeapi.NilMaxPerDay {
	t.Helper()
	w := h.workspaceDetail(t, c, id)
	require.True(t, w.SendCap.IsSet(), "an Instance with Send caps shows the Send cap")
	return w.SendCap.Value.PerDay
}

func TestANewWorkspaceStartsWithTheDefaultSendCapAndKeepsItWhenTheDefaultChanges(t *testing.T) {
	h := newHarness(t)
	core, ee := h.consoles(t)

	none := h.createWorkspace(t, "Before any default")
	h.setDefaultSendCap(t, core, 500)
	capped := h.createWorkspace(t, "Under the default")

	noneCap := h.sendCapOf(t, ee, none)
	cappedCap := h.sendCapOf(t, ee, capped)
	acmeCap := h.sendCapOf(t, ee, fixtures.AcmeID)
	assert.True(t, noneCap.IsNull(), "a Workspace created with no default has no Send cap")
	assert.Equal(t, staffeeapi.NewNilMaxPerDay(500), cappedCap, "the default is copied at creation")
	assert.True(t, acmeCap.IsNull(), "setting the default re-caps no existing Workspace")

	h.setDefaultSendCap(t, core, 2000)
	raised := h.createWorkspace(t, "Under the raised default")
	h.clearDefaultSendCap(t, core)
	uncapped := h.createWorkspace(t, "After the default is cleared")

	cappedLater := h.sendCapOf(t, ee, capped)
	raisedCap := h.sendCapOf(t, ee, raised)
	uncappedCap := h.sendCapOf(t, ee, uncapped)
	assert.Equal(t, staffeeapi.NewNilMaxPerDay(500), cappedLater, "changing the default leaves the Workspace's own")
	assert.Equal(t, staffeeapi.NewNilMaxPerDay(2000), raisedCap, "clearing the default leaves the Workspace's own")
	assert.True(t, uncappedCap.IsNull(), "a Workspace created after the default is cleared has none")
}

func TestASignedUpUsersFirstWorkspaceStartsWithTheDefaultSendCap(t *testing.T) {
	h := newHarness(t, testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
	core, ee := h.consoles(t)
	h.setDefaultSendCap(t, core, 750)

	// test writes: the sign-up is the operation under test: the first Workspace it creates takes the default Send cap
	_, err := h.env.SiteAnonymous(t).SiteAuthSignUp(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: "grace@example.com", Password: siteapi.NewOptString("grace-password-1"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)

	spaces, err := h.env.SiteActor(t, "grace@example.com").SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	owned, err := h.env.DB.Workspace.Query().
		Where(workspace.HasMembershipsWith(membership.HasUserWith(user.Email("grace@example.com")))).Only(t.Context())
	require.NoError(t, err)
	ids := lo.Map(spaces, func(w siteapi.SiteWorkspaceResource, _ int) siteapi.EntityId { return w.ID })
	require.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](owned.ID)}, ids)

	first := h.sendCapOf(t, ee, testhelper.Key(spaces[0].ID))
	assert.Equal(t, staffeeapi.NewNilMaxPerDay(750), first)
}

// A self-hosted Instance has no Send caps: a default stored in its database (say, from a restored
// dump) is not copied onto a new Workspace.
func TestASelfHostedInstanceGivesANewWorkspaceNoSendCap(t *testing.T) {
	h := newHarness(t, testhelper.WithMode(config.ModeSelfHosted))
	// test writes: the stored default in a self-hosted Instance is the state the test checks a new Workspace ignores
	_, err := suspension.NewDefaultSendCap(h.env.DB, true).SetIn(t.Context(), h.env.DB, new(500))
	require.NoError(t, err)

	id := h.createWorkspace(t, "Self-hosted")

	w, err := h.env.DB.Workspace.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Nil(t, w.SendCap)
}
