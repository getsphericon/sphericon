package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// contentWriter is /api with the scopes a Template and a Broadcast are written with.
func contentWriter(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalScoped(t, apitokens.ScopeTemplatesWrite, apitokens.ScopeBroadcastsWrite)
}

const brokenLink = "https://example.com/{% if %}"

// Content that cannot render is refused where it is saved, with the reason (ADR 0040): a document
// whose link holds broken Liquid renders to a body that does not.
func TestExternalRefusesATemplateThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := contentWriter(t, env)
	form := &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing,
		Name:    "Broken", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.LinkBlocks(brokenLink)),
	}

	_, err := c.TemplatesCreate(t.Context(), form, externalapi.TemplatesCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "render body")
	made := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.Name("Broken")).ExistX(t.Context())
	assert.False(t, made)
}

func TestExternalRefusesABroadcastThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := contentWriter(t, env)
	form := &externalapi.CreateEmailBroadcastInput{
		Name:      "Broken",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.LinkBlocks(brokenLink))}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	}

	// test writes: the create over /api is the operation under test: the refusal of the Broadcast content
	_, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "render body")
	made := env.Unscoped.Broadcast.Query().Where(broadcast.Name("Broken")).ExistX(t.Context())
	assert.False(t, made)
}

// Liquid typed into a text is refused on its path wherever a document is written: what differs per
// recipient is a variable (ADR 0391).
const typedLiquid = "Hi {% if a %}"

func TestExternalRefusesLiquidTypedIntoATemplatesText(t *testing.T) {
	env := testhelper.Setup(t)
	c := contentWriter(t, env)
	form := &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing, Name: "Typed",
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks(typedLiquid)),
	}

	_, err := c.TemplatesCreate(t.Context(), form, externalapi.TemplatesCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors)["/doc/0/content/0/text"], "A text holds no {{ or {%: insert a variable instead.")
	made := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.Name("Typed")).ExistX(t.Context())
	assert.False(t, made)
}

func TestExternalRefusesLiquidTypedIntoABroadcastsText(t *testing.T) {
	env := testhelper.Setup(t)
	c := contentWriter(t, env)
	form := &externalapi.CreateEmailBroadcastInput{
		Name:      "Typed",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks(typedLiquid))}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	}

	// test writes: the create over /api is the operation under test: the refusal of the Broadcast content
	_, err := testhelper.CreateEmailBroadcast(t.Context(), c, form)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "insert a variable instead")
	made := env.Unscoped.Broadcast.Query().Where(broadcast.Name("Typed")).ExistX(t.Context())
	assert.False(t, made)
}

func TestExternalRefusesLiquidTypedIntoAnAutomationsText(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	form := &externalapi.CreateAutomationInput{
		Name: "Typed", Trigger: testhelper.ExternalTrigger("typed.signup"),
		Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{Subject: "Hi", Doc: testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks(typedLiquid))}),
	}

	_, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "insert a variable instead")
	made := env.Unscoped.Automation.Query().Where(automation.Name("Typed")).ExistX(t.Context())
	assert.False(t, made)
}
