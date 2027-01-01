package config_test

import (
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// unset removes a variable for the test and restores it afterwards.
func unset(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")
	require.NoError(t, os.Unsetenv(name))
}

func TestConfigLoadRefusesToStartWithoutTheRequiredSecrets(t *testing.T) {
	for _, name := range []string{"SPHERICON_DATABASE_URL", "SPHERICON_JWT_SECRET", "SPHERICON_ENCRYPTION_KEY"} {
		t.Run(name+" unset", func(t *testing.T) {
			unset(t, name)
			_, err := config.Load(config.EnvTest)
			require.ErrorContains(t, err, name)
		})
		t.Run(name+" empty", func(t *testing.T) {
			t.Setenv(name, "")
			_, err := config.Load(config.EnvTest)
			require.ErrorContains(t, err, name)
		})
	}
}

func TestConfigLoadModeTypoStopsTheStart(t *testing.T) {
	t.Setenv("SPHERICON_MODE", "saass")
	_, err := config.Load(config.EnvTest)
	require.ErrorContains(t, err, "SPHERICON_MODE")

	t.Setenv("SPHERICON_MODE", "SaaS")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, config.ModeSaaS, cfg.Mode)
}

func TestConfigLoadReadsTheSphericonDoNotTrackFlag(t *testing.T) {
	t.Setenv("DO_NOT_TRACK", "0")
	t.Setenv("SPHERICON_DO_NOT_TRACK", "1")

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.True(t, cfg.DoNotTrack)

	t.Setenv("DO_NOT_TRACK", "1")
	unset(t, "SPHERICON_DO_NOT_TRACK")

	cfg, err = config.Load(config.EnvTest)
	require.NoError(t, err)
	require.False(t, cfg.DoNotTrack)
}

func TestConfigLoadModeDecidesWhatDiffers(t *testing.T) {
	unset(t, "SPHERICON_MODE")

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, config.ModeSelfHosted, cfg.Mode)
	require.False(t, cfg.RequireEmailVerification, "selfhosted does not require email verification")
	require.False(t, cfg.SignupSurvey, "selfhosted has no Sign-up survey")
	require.True(t, cfg.ReleaseCheck, "selfhosted checks for a release")
	require.Nil(t, cfg.Telemetry, "selfhosted leaves the Telemetry report to the Owner")

	cfg.ApplyMode(config.ModeSaaS)
	require.True(t, cfg.RequireEmailVerification, "saas requires email verification")
	require.True(t, cfg.SignupSurvey, "saas asks the Sign-up survey")
	require.False(t, cfg.ReleaseCheck, "saas makes no Release check")
	require.NotNil(t, cfg.Telemetry)
	require.False(t, *cfg.Telemetry, "saas keeps the Telemetry report off")
}

// The test binary is not a release build, so the dev license follows the environment alone.
func TestConfigLoadEnvironmentSetsOnlyTheDevFlags(t *testing.T) {
	cases := map[string]struct{ dev, devLicense bool }{
		config.EnvDevelopment: {true, true},
		config.EnvTest:        {true, true},
		config.EnvProduction:  {false, false},
		"":                    {false, false},
	}
	for envName, want := range cases {
		cfg, err := config.Load(envName)
		require.NoError(t, err)
		require.Equal(t, want.dev, cfg.IsDev, "SPHERICON_ENV=%q", envName)
		require.Equal(t, want.devLicense, cfg.IsDevBuild(), "SPHERICON_ENV=%q", envName)
	}
}

// A customer's DNS names the host the probe dials, so production reaches no internal address whatever the
// operator allows the other outbound calls.
func TestTrackingProbeTakesTheOutboundAllowlistInADevelopmentBuildOnly(t *testing.T) {
	t.Setenv("SPHERICON_OUTBOUND_ALLOW", "t.example.test:443")
	named, err := webhook.ParseAllowlist("t.example.test:443")
	require.NoError(t, err)
	for envName, want := range map[string]webhook.Allowlist{
		config.EnvDevelopment: named,
		config.EnvProduction:  {},
	} {
		cfg, err := config.Load(envName)
		require.NoError(t, err)
		allow := cfg.TrackingProbeAllow()
		require.Equal(t, want, allow, "SPHERICON_ENV=%q", envName)
	}
}

