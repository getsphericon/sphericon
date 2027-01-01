package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
)

// A Template is made with a purpose, which the request names (ADR 0255).
func TestSiteTemplatesCreateKeepsThePurpose(t *testing.T) {
	for name, purpose := range map[string]siteapi.TemplatePurpose{
		"a campaign": siteapi.TemplatePurposeMarketing,
		"a receipt":  siteapi.TemplatePurposeTransactional,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewTemplateForm(gofakeit.New(1))
			form.Purpose = purpose

			created, err := john.SiteTemplatesCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, purpose, created.Purpose)
			assert.Equal(t, string(form.Name), created.Name)
			assert.Equal(t, form.Subject.Value, created.Subject)
			stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
			assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
			assert.Equal(t, string(purpose), string(stored.Purpose))
			assert.Equal(t, string(form.Name), stored.Name)
			assert.Equal(t, form.Subject.Value, stored.Subject)
		})
	}
}

func TestSiteTemplatesGetReadsTheTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesGetParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWelcomeID)}

	template, err := john.SiteTemplatesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.TemplateWelcomeID), template.ID)
	assert.Equal(t, "Welcome", template.Name)
	assert.Equal(t, "Your first course is one click away", template.PreviewText)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)
	assert.Equal(t, stored.Body, template.Body)
	kept, read := decodedDocument(t, testhelper.Blocks[[]siteapi.EmailBlock](t, string(stored.Doc))), decodedDocument(t, template.Doc)
	assert.Equal(t, kept, read)
}

// The list filters by the purpose (ADR 0255).
func TestSiteTemplatesListByPurpose(t *testing.T) {
	for name, tc := range map[string]struct {
		purposes []siteapi.TemplatePurpose
		want     []int64
	}{
		"receipts":  {[]siteapi.TemplatePurpose{siteapi.TemplatePurposeTransactional}, []int64{fixtures.TemplateQuillReceiptID}},
		"campaigns": {[]siteapi.TemplatePurpose{siteapi.TemplatePurposeMarketing}, []int64{fixtures.TemplateQuillWarnedID, fixtures.TemplateQuillCoauthoredID, fixtures.TemplateQuillUnwrittenID}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
			params := siteapi.SiteTemplatesListParams{WorkspaceID: eid(fixtures.QuillID), Purpose: tc.purposes}

			templates, err := quinn.SiteTemplatesList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(templates.Items, func(template siteapi.SiteEmailTemplateResource, _ int) int64 { return testhelper.Key(template.ID) })
			assert.ElementsMatch(t, tc.want, ids)
		})
	}
}

// The purpose cannot be changed: a write that names another, as a read sent back may, leaves it (ADR 0255).
func TestSiteTemplatesUpdateKeepsThePurpose(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateReceiptID)}
	form := &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("Receipt v2"), Purpose: jx.Raw(`"marketing"`)}

	updated, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Receipt v2", updated.Name)
	assert.Equal(t, siteapi.TemplatePurposeTransactional, updated.Purpose)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateReceiptID)
	assert.Equal(t, "Receipt v2", stored.Name)
	assert.Equal(t, templatepurpose.Transactional, stored.Purpose)
}

// The contract sets no minimum length: a blank name is the app's own refusal.
func TestSiteTemplatesCreateRefusesABlankName(t *testing.T) {
	for name, blank := range map[string]siteapi.Name{"empty": "", "whitespace": "   "} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewTemplateForm(gofakeit.New(1))
			form.Name = blank

			_, err := john.SiteTemplatesCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			stored := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.Name(string(blank))).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

func TestSiteTemplatesUpdateRefusesABlankName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWelcomeID)}
	form := &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("   ")}

	_, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)
	assert.Equal(t, fixtures.TemplateWelcomeName, stored.Name)
}

func TestSiteTemplatesDelete(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteTemplatesDeleteParams{WorkspaceID: eid(fixtures.QuillID), TemplateID: eid(fixtures.TemplateQuillCoauthoredID)}

	err := quinn.SiteTemplatesDelete(t.Context(), params)

	require.NoError(t, err)
	kept := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.WorkspaceID(fixtures.QuillID)).Order(ent.Asc(emailtemplate.FieldID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.TemplateQuillWarnedID, fixtures.TemplateQuillReceiptID, fixtures.TemplateQuillUnwrittenID}, kept)
}

