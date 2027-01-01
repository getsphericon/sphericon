package external_test

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastseries"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/image"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/topic"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// created is what a create answered: the Location it named and the id of the resource it made.
type created struct {
	location string
	id       externalapi.EntityID
}

// located says of each collection whether a row of that id is stored.
var located = map[string]func(ctx context.Context, env *testhelper.TestEnv, id int64) bool{
	"connections": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Connection.Query().Where(connection.ID(id)).ExistX(ctx)
	},
	"contacts": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Contact.Query().Where(contact.ID(id)).ExistX(ctx)
	},
	"automations": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Automation.Query().Where(automation.ID(id)).ExistX(ctx)
	},
	"email-broadcasts": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Broadcast.Query().Where(broadcast.ID(id)).ExistX(ctx)
	},
	"sms-broadcasts": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Broadcast.Query().Where(broadcast.ID(id)).ExistX(ctx)
	},
	"telegram-broadcasts": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Broadcast.Query().Where(broadcast.ID(id)).ExistX(ctx)
	},
	"email-broadcast-series": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.BroadcastSeries.Query().Where(broadcastseries.ID(id)).ExistX(ctx)
	},
	"sms-broadcast-series": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.BroadcastSeries.Query().Where(broadcastseries.ID(id)).ExistX(ctx)
	},
	"telegram-broadcast-series": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.BroadcastSeries.Query().Where(broadcastseries.ID(id)).ExistX(ctx)
	},
	"integrations": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Integration.Query().Where(integration.ID(id)).ExistX(ctx)
	},
	"rules": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Rule.Query().Where(rule.ID(id)).ExistX(ctx)
	},
	"segments": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Segment.Query().Where(segment.ID(id)).ExistX(ctx)
	},
	"sending-domains": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.SendingDomain.Query().Where(sendingdomain.ID(id)).ExistX(ctx)
	},
	"templates": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.EmailTemplate.Query().Where(emailtemplate.ID(id)).ExistX(ctx)
	},
	"images": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Image.Query().Where(image.ID(id)).ExistX(ctx)
	},
	"topics": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Topic.Query().Where(topic.ID(id)).ExistX(ctx)
	},
	"workspace-results": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.WorkspaceResult.Query().Where(workspaceresult.ID(id)).ExistX(ctx)
	},
	"webhooks": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(id)).ExistX(ctx)
	},
	"tokens": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.APIToken.Query().Where(apitoken.ID(id)).ExistX(ctx)
	},
	"suppressions": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Suppression.Query().Where(suppression.ID(id)).ExistX(ctx)
	},
	"unsubscribes": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ID(id)).ExistX(ctx)
	},
	"confirmations": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.Confirmation.Query().Where(confirmation.ID(id)).ExistX(ctx)
	},
	"engagement-tracking-consents": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.EngagementTrackingConsent.Query().Where(engagementtrackingconsent.ID(id)).ExistX(ctx)
	},
	"tracking-domains": func(ctx context.Context, env *testhelper.TestEnv, id int64) bool {
		return env.Unscoped.TrackingDomain.Query().Where(trackingdomain.ID(id)).ExistX(ctx)
	},
}

// Every create of the external API answers 201 with a Location that names the resource it made by id
// (ADR 0222); the reads at those paths are tested with each resource.
func TestExternalEveryCreateAnswersTheLocationOfWhatItMade(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.Scopes...)
	c, ctx := env.ExternalWithToken(t, bearer), t.Context()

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
			return createLocatedAutomation(t, c)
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
				IntegrationID: externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeSmsID)),
			})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /telegram-broadcasts": func(t *testing.T) created {
			t.Helper()
			// test writes: the create over /api is the operation under test: the Location header of the created Broadcast
			res, err := testhelper.CreateTelegramBroadcast(ctx, c, &externalapi.CreateTelegramBroadcastInput{
				Name: "Located", Variants: testhelper.ExternalTelegramVariants("Hi"),
				IntegrationID: externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeTelegramID)),
			})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /integrations": func(t *testing.T) created {
			t.Helper()
			res, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
				Name: "Located", Config: smtpInput(entityIDString(fixtures.ConnectionAcmeSmtpID)),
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
			res, err := c.EngagementTrackingRefusalsCreate(ctx, trackingOf("located@example.com", trackingAt), externalapi.EngagementTrackingRefusalsCreateParams{})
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
	maps.Copy(creates, seriesCreates(c))

	runCreates(t, env, creates)
}

// runCreates makes each resource and looks it up at the Location its create answered.
func runCreates(t *testing.T, env *testhelper.TestEnv, creates map[string]func(t *testing.T) created) {
	t.Helper()
	for name, create := range creates {
		t.Run(name, func(t *testing.T) {
			collection := resourceOf(name)

			made := create(t)
			id := testhelper.Key(made.id)
			assert.Equal(t, applink.At(paths.API, collection, testhelper.ID(id)).String(), made.location)
			stored := located[collection](t.Context(), env, id)
			assert.True(t, stored, "the resource is stored")
		})
	}
}

