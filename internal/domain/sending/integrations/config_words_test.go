package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The reason the app gives for refusing a provider config is worded in the reader's language.
func TestAProviderConfigOfNoKnownKindNamesItsReasonInTheReadersLanguage(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the Create under test is refused, so it writes nothing
	_, err := testhelper.Module[*integrations.Module](env).Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), integrations.CreateInput{})

	assert.Equal(t, "this provider is not supported", validation.MessageIn(i18n.English, err))
	unsupported := i18n.TIn(i18n.Spanish, i18n.ErrorsIntegrationProviderUnsupported, nil)
	assert.Equal(t, unsupported, validation.MessageIn(i18n.Spanish, err))
}
