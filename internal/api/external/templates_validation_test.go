package external_test

import (
	"net/http"
	"testing"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Mapping only: the blank-name rule itself is tested at the templates module.
func TestExternalTemplatesMapABlankNameTo400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)

	_, err := c.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{Purpose: externalapi.TemplatePurposeMarketing, Name: ""}, externalapi.TemplatesCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalTemplatesUpdateMapsABlankNameTo400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	tmpl := variablesTemplate(env.Unscoped)

	_, err := c.TemplatesUpdate(t.Context(), &externalapi.UpdateTemplateInput{Name: externalapi.NewOptName("")},
		externalapi.TemplatesUpdateParams{TemplateID: templateID(tmpl), IfMatch: testhelper.ETag(tmpl.Revision)})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}
