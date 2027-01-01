package site_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

const (
	linkPath     = "/ui/me/identity-links"
	settingsPath = "/account/security"
)

// mary signs in with the Google account the fixtures link to her (she also has a password).
var mary = testhelper.SigninIdentity{Subject: fixtures.MaryGoogleIdentitySubject, Email: fixtures.MemberMaryEmail, EmailVerified: true, HostedDomain: "acme.test"}

// maryAtWork is another Google account of the same person, with another address.
var maryAtWork = testhelper.SigninIdentity{Subject: "google-subject-of-mary-at-work", Email: "mary@work.test", EmailVerified: true, HostedDomain: "work.test"}

// peopleProviderReturn is what a browser brings back from Google once who consented there: the code and the state
// in the address, and in the cookie the flow it left with, minted here by the module that mints it and stores
// nothing for it. An edit makes the flow what another start does, a link (linkingTo) among them.
func peopleProviderReturn(t *testing.T, env *testhelper.TestEnv, fake *testhelper.FakeSignin, who testhelper.SigninIdentity, edits ...func(*signinprovider.Flow)) siteapi.SiteAuthSignInProviderCallbackParams {
	t.Helper()
	return peopleReturnFrom(t, env, fake, "google", who, edits...)
}

// peopleReturnFrom is peopleProviderReturn from the provider named.
func peopleReturnFrom(t *testing.T, env *testhelper.TestEnv, fake *testhelper.FakeSignin, provider string, who testhelper.SigninIdentity, edits ...func(*signinprovider.Flow)) siteapi.SiteAuthSignInProviderCallbackParams {
	t.Helper()
	providers := testhelper.Module[*signinprovider.Providers](env)
	authURL, flow, err := providers.Start(provider, "")
	require.NoError(t, err)
	lo.ForEach(edits, func(edit func(*signinprovider.Flow), _ int) { edit(&flow) })
	sealed, err := providers.SealFlow(flow)
	require.NoError(t, err)
	callback, err := url.Parse(fake.Authorize(t, authURL, who))
	require.NoError(t, err)
	return siteapi.SiteAuthSignInProviderCallbackParams{
		Provider: provider,
		Code:     siteapi.NewOptString(callback.Query().Get("code")),
		State:    siteapi.NewOptString(callback.Query().Get("state")),
		SIGNIN:   siteapi.NewOptString(sealed),
	}
}

// linkingTo makes the flow one that links the provider's account to the User.
func linkingTo(userID int64) func(*signinprovider.Flow) {
	return func(f *signinprovider.Flow) { f.LinkUserID = userID }
}

// justSignedInByAProvider is a session of a provider login made now, which stands in for the password of a User
// who has none (ADR 0048).
func justSignedInByAProvider(claims *apiauth.SessionClaims) {
	claims.ProviderLogin = jwt.NewNumericDate(time.Now())
}

