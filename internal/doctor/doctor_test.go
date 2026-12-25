package doctor_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

var now = time.Date(2026, time.October, 19, 12, 0, 0, 0, time.UTC)

// healthy builds the Input of an Instance on which every check passes, against the test
// database at the fixture state; a test then breaks one thing.
func healthy(t *testing.T) doctor.Input {
	t.Helper()
	app := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	t.Cleanup(app.Close)
	key, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)

	env := testhelper.Setup(t)
	sqlDB := env.SQLDB
	entClient := env.DB
	domains, err := testhelper.UnscopedOf(entClient).SendingDomain.Query().All(t.Context())
	require.NoError(t, err)
	keys := map[string][]string{} // two Workspaces may claim one name, each with its own key
	for _, d := range domains {
		host, _ := sendingdomains.DKIMRecord(d.DkimSelector, d.Domain, d.DkimPublicKey)
		keys[host+"."] = append(keys[host+"."], d.DkimPublicKey)
	}

	return doctor.Input{
		Config: &config.Config{
			AppURL:                   origin.Origin(app.URL),
			EncryptionKey:            key,
			JWTSecret:                strings.Repeat("k3", 20),
			SystemEmailProvider:      providers.ID("smtp"),
			RequireEmailVerification: true,
		},
		DB:              sqlDB,
		Ent:             testhelper.UnscopedOf(entClient),
		Build:           buildinfo.Info{Version: "v1.0.0"},
		Now:             func() time.Time { return now },
		ProbeSystemMail: func(context.Context, *config.Config) error { return nil },
		HTTP:            app.Client(),
		LookupTXT: func(_ context.Context, name string) ([]string, error) {
			if k, ok := keys[name]; ok {
				return k, nil
			}
			return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
		},
		LicensePublicKey: licensekey.ProductionKey,
	}
}

func statuses(r doctor.Report) map[string]doctor.Status {
	out := map[string]doctor.Status{}
	for _, c := range r.Checks {
		out[c.Name] = c.Status
	}
	return out
}

func find(t *testing.T, r doctor.Report, name string) doctor.Check {
	t.Helper()
	for _, c := range r.Checks {
		if c.Name == name {
			return c
		}
	}
	require.Failf(t, "check not in the report", "%q in %v", name, statuses(r))
	return doctor.Check{}
}

func TestHealthyInstancePassesEveryCheckThatCanFail(t *testing.T) {
	in := healthy(t)
	r := doctor.Run(t.Context(), in)

	// The fixture domains are not all published, so the DKIM checks have a test of their own.
	notDKIM := lo.OmitBy(statuses(r), func(name string, _ doctor.Status) bool { return strings.HasPrefix(name, "dkim ") })
	for name, status := range notDKIM {
		assert.NotEqual(t, doctor.Fail, status, name)
	}
	database := find(t, r, "database")
	assert.Equal(t, doctor.Pass, database.Status)
	postgres := find(t, r, "postgres version")
	assert.Equal(t, doctor.Pass, postgres.Status)
	reachable := find(t, r, "app url reachable")
	assert.Equal(t, doctor.Pass, reachable.Status)
}

func TestConfigurationThatDoesNotLoadFailsWithItsReason(t *testing.T) {
	r := doctor.Run(t.Context(), doctor.Input{ConfigErr: errors.New("SPHERICON_JWT_SECRET is required")})

	require.True(t, r.Failed())
	c := find(t, r, "configuration")
	assert.Contains(t, c.Detail, "SPHERICON_JWT_SECRET")
	assert.NotEmpty(t, c.Fix)
}

func TestAVariableNothingReadsIsAWarningThatNamesIt(t *testing.T) {
	in := healthy(t)
	in.UnknownVariables = []string{"SPHERICON_APP_ULR"}
	r := doctor.Run(t.Context(), in)

	c := find(t, r, "unknown variables")
	assert.Equal(t, doctor.Warn, c.Status)
	assert.Contains(t, c.Detail, "SPHERICON_APP_ULR")
}

