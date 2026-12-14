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
// whose text holds broken Liquid renders to a body that does not.
func TestExternalRefusesContentThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite, apitokens.ScopeBroadcastsWrite)
	ctx := t.Context()

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing,
		Name:    "Broken", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks("{% if %}")),
	}, externalapi.TemplatesCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "render body")

	// test writes: the create over /api is the operation under test: the refusal of the Broadcast content
	_, err = testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
		Name:      "Broken",
		Content:   testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks("{% if %}"))}),
		SegmentId: externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	refusedBroadcast := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusedBroadcast.Detail.Or(""), "render body")
}
