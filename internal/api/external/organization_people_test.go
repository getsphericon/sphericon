package external_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	role "github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

const (
	peopleRead  = siteapi.OrganizationTokenScopePeopleRead
	peopleWrite = siteapi.OrganizationTokenScopePeopleWrite
)

var harbor = testhelper.EID[externalapi.EntityID](fixtures.HarborOrganizationID)

// harborToken is a token of Harbor's Organization made by Nadia, its Owner.
func harborToken(t *testing.T, env *testhelper.TestEnv, scopes ...siteapi.OrganizationTokenScope) *siteapi.SiteCreateOrganizationTokenResponse {
	t.Helper()
	return organizationToken(t, env, fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrganizationID,
		siteapi.SiteCreateOrganizationTokenInput{Name: "joiners", Scopes: scopes})
}

func id(n int64) externalapi.EntityID { return testhelper.EID[externalapi.EntityID](n) }

func invite(t *testing.T, c *externalapi.Client, emails []externalapi.EmailAddress, key ...string) (*externalapi.CreatedOrganizationInvitations, error) {
	t.Helper()
	params := externalapi.OrganizationPeopleInviteParams{OrganizationID: harbor}
	if len(key) > 0 {
		params.IdempotencyKey = externalapi.NewOptString(key[0])
	}
	// test writes: the invite is the operation under test: every caller asserts its outcome
	res, err := c.OrganizationPeopleInvite(t.Context(), &externalapi.CreateOrganizationInvitationsInput{
		Emails: emails,
		Workspaces: []externalapi.OrganizationInvitationWorkspaceInput{
			{WorkspaceID: id(fixtures.HarborBakeryID), Role: externalapi.OrganizationGrantedRoleMember},
			{WorkspaceID: id(fixtures.HarborCyclesID), Role: externalapi.OrganizationGrantedRoleAdmin},
		},
	}, params)
	if err != nil {
		return nil, err
	}
	return res, nil
}

var acceptLink = regexp.MustCompile(`https?://\S+`)

// linkTo is the token of the accept link in the one mail sent to email.
func linkTo(t *testing.T, env *testhelper.TestEnv, email string) string {
	t.Helper()
	var to []string
	var link string
	mail := env.SystemMail.Messages()
	for i := range mail {
		if m := &mail[i]; m.To == email {
			to, link = append(to, m.To), acceptLink.FindString(m.Text)
		}
	}
	require.Equal(t, []string{email}, to)
	u, err := url.Parse(link)
	require.NoError(t, err)
	return path.Base(u.Path)
}

func lookup(t *testing.T, env *testhelper.TestEnv, token string) error {
	t.Helper()
	_, err := env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
	return err
}

// people is the first page of Harbor's People list.
func people(t *testing.T, c *externalapi.Client) []externalapi.OrganizationPersonResource {
	t.Helper()
	page, err := c.OrganizationPeopleList(t.Context(), externalapi.OrganizationPeopleListParams{OrganizationID: harbor})
	require.NoError(t, err)
	return page.Items
}

// placesOf is each Workspace of the person email, with their Role there, a Deactivated one and an
// Invitation marked.
func placesOf(t *testing.T, c *externalapi.Client, email string) []string {
	t.Helper()
	person, ok := lo.Find(people(t, c), func(p externalapi.OrganizationPersonResource) bool { return string(p.Email) == email })
	require.True(t, ok, email)
	out := lo.Map(person.Memberships, func(m externalapi.OrganizationMembershipResource, _ int) string {
		return m.Workspace.Name + ": " + string(m.Role) + lo.Ternary(m.DeactivatedAt.Null, "", " (deactivated)")
	})
	return append(out, lo.Map(person.Invitations, func(i externalapi.OrganizationPersonInvitation, _ int) string {
		return i.Workspace.Name + ": " + string(i.Role) + " (invited)"
	})...)
}

func actorsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) []string {
	t.Helper()
	return lo.Map(env.AuditEntries(t, workspaceID, action), func(e *events.AuditEntry, _ int) string {
		return e.Actor.Kind + " " + e.Actor.Name
	})
}