func TestUnreachableDatabaseFailsEveryCheckThatNeedsIt(t *testing.T) {
	in := healthy(t)
	in.DB, in.Ent, in.DBErr = nil, nil, errors.New("connection refused")
	r := doctor.Run(t.Context(), in)

	require.True(t, r.Failed())
	database := find(t, r, "database")
	assert.Contains(t, database.Detail, "connection refused")
	postgres := find(t, r, "postgres version")
	assert.Equal(t, doctor.Fail, postgres.Status)
	dkim := find(t, r, "dkim")
	assert.Equal(t, doctor.Fail, dkim.Status)
}

func TestSchemaNewerThanTheBinaryFailsWithTheRemedy(t *testing.T) {
	in := healthy(t)
	in.Build = buildinfo.Info{Version: "v0.0.1"} // older than the floor of the database's Major
	r := doctor.Run(t.Context(), in)

	c := find(t, r, "database")
	assert.Equal(t, doctor.Fail, c.Status)
	assert.Contains(t, c.Detail, "older than the database allows")
}

func TestSystemMailFailureFailsWithAFix(t *testing.T) {
	in := healthy(t)
	in.ProbeSystemMail = func(context.Context, *config.Config) error { return errors.New("535 authentication failed") }
	c := find(t, doctor.Run(t.Context(), in), "system mail")

	assert.Equal(t, doctor.Fail, c.Status)
	assert.Contains(t, c.Detail, "535 authentication failed")
	assert.Contains(t, c.Fix, "SPHERICON_SYSTEM_EMAIL_CREDENTIALS")
}

func TestMissingSystemSenderFailsOnlyWhileVerificationNeedsMail(t *testing.T) {
	in := healthy(t)
	in.Config.SystemEmailProvider = ""
	required := find(t, doctor.Run(t.Context(), in), "system mail")
	assert.Equal(t, doctor.Fail, required.Status)

	in.Config.RequireEmailVerification = false
	optional := find(t, doctor.Run(t.Context(), in), "system mail")
	assert.Equal(t, doctor.Skip, optional.Status)
}

func TestAppURLChecks(t *testing.T) {
	for name, tc := range map[string]struct {
		url          origin.Origin
		https        doctor.Status
		reachable    doctor.Status
		reachableURL bool
	}{
		"plain http":  {url: "http://sphericon.example.com", https: doctor.Fail, reachable: doctor.Fail},
		"local http":  {url: "http://localhost:3000", https: doctor.Warn, reachable: doctor.Fail},
		"unreachable": {url: "https://sphericon.example.com", https: doctor.Pass, reachable: doctor.Fail},
	} {
		t.Run(name, func(t *testing.T) {
			in := healthy(t)
			in.Config.AppURL = tc.url
			in.HTTP = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, errors.New("no route to host")
			})}
			r := doctor.Run(t.Context(), in)

			https := find(t, r, "app url https")
			assert.Equal(t, tc.https, https.Status)
			reachable := find(t, r, "app url reachable")
			assert.Equal(t, tc.reachable, reachable.Status)
		})
	}
}

// An origin of its own is checked like the app's, and mail sent before it was set is no warning: its
// links are on the app origin, which still serves them.
func TestOriginsApartFromTheAppAreChecked(t *testing.T) {
	in := healthy(t)
	in.Config.LinkURL, in.Config.IngestURL = "http://links.example.com", "https://ingest.example.com"
	app := in.Config.AppURL
	served := in.HTTP.Transport
	in.HTTP = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "ingest.example.com" {
			return nil, errors.New("no such host")
		}
		r.URL.Scheme, r.URL.Host = "https", strings.TrimPrefix(app.String(), "https://")
		return served.RoundTrip(r)
	})}

	got := statuses(doctor.Run(t.Context(), in))

	assert.Equal(t, doctor.Fail, got["link url https"])
	assert.Equal(t, doctor.Pass, got["link url reachable"])
	assert.Equal(t, doctor.Warn, got["link url abuse contact"], "no support address is set")
	assert.Equal(t, doctor.Pass, got["ingest url https"])
	assert.Equal(t, doctor.Fail, got["ingest url reachable"])
}

