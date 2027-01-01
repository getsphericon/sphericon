package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitedaddress"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
)

// limitedTo is an Instance whose Organizations may each invite perDay addresses a day. Tidewater invited one an
// hour ago.
func limitedTo(t *testing.T, perDay int) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = perDay }))
}

// newErase is the erase of the deleted Workspaces on a clock of its own.
func newErase(env *testhelper.TestEnv, now func() time.Time) *workspacedeletion.UseCase {
	return workspacedeletion.New(env.DB, env.Bus, workspacedeletion.Modules{
		Workspaces: workspaces.New(env.DB, env.Bus, now), Images: testhelper.Module[*images.Module](env),
		Invitations: testhelper.Module[*invitations.Module](env), Analytics: analyticsstore.New(env.Bus, now),
	}, now)
}

// countedAgainst are the ids of what the Organization's daily limit counts, the oldest first.
func countedAgainst(t *testing.T, env *testhelper.TestEnv, organizationID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.InvitedAddress.Query().Where(invitedaddress.OrganizationID(organizationID)).
		Order(ent.Asc(invitedaddress.FieldCreatedAt, invitedaddress.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// The Workspaces of an Organization share its limit. The refusal says how many remain and over what they are
// counted, and names no other Workspace.
func TestSiteInvitationsCreatePastTheDailyLimitIsRefusedWhole(t *testing.T) {
	env := limitedTo(t, 3)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.TidewaterForgeID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{"a@guild.test", "b@guild.test", "c@guild.test"}

	_, err := abe.SiteInvitationsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	message := testhelper.SiteMessage(refused)
	assert.Contains(t, message, "2 more")
	assert.Contains(t, message, "at most 3 a day")
	assert.Contains(t, message, "Organization")
	assert.NotContains(t, message, "Tidewater")
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, tidewaterInvitations, pending)
	counted := countedAgainst(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.InvitedAddressTidewaterTodayID}, counted)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

// What Tidewater invited leaves one more of its own two, and all of Globex's, which is in another Organization.
func TestSiteInvitationsCreateFillsTheDailyLimitOfItsOwnOrganization(t *testing.T) {
	env := limitedTo(t, 2)

	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		addresses   []siteapi.SiteInvitationAddress
	}{
		"the last one of today": {fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterForgeID, []siteapi.SiteInvitationAddress{"a@guild.test"}},
		"another Organization":  {fixtures.OwnerJaneEmail, fixtures.GlobexID, []siteapi.SiteInvitationAddress{"a@globex.test", "b@globex.test"}},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(tc.workspaceID)}
			form := fakeInvitationForm(gofakeit.New(1))
			form.Emails = tc.addresses

			res, err := owner.SiteInvitationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			invited := lo.Map(res.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) siteapi.SiteInvitationAddress {
				return siteapi.SiteInvitationAddress(i.Resource.Email)
			})
			assert.Equal(t, tc.addresses, invited)
			ids := lo.Map(res.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) int64 { return testhelper.Key(i.Resource.ID) })
			stored := env.Unscoped.Invitation.Query().Where(invitation.IDIn(ids...)).Order(ent.Asc(invitation.FieldID)).AllX(t.Context())
			kept := lo.Map(stored, func(i *ent.Invitation, _ int) siteapi.SiteInvitationAddress {
				return siteapi.SiteInvitationAddress(lo.FromPtr(i.Email).String())
			})
			assert.ElementsMatch(t, tc.addresses, kept)
		})
	}
}

func TestEveryIssueOfAnInvitationCountsAgainstTheDailyLimit(t *testing.T) {
	mill, invitationID := eid(fixtures.TidewaterMillID), eid(fixtures.InvitationTidewaterMillTeamID)
	invite := func(ctx context.Context, abe *siteapi.Client, address siteapi.SiteInvitationAddress) error {
		form := fakeInvitationForm(gofakeit.New(1))
		form.Emails = []siteapi.SiteInvitationAddress{address}
		_, err := abe.SiteInvitationsCreate(ctx, form, siteapi.SiteInvitationsCreateParams{WorkspaceID: mill})
		return err
	}
	for name, issue := range map[string]func(ctx context.Context, abe *siteapi.Client) error{
		"a new one": func(ctx context.Context, abe *siteapi.Client) error { return invite(ctx, abe, "a@guild.test") },
		"one renewed by a second invite": func(ctx context.Context, abe *siteapi.Client) error {
			return invite(ctx, abe, fixtures.InvitationTidewaterMillTeamEmail)
		},
		"one resent": func(ctx context.Context, abe *siteapi.Client) error {
			_, err := abe.SiteInvitationsResend(ctx, siteapi.SiteInvitationsResendParams{WorkspaceID: mill, InvitationID: invitationID})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)

			err := issue(t.Context(), abe)

			require.NoError(t, err)
			counted := countedAgainst(t, env, fixtures.TidewaterOrganizationID)
			seeded := lo.Map(counted, func(id int64, _ int) bool { return id == fixtures.InvitedAddressTidewaterTodayID })
			assert.Equal(t, []bool{true, false}, seeded, "one new charge beside the one of the fixtures")
		})
	}
}

func TestARevokedInvitationStillCountsAgainstTheDailyLimit(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsDeleteParams{WorkspaceID: eid(fixtures.TidewaterMillID), InvitationID: eid(fixtures.InvitationTidewaterMillTeamID)}

	err := abe.SiteInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	counted := countedAgainst(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.InvitedAddressTidewaterTodayID}, counted)
}

// The erase of Wharf runs once its deletion window has passed, on a clock of its own: the day's count is read by
// the Instance's.
func TestTheEraseOfAWorkspaceGivesNothingOfTheDailyLimitBack(t *testing.T) {
	env := testhelper.Setup(t)
	later := func() time.Time { return time.Now().Add(testhelper.DeletionWindow + time.Hour) }
	erase := newErase(env, later)

	// test writes: the erase of the deleted Workspace is the operation under test
	_, err := erase.EraseDue(t.Context())

	require.NoError(t, err)
	wharf := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterWharfID)
	assert.NotNil(t, wharf.ErasedAt)
	counted := countedAgainst(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.InvitedAddressTidewaterTodayID}, counted)
}

// The release before Organizations made Fjord Ropes, which is in none yet (ADR 0368): its Invitation needs the
// Organization that counts it.
func TestSiteInvitationsCreatePlacesAWorkspaceNotYetInAnOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	finn := env.SiteActor(t, fixtures.FjordOwnerFinnEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.FjordRopesID)}
	form := fakeInvitationForm(gofakeit.New(1))

	_, err := finn.SiteInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	ropes := env.DB.Workspace.GetX(t.Context(), fixtures.FjordRopesID)
	assert.Equal(t, new(int64(fixtures.FjordOrganizationID)), ropes.OrganizationID)
	counted := countedAgainst(t, env, fixtures.FjordOrganizationID)
	assert.NotEmpty(t, counted)
}
