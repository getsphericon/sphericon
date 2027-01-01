package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func passkeyPath(id int64) string { return passkeysPath + "/" + testhelper.ID(id) }

func removeBody(t *testing.T, password string) string {
	t.Helper()
	input := &siteapi.SitePasskeyRemoveInput{}
	if password != "" {
		input.CurrentPassword = siteapi.NewOptString(password)
	}
	return testhelper.JSONOf(t, input)
}

func TestAUserRenamesAPasskeyAndSeesTheNewNameListed(t *testing.T) {
	env := testhelper.Setup(t)
	session := patSession(t, env)

	rec := passkeyCall(t, env, http.MethodPatch, passkeyPath(fixtures.PasskeyPatLaptopID), session, "", `{"name":"  Pat's desk  "}`)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	listed := listPasskeys(t, env, session)
	assert.Equal(t, []string{"Pat's desk"}, names(listed.Items))
}

func TestRenamingAPasskeyNeedsAName(t *testing.T) {
	env := testhelper.Setup(t)
	session := patSession(t, env)

	empty := passkeyCall(t, env, http.MethodPatch, passkeyPath(fixtures.PasskeyPatLaptopID), session, "", `{"name":"   "}`)

	assert.Equal(t, http.StatusBadRequest, empty.Code)
	listed := listPasskeys(t, env, session)
	assert.Equal(t, []string{fixtures.PasskeyPatLaptopName}, names(listed.Items))
}

func TestAnotherUsersPasskeyCannotBeRenamedOrRemoved(t *testing.T) {
	env := testhelper.Setup(t)
	session := patSession(t, env)

	renamed := passkeyCall(t, env, http.MethodPatch, passkeyPath(fixtures.PasskeyPegKeyID), session, "", `{"name":"mine now"}`)
	removed := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPegKeyID), session, "", removeBody(t, fixtures.PasskeyPatPassword))

	assert.Equal(t, http.StatusNotFound, renamed.Code)
	assert.Equal(t, http.StatusNotFound, removed.Code)
	peg := env.SiteToken(t, fixtures.PasskeyOnlyPegEmail, nil)
	listed := listPasskeys(t, env, peg)
	assert.Equal(t, []string{fixtures.PasskeyPegKeyName}, names(listed.Items))
}

func TestAUserRemovesAPasskeyWithThePasswordAndOtherSessionsEnd(t *testing.T) {
	env := testhelper.Setup(t)
	session := patSession(t, env)
	other := patSession(t, env)

	rec := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPatLaptopID), session, "", removeBody(t, fixtures.PasskeyPatPassword))

	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	fresh := reissued(t, rec)
	require.NotEmpty(t, fresh, "the acting session is reissued")
	listed := listPasskeys(t, env, fresh)
	assert.Empty(t, listed.Items)
	otherStatus := workspacesStatus(t, env, other)
	assert.Equal(t, http.StatusUnauthorized, otherStatus, "another session ended")
}

func TestARemovedPasskeyIsNoLongerExcludedFromANewRegistration(t *testing.T) {
	env := testhelper.Setup(t)
	removed := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPatLaptopID), patSession(t, env), "", removeBody(t, fixtures.PasskeyPatPassword))
	require.Equal(t, http.StatusNoContent, removed.Code, removed.Body.String())

	options, _ := begin(t, env, reissued(t, removed))

	var parsed struct {
		ExcludeCredentials []json.RawMessage `json:"excludeCredentials"`
	}
	require.NoError(t, json.Unmarshal(options, &parsed))
	assert.Empty(t, parsed.ExcludeCredentials)
}

func TestRemovingAPasskeyMailsTheOwner(t *testing.T) {
	env := testhelper.Setup(t)

	rec := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPatLaptopID), patSession(t, env), "", removeBody(t, fixtures.PasskeyPatPassword))
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())

	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	require.Equal(t, []string{fixtures.PasskeyPatEmail}, recipients)
	assert.Contains(t, sent[0].Subject, "passkey was removed")
	assert.Contains(t, sent[0].Text, fixtures.PasskeyPatLaptopName)
}