// A transactional Template has no Sending source and no footer, so a footer tag in it is refused on
// the field that holds it (ADR 0255).
func TestSiteTransactionalTemplateRefusesTheFootersTagsOnTheirField(t *testing.T) {
	subject := func(text string) func(*siteapi.SiteCreateTemplateInput) {
		return func(form *siteapi.SiteCreateTemplateInput) { form.Subject = siteapi.NewOptString(text) }
	}
	variable := func(tag string) func(*siteapi.SiteCreateTemplateInput) {
		return func(form *siteapi.SiteCreateTemplateInput) {
			form.Doc = testhelper.SiteBlocks(t, testhelper.VariableBlocks("Thanks ", tag))
		}
	}
	for name, tc := range map[string]struct {
		write func(form *siteapi.SiteCreateTemplateInput)
		field string
	}{
		"the unsubscribe link in the subject":            {subject("Receipt {{ unsubscribe_url }}"), "subject"},
		"the Postal address in the subject":              {subject("Receipt {{ postal_address }}"), "subject"},
		"the Postal address on one line in the subject":  {subject("Receipt {{ postal_address_line }}"), "subject"},
		"the unsubscribe link in the document":           {variable("unsubscribe_url"), "doc"},
		"the Postal address in the document":             {variable("postal_address"), "doc"},
		"the Postal address on one line in the document": {variable("postal_address_line"), "doc"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
			params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.QuillID)}
			form := fakeNewTemplateForm(gofakeit.New(1))
			form.Purpose = siteapi.TemplatePurposeTransactional
			tc.write(form)

			_, err := quinn.SiteTemplatesCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, lo.Keys(map[string]string(refused.Fields)))
			stored := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.WorkspaceID(fixtures.QuillID)).Order(ent.Asc(emailtemplate.FieldID)).IDsX(t.Context())
			assert.Equal(t, []int64{fixtures.TemplateQuillWarnedID, fixtures.TemplateQuillCoauthoredID, fixtures.TemplateQuillReceiptID, fixtures.TemplateQuillUnwrittenID}, stored)
		})
	}
}

func TestSiteMarketingTemplateTakesTheFootersTags(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTemplateForm(gofakeit.New(1))
	form.Subject = siteapi.NewOptString("News {{ postal_address_line }}")
	form.Doc = testhelper.SiteBlocks(t, testhelper.VariableBlocks("Hi ", "unsubscribe_url", "postal_address", "postal_address_line"))

	created, err := john.SiteTemplatesCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "News {{ postal_address_line }}", created.Subject)
	for _, tag := range []string{"{{ unsubscribe_url }}", "{{ postal_address }}", "{{ postal_address_line }}"} {
		assert.Contains(t, created.Body, tag)
	}
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, "News {{ postal_address_line }}", stored.Subject)
	assert.Equal(t, created.Body, stored.Body)
}

// The name of a tag as text is no tag (ADR 0255).
func TestSiteTransactionalTemplateTakesTheNamesOfTheFootersTagsAsText(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTemplateForm(gofakeit.New(1))
	form.Purpose = siteapi.TemplatePurposeTransactional
	form.Doc = testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("The postal_address and unsubscribe_url tags"))

	created, err := john.SiteTemplatesCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Contains(t, created.Body, "The postal_address and unsubscribe_url tags")
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, templatepurpose.Transactional, stored.Purpose)
	assert.Equal(t, created.Body, stored.Body)
}

// The same refusal holds on a save of a Template that exists.
func TestSiteTransactionalTemplateUpdateRefusesTheFootersTags(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWithVariablesID)}
	form := &siteapi.SiteUpdateTemplateInput{
		Name: siteapi.NewOptName("Renamed"), Doc: testhelper.SiteBlocks(t, testhelper.VariableBlocks("Thanks ", "postal_address")),
	}
	before := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWithVariablesID)

	_, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"doc"}, lo.Keys(map[string]string(refused.Fields)))
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWithVariablesID)
	assert.Equal(t, before.Name, stored.Name)
	assert.Equal(t, before.Doc, stored.Doc)
	assert.Equal(t, before.Body, stored.Body)
}
