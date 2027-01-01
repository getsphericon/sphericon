package external_test

import (
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/invitedaddress"
	"github.com/getsphericon/sphericon/ent/membership"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/user"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/invitationsource"
	role "github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

var harbor = testhelper.EID[externalapi.EntityID](fixtures.HarborOrganizationID)

// organizationCaller is an /api client bearing the fixture Organization token with the prefix and secret.
func organizationCaller(t *testing.T, env *testhelper.TestEnv, prefix, secret string) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, credentials.OrganizationToken.Value(prefix, secret))
}

// harborReader and harborWriter bear the tokens of Harbor's Organization that Nadia, its Owner, made.
func harborReader(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return organizationCaller(t, env, fixtures.OrganizationTokenHarborReadingPrefix, fixtures.OrganizationTokenHarborReadingSecret)
}

func harborWriter(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return organizationCaller(t, env, fixtures.OrganizationTokenHarborWritingPrefix, fixtures.OrganizationTokenHarborWritingSecret)
}

// harborInvitation is the body that invites emails to Harbor Bakery as members and to Harbor Cycles as
// admins.
func harborInvitation(emails ...externalapi.EmailAddress) *externalapi.CreateOrganizationInvitationsInput {
	return &externalapi.CreateOrganizationInvitationsInput{
		Emails: emails,
		Workspaces: []externalapi.OrganizationInvitationWorkspaceInput{
			{WorkspaceID: testhelper.EID[externalapi.EntityID](fixtures.HarborBakeryID), Role: externalapi.OrganizationGrantedRoleMember},
			{WorkspaceID: testhelper.EID[externalapi.EntityID](fixtures.HarborCyclesID), Role: externalapi.OrganizationGrantedRoleAdmin},
		},
	}
}

func harborInviteParams(key ...string) externalapi.OrganizationPeopleInviteParams {
	params := externalapi.OrganizationPeopleInviteParams{OrganizationID: harbor}
	if len(key) > 0 {
		params.IdempotencyKey = externalapi.NewOptString(key[0])
	}
	return params
}

// membershipsOf are the stored Memberships of the User, by id: the Workspace, the Role and whether it is
// Deactivated.
func membershipsOf(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	rows, err := env.Unscoped.Membership.Query().Where(membership.UserID(userID)).WithWorkspace().
		Order(ent.Asc(membership.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(m *ent.Membership, _ int) string {
		return m.Edges.Workspace.Name + ": " + string(m.Role) + lo.Ternary(m.DeactivatedAt == nil, "", " (deactivated)")
	})
}

// tessAsInTheFixtures is Tess's Memberships as the fixtures have them: three in Harbor's Organization and
// one of another's.
var tessAsInTheFixtures = []string{"Harbor Bakery: member", "Harbor Cycles: admin", "Harbor Dental: owner", "Tess Studio: owner"}

// placesOfInvitations are the Workspaces the Invitations admit to, with the Role in each.
func placesOfInvitations(rows []*ent.Invitation) []map[int64]role.Invited {
	return lo.Map(rows, func(i *ent.Invitation, _ int) map[int64]role.Invited {
		return lo.SliceToMap(i.Edges.Places, func(p *ent.InvitationWorkspace) (int64, role.Invited) { return p.WorkspaceID, p.Role })
	})
}

// invitationsOf are the stored pending Invitations of the address.
func invitationsOf(t *testing.T, env *testhelper.TestEnv, email string) []*ent.Invitation {
	t.Helper()
	address, err := emailaddress.Parse(email)
	require.NoError(t, err)
	rows, err := env.Unscoped.Invitation.Query().Where(invitation.Email(address), invitation.AcceptedAtIsNil()).WithPlaces().All(t.Context())
	require.NoError(t, err)
	return rows
}

func recipientsOf(env *testhelper.TestEnv) []string {
	mail := env.SystemMail.Messages()
	return lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
}

func actorsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) []string {
	t.Helper()
	return lo.Map(env.AuditEntries(t, workspaceID, action), func(e *events.AuditEntry, _ int) string {
		return e.Actor.Kind + " " + e.Actor.Name
	})
}

