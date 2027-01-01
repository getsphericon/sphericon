package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// webhookSecret is the signing secret of every fixture endpoint that the tests verify a signature of.
const webhookSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func TestSiteWebhooksCreateReturnsTheSecretAndTheSelection(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewWebhookForm(gofakeit.New(1))
	form.EventTypes = []siteapi.WebhookEventSelectionInput{testhelper.SiteSystemWebhook(systemevent.ContactCreated)}

	created, err := john.SiteWebhooksCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.URL, created.URL)
	assert.True(t, created.Enabled)
	assert.Regexp(t, "^whsec_.+", created.Secret)
	selections := lo.Map(created.EventTypes, func(selection siteapi.WebhookEventSelection, _ int) siteapi.SystemEventAction {
		return selection.OneOf.SystemEventSelection.Action
	})
	assert.Equal(t, []siteapi.SystemEventAction{siteapi.SystemEventActionContactCreated}, selections)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, form.URL, stored.URL)
	assert.Equal(t, []string{"contact.created"}, stored.EventTypes)
	assert.Nil(t, stored.DisabledAt)
	secret, err := env.Cipher.Decrypt(stored.SecretEncrypted)
	require.NoError(t, err)
	assert.Equal(t, created.Secret, string(secret))
}

// The frontend sends an endpoint's URL as typed: the server trims it on a create and on an update
// (ADR 0206).
func TestSiteWebhooksCreateTakesTheURLAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewWebhookForm(gofakeit.New(1))
	form.URL = "  https://example.com/hook  "

	created, err := john.SiteWebhooksCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "https://example.com/hook", created.URL)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, "https://example.com/hook", stored.URL)
}

func TestSiteWebhooksUpdateTakesTheURLAsTyped(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString(" https://example.com/other\t")}

	updated, err := john.SiteWebhooksUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "https://example.com/other", updated.URL)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookCodebasicsID)
	assert.Equal(t, "https://example.com/other", stored.URL)
}

func TestSiteWebhooksGetReadsTheEndpointWithItsSecret(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksGetParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}

	endpoint, err := john.SiteWebhooksGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.WebhookCodebasicsID), endpoint.ID)
	assert.Equal(t, fixtures.WebhookCodebasicsURL, endpoint.URL)
	assert.Equal(t, webhookSecret, endpoint.Secret)
	assert.True(t, endpoint.Enabled)
}

// An empty selection is every ordinary Event. The secret is stable across updates.
func TestSiteWebhooksUpdateDisablesAndBroadensAndKeepsTheSecret(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.SiteUpdateWebhookInput{Enabled: siteapi.NewOptBool(false), EventTypes: []siteapi.WebhookEventSelectionInput{}}

	updated, err := john.SiteWebhooksUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, updated.Enabled)
	assert.Empty(t, updated.EventTypes)
	assert.Equal(t, fixtures.WebhookCodebasicsURL, updated.URL)
	assert.Equal(t, webhookSecret, updated.Secret)
	stored := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookCodebasicsID)
	assert.NotNil(t, stored.DisabledAt)
	assert.Empty(t, stored.EventTypes)
	assert.Equal(t, fixtures.WebhookCodebasicsURL, stored.URL)
	secret, err := env.Cipher.Decrypt(stored.SecretEncrypted)
	require.NoError(t, err)
	assert.Equal(t, webhookSecret, string(secret))
}

func TestSiteWebhooksDeleteRemovesTheEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWebhooksDeleteParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}

	err := john.SiteWebhooksDelete(t.Context(), params)

	require.NoError(t, err)
	left := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).ExistX(t.Context())
	assert.False(t, left)
}
