package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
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
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTelegramPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewTelegramInput{
		Text: `<b>Hi {{ first_name | upcase }}</b>{% if country == "Germany" %} in Berlin{% else %} abroad{% endif %}{{ nope }}! {{ "a<b" }}`,
	}

	preview, err := mary.SiteTelegramPreviewCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, `<b>Hi ALEX</b> in Berlin! a&lt;b`, preview.Text)
}

// A text that does not render is refused under `/text`, as a save refuses it.
func TestSiteTelegramPreviewRefusesATextThatDoesNotRender(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTelegramPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewTelegramInput{Text: `Hi {% if %}`}

	_, err := mary.SiteTelegramPreviewCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"text"}, lo.Keys(refused.Fields))
}

// Only a Member of the Workspace may preview in it: anyone else finds no such Workspace.
func TestSiteTelegramPreviewIsForMembersOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SiteTelegramPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewTelegramInput{Text: "Hello"}

	_, err := oscar.SiteTelegramPreviewCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
