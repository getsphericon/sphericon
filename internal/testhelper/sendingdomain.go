package testhelper

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
)

// AcmeDefaultFrom is the From of Acme's default Integration, as fixtures/integrations.yml stores
// it: on the Sending domain SendingDomainCodebasics.
const AcmeDefaultFrom = "hello@" + fixtures.SendingDomainCodebasicsDomain

// LoseAcmeDefaultFromDomain takes the verification of the Sending domain Acme's default Integration
// sends from (AcmeDefaultFrom), so a send through it is held and a start from it is refused.
func (env *TestEnv) LoseAcmeDefaultFromDomain(t *testing.T) {
	t.Helper()
	err := env.DB.Scoped(fixtures.AcmeID).SendingDomain().UpdateOneID(fixtures.SendingDomainCodebasicsID).SetVerificationLostAt(time.Now()).Exec(t.Context())
	require.NoError(t, err)
}