func changeRole(t *testing.T, c *externalapi.Client, workspaceID, membershipID int64, to externalapi.OrganizationGrantedRole) (*externalapi.OrganizationMembershipResource, error) {
	t.Helper()
	// test writes: the Role change is the operation under test: every caller asserts its outcome
	res, err := c.OrganizationPeopleChangeRole(t.Context(), &externalapi.UpdateOrganizationMembershipInput{Role: to},
		externalapi.OrganizationPeopleChangeRoleParams{OrganizationID: harbor, WorkspaceID: id(workspaceID), MembershipID: id(membershipID)})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func deactivate(t *testing.T, c *externalapi.Client, userID int64, key ...string) error {
	t.Helper()
	params := externalapi.OrganizationPeopleDeactivateParams{OrganizationID: harbor, UserID: id(userID)}
	if len(key) > 0 {
		params.IdempotencyKey = externalapi.NewOptString(key[0])
	}
	// test writes: the Deactivation is the operation under test: every caller asserts its outcome
	return c.OrganizationPeopleDeactivate(t.Context(), params)
}

func TestATokenReadsThePeopleListOnlyWithItsScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, harborToken(t, env, peopleRead).Token)
	other := env.ExternalWithToken(t, harborToken(t, env, workspacesRead, workspacesWrite, peopleWrite).Token)

	places := placesOf(t, reader, fixtures.HarborTessEmail)
	_, err := other.OrganizationPeopleList(t.Context(), externalapi.OrganizationPeopleListParams{OrganizationID: harbor})

	assert.Equal(t, []string{"Harbor Bakery: member", "Harbor Cycles: admin", "Harbor Dental: owner"}, places)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestATokenInvitesIntoTwoWorkspacesByOneEmail(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, harborToken(t, env, peopleRead, peopleWrite).Token)

	invited, err := invite(t, c, []externalapi.EmailAddress{"ada@example.com", fixtures.HarborTessEmail})

	require.NoError(t, err)
	emails := lo.Map(invited.Invitations, func(i externalapi.OrganizationInvitationResource, _ int) string { return string(i.Email) })
	assert.Equal(t, []string{"ada@example.com"}, emails)
	skipped := lo.Map(invited.Skipped, func(s externalapi.OrganizationSkippedInvitation, _ int) string {
		return s.WorkspaceName + " " + string(s.Reason)
	})
	assert.Equal(t, []string{"Harbor Bakery already_member", "Harbor Cycles already_member"}, skipped)
	for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID} {
		actors := actorsOf(t, env, ws, auditaction.InvitationCreate)
		assert.Equal(t, []string{"organization_token joiners"}, actors)
	}

	// test writes: the acceptance is how the token's Invitation is observed
	err = env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("Ada Lovelace"), Password: siteapi.NewOptString("correct horse battery staple"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}, siteapi.SitePublicInvitationsAcceptParams{Token: linkTo(t, env, "ada@example.com")})

	require.NoError(t, err)
	places := placesOf(t, c, "ada@example.com")
	assert.Equal(t, []string{"Harbor Bakery: member", "Harbor Cycles: admin"}, places)
}

func TestRevokingTheTokenEndsItsPendingInvitations(t *testing.T) {
	env := testhelper.Setup(t)
	token := harborToken(t, env, peopleRead, peopleWrite)
	c := env.ExternalWithToken(t, token.Token)
	_, err := invite(t, c, []externalapi.EmailAddress{"ada@example.com"})
	require.NoError(t, err)
	link := linkTo(t, env, "ada@example.com")
	reader := env.ExternalWithToken(t, harborToken(t, env, peopleRead).Token)

	// test writes: the revocation is the transition under test
	err = env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationTokensRevoke(t.Context(), siteapi.SiteOrganizationTokensRevokeParams{
		OrganizationID: testhelper.EID[siteapi.EntityID](fixtures.HarborOrganizationID), TokenID: token.Resource.ID,
	})
	require.NoError(t, err)

	err = lookup(t, env, link)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	listed := lo.Map(people(t, reader), func(p externalapi.OrganizationPersonResource, _ int) string { return string(p.Email) })
	assert.NotContains(t, listed, "ada@example.com")
	revoked := env.AuditEntries(t, fixtures.HarborBakeryID, auditaction.InvitationRevoke)
	assert.NotEmpty(t, revoked)
}

