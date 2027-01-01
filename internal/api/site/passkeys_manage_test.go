package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestPasskeyRenameTrimsTheName(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	params := siteapi.SitePasskeysRenameParams{PasskeyID: eid(fixtures.PasskeyPatLaptopID)}
	form := &siteapi.SitePasskeyRenameInput{Name: "  Pat's desk  "}

	renamed, err := pat.SitePasskeysRename(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Pat's desk"), renamed.Name)
	held := passkeyNames(t, env, fixtures.PasskeyPatID)
	assert.Equal(t, []string{"Pat's desk"}, held)
}

func TestPasskeyRenameNeedsAName(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	params := siteapi.SitePasskeysRenameParams{PasskeyID: eid(fixtures.PasskeyPatLaptopID)}
	form := &siteapi.SitePasskeyRenameInput{Name: "   "}

	_, err := pat.SitePasskeysRename(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"name": "name must not be empty"}, refused.Fields)
	held := passkeyNames(t, env, fixtures.PasskeyPatID)
	assert.Equal(t, []string{fixtures.PasskeyPatLaptopName}, held)
}

func TestPasskeyRenameRefusesAnotherUsersPasskey(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	params := siteapi.SitePasskeysRenameParams{PasskeyID: eid(fixtures.PasskeyPegKeyID)}
	form := &siteapi.SitePasskeyRenameInput{Name: "mine now"}

	_, err := pat.SitePasskeysRename(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	pegs := passkeyNames(t, env, fixtures.PasskeyOnlyPegID)
	assert.Equal(t, []string{fixtures.PasskeyPegKeyName}, pegs)
}

func TestPasskeyRemovalRefusesAnotherUsersPasskey(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	params := siteapi.SitePasskeysRemoveParams{PasskeyID: eid(fixtures.PasskeyPegKeyID)}
	form := &siteapi.SitePasskeyRemoveInput{CurrentPassword: siteapi.NewOptString(fixtures.PasskeyPatPassword)}

	_, err := pat.SitePasskeysRemove(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	pegs := passkeyNames(t, env, fixtures.PasskeyOnlyPegID)
	assert.Equal(t, []string{fixtures.PasskeyPegKeyName}, pegs)
}

// Pat has a password, so her only Passkey may go. With the row gone the Passkey is an unknown one, which signs
// nobody in (TestPasskeyLoginRefusals).
func TestPasskeyRemovalWithThePasswordEndsTheOtherSessionsAndMailsTheOwner(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	params := siteapi.SitePasskeysRemoveParams{PasskeyID: eid(fixtures.PasskeyPatLaptopID)}
	form := &siteapi.SitePasskeyRemoveInput{CurrentPassword: siteapi.NewOptString(fixtures.PasskeyPatPassword)}

	removed, err := pat.SitePasskeysRemove(t.Context(), form, params)

	require.NoError(t, err)
	session := signinSessionOf(t, env, removed.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.PasskeyPatID, Epoch: 1, Method: sessions.MethodPassword}, session)
	stored := env.User(t, fixtures.PasskeyPatID)
	assert.Equal(t, int64(1), stored.SessionEpoch, "another session ended")
	held := passkeyNames(t, env, fixtures.PasskeyPatID)
	assert.Empty(t, held)
	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	require.Equal(t, []string{fixtures.PasskeyPatEmail}, recipients)
	assert.Contains(t, sent[0].Subject, "passkey was removed")
	assert.Contains(t, sent[0].Text, fixtures.PasskeyPatLaptopName)
}

func TestPasskeyRemovalIsRefusedWithoutProvingTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)
	params := siteapi.SitePasskeysRemoveParams{PasskeyID: eid(fixtures.PasskeyPatLaptopID)}
	form := &siteapi.SitePasskeyRemoveInput{CurrentPassword: siteapi.NewOptString("not the password")}

	_, err := pat.SitePasskeysRemove(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	held := passkeyNames(t, env, fixtures.PasskeyPatID)
	assert.Equal(t, []string{fixtures.PasskeyPatLaptopName}, held)
	stored := env.User(t, fixtures.PasskeyPatID)
	assert.Equal(t, int64(0), stored.SessionEpoch)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestPasskeyRemovalKeepsTheLastWayToSignIn(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	token := env.SiteToken(t, fixtures.PasskeyOnlyPegEmail, withPasskeyCheck(signinStep))
	params := siteapi.SitePasskeysRemoveParams{PasskeyID: eid(fixtures.PasskeyPegKeyID)}

	_, err := env.SiteWithToken(t, token).SitePasskeysRemove(t.Context(), &siteapi.SitePasskeyRemoveInput{}, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	held := passkeyNames(t, env, fixtures.PasskeyOnlyPegID)
	assert.Equal(t, []string{fixtures.PasskeyPegKeyName}, held)
}

// Gita has no password, but a Linked identity: her provider still signs her in.
func TestPasskeyRemovalOfTheOnlyOneIsAllowedWithALinkedIdentity(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	token := env.SiteToken(t, fixtures.SignetProviderGitaEmail, withProviderLogin(signinStep))
	params := siteapi.SitePasskeysRemoveParams{PasskeyID: eid(fixtures.SignetGitaKeyID)}

	_, err := env.SiteWithToken(t, token).SitePasskeysRemove(t.Context(), &siteapi.SitePasskeyRemoveInput{}, params)

	require.NoError(t, err)
	held := passkeyNames(t, env, fixtures.SignetProviderGitaID)
	assert.Empty(t, held)
}

// A Passkey session meets the Two-factor requirement only while the User holds a Passkey: removing the
// last one reissues the acting session as the password session it falls back to, which the requirement
// refuses (TestSecondFactorRequirementWithholdsTheWorkspaceFromAWeakSessionAfterGrace).
func TestPasskeyRemovalOfTheLastOneWeakensTheActingSession(t *testing.T) {
	env := signinEnvAt(t, time.Date(2026, 6, 9, 12, 0, 0, 0, time.UTC))
	token := env.SiteToken(t, fixtures.KeysOwnerEmail, func(c *apiauth.SessionClaims) { c.Method = sessions.MethodPasskey })
	params := siteapi.SitePasskeysRemoveParams{PasskeyID: eid(fixtures.PasskeyKeysOwnerKeyID)}
	form := &siteapi.SitePasskeyRemoveInput{CurrentPassword: siteapi.NewOptString(fixtures.KeysOwnerPassword)}

	removed, err := env.SiteWithToken(t, token).SitePasskeysRemove(t.Context(), form, params)

	require.NoError(t, err)
	session := signinSessionOf(t, env, removed.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.KeysOwnerID, Epoch: 1, Method: sessions.MethodPassword}, session)
	held := passkeyNames(t, env, fixtures.KeysOwnerID)
	assert.Empty(t, held)
}