func TestConfigLoadRefusesAMalformedSystemEmailURLWithoutRepeatingIt(t *testing.T) {
	for _, raw := range []string{
		"smtp.example.com:587", "smtp://u:hidden@", "smtp://u:hidden@smtp.example.com", "smtp://u:hid/den@smtp.example.com:587",
		"smtp://u:1?hidden@smtp.example.com:587", "smtp://u:hidden@smtp.example.com:port", "smtp://u:hidden@smtp.example.com:587/path",
	} {
		t.Run(raw, func(t *testing.T) {
			t.Setenv("SPHERICON_SYSTEM_EMAIL_URL", raw)
			_, err := config.Load(config.EnvTest)
			require.ErrorContains(t, err, "must be a URL with a scheme, a host and a port")
			require.NotContains(t, err.Error(), "hidden")
		})
	}
}

func TestTheSystemEmailURLIsTheSystemSendersAccount(t *testing.T) {
	unset(t, "SPHERICON_SYSTEM_EMAIL_PROVIDER")
	unset(t, "SPHERICON_SYSTEM_EMAIL_CREDENTIALS")
	for raw, want := range map[string]string{
		"smtp://user%40example.com:p%2Fss@smtp.example.com:465": `{"host":"smtp.example.com","port":"465","username":"user@example.com","password":"p/ss"}`,
		"smtp://smtp.example.com:587":                           `{"host":"smtp.example.com","port":"587"}`,
	} {
		t.Setenv("SPHERICON_SYSTEM_EMAIL_URL", raw)
		cfg, err := config.Load(config.EnvTest)
		require.NoError(t, err)
		require.True(t, cfg.SystemMailConfigured())
		require.EqualValues(t, "smtp", cfg.SystemEmailProvider)
		require.JSONEq(t, want, cfg.SystemEmailCredentials)
	}
}

func TestTheSystemSenderIsConfiguredOneWay(t *testing.T) {
	t.Setenv("SPHERICON_SYSTEM_EMAIL_URL", "smtp://smtp.example.com:587")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_PROVIDER", "ses")

	_, err := config.Load(config.EnvTest)

	require.ErrorContains(t, err, "not both")
}

func TestThePublicListenerTakesABindAddress(t *testing.T) {
	t.Setenv("PORT", "8080")
	for bind, want := range map[string]struct{ listens, local string }{
		"":            {":8080", "127.0.0.1:8080"},
		"0.0.0.0":     {"0.0.0.0:8080", "127.0.0.1:8080"},
		"::":          {"[::]:8080", "127.0.0.1:8080"},
		"127.0.0.1":   {"127.0.0.1:8080", "127.0.0.1:8080"},
		"192.0.2.10":  {"192.0.2.10:8080", "192.0.2.10:8080"},
		"2001:db8::1": {"[2001:db8::1]:8080", "[2001:db8::1]:8080"},
	} {
		t.Setenv("SPHERICON_BIND_ADDRESS", bind)
		listener, err := config.PublicListener()
		require.NoError(t, err)
		require.Equal(t, want.listens, listener.Addr(), bind)
		require.Equal(t, want.local, listener.LocalAddr(), bind)
	}
}

func TestUnknownVariablesAreThoseNothingReads(t *testing.T) {
	unknown := []string{"SPHERICON_APP_ULR", "SPHERICON_CORS_ORIGINS", "SPHERICON_INVITATIONS_PER_WORKSPACE_PER_DAY"}
	known := []string{
		"SPHERICON_APP_URL", "SPHERICON_ENV", "SPHERICON_VERSION", "SPHERICON_OF_THE_EDITION", "NOT_OURS",
		// What Kubernetes sets for a Service named `sphericon`.
		"SPHERICON_SERVICE_HOST", "SPHERICON_SERVICE_PORT_HTTP", "SPHERICON_PORT", "SPHERICON_PORT_3000_TCP", "SPHERICON_PORT_3000_TCP_ADDR",
	}
	for _, name := range append(unknown, known...) {
		t.Setenv(name, "x")
	}

	got := config.UnknownVariables("SPHERICON_OF_THE_EDITION")

	require.Subset(t, got, unknown)
	for _, name := range known {
		require.NotContains(t, got, name)
	}
}

