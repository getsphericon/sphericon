package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Preview of an SMS being edited is the text a send of it goes out as to the sample Contact:
// a condition and a filter are evaluated by the server's render, and the parts of the result counted.
func TestSiteSmsPreviewRendersTheTextForASampleContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	preview, err := c.SiteSMSPreviewRender(t.Context(), &siteapi.SitePreviewSMSInput{
		Text:         `Hi {{ first_name | upcase }}{% if country == "Germany" %} in Berlin{% else %} abroad{% endif %}{{ nope }}!`,
		LinkTracking: false,
	}, siteapi.SiteSMSPreviewRenderParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Equal(t, "Hi ALEX in Berlin!", preview.Text)
	assert.EqualValues(t, 1, preview.Parts)
}

// The parts are those of the rendered text: a long text takes more than one.
func TestSiteSmsPreviewCountsThePartsOfTheRenderedText(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	preview, err := c.SiteSMSPreviewRender(t.Context(), &siteapi.SitePreviewSMSInput{
		Text: `{% for i in (1..30) %}word {% endfor %}`,
	}, siteapi.SiteSMSPreviewRenderParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("word ", 30), preview.Text)
	assert.EqualValues(t, 1, preview.Parts)

	preview, err = c.SiteSMSPreviewRender(t.Context(), &siteapi.SitePreviewSMSInput{
		Text: `{% for i in (1..50) %}word {% endfor %}`,
	}, siteapi.SiteSMSPreviewRenderParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.EqualValues(t, 2, preview.Parts)
}

// A text that does not render is refused under `/text`, as a save refuses it.
func TestSiteSmsPreviewRefusesATextThatDoesNotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := c.SiteSMSPreviewRender(t.Context(), &siteapi.SitePreviewSMSInput{Text: `Hi {% if %}`},
		siteapi.SiteSMSPreviewRenderParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/text")
}

// Only a Member of the Workspace may preview in it: anyone else finds no such Workspace.
func TestSiteSmsPreviewIsForMembersOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	outsider := env.SiteActor(t, fixtures.OutsiderOscarEmail)

	_, err := outsider.SiteSMSPreviewRender(t.Context(), &siteapi.SitePreviewSMSInput{Text: "Hello"},
		siteapi.SiteSMSPreviewRenderParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
