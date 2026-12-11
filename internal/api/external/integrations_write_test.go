package external_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const smtpSecret = "hunter2-smtp-secret"

func smtpConfig(host string) externalapi.SmtpConfigInput {
	return externalapi.SmtpConfigInput{
		Kind:     externalapi.SmtpConfigInputKindSMTP,
		Host:     host,
		Port:     587,
		Username: externalapi.NewOptNilString("mailer"),
		Password: externalapi.NewOptNilString(smtpSecret),
		From:     "sender@acme.test",
	}
}

func smtpInput(host string) externalapi.CreateIntegrationConfigInput {
	return externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewSmtpConfigInputCreateIntegrationConfigInputSum(smtpConfig(host))}
}

func createSMTP(t *testing.T, c *externalapi.Client, name string, isDefault bool) *externalapi.IntegrationResource {
	t.Helper()
	created, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: externalapi.Name(name), IsDefault: externalapi.NewOptBool(isDefault), Config: smtpInput("smtp.example.com"),
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	return &created.Response
}

func TestExternalIntegrationsWritesNeedTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	id := entityIDString(fixtures.IntegrationAcmeSesID)

	_, err := reader.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{Name: "x", Config: smtpInput("smtp.example.com")}, externalapi.IntegrationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = reader.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("x")}, externalapi.IntegrationsUpdateParams{ID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = reader.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	writer := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	_, err = writer.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{ID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "write does not imply read")

	kept, err := env.DB.Scoped(fixtures.AcmeID).Integration().Query().Where(integration.ID(fixtures.IntegrationAcmeSesID)).Only(ctx)
	require.NoError(t, err, "a refused delete leaves the row")
	assert.Nil(t, kept.DiscardedAt, "a refused delete leaves the row")
}

func TestExternalIntegrationsCreateNeverReturnsSecrets(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	created := createSMTP(t, c, "Acme transactional", false)
	assert.Equal(t, externalapi.IntegrationProviderSMTP, created.Provider)
	assert.Equal(t, externalapi.IntegrationChannelEmail, created.Channel)
	assert.True(t, created.Enabled)
	assert.False(t, created.IsDefault)
	smtp, ok := created.Config.OneOf.GetSmtpConfig()
	require.True(t, ok)
	assert.Equal(t, "smtp.example.com", smtp.Host)
	assert.Equal(t, "mailer", smtp.Username.Or(""))

	row, err := env.DB.Scoped(fixtures.AcmeID).Integration().Get(ctx, testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.NotContains(t, row.ConfigEncrypted, smtpSecret, "the password is sealed at rest")

	get, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{ID: created.ID})
	require.NoError(t, err)
	list, err := c.IntegrationsList(ctx, externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	for name, v := range map[string]any{"create": created, "get": get, "list": list} {
		body, err := json.Marshal(v)
		require.NoError(t, err)
		assert.NotContains(t, string(body), smtpSecret, name)
		assert.NotContains(t, string(body), "password", name)
		assert.NotContains(t, string(body), row.ConfigEncrypted, name)
	}
}

func TestExternalIntegrationsCreateValidates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	ctx := t.Context()

	unnamed, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{Name: "  ", Config: smtpInput("smtp.example.com")}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "smtp.example.com", unnamed.Response.Name, "a blank name takes the host")

	_, err = c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{Name: "no host", Config: smtpInput("")}, externalapi.IntegrationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "the provider's own config check runs")
}

func TestExternalIntegrationsNewDefaultReplacesTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	created := createSMTP(t, c, "New default", true)
	assert.True(t, created.IsDefault)

	old, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{ID: entityIDString(fixtures.IntegrationAcmeDefaultID)})
	require.NoError(t, err)
	assert.False(t, old.Response.IsDefault, "one default per channel")
}

