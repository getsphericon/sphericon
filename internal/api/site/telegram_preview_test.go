package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Preview of a Telegram message being edited is the text a send of it goes out as to the sample
// Contact: a condition and a filter are evaluated by the server's render, and a value is escaped for
// Telegram's HTML.
func TestSiteTelegramPreviewRendersTheTextForASampleContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	preview, err := c.SiteTelegramPreviewRender(t.Context(), &siteapi.SitePreviewTelegramInput{
		Text: `<b>Hi {{ first_name | upcase }}</b>{% if country == "Germany" %} in Berlin{% else %} abroad{% endif %}{{ nope }}! {{ "a<b" }}`,
	}, siteapi.SiteTelegramPreviewRenderParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Equal(t, `<b>Hi ALEX</b> in Berlin! a&lt;b`, preview.Text)
}

// A text that does not render is refused under `/text`, as a save refuses it.
func TestSiteTelegramPreviewRefusesATextThatDoesNotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := c.SiteTelegramPreviewRender(t.Context(), &siteapi.SitePreviewTelegramInput{Text: `Hi {% if %}`},
		siteapi.SiteTelegramPreviewRenderParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/text")
}

// Only a Member of the Workspace may preview in it: anyone else finds no such Workspace.
func TestSiteTelegramPreviewIsForMembersOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	outsider := env.SiteActor(t, fixtures.OutsiderOscarEmail)

	_, err := outsider.SiteTelegramPreviewRender(t.Context(), &siteapi.SitePreviewTelegramInput{Text: "Hello"},
		siteapi.SiteTelegramPreviewRenderParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