func TestConfigLoadRefusesAnUnknownValueOfOurTypes(t *testing.T) {
	cases := map[string]string{
		"SPHERICON_LOG_FORMAT":     "xml",
		"SPHERICON_OUTBOUND_ALLOW": "n8n",
		"SPHERICON_APP_URL":        "https://app.example/app",
		"SPHERICON_MCP_URL":        "mcp.example",
		"SPHERICON_TRACKER_URL":    "https://t.example?x=1",
		"SPHERICON_MEDIA_URL":      "https://media.example/uploads",
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, value)
			_, err := config.Load(config.EnvTest)
			require.ErrorContains(t, err, strconv.Quote(value), "%s=%q must stop the start", name, value)
		})
	}
}

func TestConfigLoadOutboundAllowIsEmptyUnlessSet(t *testing.T) {
	unset(t, "SPHERICON_OUTBOUND_ALLOW")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, webhook.Allowlist{}, cfg.OutboundAllow)

	t.Setenv("SPHERICON_OUTBOUND_ALLOW", "n8n:5678")
	cfg, err = config.Load(config.EnvTest)
	require.NoError(t, err)
	want, err := webhook.ParseAllowlist("n8n:5678")
	require.NoError(t, err)
	require.Equal(t, want, cfg.OutboundAllow)
}

func TestConfigLoadSigninProvidersReadTheirPrefixes(t *testing.T) {
	unset(t, "SPHERICON_SIGNIN_GOOGLE_CLIENT_ID")
	unset(t, "SPHERICON_SIGNIN_GOOGLE_CLIENT_SECRET")
	t.Setenv("SPHERICON_SIGNIN_GITHUB_CLIENT_ID", "gh-id")
	t.Setenv("SPHERICON_SIGNIN_GITHUB_CLIENT_SECRET", "gh-secret")

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, config.SigninProviders{
		GitHub: config.SigninCredentials{ClientID: "gh-id", ClientSecret: "gh-secret"},
	}, cfg.Signin)
}

func TestProviderOAuthSecretsAreScopedAndRedacted(t *testing.T) {
	const name = "SPHERICON_PROVIDER_OAUTH_APPS"
	const apps = `{"a":{"clientId":"first","clientSecret":"secret-one"},"b":{"clientId":"second","clientSecret":"secret-two"}}`
	t.Setenv(name, apps)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, "first", cfg.ProviderOAuthApps["a"].ClientID)
	require.Equal(t, "secret-two", cfg.ProviderOAuthApps["b"].ClientSecret)
	require.Subset(t, config.SecretValues(), []string{apps, "secret-one", "secret-two"})

	for _, raw := range []string{`null`, `{"a":{"clientId":"first"}}`, `{}{}`, `{"":{"clientId":"first","clientSecret":"secret-one"}}`} {
		t.Setenv(name, raw)
		_, err = config.Load(config.EnvTest)
		require.ErrorContains(t, err, "ProviderOAuthApps")
	}
}

