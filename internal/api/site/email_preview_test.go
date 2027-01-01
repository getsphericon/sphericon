package site_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Preview of a message being edited is its document, style and preview text through the render a
// save runs, the Brand kit's style when it names none, shown with the sample data of a Test send
// (ADR 0218, ADR 0256). The preview itself stores nothing. Initech's Brand kit is #0a7d5a.
func TestSiteEmailPreviewRendersTheContentInItsStyleWithSampleData(t *testing.T) {
	const document = `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},
		{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/?ref={{ email }}"}}]`
	for name, tc := range map[string]struct {
		style  siteapi.OptMessageStyleInput
		accent string
	}{
		"with its own style":       {siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle)), string(springStyle.AccentColor)},
		"in the Brand kit's style": {siteapi.OptMessageStyleInput{}, "#0a7d5a"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
			params := siteapi.SiteEmailPreviewCreateParams{WorkspaceID: eid(fixtures.InitechID)}
			form := &siteapi.SitePreviewEmailInput{
				PreviewText: siteapi.NewOptPreviewText("Our spring sale starts today"),
				Style:       tc.style,
				Doc:         testhelper.Blocks[[]siteapi.EmailBlock](t, document),
			}

			preview, err := olga.SiteEmailPreviewCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Contains(t, preview.Body, "Hello Alex</h2>", "with the sample data of a Test send")
			assert.Contains(t, preview.Body, tc.accent, "in the style it applies")
			assert.Contains(t, preview.Body, "Shop the sale", "the document's button")
			assert.Contains(t, preview.Body, "Our spring sale starts today", "the preview text")
			templates := templateIDsOf(t, env, fixtures.InitechID)
			assert.Empty(t, templates, "a preview stores nothing")
		})
	}
}

// The Preview shows what the send renders (ADR 0256): the footer with the Postal address a send
// would add, the wrapped links and the pixel, and it records nothing.
func TestSiteEmailPreviewShowsTheFooterAndTheTokensASendRenders(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewEmailInput{
		Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, `[{"type":"button","props":{"text":"Shop","url":"https://shop.example/sale"}}]`),
	}
	acme := scoped.New(env.DB, fixtures.AcmeID)
	messagesBefore := acme.OutboundMessage().Query().IDsX(t.Context())
	eventsBefore := acme.Event().Query().IDsX(t.Context())

	preview, err := john.SiteEmailPreviewCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Contains(t, preview.Body, "nsubscribe", "the footer's unsubscribe line")
	assert.Contains(t, preview.Body, "100 Market Street", "the Postal address")
	assert.Regexp(t, `/e/o/[A-Za-z0-9_.-]+`, preview.Body, "the pixel")
	assert.Regexp(t, `/e/c/[A-Za-z0-9_.-]+`, preview.Body, "the wrapped link")
	messagesAfter := acme.OutboundMessage().Query().IDsX(t.Context())
	eventsAfter := acme.Event().Query().IDsX(t.Context())
	assert.ElementsMatch(t, messagesBefore, messagesAfter)
	assert.ElementsMatch(t, eventsBefore, eventsAfter)
}

// An invalid document is refused as a save refuses it, with every reason under its path in the write. A
// style outside the rules is held by the contract's own patterns.
func TestSiteEmailPreviewRefusesAnInvalidDocumentWithEveryReason(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewEmailInput{
		Doc: testhelper.Blocks[[]siteapi.EmailBlock](t,
			`[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`),
	}

	_, err := john.SiteEmailPreviewCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	fields := slices.Collect(maps.Keys(refusal.Fields))
	assert.ElementsMatch(t, []string{"doc[0].props.level", "doc[1].props.url"}, fields)
}

// Only a Member of the Workspace may preview in it: anyone else finds no such Workspace.
func TestSiteEmailPreviewIsForMembersOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SiteEmailPreviewCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePreviewEmailInput{Doc: testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hello")}

	_, err := oscar.SiteEmailPreviewCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
