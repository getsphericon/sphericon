package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What the app itself says of content that renders to nothing reads in the Instance's language on
// the frontend and in English in the external API (ADR 0381).
func TestAnSMSWithNoTextReadsInEachSurfacesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.LacunaID)

	// test writes: the Test send is the operation under test
	testSend := c.SiteSMSBroadcastsTestSend(ctx, &siteapi.SiteTestSendSMSBroadcastInput{Phone: "+14155550199"},
		siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: workspaceID, BroadcastID: idStr(fixtures.BroadcastLacunaSmsEmptyID)})
	// test writes: the path preview is the operation under test, and it writes nothing
	frontend, err := c.SiteAutomationPathPreviewsPreview(ctx, &siteapi.PathPreviewInput{Version: siteapi.PathPreviewVersionLive, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactLacunaAdaID)},
		siteapi.SiteAutomationPathPreviewsPreviewParams{WorkspaceID: workspaceID, AutomationID: idStr(fixtures.AutomationLacunaSmsEmptyID)})
	require.NoError(t, err)
	// test writes: the path preview is the operation under test, and it writes nothing
	external, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead)).AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{Version: externalapi.PathPreviewVersionLive, ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactLacunaAdaID)},
		externalapi.AutomationPathPreviewsPreviewParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationLacunaSmsEmptyID)})
	require.NoError(t, err)

	refused := testhelper.SiteRefusal(t, testSend, http.StatusBadRequest)
	empty := i18n.TIn(i18n.Spanish, i18n.ReasonsMessageContentEmpty, nil)
	assert.Contains(t, testhelper.SiteMessage(refused), empty)
	said := lo.Map(frontend.Steps, func(s siteapi.PathPreviewStep, _ int) string { return s.Send.Value.RenderError.Value })
	assert.Contains(t, said, empty)
	answered := lo.Map(external.Steps, func(s externalapi.PathPreviewStep, _ int) string { return s.Send.Value.RenderError.Value })
	assert.Contains(t, answered, "the message text renders to nothing")
}
