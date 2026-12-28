package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func appoint(t *testing.T, c *siteapi.Client, userID int64) error {
	t.Helper()
	// test writes: the appointment is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationOwnersAppoint(t.Context(), siteapi.SiteOrganizationOwnersAppointParams{
		OrganizationID: harborOrganization, UserID: testhelper.EID[siteapi.EntityID](userID),
	})
}

func removeOwner(t *testing.T, c *siteapi.Client, userID int64) error {
	t.Helper()
	// test writes: the removal is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationOwnersRemove(t.Context(), siteapi.SiteOrganizationOwnersRemoveParams{
		OrganizationID: harborOrganization, UserID: testhelper.EID[siteapi.EntityID](userID),
	})
}

func handOver(t *testing.T, c *siteapi.Client, userID int64) error {
	t.Helper()
	// test writes: the handover is the operation under test: every caller asserts its outcome
	return c.SiteOrganizationOwnersHandOver(t.Context(), siteapi.SiteOrganizationOwnersHandOverParams{
		OrganizationID: harborOrganization, UserID: testhelper.EID[siteapi.EntityID](userID),
	})
}

// opensHarbor is whether the Organization's own pages answer c.
func opensHarbor(t *testing.T, c *siteapi.Client) bool {
	t.Helper()
	_, err := c.SiteOrganizationsGet(t.Context(), siteapi.SiteOrganizationsGetParams{OrganizationID: harborOrganization})
	if err != nil {
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	}
	return err == nil
}

// workspaceRoles is the Workspaces the User is in, as name and Role.
func workspaceRoles(t *testing.T, c *siteapi.Client) []string {
	t.Helper()
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	return lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) string { return w.Name + " " + string(w.Role) })
}

// harborRecord is the Organization audit log of Harbor, each entry as its action, who made it and
// what changed.
func harborRecord(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(env.OrganizationAuditEntries(t, fixtures.HarborOrganizationID), func(e *ent.OrganizationAuditEntry, _ int) string {
		diff, err := json.Marshal(e.Diff)
		require.NoError(t, err)
		return e.Action + " by " + lo.FromPtr(e.ActorName) + " " + string(diff)
	})
}

const (
	devonOwner = `{"id":1330003,"name":"Devon Park"}`
	nadiaOwner = `{"id":1330000,"name":"Nadia Okafor"}`
)

func TestAnOrganizationOwnerAppointsAMemberOfOneWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	devon := env.SiteActor(t, fixtures.HarborDevonEmail)
	before := workspaceRoles(t, devon)

	err := appoint(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), fixtures.HarborDevonID)

	require.NoError(t, err)
	opensDevon := opensHarbor(t, devon)
	assert.True(t, opensDevon)
	rolesDevonAfter := workspaceRoles(t, devon)
	assert.Equal(t, before, rolesDevonAfter, "the role is in no Workspace the person was not in")
	assert.Equal(t, []string{"Harbor Bakery member"}, before)
	record := harborRecord(t, env)
	assert.Equal(t, []string{`organization.owner_appoint by Nadia Okafor {"owner":{"to":` + devonOwner + `}}`}, record)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

func TestAnOrganizationOwnerAppointedAgainChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	err := appoint(t, nadia, fixtures.HarborOrgOwnerNadiaID)

	require.NoError(t, err)
	record := harborRecord(t, env)
	assert.Empty(t, record)
}

// Bo is a Billing member who is only invited into a Workspace, Mary is of another Organization.
func TestAPersonInNoneOfItsWorkspacesIsNotAppointed(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for name, userID := range map[string]int64{
		"a Billing member with no Workspace": fixtures.HarborBillingBoID,
		"a person of another Organization":   fixtures.MemberMaryID,
		"nobody":                             999999,
	} {
		t.Run(name, func(t *testing.T) {
			err := appoint(t, nadia, userID)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
	record := harborRecord(t, env)
	assert.Empty(t, record)
}

func TestADeactivatedMemberIsNotAppointed(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: Devon's one live Membership is ended through the team, the state under test
	_, err := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail).SiteMembershipsDeactivate(t.Context(),
		deactivateParams(fixtures.HarborBakeryID, fixtures.HarborDevonBakeryMembershipID))
	require.NoError(t, err)

	err = appoint(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), fixtures.HarborDevonID)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestTheLastOrganizationOwnerCannotGiveUpTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	err := removeOwner(t, nadia, fixtures.HarborOrgOwnerNadiaID)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(refused), "hand the organization over", "it says what to do instead")
	opensNadia := opensHarbor(t, nadia)
	assert.True(t, opensNadia)
	record := harborRecord(t, env)
	assert.Empty(t, record)
}