func TestExternalIntegrationsUpdateKeepsCredentialsAndRedacts(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	// The relay logs in to smtp.example.com:587 as mailer with smtpSecret.
	id := entityIDString(fixtures.IntegrationAcmeSmtpLoginID)
	scoped := env.DB.Scoped(fixtures.AcmeID)
	before, err := scoped.Integration().Get(ctx, fixtures.IntegrationAcmeSmtpLoginID)
	require.NoError(t, err)

	res, err := c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("Renamed"), Enabled: externalapi.NewOptBool(false),
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(externalapi.MaxPerSecond(5)),
	}, externalapi.IntegrationsUpdateParams{ID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	assert.Equal(t, "Renamed", res.Response.Name)
	assert.False(t, res.Response.Enabled)
	assert.Equal(t, int32(5), res.Response.MaxPerSecond.Value)
	after, err := scoped.Integration().Get(ctx, before.ID)
	require.NoError(t, err)
	assert.Equal(t, before.ConfigEncrypted, after.ConfigEncrypted, "omitting config keeps the credentials")

	// A blank password inside a supplied config keeps the stored secret while the host,
	// port and username are unchanged; the response stays redacted either way.
	blankPassword := func(host string) externalapi.IntegrationConfigInput {
		smtpIn := smtpConfig(host)
		smtpIn.Password = externalapi.OptNilString{}
		return externalapi.IntegrationConfigInput{OneOf: externalapi.NewSmtpConfigInputIntegrationConfigInputSum(smtpIn)}
	}
	cfg := blankPassword("smtp.example.com")
	edited, err := c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(cfg),
		MaxPerSecond: externalapi.OptNilMaxPerSecond{Null: true, Set: true},
	}, externalapi.IntegrationsUpdateParams{ID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	res = edited
	got, ok := res.Response.Config.OneOf.GetSmtpConfig()
	require.True(t, ok)
	assert.Equal(t, "smtp.example.com", got.Host)
	assert.True(t, res.Response.MaxPerSecond.Null, "null clears the limit")
	body := testhelper.JSONOf(t, &res.Response)
	assert.NotContains(t, body, smtpSecret)

	// Pointing the Integration at another host without the password is refused: the stored
	// secret is never sent to a destination it was not saved for.
	_, err = c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(blankPassword("attacker.example"))},
		externalapi.IntegrationsUpdateParams{ID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	// A config of the other provider kind is refused.
	sesCfg := externalapi.IntegrationConfigInput{OneOf: externalapi.NewSesConfigInputIntegrationConfigInputSum(externalapi.SesConfigInput{
		Kind: externalapi.SesConfigInputKindSes, Region: "eu-west-1", AccessKeyId: "AKIAXXXX", SecretAccessKey: "s", From: "a@acme.test",
	})}
	_, err = c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(sesCfg)},
		externalapi.IntegrationsUpdateParams{ID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// Another Workspace's Integration is invisible and untouchable through this token.
func TestExternalIntegrationsAreWorkspaceIsolated(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	globex := entityIDString(fixtures.IntegrationGlobexID)

	_, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{ID: globex})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("hijacked")}, externalapi.IntegrationsUpdateParams{ID: globex, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(globex)))})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{ID: globex})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	row, err := env.DB.Integration.Get(ctx, fixtures.IntegrationGlobexID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.IntegrationGlobexName, row.Name)
}

// An SES Integration with the `ses` Preset takes its SNS topic as a param of that Preset:
// returned on read, and refused when it is not a topic ARN. Without a Preset it is saved with
// none (ADR 0232).
func TestExternalIntegrationsSESNamesItsSNSTopicInTheParams(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	ses := func(topic string) *externalapi.CreateIntegrationInput {
		return &externalapi.CreateIntegrationInput{
			Name: externalapi.Name("SES " + topic),
			Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesConfigInputCreateIntegrationConfigInputSum(externalapi.CreateSesConfigInput{
				Kind: externalapi.CreateSesConfigInputKindSes, Region: "eu-west-1", AccessKeyId: "AKIAXXXX", SecretAccessKey: "s", From: "a@acme.test",
			})},
			Preset: externalapi.NewOptNilString("ses"),
			Params: externalapi.NewOptJsonObject(externalapi.JsonObject{"topic_arn": jx.Raw(strconv.Quote(topic))}),
		}
	}

	_, err := c.IntegrationsCreate(ctx, ses("not-an-arn"), externalapi.IntegrationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	// Without a Preset an SES Integration is saved with none, and params without one are refused.
	bare := ses("unused")
	bare.Preset, bare.Params = externalapi.OptNilString{}, externalapi.OptJsonObject{}
	none, err := c.IntegrationsCreate(ctx, bare, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Empty(t, none.Response.Preset.Or(""))

	paramsOnly := ses("arn:aws:sns:eu-west-1:123456789012:ses-events")
	paramsOnly.Preset = externalapi.OptNilString{}
	_, err = c.IntegrationsCreate(ctx, paramsOnly, externalapi.IntegrationsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	const topic = "arn:aws:sns:eu-west-1:123456789012:ses-events"
	created, err := c.IntegrationsCreate(ctx, ses(topic), externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "ses", created.Response.Preset.Or(""))
	assert.JSONEq(t, strconv.Quote(topic), string(created.Response.Params["topic_arn"]))
}

// An SES Integration names a configuration set through /api, and one SES does not have saves
// with a warning on the answer and on later reads.
func TestExternalIntegrationsSESConfigurationSet(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	env.SES.SetConfigurationSetMissing(true)

	created, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name: externalapi.Name("SES marketing"),
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesConfigInputCreateIntegrationConfigInputSum(externalapi.CreateSesConfigInput{
			Kind: externalapi.CreateSesConfigInputKindSes, Region: "eu-west-1", AccessKeyId: "AKIAXXXX", SecretAccessKey: "s", From: "a@acme.test",
			ConfigurationSet: externalapi.NewOptNilSesConfigurationSetName("marketing"),
		})},
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "marketing", string(created.Response.Config.OneOf.SesConfig.ConfigurationSet.Or("")))
	assert.True(t, created.Response.Config.OneOf.SesConfig.ConfigurationSetMissing)

	got, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{ID: created.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, "marketing", string(got.Response.Config.OneOf.SesConfig.ConfigurationSet.Or("")))
	assert.True(t, got.Response.Config.OneOf.SesConfig.ConfigurationSetMissing)
}

