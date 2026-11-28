package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Control group receives no marketing (ADR 0163), but a Transactional message and a
// Confirmation still reach it: testhelper.HoldoutSalt draws Alice into Acme's group.

func TestATransactionalSendReachesTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)
	env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)

	res, err := newModule(env, time.Now).SendTransactional(t.Context(), env.DB.Scoped(fixtures.AcmeID), outboundmessages.TransactionalRequest{
		TemplateID: fixtures.TemplateWithVariablesID, Destination: fixtures.ContactAliceEmail,
	})
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.TransactionalSent, res.Status)
}

func TestAConfirmationReachesTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)
	env.OpenControlGroup(t.Context(), fixtures.AcmeID, testhelper.HoldoutSalt, testhelper.HoldoutShare)

	res, err := newModule(env, time.Now).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), confirmationTo(t, env, "confirmation:holdout", fixtures.ContactAliceID, outboundmessages.AskedByWorkspace))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}