func TestATokenReadsThePeopleList(t *testing.T) {
	env := testhelper.Setup(t)
	reader := harborReader(t, env)
	params := externalapi.OrganizationPeopleListParams{OrganizationID: harbor}

	page, err := reader.OrganizationPeopleList(t.Context(), params)

	require.NoError(t, err)
	tess, ok := lo.Find(page.Items, func(p externalapi.OrganizationPersonResource) bool {
		return string(p.Email) == fixtures.HarborTessEmail
	})
	require.True(t, ok)
	places := lo.Map(tess.Memberships, func(m externalapi.OrganizationMembershipResource, _ int) string {
		return m.Workspace.Name + ": " + string(m.Role)
	})
	assert.Equal(t, []string{"Harbor Bakery: member", "Harbor Cycles: admin", "Harbor Dental: owner"}, places, "no Workspace of another Organization")
	assert.Empty(t, tess.Invitations)
}

func TestATokenReadsNoPeopleWithoutItsScope(t *testing.T) {
	env := testhelper.Setup(t)
	other := organizationCaller(t, env, fixtures.OrganizationTokenHarborAllButPeopleReadPrefix, fixtures.OrganizationTokenHarborAllButPeopleReadSecret)

	_, err := other.OrganizationPeopleList(t.Context(), externalapi.OrganizationPeopleListParams{OrganizationID: harbor})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Tess is a member of both Workspaces already: she is skipped in each, and Ada is invited to both by one
// email.
func TestATokenInvitesIntoTwoWorkspacesByOneEmail(t *testing.T) {
	env := testhelper.Setup(t)
	joiners := harborWriter(t, env)
	form := harborInvitation("ada@example.com", fixtures.HarborTessEmail)

	invited, err := joiners.OrganizationPeopleInvite(t.Context(), form, harborInviteParams())

	require.NoError(t, err)
	emails := lo.Map(invited.Invitations, func(i externalapi.OrganizationInvitationResource, _ int) string { return string(i.Email) })
	assert.Equal(t, []string{"ada@example.com"}, emails)
	skipped := lo.Map(invited.Skipped, func(s externalapi.OrganizationSkippedInvitation, _ int) string {
		return s.WorkspaceName + " " + string(s.Reason)
	})
	assert.Equal(t, []string{"Harbor Bakery already_member", "Harbor Cycles already_member"}, skipped)
	stored := invitationsOf(t, env, "ada@example.com")
	senders := lo.Map(stored, func(i *ent.Invitation, _ int) string {
		return string(i.Source) + " " + testhelper.ID(lo.FromPtr(i.OrganizationTokenID))
	})
	assert.Equal(t, []string{string(invitationsource.Token) + " " + testhelper.ID(fixtures.OrganizationTokenHarborWritingID)}, senders)
	places := placesOfInvitations(stored)
	assert.Equal(t, []map[int64]role.Invited{{fixtures.HarborBakeryID: role.InvitedMember, fixtures.HarborCyclesID: role.InvitedAdmin}}, places)
	for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID} {
		actors := actorsOf(t, env, ws, auditaction.InvitationCreate)
		assert.Equal(t, []string{"organization_token joiners"}, actors)
	}
	answered := lo.Map(invited.Invitations, func(i externalapi.OrganizationInvitationResource, _ int) int64 { return testhelper.Key(i.ID) })
	kept := lo.Map(stored, func(i *ent.Invitation, _ int) int64 { return i.ID })
	assert.Equal(t, kept, answered)
	recipients := recipientsOf(env)
	assert.Equal(t, []string{"ada@example.com"}, recipients)
	mail := env.SystemMail.Messages()
	hashes := lo.Map(mail, func(m messaging.EmailMessage, _ int) string {
		return credentials.HashSecret(mailedInviteToken(t, m.Text))
	})
	storedHashes := lo.Map(stored, func(i *ent.Invitation, _ int) string { return i.TokenHash })
	assert.Equal(t, storedHashes, hashes, "the mailed link is the Invitation's")
}