// A create with every required field blank is refused with each of them at once, by its path
// (ADR 0234): the secrets a create has no stored one of, and the fields whose blank means nothing.
func TestExternalIntegrationsCreateListsEveryBlankRequiredField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)

	for name, tc := range map[string]struct {
		cfg    externalapi.CreateIntegrationConfigInput
		fields []string
	}{
		"an SMTP server": {
			externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewSmtpConfigInputCreateIntegrationConfigInputSum(externalapi.SmtpConfigInput{
				Kind: externalapi.SmtpConfigInputKindSMTP, Port: 587, From: "sender@acme.test",
			})},
			[]string{"/config/host"},
		},
		"Amazon SES": {
			externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesConfigInputCreateIntegrationConfigInputSum(externalapi.CreateSesConfigInput{
				Kind: externalapi.CreateSesConfigInputKindSes, From: "sender@acme.test",
			})},
			[]string{"/config/region", "/config/accessKeyId", "/config/secretAccessKey"},
		},
		"an SES-compatible service": {
			externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesCompatibleConfigInputCreateIntegrationConfigInputSum(externalapi.CreateSesCompatibleConfigInput{
				Kind: externalapi.CreateSesCompatibleConfigInputKindSesCompatible, From: "sender@acme.test",
			})},
			[]string{"/config/endpoint", "/config/region", "/config/accessKeyId", "/config/secretAccessKey"},
		},
		"a Telegram bot": {
			externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateTelegramConfigInputCreateIntegrationConfigInputSum(externalapi.CreateTelegramConfigInput{
				Kind: externalapi.CreateTelegramConfigInputKindTelegram,
			})},
			[]string{"/config/token"},
		},
		"twilio with an API key": {
			externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateTwilioApiKeyConfigInputCreateIntegrationConfigInputSum(externalapi.CreateTwilioApiKeyConfigInput{
				Kind: externalapi.CreateTwilioApiKeyConfigInputKindTwilioApiKey,
			})},
			[]string{"/config/accountSid", "/config/apiKeySid", "/config/secret", "/config/from"},
		},
		"twilio with the Auth Token": {
			externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateTwilioAuthTokenConfigInputCreateIntegrationConfigInputSum(externalapi.CreateTwilioAuthTokenConfigInput{
				Kind: externalapi.CreateTwilioAuthTokenConfigInputKindTwilioAuthToken,
			})},
			[]string{"/config/accountSid", "/config/secret", "/config/from"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{Name: "blank", Config: tc.cfg}, externalapi.IntegrationsCreateParams{})
			refusal := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			pointers := lo.Map(refusal.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Pointer })
			assert.ElementsMatch(t, tc.fields, pointers)
		})
	}
}

