package outboundmessages_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/operation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// A Transactional send references only transactional Templates (ADR 0255): a marketing one is
// refused, and nothing goes out.
func TestSendTransactionalRefusesAMarketingTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	acme := env.DB.Scoped(fixtures.AcmeID)

	_, err := m.SendTransactional(t.Context(), acme, outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateWelcomeID, Destination: "a@example.com"})

	require.ErrorIs(t, err, outboundmessages.ErrTransactionalTemplateMarketing)
}

func TestSendTransactionalRefusesARequestThatCannotBeSent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	acme := env.DB.Scoped(fixtures.AcmeID)

	_, err := m.SendTransactional(ctx, acme, outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateWithVariablesID, Destination: "  "})
	require.ErrorIs(t, err, outboundmessages.ErrTransactionalEmptyDestination)

	_, err = m.SendTransactional(ctx, acme, outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateGlobexID, Destination: "a@example.com"})
	require.ErrorIs(t, err, outboundmessages.ErrTransactionalTemplateNotFound, "another Workspace's Template is not found")

	_, err = m.SendTransactional(ctx, acme, outboundmessages.TransactionalRequest{
		TemplateID:  fixtures.TemplateWithVariablesID,
		Destination: "a@example.com",
		Variables:   map[string]json.RawMessage{"name": json.RawMessage(`{oops`)},
	})
	require.ErrorIs(t, err, outboundmessages.ErrTransactionalInvalidVariables)
	require.ErrorContains(t, err, `variable "name"`)

	left, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination("a@example.com")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, left, "a refused request leaves no send record")
}

// A Transactional send goes to the normalized address with the Template's current content, and is
// recorded as one Transactional Outbound message.
func TestSendTransactionalSendsTheTemplateToTheNormalizedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	res, err := newModule(env).SendTransactional(ctx, env.DB.Scoped(fixtures.AcmeID), outboundmessages.TransactionalRequest{
		TemplateID: fixtures.TemplateWithVariablesID, Destination: "  Receipt@Example.com ",
	})
	require.NoError(t, err)

	msg, err := env.Unscoped.OutboundMessage.Get(ctx, res.ID)
	require.NoError(t, err)
	assert.Equal(t, deliverystate.Sent, res.DeliveryState)
	assert.Equal(t, "receipt@example.com", res.Destination)
	assert.Equal(t, messagekind.Transactional, msg.Kind)
	assert.Equal(t, "receipt@example.com", msg.Destination)
}

// A request that carries no operation is its own send every call: the key is a fresh ULID.
func TestSendTransactionalWithoutAnOperationIsItsOwnSendEveryCall(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	acme := env.DB.Scoped(fixtures.AcmeID)
	req := outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateWithVariablesID, Destination: "a@example.com"}

	first, err := m.SendTransactional(ctx, acme, req)
	require.NoError(t, err)
	again, err := m.SendTransactional(ctx, acme, req)
	require.NoError(t, err)

	assert.NotEqual(t, first.ID, again.ID)
	assert.Equal(t, []string{"a@example.com", "a@example.com"}, sentTo(env), "two provider calls")
}

// A request of an operation (the Idempotency-Key row's id) finds the message its first attempt made
// (ADR 0245): the same Message, one provider call, and the key is the row's id, never the client's.
func TestSendTransactionalOfAnOperationFindsTheMessageItsFirstAttemptMade(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := operation.With(t.Context(), 41)
	m := newModule(env)
	acme := env.DB.Scoped(fixtures.AcmeID)
	req := outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateWithVariablesID, Destination: "a@example.com"}

	first, err := m.SendTransactional(ctx, acme, req)
	require.NoError(t, err)
	again, err := m.SendTransactional(ctx, acme, req)
	require.NoError(t, err)

	assert.Equal(t, first.ID, again.ID)
	assert.Equal(t, deliverystate.Sent, again.DeliveryState)
	assert.Equal(t, []string{"a@example.com"}, sentTo(env), "one provider call in all")
	assert.Equal(t, "transactional:41", first.IdempotencyKey)
}

// A retry that meets a live claim is refused as a key still in use: the first attempt is sending.
func TestSendTransactionalOfAnOperationWhoseClaimIsLiveIsInUse(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := operation.With(t.Context(), 42)
	acme := env.DB.Scoped(fixtures.AcmeID)
	req := outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateWithVariablesID, Destination: "a@example.com"}
	var m *outboundmessages.Module
	var retryErr error
	s := &reentrantSender{EmailSender: env.CustomerMail}
	s.onSend = func() { _, retryErr = m.SendTransactional(ctx, acme, req) }
	m = outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), senders{sender: s}, messagetoken.New(env.Cipher, "s", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)

	_, err := m.SendTransactional(ctx, acme, req)

	require.NoError(t, err)
	require.ErrorIs(t, retryErr, outboundmessages.ErrTransactionalInUse)
	assert.Equal(t, []string{"a@example.com"}, sentTo(env))
}

// sentTo is the recipient of each message the provider was called with.
func sentTo(env *testhelper.TestEnv) []string {
	return lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To })
}