func TestAppURLThatAnswersNon200FailsReachability(t *testing.T) {
	in := healthy(t)
	down := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	t.Cleanup(down.Close)
	in.Config.AppURL, in.HTTP = origin.Origin(down.URL), down.Client()

	c := find(t, doctor.Run(t.Context(), in), "app url reachable")
	assert.Equal(t, doctor.Fail, c.Status)
	assert.Contains(t, c.Detail, "502")
}

func TestKeysAreCheckedForPresenceAndValidity(t *testing.T) {
	in := healthy(t)
	in.Config.EncryptionKey = ""
	in.Config.JWTSecret = "short"
	r := doctor.Run(t.Context(), in)
	encryptionKey := find(t, r, "encryption key")
	assert.Equal(t, doctor.Fail, encryptionKey.Status)
	assert.Contains(t, encryptionKey.Fix, "sphericon genkey")
	jwtSecret := find(t, r, "jwt secret")
	assert.Equal(t, doctor.Fail, jwtSecret.Status)

	in.Config.EncryptionKey = "not-a-keyset"
	invalidKey := find(t, doctor.Run(t.Context(), in), "encryption key")
	assert.Contains(t, invalidKey.Detail, "not a valid keyset")
}

func TestAKeyThatIsNotTheDatabasesFails(t *testing.T) {
	in := healthy(t)
	other, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	cipher, err := secrets.NewCipher(other)
	require.NoError(t, err)
	// test writes: a start under another key is what doctor has to notice
	require.NoError(t, instancestates.NewEncryptionKey(in.Ent, cipher).Claim(t.Context()))

	c := find(t, doctor.Run(t.Context(), in), "encryption key")

	assert.Equal(t, doctor.Fail, c.Status)
	assert.Contains(t, c.Detail, "not the key of this database")
	assert.Contains(t, c.Fix, "sphericon encryption-key adopt")
}

func TestJWTSecretMustBeLongAndGenerated(t *testing.T) {
	cases := map[string]doctor.Status{
		"":                                  doctor.Fail,
		"short":                             doctor.Fail,
		"dev-secret-change-in-production-0": doctor.Fail,
		strings.Repeat("k3", 20):            doctor.Pass,
	}
	for secret, want := range cases {
		in := healthy(t)
		in.Config.JWTSecret = secret
		got := find(t, doctor.Run(t.Context(), in), "jwt secret").Status
		assert.Equal(t, want, got, "SPHERICON_JWT_SECRET=%q", secret)
	}
}

func TestLicenseKeyStates(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	issue := func(expires *time.Time) string {
		key, err := licensekey.Issue(priv, expires, licensekey.FeatureAudit)
		require.NoError(t, err)
		return key
	}
	past, future := now.Add(-24*time.Hour), now.Add(24*time.Hour)

	for name, tc := range map[string]struct {
		key    string
		status doctor.Status
		detail string
	}{
		"none":    {key: "", status: doctor.Pass, detail: "none"},
		"valid":   {key: issue(&future), status: doctor.Pass, detail: "audit"},
		"expired": {key: issue(&past), status: doctor.Warn, detail: "expired on 2026-10-18"},
		"invalid": {key: "not.a.key", status: doctor.Fail, detail: "not valid"},
	} {
		t.Run(name, func(t *testing.T) {
			in := healthy(t)
			in.Config.LicenseKey, in.LicensePublicKey = tc.key, pub
			c := find(t, doctor.Run(t.Context(), in), "license key")

			assert.Equal(t, tc.status, c.Status)
			assert.Contains(t, c.Detail, tc.detail)
		})
	}
}

