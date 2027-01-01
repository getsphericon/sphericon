package senderattention_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The setup of a sender reads its account's authorization and the Sending domain of its From; the
// Workspace, what freezes it and the senders' Connections are read once, whatever the number of senders.
func TestTheSetupOfEachMoreSenderReadsOnlyItsAccountAndItsSendingDomain(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	views, err := testhelper.Module[*integrations.Module](env).All(t.Context(), s)
	require.NoError(t, err)
	relays := lo.Filter(views, func(v integrations.View, _ int) bool {
		return v.Row.ID == fixtures.IntegrationAcmeGenericAID || v.Row.ID == fixtures.IntegrationAcmeGenericBID
	})
	outbound := testhelper.Module[*outboundmessages.Module](env)
	n := testhelper.CountQueries(env)

	require.NoError(t, outbound.MarkSetupAttention(t.Context(), s, relays[:1]))
	oneQueries := n.Swap(0)
	require.NoError(t, outbound.MarkSetupAttention(t.Context(), s, relays))
	severalQueries := n.Load()

	assert.Positive(t, oneQueries)
	assert.EqualValues(t, 2, severalQueries-oneQueries)
}
