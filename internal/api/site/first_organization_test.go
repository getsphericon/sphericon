package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func namingOffer(t *testing.T, c *siteapi.Client) *siteapi.SiteFirstOrganizationResource {
	t.Helper()
	offer, err := c.SiteFirstOrganizationGet(t.Context())
	require.NoError(t, err)
	return offer
}

func nameOrganizationOf(t *testing.T, c *siteapi.Client, name string) (*siteapi.SiteFirstWorkspaceResult, error) {
	t.Helper()
	// test writes: naming the Organization is the operation under test: every caller asserts what it makes or how it is refused
	return c.SiteFirstOrganizationCreate(t.Context(), &siteapi.SiteNameOrganizationInput{Name: siteapi.Name(name)})
}

// nameOrganization answers the naming screen with name and returns the first Workspace's id.
func nameOrganization(t *testing.T, c *siteapi.Client, name string) siteapi.EntityID {
	t.Helper()
	first, err := nameOrganizationOf(t, c, name)
	require.NoError(t, err)
	return first.WorkspaceID
}

// madeWorkspace is what the caller's list shows of one Workspace.
type madeWorkspace struct {
	Name         string
	Organization string
	Role         siteapi.SiteMembershipRole
}

func madeWorkspaces(t *testing.T, c *siteapi.Client) []madeWorkspace {
	t.Helper()
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	return lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) madeWorkspace {
		return madeWorkspace{w.Name, w.Organization.Value.Name, w.Role}
	})
}

func ownedWorkspace(name, organization string) []madeWorkspace {
	return []madeWorkspace{{name, organization, siteapi.SiteMembershipRoleOwner}}
}

// askedNothing asserts that the naming screen is not due for c, and that naming is refused.
func askedNothing(t *testing.T, c *siteapi.Client) {
	t.Helper()
	offer := namingOffer(t, c)
	assert.False(t, offer.Due)
	_, err := nameOrganizationOf(t, c, "Uninvited")
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// verifiedPerson signs email up, follows the verify link and returns their session.
func verifiedPerson(t *testing.T, env *testhelper.TestEnv, email string) *siteapi.Client {
	t.Helper()
	res := verify(t, env, signUpLink(t, env, "Grace Hopper", email), formPassword)
	return env.SiteWithToken(t, sessionOf(t, res).Value)
}

func onSaaS(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
}

func TestASignUpFromACompanyIsOfferedItsNameAndEndsInTheWorkspaceNamedByTheDomain(t *testing.T) {
	env := onSaaS(t)
	grace := verifiedPerson(t, env, "grace@mail.northwind.com")

	offer := namingOffer(t, grace)
	first := nameOrganization(t, grace, "Northwind Traders")

	assert.Equal(t, &siteapi.SiteFirstOrganizationResource{Due: true, Name: "Northwind"}, offer)
	made := madeWorkspaces(t, grace)
	assert.Equal(t, ownedWorkspace("northwind.com", "Northwind Traders"), made)
	ws, err := grace.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	userID := userByEmail(t, env, "grace@mail.northwind.com").ID
	owners := ownersOf(t, env, testhelper.Key(ws[0].Organization.Value.ID))
	assert.Equal(t, []int64{userID}, owners)
	created := env.AuditEntries(t, testhelper.Key(first), auditaction.WorkspaceCreate)
	targets := auditTargetIDs(created)
	assert.Equal(t, []string{string(first)}, targets)
}

func TestASignUpThroughAProviderMeetsTheSameScreen(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSaaS))
	ada := testhelper.SigninIdentity{Subject: "google-subject-of-ada", Email: "ada@northwind.com", EmailVerified: true, HostedDomain: "northwind.com", Name: "Ada"}
	signInWith(t, fake, env.NewRedirectBrowser(t), ada, "")
	c := env.SiteActor(t, ada.Email)

	offer := namingOffer(t, c)
	nameOrganization(t, c, offer.Name)

	assert.True(t, offer.Due)
	made := madeWorkspaces(t, c)
	assert.Equal(t, ownedWorkspace("northwind.com", "Northwind"), made)
}

func TestASignUpFromAFreeMailboxIsOfferedNoName(t *testing.T) {
	env := onSaaS(t)
	grace := verifiedPerson(t, env, "grace@gmail.com")

	offer := namingOffer(t, grace)
	nameOrganization(t, grace, "Grace's shop")

	assert.Equal(t, &siteapi.SiteFirstOrganizationResource{Due: true, Name: ""}, offer)
	made := madeWorkspaces(t, grace)
	assert.Equal(t, ownedWorkspace("Grace's shop workspace", "Grace's shop"), made)
}

