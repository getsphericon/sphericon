package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// siteEmailStepVia is an email step through the Integration id names; an unset one is the default.
func siteEmailStepVia(id siteapi.OptNilEntityID) siteapi.EmailStepInput {
	return siteapi.EmailStepInput{Subject: "Hi", Doc: siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hi")), IntegrationID: id}
}

// emailStepIntegrations are the Integrations the email steps of a path name, in their order.
func emailStepIntegrations(path siteapi.AutomationPath) []siteapi.NilEntityID {
	return lo.Map(path.Steps, func(step siteapi.AutomationStep, _ int) siteapi.NilEntityID {
		return step.OneOf.EmailStep.IntegrationID
	})
}

// Each email step names the Integration it sends through (ADR 0081), and one that names none sends
// through the default.
func TestSiteAutomationsCreateKeepsTheIntegrationOfEachStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	faker := gofakeit.New(1)
	relayed := fakeAutomationEmailStep(faker)
	relayed.IntegrationID = siteapi.NewOptNilEntityID(eid(fixtures.IntegrationAcmeMailgunID))
	form := fakeNewAutomationForm(faker)
	form.Steps = testhelper.SitePathEdit(relayed, fakeAutomationEmailStep(faker))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.NilEntityID{siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeMailgunID)), {Null: true}},
		emailStepIntegrations(created.Draft.Value.Steps))
}

// An update that leaves the steps out keeps their Integrations. Fixture: Meridian's Automation through
// a relay of its own.
func TestSiteAutomationsUpdateWithoutStepsKeepsTheirIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.MeridianID), AutomationID: eid(fixtures.AutomationMeridianViaRelayID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Steps = siteapi.OptAutomationPathInput{}

	updated, err := mona.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.NilEntityID{siteapi.NewNilEntityID(eid(fixtures.IntegrationMeridianRelayID))},
		emailStepIntegrations(updated.Draft.Value.Steps))
}

// A step rewritten without an Integration goes back to the default.
func TestSiteAutomationsUpdateReturnsARewrittenStepToTheDefaultIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.MeridianID), AutomationID: eid(fixtures.AutomationMeridianViaRelayID)}
	faker := gofakeit.New(1)
	form := fakeAutomationForm(faker)
	form.Steps = testhelper.SitePathEdit(fakeAutomationEmailStep(faker))

	updated, err := mona.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.NilEntityID{{Null: true}}, emailStepIntegrations(updated.Draft.Value.Steps))
}

// A step's Integration of another Workspace is refused, and nothing is stored.
func TestSiteAutomationsCreateRefusesAForeignIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Name = "forged"
	form.Steps.Value.Steps[0].OneOf.EmailStepInput.IntegrationID = siteapi.NewOptNilEntityID(eid(fixtures.IntegrationGlobexID))

	_, err := john.SiteAutomationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	stored := env.Unscoped.Automation.Query().Where(automation.Name("forged")).IDsX(t.Context())
	assert.Empty(t, stored)
}

func TestSiteAutomationsUpdateRefusesAForeignIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationHoldDemoID)}
	faker := gofakeit.New(1)
	forged := fakeAutomationEmailStep(faker)
	forged.IntegrationID = siteapi.NewOptNilEntityID(eid(fixtures.IntegrationGlobexID))
	form := fakeAutomationForm(faker)
	form.Steps = testhelper.SitePathEdit(forged)

	_, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	kept := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationHoldDemoID)
	assert.Equal(t, fixtures.AutomationHoldDemoName, kept.Name)
	assert.Equal(t, "Messages about your account", lo.FromPtr(kept.PublicName))
	versions := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(fixtures.AutomationHoldDemoID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.AutomationHoldDemoVersionID}, versions, "no draft was stored")
}