// mailedInviteToken is the token of the accept link in the text of an Invitation's mail.
func mailedInviteToken(t *testing.T, text string) string {
	t.Helper()
	link, err := url.Parse(acceptLink.FindString(text))
	require.NoError(t, err)
	return path.Base(link.Path)
}

var acceptLink = regexp.MustCompile(`https?://\S+`)

// An Invitation a token sent is accepted while the token is live.
func TestATokensInvitationAdmitsWhenAccepted(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationPeopleDeskByTokenToken}
	form := &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("Ada Lovelace"), Password: siteapi.NewOptString("correct horse battery staple"),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}

	// test writes: the write by another surface is a step of the rule under test
	err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	address, err := emailaddress.Parse(fixtures.InvitationPeopleDeskByTokenEmail)
	require.NoError(t, err)
	joined := env.Unscoped.User.Query().Where(user.EmailEqualFold(address)).OnlyX(t.Context())
	places := membershipsOf(t, env, joined.ID)
	assert.Equal(t, []string{"PeopleDesk: member"}, places)
}

// The Invitation never outlives the token that sent it.
func TestATokensInvitationExpiresWithTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	expiring := organizationCaller(t, env, fixtures.OrganizationTokenHarborExpiringPrefix, fixtures.OrganizationTokenHarborExpiringSecret)
	token := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationTokenHarborExpiringID)
	expires := lo.FromPtr(token.ExpiresAt)

	invited, err := expiring.OrganizationPeopleInvite(t.Context(), harborInvitation("ada@example.com"), harborInviteParams())

	require.NoError(t, err)
	stored := invitationsOf(t, env, "ada@example.com")
	kept := lo.Map(stored, func(i *ent.Invitation, _ int) int64 { return i.ExpiresAt.Unix() })
	assert.Equal(t, []int64{expires.Unix()}, kept)
	answered := lo.Map(invited.Invitations, func(i externalapi.OrganizationInvitationResource, _ int) int64 { return time.Time(i.ExpiresAt).Unix() })
	assert.Equal(t, []int64{expires.Unix()}, answered)
}

// changeRole is the parameters of a Role change in Harbor's Organization.
func changeRole(workspaceID, membershipID int64) externalapi.OrganizationPeopleChangeRoleParams {
	return externalapi.OrganizationPeopleChangeRoleParams{
		OrganizationID: harbor,
		WorkspaceID:    testhelper.EID[externalapi.EntityID](workspaceID),
		MembershipID:   testhelper.EID[externalapi.EntityID](membershipID),
	}
}

func TestATokenChangesARole(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID, membershipID int64
		to                        externalapi.OrganizationGrantedRole
		answer                    externalapi.OrganizationPersonRole
		stored                    role.Role
	}{
		"member to admin": {
			fixtures.HarborBakeryID, fixtures.HarborTessBakeryMembershipID,
			externalapi.OrganizationGrantedRoleAdmin, externalapi.OrganizationPersonRoleAdmin, role.Admin,
		},
		"admin to member": {
			fixtures.HarborCyclesID, fixtures.HarborTessCyclesMembershipID,
			externalapi.OrganizationGrantedRoleMember, externalapi.OrganizationPersonRoleMember, role.Member,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			joiners := harborWriter(t, env)
			form := &externalapi.UpdateOrganizationMembershipInput{Role: tc.to}

			// test writes: the Role change is the operation under test
			changed, err := joiners.OrganizationPeopleChangeRole(t.Context(), form, changeRole(tc.workspaceID, tc.membershipID))

			require.NoError(t, err)
			assert.Equal(t, tc.answer, changed.Role)
			assert.Equal(t, tc.membershipID, testhelper.Key(changed.ID))
			stored := env.Unscoped.Membership.GetX(t.Context(), tc.membershipID)
			assert.Equal(t, tc.stored, stored.Role)
			actors := actorsOf(t, env, tc.workspaceID, auditaction.MembershipUpdate)
			assert.Equal(t, []string{"organization_token joiners"}, actors)
		})
	}
}