// identityIDsOf are the ids of the provider accounts linked to the User.
func identityIDsOf(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	ids, err := env.DB.UserIdentity.Query().Where(useridentity.UserID(userID)).Order(ent.Asc(useridentity.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// subjectsOf are the provider accounts linked to the User, by the provider's own ids.
func subjectsOf(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	subjects, err := env.DB.UserIdentity.Query().Where(useridentity.UserID(userID)).Order(ent.Asc(useridentity.FieldID)).Select(useridentity.FieldSubject).Strings(t.Context())
	require.NoError(t, err)
	return subjects
}

// refusedOnSettings is the settings page a refused link lands on, with the reason it shows.
func refusedOnSettings(reason signinreason.Reason) string {
	return settingsPath + "?" + url.Values{"error": {string(reason)}}.Encode()
}

func TestSiteIdentitiesListShowsTheProvidersLinked(t *testing.T) {
	env, _ := signinEnv(t)
	client := env.SiteActor(t, fixtures.MemberMaryEmail)

	list, err := client.SiteIdentitiesList(t.Context())

	require.NoError(t, err)
	ids := lo.Map(list.Items, func(i siteapi.SiteLinkedIdentity, _ int) siteapi.EntityID { return i.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.MaryGoogleIdentityID)}, ids)
	assert.Equal(t, "google", list.Items[0].Provider)
	assert.Equal(t, "Google", list.Items[0].DisplayName)
}

func TestSiteIdentitiesListNeedsASession(t *testing.T) {
	env, _ := signinEnv(t)
	anonymous := env.SiteAnonymous(t)

	_, err := anonymous.SiteIdentitiesList(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
}

// The provider login just made stands in for the password of a User who has none.
func TestSiteIdentitiesListSaysWhatProvesTheUserForALink(t *testing.T) {
	env, _ := signinEnv(t)

	for name, tc := range map[string]struct {
		email          string
		session        func(*apiauth.SessionClaims)
		password, live bool
	}{
		"a password":              {fixtures.MemberMaryEmail, nil, true, false},
		"a provider login of now": {fixtures.ProviderOnlyWrenEmail, justSignedInByAProvider, false, true},
		"nothing yet":             {fixtures.ProviderOnlyWrenEmail, nil, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			client := env.SiteWithToken(t, env.SiteToken(t, tc.email, tc.session))

			list, err := client.SiteIdentitiesList(t.Context())

			require.NoError(t, err)
			assert.Equal(t, tc.password, list.PasswordSet)
			assert.Equal(t, tc.live, list.IdentityProofFresh)
		})
	}
}

func TestSiteIdentitiesLinksCreateSendsTheBrowserToTheProviderWithTheFlowOfTheLink(t *testing.T) {
	env, fake := signinEnv(t)
	client := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := &siteapi.SiteIdentityLinkInput{Provider: "google", CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)}

	started, err := client.SiteIdentitiesLinksCreate(t.Context(), form)

	require.NoError(t, err)
	provider, err := url.Parse(started.Response.RedirectURL)
	require.NoError(t, err)
	assert.Equal(t, fake.Endpoints().AuthURL, provider.Scheme+"://"+provider.Host+provider.Path)
	cookie, err := http.ParseSetCookie(started.SetCookie)
	require.NoError(t, err)
	flow, err := testhelper.Module[*signinprovider.Providers](env).OpenFlow(cookie.Value, "google")
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.MemberMaryID), flow.LinkUserID)
	assert.Equal(t, provider.Query().Get("state"), flow.State)
}

func TestSiteIdentitiesLinksCreateNeedsASession(t *testing.T) {
	env, _ := signinEnv(t)
	anonymous := env.SiteAnonymous(t)

	_, err := anonymous.SiteIdentitiesLinksCreate(t.Context(), &siteapi.SiteIdentityLinkInput{Provider: "google"})

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
}

// ADR 0176: a link asks for the password of a User who has one, as adding a Passkey does, even
// right after a provider login. A blank one is refused under its field, uncounted; a refused start has no flow.
func TestSiteIdentitiesLinksCreateIsRefusedWithoutThePassword(t *testing.T) {
	env, _ := signinEnv(t)

	for name, tc := range map[string]struct {
		password string
		status   int
		message  string
	}{
		"which is blank": {"", http.StatusBadRequest, "current password is required"},
		"which is wrong": {"not the password", http.StatusForbidden, "current password is incorrect"},
	} {
		t.Run(name, func(t *testing.T) {
			client := env.SiteWithToken(t, env.SiteToken(t, fixtures.MemberMaryEmail, justSignedInByAProvider))
			form := &siteapi.SiteIdentityLinkInput{Provider: "google", CurrentPassword: siteapi.NewOptString(tc.password)}

			_, err := client.SiteIdentitiesLinksCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, tc.status)
			message := testhelper.SiteMessage(refused)
			assert.Equal(t, tc.message, message)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

func TestSiteIdentitiesLinksCreateOfAProviderTheInstanceDoesNotOfferIsNotFound(t *testing.T) {
	env, _ := signinEnv(t)
	client := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := &siteapi.SiteIdentityLinkInput{Provider: "myspace", CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)}

	_, err := client.SiteIdentitiesLinksCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The account may have another address than the User: no account is made for it. A new way to sign in ends no
// session, so the epoch stays. ADR 0176: every link tells the owner.
func TestALinkAddsTheProvidersAccountToTheUserAndMailsThem(t *testing.T) {
	env, fake := signinEnv(t)
	params := peopleProviderReturn(t, env, fake, maryAtWork, linkingTo(fixtures.MemberMaryID))
	params.JWT = siteapi.NewOptString(env.SiteToken(t, fixtures.MemberMaryEmail, nil))

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, settingsPath, landed.Location)
	subjects := subjectsOf(t, env, fixtures.MemberMaryID)
	assert.Equal(t, []string{fixtures.MaryGoogleIdentitySubject, maryAtWork.Subject}, subjects)
	stored := env.User(t, fixtures.MemberMaryID)
	assert.Equal(t, int64(0), stored.SessionEpoch)
	made := userExists(t, env, maryAtWork.Email)
	assert.False(t, made)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.MemberMaryEmail}, recipients)
	assert.Contains(t, mail[0].Subject, "provider was linked")
	assert.Contains(t, mail[0].Text, "/sign-in-not-me?token=")
}

