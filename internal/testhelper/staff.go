package testhelper

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ent/staffmember"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

const staffBase = "http://local/ui-staff"

// StaffAnonymous returns a core /ui-staff client carrying no session.
func (env *TestEnv) StaffAnonymous(t *testing.T) *staffapi.Client {
	t.Helper()
	return env.StaffWithToken(t, "")
}

// StaffWithToken returns a core /ui-staff client carrying the given raw session token
// in the Staff member cookie (obtained from a real two-step login, or minted for a test of
// a token in a state a login never issues).
func (env *TestEnv) StaffWithToken(t *testing.T, token string) *staffapi.Client {
	t.Helper()
	c, err := staffapi.NewClient(staffBase, staffCookieSource{token}, staffapi.WithClient(env.Transport(nil)))
	require.NoError(t, err)
	return c
}

// StaffEnterpriseWithToken returns a client of the Staff console's Enterprise sections
// carrying the given raw session token in the Staff member cookie.
func (env *TestEnv) StaffEnterpriseWithToken(t *testing.T, token string) *staffeeapi.Client {
	t.Helper()
	c, err := staffeeapi.NewClient(staffBase, staffEnterpriseCookieSource{token}, staffeeapi.WithClient(env.Transport(nil)))
	require.NoError(t, err)
	return c
}

// StaffSignIn runs the two-step sign-in of a Staff member with its password and a current
// TOTP code and returns the session cookie it sets.
func (env *TestEnv) StaffSignIn(t *testing.T, email, password string, code func() string) *http.Cookie {
	t.Helper()
	c := env.StaffAnonymous(t)
	// test writes: the helper is the sign-in whose session cookie callers use and assert
	challenge, err := c.StaffSessionCreate(t.Context(), &staffapi.StaffLoginInput{Email: email, Password: password})
	require.NoError(t, err)
	// test writes: the helper is the second sign-in step whose session cookie callers use and assert
	session, err := c.StaffSessionSecondFactorCreate(t.Context(), &staffapi.StaffSecondFactorInput{Challenge: challenge.Challenge, Code: code()})
	require.NoError(t, err)
	cookie, err := http.ParseSetCookie(session.SetCookie)
	require.NoError(t, err)
	require.Equal(t, staffmembers.SessionCookie, cookie.Name)
	return cookie
}

// TOTPCode is the authenticator code of secret at the given time.
func TOTPCode(tb testing.TB, secret string, at time.Time) string {
	tb.Helper()
	code, err := totp.GenerateCode(secret, at)
	require.NoError(tb, err)
	return code
}

// StaffSession runs the two-step sign-in of a Staff member whose authenticator holds secret, with
// the code of the time now answers, and returns the session cookie.
func (env *TestEnv) StaffSession(t *testing.T, email, password, secret string, now func() time.Time) *http.Cookie {
	t.Helper()
	return env.StaffSignIn(t, email, password, func() string { return TOTPCode(t, secret, now()) })
}

// StaffSessionFor is the session cookie of the fixture Staff member with this email, signed by the
// Instance's own issuer on its clock without a sign-in: a Staff session is a signed token stamped
// with the member's id and session epoch, and no row holds it. Use it for a test that only needs a
// signed-in member; StaffSession is the sign-in itself, for a test that asserts it.
func (env *TestEnv) StaffSessionFor(t *testing.T, email string) *http.Cookie {
	t.Helper()
	address, err := emailaddress.Parse(email)
	require.NoError(t, err)
	member, err := env.DB.StaffMember.Query().Where(staffmember.Email(address)).Only(t.Context())
	require.NoError(t, err)
	cookie, err := Module[*staffmembers.Module](env).Sessions().Issue(member)
	require.NoError(t, err)
	return cookie
}

type staffCookieSource struct{ token string }

func (s staffCookieSource) APIKeyAuth(context.Context, staffapi.OperationName) (staffapi.APIKeyAuth, error) {
	return staffapi.APIKeyAuth{APIKey: s.token}, nil
}

type staffEnterpriseCookieSource struct{ token string }

func (s staffEnterpriseCookieSource) APIKeyAuth(context.Context, staffeeapi.OperationName) (staffeeapi.APIKeyAuth, error) {
	return staffeeapi.APIKeyAuth{APIKey: s.token}, nil
}

// JobsUIStub stands in for the job queue's UI (River UI) in tests: it answers 200 with the path it
// was asked for, so a test sees which requests the Staff session guard let through.
var JobsUIStub = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("jobs ui " + r.URL.Path))
})

// Abuse is the abuse detector as the composition root builds it (ADR 0026), over the
// env's bus and platform sender, on the env's clock; a pass is Run(ctx).
func (env *TestEnv) Abuse() *abusedetector.Detector {
	return Module[*abusedetector.Detector](env)
}
