package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// webhookLines are Acme's endpoints as stored: the URL and the sealed secret of each.
func webhookLines(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	endpoints, err := env.Unscoped.WebhookEndpoint.Query().
		Where(webhookendpoint.WorkspaceID(fixtures.AcmeID)).Order(ent.Asc(webhookendpoint.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(endpoints, func(w *ent.WebhookEndpoint, _ int) string { return w.URL + " " + w.SecretEncrypted })
}

// An endpoint carries its signing secret and decides where events are delivered: every
// operation on one, reads included, needs an Owner or an Admin.
func TestSiteWebhooksNeedAnOwnerOrAdmin(t *testing.T) {
	workspaceID, webhookID := eid(fixtures.AcmeID), eid(fixtures.WebhookCodebasicsID)
	for name, call := range map[string]func(ctx context.Context, mary *siteapi.Client) error{
		"listing them": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteWebhooksList(ctx, siteapi.SiteWebhooksListParams{WorkspaceID: workspaceID})
			return err
		},
		"reading one": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: workspaceID, WebhookID: webhookID})
			return err
		},
		"creating one": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteWebhooksCreate(ctx, fakeNewWebhookForm(gofakeit.New(1)), siteapi.SiteWebhooksCreateParams{WorkspaceID: workspaceID})
			return err
		},
		"changing its URL": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString("https://attacker.example/hook")}, siteapi.SiteWebhooksUpdateParams{WorkspaceID: workspaceID, WebhookID: webhookID})
			return err
		},
		"rotating its secret": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteWebhookSecretRotationsCreate(ctx, siteapi.SiteWebhookSecretRotationsCreateParams{WorkspaceID: workspaceID, WebhookID: webhookID})
			return err
		},
		"testing it": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.ContactCreated)}, siteapi.SiteWebhooksTestParams{WorkspaceID: workspaceID, WebhookID: webhookID})
			return err
		},
		"deleting it": func(ctx context.Context, mary *siteapi.Client) error {
			return mary.SiteWebhooksDelete(ctx, siteapi.SiteWebhooksDeleteParams{WorkspaceID: workspaceID, WebhookID: webhookID})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			before := webhookLines(t, env)

			err := call(t.Context(), mary)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			after := webhookLines(t, env)
			assert.Equal(t, before, after)
		})
	}
}

func TestSiteWebhooksAreListedForAnAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteWebhooksListParams{WorkspaceID: eid(fixtures.AcmeID)}

	webhooks, err := alice.SiteWebhooksList(t.Context(), params)

	require.NoError(t, err)
	stored := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
	listed := lo.Map(webhooks.Items, func(w siteapi.SiteWebhookEndpointResource, _ int) int64 { return testhelper.Key(w.ID) })
	assert.ElementsMatch(t, stored, listed)
}