// seriesCreates creates a Broadcast series on each Channel through c.
func seriesCreates(c *externalapi.Client) map[string]func(t *testing.T) created {
	return map[string]func(t *testing.T) created{
		"POST /email-broadcast-series": func(t *testing.T) created {
			t.Helper()
			// test writes: the create over /api is the operation under test: the Location header of the created series
			res, err := c.EmailBroadcastSeriesCreate(t.Context(), seriesInput[externalapi.CreateEmailBroadcastSeriesInput](t, map[string]any{"channel": "email", "subject": "New"}), externalapi.EmailBroadcastSeriesCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /sms-broadcast-series": func(t *testing.T) created {
			t.Helper()
			// test writes: the create over /api is the operation under test: the Location header of the created series
			res, err := c.SMSBroadcastSeriesCreate(t.Context(), seriesInput[externalapi.CreateSMSBroadcastSeriesInput](t, map[string]any{"channel": "sms", "text": "New"}), externalapi.SMSBroadcastSeriesCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
		"POST /telegram-broadcast-series": func(t *testing.T) created {
			t.Helper()
			// test writes: the create over /api is the operation under test: the Location header of the created series
			res, err := c.TelegramBroadcastSeriesCreate(t.Context(), seriesInput[externalapi.CreateTelegramBroadcastSeriesInput](t, map[string]any{"channel": "telegram", "text": "New"}), externalapi.TelegramBroadcastSeriesCreateParams{})
			require.NoError(t, err)
			return created{res.Location, res.Response.ID}
		},
	}
}

// seriesInput is a create of a Broadcast series with the content of its Channel.
func seriesInput[T any](t *testing.T, content map[string]any) *T {
	t.Helper()
	in := new(T)
	err := json.Unmarshal([]byte(testhelper.Document(t, map[string]any{"name": "Located", "definition": map[string]any{
		"content": content, "maxItems": 5,
		"schedule": map[string]any{"recurrence": "weekly", "localTime": "09:00", "weekdays": []string{"monday"}, "dayOfMonth": nil},
	}})), in)
	require.NoError(t, err)
	return in
}

// createLocatedAutomation creates an Automation through c.
func createLocatedAutomation(t *testing.T, c *externalapi.Client) created {
	t.Helper()
	// test writes: the create is the operation the caller checks
	res, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{Name: "Located",
		Trigger: testhelper.ConditionInput[externalapi.AutomationTriggerInput](t, birthdayTrigger)}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	return created{res.Location, res.Response.ID}
}

// resourceOf is the collection of the create named "POST /<collection>", where its Location points: a
// refusal of tracking is read as a consent of it.
func resourceOf(create string) string {
	collection := strings.TrimPrefix(create, "POST /")
	if collection == "engagement-tracking-refusals" {
		return "engagement-tracking-consents"
	}
	return collection
}

// The bootstrap mints the first token with no caller token: its Location names the stored token whose
// secret it answers.
func TestExternalBootstrapAnswersTheLocationOfTheTokenItMade(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = "bootstrap-secret" }))
	in := &externalapi.CreateAPITokenInput{Name: "first", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeTokensRead}}

	res, err := env.ExternalWithBootstrapToken(t, "bootstrap-secret").InitialTokensCreate(t.Context(), in)

	require.NoError(t, err)
	id := testhelper.Key(res.Response.TokenInfo.ID)
	assert.Equal(t, applink.At(paths.API, "tokens", testhelper.ID(id)).String(), res.Location)
	parts := credentials.APIToken.Parse(res.Response.Token)
	require.NotNil(t, parts)
	row := env.Unscoped.APIToken.GetX(t.Context(), id)
	assert.Equal(t, parts.Prefix, row.Prefix)
	assert.True(t, credentials.VerifySecret(parts.Secret, row.SecretHash), "the secret answered is the stored token's")
}

// A token reads one API token of its Workspace by id, never another Workspace's.
func TestExternalAuthTokensGetReadsATokenOfTheWorkspaceOnly(t *testing.T) {
	t.Run("its own", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, apitokens.ScopeTokensRead)

		read, err := c.TokensGet(t.Context(), externalapi.TokensGetParams{TokenID: entityIDString(fixtures.AnchorTokenID)})

		require.NoError(t, err)
		assert.Equal(t, entityIDString(fixtures.AnchorTokenID), read.ID)
	})
	t.Run("another Workspace's", func(t *testing.T) {
		env := testhelper.Setup(t)
		foreign := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeTokensRead))

		_, err := foreign.TokensGet(t.Context(), externalapi.TokensGetParams{TokenID: entityIDString(fixtures.AnchorTokenID)})

		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	})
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
		Authorization: testhelper.ExternalAccess(nil, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}),
		Sender:        firstSenderOf("vonage", externalapi.IntegrationChannelSMS, externalapi.SenderValues{"from": "Acme"}),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	return created{res.Location, res.Response.ID}
}