func TestConfigLoadReadsTheOriginsAsOrigins(t *testing.T) {
	t.Setenv("SPHERICON_APP_URL", "https://App.Example/")
	unset(t, "SPHERICON_API_URL")
	unset(t, "SPHERICON_MCP_URL")
	t.Setenv("SPHERICON_TRACKER_URL", "")
	unset(t, "SPHERICON_FORM_URL")
	unset(t, "SPHERICON_LINK_URL")
	unset(t, "SPHERICON_INGEST_URL")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, origin.Origin("https://app.example"), cfg.AppURL)
	require.Equal(t, "https://app.example/api", cfg.APIBaseURL(), "an unset API URL serves the API under /api on the app origin")
	require.Equal(t, cfg.AppURL, cfg.MCPOrigin(), "an unset MCP URL serves MCP on the app origin")
	require.Equal(t, cfg.AppURL, cfg.TrackerOrigin(), "an empty tracker URL serves Collect on the app origin")
	require.Equal(t, cfg.AppURL, cfg.FormOrigin(), "an unset Form URL serves the SDK on the app origin")
	require.Equal(t, cfg.AppURL, cfg.LinkOrigin(), "an unset link URL puts links on the app origin")
	require.Equal(t, cfg.AppURL, cfg.IngestOrigin(), "an unset ingest URL takes callbacks on the app origin")

	t.Setenv("SPHERICON_API_URL", "https://Api.Example/")
	t.Setenv("SPHERICON_TRACKER_URL", "https://t.example/")
	t.Setenv("SPHERICON_FORM_URL", "https://Forms.Example/")
	t.Setenv("SPHERICON_MCP_URL", "https://mcp.example")
	t.Setenv("SPHERICON_LINK_URL", "https://Links.Example/")
	t.Setenv("SPHERICON_INGEST_URL", "https://ingest.example")
	cfg, err = config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, "https://api.example", cfg.APIBaseURL(), "a host of the API's own has no /api")
	require.Equal(t, origin.Origin("https://t.example"), cfg.TrackerOrigin())
	require.Equal(t, origin.Origin("https://forms.example"), cfg.FormOrigin())
	require.Equal(t, origin.Origin("https://mcp.example"), cfg.MCPOrigin())
	require.Equal(t, origin.Origin("https://links.example"), cfg.LinkOrigin())
	require.Equal(t, origin.Origin("https://ingest.example"), cfg.IngestOrigin())
}

// Every setting that is an origin names a host of the Instance's own: a new one that OwnHosts leaves
// out could be taken as a Tracking domain.
func TestOwnHostsNamesTheHostOfEveryOriginSetting(t *testing.T) {
	cfg := &config.Config{}
	fields := lo.Filter(reflect.VisibleFields(reflect.TypeFor[config.Config]()), func(f reflect.StructField, _ int) bool {
		return f.Type == reflect.TypeFor[origin.Origin]()
	})
	want := lo.Map(fields, func(f reflect.StructField, _ int) string { return strings.ToLower(f.Name) + ".example" })
	for i, f := range fields {
		reflect.ValueOf(cfg).Elem().FieldByIndex(f.Index).Set(reflect.ValueOf(origin.HTTPS(want[i])))
	}

	got := cfg.OwnHosts()

	require.NotEmpty(t, want)
	require.ElementsMatch(t, want, got)
}

// Origins that share a host, or are unset, name it once and add no empty host.
func TestOwnHostsNamesASharedHostOnce(t *testing.T) {
	cfg := &config.Config{AppURL: "https://app.example", LinkURL: "https://app.example:8443", MCPURL: "https://mcp.example"}

	got := cfg.OwnHosts()

	require.ElementsMatch(t, []string{"app.example", "mcp.example"}, got)
}

func TestSecretValuesRedactOnlyTheSecretVariables(t *testing.T) {
	secrets := []string{
		"SPHERICON_DATABASE_URL",
		"SPHERICON_JWT_SECRET",
		"SPHERICON_ENCRYPTION_KEY",
		"SPHERICON_SYSTEM_EMAIL_CREDENTIALS",
		"SPHERICON_SYSTEM_EMAIL_SETTINGS",
		"SPHERICON_SYSTEM_EMAIL_URL",
		"SPHERICON_PROVIDER_OAUTH_APPS",
		"SPHERICON_BOOTSTRAP_TOKEN",
		"SPHERICON_SIGNIN_GITHUB_CLIENT_SECRET",
	}
	public := []string{"SPHERICON_APP_URL", "SPHERICON_SYSTEM_EMAIL_PROVIDER", "SPHERICON_SIGNIN_GITHUB_CLIENT_ID"}
	for _, name := range append(secrets, public...) {
		require.Contains(t, config.Variables(), name)
		t.Setenv(name, "value-of-"+name)
	}

	values := config.SecretValues()
	for _, name := range secrets {
		require.Containsf(t, values, "value-of-"+name, "%s is not redacted", name)
	}
	for _, name := range public {
		require.NotContainsf(t, values, "value-of-"+name, "%s is redacted", name)
	}
}