func TestATokensInvitationStopsWorkingWhenTheTokenExpires(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	expires := clock.Now().Add(time.Hour)
	token := organizationToken(t, env, fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrganizationID, siteapi.SiteCreateOrganizationTokenInput{
		Name: "expiring", Scopes: []siteapi.OrganizationTokenScope{peopleWrite},
		ExpiresAt: siteapi.NewOptNilTimestamp(siteapi.Timestamp(expires)),
	})
	invited, err := invite(t, env.ExternalWithToken(t, token.Token), []externalapi.EmailAddress{"ada@example.com"})
	require.NoError(t, err)
	link := linkTo(t, env, "ada@example.com")
	err = lookup(t, env, link)
	require.NoError(t, err)

	clock.Advance(2 * time.Hour)
	err = lookup(t, env, link)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assert.WithinDuration(t, expires, time.Time(invited.Invitations[0].ExpiresAt), time.Second)
}

func TestATokenChangesMemberToAdminAndBack(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, harborToken(t, env, peopleRead, peopleWrite).Token)

	raised, err := changeRole(t, c, fixtures.HarborBakeryID, fixtures.HarborTessBakeryMembershipID, externalapi.OrganizationGrantedRoleAdmin)
	require.NoError(t, err)
	assert.Equal(t, externalapi.OrganizationPersonRoleAdmin, raised.Role)
	lowered, err := changeRole(t, c, fixtures.HarborBakeryID, fixtures.HarborTessBakeryMembershipID, externalapi.OrganizationGrantedRoleMember)
	require.NoError(t, err)

	assert.Equal(t, externalapi.OrganizationPersonRoleMember, lowered.Role)
	actors := actorsOf(t, env, fixtures.HarborBakeryID, auditaction.MembershipUpdate)
	assert.Equal(t, []string{"organization_token joiners", "organization_token joiners"}, actors)
}

func TestATokenNeitherGivesNorTakesTheOwnerRole(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := harborToken(t, env, peopleRead, peopleWrite).Token
	c := env.ExternalWithToken(t, bearer)
	before := placesOf(t, c, fixtures.HarborTessEmail)

	// The contract has no `owner` to give, so it is sent as the bytes a script could send.
	status := patchRole(t, env, bearer, fixtures.HarborBakeryID, fixtures.HarborTessBakeryMembershipID, `{"role":"owner"}`)
	assert.Equal(t, http.StatusBadRequest, status)
	_, err := changeRole(t, c, fixtures.HarborDentalID, fixtures.HarborTessDentalMembershipID, externalapi.OrganizationGrantedRoleAdmin)
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	_, err = changeRole(t, c, fixtures.HarborBakeryID, fixtures.HarborWesBakeryMembershipID, externalapi.OrganizationGrantedRoleMember)
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	_, err = changeRole(t, c, fixtures.AcmeID, fixtures.AcmeMemberMembershipID, externalapi.OrganizationGrantedRoleAdmin)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound, "a Workspace of another Organization")

	after := placesOf(t, c, fixtures.HarborTessEmail)
	assert.Equal(t, before, after)
}

func patchRole(t *testing.T, env *testhelper.TestEnv, bearer string, workspaceID, membershipID int64, body string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPatch,
		applink.At(paths.API, "organizations", testhelper.ID(fixtures.HarborOrganizationID), "workspaces", testhelper.ID(workspaceID), "memberships", testhelper.ID(membershipID)).String(), strings.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Content-Type", "application/merge-patch+json")
	res, err := env.Transport(nil).Do(req)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	return res.StatusCode
}

func TestATokenDeactivatesAPersonEverywhere(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, harborToken(t, env, peopleRead, peopleWrite).Token)
	// Wes owns Dental beside Tess, so she is the only Owner nowhere.

	err := deactivate(t, c, fixtures.HarborTessID)

	require.NoError(t, err)
	places := placesOf(t, c, fixtures.HarborTessEmail)
	assert.Equal(t, []string{
		"Harbor Bakery: member (deactivated)", "Harbor Cycles: admin (deactivated)", "Harbor Dental: owner (deactivated)",
	}, places)
	actors := actorsOf(t, env, fixtures.HarborDentalID, auditaction.MembershipDeactivate)
	assert.Equal(t, []string{"organization_token joiners"}, actors)
}