func TestATokenNeitherTakesTheOwnerRoleNorReachesAnotherOrganization(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID, membershipID int64
		to                        externalapi.OrganizationGrantedRole
		status                    int
		kept                      role.Role
	}{
		"Tess's Owner role": {fixtures.HarborDentalID, fixtures.HarborTessDentalMembershipID, externalapi.OrganizationGrantedRoleAdmin, http.StatusConflict, role.Owner},
		"Wes's Owner role":  {fixtures.HarborBakeryID, fixtures.HarborWesBakeryMembershipID, externalapi.OrganizationGrantedRoleMember, http.StatusConflict, role.Owner},
		"a Workspace of another Organization": {
			fixtures.AcmeID, fixtures.AcmeMemberMembershipID, externalapi.OrganizationGrantedRoleAdmin, http.StatusNotFound, role.Member,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			joiners := harborWriter(t, env)
			form := &externalapi.UpdateOrganizationMembershipInput{Role: tc.to}

			// test writes: the Role change is the operation under test: it is refused
			_, err := joiners.OrganizationPeopleChangeRole(t.Context(), form, changeRole(tc.workspaceID, tc.membershipID))

			testhelper.ExternalRefusal(t, err, tc.status)
			stored := env.Unscoped.Membership.GetX(t.Context(), tc.membershipID)
			assert.Equal(t, tc.kept, stored.Role)
		})
	}
}

// The contract has no `owner` to give, so it is sent as the bytes a script could send.
func TestATokenGivesNoOwnerRole(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := credentials.OrganizationToken.Value(fixtures.OrganizationTokenHarborWritingPrefix, fixtures.OrganizationTokenHarborWritingSecret)
	address := applink.At(paths.API, "organizations", testhelper.ID(fixtures.HarborOrganizationID),
		"workspaces", testhelper.ID(fixtures.HarborBakeryID), "memberships", testhelper.ID(fixtures.HarborTessBakeryMembershipID))
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPatch, address.String(), strings.NewReader(`{"role":"owner"}`))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Content-Type", "application/merge-patch+json")

	res, err := env.Transport(nil).Do(req)

	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
	places := membershipsOf(t, env, fixtures.HarborTessID)
	assert.Equal(t, tessAsInTheFixtures, places)
}

func deactivation(userID int64, key ...string) externalapi.OrganizationPeopleDeactivateParams {
	params := externalapi.OrganizationPeopleDeactivateParams{OrganizationID: harbor, UserID: testhelper.EID[externalapi.EntityID](userID)}
	if len(key) > 0 {
		params.IdempotencyKey = externalapi.NewOptString(key[0])
	}
	return params
}

// Wes owns Dental beside Tess, so she is the only Owner nowhere.
func TestATokenDeactivatesAPersonEverywhere(t *testing.T) {
	env := testhelper.Setup(t)
	joiners := harborWriter(t, env)

	// test writes: the Deactivation is the operation under test
	err := joiners.OrganizationPeopleDeactivate(t.Context(), deactivation(fixtures.HarborTessID))

	require.NoError(t, err)
	places := membershipsOf(t, env, fixtures.HarborTessID)
	assert.Equal(t, []string{
		"Harbor Bakery: member (deactivated)", "Harbor Cycles: admin (deactivated)", "Harbor Dental: owner (deactivated)",
		"Tess Studio: owner",
	}, places)
	actors := actorsOf(t, env, fixtures.HarborDentalID, auditaction.MembershipDeactivate)
	assert.Equal(t, []string{"organization_token joiners"}, actors)
}

