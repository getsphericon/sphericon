package testhelper

import (
	"testing"

	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// AcmeWhatsApp connects the fake Meta for Acme with one number, which becomes its WhatsApp default,
// and the template the fixture BroadcastWhatsAppDraft names.
func (env *TestEnv) AcmeWhatsApp(t *testing.T) {
	t.Helper()
	env.Meta.SetTemplates("2000000001", whatsapp.Template{
		Name: "spring_sale", Language: "en_US", Category: whatsapp.CategoryMarketing, Status: whatsapp.StatusApproved,
		ParameterFormat: whatsapp.ParameterFormatPositional,
		Components:      []whatsapp.Component{{Type: whatsapp.ComponentBody, Text: "Hi {{1}}, the sale is on."}},
	})
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	// test writes: the Connection authorizes a Meta app and saves its number.
	_, err := c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name: "Meta app", ProviderID: MetaProviderID, Authorization: env.Meta.Account(MetaToken),
		Sender: externalapi.NewOptFirstSenderInput(externalapi.FirstSenderInput{
			Name: "First sender",
			Config: externalapi.FirstSenderConfigInput{OneOf: externalapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
				externalapi.FirstSenderGenericConfig{
					Kind: externalapi.FirstSenderGenericConfigKindGeneric, ProviderID: MetaProviderID,
					Channel: externalapi.IntegrationChannelWhatsapp, Values: MetaSender("1111111111"),
				},
			)},
		}),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
}