func TestATokenDoesNotDeactivateTheOnlyOwnerOfAWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, harborToken(t, env, peopleRead, peopleWrite).Token)
	before := placesOf(t, c, fixtures.HarborWorkspaceOwnerWesEmail)

	err := deactivate(t, c, fixtures.HarborWorkspaceOwnerWesID)

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, problem.Detail.Value, "Harbor Bakery, Harbor Cycles, Harbor Florist")
	assert.NotContains(t, problem.Detail.Value, "Harbor Dental")
	after := placesOf(t, c, fixtures.HarborWorkspaceOwnerWesEmail)
	assert.Equal(t, before, after)
}

func TestATokenDoesNotDeactivateAnOrganizationOwner(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, harborToken(t, env, peopleWrite).Token)

	err := deactivate(t, c, fixtures.HarborOrgOwnerNadiaID)
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	err = deactivate(t, c, fixtures.OwnerJohnID)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound, "a person of another Organization")
}

func TestATokensInvitationsCountAgainstTheDailyLimitWithTheFrontends(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 2 }))
	c := env.ExternalWithToken(t, harborToken(t, env, peopleWrite).Token)
	// test writes: the frontend's invite is what shares the limit under test
	_, err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationInvitationsCreate(t.Context(),
		&siteapi.SiteCreateOrganizationInvitationInput{
			Emails: []siteapi.SiteInvitationAddress{"first@example.com"},
			Workspaces: []siteapi.SiteOrganizationInvitationWorkspace{{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.HarborBakeryID), Role: siteapi.SiteInvitableRoleMember,
			}},
		}, siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: testhelper.EID[siteapi.EntityID](fixtures.HarborOrganizationID)})
	require.NoError(t, err)

	_, err = invite(t, c, []externalapi.EmailAddress{"second@example.com", "third@example.com"})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	_, err = invite(t, c, []externalapi.EmailAddress{"second@example.com"})
	require.NoError(t, err)
	_, err = invite(t, c, []externalapi.EmailAddress{"third@example.com"})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

// A repeat sends no second email and counts no address twice, also after the first answer was lost
// on the server (ADR 0245).
func TestARepeatedIdempotencyKeyInvitesOnce(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 2 }))
	c := env.ExternalWithToken(t, harborToken(t, env, peopleWrite).Token)
	var losing atomic.Bool
	losing.Store(true)
	env.Unscoped.OrganizationIdempotencyKey.Use(func(next ent.Mutator) ent.Mutator {
		return hook.OrganizationIdempotencyKeyFunc(func(ctx context.Context, m *ent.OrganizationIdempotencyKeyMutation) (ent.Value, error) {
			if _, completing := m.CompletedAt(); completing && losing.Load() {
				return nil, errors.New("the database went away")
			}
			return next.Mutate(ctx, m)
		})
	})
	emails := []externalapi.EmailAddress{"ada@example.com", fixtures.HarborTessEmail}

	first, err := invite(t, c, emails, "invite-1")
	require.NoError(t, err)
	losing.Store(false)
	clock.Advance(idempotencykeys.Lease + time.Second)
	retry, err := invite(t, c, emails, "invite-1")
	require.NoError(t, err)
	replay, err := invite(t, c, emails, "invite-1")
	require.NoError(t, err)

	assert.Equal(t, first, retry)
	assert.Equal(t, first, replay)
	linkTo(t, env, "ada@example.com")
	// One of the two addresses of the day is left.
	_, err = invite(t, c, []externalapi.EmailAddress{"grace@example.com"})
	require.NoError(t, err)
}

func TestARepeatedDeactivationSucceedsAndRecordsNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, harborToken(t, env, peopleWrite).Token)

	err := deactivate(t, c, fixtures.HarborTessID, "leaver-1")
	require.NoError(t, err)
	recorded := env.AuditEntries(t, fixtures.HarborBakeryID, auditaction.MembershipDeactivate)
	require.NotEmpty(t, recorded)
	err = deactivate(t, c, fixtures.HarborTessID, "leaver-1")
	require.NoError(t, err)
	err = deactivate(t, c, fixtures.HarborTessID)
	require.NoError(t, err)

	again := env.AuditEntries(t, fixtures.HarborBakeryID, auditaction.MembershipDeactivate)
	assert.Equal(t, recorded, again)
}

