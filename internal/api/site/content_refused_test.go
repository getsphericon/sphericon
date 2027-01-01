package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Content that cannot render is refused where it is saved, with the reason (ADR 0040), and Liquid typed
// into a text is refused on its path wherever a document is written: what differs per recipient is a
// variable (ADR 0391). The Brand kit's footer is held to both rules too (brand_kit_test.go).

// refusedDocuments are documents no message may hold, each with a part of the refusal's words.
func refusedDocuments(t *testing.T) map[string]struct {
	doc  []siteapi.EmailBlock
	says string
} {
	t.Helper()
	return map[string]struct {
		doc  []siteapi.EmailBlock
		says string
	}{
		"a link with a broken Liquid tag": {testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.LinkBlocks("https://example.com/{% if %}")), "render body"},
		"Liquid typed into a text":        {testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hi {{ first_name }}"), "insert a variable instead"},
	}
}

func TestSiteTemplatesCreateRefusesADocumentThatCannotBeSent(t *testing.T) {
	for name, tc := range refusedDocuments(t) {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewTemplateForm(gofakeit.New(1))
			form.Doc = siteapi.NewOptNilEmailBlockArray(tc.doc)

			_, err := john.SiteTemplatesCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refusal), tc.says)
			stored := scoped.New(env.DB, fixtures.AcmeID).EmailTemplate().Query().Where(emailtemplate.Name(string(form.Name))).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

func TestSiteEmailBroadcastsCreateRefusesADocumentThatCannotBeSent(t *testing.T) {
	for name, tc := range refusedDocuments(t) {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewBroadcastForm(gofakeit.New(1))
			form.Variants[0].Doc = tc.doc

			_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refusal), tc.says)
			stored := scoped.New(env.DB, fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name(string(form.Name))).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

func TestSiteAutomationsCreateRefusesADocumentThatCannotBeSent(t *testing.T) {
	for name, tc := range refusedDocuments(t) {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Steps = testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Doc: siteapi.NewOptNilEmailBlockArray(tc.doc)})

			_, err := john.SiteAutomationsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refusal), tc.says)
			stored := scoped.New(env.DB, fixtures.AcmeID).Automation().Query().Where(automation.Name(string(form.Name))).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

// A subject is Liquid, held to the same check.
func TestSiteEmailBroadcastsUpdateRefusesASubjectThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := storedDraftForm(gofakeit.New(1))
	form.Variants[0].Subject = "{% if %}"

	_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	variant := env.VariantOf(t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, draftSubject, *variant.Subject)
}

// The refusal of typed Liquid names the text it stands in, by its path in the document.
func TestSiteTemplatesCreateRefusesTypedLiquidOnItsPath(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTemplateForm(gofakeit.New(1))
	form.Doc = siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Hi {{ first_name }}"))

	_, err := john.SiteTemplatesCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields["doc[0].content[0].text"], "insert a variable instead")
}
