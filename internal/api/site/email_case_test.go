package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// An address is one account whatever case it is typed in (emailaddress.Address): it
// is stored lower-cased, so a second Sign-up in another case finds the first one instead of making
// a second account that sign-in could never reach.

// emailCaseEnv is an Instance that does not verify addresses, so a Sign-up says that one is taken.
func emailCaseEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
}

// emailCaseAddresses are the stored addresses that are address but for the case.
func emailCaseAddresses(t *testing.T, env *testhelper.TestEnv, address string) []string {
	t.Helper()
	stored, err := env.DB.User.Query().Where(entuser.EmailEqualFold(emailaddress.Address(address))).Select(entuser.FieldEmail).Strings(t.Context())
	require.NoError(t, err)
	return stored
}

func TestSiteAuthSignUpsCreateStoresTheAddressLowerCased(t *testing.T) {
	env := emailCaseEnv(t)
	grace := env.SiteAnonymous(t)
	form := fakeJoinLinkSignUpForm(gofakeit.New(1), "")
	form.Email = "Grace@Example.com"

	_, err := grace.SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	stored := emailCaseAddresses(t, env, "grace@example.com")
	assert.Equal(t, []string{"grace@example.com"}, stored)
}

func TestSiteAuthSignUpsCreateOfATakenAddressInAnotherCaseIsRefused(t *testing.T) {
	env := emailCaseEnv(t)
	anonymous := env.SiteAnonymous(t)
	form := fakeJoinLinkSignUpForm(gofakeit.New(1), "")
	form.Email = "Mary@ACME.test"

	_, err := anonymous.SiteAuthSignUpsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	stored := emailCaseAddresses(t, env, fixtures.MemberMaryEmail)
	assert.Equal(t, []string{fixtures.MemberMaryEmail}, stored)
}

func TestSiteAuthLoginTakesTheAddressInAnotherCase(t *testing.T) {
	env := testhelper.Setup(t)

	status := loginStatus(t, env, "MARY@acme.test", fixtures.MemberMaryPassword)

	assert.Equal(t, http.StatusOK, status)
}

// An Owner invites an address as typed in the frontend, spaces around it included: the server trims
// it and stores it lower-cased (ADR 0206).
func TestSiteInvitationsCreateTakesTheAddressAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{"  NewUser@Example.com "}

	created, err := john.SiteInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	invited := lo.Map(created.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) siteapi.EmailAddress { return i.Resource.Email })
	require.Equal(t, []siteapi.EmailAddress{"newuser@example.com"}, invited)
	stored := storedInvitation(t, env, testhelper.Key(created.Invitations[0].Resource.ID))
	assert.Equal(t, "newuser@example.com", stored.Email.String())
}

// The same address in another case renews the one Invitation.
func TestSiteInvitationsCreateOfAnInvitedAddressInAnotherCaseRenewsItsInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{"Invited@ACME.test"}
	before := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)

	created, err := john.SiteInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	renewed := lo.Map(created.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) siteapi.EntityID { return i.Resource.ID })
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.InvitationAcmePendingID)}, renewed)
	after := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, before, after)
}

func TestSiteInvitationsCreateOfAPaddedWordThatIsNoAddressIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{"  newuser "}
	before := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)

	_, err := john.SiteInvitationsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := lo.Keys(refused.Fields)
	assert.Equal(t, []string{"emails[0]"}, fields)
	after := pendingInvitationsOf(t, env, fixtures.AcmeOrganizationID)
	assert.Equal(t, before, after)
}