// The notice's link undoes the link, and ends every session, the one that linked it included.
func TestSiteAuthLinkedIdentityRevocationsCreateUndoesTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	token, err := testhelper.Module[*users.Links](env).NotMeLink(env.User(t, fixtures.MemberMaryID), fixtures.MaryGoogleIdentityID)
	require.NoError(t, err)

	err = env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: token})

	require.NoError(t, err)
	linked := identityIDsOf(t, env, fixtures.MemberMaryID)
	assert.Empty(t, linked)
	stored := env.User(t, fixtures.MemberMaryID)
	assert.Equal(t, int64(1), stored.SessionEpoch)
}

func TestALinkOfAnAccountTheUserHoldsMailsNothing(t *testing.T) {
	env, fake := signinEnv(t)
	params := peopleProviderReturn(t, env, fake, mary, linkingTo(fixtures.MemberMaryID))
	params.JWT = siteapi.NewOptString(env.SiteToken(t, fixtures.MemberMaryEmail, nil))

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, settingsPath, landed.Location)
	linked := identityIDsOf(t, env, fixtures.MemberMaryID)
	assert.Equal(t, []int64{fixtures.MaryGoogleIdentityID}, linked)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

func TestALinkIsRefusedOnTheSettingsPage(t *testing.T) {
	sams := testhelper.SigninIdentity{Subject: fixtures.SamGoogleIdentitySubject, Email: "sam@gmail.com", EmailVerified: true}
	unchanged := func(*siteapi.SiteAuthSignInProviderCallbackParams) {}

	for name, tc := range map[string]struct {
		who     testhelper.SigninIdentity
		session func(*apiauth.SessionClaims)
		answer  func(*siteapi.SiteAuthSignInProviderCallbackParams)
		reason  signinreason.Reason
	}{
		"of another User's account": {sams, nil, unchanged, signinreason.IdentityInUse},
		"of a denied consent": {maryAtWork, nil, func(p *siteapi.SiteAuthSignInProviderCallbackParams) {
			p.Code, p.Error = siteapi.OptString{}, siteapi.NewOptString("access_denied")
		}, signinreason.Denied},
		// A sign-out everywhere moves the epoch the session was issued under.
		"of a session that ended": {maryAtWork, func(claims *apiauth.SessionClaims) { claims.Epoch = new(*claims.Epoch - 1) }, unchanged, signinreason.InvalidState},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t)
			params := peopleProviderReturn(t, env, fake, tc.who, linkingTo(fixtures.MemberMaryID))
			params.JWT = siteapi.NewOptString(env.SiteToken(t, fixtures.MemberMaryEmail, tc.session))
			tc.answer(&params)

			refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, refusedOnSettings(tc.reason), refused.Location)
			marys := identityIDsOf(t, env, fixtures.MemberMaryID)
			assert.Equal(t, []int64{fixtures.MaryGoogleIdentityID}, marys)
			samsStill := identityIDsOf(t, env, fixtures.SecondFactorSamID)
			assert.Equal(t, []int64{fixtures.SamGoogleIdentityID}, samsStill)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

