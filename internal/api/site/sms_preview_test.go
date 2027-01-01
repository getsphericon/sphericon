package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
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
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSMSPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewSMSInput{
		Text:         `Hi {{ first_name | upcase }}{% if country == "Germany" %} in Berlin{% else %} abroad{% endif %}{{ nope }}!`,
		LinkTracking: false,
	}

	preview, err := mary.SiteSMSPreviewCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Hi ALEX in Berlin!", preview.Text)
	assert.Equal(t, int32(1), preview.Parts)
}

// The parts are those of the rendered text, which is longer than the one typed: one part holds 160 characters.
func TestSiteSmsPreviewCountsThePartsOfTheRenderedText(t *testing.T) {
	for name, tc := range map[string]struct {
		text  string
		words int
		parts int32
	}{
		"150 characters": {`{% for i in (1..30) %}word {% endfor %}`, 30, 1},
		"250 characters": {`{% for i in (1..50) %}word {% endfor %}`, 50, 2},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			params := siteapi.SiteSMSPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := &siteapi.SitePreviewSMSInput{Text: tc.text}

			preview, err := mary.SiteSMSPreviewCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, strings.Repeat("word ", tc.words), preview.Text)
			assert.Equal(t, tc.parts, preview.Parts)
		})
	}
}

// A text that does not render is refused under `/text`, as a save refuses it.
func TestSiteSmsPreviewRefusesATextThatDoesNotRender(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSMSPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewSMSInput{Text: `Hi {% if %}`}

	_, err := mary.SiteSMSPreviewCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"text"}, lo.Keys(refused.Fields))
}

// Only a Member of the Workspace may preview in it: anyone else finds no such Workspace.
func TestSiteSmsPreviewIsForMembersOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SiteSMSPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewSMSInput{Text: "Hello"}

	_, err := oscar.SiteSMSPreviewCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