func TestATokenDoesNotDeactivateTheOnlyOwnerOfAWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	joiners := harborWriter(t, env)
	before := membershipsOf(t, env, fixtures.HarborWorkspaceOwnerWesID)

	// test writes: the Deactivation is the operation under test: it is refused
	err := joiners.OrganizationPeopleDeactivate(t.Context(), deactivation(fixtures.HarborWorkspaceOwnerWesID))

	problem := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, problem.Detail.Value, "Harbor Bakery, Harbor Cycles, Harbor Florist")
	assert.NotContains(t, problem.Detail.Value, "Harbor Dental")
	after := membershipsOf(t, env, fixtures.HarborWorkspaceOwnerWesID)
	assert.Equal(t, before, after)
}

func TestATokenDoesNotDeactivateAnOrganizationOwner(t *testing.T) {
	for name, tc := range map[string]struct {
		userID int64
		status int
	}{
		"its Organization Owner":           {fixtures.HarborOrgOwnerNadiaID, http.StatusConflict},
		"a person of another Organization": {fixtures.OwnerJohnID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			joiners := harborWriter(t, env)
			before := membershipsOf(t, env, tc.userID)

			// test writes: the Deactivation is the operation under test: it is refused
			err := joiners.OrganizationPeopleDeactivate(t.Context(), deactivation(tc.userID))

			testhelper.ExternalRefusal(t, err, tc.status)
			after := membershipsOf(t, env, tc.userID)
			assert.Equal(t, before, after)
			owns, err := env.Unscoped.OrganizationRole.Query().Where(entorganizationrole.UserID(tc.userID)).Exist(t.Context())
			require.NoError(t, err)
			assert.True(t, owns)
		})
	}
}

// Tidewater's frontend invited one address in the last 24 hours, which a token's invitations count
// against too.
func TestATokensInvitationsCountAgainstTheDailyLimitWithTheFrontends(t *testing.T) {
	conflict := func(t *testing.T, err error) {
		t.Helper()
		testhelper.ExternalRefusal(t, err, http.StatusConflict)
	}
	accepted := func(t *testing.T, err error) {
		t.Helper()
		require.NoError(t, err)
	}
	for name, tc := range map[string]struct {
		emails   []externalapi.EmailAddress
		invited  []string
		answered func(*testing.T, error)
	}{
		"past the room left": {emails: []externalapi.EmailAddress{"second@example.com", "third@example.com"}, invited: []string{}, answered: conflict},
		"the room left":      {emails: []externalapi.EmailAddress{"second@example.com"}, invited: []string{"second@example.com"}, answered: accepted},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 2 }))
			joiners := organizationCaller(t, env, fixtures.OrganizationTokenTidewaterJoinersPrefix, fixtures.OrganizationTokenTidewaterJoinersSecret)
			form := &externalapi.CreateOrganizationInvitationsInput{
				Emails: tc.emails,
				Workspaces: []externalapi.OrganizationInvitationWorkspaceInput{
					{WorkspaceID: testhelper.EID[externalapi.EntityID](fixtures.TidewaterMillID), Role: externalapi.OrganizationGrantedRoleMember},
				},
			}
			params := externalapi.OrganizationPeopleInviteParams{OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.TidewaterOrganizationID)}

			_, err := joiners.OrganizationPeopleInvite(t.Context(), form, params)

			tc.answered(t, err)
			stored, err := env.Unscoped.Invitation.Query().Where(invitation.OrganizationTokenID(fixtures.OrganizationTokenTidewaterJoinersID)).All(t.Context())
			require.NoError(t, err)
			emails := lo.Map(stored, func(i *ent.Invitation, _ int) string { return i.Email.String() })
			assert.Equal(t, tc.invited, emails)
		})
	}
}