func TestWithASecondOneAnOrganizationOwnerGivesUpTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	err := appoint(t, nadia, fixtures.HarborDevonID)
	require.NoError(t, err)

	err = removeOwner(t, nadia, fixtures.HarborOrgOwnerNadiaID)

	require.NoError(t, err)
	opensNadia := opensHarbor(t, nadia)
	assert.False(t, opensNadia)
	opensDevon := opensHarbor(t, env.SiteActor(t, fixtures.HarborDevonEmail))
	assert.True(t, opensDevon)
	record := harborRecord(t, env)
	assert.Equal(t, []string{
		`organization.owner_appoint by Nadia Okafor {"owner":{"to":` + devonOwner + `}}`,
		`organization.owner_remove by Nadia Okafor {"owner":{"from":` + nadiaOwner + `}}`,
	}, record)
}

func TestTakingTheRoleFromAnotherChangesNoMembership(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	err := appoint(t, nadia, fixtures.HarborTessID)
	require.NoError(t, err)
	tess := env.SiteActor(t, fixtures.HarborTessEmail)
	before := workspaceRoles(t, tess)

	err = removeOwner(t, nadia, fixtures.HarborTessID)

	require.NoError(t, err)
	opensTess := opensHarbor(t, tess)
	assert.False(t, opensTess)
	rolesTessAfter := workspaceRoles(t, tess)
	assert.Equal(t, before, rolesTessAfter)
}

func TestOnlyAnOrganizationOwnerChangesTheOrganizationOwners(t *testing.T) {
	env := testhelper.Setup(t)

	for name, want := range map[string]struct {
		email  string
		status int
	}{
		"a Billing member":        {fixtures.HarborBillingBoEmail, http.StatusForbidden},
		"an Owner of a Workspace": {fixtures.HarborWorkspaceOwnerWesEmail, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			c := env.SiteActor(t, want.email)

			appointErr := appoint(t, c, fixtures.HarborDevonID)
			removeErr := removeOwner(t, c, fixtures.HarborOrgOwnerNadiaID)
			handOverErr := handOver(t, c, fixtures.HarborTessID)

			testhelper.SiteRefusal(t, appointErr, want.status)
			testhelper.SiteRefusal(t, removeErr, want.status)
			testhelper.SiteRefusal(t, handOverErr, want.status)
		})
	}
	record := harborRecord(t, env)
	assert.Empty(t, record)
}

func TestRemovingAPersonWhoIsNoOrganizationOwnerIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	err := removeOwner(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), fixtures.HarborDevonID)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	record := harborRecord(t, env)
	assert.Empty(t, record)
}

// Each gives up their own role, so neither is refused as a caller the other removed: the second
// is refused as the last.
func TestTwoOrganizationOwnersGivingUpTheRoleAtOnceLeaveOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	err := appoint(t, nadia, fixtures.HarborDevonID)
	require.NoError(t, err)
	devon := env.SiteActor(t, fixtures.HarborDevonEmail)

	errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(fixtures.HarborOrganizationID),
		testhelper.Writer{Name: "nadia", Run: func() error { return removeOwner(t, nadia, fixtures.HarborOrgOwnerNadiaID) }},
		testhelper.Writer{Name: "devon", Run: func() error { return removeOwner(t, devon, fixtures.HarborDevonID) }},
	)

	require.NoError(t, errs["nadia"])
	testhelper.SiteRefusal(t, errs["devon"], http.StatusConflict)
	opensDevon := opensHarbor(t, devon)
	assert.True(t, opensDevon)
	opensNadia := opensHarbor(t, nadia)
	assert.False(t, opensNadia)
}

func TestAnAppointmentAndADeactivationEverywhereAtOnceLeaveNoDeactivatedOrganizationOwner(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(fixtures.HarborOrganizationID),
		testhelper.Writer{Name: "appoint", Run: func() error { return appoint(t, nadia, fixtures.HarborTessID) }},
		testhelper.Writer{Name: "deactivate", Run: func() error {
			return deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborTessID)
		}},
	)

	require.NoError(t, errs["appoint"])
	testhelper.SiteRefusal(t, errs["deactivate"], http.StatusConflict)
}