// An update takes a blank secret as keeping the stored one, and refuses a blank region or host on
// its field.
func TestExternalIntegrationsUpdateTakesABlankSecretButNotABlankRegionOrHost(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	created, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name: "ses",
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesConfigInputCreateIntegrationConfigInputSum(externalapi.CreateSesConfigInput{
			Kind: externalapi.CreateSesConfigInputKindSes, Region: "eu-west-1", AccessKeyId: "AKIAKEEPME42", SecretAccessKey: "secret", From: "sender@acme.test",
		})},
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	id := externalapi.IntegrationsUpdateParams{ID: created.Response.ID}
	save := func(region, accessKeyID string) (*externalapi.IntegrationsGetOKHeaders, error) {
		id.IfMatch = testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(created.Response.ID)))
		return c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(
			externalapi.IntegrationConfigInput{OneOf: externalapi.NewSesConfigInputIntegrationConfigInputSum(externalapi.SesConfigInput{
				Kind: externalapi.SesConfigInputKindSes, Region: region, AccessKeyId: externalapi.KeptSecret(accessKeyID), From: "sender@acme.test",
			})})}, id)
	}

	kept, err := save("eu-west-1", "")
	require.NoError(t, err)
	ses, ok := kept.Response.Config.OneOf.GetSesConfig()
	require.True(t, ok)
	assert.Equal(t, "ME42", ses.AccessKeyIdLast4.Value, "the stored access key id stays")

	_, err = save("", "")
	refusal := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"/config/region"}, lo.Map(refusal.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Pointer }))
}

// An SES service is read as `ses` (Amazon SES, no endpoint) or `sesCompatible`, and its kind is
// fixed at creation (ADR 0234): a save of the other kind is refused on `config`, and within
// `sesCompatible` the endpoint may change, with its secret given again.
func TestExternalIntegrationsSesKindIsFixedAtCreation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	created, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name: "gateway", MaxPerSecond: externalapi.NewOptNilMaxPerSecond(1), MaxPerDay: externalapi.NewOptNilMaxPerDay(200),
		Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesCompatibleConfigInputCreateIntegrationConfigInputSum(externalapi.CreateSesCompatibleConfigInput{
			Kind: externalapi.CreateSesCompatibleConfigInputKindSesCompatible, Endpoint: "https://email.example.com",
			Region: "eu-west-1", AccessKeyId: "AKIAXXXX", SecretAccessKey: "s", From: "sender@acme.test",
		})},
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	_, ok := created.Response.Config.OneOf.GetSesCompatibleConfig()
	require.True(t, ok, "an SES-compatible service is read as sesCompatible")

	aws, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{ID: entityIDString(fixtures.IntegrationAcmeSesID)})
	require.NoError(t, err)
	_, ok = aws.Response.Config.OneOf.GetSesConfig()
	require.True(t, ok, "Amazon SES is read as ses")

	save := func(id externalapi.EntityId, cfg externalapi.IntegrationConfigInput) error {
		_, err := c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Config: externalapi.NewOptIntegrationConfigInput(cfg)},
			externalapi.IntegrationsUpdateParams{ID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(ctx, t, testhelper.Key(id)))})
		return err
	}
	amazon := externalapi.IntegrationConfigInput{OneOf: externalapi.NewSesConfigInputIntegrationConfigInputSum(externalapi.SesConfigInput{
		Kind: externalapi.SesConfigInputKindSes, Region: "eu-west-1", AccessKeyId: "AKIAXXXX", SecretAccessKey: "s", From: "sender@acme.test",
	})}
	compatible := func(endpoint, secret string) externalapi.IntegrationConfigInput {
		return externalapi.IntegrationConfigInput{OneOf: externalapi.NewSesCompatibleConfigInputIntegrationConfigInputSum(externalapi.SesCompatibleConfigInput{
			Kind: externalapi.SesCompatibleConfigInputKindSesCompatible, Endpoint: externalapi.SesEndpoint(endpoint),
			Region: "eu-west-1", AccessKeyId: "AKIAXXXX", SecretAccessKey: externalapi.KeptSecret(secret), From: "sender@acme.test",
		})}
	}
	pointers := func(err error) []string {
		refusal := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		return lo.Map(refusal.Errors, func(e externalapi.FieldProblem, _ int) string { return e.Pointer })
	}

	assert.Equal(t, []string{"/config"}, pointers(save(created.Response.ID, amazon)), "Amazon SES credentials onto a compatible service")
	assert.Equal(t, []string{"/config"}, pointers(save(entityIDString(fixtures.IntegrationAcmeSesID), compatible("https://email.example.com", "s"))), "compatible credentials onto Amazon SES")
	require.NoError(t, save(created.Response.ID, compatible("https://other.example.com", "s")), "another endpoint with its secret given again")
	assert.Error(t, save(created.Response.ID, compatible("https://third.example.com", "")), "another endpoint without its secret")
}