func TestAnOrganizationNamedAsTheDomainGetsAWorkspaceWithAnotherName(t *testing.T) {
	env := onSaaS(t)
	grace := verifiedPerson(t, env, "grace@northwind.com")

	nameOrganization(t, grace, "northwind.com")

	made := madeWorkspaces(t, grace)
	assert.Equal(t, ownedWorkspace("northwind.com workspace", "northwind.com"), made)
}

func TestABlankOrganizationNameIsRefusedAndTheScreenStays(t *testing.T) {
	env := onSaaS(t)
	grace := verifiedPerson(t, env, "grace@northwind.com")

	_, err := nameOrganizationOf(t, grace, "  ")

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	offer := namingOffer(t, grace)
	assert.True(t, offer.Due)
}

func TestAPersonWhoLeftTheScreenMeetsItAtTheNextSignInAndARepeatMakesNothingMore(t *testing.T) {
	env := onSaaS(t)
	verifiedPerson(t, env, "grace@northwind.com")
	later := env.SiteActor(t, "grace@northwind.com")
	offer := namingOffer(t, later)
	require.True(t, offer.Due)

	first := nameOrganization(t, later, "Northwind")
	again := nameOrganization(t, later, "Another name")

	assert.Equal(t, first, again)
	made := madeWorkspaces(t, later)
	assert.Equal(t, ownedWorkspace("northwind.com", "Northwind"), made)
}

func TestTheSameNamingSentTwiceAtOnceMakesOneOfEach(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.Committed())
	grace := verifiedPerson(t, env, "grace@northwind.com")
	userID := userByEmail(t, env, "grace@northwind.com").ID
	before := allOrganizations(t, env)
	send := func() error {
		_, err := nameOrganizationOf(t, grace, "Northwind")
		return err
	}

	errs := env.QueueBehindKey(t, postgres.OrganizationHomeKey(userID),
		testhelper.Writer{Name: "first", Run: send},
		testhelper.Writer{Name: "second", Run: send},
	)

	require.NoError(t, errs["first"])
	require.NoError(t, errs["second"])
	made := madeWorkspaces(t, grace)
	assert.Equal(t, ownedWorkspace("northwind.com", "Northwind"), made)
	after := allOrganizations(t, env)
	added := organizationNames(after[len(before):])
	assert.Equal(t, []string{"Northwind"}, lo.Values(added))
}

func TestAnInvitedPersonIsAskedNothing(t *testing.T) {
	env := onSaaS(t)
	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Newcomer"), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeColleagueToken})
	require.NoError(t, err)
	invited := env.SiteActor(t, fixtures.InvitationAcmeColleagueEmail)

	askedNothing(t, invited)

	names := workspaceNamesOf(t, env, fixtures.InvitationAcmeColleagueEmail)
	assert.Equal(t, []string{fixtures.AcmeName}, names)
}

func TestOnSelfHostedTheFirstUserNamesTheOrganizationAndTheNextIsAskedOnlyForAWorkspace(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun(), testhelper.WithSignUpOpen(),
		testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
	signUp := func(email string) *siteapi.Client {
		// The first run has no Sign-up items, so the form asks nothing and sends no answers.
		err := trySignUpAnswering(t, env, "Grace Hopper", email, formPassword, nil)
		require.NoError(t, err)
		return env.SiteActor(t, email)
	}
	first := signUp("first@northwind.com")
	offer := namingOffer(t, first)
	require.True(t, offer.Due)
	nameOrganization(t, first, "Northwind")

	second := signUp("second@initech.com")

	askedNothing(t, second)
	createWorkspace(t, second, "Second brand")
	made := madeWorkspaces(t, second)
	assert.Equal(t, ownedWorkspace("Second brand", "Northwind"), made)
}

func TestTheSurveyStaysDueThroughTheNaming(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.WithConfig(func(c *config.Config) { c.SignupSurvey = true }))
	c := verifiedPerson(t, env, "grace@northwind.com")
	before := namingOffer(t, c)
	owed := surveyDue(t, c)

	nameOrganization(t, c, "Northwind")

	assert.True(t, before.Due)
	assert.True(t, owed)
	still := surveyDue(t, c)
	assert.True(t, still)
}
