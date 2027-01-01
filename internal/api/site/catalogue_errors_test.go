package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// Steps are optional: an Automation without any is an empty draft.
func TestSiteAutomationsCreateWithoutStepsIsAnEmptyDraft(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps.Reset()

	created, err := john.SiteAutomationsCreate(t.Context(), form, siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Empty(t, created.Draft.Value.Steps.Steps)
	name, versions := storedAutomation(t, env, testhelper.Key(created.ID))
	assert.Equal(t, string(form.Name), name)
	steps := lo.Map(versions, func(v storedVersion, _ int) int { return len(v.steps.Steps) })
	assert.Equal(t, []int{0}, steps)
}

func TestSiteAutomationsCreateRefusesATagStepWithABlankTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(siteapi.ApplyTagStepInput{Tag: "  "})

	_, err := john.SiteAutomationsCreate(t.Context(), form, siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	stored, err := env.Unscoped.Automation.Query().Where(automation.WorkspaceID(fixtures.AcmeID), automation.Name(string(form.Name))).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, stored)
}

func TestSiteAutomationsUpdateRefusesATagStepWithABlankTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(siteapi.RemoveTagStepInput{Tag: "  "})
	before, versions := storedAutomation(t, env, fixtures.AutomationWelcomeSeriesID)

	_, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	after, kept := storedAutomation(t, env, fixtures.AutomationWelcomeSeriesID)
	assert.Equal(t, before, after)
	assert.Equal(t, versions, kept)
}

// storedVersion is what a version of an Automation does and when.
type storedVersion struct {
	number  int
	trigger string
	steps   automationstep.Path
}

// storedAutomation is the name of the Automation and its versions, the first first.
func storedAutomation(t *testing.T, env *testhelper.TestEnv, id int64) (name string, versions []storedVersion) {
	t.Helper()
	stored, err := env.Unscoped.Automation.Get(t.Context(), id)
	require.NoError(t, err)
	rows, err := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(id)).Order(ent.Asc(automationversion.FieldID)).All(t.Context())
	require.NoError(t, err)
	return stored.Name, lo.Map(rows, func(row *ent.AutomationVersion, _ int) storedVersion {
		return storedVersion{row.Version, row.TriggerAction, row.Steps}
	})
}

func TestSiteWebhooksCreateMakesADisabledEndpoint(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeNewWebhookForm(gofakeit.New(1))
	form.Enabled = siteapi.NewOptBool(false)

	created, err := john.SiteWebhooksCreate(t.Context(), form, siteapi.SiteWebhooksCreateParams{WorkspaceID: eid(fixtures.AcmeID)})

	require.NoError(t, err)
	assert.False(t, created.Enabled)
	stored, err := env.Unscoped.WebhookEndpoint.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.NotNil(t, stored.DisabledAt)
	assert.NotEmpty(t, stored.SecretEncrypted)
}

func TestSiteWebhooksCreateRefusesWhatIsNoURL(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeNewWebhookForm(gofakeit.New(1))
	form.URL = "not a url"

	_, err := john.SiteWebhooksCreate(t.Context(), form, siteapi.SiteWebhooksCreateParams{WorkspaceID: eid(fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	stored, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.WorkspaceID(fixtures.AcmeID), webhookendpoint.URL(form.URL)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, stored)
}

func TestSiteWebhooksUpdateRefusesWhatIsNoURL(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString("nope"), Enabled: siteapi.NewOptBool(false)}

	_, err := john.SiteWebhooksUpdate(t.Context(), form, siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	kept, err := env.Unscoped.WebhookEndpoint.Get(t.Context(), fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.WebhookCodebasicsURL, kept.URL)
	assert.Nil(t, kept.DisabledAt)
}
