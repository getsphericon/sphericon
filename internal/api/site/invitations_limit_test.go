package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// limitedTo is an Instance whose Organizations may each invite perDay addresses a day.
func limitedTo(t *testing.T, perDay int, opts ...testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, append(opts, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = perDay }))...)
}

// newErase is the erase of the deleted Workspaces on a clock of its own.
func newErase(env *testhelper.TestEnv, now func() time.Time) *workspacedeletion.UseCase {
	return workspacedeletion.New(env.DB, env.Bus, workspacedeletion.Modules{
		Workspaces: workspaces.New(env.DB, env.Bus, now), Images: testhelper.Module[*images.Module](env),
		Invitations: testhelper.Module[*invitations.Module](env), Analytics: analyticsstore.New(env.Bus, now),
	}, now)
}

// secondWorkspace is a new Workspace of owner, in the Organization of the first.
func secondWorkspace(t *testing.T, owner *siteapi.Client) int64 {
	t.Helper()
	// test writes: the second Workspace of the Organization is made the way an Owner makes one
	created, err := owner.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Second Brand"})
	require.NoError(t, err)
	return testhelper.Key(created.ID)
}

// inviteInto invites the addresses into the Workspace as c.
func inviteInto(t *testing.T, c *siteapi.Client, workspaceID int64, emails ...siteapi.SiteInvitationAddress) error {
	t.Helper()
	// test writes: inviting is the operation under test: the daily limit counts what it issues
	_, err := c.SiteInvitationsCreate(t.Context(), &siteapi.SiteCreateInvitationInput{Emails: emails, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	return err
}

func TestTheWorkspacesOfAnOrganizationShareTheDailyLimit(t *testing.T) {
	env := limitedTo(t, 3)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	second := secondWorkspace(t, john)
	first := inviteInto(t, john, fixtures.AcmeID, "a@acme.test", "b@acme.test")
	require.NoError(t, first)

	err := inviteInto(t, john, second, "c@acme.test", "d@acme.test")

	message := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
	assert.Contains(t, message, "1 more", "it says how many remain")
	assert.Contains(t, message, "at most 3 a day")
	assert.Contains(t, message, "Organization", "it says over what they are counted")
	assert.NotContains(t, message, "Acme", "and names no other Workspace")
	last := inviteInto(t, john, second, "c@acme.test")
	require.NoError(t, last, "the last one fits")
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	other := inviteInto(t, jane, fixtures.GlobexID, "a@globex.test", "b@globex.test", "c@globex.test")
	require.NoError(t, other, "Globex is of another Organization")
}

func TestTwoBatchesFromTwoWorkspacesAtOnceDoNotPassTheLimitTogether(t *testing.T) {
	env := limitedTo(t, 3, testhelper.Committed())
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	second := secondWorkspace(t, john)

	errs := env.QueueBehindKey(t, postgres.OrganizationInvitationsKey(fixtures.AcmeOrganizationID),
		testhelper.Writer{Name: "acme", Run: func() error { return inviteInto(t, john, fixtures.AcmeID, "a@acme.test", "b@acme.test") }},
		testhelper.Writer{Name: "second", Run: func() error { return inviteInto(t, john, second, "c@acme.test", "d@acme.test") }},
	)

	require.NoError(t, errs["acme"])
	testhelper.SiteRefusal(t, errs["second"], http.StatusConflict)
	mailed := lo.Map(env.SystemMail.Messages(), func(message messaging.EmailMessage, _ int) string { return message.To })
	assert.ElementsMatch(t, []string{"a@acme.test", "b@acme.test"}, mailed, "only the first batch was mailed")
}

func TestDeletingAWorkspaceGivesNothingOfTheDailyLimitBack(t *testing.T) {
	env := limitedTo(t, 2)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	second := secondWorkspace(t, john)
	made := inviteInto(t, john, second, "a@acme.test", "b@acme.test")
	require.NoError(t, made)

	deleteWorkspace(t, john, second)

	testhelper.SiteRefusal(t, inviteInto(t, john, fixtures.AcmeID, "c@acme.test"), http.StatusConflict)

	// The erase runs once the deletion window has passed, on a clock of its own: the day's count
	// is read by the Instance's clock.
	later := func() time.Time { return time.Now().Add(testhelper.DeletionWindow + time.Hour) }
	erase := newErase(env, later)
	// test writes: the erase of the deleted Workspace is the operation under test: it gives nothing back
	_, err := erase.EraseDue(t.Context())
	require.NoError(t, err)
	require.NotNil(t, env.DB.Workspace.GetX(t.Context(), second).ErasedAt)

	testhelper.SiteRefusal(t, inviteInto(t, john, fixtures.AcmeID, "c@acme.test"), http.StatusConflict)
}

func TestAWorkspaceNotYetInAnOrganizationIsPlacedByItsFirstInvitation(t *testing.T) {
	env := limitedTo(t, 1)
	unplace(t, env, fixtures.AcmeID)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	ours := inviteInto(t, john, fixtures.AcmeID, "a@acme.test")
	require.NoError(t, ours)

	assert.NotNil(t, env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID).OrganizationID)
	testhelper.SiteRefusal(t, inviteInto(t, john, fixtures.AcmeID, "b@acme.test"), http.StatusConflict)
}
