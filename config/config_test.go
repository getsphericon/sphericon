package config_test

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/caarlos0/env/v11"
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
		require.Equal(t, want.devLicense, cfg.TrustsDevLicense(), "SPHERICON_ENV=%q", envName)
	}
}

func TestConfigLoadIdleConnectionsFollowOpenUnlessSet(t *testing.T) {
	t.Setenv("SPHERICON_DB_MAX_OPEN_CONNS", "40")
	unset(t, "SPHERICON_DB_MAX_IDLE_CONNS")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, 40, cfg.DBPool.MaxIdleConns)

	t.Setenv("SPHERICON_DB_MAX_IDLE_CONNS", "5")
	cfg, err = config.Load(config.EnvTest)
	require.NoError(t, err)
	require.Equal(t, 5, cfg.DBPool.MaxIdleConns)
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
	const name = "SPHERICON_PROVIDER_OAUTH_SECRETS"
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

func TestSecretValuesRedactOnlyTheSecretVariables(t *testing.T) {
	secrets := []string{
		"SPHERICON_DATABASE_URL",
		"SPHERICON_JWT_SECRET",
		"SPHERICON_ENCRYPTION_KEY",
		"SPHERICON_SYSTEM_EMAIL_CREDENTIALS",
		"SPHERICON_SYSTEM_EMAIL_SETTINGS",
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

func TestSecretValuesRedactTheDatabasePassword(t *testing.T) {
	t.Setenv("SPHERICON_DATABASE_URL", "postgres://u:p%40ss@db/x")

	values := config.SecretValues()
	require.Contains(t, values, "p@ss")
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

func TestTheSignupLimitDefaultsToFiveAnHourAndFollowsTheEnvironment(t *testing.T) {
	unset(t, "SPHERICON_RATE_LIMIT_SIGNUP_IP_PER_HOUR")
	limits, err := env.ParseAs[config.RateLimits]()
	require.NoError(t, err)
	require.Equal(t, 5, limits.SignupIP)

	t.Setenv("SPHERICON_RATE_LIMIT_SIGNUP_IP_PER_HOUR", "0")
	limits, err = env.ParseAs[config.RateLimits]()
	require.NoError(t, err)
	require.Equal(t, 0, limits.SignupIP)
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
