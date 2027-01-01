package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An entity of Globex is not found under Acme, the caller's own Workspace, whatever the operation, and stays as
// it was.
func TestSiteAutomationsOfAnotherWorkspaceAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme, foreign := eid(fixtures.AcmeID), eid(fixtures.AutomationGlobexID)
	before := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationGlobexID)

	for name, send := range map[string]func(ctx context.Context) error{
		"read": func(ctx context.Context) error {
			_, err := john.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: acme, AutomationID: foreign})
			return err
		},
		"update": func(ctx context.Context) error {
			form := &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Renamed")}
			_, err := john.SiteAutomationsUpdate(ctx, form, siteapi.SiteAutomationsUpdateParams{WorkspaceID: acme, AutomationID: foreign})
			return err
		},
		"publish": func(ctx context.Context) error {
			form := &siteapi.RevisionInput{Revision: siteapi.Revision(before.Revision)}
			_, err := john.SiteAutomationsPublish(ctx, form, siteapi.SiteAutomationsPublishParams{WorkspaceID: acme, AutomationID: foreign})
			return err
		},
		"deactivate": func(ctx context.Context) error {
			_, err := john.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceID: acme, AutomationID: foreign})
			return err
		},
		"archive": func(ctx context.Context) error {
			_, err := john.SiteAutomationsArchive(ctx, siteapi.SiteAutomationsArchiveParams{WorkspaceID: acme, AutomationID: foreign})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := send(t.Context())

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			after := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationGlobexID)
			assert.Equal(t, before.Name, after.Name)
			assert.Equal(t, before.Revision, after.Revision)
			assert.Equal(t, before.ArchivedAt, after.ArchivedAt)
		})
	}
}

func TestSiteTemplatesOfAnotherWorkspaceAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme, foreign := eid(fixtures.AcmeID), eid(fixtures.TemplateGlobexID)

	for name, send := range map[string]func(ctx context.Context) error{
		"read": func(ctx context.Context) error {
			_, err := john.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: acme, TemplateID: foreign})
			return err
		},
		"update": func(ctx context.Context) error {
			form := &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("Renamed")}
			_, err := john.SiteTemplatesUpdate(ctx, form, siteapi.SiteTemplatesUpdateParams{WorkspaceID: acme, TemplateID: foreign})
			return err
		},
		"delete": func(ctx context.Context) error {
			return john.SiteTemplatesDelete(ctx, siteapi.SiteTemplatesDeleteParams{WorkspaceID: acme, TemplateID: foreign})
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := send(t.Context())

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			kept := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateGlobexID)
			assert.Equal(t, fixtures.TemplateGlobexName, kept.Name)
		})
	}
}

func TestSiteWebhooksOfAnotherWorkspaceAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme, foreign := eid(fixtures.AcmeID), eid(fixtures.WebhookGlobexID)
	before := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)

	for name, send := range map[string]func(ctx context.Context) error{
		"read": func(ctx context.Context) error {
			_, err := john.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceID: acme, WebhookID: foreign})
			return err
		},
		"update": func(ctx context.Context) error {
			form := &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString("https://example.com/taken")}
			_, err := john.SiteWebhooksUpdate(ctx, form, siteapi.SiteWebhooksUpdateParams{WorkspaceID: acme, WebhookID: foreign})
			return err
		},
		"delete": func(ctx context.Context) error {
			return john.SiteWebhooksDelete(ctx, siteapi.SiteWebhooksDeleteParams{WorkspaceID: acme, WebhookID: foreign})
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := send(t.Context())

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			after := env.Unscoped.WebhookEndpoint.GetX(t.Context(), fixtures.WebhookGlobexID)
			assert.Equal(t, before.URL, after.URL)
		})
	}
}