// Deactivate everywhere ends the Billing member role with the rest of the access, and the
// Organization audit log names the token (ADR 0412).
func TestATokenDeactivatingABillingMemberEndsTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, harborToken(t, env, peopleRead, peopleWrite).Token)

	err := deactivate(t, c, fixtures.HarborBillingBoID)
	require.NoError(t, err)

	emails := lo.Map(people(t, c), func(p externalapi.OrganizationPersonResource, _ int) string { return string(p.Email) })
	assert.NotContains(t, emails, fixtures.HarborBillingBoEmail)
	entries := env.OrganizationAuditEntries(t, fixtures.HarborOrganizationID, organizationaudit.ActionBillingMemberRemove)
	actors := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string {
		return string(e.ActorKind) + " " + lo.FromPtr(e.ActorName)
	})
	assert.Equal(t, []string{"organization_token joiners"}, actors)
}

// What an operation would refuse is asked of the domain without doing it, as an Approval over /mcp
// does before it asks (ADR 0365).
func TestEachChangeOfPeopleIsRefusedBeforeItIsDone(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 1 }))
	token := harborToken(t, env, peopleRead, peopleWrite)
	c := env.ExternalWithToken(t, token.Token)
	caller := organizations.Caller{
		OrganizationID: fixtures.HarborOrganizationID, TokenID: testhelper.Key(token.Resource.ID), Role: orgrole.Owner,
		Actor: events.OrganizationTokenActor(events.ActorToken{ID: 1, Name: "joiners"}),
	}
	invitationsOf := testhelper.Module[*invitations.Module](env)
	team := testhelper.Module[*teammembers.UseCase](env)
	into := []invitations.Place{{WorkspaceID: fixtures.HarborBakeryID, Role: "member"}}
	before := people(t, c)

	plan, err := invitationsOf.PreviewFromOrganization(t.Context(), caller, invitations.OrganizationInviteInput{Emails: []string{"ada@example.com"}, Workspaces: into})
	require.NoError(t, err)
	planned := lo.Map(plan.Invites, func(i invitations.PlannedInvite, _ int) string { return string(i.Email) })
	assert.Equal(t, []string{"ada@example.com"}, planned)
	_, err = invitationsOf.PreviewFromOrganization(t.Context(), caller, invitations.OrganizationInviteInput{Emails: []string{"ada@example.com", "grace@example.com"}, Workspaces: into})
	require.ErrorIs(t, err, invitations.ErrInvitationLimit)

	// test writes: the preview is the operation under test: it runs the change and rolls it back
	change, err := team.PreviewRoleChangeInOrganization(t.Context(), caller, teammembers.OrganizationRoleChangeInput{
		WorkspaceID: fixtures.HarborBakeryID, MembershipID: fixtures.HarborTessBakeryMembershipID, Role: role.Admin,
	})
	require.NoError(t, err)
	assert.Equal(t, role.Member, change.Membership.Role)
	// test writes: the preview is the operation under test: it runs the change and rolls it back
	_, err = team.PreviewRoleChangeInOrganization(t.Context(), caller, teammembers.OrganizationRoleChangeInput{
		WorkspaceID: fixtures.HarborDentalID, MembershipID: fixtures.HarborTessDentalMembershipID, Role: role.Member,
	})
	require.ErrorIs(t, err, memberships.ErrOwnersRoleByOrganization)

	// test writes: the preview is the operation under test: it runs the change and rolls it back
	_, err = team.PreviewEverywhere(t.Context(), caller, fixtures.HarborWorkspaceOwnerWesID)
	require.ErrorIs(t, err, teammembers.ErrDeactivateOnlyOwner)
	// test writes: the preview is the operation under test: it runs the change and rolls it back
	lost, err := team.PreviewEverywhere(t.Context(), caller, fixtures.HarborTessID)
	require.NoError(t, err)
	loses := lo.Map(lost.Loses, func(w *ent.Workspace, _ int) int64 { return w.ID })
	assert.ElementsMatch(t, []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborDentalID}, loses)

	after := people(t, c)
	assert.Equal(t, before, after)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}