func TestRemovingAPasskeyIsRefusedWithoutProvingTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	session := patSession(t, env)

	rec := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPatLaptopID), session, "", removeBody(t, "not the password"))

	assert.Equal(t, http.StatusForbidden, rec.Code)
	listed := listPasskeys(t, env, session)
	assert.Equal(t, []string{fixtures.PasskeyPatLaptopName}, names(listed.Items))
	assert.Empty(t, env.SystemMail.Messages())
}

func TestAUserWithNoPasswordAndNoLinkedIdentityCannotRemoveTheirLastPasskey(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.PasskeyOnlyPegEmail, func(c *apiauth.SessionClaims) {
		c.ProviderLogin = jwt.NewNumericDate(time.Now())
	})

	rec := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPegKeyID), session, "", removeBody(t, ""))

	assert.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	listed := listPasskeys(t, env, session)
	assert.Equal(t, []string{fixtures.PasskeyPegKeyName}, names(listed.Items))
}

func TestAUserWithALinkedIdentityAndNoPasswordMayRemoveTheirLastPasskey(t *testing.T) {
	r := newReauthEnv(t)
	session := r.signIn(t, newcomer)
	options, ceremony := begin(t, r.env, session)
	credential := r.env.NewAuthenticator(t).Attest(options)
	added := passkeyCall(t, r.env, http.MethodPost, passkeyFinishPath, session, ceremony, finishBody(t, "", "Nina's laptop", credential))
	require.Equal(t, http.StatusOK, added.Code, added.Body.String())
	id := listPasskeys(t, r.env, session).Items[0].ID
	numeric, err := strconv.ParseInt(id, 10, 64)
	require.NoError(t, err)
	session = r.signIn(t, newcomer)

	rec := passkeyCall(t, r.env, http.MethodDelete, passkeyPath(numeric), session, "", removeBody(t, ""))

	assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	listed := listPasskeys(t, r.env, reissued(t, rec))
	assert.Empty(t, listed.Items)
}

func TestAUserWithAPasswordMayRemoveTheirOnlyPasskey(t *testing.T) {
	env := testhelper.Setup(t)

	rec := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPatLaptopID), patSession(t, env), "", removeBody(t, fixtures.PasskeyPatPassword))

	assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
}

func TestAPasskeyRemovedByItsUserNoLongerSignsAnyoneIn(t *testing.T) {
	env := testhelper.Setup(t)
	options, ceremony := beginLogin(t, env)
	assertion := env.FixturePasskey(t).Assert(options)
	removed := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyPatLaptopID), patSession(t, env), "", removeBody(t, fixtures.PasskeyPatPassword))
	require.Equal(t, http.StatusNoContent, removed.Code, removed.Body.String())

	rec := finishLogin(t, env, ceremony, assertion)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Nil(t, sessionCookie(rec.Result()))
}

// A Passkey session meets the Two-factor requirement only while the User holds a Passkey:
// removing the last one reissues the acting session as the password session it falls back to.
func TestRemovingTheLastPasskeyWeakensTheActingSessionUnderTheRequirement(t *testing.T) {
	// Keys' requirement began 2026-06-01 12:00 and its owner holds one Passkey: eight days later its grace is over.
	c := testhelper.NewClock(time.Date(2026, 6, 9, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))

	tags := sitelinks.TagsList(testhelper.ID(fixtures.KeysID)).String()
	session := env.SiteToken(t, fixtures.KeysOwnerEmail, func(claims *apiauth.SessionClaims) {
		claims.Method = sessions.MethodPasskey
	})
	status := func(session string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tags, nil)
		req.AddCookie(testhelper.RequestCookie("JWT", session))
		rec := env.Serve(req)
		return rec.Code
	}
	require.Equal(t, http.StatusOK, status(session), "a Passkey session meets the requirement")

	rec := passkeyCall(t, env, http.MethodDelete, passkeyPath(fixtures.PasskeyKeysOwnerKeyID), session, "", removeBody(t, fixtures.KeysOwnerPassword))
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())

	token := reissued(t, rec)
	assert.Equal(t, http.StatusForbidden, status(token))
}