func TestDKIMIsCheckedForEveryKeptSendingDomain(t *testing.T) {
	in := healthy(t)
	r := doctor.Run(t.Context(), in)

	// The stub publishes every fixture domain's record, so all pass.
	dkim := lo.Filter(r.Checks, func(c doctor.Check, _ int) bool { return strings.HasPrefix(c.Name, "dkim ") })
	for _, c := range dkim {
		assert.Equal(t, doctor.Pass, c.Status, c.Name)
	}
	assert.NotEmpty(t, dkim)

	in.LookupTXT = func(_ context.Context, name string) ([]string, error) {
		return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
	}
	missing := find(t, doctor.Run(t.Context(), in), "dkim mail.acme.com")
	assert.Equal(t, doctor.Fail, missing.Status)
	assert.Contains(t, missing.Fix, "Publish the TXT record")

	in.LookupTXT = func(context.Context, string) ([]string, error) { return nil, errors.New("server misbehaving") }
	unanswered := find(t, doctor.Run(t.Context(), in), "dkim mail.acme.com")
	assert.Contains(t, unanswered.Detail, "server misbehaving")
}

func TestMailSentFromAnotherOriginWarns(t *testing.T) {
	in := healthy(t)
	moved := find(t, doctor.Run(t.Context(), in), "link url in sent mail")
	assert.Equal(t, doctor.Warn, moved.Status)
	assert.Contains(t, moved.Detail, "https://old.initech.test")
	assert.Contains(t, moved.Fix, "redirect")

	// Pointing the Instance back at that origin clears the warning.
	in.Config.AppURL = "https://old.initech.test"
	cleared := find(t, doctor.Run(t.Context(), in), "link url in sent mail")
	assert.Equal(t, doctor.Pass, cleared.Status)

	// So does giving links an origin of their own: the app's goes on serving the earlier ones.
	in.Config.LinkURL = "https://links.initech.test"
	split := find(t, doctor.Run(t.Context(), in), "link url in sent mail")
	assert.Equal(t, doctor.Pass, split.Status)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRedactorHidesEverySecretInBothFormats(t *testing.T) {
	var out bytes.Buffer
	w := doctor.Redactor(&out, []string{"hunter2-hunter2", "p@ss\"word-1", "abc"})
	r := doctor.Report{Checks: []doctor.Check{{
		Name: "database", Status: doctor.Fail, Detail: `dial postgres://u:hunter2-hunter2@db/x: refused; pw p@ss"word-1; abc`,
	}}}

	r.WriteText(w)
	require.NoError(t, r.WriteJSON(w))

	assert.NotContains(t, out.String(), "hunter2-hunter2")
	assert.NotContains(t, out.String(), "p@ss")
	assert.Contains(t, out.String(), "[redacted]")
	assert.Contains(t, out.String(), "abc", "a value under four characters is left alone")
}

// A deleted Sending domain is not kept working (ADR 0099): once the owner removes its records,
// the check would otherwise fail for ever.
func TestADeletedSendingDomainIsLeftOutOfTheDKIMCheck(t *testing.T) {
	in := healthy(t)

	r := doctor.Run(t.Context(), in)

	names := lo.Map(r.Checks, func(c doctor.Check, _ int) string { return c.Name })
	assert.Contains(t, names, "dkim mail.acme.com")
	assert.NotContains(t, names, "dkim old.acme.com")
}

// Bygone is a deleted Workspace: its verified Sending domain and its sent mail on an origin the
// Instance left are in the fixtures, and neither reaches the checks.
func TestADeletedWorkspaceIsLeftOutOfTheWorkspaceChecks(t *testing.T) {
	in := healthy(t)

	r := doctor.Run(t.Context(), in)

	names := lo.Map(r.Checks, func(c doctor.Check, _ int) string { return c.Name })
	assert.Contains(t, names, "dkim mail.acme.com", "the Workspaces that are kept are checked")
	assert.NotContains(t, names, "dkim mail.bygone.test")
	sentMail := find(t, r, "link url in sent mail")
	assert.NotContains(t, sentMail.Detail, "old.bygone.test", "mail of a deleted Workspace is not read")
}
