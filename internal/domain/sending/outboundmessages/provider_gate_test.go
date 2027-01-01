package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// The Sending domain gate applies to a Connection-backed sender (ADR 0058).
func TestExternalSenderWithoutAVerifiedSendingDomainIsHeld(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.GlobexID)
	integration, err := scope.Integration().Get(ctx, fixtures.IntegrationGlobexID)
	require.NoError(t, err)
	resolver := testhelper.Module[*messaging.Resolver](env)
	sender, err := resolver.EmailSender(ctx, scope, integration)
	require.NoError(t, err)
	require.True(t, messaging.DeliversOutside(sender))

	req := transactional("gate:external", "a@example.com")
	req.IntegrationID = &integration.ID
	res, err := moduleThrough(env, sender).Send(ctx, scope, req)

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Held, res.Outcome)
	assert.Equal(t, holdreason.UnverifiedDomain, res.Hold)
}
