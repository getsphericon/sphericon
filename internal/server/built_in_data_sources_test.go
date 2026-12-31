package server_test

import (
	"net/http"
	"strings"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestBuiltInDataSourcesWorkWithAnEmptyExternalCatalog(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(integrationexecutor.NewRegistry()))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspace})
	require.NoError(t, err)
	for _, entry := range catalog {
		assert.True(t, entry.BuiltIn, "%s is an external provider", entry.ProviderID)
	}

	// test writes: record a tracker action under the Workspace's collect key.
	err = testhelper.CollectEvents(ctx, env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "built-in-visitor", Action: "pricing.viewed"}},
	})
	require.NoError(t, err)

	formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)
	// test writes: publish the form and submit it through the displayed version's public path.
	_, err = owner.SiteOnsiteFormsPublish(ctx, &siteapi.RevisionInput{Revision: 1}, siteapi.SiteOnsiteFormsPublishParams{
		WorkspaceID: workspace, OnsiteFormID: formID,
	})
	require.NoError(t, err)
	version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
	require.NotEmpty(t, version)
	const formEmail = "builtin-form@example.com"
	submission := submitDisplayedForm(t, env, formID, version, fixtures.AcmeCollectKey, "built-in-form-filling", "", formEmail, false)
	require.Equal(t, http.StatusOK, submission.Code, submission.Body.String())
	assert.JSONEq(t, `{"outcome":"accepted"}`, submission.Body.String())

	api := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	batch := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		{SubjectID: externalapi.NewOptNilString("external-customer"), Action: "ticket.closed"},
		{SubjectID: externalapi.NewOptNilString("external-customer"), Action: "message.sent"},
	}}
	params := externalapi.EventsCreateParams{IdempotencyKey: externalapi.NewOptString("built-in-workflow-batch")}
	// test writes: check partial acceptance of a mixed batch through a scoped token.
	result, err := api.EventsCreate(ctx, batch, params)
	require.NoError(t, err)
	statuses := lo.Map(result.Results, func(item externalapi.EventResult, _ int) externalapi.EventResultStatus {
		return item.Status
	})
	assert.Equal(t, []externalapi.EventResultStatus{
		externalapi.EventResultStatusAccepted, externalapi.EventResultStatusFailed,
	}, statuses)
	// test writes: verify that the same idempotency key replays the outcome.
	retry, err := api.EventsCreate(ctx, batch, params)
	require.NoError(t, err)
	assert.Equal(t, result, retry)

	for _, action := range []string{"pricing.viewed", "ticket.closed"} {
		recorded, err := owner.SiteEventsList(ctx, siteapi.SiteEventsListParams{
			WorkspaceID: workspace, Action: siteapi.NewOptString(action),
		})
		require.NoError(t, err)
		assert.Equal(t, []string{action}, lo.Map(recorded.Items, func(item siteapi.SiteEventResource, _ int) string {
			return item.Action
		}))
	}

	const csvEmail = "builtin-csv@example.com"
	// test writes: upload a CSV through the built-in import path.
	uploaded, err := owner.SiteContactImportsCreate(ctx, siteapi.SiteContactImportsCreateReq{
		Data: strings.NewReader("email,first_name\n" + csvEmail + ",Robin\n"),
	}, siteapi.SiteContactImportsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	mapping := testhelper.Resend[siteapi.ContactImportMappingInput](t, &uploaded.Mapping)
	mapping.EmailVerified = siteapi.NewNilBool(false)
	// test writes: apply the suggested mapping to this upload.
	_, err = owner.SiteContactImportsSaveMapping(ctx, &mapping, siteapi.SiteContactImportsSaveMappingParams{
		WorkspaceID: workspace, ImportID: uploaded.ID,
	})
	require.NoError(t, err)
	// test writes: run the mapped import and check what its Contact was created through.
	_, err = owner.SiteContactImportsRun(ctx, siteapi.SiteContactImportsRunParams{
		WorkspaceID: workspace, ImportID: uploaded.ID,
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, contactimports.RunArgs{})

	for email, name := range map[string]string{formEmail: "Form name", csvEmail: "Robin"} {
		contacts, err := owner.SiteContactsList(ctx, siteapi.SiteContactsListParams{
			WorkspaceID: workspace, Search: siteapi.NewOptString(email),
		})
		require.NoError(t, err)
		require.Equal(t, []string{email}, lo.Map(contacts.Items, func(item siteapi.SiteContactListItem, _ int) string {
			return item.Email
		}))
		assert.Equal(t, name, contacts.Items[0].FirstName)
	}
}