func TestSecretValuesHoldTheSecretsAnEditionReads(t *testing.T) {
	t.Setenv("SPHERICON_EDITION_TOKEN", "edition-token")
	t.Setenv("SPHERICON_EDITION_URL", "http://edition.example")

	core := config.SecretValues()
	edition := config.SecretValues("SPHERICON_EDITION_TOKEN", "SPHERICON_EDITION_URL")

	require.NotContains(t, core, "edition-token")
	require.Contains(t, edition, "edition-token")
	require.NotContains(t, edition, "http://edition.example", "a name that says no secret")
}

func TestSecretValuesRedactThePasswordInsideAURL(t *testing.T) {
	t.Setenv("SPHERICON_DATABASE_URL", "postgres://u:p%40ss@db/x")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_URL", "smtp://u:m%40il@smtp.example.com:587")

	values := config.SecretValues()
	require.Subset(t, values, []string{"p@ss", "m@il"})
}

// TestEveryVariableIsInTheReference keeps docs/configuration.md, which envdoc writes, in step
// with the env tags: a variable missing from it means the generation was not rerun.
func TestEveryVariableIsInTheReference(t *testing.T) {
	// go test runs in the package's directory; runtime.Caller cannot say it under -trimpath.
	raw, err := os.ReadFile(filepath.Join("..", "docs", "configuration.md"))
	require.NoError(t, err)
	reference := string(raw)
	for _, name := range config.Variables() {
		require.Contains(t, reference, "`"+name+"`", "%s is missing from docs/configuration.md: run `mise run generate:configdoc`", name)
	}
}

func TestTheLimitsWithAVariableFollowIt(t *testing.T) {
	limits := map[string]func(*config.Config) int64{
		"SPHERICON_CSV_IMPORT_MAX_BYTES":               func(c *config.Config) int64 { return c.BodyLimits.CSVImport },
		"SPHERICON_IMAGE_MAX_BYTES":                    func(c *config.Config) int64 { return c.BodyLimits.Image },
		"SPHERICON_RATE_LIMIT_API_BURST_PER_SECOND":    func(c *config.Config) int64 { return int64(c.RateLimits.APIBurst) },
		"SPHERICON_RATE_LIMIT_API_PER_MINUTE":          func(c *config.Config) int64 { return int64(c.RateLimits.APIPerMinute) },
		"SPHERICON_RATE_LIMIT_TRACKING_PER_MINUTE":     func(c *config.Config) int64 { return int64(c.RateLimits.Tracking) },
		"SPHERICON_RATE_LIMIT_COLLECT_PER_MINUTE":      func(c *config.Config) int64 { return int64(c.RateLimits.Collect) },
		"SPHERICON_RATE_LIMIT_COLLECT_IP_PER_MINUTE":   func(c *config.Config) int64 { return int64(c.RateLimits.CollectIP) },
		"SPHERICON_RATE_LIMIT_EVENT_SOURCE_PER_MINUTE": func(c *config.Config) int64 { return int64(c.RateLimits.EventSource) },
		"SPHERICON_RATE_LIMIT_BACKFILL_BATCHES":        func(c *config.Config) int64 { return int64(c.RateLimits.Backfills) },
	}
	want := map[string]int64{}
	for name := range limits {
		want[name] = int64(1001 + len(want))
		t.Setenv(name, strconv.FormatInt(want[name], 10))
	}

	cfg, err := config.Load(config.EnvTest)

	require.NoError(t, err)
	for name, limit := range limits {
		require.Equal(t, want[name], limit(cfg), name)
	}
}

func TestOneVariableTurnsEveryRateLimitOff(t *testing.T) {
	unset(t, "SPHERICON_RATE_LIMITS")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, 5, cfg.RateLimits.SignupIP)
	require.Equal(t, 5, cfg.RateLimits.LoginFailures)
	require.Equal(t, 1, cfg.RateLimits.Backfills)

	t.Setenv("SPHERICON_RATE_LIMITS", "false")
	cfg, err = config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, config.RateLimits{}, cfg.RateLimits)
}

