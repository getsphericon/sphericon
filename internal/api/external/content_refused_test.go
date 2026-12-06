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

// Content that cannot render is refused where it is saved, with the reason (ADR 0040).
func TestExternalRefusesContentThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite, apitokens.ScopeBroadcastsWrite)
	ctx := t.Context()

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Broken", Body: externalapi.NewOptString("<p>{% if %}</p>"),
	})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "render body")

	_, err = c.BroadcastsEmailCreate(ctx, &externalapi.CreateEmailBroadcastInput{
		Name:      "Broken",
		Content:   testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Body: externalapi.NewOptString("<table><tr><td>hi</td></tr>")}),
		SegmentId: externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	})
	refusedBroadcast := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refusedBroadcast.Detail.Or(""), "<table> is never closed")
}
