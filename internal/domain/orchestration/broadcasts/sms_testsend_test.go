package broadcasts_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// SMS's own Test send (ADR 0210) keeps the Agent connection's rule (ADR 0132): asked through an Agent connection
// without mcp:send, which sends a Test send only to its User's email address, no phone receives it.
// It finds only an SMS Broadcast: Acme's email draft is not found through it.
func TestSMSTestSendRefusesAnEmailOnlyAskAndFindsOnlyAnSMSBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	emailOnly := m.SendSMSTest(t.Context(), s, fixtures.BroadcastSmsDraftID, outboundmessages.SMSTestAddress{Phone: "+14155550199", EmailOnly: true})
	email := m.SendSMSTest(t.Context(), s, fixtures.BroadcastDraftID, outboundmessages.SMSTestAddress{Phone: "+14155550199"})

	require.ErrorIs(t, emailOnly, outboundmessages.ErrTestOtherPhone)
	require.ErrorIs(t, email, broadcasts.ErrNotFound)
	texts := env.SMS.Texts()
	assert.Empty(t, texts)
}
