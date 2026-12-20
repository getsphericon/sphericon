package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/ses"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The Sending-domain gate keeps applying to the providers that deliver outside exactly as before
// the Test inbox existed (ADR 0058): built by the real descriptors, with no verified Sending
// domain (Globex has none), a send through its Integration naming either is Held and nothing leaves.
func TestRealProvidersWithoutAVerifiedSendingDomainAreHeld(t *testing.T) {
	catalog := messaging.NewCatalog(ses.Descriptor(), smtp.Descriptor())
	cases := map[string]struct {
		provider providers.ID
		config   string
	}{
		"SES":  {providers.ID("ses"), `{"region":"eu-west-1","accessKeyId":"AKIATEST","secretAccessKey":"s","from":"hello@globex.example"}`},
		"SMTP": {providers.ID("smtp"), `{"host":"smtp.example.com","port":587,"from":"hello@globex.example"}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			sender, err := catalog.BuildEmail(c.provider, []byte(c.config), messaging.Deps{})
			require.NoError(t, err)
			require.True(t, messaging.DeliversOutside(sender), "a real provider delivers outside")

			req := transactional("gate:"+name, "a@example.com")
			req.IntegrationID = new(int64(fixtures.IntegrationGlobexID))

			res, err := moduleThrough(env, sender).Send(t.Context(), env.DB.Scoped(fixtures.GlobexID), req)

			require.NoError(t, err)
			assert.Equal(t, outboundmessages.Held, res.Outcome)
			assert.Equal(t, holdreason.UnverifiedDomain, res.Hold)
		})
	}
}