// A repeat sends no second email and counts no address twice, also after the first answer was lost
// on the server (ADR 0245): the fixture key holds what its attempt invited, with its answer lost.
func TestARepeatedIdempotencyKeyInvitesOnce(t *testing.T) {
	env := testhelper.Setup(t)

	rec := postAsPeopleDesk(t, env, "invitations", fixtures.OrganizationIdempotencyKeyMadeInvitationsKey,
		`{"emails":["newhand@peopledesk.test"],"workspaces":[{"workspaceId":"4810000","role":"member"}]}`)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var answered externalapi.CreatedOrganizationInvitations
	require.NoError(t, answered.UnmarshalJSON(rec.Body.Bytes()))
	assert.Equal(t, []externalapi.OrganizationInvitationResource{{
		ID:        testhelper.EID[externalapi.EntityID](fixtures.InvitationPeopleDeskByTokenID),
		Email:     "newhand@peopledesk.test",
		ExpiresAt: externalapi.Timestamp(time.Date(2027, time.December, 31, 0, 0, 0, 0, time.UTC)),
	}}, answered.Invitations)
	assert.Empty(t, answered.Skipped)
	recipients := recipientsOf(env)
	assert.Empty(t, recipients, "no second email")
	counted, err := env.Unscoped.InvitedAddress.Query().
		Where(invitedaddress.OrganizationID(fixtures.PeopleDeskOrganizationID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, counted, "no address is counted twice")
	pending, err := env.Unscoped.Invitation.Query().Where(invitation.OrganizationID(fixtures.PeopleDeskOrganizationID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.InvitationPeopleDeskByTokenID}, pending)
}

// The Leaver is Deactivated everywhere already: Deactivating them again succeeds and records nothing.
func TestARepeatedDeactivationSucceedsAndRecordsNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	joiners := peopleDeskBearer(t, env, fixtures.OrganizationTokenPeopleDeskPrefix, fixtures.OrganizationTokenPeopleDeskSecret)
	before := env.Unscoped.Membership.GetX(t.Context(), fixtures.PeopleDeskLeaverMembershipID)
	params := externalapi.OrganizationPeopleDeactivateParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.PeopleDeskOrganizationID),
		UserID:         testhelper.EID[externalapi.EntityID](fixtures.PeopleDeskLeaverID),
	}

	// test writes: the repeated Deactivation is the operation under test
	err := joiners.OrganizationPeopleDeactivate(t.Context(), params)

	require.NoError(t, err)
	recorded := env.AuditEntries(t, fixtures.PeopleDeskID, auditaction.MembershipDeactivate)
	assert.Empty(t, recorded)
	after := env.Unscoped.Membership.GetX(t.Context(), fixtures.PeopleDeskLeaverMembershipID)
	assert.Equal(t, before.DeactivatedAt, after.DeactivatedAt)
}

// Deactivate everywhere ends the Billing member role with the rest of the access, and the
// Organization audit log names the token (ADR 0412).
func TestATokenDeactivatingABillingMemberEndsTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	joiners := harborWriter(t, env)

	// test writes: the Deactivation is the operation under test
	err := joiners.OrganizationPeopleDeactivate(t.Context(), deactivation(fixtures.HarborBillingBoID))

	require.NoError(t, err)
	holds, err := env.Unscoped.OrganizationRole.Query().
		Where(entorganizationrole.OrganizationID(fixtures.HarborOrganizationID), entorganizationrole.UserID(fixtures.HarborBillingBoID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, holds)
	entries := env.OrganizationAuditEntries(t, fixtures.HarborOrganizationID, organizationaudit.ActionBillingMemberRemove)
	actors := lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string {
		return string(e.ActorKind) + " " + lo.FromPtr(e.ActorName)
	})
	assert.Equal(t, []string{"organization_token joiners"}, actors)
}

// previewInvitations, previewRoleChange and previewEverywhere ask the domain what an operation of the
// caller would come to, without doing it.
func previewInvitations(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller, emails ...string) (invitations.OrganizationPlan, error) {
	t.Helper()
	return testhelper.Module[*invitations.Module](env).PreviewFromOrganization(t.Context(), caller, invitations.OrganizationInviteInput{
		Emails: emails, Workspaces: []invitations.Place{{WorkspaceID: fixtures.HarborBakeryID, Role: "member"}},
	})
}