// Unlinking ends the other sessions, by moving the epoch; the answer carries the acting one on.
func TestSiteIdentitiesUnlinkTakesOneOfTwoWaysInAwayAndEndsTheOtherSessions(t *testing.T) {
	env, _ := signinEnv(t)
	wren := env.SiteWithToken(t, env.SiteToken(t, fixtures.ProviderOnlyWrenEmail, justSignedInByAProvider))
	params := siteapi.SiteIdentitiesUnlinkParams{IdentityID: eid(fixtures.WrenGoogleIdentityID)}

	unlinked, err := wren.SiteIdentitiesUnlink(t.Context(), &siteapi.SiteIdentityUnlinkInput{}, params)

	require.NoError(t, err)
	left := identityIDsOf(t, env, fixtures.ProviderOnlyWrenID)
	assert.Equal(t, []int64{fixtures.WrenWorkGoogleIdentityID}, left)
	stored := env.User(t, fixtures.ProviderOnlyWrenID)
	assert.Equal(t, int64(1), stored.SessionEpoch)
	cookie, err := http.ParseSetCookie(unlinked.SetCookie)
	require.NoError(t, err)
	holder, epoch, stands := testhelper.Module[*apiauth.Sessions](env).Holder(cookie.Value)
	assert.True(t, stands)
	assert.Equal(t, int64(fixtures.ProviderOnlyWrenID), holder)
	assert.Equal(t, int64(1), epoch)
}

func TestSiteIdentitiesUnlinkOfTheOnlyIdentityOfAUserWithAPassword(t *testing.T) {
	env, _ := signinEnv(t)
	client := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteIdentitiesUnlinkParams{IdentityID: eid(fixtures.MaryGoogleIdentityID)}
	form := &siteapi.SiteIdentityUnlinkInput{CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)}

	_, err := client.SiteIdentitiesUnlink(t.Context(), form, params)

	require.NoError(t, err)
	left := identityIDsOf(t, env, fixtures.MemberMaryID)
	assert.Empty(t, left)
}

// A session alone takes no way to sign in away, nor does it take the last one. A refused unlink changes nothing
// and records nothing.
func TestSiteIdentitiesUnlinkIsRefused(t *testing.T) {
	env, _ := signinEnv(t)

	for name, tc := range map[string]struct {
		email      string
		password   string
		identityID int64
		status     int
		session    func(*apiauth.SessionClaims)
	}{
		"with a wrong password":           {fixtures.MemberMaryEmail, "wrong-password", fixtures.MaryGoogleIdentityID, http.StatusForbidden, justSignedInByAProvider},
		"of the last way to sign in":      {fixtures.ProviderOnlyPiaEmail, "", fixtures.PiaGoogleIdentityID, http.StatusConflict, justSignedInByAProvider},
		"of the identity of another User": {fixtures.MemberMaryEmail, fixtures.MemberMaryPassword, fixtures.SamGoogleIdentityID, http.StatusNotFound, justSignedInByAProvider},
		// Wren has no password, and her session holds no fresh proof in its place.
		"without a fresh proof": {fixtures.ProviderOnlyWrenEmail, "", fixtures.WrenGoogleIdentityID, http.StatusForbidden, nil},
	} {
		t.Run(name, func(t *testing.T) {
			client := env.SiteWithToken(t, env.SiteToken(t, tc.email, tc.session))
			params := siteapi.SiteIdentitiesUnlinkParams{IdentityID: eid(tc.identityID)}
			form := &siteapi.SiteIdentityUnlinkInput{CurrentPassword: siteapi.NewOptString(tc.password)}

			_, err := client.SiteIdentitiesUnlink(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			linked, err := env.DB.UserIdentity.Query().Where(useridentity.ID(tc.identityID)).Exist(t.Context())
			require.NoError(t, err)
			assert.True(t, linked)
			entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
			assert.Empty(t, entries)
		})
	}
}
