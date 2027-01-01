package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Every way a person sets a password, a name or an address of their own goes through the same
// rules as Sign-up (internal/kernel/validation), so none of them is a way around it.

const (
	shortPasswordMessage = "the password must be 8 to 256 characters long"
	badNameMessage       = "the name must be at most 100 characters on one line, with at least one visible character and no control or invisible ones"
	badAddressMessage    = "enter an email address you can receive mail at, like name@example.com"
)

// A Taken address is answered as a new one: nothing says that it is taken.
func TestAccountFieldRulesRefuseASignUp(t *testing.T) {
	env := testhelper.Setup(t)
	for name, refusal := range map[string]struct {
		edit   func(*siteapi.SiteSignUpInput)
		fields siteapi.SiteErrorFields
		// holders are the names of the accounts at the address the request names, as they stay.
		holders []string
	}{
		"with a name that breaks a line": {
			func(form *siteapi.SiteSignUpInput) { form.Name = "Grace\r\nBcc: all@example.com" },
			siteapi.SiteErrorFields{"name": badNameMessage},
			[]string{},
		},
		"of a Taken address with a bad name": {
			func(form *siteapi.SiteSignUpInput) {
				form.Name, form.Email = "John\u2028Smith", fixtures.OwnerJohnEmail
			},
			siteapi.SiteErrorFields{"name": badNameMessage},
			[]string{fixtures.OwnerJohnName},
		},
		"with a password of spaces": {
			func(form *siteapi.SiteSignUpInput) { form.Password = siteapi.NewOptString("        ") },
			siteapi.SiteErrorFields{"password": "the password must not be only spaces"},
			[]string{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeSignUpForm(gofakeit.New(1))
			form.Email = "grace@example.com"
			refusal.edit(form)

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, refusal.fields, refused.Fields)
			assert.Empty(t, env.SystemMail.Messages())
			held, err := env.Unscoped.User.Query().Where(user.EmailEqualFold(emailaddress.Address(form.Email))).All(t.Context())
			require.NoError(t, err)
			names := lo.Map(held, func(u *ent.User, _ int) string { return u.Name })
			assert.Equal(t, refusal.holders, names)
			assertSigninPassword(t, env, fixtures.OwnerJohnID, fixtures.OwnerJohnPassword)
		})
	}
}

// Only the field at fault is refused, and no account is made.
func TestAccountFieldRulesRefuseAnInvitedAccount(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeNewcomerToken}
	for name, refusal := range map[string]struct {
		edit   func(*siteapi.SiteAcceptInvitationInput)
		fields siteapi.SiteErrorFields
	}{
		"with an invisible name": {
			func(form *siteapi.SiteAcceptInvitationInput) { form.Name = siteapi.NewOptUserName("\u200b\u200d") },
			siteapi.SiteErrorFields{"name": badNameMessage},
		},
		"with a short password": {
			func(form *siteapi.SiteAcceptInvitationInput) { form.Password = siteapi.NewOptString("1") },
			siteapi.SiteErrorFields{"password": shortPasswordMessage},
		},
		"without a password": {
			func(form *siteapi.SiteAcceptInvitationInput) { form.Password = siteapi.NewOptString("") },
			siteapi.SiteErrorFields{"password": "password is required"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeInvitedAccountForm(gofakeit.New(1))
			refusal.edit(form)

			err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, refusal.fields, refused.Fields)
			made, err := env.Unscoped.User.Query().Where(user.Email(emailaddress.Address(fixtures.InvitationAcmeNewcomerEmail))).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, made)
		})
	}
}

// A blank new password is no password, so it is refused rather than read as no change: the answer
// would otherwise say that the password changed.
func TestAccountFieldRulesRefuseAChangeOfTheProfile(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before := env.User(t, fixtures.OwnerJohnID)
	for name, refusal := range map[string]struct {
		form   *siteapi.SiteUpdateMeInput
		fields siteapi.SiteErrorFields
	}{
		"to a name with a bidi override": {
			&siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("John \u202eetisoppo")},
			siteapi.SiteErrorFields{"name": badNameMessage},
		},
		"to a short password": {
			&siteapi.SiteUpdateMeInput{CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword), NewPassword: siteapi.NewOptString("1")},
			siteapi.SiteErrorFields{"newPassword": shortPasswordMessage},
		},
		"to a blank password": {
			&siteapi.SiteUpdateMeInput{CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword), NewPassword: siteapi.NewOptString("")},
			siteapi.SiteErrorFields{"newPassword": "password is required"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := john.SiteUserUpdateMe(t.Context(), refusal.form)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, refusal.fields, refused.Fields)
			stored := env.User(t, fixtures.OwnerJohnID)
			assert.Equal(t, before.Name, stored.Name)
			assert.Equal(t, before.PasswordHash, stored.PasswordHash)
		})
	}
}

// The refused request spends nothing: the link still stands for a better password.
func TestAccountFieldRulesRefuseAShortPasswordOfAResetAndKeepTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	token := signinResetToken(t, env, fixtures.OwnerJohnID)
	form := fakePasswordResetForm(gofakeit.New(1), token)
	form.Password = "1"

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"password": shortPasswordMessage}, refused.Fields)
	assert.Equal(t, shortPasswordMessage, testhelper.SiteMessage(refused), "a single failure is the detail the SPA shows")
	assertSigninPassword(t, env, fixtures.OwnerJohnID, fixtures.OwnerJohnPassword)
	_, err = signinLinks(env).PasswordReset(t.Context(), users.PasswordResetInput{Token: token, Password: "brandnewpass1"})
	assert.NoError(t, err)
}

func TestAccountFieldRulesRefuseAShortPasswordOfAVerificationInAnotherBrowserAndKeepTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	token := signinVerifyToken(t, env, fixtures.SignetUnverifiedUllaID)
	form := fakeVerifyEmailForm(gofakeit.New(1), token)
	form.Password = siteapi.NewOptString("1")

	_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"password": shortPasswordMessage}, refused.Fields)
	ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
	assert.Nil(t, ulla.EmailVerifiedAt)
	assertSigninPassword(t, env, fixtures.SignetUnverifiedUllaID, fixtures.SignetUnverifiedUllaPassword)
	_, err = signinLinks(env).Verification(t.Context(), users.VerificationInput{Token: token, Password: "brandnewpass1"})
	assert.NoError(t, err)
}

func TestAccountFieldRulesRefuseAnInvitationToAnAddressNoMailReaches(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"newcomer@example"}, Role: siteapi.SiteInvitableRoleAdmin}

	_, err := john.SiteInvitationsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"emails[0]": badAddressMessage}, refused.Fields)
	invited, err := env.Unscoped.Invitation.Query().
		Where(invitation.WorkspaceID(fixtures.AcmeID), invitation.EmailEqualFold("newcomer@example")).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, invited)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestAccountFieldRulesRefuseAnEmailChangeToAnAddressNoMailReaches(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeEmailChangeForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.NewEmail = "john@example"

	err := john.SiteUserEmailChangesCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"newEmail": badAddressMessage}, refused.Fields)
	assert.Empty(t, env.SystemMail.Messages())
}