// previewRoleChange is the Role the Membership had before the change that is asked about.
func previewRoleChange(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller, workspaceID, membershipID int64, to role.Role) (role.Role, error) {
	t.Helper()
	// test writes: the preview is the operation under test: it runs the change and rolls it back
	change, err := testhelper.Module[*teammembers.UseCase](env).PreviewRoleChangeInOrganization(t.Context(), caller,
		teammembers.OrganizationRoleChangeInput{WorkspaceID: workspaceID, MembershipID: membershipID, Role: to})
	if err != nil {
		return "", err
	}
	return change.Membership.Role, nil
}

// previewEverywhere is the ids of the Workspaces a Deactivation everywhere would end the access to.
func previewEverywhere(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller, userID int64) ([]int64, error) {
	t.Helper()
	// test writes: the preview is the operation under test: it runs the change and rolls it back
	lost, err := testhelper.Module[*teammembers.UseCase](env).PreviewEverywhere(t.Context(), caller, userID)
	if err != nil {
		return nil, err
	}
	return lo.Map(lost.Loses, func(w *ent.Workspace, _ int) int64 { return w.ID }), nil
}

// What an operation would refuse is asked of the domain without doing it, as an Approval over /mcp
// does before it asks (ADR 0365).
func TestEachChangeOfPeopleIsRefusedBeforeItIsDone(t *testing.T) {
	for name, ask := range map[string]func(*testing.T, *testhelper.TestEnv, organizations.Caller){
		"an invitation says whom it would invite": func(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller) {
			t.Helper()
			plan, err := previewInvitations(t, env, caller, "ada@example.com")

			require.NoError(t, err)
			planned := lo.Map(plan.Invites, func(i invitations.PlannedInvite, _ int) string { return string(i.Email) })
			assert.Equal(t, []string{"ada@example.com"}, planned)
		},
		"an invitation past the daily limit": func(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller) {
			t.Helper()
			_, err := previewInvitations(t, env, caller, "ada@example.com", "grace@example.com")

			require.ErrorIs(t, err, invitations.ErrInvitationLimit)
		},
		"a Role change says the Role before it": func(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller) {
			t.Helper()
			before, err := previewRoleChange(t, env, caller, fixtures.HarborBakeryID, fixtures.HarborTessBakeryMembershipID, role.Admin)

			require.NoError(t, err)
			assert.Equal(t, role.Member, before)
		},
		"a change of an Owner's Role": func(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller) {
			t.Helper()
			_, err := previewRoleChange(t, env, caller, fixtures.HarborDentalID, fixtures.HarborTessDentalMembershipID, role.Member)

			require.ErrorIs(t, err, memberships.ErrOwnersRoleByOrganization)
		},
		"a Deactivation of the only Owner": func(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller) {
			t.Helper()
			_, err := previewEverywhere(t, env, caller, fixtures.HarborWorkspaceOwnerWesID)

			require.ErrorIs(t, err, teammembers.ErrDeactivateOnlyOwner)
		},
		"a Deactivation says what is lost": func(t *testing.T, env *testhelper.TestEnv, caller organizations.Caller) {
			t.Helper()
			loses, err := previewEverywhere(t, env, caller, fixtures.HarborTessID)

			require.NoError(t, err)
			assert.ElementsMatch(t, []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborDentalID}, loses)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 1 }))
			caller := organizations.Caller{
				OrganizationID: fixtures.HarborOrganizationID, TokenID: fixtures.OrganizationTokenHarborReadingAndWritingID, Role: orgrole.Owner,
				Actor: events.OrganizationTokenActor(events.ActorToken{ID: fixtures.OrganizationTokenHarborReadingAndWritingID, Name: "joiners"}),
			}

			ask(t, env, caller)

			places := membershipsOf(t, env, fixtures.HarborTessID)
			assert.Equal(t, tessAsInTheFixtures, places)
			pending := invitationsOf(t, env, "ada@example.com")
			assert.Empty(t, pending)
			recipients := recipientsOf(env)
			assert.Empty(t, recipients)
		})
	}
}