func TestConfigLoadRefusesOneTurnstileKeyWithoutTheOther(t *testing.T) {
	for name, tc := range map[string]struct{ site, secret, missing string }{
		"secret missing": {"site", "", "SPHERICON_TURNSTILE_SECRET_KEY"},
		"site missing":   {"", "secret", "SPHERICON_TURNSTILE_SITE_KEY"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SPHERICON_TURNSTILE_SITE_KEY", tc.site)
			t.Setenv("SPHERICON_TURNSTILE_SECRET_KEY", tc.secret)
			_, err := config.Load(config.EnvTest)
			require.ErrorContains(t, err, tc.missing)
		})
	}
}

func TestConfigLoadTurnstileKeysBothSetOrBothEmpty(t *testing.T) {
	t.Setenv("SPHERICON_TURNSTILE_SITE_KEY", "")
	t.Setenv("SPHERICON_TURNSTILE_SECRET_KEY", "")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.False(t, cfg.Turnstile.Enabled())

	t.Setenv("SPHERICON_TURNSTILE_SITE_KEY", "site")
	t.Setenv("SPHERICON_TURNSTILE_SECRET_KEY", "secret")
	cfg, err = config.Load(config.EnvTest)
	require.NoError(t, err)
	require.True(t, cfg.Turnstile.Enabled())
}

// A listener the caller opened takes the host and port of the public URL; its scheme stays the
// configured one, so a caller that serves TLS on it says so through SPHERICON_APP_URL.
func TestUseListenerKeepsTheConfiguredScheme(t *testing.T) {
	addr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 4321}
	for _, tc := range []struct{ configured, want origin.Origin }{
		{"http://localhost:3000", "http://127.0.0.1:4321"},
		{"https://example.com", "https://127.0.0.1:4321"},
	} {
		cfg := config.Config{AppURL: tc.configured}
		cfg.UseListener(addr)
		require.Equal(t, tc.want, cfg.AppURL)
		require.Equal(t, "4321", cfg.Port)
	}
}

func TestConfigLoadReadsTheShareOfWorkersOneProviderTakes(t *testing.T) {
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, 50, cfg.ProviderWorkerSharePercent)

	t.Setenv("SPHERICON_PROVIDER_WORKER_SHARE_PERCENT", "100")
	cfg, err = config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, 100, cfg.ProviderWorkerSharePercent)
}

func TestConfigLoadRefusesAShareOfWorkersOutOfRange(t *testing.T) {
	for _, value := range []string{"0", "101", "-5"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("SPHERICON_PROVIDER_WORKER_SHARE_PERCENT", value)

			_, err := config.Load(config.EnvTest)

			require.ErrorContains(t, err, "SPHERICON_PROVIDER_WORKER_SHARE_PERCENT must be from 1 to 100")
		})
	}
}

func TestConfigLoadReadsTheProviderExecutionObject(t *testing.T) {
	t.Setenv("SPHERICON_PROVIDER_EXECUTION", `{"services":{"sms":{"address":"executor.example.com:8443","caFile":"ca.pem","certFile":"cert.pem","keyFile":"key.pem"}},"routes":{"vonage":"sms"},"allowed":[],"experimental":["plivo"]}`)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	want := config.ProviderExecution{
		Services:     map[string]config.RemoteExecutor{"sms": {Address: "executor.example.com:8443", CAFile: "ca.pem", CertFile: "cert.pem", KeyFile: "key.pem"}},
		Routes:       map[string]string{"vonage": "sms"},
		Allowed:      []string{},
		Experimental: []string{"plivo"},
	}
	require.Equal(t, want, cfg.ProviderExecution)
}

func TestConfigLoadReadsAnEmptyProviderExecutionAsNoSetting(t *testing.T) {
	t.Setenv("SPHERICON_PROVIDER_EXECUTION", "")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, config.ProviderExecution{}, cfg.ProviderExecution)
}

func TestConfigLoadRefusesAnInvalidProviderExecutionWithoutRepeatingIt(t *testing.T) {
	cases := map[string]string{
		"not an object": `private-value`,
		"unknown field": `{"private-value":true}`,
		"trailing data": `{"allowed":["private-value"]} {}`,
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SPHERICON_PROVIDER_EXECUTION", value)
			_, err := config.Load(config.EnvTest)
			require.ErrorContains(t, err, "SPHERICON_PROVIDER_EXECUTION must be a valid Provider execution object")
			require.NotContains(t, err.Error(), "private-value")
		})
	}
}
