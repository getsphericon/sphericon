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
// the frontend and in English in the external API (ADR 0381). Lacuna's SMS Broadcast and the SMS step of
// its Automation have no text.

func TestATestSendOfAnSMSWithNoTextIsRefusedInTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteSMSBroadcastsTestSendParams{WorkspaceID: eid(fixtures.LacunaID), BroadcastID: eid(fixtures.BroadcastLacunaSmsEmptyID)}
	form := &siteapi.SiteTestSendSMSBroadcastInput{Phone: "+14155550199"}

	err := lena.SiteSMSBroadcastsTestSend(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	message := testhelper.SiteMessage(refusal)
	assert.Contains(t, message, i18n.TIn(i18n.Spanish, i18n.ReasonsMessageContentEmpty, nil))
}

func TestAPathPreviewOfAnSMSWithNoTextReadsInTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteAutomationPathPreviewsPreviewParams{WorkspaceID: eid(fixtures.LacunaID), AutomationID: eid(fixtures.AutomationLacunaSmsEmptyID)}
	form := &siteapi.PathPreviewInput{Version: siteapi.PathPreviewVersionLive, ContactID: eid(fixtures.ContactLacunaAdaID)}

	preview, err := lena.SiteAutomationPathPreviewsPreview(t.Context(), form, params)

	require.NoError(t, err)
	said := lo.Map(preview.Steps, func(s siteapi.PathPreviewStep, _ int) string { return s.Send.Value.RenderError.Value })
	assert.Contains(t, said, i18n.TIn(i18n.Spanish, i18n.ReasonsMessageContentEmpty, nil))
}

func TestAPathPreviewOfAnSMSWithNoTextReadsInEnglishInTheExternalAPI(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead))
	params := externalapi.AutomationPathPreviewsPreviewParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationLacunaSmsEmptyID)}
	form := &externalapi.PathPreviewInput{
		Version: externalapi.PathPreviewVersionLive, ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactLacunaAdaID),
	}

	// test writes: the path preview is the operation under test, and it writes nothing
	preview, err := server.AutomationPathPreviewsPreview(t.Context(), form, params)

	require.NoError(t, err)
	said := lo.Map(preview.Steps, func(s externalapi.PathPreviewStep, _ int) string { return s.Send.Value.RenderError.Value })
	assert.Contains(t, said, "the message text renders to nothing")
}
