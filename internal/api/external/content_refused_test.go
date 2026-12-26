package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Content that cannot render is refused where it is saved, with the reason (ADR 0040): a document
// whose link holds broken Liquid renders to a body that does not.
func TestExternalRefusesContentThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite, apitokens.ScopeBroadcastsWrite)
	ctx := t.Context()

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing,
		Name:    "Broken", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.LinkBlocks("https://example.com/{% if %}")),
	}, externalapi.TemplatesCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "render body")

	// test writes: the create over /api is the operation under test: the refusal of the Broadcast content
	_, err = testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
		Name:      "Broken",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.LinkBlocks("https://example.com/{% if %}"))}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	refusedBroadcast := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusedBroadcast.Detail.Or(""), "render body")
}

// Liquid typed into a text is refused on its path wherever a document is written: what differs per
// recipient is a variable (ADR 0391).
func TestExternalRefusesLiquidTypedIntoAText(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite, apitokens.ScopeBroadcastsWrite)
	ctx := t.Context()
	typed := testhelper.ParagraphBlocks("Hi {% if a %}")
	const reason = "insert a variable instead"

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing, Name: "Typed", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, typed),
	}, externalapi.TemplatesCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors)["/doc/0/content/0/text"], "A text holds no {{ or {%: insert a variable instead.")

	// test writes: the create over /api is the operation under test: the refusal of the Broadcast content
	_, err = testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
		Name:      "Typed",
		Variants:  testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, typed)}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	refusedBroadcast := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusedBroadcast.Detail.Or(""), reason)

	automations := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	_, err = automations.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Typed", Trigger: testhelper.ExternalTrigger("typed.signup"),
		Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{Subject: "Hi", Doc: testhelper.ExternalBlocks(t, typed)}),
	}, externalapi.AutomationsCreateParams{})
	refusedAutomation := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusedAutomation.Detail.Or(""), reason)
}