func TestHandingTheOrganizationOverMovesTheRoleAndTellsThePerson(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	err := handOver(t, nadia, fixtures.HarborTessID)

	require.NoError(t, err)
	opensNadia := opensHarbor(t, nadia)
	assert.False(t, opensNadia)
	opensTess := opensHarbor(t, env.SiteActor(t, fixtures.HarborTessEmail))
	assert.True(t, opensTess)
	record := harborRecord(t, env)
	assert.Equal(t, []string{
		`organization.hand_over by Nadia Okafor {"owner":{"from":` + nadiaOwner + `,"to":{"id":1330002,"name":"Tess Romero"}}}`,
	}, record)
	mail := env.SystemMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.HarborTessEmail}, recipients)
	assert.Contains(t, mail[0].Subject, "Harbor Agency")
	assert.Contains(t, mail[0].Text, "Nadia Okafor")
	assert.Contains(t, mail[0].Text, "/organizations/1330000/general")
}

func TestTheOrganizationIsHandedOverOnlyToAWorkspaceOwnerWhoHasNoRoleInIt(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for name, want := range map[string]struct {
		userID int64
		status int
	}{
		"a member who owns no Workspace":   {fixtures.HarborDevonID, http.StatusConflict},
		"oneself":                          {fixtures.HarborOrgOwnerNadiaID, http.StatusConflict},
		"a person of another Organization": {fixtures.OwnerJaneID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			err := handOver(t, nadia, want.userID)

			testhelper.SiteRefusal(t, err, want.status)
		})
	}
	opensNadia := opensHarbor(t, nadia)
	assert.True(t, opensNadia)
	record := harborRecord(t, env)
	assert.Empty(t, record)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

func TestTheLastOrganizationOwnerDeletesThemselfOnlyAfterHandingOver(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	proof := &deleteUserInput{CurrentPassword: siteapi.NewOptString(fixtures.HarborOrgOwnerNadiaPassword)}

	err := deleteUser(t, env, nadia, proof)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []siteapi.SiteErrorOrganization{{ID: harborOrganization, Name: fixtures.HarborOrganizationName}}, refused.Organizations)
	assert.Empty(t, refused.Workspaces)
	exists := userExists(t, env, fixtures.HarborOrgOwnerNadiaEmail)
	assert.True(t, exists)
	record := harborRecord(t, env)
	assert.Empty(t, record)

	err = handOver(t, nadia, fixtures.HarborTessID)
	require.NoError(t, err)
	err = deleteUser(t, env, nadia, proof)

	require.NoError(t, err)
	exists = userExists(t, env, fixtures.HarborOrgOwnerNadiaEmail)
	assert.False(t, exists)
}

// The role goes with the User, and the record of the Organization says so.
func TestAnOrganizationOwnerWhoIsNotTheLastDeletesThemself(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	err := appoint(t, nadia, fixtures.HarborDevonID)
	require.NoError(t, err)

	err = deleteUser(t, env, nadia, &deleteUserInput{CurrentPassword: siteapi.NewOptString(fixtures.HarborOrgOwnerNadiaPassword)})

	require.NoError(t, err)
	record := harborRecord(t, env)
	assert.Contains(t, record, `organization.owner_remove by Nadia Okafor {"owner":{"from":`+nadiaOwner+`}}`)
}

func TestAUserDeletionAndAGivingUpAtOnceLeaveAnOrganizationOwner(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	err := appoint(t, nadia, fixtures.HarborDevonID)
	require.NoError(t, err)
	devon := env.SiteActor(t, fixtures.HarborDevonEmail)
	proven, err := proveUser(t, env, nadia, &deleteUserInput{CurrentPassword: siteapi.NewOptString(fixtures.HarborOrgOwnerNadiaPassword)})
	require.NoError(t, err)

	errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(fixtures.HarborOrganizationID),
		testhelper.Writer{Name: "devon", Run: func() error { return removeOwner(t, devon, fixtures.HarborDevonID) }},
		testhelper.Writer{Name: "nadia", Run: func() error {
			// test writes: the deletion is the writer under test
			_, err := proven.SiteUserDeleteMe(t.Context())
			return err
		}},
	)

	require.NoError(t, errs["devon"])
	testhelper.SiteRefusal(t, errs["nadia"], http.StatusBadRequest)
}
