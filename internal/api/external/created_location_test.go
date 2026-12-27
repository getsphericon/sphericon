package external_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// created is what a create answered: the Location it named and the id of the resource it made.
type created struct {
	location string
	id       externalapi.EntityID
}

// readAt follows location as an integrator does, a GET with the same token, and returns the
// status and the id of the resource it read.
func readAt(t *testing.T, env *testhelper.TestEnv, bearer, location string) (status int, id string) {
	t.Helper()
	rec := send(t, env, bearer, http.MethodGet, location, "", nil)
	var body struct {
		ID string `json:"id"`
	}
	if rec.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	}
	return rec.Code, body.ID
}

// Every create of the external API answers 201 with a Location, and a GET of that Location reads
// the resource the create made (ADR 0222).
func TestExternalEveryCreateAnswersALocationAGetResolves(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.Scopes...)
	c := env.ExternalWithToken(t, bearer)
	twilio := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	bot := env.AcmeTelegram(t)
	ctx := t.Context()

	creates := map[string]func(t *testing.T) created{
		"POST /connections": func(t *testing.T) created {
			t.Helper()
			return createLocatedConnection(t, c)
		},
		"POST /contacts": func(t *testing.T) created {
			t.Helper()
			res, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("located@example.com")}, externalapi.ContactsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /automations": func(t *testing.T) created {
			t.Helper()
			res, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{Name: "Located",
				Trigger: testhelper.ConditionInput[externalapi.AutomationTriggerInput](t, birthdayTrigger)}, externalapi.AutomationsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /email-broadcasts": func(t *testing.T) created {
			t.Helper()
			// test writes: the create over /api is the operation under test: the Location header of the created Broadcast
			res, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{Name: "Located"})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /sms-broadcasts": func(t *testing.T) created {
			t.Helper()
			// test writes: the create over /api is the operation under test: the Location header of the created Broadcast
			res, err := testhelper.CreateSMSBroadcast(ctx, c, &externalapi.CreateSMSBroadcastInput{
				Name: "Located", Variants: testhelper.ExternalSMSVariants("Hi"),
				IntegrationID: externalapi.NewOptNilEntityID(entityIDString(testhelper.Key(twilio.ID))),
			})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /telegram-broadcasts": func(t *testing.T) created {
			t.Helper()
			// test writes: the create over /api is the operation under test: the Location header of the created Broadcast
			res, err := testhelper.CreateTelegramBroadcast(ctx, c, &externalapi.CreateTelegramBroadcastInput{
				Name: "Located", Variants: testhelper.ExternalTelegramVariants("Hi"),
				IntegrationID: externalapi.NewOptNilEntityID(entityIDString(testhelper.Key(bot.Integration.ID))),
			})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /integrations": func(t *testing.T) created {
			t.Helper()
			res, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
				Name: "Located", Config: smtpInput(smtpAccount(t, c, "smtp")),
			}, externalapi.IntegrationsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /rules": func(t *testing.T) created {
			t.Helper()
			res, err := c.RulesCreate(ctx, &externalapi.CreateRuleInput{
				Name: "Located", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "checkout"),
				Actions: []externalapi.RuleActionInput{applyTagAction("x")},
			}, externalapi.RulesCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /segments": func(t *testing.T) created {
			t.Helper()
			res, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{Name: "Located",
				Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, vipCondition)}, externalapi.SegmentsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /sending-domains": func(t *testing.T) created {
			t.Helper()
			res, err := c.SendingDomainsCreate(ctx, &externalapi.CreateSendingDomainInput{Domain: "located.example.com"}, externalapi.SendingDomainsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /templates": func(t *testing.T) created {
			t.Helper()
			res, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{Purpose: externalapi.TemplatePurposeMarketing, Name: "Located",
				Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"paragraph","content":[{"type":"text","text":"Hi","styles":{}}]}]`)}, externalapi.TemplatesCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /images": func(t *testing.T) created {
			t.Helper()
			return createLocatedImage(t, env.ExternalVia(t, bearer, externalapi.WithRequestEditor(testhelper.BufferedBody())))
		},
		"POST /topics": func(t *testing.T) created {
			t.Helper()
			res, err := c.TopicsCreate(ctx, &externalapi.CreateTopicInput{Name: "Located"}, externalapi.TopicsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /workspace-results": func(t *testing.T) created {
			t.Helper()
			res, err := c.WorkspaceResultsCreate(ctx, resultInput("Located", "Trial Started"), externalapi.WorkspaceResultsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /webhooks": func(t *testing.T) created {
			t.Helper()
			res, err := c.WebhooksCreate(ctx, &externalapi.CreateWebhookInput{URL: "https://example.com/located"}, externalapi.WebhooksCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /tokens": func(t *testing.T) created {
			t.Helper()
			res, err := c.TokensCreate(ctx, &externalapi.CreateAPITokenInput{Name: "located"}, externalapi.TokensCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.TokenInfo.ID}
		},
		"POST /suppressions": func(t *testing.T) created {
			t.Helper()
			res, err := c.SuppressionsCreate(ctx, &externalapi.CreateSuppressionInput{Destination: "located@example.com"}, externalapi.SuppressionsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /unsubscribes": func(t *testing.T) created {
			t.Helper()
			res, err := c.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{Destination: "located@example.com", SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /confirmations": func(t *testing.T) created {
			t.Helper()
			res, err := c.ConfirmationsCreate(ctx, smsConsent("+1 415 555 0931"), externalapi.ConfirmationsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /engagement-tracking-refusals": func(t *testing.T) created {
			t.Helper()
			res, err := recordTracking(ctx, c, externalapi.EngagementTrackingStateDenied, trackingOf("located@example.com", trackingAt))
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /tracking-domains": func(t *testing.T) created {
			t.Helper()
			res, err := c.TrackingDomainsCreate(ctx, &externalapi.SetTrackingDomainInput{Host: "links.located.com"}, externalapi.TrackingDomainsCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
	}
	assertLocationsResolve(t, env, bearer, creates)
}

// assertLocationsResolve runs each create and reads what its Location names.
func assertLocationsResolve(t *testing.T, env *testhelper.TestEnv, bearer string, creates map[string]func(t *testing.T) created) {
	t.Helper()
	for name, create := range creates {
		t.Run(name, func(t *testing.T) {
			made := create(t)

			status, id := readAt(t, env, bearer, made.location)

			require.Equal(t, http.StatusOK, status, "GET %s", made.location)
			assert.Equal(t, strconv.FormatInt(testhelper.Key(made.id), 10), id)
		})
	}
}

// The bootstrap mints the first token with no caller token; its Location reads the token it made
// with that token's own secret.
func TestExternalBootstrapAnswersALocationTheNewTokenReads(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = "bootstrap-secret" }))
	in := &externalapi.CreateAPITokenInput{Name: "first", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeTokensRead}}

	res, err := env.ExternalWithBootstrapToken(t, "bootstrap-secret").InitialTokensCreate(t.Context(), in)
	require.NoError(t, err)
	status, id := readAt(t, env, res.Response.Token, res.Location)

	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, strconv.FormatInt(testhelper.Key(res.Response.TokenInfo.ID), 10), id)
}

// A token reads one API token of its Workspace by id, never another Workspace's.
func TestExternalAuthTokensGetReadsATokenOfTheWorkspaceOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTokensRead)

	read, err := c.TokensGet(t.Context(), externalapi.TokensGetParams{TokenID: entityIDString(fixtures.AnchorTokenID)})
	require.NoError(t, err)
	assert.Equal(t, entityIDString(fixtures.AnchorTokenID), read.ID)

	foreign := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeTokensRead))
	_, err = foreign.TokensGet(t.Context(), externalapi.TokensGetParams{TokenID: entityIDString(fixtures.AnchorTokenID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func createLocatedImage(t *testing.T, c *externalapi.Client) created {
	t.Helper()
	// test writes: verify the Location returned by this upload resolves to the stored Image.
	res, err := c.ImagesCreate(t.Context(), externalapi.ImagesCreateReq{Data: bytes.NewReader(pngFile(t, 2))}, externalapi.ImagesCreateParams{})
	require.NoError(t, err)
	return created{res.Location, res.Response.ID}
}

func createLocatedConnection(t *testing.T, c *externalapi.Client) created {
	t.Helper()
	// test writes: verify the Location returned by this create operation resolves to the created Connection.
	res, err := c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name:          "Located",
		ProviderID:    "vonage",
		Authorization: externalapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        firstSenderOf("vonage", externalapi.IntegrationChannelSMS, externalapi.SenderValues{"from": "Acme"}),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	return created{res.Location, res.Response.ID}
}
